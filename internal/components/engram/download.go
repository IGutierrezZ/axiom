package engram

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v3/internal/components/toolpins"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

const (
	engramOwner            = "Gentleman-Programming"
	engramRepo             = "engram"
	engramName             = "engram"
	engramCanonicalModule  = "github.com/Gentleman-Programming/engram"
	engramCanonicalPackage = engramCanonicalModule + "/cmd/engram"
)

// Package-level vars for testability.
var (
	engramHTTPClient    = &http.Client{Timeout: 5 * time.Minute}
	engramGitHubBaseURL = "https://github.com"

	// engramPin es la versión de Engram y las huellas por plataforma que fija Axiom.
	// Variable de paquete solo para poder sustituirla en las pruebas.
	engramPin             = toolpins.Engram
	engramInstallDirFn    = engramInstallDir
	engramStopProcessesFn = stopEngramProcesses

	// engramGoInstallFn runs `go install <pkg>` and returns the path to the installed binary.
	// Package-level var for testability — swapped in tests to avoid real go install calls.
	engramGoInstallFn = engramGoInstallFromMain

	// engramGoInstallCmdFn executes `go install <pkg>`. Package-level var for testability.
	engramGoInstallCmdFn = func(pkg string) error {
		cmd := exec.Command("go", "install", pkg)
		cmd.Env = goPrivateModuleEnv(os.Environ(), engramCanonicalModule)
		cmd.Stdin = nil
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("go install %s: %w (output: %s)", pkg, err, strings.TrimSpace(string(out)))
		}
		return nil
	}

	// engramGoEnvFn queries the Go toolchain's effective environment for the
	// given keys (e.g. "GOBIN", "GOPATH"). Package-level var for testability —
	// swapped in tests to simulate values set via `go env -w` without mutating
	// the real Go env file.
	engramGoEnvFn = func(keys ...string) (map[string]string, error) {
		args := append([]string{"env"}, keys...)
		out, err := exec.Command("go", args...).Output()
		if err != nil {
			return nil, err
		}
		lines := strings.Split(strings.TrimRight(string(out), "\r\n"), "\n")
		values := make(map[string]string, len(keys))
		for i, key := range keys {
			if i < len(lines) {
				values[key] = strings.TrimSpace(lines[i])
			}
		}
		return values, nil
	}
)

func goPrivateModuleEnv(base []string, modulePath string) []string {
	values := map[string]string{
		"GONOSUMDB": modulePath,
		"GOPRIVATE": modulePath,
		"GONOPROXY": modulePath,
	}
	merged := make([]string, 0, len(base)+3)
	for _, entry := range base {
		key, _, ok := strings.Cut(entry, "=")
		if ok {
			if required, managed := values[key]; managed {
				values[key] = appendGoEnvPattern(required, strings.TrimPrefix(entry, key+"="))
				continue
			}
		}
		merged = append(merged, entry)
	}
	return append(merged,
		"GONOSUMDB="+values["GONOSUMDB"],
		"GOPRIVATE="+values["GOPRIVATE"],
		"GONOPROXY="+values["GONOPROXY"],
	)
}

func appendGoEnvPattern(required, existing string) string {
	existing = strings.TrimSpace(existing)
	if existing == "" {
		return required
	}
	for _, part := range strings.Split(existing, ",") {
		if strings.TrimSpace(part) == required {
			return existing
		}
	}
	return existing + "," + required
}

func canonicalEngramGoInstallPackage(pkg string) string {
	const lowerPackage = "github.com/gentleman-programming/engram/cmd/engram"
	if strings.HasPrefix(strings.ToLower(pkg), lowerPackage) {
		return engramCanonicalPackage + pkg[len(lowerPackage):]
	}
	return pkg
}

// DownloadPinnedBinary instala la versión de engram fijada en el manifiesto de Axiom
// (internal/components/toolpins) en el directorio que corresponde a la plataforma y
// devuelve la ruta completa del binario instalado.
//
// Con isBeta, engram se instala desde el código fuente con `go install @main` en
// lugar de descargar un archivo de release: es el camino beta de instalación del CLI
// y hace que el ejecutor de actualizaciones respete AXIOM_CHANNEL. Ese camino no está
// fijado.
//
// En el camino estable la verificación de la huella es obligatoria y su fuente de
// verdad es el manifiesto de Axiom, nunca el checksums.txt de la release: falla si la
// plataforma no tiene huella fijada o si el archivo descargado no coincide con ella.
//
// Es el método de instalación sin brew para Linux y Windows. En macOS lo gestiona
// brew y no debe llamarse.
func DownloadPinnedBinary(profile system.PlatformProfile, isBeta bool) (string, error) {
	// Canal beta: instalar desde HEAD con go install en vez de un archivo de release.
	// Refleja el camino installBetaEngramFromMain usado al instalar.
	if isBeta {
		return engramGoInstallFn(engramCanonicalPackage + "@main")
	}

	ctx := context.Background()

	// 1. Versión y huella fijadas. Sin huella para la plataforma no se descarga nada.
	version := engramPin.Version
	goos := profile.OS
	goarch := normalizeArch(runtime.GOARCH)
	expectedDigest, ok := engramPin.Digest(goos, goarch)
	if !ok {
		return "", fmt.Errorf("no hay huella fijada de engram %s para %s/%s: no se instala", version, goos, goarch)
	}

	// 2. Nombre del binario y URL del archivo de la versión fijada.
	assetURL := engramAssetURL(engramGitHubBaseURL, version, goos, goarch)
	archiveName := engramArchiveName(version, goos, goarch)

	// 3. Directorio de instalación.
	installDir := engramInstallDirFn(goos)
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return "", fmt.Errorf("create engram install dir %q: %w", installDir, err)
	}

	// 4. Descargar el archivo a un directorio temporal para verificarlo antes de extraer.
	binaryName := engramName
	if goos == "windows" {
		binaryName = engramName + ".exe"
	}
	outPath := filepath.Join(installDir, binaryName)

	tmpDir, err := os.MkdirTemp("", "axiom-engram-*")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	archivePath := filepath.Join(tmpDir, archiveName)
	actualDigest, err := engramDownloadToFile(ctx, assetURL, archivePath)
	if err != nil {
		return "", fmt.Errorf("download engram archive: %w", err)
	}

	// 5. Verificar la huella contra el manifiesto; cualquier diferencia falla cerrada.
	if !strings.EqualFold(actualDigest, expectedDigest) {
		return "", fmt.Errorf("checksum mismatch for %s:\n  expected (manifiesto de Axiom): %s\n  got:                            %s",
			archiveName, expectedDigest, actualDigest)
	}

	// 6. On Windows, stop running Engram processes before replacing engram.exe.
	// Windows locks running executables, unlike POSIX where atomic rename can
	// replace the directory entry while the old process keeps its inode.
	if goos == "windows" {
		if err := engramStopProcessesFn(); err != nil {
			return "", fmt.Errorf("stop running engram processes before upgrade: %w", err)
		}
	}

	// 7. Extract the verified binary.
	f, err := os.Open(archivePath)
	if err != nil {
		return "", fmt.Errorf("open archive: %w", err)
	}
	defer f.Close()

	if strings.HasSuffix(assetURL, ".zip") {
		data, err := io.ReadAll(f)
		if err != nil {
			return "", fmt.Errorf("read zip archive: %w", err)
		}
		if err := extractZipBinary(data, binaryName, outPath); err != nil {
			return "", fmt.Errorf("extract engram zip: %w", err)
		}
	} else {
		if err := extractBinaryFromTarGz(f, engramName, outPath); err != nil {
			return "", fmt.Errorf("extract engram tar.gz: %w", err)
		}
	}

	return outPath, nil
}

// normalizeArch maps Go's runtime.GOARCH to the architecture names used in
// engram release assets. Engram only publishes amd64 and arm64 binaries.
// If the current process runs as 386 (32-bit Go on a 64-bit system), we
// map to amd64 since engram doesn't publish 386 builds.
func normalizeArch(goarch string) string {
	switch goarch {
	case "386":
		return "amd64"
	case "arm":
		return "arm64"
	default:
		return goarch
	}
}

// engramArchiveName returns the GoReleaser archive filename for the given
// version/os/arch combination.
//
// Convention: engram_{version}_{os}_{arch}.tar.gz (or .zip on Windows)
func engramArchiveName(version, goos, goarch string) string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("%s_%s_%s_%s%s", engramRepo, version, goos, goarch, ext)
}

// engramAssetURL constructs the download URL for the engram release asset.
func engramAssetURL(baseURL, version, goos, goarch string) string {
	filename := engramArchiveName(version, goos, goarch)
	return fmt.Sprintf("%s/%s/%s/releases/download/v%s/%s",
		baseURL, engramOwner, engramRepo, version, filename)
}

// engramDownloadToFile downloads the resource at url to outPath and returns the
// SHA256 hex digest of the bytes that landed there.
//
// The digest is read back from outPath, not accumulated from the response body.
// A digest taken from the stream certifies its own copy: it matched the release
// manifest even when a write-back failure left the archive incomplete on disk,
// so verification confirmed corruption instead of catching it (#1998).
func engramDownloadToFile(ctx context.Context, url string, outPath string) (hexDigest string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	resp, err := engramHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	// Create the parent at 0755 explicitly: the writer's own parent creation is
	// tuned for private config files, and a download directory on PATH is not one.
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return "", fmt.Errorf("create dir: %w", err)
	}
	result, err := filemerge.WriteStreamAtomic(outPath, resp.Body, 0o644)
	if err != nil {
		return "", fmt.Errorf("write %s: %w", outPath, err)
	}
	return result.Digest, nil
}

// extractZipBinary extracts the binary named binaryName from the zip data
// and writes it to outPath.
func extractZipBinary(data []byte, binaryName, outPath string) error {
	zr, err := zip.NewReader(&byteReaderAt{data: data}, int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}

	for _, f := range zr.File {
		if filepath.Base(f.Name) == binaryName && !f.FileInfo().IsDir() {
			rc, err := f.Open()
			if err != nil {
				return fmt.Errorf("open zip entry %q: %w", f.Name, err)
			}
			defer rc.Close()
			return writeExecutable(rc, outPath)
		}
	}

	return fmt.Errorf("binary %q not found in zip archive", binaryName)
}

// engramStopScript returns the PowerShell script that stops running Engram
// processes so Windows can replace engram.exe during an upgrade.
//
// The script is written defensively so a clean install (no engram process
// running) is a clean no-op instead of a failure:
//  1. Get-Process uses -ErrorAction SilentlyContinue, so a missing process is
//     not a terminating error.
//  2. The Stop-Process call is guarded by `if ($procs)`, so the pipeline never
//     runs on an empty result. This matters on Windows PowerShell 5.1, where
//     piping an empty Get-Process result still flips `$?` and makes
//     powershell.exe exit 1 with empty output — the clean-install regression in
//     issue #815.
//  3. Stop-Process uses -ErrorAction SilentlyContinue (never -ErrorAction Stop),
//     so an access-denied condition (e.g. the binary is held by the running
//     editor session) does not abort the install.
//  4. If processes were found but could not all be stopped, the script emits a
//     WARNING line so the caller can surface it without failing the install.
func engramStopScript() string {
	return `
$procs = Get-Process -Name engram -ErrorAction SilentlyContinue
if ($procs) {
    $procs | Stop-Process -Force -ErrorAction SilentlyContinue
    $remaining = Get-Process -Name engram -ErrorAction SilentlyContinue
    if ($remaining) {
        Write-Output "WARNING: $($remaining.Count) engram process(es) could not be stopped (access denied or still running). The upgrade may fail if the file is still locked."
    }
}
exit 0
`
}

// stopEngramProcesses runs the defensive stop script (see engramStopScript) and
// returns a non-nil error only when PowerShell fails to launch or
// exits non-zero. A WARNING line (processes found but not all stopped) is
// surfaced to stderr but is treated as non-fatal.
func stopEngramProcesses() error {
	return stopEngramProcessesWith(system.NewPowerShellRunner())
}

func stopEngramProcessesWith(runner system.PowerShellRunner) error {
	out, err := runner.Run(context.Background(),
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		engramStopScript(),
	)
	if err != nil {
		// PowerShell failed to launch or returned non-zero despite
		// our SilentlyContinue guards — surface the raw output so the user
		// has something actionable.
		return fmt.Errorf("PowerShell Stop-Process engram: %w", err)
	}
	// If the script emitted a WARNING line, surface it but do not fail.
	// The caller decides whether to abort based on the returned error being nil.
	msg := strings.TrimSpace(string(out))
	if strings.HasPrefix(msg, "WARNING:") {
		// Non-fatal: log to stderr so operators can diagnose, but return nil.
		fmt.Fprintf(os.Stderr, "axiom: engram stop: %s\n", msg)
	}
	return nil
}

// engramInstallDir returns the directory where the engram binary should be installed
// for the given OS.
//   - Linux/macOS: /usr/local/bin (fallback: ~/.local/bin if not writable)
//   - Windows: %LOCALAPPDATA%\engram\bin
func engramInstallDir(goos string) string {
	if goos == "windows" {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			home, _ := os.UserHomeDir()
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(localAppData, "engram", "bin")
	}

	// Linux/macOS: try /usr/local/bin first.
	candidate := "/usr/local/bin"
	if isWritableDir(candidate) {
		return candidate
	}

	// Fallback to ~/.local/bin.
	home, err := os.UserHomeDir()
	if err != nil {
		return "/usr/local/bin"
	}
	return filepath.Join(home, ".local", "bin")
}

// ManagedBinaryDir devuelve la carpeta del binario de Engram que Axiom añade al PATH
// de usuario de forma persistente, o "" si en esa plataforma no añade ninguna. Solo
// Windows: ahí el binario se descarga a %LOCALAPPDATA%\engram\bin y esa carpeta se
// registra en el PATH. En Linux y macOS el binario va a /usr/local/bin o a
// ~/.local/bin, carpetas compartidas con otras herramientas que Axiom no añadió ni
// debe quitar del PATH.
func ManagedBinaryDir(goos string) string {
	if goos != "windows" {
		return ""
	}
	return engramInstallDir("windows")
}

// isWritableDir reports whether the directory exists and the process can write to it.
func isWritableDir(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	tmp, err := os.CreateTemp(dir, ".engram-write-test-*")
	if err != nil {
		return false
	}
	tmp.Close()
	os.Remove(tmp.Name())
	return true
}

// downloadAndExtractTarGz downloads the asset at url, extracts the binary named binaryName,
// and writes it to outPath with executable permissions.
func downloadAndExtractTarGz(url, binaryName, outPath string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := engramHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	return extractBinaryFromTarGz(resp.Body, binaryName, outPath)
}

// extractBinaryFromTarGz reads a .tar.gz stream and extracts the first file
// whose base name matches binaryName, writing it to outPath.
func extractBinaryFromTarGz(r io.Reader, binaryName, outPath string) error {
	gr, err := gzip.NewReader(r)
	if err != nil {
		return fmt.Errorf("open gzip: %w", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read tar: %w", err)
		}

		if filepath.Base(hdr.Name) == binaryName &&
			(hdr.Typeflag == tar.TypeReg || hdr.Typeflag == tar.TypeRegA) {
			return writeExecutable(tr, outPath)
		}
	}

	return fmt.Errorf("binary %q not found in archive", binaryName)
}

// downloadAndExtractZip downloads the asset at url, extracts the binary named binaryName
// from the .zip archive, and writes it to outPath.
func downloadAndExtractZip(url, binaryName, outPath string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	resp, err := engramHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	// zip.NewReader requires io.ReaderAt + size; read the entire body first.
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	zr, err := zip.NewReader(&byteReaderAt{data: data}, int64(len(data)))
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}

	for _, f := range zr.File {
		if filepath.Base(f.Name) == binaryName && !f.FileInfo().IsDir() {
			rc, err := f.Open()
			if err != nil {
				return fmt.Errorf("open zip entry %q: %w", f.Name, err)
			}
			defer rc.Close()
			return writeExecutable(rc, outPath)
		}
	}

	return fmt.Errorf("binary %q not found in zip archive", binaryName)
}

// byteReaderAt implements io.ReaderAt over a byte slice.
type byteReaderAt struct {
	data []byte
}

func (b *byteReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 || int(off) >= len(b.data) {
		return 0, io.EOF
	}
	n := copy(p, b.data[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// engramGoInstallFromMain installs engram from the given Go package path (expected
// to be engramCanonicalPackage + "@main") using `go install`.
// It returns the path to the installed binary. This is the beta-channel upgrade path.
//
// The install directory is resolved via `go env GOBIN GOPATH` (the effective Go
// environment) so that values set via `go env -w GOBIN=...` (stored in Go's env
// file, NOT in shell env) are honored correctly. This mirrors the resolution done
// by goInstallBinDirFromGoEnv in internal/cli/run.go.
func engramGoInstallFromMain(pkg string) (string, error) {
	pkg = canonicalEngramGoInstallPackage(pkg)
	if err := engramGoInstallCmdFn(pkg); err != nil {
		return "", err
	}

	// Resolve the directory where `go install` placed the binary using the
	// effective Go environment (honors `go env -w GOBIN=...`, not just shell env).
	values, err := engramGoEnvFn("GOBIN", "GOPATH")
	if err != nil {
		return "", fmt.Errorf("resolve go install bin dir: %w", err)
	}
	gobin := strings.TrimSpace(values["GOBIN"])
	gopath := strings.TrimSpace(values["GOPATH"])

	if gobin == "" && gopath != "" {
		gobin = filepath.Join(gopath, "bin")
	}
	if gobin == "" {
		home, _ := os.UserHomeDir()
		gobin = filepath.Join(home, "go", "bin")
	}

	binaryName := engramName
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}
	return filepath.Join(gobin, binaryName), nil
}

// writeExecutable writes a binary to outPath using an atomic rename to avoid
// ETXTBSY ("text file busy") errors on Linux when the target binary is
// currently running (e.g. engram as an MCP server). The rename trick works
// because os.Rename replaces the directory entry — the running process keeps
// its open file descriptor to the old inode, while new executions pick up
// the new binary.
//
// The staged file is synchronized before publication, so if recovery preserves
// the new name it also preserves complete content (#2216).
func writeExecutable(r io.Reader, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}
	if _, err := filemerge.WriteStreamAtomic(outPath, r, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}
