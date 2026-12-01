package upgrade

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/update"
)

// The file is not named *_windows_test.go on purpose: that suffix would make
// it a Windows-only build, and these tests simulate Windows from any host.

const (
	winTestOwner   = "IGutierrezZ"
	winTestRepo    = "axiom"
	winTestVersion = "2.2.0"
)

func makeFakeZip(t *testing.T, entryName, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(entryName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// windowsDownloadFixture serves a signed manifest plus the given archive and
// returns the path of a previous axiom.exe sitting in a GOBIN-like directory.
// manifestDigestOf is the content whose digest the signed manifest declares,
// so a test can make it differ from the archive actually served.
func windowsDownloadFixture(t *testing.T, archive []byte, manifestDigestOf []byte) (binaryPath string) {
	t.Helper()
	privateKey := useTestReleaseKey(t)
	archiveName := resolveArchiveName(winTestRepo, winTestVersion, "windows", runtime.GOARCH)
	if !strings.HasSuffix(archiveName, ".zip") {
		t.Fatalf("archive name = %q, want .zip", archiveName)
	}
	digest := sha256.Sum256(manifestDigestOf)
	manifest := []byte(hex.EncodeToString(digest[:]) + "  " + archiveName + "\n")
	signature := signTestManifest(t, privateKey, manifest, winTestOwner, winTestRepo, winTestVersion)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/checksums.txt":
			_, _ = w.Write(manifest)
		case "/checksums.txt.minisig":
			_, _ = w.Write(signature)
		case "/" + archiveName:
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	originalClient := httpClient
	httpClient = server.Client()
	t.Cleanup(func() { httpClient = originalClient })
	originalAsset, originalChecksum, originalSignature := resolveAssetURLFn, resolveChecksumURLFn, resolveSignatureURLFn
	resolveAssetURLFn = func(_, _, _, _, _ string) string { return server.URL + "/" + archiveName }
	resolveChecksumURLFn = func(_, _, _ string) string { return server.URL + "/checksums.txt" }
	resolveSignatureURLFn = func(_, _, _ string) string { return server.URL + "/checksums.txt.minisig" }
	t.Cleanup(func() {
		resolveAssetURLFn, resolveChecksumURLFn, resolveSignatureURLFn = originalAsset, originalChecksum, originalSignature
	})

	gobin := filepath.Join(t.TempDir(), "go", "bin")
	if err := os.MkdirAll(gobin, 0o755); err != nil {
		t.Fatal(err)
	}
	binaryPath = filepath.Join(gobin, "axiom.exe")
	if err := os.WriteFile(binaryPath, []byte("go-install binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	originalLookPath := lookPathFn
	lookPathFn = func(string) (string, error) { return binaryPath, nil }
	t.Cleanup(func() { lookPathFn = originalLookPath })
	return binaryPath
}

func windowsSelfResult() update.UpdateResult {
	return update.UpdateResult{
		Tool:          update.ToolInfo{Name: "axiom", Owner: winTestOwner, Repo: winTestRepo},
		LatestVersion: winTestVersion,
		Status:        update.UpdateAvailable,
	}
}

func assertNoStagedLeftover(t *testing.T, binaryPath string) {
	t.Helper()
	if _, err := os.Stat(binaryPath + ".new"); !os.IsNotExist(err) {
		t.Errorf("staged .new file left behind: %v", err)
	}
}

func TestDownloadWindowsSelfToolMigratesGoInstallBinary(t *testing.T) {
	archive := makeFakeZip(t, "axiom.exe", "published binary")
	binaryPath := windowsDownloadFixture(t, archive, archive)

	if err := Download(context.Background(), windowsSelfResult(), system.PlatformProfile{OS: "windows"}); err != nil {
		t.Fatalf("Download() = %v", err)
	}
	got, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "published binary" {
		t.Fatalf("binary content = %q, want the published binary", got)
	}
	assertNoStagedLeftover(t, binaryPath)
	// The previous binary is moved aside (and removed when the OS allows it).
	asides, _ := filepath.Glob(binaryPath + ".*.old")
	for _, aside := range asides {
		if b, _ := os.ReadFile(aside); string(b) != "go-install binary" {
			t.Errorf("aside %s holds %q, want the previous binary", aside, b)
		}
	}
}

func TestDownloadWindowsChecksumMismatchKeepsBinary(t *testing.T) {
	archive := makeFakeZip(t, "axiom.exe", "published binary")
	binaryPath := windowsDownloadFixture(t, archive, []byte("something else"))

	err := Download(context.Background(), windowsSelfResult(), system.PlatformProfile{OS: "windows"})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("Download() = %v, want checksum mismatch", err)
	}
	if got, _ := os.ReadFile(binaryPath); string(got) != "go-install binary" {
		t.Fatalf("binary content = %q, want it untouched", got)
	}
	assertNoStagedLeftover(t, binaryPath)
}

func TestDownloadWindowsZipWithoutBinaryKeepsBinary(t *testing.T) {
	archive := makeFakeZip(t, "README.txt", "no executable here")
	binaryPath := windowsDownloadFixture(t, archive, archive)

	err := Download(context.Background(), windowsSelfResult(), system.PlatformProfile{OS: "windows"})
	if err == nil || !strings.Contains(err.Error(), "extract axiom") {
		t.Fatalf("Download() = %v, want an extraction error", err)
	}
	if got, _ := os.ReadFile(binaryPath); string(got) != "go-install binary" {
		t.Fatalf("binary content = %q, want it untouched", got)
	}
	assertNoStagedLeftover(t, binaryPath)
}

func TestDownloadWindowsNonSelfToolStaysManualWithoutNetwork(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()
	originalClient := httpClient
	httpClient = server.Client()
	t.Cleanup(func() { httpClient = originalClient })
	originalAsset, originalChecksum, originalSignature := resolveAssetURLFn, resolveChecksumURLFn, resolveSignatureURLFn
	resolveAssetURLFn = func(_, _, _, _, _ string) string { return server.URL + "/asset" }
	resolveChecksumURLFn = func(_, _, _ string) string { return server.URL + "/checksums.txt" }
	resolveSignatureURLFn = func(_, _, _ string) string { return server.URL + "/checksums.txt.minisig" }
	t.Cleanup(func() {
		resolveAssetURLFn, resolveChecksumURLFn, resolveSignatureURLFn = originalAsset, originalChecksum, originalSignature
	})

	r := update.UpdateResult{
		Tool:          update.ToolInfo{Name: "engram", Owner: "Gentleman-Programming", Repo: "engram", InstallMethod: update.InstallBinary},
		LatestVersion: "1.5.0",
	}
	err := Download(context.Background(), r, system.PlatformProfile{OS: "windows", PackageManager: "winget"})
	if err == nil || !strings.Contains(err.Error(), "requires manual update") {
		t.Fatalf("Download() = %v, want manual-update error", err)
	}
	if n := requests.Load(); n != 0 {
		t.Fatalf("network requests = %d, want 0", n)
	}
}

func TestResolveArchiveNameByOS(t *testing.T) {
	tests := []struct{ goos, want string }{
		{"windows", "axiom_2.2.0_windows_amd64.zip"},
		{"linux", "axiom_2.2.0_linux_amd64.tar.gz"},
		{"darwin", "axiom_2.2.0_darwin_amd64.tar.gz"},
	}
	for _, tc := range tests {
		if got := resolveArchiveName("axiom", "2.2.0", tc.goos, "amd64"); got != tc.want {
			t.Errorf("resolveArchiveName(%s) = %q, want %q", tc.goos, got, tc.want)
		}
	}
}
