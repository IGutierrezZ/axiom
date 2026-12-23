package dashboard

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
)

func setGitLabOrigin(t *testing.T, project string) {
	t.Helper()
	original := releaseorigin.GitLabProject
	releaseorigin.GitLabProject = project
	t.Cleanup(func() { releaseorigin.GitLabProject = original })
}

// Con origen GitLab el panel no propone compilar en el equipo.
func TestManualUpdateHintFollowsTheReleaseOrigin(t *testing.T) {
	if got := defaultManualUpdateHint(); got != "go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest" {
		t.Errorf("versión pública: %q", got)
	}
	setGitLabOrigin(t, "gitlab.example.com/grupo/axiom")
	if got := defaultManualUpdateHint(); got != "axiom upgrade" {
		t.Errorf("origen GitLab: %q", got)
	}
}

func TestSystemVersionCarriesTheManualUpdate(t *testing.T) {
	svc := NewService(t.TempDir())
	svc.versions, _, _ = newTestVersionChecker("v3.6.0", []VersionInfo{{Status: versionStatusUpToDate}})
	if _, info, _ := getVersion(t, svc, ""); info.ManualUpdate != manualUpdateHint {
		t.Fatalf("manual_update = %q, se esperaba %q", info.ManualUpdate, manualUpdateHint)
	}
	script, err := AssetsFS.ReadFile("assets/js/update.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "state.version.manual_update") || strings.Contains(string(script), "go install") {
		t.Error("update.js debe tomar la orden manual del servidor")
	}
}

func TestManualVideoURLFollowsTheReleaseOrigin(t *testing.T) {
	url, server, err := manualVideoURL("", "v4.2.0", "01-instalar")
	if err != nil || server != "GitHub" || url != "https://raw.githubusercontent.com/IGutierrezZ/axiom/v4.2.0/docs/manual/videos/01-instalar.mp4" {
		t.Errorf("versión pública: %q, %q, %v", url, server, err)
	}
	setGitLabOrigin(t, "gitlab.example.com/grupo/axiom")
	url, server, err = manualVideoURL("", "v4.2.0", "01-instalar")
	if err != nil || server != "gitlab.example.com" || url != "https://gitlab.example.com/api/v4/projects/grupo%2Faxiom/repository/files/docs%2Fmanual%2Fvideos%2F01-instalar.mp4/raw?ref=v4.2.0" {
		t.Errorf("origen GitLab: %q, %q, %v", url, server, err)
	}
	setGitLabOrigin(t, "gitlab.example.com")
	if url, _, err := manualVideoURL("", "v4.2.0", "01-instalar"); err == nil {
		t.Errorf("con un origen mal formado se pediría %q", url)
	}
}

type videoTransport func(*http.Request) (*http.Response, error)

func (fn videoTransport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestManualVideoFromGitLabSendsTheToken(t *testing.T) {
	setGitLabOrigin(t, "gitlab.example.com/grupo/axiom")
	payload := manualPayload(64)
	video := manualEntry("01-instalar", payload)
	d := &manualDownloads{client: &http.Client{Transport: videoTransport(func(r *http.Request) (*http.Response, error) {
		status, body := http.StatusOK, string(payload)
		if r.Header.Get("Authorization") != "Bearer token-de-prueba" {
			status, body = http.StatusNotFound, ""
		}
		return &http.Response{StatusCode: status, Header: http.Header{}, ContentLength: int64(len(body)), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}}
	dir := t.TempDir()

	t.Setenv("GITLAB_TOKEN", "caducado")
	if err := d.fetch(video, dir, "v4.2.0"); err == nil || !strings.Contains(err.Error(), "GITLAB_TOKEN") {
		t.Fatalf("sin acceso, fetch() = %v; se esperaba cómo identificarse", err)
	}
	t.Setenv("GITLAB_TOKEN", "token-de-prueba")
	if err := d.fetch(video, dir, "v4.2.0"); err != nil {
		t.Fatalf("fetch() = %v", err)
	}
	if !manualPresent(dir, video) {
		t.Fatal("el vídeo no quedó descargado")
	}
}
