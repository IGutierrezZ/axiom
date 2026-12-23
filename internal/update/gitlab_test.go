package update

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

const testGitLabProject = "gitlab.example.com/grupo/axiom"

// useGitLabOrigin compila, a efectos de la prueba, un Axiom con origen project, y responde a
// sus peticiones con status y body. Devuelve las peticiones recibidas.
func useGitLabOrigin(t *testing.T, project string, status int, body string) *[]*http.Request {
	t.Helper()
	originalProject, originalClient := releaseorigin.GitLabProject, httpClient
	t.Cleanup(func() { releaseorigin.GitLabProject, httpClient = originalProject, originalClient })
	releaseorigin.GitLabProject = project
	t.Setenv("GITLAB_TOKEN", "token-de-prueba")
	t.Setenv("GITHUB_TOKEN", "token-de-github")

	requests := &[]*http.Request{}
	httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		*requests = append(*requests, r)
		return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	return requests
}

func selfToolInfo(t *testing.T) ToolInfo {
	t.Helper()
	for _, tool := range Tools {
		if IsSelfTool(tool) {
			return tool
		}
	}
	t.Fatal("el registro no declara la herramienta propia")
	return ToolInfo{}
}

func TestCheckSelfToolFromGitLab(t *testing.T) {
	requests := useGitLabOrigin(t, testGitLabProject, http.StatusOK, `{"tag_name":"v4.3.0","_links":{"self":"https://otro.test/x"}}`)

	result := checkSingleTool(context.Background(), selfToolInfo(t), "4.2.0", system.PlatformProfile{OS: "linux"}, CheckOptions{})

	if result.Status != UpdateAvailable || result.LatestVersion != "4.3.0" || result.Err != nil {
		t.Fatalf("resultado = %+v", result)
	}
	if want := "https://gitlab.example.com/grupo/axiom/-/releases/v4.3.0"; result.ReleaseURL != want {
		t.Errorf("ReleaseURL = %q, se esperaba %q", result.ReleaseURL, want)
	}
	if strings.Contains(result.UpdateHint, "github") {
		t.Errorf("UpdateHint = %q apunta a GitHub", result.UpdateHint)
	}
	if len(*requests) != 1 {
		t.Fatalf("peticiones = %d, se esperaba 1", len(*requests))
	}
	req := (*requests)[0]
	if want := "https://gitlab.example.com/api/v4/projects/grupo%2Faxiom/releases/permalink/latest"; req.URL.String() != want {
		t.Errorf("URL = %q, se esperaba %q", req.URL, want)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer token-de-prueba" {
		t.Errorf("Authorization = %q", got)
	}
}

func TestCheckSelfToolFromGitLabFailures(t *testing.T) {
	for _, tc := range []struct {
		name, project string
		status        int
		body, want    string
		requests      int
	}{
		{"proyecto privado sin acceso", testGitLabProject, 404, `{}`, "GITLAB_TOKEN", 1},
		{"token caducado", testGitLabProject, 401, `{}`, "glab auth login", 1},
		{"servidor caído", testGitLabProject, 503, ``, "HTTP 503", 1},
		{"prerrelease", testGitLabProject, 200, `{"tag_name":"v4.3.0-rc.1"}`, "no es una versión estable", 1},
		{"origen mal formado", "gitlab.example.com", 200, `{"tag_name":"v4.3.0"}`, "origen de actualizaciones no válido", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := useGitLabOrigin(t, tc.project, tc.status, tc.body)
			result := checkSingleTool(context.Background(), selfToolInfo(t), "4.2.0", system.PlatformProfile{}, CheckOptions{})
			if result.Status != CheckFailed || result.Err == nil || !strings.Contains(result.Err.Error(), tc.want) {
				t.Fatalf("resultado = %+v, se esperaba un fallo con %q", result, tc.want)
			}
			if len(*requests) != tc.requests {
				t.Errorf("peticiones = %d, se esperaban %d", len(*requests), tc.requests)
			}
		})
	}
}

func TestCheckSelfTargetFromGitLab(t *testing.T) {
	requests := useGitLabOrigin(t, testGitLabProject, http.StatusOK, `{}`)
	result := checkSingleTool(context.Background(), selfToolInfo(t), "4.3.0", system.PlatformProfile{}, CheckOptions{SelfTarget: "4.2.0"})
	if result.Status != UpdateAvailable || result.ReleaseURL != "https://gitlab.example.com/grupo/axiom/-/releases/v4.2.0" {
		t.Fatalf("resultado = %+v", result)
	}
	if len(*requests) != 0 {
		t.Errorf("una versión pedida no consulta la red: %d peticiones", len(*requests))
	}

	useGitLabOrigin(t, "gitlab.example.com", http.StatusOK, `{}`)
	if result := checkSingleTool(context.Background(), selfToolInfo(t), "4.3.0", system.PlatformProfile{}, CheckOptions{SelfTarget: "4.2.0"}); result.Status != CheckFailed {
		t.Fatalf("con un origen mal formado, resultado = %+v", result)
	}
}

// El origen de GitLab es solo de Axiom: las demás herramientas siguen en su upstream y no
// reciben el token de GitLab.
func TestOtherToolsIgnoreGitLabOrigin(t *testing.T) {
	requests := useGitLabOrigin(t, testGitLabProject, http.StatusOK, `{"tag_name":"v1.0.0","html_url":"https://github.com/o/r"}`)
	tool := ToolInfo{Name: "otra", Owner: "o", Repo: "r"}
	if _, err := latestReleaseForTool(context.Background(), tool); err != nil {
		t.Fatal(err)
	}
	req := (*requests)[0]
	if req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "Bearer token-de-github" {
		t.Fatalf("petición a %s con Authorization %q", req.URL.Host, req.Header.Get("Authorization"))
	}
	if got := ReleasesPage(tool); got != "https://github.com/o/r/releases" {
		t.Errorf("ReleasesPage(otra) = %q", got)
	}
	if got := ReleasesPage(selfToolInfo(t)); got != "https://gitlab.example.com/grupo/axiom/-/releases" {
		t.Errorf("ReleasesPage(axiom) = %q", got)
	}
}
