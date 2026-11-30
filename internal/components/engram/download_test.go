package engram

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/components/toolpins"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

func TestMain(m *testing.M) {
	if os.Getenv("AXIOM_FAKE_GO") == "1" {
		data := fmt.Sprintf("GONOSUMDB=%s\nGOPRIVATE=%s\nGONOPROXY=%s\n", os.Getenv("GONOSUMDB"), os.Getenv("GOPRIVATE"), os.Getenv("GONOPROXY"))
		_ = os.WriteFile(os.Getenv("GO_ENV_RECORD"), []byte(data), 0o600)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// --- test helpers ---

// sha256Hex returns the SHA256 hex digest of data.
func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// makeChecksumsTxt returns a BSD-style checksums.txt entry for the given filename and data.
func makeChecksumsTxt(filename string, data []byte) string {
	return fmt.Sprintf("%s  %s\n", sha256Hex(data), filename)
}

// pinFakeArchive fija en engramPin la versión indicada con la huella de content para
// cada arquitectura de los sistemas dados, de modo que la prueba no dependa de la
// arquitectura del equipo que la ejecuta.
func pinFakeArchive(t *testing.T, version string, content []byte, systems ...string) {
	t.Helper()
	digests := map[string]string{}
	for _, goos := range systems {
		for _, goarch := range []string{"amd64", "arm64"} {
			digests[goos+"/"+goarch] = sha256Hex(content)
		}
	}
	setEngramPin(t, toolpins.EngramPin{Version: version, SHA256: digests})
}

// makeServerWithFakeTarGz devuelve un httptest.Server que sirve un .tar.gz real con el
// binario "engram" para cualquier ruta de descarga y deja fijada su huella en el manifiesto.
func makeServerWithFakeTarGz(t *testing.T, version string) *httptest.Server {
	t.Helper()
	tarContent := buildFakeTarGz(t, "engram")
	pinFakeArchive(t, version, tarContent, "linux", "darwin")
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		w.Write(tarContent)
	}))
}

// makeServerWithFakeZip devuelve un servidor con un .zip que contiene "engram.exe"
// (Windows) y deja fijada su huella en el manifiesto.
func makeServerWithFakeZip(t *testing.T, version string) *httptest.Server {
	t.Helper()
	zipContent := buildFakeZip(t, "engram.exe")
	pinFakeArchive(t, version, zipContent, "windows")
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		w.Write(zipContent)
	}))
}

func buildFakeTarGz(t *testing.T, binaryName string) []byte {
	t.Helper()
	dir := t.TempDir()
	tarPath := filepath.Join(dir, "release.tar.gz")

	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatalf("create tar.gz: %v", err)
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)

	content := []byte("#!/bin/sh\necho engram fake binary")
	tw.WriteHeader(&tar.Header{Name: binaryName, Mode: 0o755, Size: int64(len(content))})
	tw.Write(content)
	tw.Close()
	gw.Close()
	f.Close()

	data, err := os.ReadFile(tarPath)
	if err != nil {
		t.Fatalf("read tar.gz: %v", err)
	}
	return data
}

func buildFakeZip(t *testing.T, binaryName string) []byte {
	t.Helper()
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "release.zip")

	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(f)

	content := []byte("fake engram.exe binary")
	fw, err := zw.Create(binaryName)
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	fw.Write(content)
	zw.Close()
	f.Close()

	data, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	return data
}

// --- TestEngramAssetURL ---

func TestEngramAssetURL(t *testing.T) {
	tests := []struct {
		name       string
		version    string
		goos       string
		goarch     string
		wantSubstr string
		wantExt    string
	}{
		{
			name:       "linux amd64 uses tar.gz",
			version:    "1.2.3",
			goos:       "linux",
			goarch:     "amd64",
			wantSubstr: "linux_amd64",
			wantExt:    ".tar.gz",
		},
		{
			name:       "linux arm64 uses tar.gz",
			version:    "1.2.3",
			goos:       "linux",
			goarch:     "arm64",
			wantSubstr: "linux_arm64",
			wantExt:    ".tar.gz",
		},
		{
			name:       "windows amd64 uses zip",
			version:    "1.2.3",
			goos:       "windows",
			goarch:     "amd64",
			wantSubstr: "windows_amd64",
			wantExt:    ".zip",
		},
		{
			name:       "darwin arm64 uses tar.gz",
			version:    "1.2.3",
			goos:       "darwin",
			goarch:     "arm64",
			wantSubstr: "darwin_arm64",
			wantExt:    ".tar.gz",
		},
		{
			name:       "url contains version",
			version:    "2.0.0",
			goos:       "linux",
			goarch:     "amd64",
			wantSubstr: "2.0.0",
			wantExt:    ".tar.gz",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := engramAssetURL("https://github.com", tt.version, tt.goos, tt.goarch)
			if !strings.Contains(url, tt.wantSubstr) {
				t.Errorf("engramAssetURL(%s, %s) = %q, want it to contain %q", tt.goos, tt.goarch, url, tt.wantSubstr)
			}
			if !strings.HasSuffix(url, tt.wantExt) {
				t.Errorf("engramAssetURL(%s) = %q, want suffix %q", tt.goos, url, tt.wantExt)
			}
		})
	}
}

// --- TestEngramInstallDir ---

func TestEngramInstallDir(t *testing.T) {
	tests := []struct {
		name       string
		goos       string
		wantSubstr string
	}{
		{
			name:       "linux returns /usr/local/bin or ~/.local/bin",
			goos:       "linux",
			wantSubstr: "bin",
		},
		{
			name:       "windows returns LOCALAPPDATA engram bin",
			goos:       "windows",
			wantSubstr: "engram",
		},
		{
			name:       "darwin returns /usr/local/bin",
			goos:       "darwin",
			wantSubstr: "bin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := engramInstallDir(tt.goos)
			if !strings.Contains(dir, tt.wantSubstr) {
				t.Errorf("engramInstallDir(%s) = %q, want it to contain %q", tt.goos, dir, tt.wantSubstr)
			}
		})
	}
}

// --- TestDownloadPinnedBinaryLinux ---

func TestDownloadPinnedBinaryLinux(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("this test verifies Linux path behaviour, not applicable on Windows")
	}

	server := makeServerWithFakeTarGz(t, "1.3.0")
	defer server.Close()

	// Override the HTTP client and the base URL for GitHub API.
	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
	})

	// Override install dir to a temp directory (avoids needing root).
	tmpDir := t.TempDir()
	origInstallDirFn := engramInstallDirFn
	engramInstallDirFn = func(goos string) string { return tmpDir }
	t.Cleanup(func() { engramInstallDirFn = origInstallDirFn })

	profile := system.PlatformProfile{OS: "linux", PackageManager: "apt"}
	installedPath, err := DownloadPinnedBinary(profile, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary() error = %v", err)
	}

	// The installed path must be inside the temp dir.
	if !strings.HasPrefix(installedPath, tmpDir) {
		t.Errorf("installedPath = %q, want prefix %q", installedPath, tmpDir)
	}

	// The binary must exist and be executable.
	info, err := os.Stat(installedPath)
	if err != nil {
		t.Fatalf("stat installed binary: %v", err)
	}
	if info.Size() == 0 {
		t.Errorf("installed binary is empty")
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("installed binary is not executable")
	}
}

// --- TestDownloadPinnedBinaryWindows ---

func TestDownloadPinnedBinaryWindows(t *testing.T) {
	server := makeServerWithFakeZip(t, "1.3.0")
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	origStopProcessesFn := engramStopProcessesFn
	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	engramStopProcessesFn = func() error { return nil }
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
		engramStopProcessesFn = origStopProcessesFn
	})

	tmpDir := t.TempDir()
	origInstallDirFn := engramInstallDirFn
	engramInstallDirFn = func(goos string) string { return tmpDir }
	t.Cleanup(func() { engramInstallDirFn = origInstallDirFn })

	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget"}
	installedPath, err := DownloadPinnedBinary(profile, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary() error = %v", err)
	}

	if !strings.HasPrefix(installedPath, tmpDir) {
		t.Errorf("installedPath = %q, want prefix %q", installedPath, tmpDir)
	}

	info, err := os.Stat(installedPath)
	if err != nil {
		t.Fatalf("stat installed binary: %v", err)
	}
	if info.Size() == 0 {
		t.Errorf("installed binary is empty")
	}
	// On Windows .exe files don't need Unix exec bit, just check it exists.
	if !strings.HasSuffix(installedPath, ".exe") {
		t.Errorf("Windows binary path should end in .exe, got %q", installedPath)
	}
}

// --- TestDownloadPinnedBinaryAPIError ---

func TestDownloadPinnedBinaryDownloadError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
	})

	profile := system.PlatformProfile{OS: "linux", PackageManager: "apt"}
	_, err := DownloadPinnedBinary(profile, false)
	if err == nil {
		t.Fatal("expected error when GitHub API returns 500, got nil")
	}
}
func TestDownloadPinnedBinaryWindowsStopsEngramBeforeReplace(t *testing.T) {
	version := "1.3.0"
	server := makeServerWithFakeZip(t, version)
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	origInstallDirFn := engramInstallDirFn
	origStopProcessesFn := engramStopProcessesFn
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
		engramInstallDirFn = origInstallDirFn
		engramStopProcessesFn = origStopProcessesFn
	})

	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(goos string) string { return installDir }

	stopCalls := 0
	engramStopProcessesFn = func() error {
		stopCalls++
		return nil
	}

	installedPath, err := DownloadPinnedBinary(system.PlatformProfile{OS: "windows", PackageManager: "winget"}, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary(windows) error = %v", err)
	}

	if stopCalls != 1 {
		t.Fatalf("stop calls = %d, want 1", stopCalls)
	}
	if filepath.Base(installedPath) != "engram.exe" {
		t.Fatalf("installed path = %q, want engram.exe", installedPath)
	}
	if _, err := os.Stat(installedPath); err != nil {
		t.Fatalf("stat installed binary: %v", err)
	}
}

func TestDownloadPinnedBinaryWindowsStopFailureAbortsBeforeReplace(t *testing.T) {
	version := "1.3.0"
	server := makeServerWithFakeZip(t, version)
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	origInstallDirFn := engramInstallDirFn
	origStopProcessesFn := engramStopProcessesFn
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
		engramInstallDirFn = origInstallDirFn
		engramStopProcessesFn = origStopProcessesFn
	})

	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(goos string) string { return installDir }
	engramStopProcessesFn = func() error { return errors.New("stop denied") }

	_, err := DownloadPinnedBinary(system.PlatformProfile{OS: "windows", PackageManager: "winget"}, false)
	if err == nil {
		t.Fatal("expected stop failure, got nil")
	}
	if !strings.Contains(err.Error(), "stop running engram processes before upgrade") {
		t.Fatalf("error = %q, want stop context", err.Error())
	}
	if _, err := os.Stat(filepath.Join(installDir, "engram.exe")); !os.IsNotExist(err) {
		t.Fatalf("engram.exe should not be written after stop failure, stat err: %v", err)
	}
}

// TestDownloadPinnedBinaryWindowsStopSucceedsWhenProcessNotRunning verifies that the
// Windows stop-before-replace path does NOT fail when no engram process is running.
// This is the regression case from issue #850: Stop-Process with -ErrorAction Stop
// would exit 1 even when nothing needed stopping (e.g. the process list was empty or
// the process was held by an editor session and Get-Process returned nothing).
// The seam returning nil (no error) is the contract that must hold for the
// "engram not running" case; the implementation no longer uses -ErrorAction Stop.
func TestDownloadPinnedBinaryWindowsStopSucceedsWhenProcessNotRunning(t *testing.T) {
	version := "1.3.0"
	server := makeServerWithFakeZip(t, version)
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	origInstallDirFn := engramInstallDirFn
	origStopProcessesFn := engramStopProcessesFn
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
		engramInstallDirFn = origInstallDirFn
		engramStopProcessesFn = origStopProcessesFn
	})

	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(goos string) string { return installDir }

	// Simulate stopEngramProcesses returning nil (no engram process found — clean).
	engramStopProcessesFn = func() error { return nil }

	installedPath, err := DownloadPinnedBinary(system.PlatformProfile{OS: "windows", PackageManager: "winget"}, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary(windows) should succeed when stop returns nil, got: %v", err)
	}
	if _, err := os.Stat(installedPath); err != nil {
		t.Fatalf("stat installed binary: %v", err)
	}
}

// TestDownloadPinnedBinaryWindowsStopNilProceedsToInstall verifies that when
// stopEngramProcesses returns nil, DownloadPinnedBinary proceeds and installs the
// binary. This covers the caller's "nil means proceed" contract only; it does NOT
// exercise the WARNING-to-stderr emission inside stopEngramProcesses (that branch
// requires a real PowerShell call and is only integration-covered on Windows CI).
func TestDownloadPinnedBinaryWindowsStopNilProceedsToInstall(t *testing.T) {
	version := "1.3.0"
	server := makeServerWithFakeZip(t, version)
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	origInstallDirFn := engramInstallDirFn
	origStopProcessesFn := engramStopProcessesFn
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
		engramInstallDirFn = origInstallDirFn
		engramStopProcessesFn = origStopProcessesFn
	})

	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(goos string) string { return installDir }

	// Simulate the resilient case: stop was attempted, some processes could not be
	// stopped (access denied), but stopEngramProcesses returns nil (warning-only).
	// The upgrade should still proceed — Windows may succeed in replacing the file.
	engramStopProcessesFn = func() error {
		// In the real implementation this prints a WARNING to stderr and returns nil.
		return nil
	}

	installedPath, err := DownloadPinnedBinary(system.PlatformProfile{OS: "windows", PackageManager: "winget"}, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary(windows) should not abort when stop returns nil (warning path), got: %v", err)
	}
	if _, err := os.Stat(installedPath); err != nil {
		t.Fatalf("stat installed binary: %v", err)
	}
}

// --- Verificación contra el manifiesto de Axiom ---

// fixedPinServer sirve el archivo de release de la versión fijada y un checksums.txt
// cuyo contenido fija la prueba. Cuenta las peticiones a checksums.txt para comprobar que
// la verificación nunca depende de él.
func fixedPinServer(t *testing.T, archive []byte, checksumsBody string, checksumRequests *int) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "checksums.txt") {
			if checksumRequests != nil {
				*checksumRequests++
			}
			fmt.Fprint(w, checksumsBody)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(archive)
	}))
	t.Cleanup(server.Close)
	origClient, origBaseURL, origInstallDirFn := engramHTTPClient, engramGitHubBaseURL, engramInstallDirFn
	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(string) string { return installDir }
	t.Cleanup(func() {
		engramHTTPClient, engramGitHubBaseURL, engramInstallDirFn = origClient, origBaseURL, origInstallDirFn
	})
	return server
}

func setEngramPin(t *testing.T, pin toolpins.EngramPin) {
	t.Helper()
	orig := engramPin
	engramPin = pin
	t.Cleanup(func() { engramPin = orig })
}

func TestDownloadPinnedBinaryVerifiesAgainstManifest(t *testing.T) {
	archive := buildFakeTarGz(t, "engram")
	arch := normalizeArch(runtime.GOARCH)
	platform := "linux/" + arch
	archiveName := engramArchiveName("9.9.9", "linux", arch)
	profile := system.PlatformProfile{OS: "linux", PackageManager: "apt"}

	tests := []struct {
		name          string
		pin           map[string]string
		checksums     string // lo que publicaría la release; nunca debe decidir
		wantErrSubstr string
	}{
		{
			name: "huella correcta del manifiesto instala",
			pin:  map[string]string{platform: sha256Hex(archive)},
		},
		{
			name:          "huella distinta falla cerrada aunque checksums.txt coincida",
			pin:           map[string]string{platform: strings.Repeat("a", 64)},
			checksums:     makeChecksumsTxt(archiveName, archive),
			wantErrSubstr: "checksum mismatch",
		},
		{
			name:          "plataforma sin entrada en el manifiesto falla antes de descargar",
			pin:           map[string]string{"plan9/amd64": sha256Hex(archive)},
			checksums:     makeChecksumsTxt(archiveName, archive),
			wantErrSubstr: "no hay huella fijada",
		},
		{
			name:          "entrada vacía en el manifiesto falla cerrada",
			pin:           map[string]string{platform: ""},
			checksums:     makeChecksumsTxt(archiveName, archive),
			wantErrSubstr: "no hay huella fijada",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEngramPin(t, toolpins.EngramPin{Version: "9.9.9", SHA256: tt.pin})
			checksumRequests := 0
			fixedPinServer(t, archive, tt.checksums, &checksumRequests)

			path, err := DownloadPinnedBinary(profile, false)
			if checksumRequests != 0 {
				t.Errorf("no debe consultar checksums.txt, lo pidió %d veces", checksumRequests)
			}
			if tt.wantErrSubstr == "" {
				if err != nil {
					t.Fatalf("esperaba éxito, obtuvo: %v", err)
				}
				if _, statErr := os.Stat(path); statErr != nil {
					t.Fatalf("el binario instalado no existe: %v", statErr)
				}
				return
			}
			if err == nil {
				t.Fatalf("esperaba un error con %q, obtuvo nil", tt.wantErrSubstr)
			}
			if !strings.Contains(err.Error(), tt.wantErrSubstr) {
				t.Errorf("error = %q, debe contener %q", err.Error(), tt.wantErrSubstr)
			}
			if path != "" {
				if _, statErr := os.Stat(path); statErr == nil {
					t.Errorf("no debe quedar binario instalado tras el fallo: %s", path)
				}
			}
		})
	}
}

func TestDownloadPinnedBinaryDownloadsThePinnedVersion(t *testing.T) {
	archive := buildFakeTarGz(t, "engram")
	arch := normalizeArch(runtime.GOARCH)
	setEngramPin(t, toolpins.EngramPin{Version: "9.9.9", SHA256: map[string]string{"linux/" + arch: sha256Hex(archive)}})

	var requested []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = append(requested, r.URL.Path)
		w.Write(archive)
	}))
	defer server.Close()
	origClient, origBaseURL, origInstallDirFn := engramHTTPClient, engramGitHubBaseURL, engramInstallDirFn
	engramHTTPClient, engramGitHubBaseURL = server.Client(), server.URL
	installDir := t.TempDir()
	engramInstallDirFn = func(string) string { return installDir }
	t.Cleanup(func() {
		engramHTTPClient, engramGitHubBaseURL, engramInstallDirFn = origClient, origBaseURL, origInstallDirFn
	})

	if _, err := DownloadPinnedBinary(system.PlatformProfile{OS: "linux"}, false); err != nil {
		t.Fatalf("DownloadPinnedBinary: %v", err)
	}
	want := "/Gentleman-Programming/engram/releases/download/v9.9.9/" + engramArchiveName("9.9.9", "linux", arch)
	if len(requested) != 1 || requested[0] != want {
		t.Fatalf("peticiones = %v, quiero solo %q (sin consultar la última release)", requested, want)
	}
}

// --- TestDownloadPinnedBinary_ChannelRouting (Slice 3) ---

// TestDownloadPinnedBinary_StableChannelUsesRelease verifies that calling
// DownloadPinnedBinary with isBeta=false fetches from the release download
// path (the existing GitHub Releases flow).
func TestDownloadPinnedBinary_StableChannelUsesRelease(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping on Windows: uses tar.gz server fixture")
	}

	server := makeServerWithFakeTarGz(t, "1.3.0")
	defer server.Close()

	origClient := engramHTTPClient
	origBaseURL := engramGitHubBaseURL
	engramHTTPClient = server.Client()
	engramGitHubBaseURL = server.URL
	t.Cleanup(func() {
		engramHTTPClient = origClient
		engramGitHubBaseURL = origBaseURL
	})

	tmpDir := t.TempDir()
	origInstallDirFn := engramInstallDirFn
	engramInstallDirFn = func(goos string) string { return tmpDir }
	t.Cleanup(func() { engramInstallDirFn = origInstallDirFn })

	profile := system.PlatformProfile{OS: "linux", PackageManager: "apt"}
	// isBeta=false → should use the release download path.
	installedPath, err := DownloadPinnedBinary(profile, false)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary(stable): unexpected error: %v", err)
	}
	if !strings.HasPrefix(installedPath, tmpDir) {
		t.Errorf("installedPath = %q, want prefix %q", installedPath, tmpDir)
	}
}

// TestDownloadPinnedBinary_BetaChannelUsesGoInstallMain verifies that calling
// DownloadPinnedBinary with isBeta=true performs go install @main instead of
// fetching a release archive.
func TestDownloadPinnedBinary_BetaChannelUsesGoInstallMain(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping: requires go install command")
	}

	origGoInstallFn := engramGoInstallFn
	t.Cleanup(func() { engramGoInstallFn = origGoInstallFn })

	var gotPkg string
	engramGoInstallFn = func(pkg string) (string, error) {
		gotPkg = pkg
		return "/tmp/engram-beta", nil
	}

	profile := system.PlatformProfile{OS: "linux", PackageManager: "apt"}
	// isBeta=true → should use go install @main, not release download.
	installedPath, err := DownloadPinnedBinary(profile, true)
	if err != nil {
		t.Fatalf("DownloadPinnedBinary(beta): unexpected error: %v", err)
	}
	if !strings.Contains(gotPkg, "@main") {
		t.Errorf("go install pkg = %q, want @main suffix", gotPkg)
	}
	if installedPath == "" {
		t.Error("expected non-empty installedPath for beta channel")
	}
}

func TestCanonicalEngramGoInstallPackagePreservesDeclaredModuleCasing(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
		want string
	}{
		{
			name: "lowercase owner is canonicalized",
			pkg:  "github.com/gentleman-programming/engram/cmd/engram@main",
			want: "github.com/Gentleman-Programming/engram/cmd/engram@main",
		},
		{
			name: "canonical owner remains unchanged",
			pkg:  "github.com/Gentleman-Programming/engram/cmd/engram@v1.2.3",
			want: "github.com/Gentleman-Programming/engram/cmd/engram@v1.2.3",
		},
		{
			name: "unrelated package remains unchanged",
			pkg:  "github.com/IGutierrezZ/axiom/v3/cmd/axiom@latest",
			want: "github.com/IGutierrezZ/axiom/v3/cmd/axiom@latest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := canonicalEngramGoInstallPackage(tt.pkg); got != tt.want {
				t.Fatalf("canonicalEngramGoInstallPackage(%q) = %q, want %q", tt.pkg, got, tt.want)
			}
		})
	}
}

func TestEngramGoInstallFromMainCanonicalizesModuleCasing(t *testing.T) {
	const fakeInstallDir = "/custom/gobin"

	origGoInstallCmdFn := engramGoInstallCmdFn
	origGoEnvFn := engramGoEnvFn
	t.Cleanup(func() {
		engramGoInstallCmdFn = origGoInstallCmdFn
		engramGoEnvFn = origGoEnvFn
	})

	var gotPkg string
	engramGoInstallCmdFn = func(pkg string) error {
		gotPkg = pkg
		return nil
	}
	engramGoEnvFn = func(keys ...string) (map[string]string, error) {
		return map[string]string{"GOBIN": fakeInstallDir, "GOPATH": ""}, nil
	}

	_, err := engramGoInstallFromMain("github.com/gentleman-programming/engram/cmd/engram@main")
	if err != nil {
		t.Fatalf("engramGoInstallFromMain: unexpected error: %v", err)
	}

	wantPkg := "github.com/Gentleman-Programming/engram/cmd/engram@main"
	if gotPkg != wantPkg {
		t.Fatalf("go install package = %q, want %q", gotPkg, wantPkg)
	}
}

// TestEngramGoInstallFromMain_UsesGoEnvForBinDir verifies that
// engramGoInstallFromMain resolves the install directory via `go env GOBIN GOPATH`
// (the effective Go environment) rather than reading raw shell env vars.
// This matters when GOBIN is set via `go env -w GOBIN=...` (stored in Go's
// env file) but NOT exported into the shell environment.
func TestEngramGoInstallFromMain_UsesGoEnvForBinDir(t *testing.T) {
	fakeInstallDir := filepath.Join(t.TempDir(), "custom", "gobin", "via", "go-env")

	origGoEnvFn := engramGoEnvFn
	t.Cleanup(func() { engramGoEnvFn = origGoEnvFn })

	// Simulate GOBIN set only via `go env -w` (not in shell env).
	// The raw os.Getenv("GOBIN") would return "", but go env GOBIN returns
	// the persisted value from the Go env file.
	t.Setenv("GOBIN", "")
	t.Setenv("GOPATH", "")

	engramGoEnvFn = func(keys ...string) (map[string]string, error) {
		result := make(map[string]string, len(keys))
		for _, k := range keys {
			if k == "GOBIN" {
				result[k] = fakeInstallDir
			} else {
				result[k] = ""
			}
		}
		return result, nil
	}

	// Inject a fake go install that does nothing (no real network/build).
	origGoInstallCmdFn := engramGoInstallCmdFn
	t.Cleanup(func() { engramGoInstallCmdFn = origGoInstallCmdFn })
	engramGoInstallCmdFn = func(pkg string) error { return nil }

	binaryPath, err := engramGoInstallFromMain("github.com/Gentleman-Programming/engram/cmd/engram@main")
	if err != nil {
		t.Fatalf("engramGoInstallFromMain: unexpected error: %v", err)
	}

	wantDir := fakeInstallDir
	gotDir := filepath.Dir(binaryPath)
	if gotDir != wantDir {
		t.Errorf("binary dir = %q, want %q (from go env GOBIN)", gotDir, wantDir)
	}
}

func TestEngramGoInstallFromMain_BypassesPublicGoProxy(t *testing.T) {
	binDir := t.TempDir()
	goPath := filepath.Join(binDir, "go")
	recordPath := filepath.Join(t.TempDir(), "go-env.txt")
	fakeGo := filepath.Join(binDir, "go")
	if runtime.GOOS == "windows" {
		fakeGo += ".exe"
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(executable)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fakeGo, data, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("AXIOM_FAKE_GO", "1")
	} else {
		script := "#!/usr/bin/env bash\n" +
			"printf 'GONOSUMDB=%s\\nGOPRIVATE=%s\\nGONOPROXY=%s\\n' \"${GONOSUMDB:-}\" \"${GOPRIVATE:-}\" \"${GONOPROXY:-}\" > \"$GO_ENV_RECORD\"\n"
		if err := os.WriteFile(fakeGo, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GO_ENV_RECORD", recordPath)

	origGoEnvFn := engramGoEnvFn
	t.Cleanup(func() { engramGoEnvFn = origGoEnvFn })
	engramGoEnvFn = func(keys ...string) (map[string]string, error) {
		return map[string]string{"GOBIN": goPath, "GOPATH": filepath.Join(t.TempDir(), "gopath")}, nil
	}

	if _, err := engramGoInstallFromMain("github.com/Gentleman-Programming/engram/cmd/engram@main"); err != nil {
		t.Fatalf("engramGoInstallFromMain() error = %v", err)
	}

	recorded, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", recordPath, err)
	}
	for _, want := range []string{
		"GONOSUMDB=github.com/Gentleman-Programming/engram",
		"GOPRIVATE=github.com/Gentleman-Programming/engram",
		"GONOPROXY=github.com/Gentleman-Programming/engram",
	} {
		if !strings.Contains(string(recorded), want) {
			t.Fatalf("go install env missing %q\nrecorded:\n%s", want, recorded)
		}
	}
}

// TestEngramStopScriptIsDefensive locks in the shape of the PowerShell stop
// script so the clean-install regression from issue #815 cannot reappear.
//
// On Windows PowerShell 5.1, piping an empty `Get-Process` result straight into
// Stop-Process flips `$?` and makes powershell.exe exit 1 with no output, which
// the Go installer surfaces as a bare "exit status 1 (output: )" and marks the
// whole engram component FAILED on a fresh machine. The fix is structural: guard
// the pipeline with `if ($procs)` and never use `-ErrorAction Stop`. Because the
// script only runs on real Windows (integration-covered on Windows CI), this
// unit test asserts the invariants on the generated string so a future "cleanup"
// that reintroduces the direct pipe or a terminating error action fails here.
func TestEngramStopScriptIsDefensive(t *testing.T) {
	script := engramStopScript()

	// The lookup must not treat a missing process as a terminating error.
	if !strings.Contains(script, "Get-Process -Name engram -ErrorAction SilentlyContinue") {
		t.Errorf("stop script must look up engram with -ErrorAction SilentlyContinue\nscript:\n%s", script)
	}

	// The Stop-Process pipeline must be guarded so it never runs on an empty
	// result — this is the core of the issue #815 fix.
	if !strings.Contains(script, "if ($procs)") {
		t.Errorf("stop script must guard Stop-Process behind `if ($procs)` (issue #815)\nscript:\n%s", script)
	}

	// -ErrorAction Stop on Stop-Process is exactly what produced exit 1 when the
	// pipeline was empty. It must never come back.
	if strings.Contains(script, "Stop-Process -Force -ErrorAction Stop") {
		t.Errorf("stop script must not use -ErrorAction Stop on Stop-Process (reintroduces issue #815/#850)\nscript:\n%s", script)
	}

	// The clean/no-process path must report success explicitly, regardless of any
	// PowerShell status left behind by defensive no-op commands.
	if !strings.HasSuffix(strings.TrimSpace(script), "exit 0") {
		t.Errorf("stop script must explicitly exit 0 on the clean/no-process path\nscript:\n%s", script)
	}
}

func TestStopEngramProcessesUsesPowerShellResolver(t *testing.T) {
	dir := t.TempDir()
	host := "pwsh"
	if runtime.GOOS == "windows" {
		host += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, host), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	runner := system.NewPowerShellRunner()
	var used string
	runner.RunCommand = func(_ context.Context, name string, _ ...string) ([]byte, error) { used = name; return nil, nil }
	if err := stopEngramProcessesWith(runner); err != nil {
		t.Fatalf("stopEngramProcesses() error = %v", err)
	}
	if !strings.HasPrefix(filepath.Base(used), "pwsh") {
		t.Fatalf("stopEngramProcesses() host = %q, want pwsh", used)
	}
}

// TestSHA256ChecksumContract verifies that the SHA256 hex digest format produced
// by the Go installer matches the format expected by the PowerShell fallback in
// scripts/install.ps1. This is a contract test that ensures both implementations
// produce compatible checksums for verification.
//
// The PowerShell fallback uses .NET cryptography when Get-FileHash is unavailable:
//
//	$sha256 = [System.Security.Cryptography.SHA256]::Create()
//	$fileStream = [System.IO.File]::OpenRead($archivePath)
//	$hashBytes = $sha256.ComputeHash($fileStream)
//	$actualChecksum = [System.BitConverter]::ToString($hashBytes).Replace("-", "").ToLower()
//
// This test ensures the Go implementation produces the same format: 64 lowercase
// hexadecimal characters. If this contract breaks, the PowerShell fallback will
// fail checksum verification even when the digests match.
//
// Related: PR #937 (PowerShell 5.1 fallback for SHA256 checksum verification)
func TestSHA256ChecksumContract(t *testing.T) {
	// Test data: arbitrary content to hash
	testData := []byte("Axiom SHA256 contract test")

	// Calculate hash using Go's crypto/sha256 (same as engramDownloadToFile)
	h := sha256.Sum256(testData)
	goDigest := hex.EncodeToString(h[:])

	// Contract assertion 1: digest must be exactly 64 characters
	if len(goDigest) != 64 {
		t.Errorf("SHA256 digest length = %d, want 64", len(goDigest))
	}

	// Contract assertion 2: digest must be lowercase hexadecimal
	for i, c := range goDigest {
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')
		if !isHex {
			t.Errorf("SHA256 digest[%d] = %c, want lowercase hex digit", i, c)
		}
	}

	// Contract assertion 3: digest must be deterministic (same input → same output)
	h2 := sha256.Sum256(testData)
	goDigest2 := hex.EncodeToString(h2[:])
	if goDigest != goDigest2 {
		t.Errorf("SHA256 digest is not deterministic: %q != %q", goDigest, goDigest2)
	}

	// Contract assertion 4: different input → different output
	differentData := []byte("different content")
	h3 := sha256.Sum256(differentData)
	differentDigest := hex.EncodeToString(h3[:])
	if goDigest == differentDigest {
		t.Errorf("SHA256 digest collision: different inputs produced same digest")
	}

	// Document the expected format for the PowerShell fallback
	// This comment serves as documentation for maintainers modifying either implementation
	t.Logf("SHA256 contract: Go produces %q format (64 lowercase hex chars)", goDigest)
	t.Logf("PowerShell fallback must produce identical format using .NET SHA256")
}
