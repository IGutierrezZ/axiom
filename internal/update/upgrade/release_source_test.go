package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

const (
	gitLabTestProject  = "gitlab.example.com/grupo/axiom"
	gitLabTestDownload = "https://gitlab.example.com/api/v4/projects/grupo%2Faxiom/releases/v2.2.0/downloads/"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (fn roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

// gitLabDownloadFixture simula un Axiom con origen project y una release v2.2.0 en GitLab
// cuyo manifiesto está firmado como signedAs (dueño, repositorio). files se sirve por URL
// exacta; una URL que no está responde 404. Devuelve la ruta del binario instalado y las
// peticiones.
func gitLabDownloadFixture(t *testing.T, project, signedOwner, signedRepo string) (string, *[]*http.Request) {
	t.Helper()
	originalProject := releaseorigin.GitLabProject
	releaseorigin.GitLabProject = project
	t.Cleanup(func() { releaseorigin.GitLabProject = originalProject })
	t.Setenv("GITLAB_TOKEN", "token-de-prueba")

	archive := makeFakeZip(t, "axiom.exe", "binario publicado")
	archiveName := resolveArchiveName("axiom", "2.2.0", "windows", runtime.GOARCH)
	digest := sha256.Sum256(archive)
	manifest := []byte(hex.EncodeToString(digest[:]) + "  " + archiveName + "\n")
	files := map[string][]byte{
		gitLabTestDownload + "checksums.txt":         manifest,
		gitLabTestDownload + "checksums.txt.minisig": signTestManifest(t, useTestReleaseKey(t), manifest, signedOwner, signedRepo, "2.2.0"),
		gitLabTestDownload + archiveName:             archive,
	}

	requests := &[]*http.Request{}
	originalClient := httpClient
	t.Cleanup(func() { httpClient = originalClient })
	httpClient = &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		*requests = append(*requests, r)
		body, ok := files[r.URL.String()]
		status := http.StatusOK
		if !ok || r.Header.Get("Authorization") != "Bearer token-de-prueba" {
			status, body = http.StatusNotFound, nil
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, ContentLength: int64(len(body)), Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
	})}

	binaryPath := filepath.Join(t.TempDir(), "axiom.exe")
	if err := os.WriteFile(binaryPath, []byte("binario anterior"), 0o755); err != nil {
		t.Fatal(err)
	}
	originalLookPath := lookPathFn
	lookPathFn = func(string) (string, error) { return binaryPath, nil }
	t.Cleanup(func() { lookPathFn = originalLookPath })
	return binaryPath, requests
}

func gitLabSelfResult() update.UpdateResult {
	return update.UpdateResult{
		Tool:          update.ToolInfo{Name: update.SelfToolName, Owner: "IGutierrezZ", Repo: "axiom"},
		LatestVersion: "2.2.0",
		Status:        update.UpdateAvailable,
	}
}

func assertBinary(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("binario = %q, se esperaba %q", got, want)
	}
}

func TestDownloadSelfToolFromGitLab(t *testing.T) {
	binaryPath, requests := gitLabDownloadFixture(t, gitLabTestProject, "gitlab.example.com/grupo", "axiom")

	if err := Download(context.Background(), gitLabSelfResult(), system.PlatformProfile{OS: "windows"}); err != nil {
		t.Fatalf("Download() = %v", err)
	}
	assertBinary(t, binaryPath, "binario publicado")
	if len(*requests) != 3 {
		t.Fatalf("peticiones = %d, se esperaban 3", len(*requests))
	}
	for _, r := range *requests {
		if r.URL.Host != "gitlab.example.com" {
			t.Errorf("petición a %s: con origen GitLab Axiom no debe pedir nada a otro host", r.URL)
		}
	}
}

func TestDownloadSelfToolFromGitLabFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name, project, signedOwner, token string
		wantErr                           error
		wantText                          string
		requests                          int
	}{
		{name: "firmada para GitHub", project: gitLabTestProject, signedOwner: "IGutierrezZ", token: "token-de-prueba", wantErr: ErrSignatureIdentityMismatch, requests: 2},
		{name: "firmada para otro GitLab", project: gitLabTestProject, signedOwner: "otro.example.com/grupo", token: "token-de-prueba", wantErr: ErrSignatureIdentityMismatch, requests: 2},
		{name: "sin acceso", project: gitLabTestProject, signedOwner: "gitlab.example.com/grupo", token: "caducado", wantText: "GITLAB_TOKEN", requests: 1},
		{name: "origen mal formado", project: "gitlab.example.com", signedOwner: "gitlab.example.com/grupo", token: "token-de-prueba", wantText: "origen de actualizaciones no válido"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binaryPath, requests := gitLabDownloadFixture(t, tc.project, tc.signedOwner, "axiom")
			t.Setenv("GITLAB_TOKEN", tc.token)
			err := Download(context.Background(), gitLabSelfResult(), system.PlatformProfile{OS: "windows"})
			if err == nil {
				t.Fatal("Download() = nil, se esperaba un error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, se esperaba %v", err, tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error = %v, falta %q", err, tc.wantText)
			}
			if len(*requests) != tc.requests {
				t.Errorf("peticiones = %d, se esperaban %d", len(*requests), tc.requests)
			}
			assertBinary(t, binaryPath, "binario anterior")
			assertNoStagedLeftover(t, binaryPath)
		})
	}
}

// Una release firmada para el proyecto de GitLab no vale en la versión pública, y las
// demás herramientas no cambian de origen.
func TestResolveReleaseSourceStaysOnGitHub(t *testing.T) {
	self := gitLabSelfResult()
	other := self
	other.Tool = update.ToolInfo{Name: "otra", Owner: "o", Repo: "r"}
	for _, tc := range []struct {
		name, project string
		result        update.UpdateResult
		identity      string
		checksums     string
	}{
		{"versión pública", "", self, "IGutierrezZ/axiom", "https://github.com/IGutierrezZ/axiom/releases/download/v2.2.0/checksums.txt"},
		{"otra herramienta", gitLabTestProject, other, "o/r", "https://github.com/o/r/releases/download/v2.2.0/checksums.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := releaseorigin.GitLabProject
			releaseorigin.GitLabProject = tc.project
			t.Cleanup(func() { releaseorigin.GitLabProject = original })
			source, err := resolveReleaseSource(tc.result, "linux", "amd64")
			if err != nil {
				t.Fatal(err)
			}
			if source.identity != tc.identity || source.checksumURL != tc.checksums || source.signatureURL != tc.checksums+".minisig" {
				t.Fatalf("origen = %+v", source)
			}
		})
	}
}
