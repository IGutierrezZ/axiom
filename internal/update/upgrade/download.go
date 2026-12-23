package upgrade

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	minisign "github.com/jedisct1/go-minisign"

	"github.com/IGutierrezZ/axiom/v4/internal/binarchive"
	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/fileprim"
	"github.com/IGutierrezZ/axiom/v4/internal/httpdownload"
	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// httpClient is the HTTP client used for asset downloads.
// Package-level var for testability. Corta un cuerpo que pasa 60 s sin recibir
// datos en lugar de toda descarga que dure más de un tiempo fijo, de modo que
// una conexión lenta pero viva termina.
var httpClient = httpdownload.NewClient()

// downloadRetry reintenta los fallos pasajeros de las descargas de la release.
// Variable de paquete para que las pruebas acorten la espera.
var downloadRetry = httpdownload.DefaultRetry

// lookPathFn resolves the binary path. Package-level var for testability.
var lookPathFn = exec.LookPath

// renameFn publishes the staged binary. Package-level var so tests can simulate
// a rename that reports success without taking effect, which is what the TUI
// reported as an applied upgrade over an unchanged binary (#2319).
var renameFn = os.Rename

// busyRetry repite un renombrado que Windows rechaza un instante porque otro
// proceso (un antivirus o EDR que inspecciona el binario recién extraído, el
// indexador) retiene el fichero. Fuera de Windows no repite nada. Variable de
// paquete para que las pruebas inyecten la espera y la clasificación.
var busyRetry = fileprim.DefaultBusyPolicy

// renameBusy renombra from a to con renameFn y la política busyRetry; busy es la
// ruta que nombra el error cuando sigue retenida tras el último intento.
func renameBusy(from, to, busy string) error {
	return busyRetry.Do(busy, func() error { return renameFn(from, to) })
}

// URL builders are package variables so tests can route release traffic to an
// isolated server without weakening the production URL contract.
// Package-level vars for testability.
var (
	resolveAssetURLFn     = resolveAssetURL
	resolveChecksumURLFn  = resolveChecksumURL
	resolveSignatureURLFn = resolveSignatureURL
)

const (
	maxChecksumManifestBytes         = 1 << 20 // 1 MiB
	maxChecksumSignatureBytes        = 16 << 10
	maxReleaseArchiveBytes           = 128 << 20 // 128 MiB
	unsetReleaseMinisignPublicKeys   = "UNSET"
	legacyZeroMinisignKeyPlaceholder = "0000000000000000000000000000000000000000000000000000000000000000"
)

// releaseMinisignPublicKeys is the production trust-anchor injection point.
// GoReleaser sets it with:
//
//	-X github.com/IGutierrezZ/axiom/v4/internal/update/upgrade.releaseMinisignPublicKeys=${MINISIGN_PUBLIC_KEYS}
//
// The value is one or two comma-separated minisign public-key payloads (the
// base64 line accepted by `minisign -P`). Two keys permit a bounded overlap
// during rotation. Source and test builds deliberately retain UNSET and fail
// closed if their binary updater is invoked.
var releaseMinisignPublicKeys = unsetReleaseMinisignPublicKeys

var (
	ErrReleaseTrustUnavailable     = errors.New("release trust anchor unavailable")
	ErrSignatureVerificationFailed = errors.New("release signature verification failed")
	ErrSignatureBlobMalformed      = errors.New("release signature is malformed")
	ErrSignatureIdentityMismatch   = errors.New("release signature identity mismatch")
)

var (
	exactReleaseVersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	releaseIdentityPattern     = regexp.MustCompile(`^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+$`)
	canonicalPublicKeysPattern = regexp.MustCompile(`^[A-Za-z0-9+/]{56}(,[A-Za-z0-9+/]{56})?$`)
)

// Download downloads the release binary for the given tool (from GitHub, or from the
// GitLab project fixed at build time for Axiom itself: resolveReleaseSource), verifies its
// SHA256 checksum against an authenticated checksums.txt, and replaces the
// installed binary atomically.
//
// Verification order is deliberate: validate the configured trust anchor,
// fetch the bounded manifest and detached signature, authenticate both the
// manifest and its exact repository/tag binding, parse one unique archive
// digest, then download/check/extract and finally replace the binary.
//
// On Windows only the self-tool is downloaded (F1-10): its release ships a zip
// holding <name>.exe, and the running executable is moved aside before the new
// one takes its name (swapSelfBinary), because Windows does not let a running
// image be overwritten. Other tools keep their manual Windows fallback.
func Download(ctx context.Context, r update.UpdateResult, profile system.PlatformProfile) error {
	if profile.OS == "windows" && !update.IsSelfTool(r.Tool) {
		hint := r.UpdateHint
		if hint == "" {
			hint = fmt.Sprintf("Download from https://github.com/%s/%s/releases", r.Tool.Owner, r.Tool.Repo)
		}
		return fmt.Errorf("upgrade %q on Windows requires manual update — %s", r.Tool.Name, hint)
	}
	source, err := resolveReleaseSource(r, profile.OS, runtime.GOARCH)
	if err != nil {
		return fmt.Errorf("authenticate release: %w", err)
	}
	if _, err := configuredReleasePublicKeys(); err != nil {
		return fmt.Errorf("authenticate release: %w", err)
	}

	// Resolve the current binary path from PATH.
	binaryPath, err := lookPathFn(r.Tool.Name)
	if err != nil {
		return fmt.Errorf("locate %q binary: %w", r.Tool.Name, err)
	}

	archiveName := resolveArchiveName(r.Tool.Repo, r.LatestVersion, profile.OS, runtime.GOARCH)
	checksumsContent, err := fetchChecksums(ctx, source.checksumURL)
	if err != nil {
		return fmt.Errorf("authenticate release: fetch checksums.txt: %w", explainAccess(r.Tool, err))
	}
	signature, err := fetchChecksumSignature(ctx, source.signatureURL)
	if err != nil {
		return fmt.Errorf("authenticate release: fetch checksums.txt.minisig: %w", explainAccess(r.Tool, err))
	}
	if err := verifyChecksumsSignature([]byte(checksumsContent), signature, source.identity, r.LatestVersion); err != nil {
		return fmt.Errorf("authenticate release: %w", err)
	}
	expectedDigest, err := expectedChecksumFor(checksumsContent, archiveName)
	if err != nil {
		return fmt.Errorf("checksum verification failed: %w", err)
	}

	// Download only after the signed manifest has been authenticated.
	tmpDir, err := os.MkdirTemp("", "axiom-upgrade-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	archivePath := filepath.Join(tmpDir, archiveName)
	actualDigest, err := downloadToFile(ctx, source.assetURL, archivePath, maxReleaseArchiveBytes)
	if err != nil {
		return fmt.Errorf("download %s: %w", r.Tool.Name, explainAccess(r.Tool, err))
	}
	if actualDigest != expectedDigest {
		return fmt.Errorf("checksum mismatch for %s:\n  expected: %s\n  got:      %s",
			archiveName, expectedDigest, actualDigest)
	}

	// Extract the verified binary.
	tmpBinaryPath := binaryPath + ".new"
	defer os.Remove(tmpBinaryPath)
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	if profile.OS == "windows" {
		info, err := f.Stat()
		if err != nil {
			return fmt.Errorf("open archive: %w", err)
		}
		if err := binarchive.ExtractZipBinary(f, info.Size(), goInstallBinaryName(r.Tool.Name, "windows"), tmpBinaryPath); err != nil {
			return fmt.Errorf("extract %s: %w", r.Tool.Name, err)
		}
		// The running executable cannot be overwritten on Windows, only
		// renamed: it is moved aside and the verified binary takes its name.
		// A go-install installation migrates here, in its own directory.
		if err := swapSelfBinary(tmpBinaryPath, binaryPath); err != nil {
			return fmt.Errorf("replace %q: %w", binaryPath, err)
		}
		return nil
	}

	if err := extractBinaryFromTarGz(f, r.Tool.Name, tmpBinaryPath); err != nil {
		return fmt.Errorf("extract %s: %w", r.Tool.Name, err)
	}

	// Atomic replace.
	if err := atomicReplace(tmpBinaryPath, binaryPath); err != nil {
		return fmt.Errorf("replace %q: %w", binaryPath, err)
	}

	return nil
}

// resolveArchiveName returns the GoReleaser archive filename for the given
// repo/version/os/arch combination.
//
// Convention: {repo}_{version}_{os}_{arch}.tar.gz, and .zip on Windows
// (format_overrides in .goreleaser.yaml).
func resolveArchiveName(repo, version, goos, goarch string) string {
	extension := "tar.gz"
	if goos == "windows" {
		extension = "zip"
	}
	return fmt.Sprintf("%s_%s_%s_%s.%s", repo, version, goos, goarch, extension)
}

// resolveAssetURL constructs the GitHub Releases asset download URL.
func resolveAssetURL(owner, repo, version, goos, goarch string) string {
	filename := resolveArchiveName(repo, version, goos, goarch)
	return fmt.Sprintf("https://github.com/%s/%s/releases/download/v%s/%s",
		owner, repo, version, filename)
}

// resolveChecksumURL constructs the GitHub Releases URL for checksums.txt.
func resolveChecksumURL(owner, repo, version string) string {
	return fmt.Sprintf("https://github.com/%s/%s/releases/download/v%s/checksums.txt",
		owner, repo, version)
}

// resolveSignatureURL constructs the URL for the detached signature over the
// checksum manifest, not a signature over an individual archive.
func resolveSignatureURL(owner, repo, version string) string {
	return resolveChecksumURL(owner, repo, version) + ".minisig"
}

// downloadToFile downloads at most maxBytes from url to outPath and returns
// the SHA256 hex digest. It rejects both oversized Content-Length declarations
// and chunked/unknown-length bodies, removing any partial output on failure.
// Un fallo pasajero de la red (reset, tiempo agotado, cuerpo parado o truncado,
// HTTP 5xx o 429) se reintenta con downloadRetry; el tamaño nunca. La huella la
// comprueba el llamante después, con lo que quedó en disco.
func downloadToFile(ctx context.Context, url string, outPath string, maxBytes int64) (hexDigest string, err error) {
	if maxBytes <= 0 {
		return "", errors.New("release archive has an invalid size limit")
	}
	err = downloadRetry.Do(ctx, func(ctx context.Context) error {
		var attemptErr error
		hexDigest, attemptErr = downloadToFileOnce(ctx, url, outPath, maxBytes)
		return attemptErr
	})
	return hexDigest, err
}

// downloadToFileOnce es un intento de downloadToFile. Si falla, outPath no
// cambia: WriteStreamAtomic publica solo un archivo completo.
func downloadToFileOnce(ctx context.Context, url string, outPath string, maxBytes int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	releaseorigin.Authorize(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: %w", url, &httpdownload.StatusError{Code: resp.StatusCode})
	}
	if resp.ContentLength > maxBytes {
		return "", fmt.Errorf("release archive exceeds %d-byte limit", maxBytes)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", fmt.Errorf("create dir: %w", err)
	}

	// The digest is read back from outPath rather than accumulated from the
	// response body: a stream digest verifies its own copy and cannot detect a
	// destination that ended up holding something else (#1998).
	result, err := filemerge.WriteStreamAtomic(outPath, io.LimitReader(resp.Body, maxBytes+1), 0o644)
	if err != nil {
		return "", fmt.Errorf("write %s: %w", outPath, err)
	}
	if result.Bytes > maxBytes {
		_ = os.Remove(outPath)
		return "", fmt.Errorf("release archive exceeds %d-byte limit", maxBytes)
	}
	return result.Digest, nil
}

// fetchChecksums downloads checksums.txt from url and returns its content.
// Returns an error if the file cannot be fetched or the server returns non-200.
func fetchChecksums(ctx context.Context, url string) (string, error) {
	data, err := fetchBounded(ctx, url, "checksums.txt", maxChecksumManifestBytes)
	return string(data), err
}

func fetchChecksumSignature(ctx context.Context, url string) ([]byte, error) {
	return fetchBounded(ctx, url, "checksums.txt.minisig", maxChecksumSignatureBytes)
}

// fetchBounded lee en memoria un recurso pequeño de la release (checksums.txt y
// su firma), con el mismo reintento de fallos pasajeros que downloadToFile.
func fetchBounded(ctx context.Context, url, assetName string, maxBytes int64) (data []byte, err error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("%s: invalid size limit", assetName)
	}
	err = downloadRetry.Do(ctx, func(ctx context.Context) error {
		var attemptErr error
		data, attemptErr = fetchBoundedOnce(ctx, url, assetName, maxBytes)
		return attemptErr
	})
	return data, err
}

func fetchBoundedOnce(ctx context.Context, url, assetName string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	releaseorigin.Authorize(req)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", assetName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %w", assetName, &httpdownload.StatusError{Code: resp.StatusCode})
	}
	if resp.ContentLength > maxBytes {
		return nil, fmt.Errorf("%s exceeds %d-byte limit", assetName, maxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", assetName, err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%s exceeds %d-byte limit", assetName, maxBytes)
	}
	return data, nil
}

// expectedChecksumFor parses checksums.txt content and returns the SHA256 hex
// digest for filename. Returns an error if the filename is not listed.
//
// GoReleaser produces BSD-style checksums.txt: "<digest>  <filename>" per line.
func expectedChecksumFor(content, filename string) (string, error) {
	var digest string
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != filename {
			continue
		}
		if len(fields) != 2 {
			return "", fmt.Errorf("%q has a malformed checksums.txt entry", filename)
		}
		if digest != "" {
			return "", fmt.Errorf("%q has duplicate checksums.txt entries", filename)
		}
		decoded, err := hex.DecodeString(fields[0])
		if err != nil || len(decoded) != sha256.Size || fields[0] != strings.ToLower(fields[0]) {
			return "", fmt.Errorf("%q has an invalid SHA256 digest", filename)
		}
		digest = fields[0]
	}
	if digest == "" {
		return "", fmt.Errorf("%q not listed in checksums.txt", filename)
	}
	return digest, nil
}

// downloadBinary fetches the asset at url, extracts the binary named binaryName
// from the .tar.gz, and writes it to outPath with executable permissions.
//
// Note: this function does not verify checksums. Use Download for a complete,
// checksum-verified upgrade flow.
func downloadBinary(ctx context.Context, url string, binaryName string, outPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	return extractBinaryFromTarGz(resp.Body, binaryName, outPath)
}

// extractBinaryFromTarGz reads a .tar.gz stream and requires exactly one
// regular file whose base name matches binaryName. It scans through EOF before
// returning success so duplicate candidates cannot win by archive order.
func extractBinaryFromTarGz(r io.Reader, binaryName string, outPath string) error {
	gr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("open gzip: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	written := false
	defer func() {
		if !written {
			_ = os.Remove(outPath)
		}
	}()
	found := false

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}

		// Match by base name (handles subdirectory layouts like tool_1.0_os_arch/tool).
		// Only accept regular files — skip symlinks, hardlinks, and special files.
		if filepath.Base(hdr.Name) == binaryName &&
			(hdr.Typeflag == tar.TypeReg || hdr.Typeflag == tar.TypeRegA) {
			if found {
				return fmt.Errorf("binary %q appears more than once in archive", binaryName)
			}
			if err := writeExecutable(tr, outPath); err != nil {
				return err
			}
			found = true
		}
	}

	if !found {
		return fmt.Errorf("binary %q not found in archive", binaryName)
	}
	written = true
	return nil
}

// writeExecutable writes the content from r to outPath with executable
// permissions, staging it beside the destination and synchronizing it before
// publication so a crash cannot leave the new name over incomplete content
// (#2216). A failed extraction leaves whatever was at outPath untouched.
func writeExecutable(r io.Reader, outPath string) error {
	// Create the parent at 0755 explicitly: the writer's own parent creation is
	// tuned for private config files, and an install directory on PATH is not one.
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}
	if _, err := filemerge.WriteStreamAtomic(outPath, r, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

// atomicReplace moves src over dst and confirms the replacement by reading dst
// back.
//
// The read-back is the point. A rename that returns nil has not necessarily
// taken effect. On Windows a hold by antivirus, the indexer, or the running
// image turns the swap into a silent no-op, and reporting the attempt as the
// outcome is how an upgrade was announced as applied over an unchanged binary
// (#2319). This is safe on Unix (same-filesystem rename); the caller must guard
// against Windows before calling.
func atomicReplace(src, dst string) error {
	stagedDigest, stagedBytes, err := filemerge.FileDigest(src)
	if err != nil {
		return fmt.Errorf("read staged binary %s: %w", src, err)
	}

	if err := renameBusy(src, dst, dst); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", src, dst, err)
	}

	installedDigest, installedBytes, err := filemerge.FileDigest(dst)
	if err != nil {
		return fmt.Errorf("read back %s after replacement: %w", dst, err)
	}
	if installedBytes != stagedBytes || installedDigest != stagedDigest {
		return fmt.Errorf(
			"replace %s: the binary was not replaced. It holds %d bytes (%s); the staged binary was %d bytes (%s)",
			dst, installedBytes, installedDigest, stagedBytes, stagedDigest)
	}

	if err := filemerge.SyncDir(filepath.Dir(dst)); err != nil {
		return fmt.Errorf("sync install directory for %s: %w", dst, err)
	}
	return nil
}

// validateReleaseIdentity comprueba la identidad que firma la release (releaseSource) y
// que la versión sea estable y exacta.
func validateReleaseIdentity(identity, version string) error {
	if !releaseIdentityPattern.MatchString(identity) {
		return fmt.Errorf("invalid release repository identity %q", identity)
	}
	if !exactReleaseVersionPattern.MatchString(version) {
		return fmt.Errorf("release version %q is not exact stable semver", version)
	}
	return nil
}

func releaseTrustedComment(identity, version string) string {
	return fmt.Sprintf("repo=%s;tag=v%s", identity, version)
}

func configuredReleasePublicKeys() ([]minisign.PublicKey, error) {
	raw := releaseMinisignPublicKeys
	if raw == "" || raw == unsetReleaseMinisignPublicKeys || raw == legacyZeroMinisignKeyPlaceholder {
		return nil, ErrReleaseTrustUnavailable
	}
	if !canonicalPublicKeysPattern.MatchString(raw) {
		return nil, fmt.Errorf("%w: expected canonical one-key or two-key grammar", ErrReleaseTrustUnavailable)
	}
	parts := strings.Split(raw, ",")
	if len(parts) < 1 || len(parts) > 2 {
		return nil, fmt.Errorf("%w: expected one key or a two-key rotation overlap", ErrReleaseTrustUnavailable)
	}
	keys := make([]minisign.PublicKey, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		encoded := part
		if encoded == "" || encoded == unsetReleaseMinisignPublicKeys || encoded == legacyZeroMinisignKeyPlaceholder {
			return nil, ErrReleaseTrustUnavailable
		}
		if _, duplicate := seen[encoded]; duplicate {
			return nil, fmt.Errorf("%w: duplicate public key", ErrReleaseTrustUnavailable)
		}
		key, err := minisign.NewPublicKey(encoded)
		if err != nil {
			return nil, fmt.Errorf("%w: malformed public key: %v", ErrReleaseTrustUnavailable, err)
		}
		seen[encoded] = struct{}{}
		keys = append(keys, key)
	}
	return keys, nil
}

func verifyChecksumsSignature(manifest, signatureBlob []byte, identity, version string) error {
	if err := validateReleaseIdentity(identity, version); err != nil {
		return err
	}
	keys, err := configuredReleasePublicKeys()
	if err != nil {
		return err
	}
	signature, err := decodeCanonicalMinisignSignature(signatureBlob)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrSignatureBlobMalformed, err)
	}
	for i := range keys {
		verified, verifyErr := keys[i].Verify(manifest, signature)
		if verifyErr != nil || !verified {
			continue
		}
		expected := "trusted comment: " + releaseTrustedComment(identity, version)
		if signature.TrustedComment != expected {
			return fmt.Errorf("%w: got %q, want %q", ErrSignatureIdentityMismatch, signature.TrustedComment, expected)
		}
		return nil
	}
	return ErrSignatureVerificationFailed
}

func decodeCanonicalMinisignSignature(signatureBlob []byte) (minisign.Signature, error) {
	lines := strings.SplitN(string(signatureBlob), "\n", 4)
	if len(lines) < 4 {
		return minisign.Signature{}, errors.New("incomplete signature envelope")
	}
	untrustedComment := strings.TrimSuffix(lines[0], "\r")
	trustedComment := strings.TrimSuffix(lines[2], "\r")
	if !strings.HasPrefix(untrustedComment, "untrusted comment: ") {
		return minisign.Signature{}, errors.New("unexpected untrusted comment prefix")
	}
	if !strings.HasPrefix(trustedComment, "trusted comment: ") {
		return minisign.Signature{}, errors.New("unexpected trusted comment prefix")
	}
	return minisign.DecodeSignature(string(signatureBlob))
}
