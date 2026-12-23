package releaseorigin

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const testProject = "gitlab.example.com/grupo/sub/axiom"

// setGitLabProject fija el origen como lo haría el enlazador y lo restaura al acabar. Las
// pruebas que lo usan no son paralelas: la variable es global.
func setGitLabProject(t *testing.T, project string) {
	t.Helper()
	original := GitLabProject
	GitLabProject = project
	t.Cleanup(func() { GitLabProject = original })
}

// setGlab sustituye glab: con token vacío no está instalado.
func setGlab(t *testing.T, token string) *[][]string {
	t.Helper()
	calls := &[][]string{}
	origLook, origRun := lookPath, runOutput
	t.Cleanup(func() { lookPath, runOutput = origLook, origRun })
	lookPath = func(name string) (string, error) {
		if token == "" {
			return "", errors.New("no instalado")
		}
		return name, nil
	}
	runOutput = func(name string, args ...string) ([]byte, error) {
		*calls = append(*calls, append([]string{name}, args...))
		return []byte(token + "\n"), nil
	}
	return calls
}

func TestLaVersionPublicaUsaGitHub(t *testing.T) {
	if GitLabProject != "" {
		t.Fatalf("GitLabProject = %q, se esperaba vacío en una compilación sin ldflags", GitLabProject)
	}
	project, err := GitLab()
	if project != nil || err != nil {
		t.Fatalf("GitLab() = %v, %v; se esperaba nil, nil", project, err)
	}
	if WebURL() != "" || AccessHint(http.StatusNotFound) != "" {
		t.Fatal("la versión pública no debe hablar de GitLab")
	}
}

func TestProyectoDeGitLab(t *testing.T) {
	setGitLabProject(t, testProject)
	project, err := GitLab()
	if err != nil {
		t.Fatal(err)
	}
	const api = "https://gitlab.example.com/api/v4/projects/grupo%2Fsub%2Faxiom"
	for name, tc := range map[string]struct{ got, want string }{
		"identidad": {project.Identity(), testProject},
		"web":       {WebURL(), "https://" + testProject},
		"release":   {project.ReleasePage("v4.2.0"), "https://" + testProject + "/-/releases/v4.2.0"},
		"última":    {project.LatestReleaseURL(), api + "/releases/permalink/latest"},
		"fichero":   {project.AssetURL("v4.2.0", "checksums.txt"), api + "/releases/v4.2.0/downloads/checksums.txt"},
		"crudo":     {project.RawFileURL("v4.2.0", "docs/a.mp4"), api + "/repository/files/docs%2Fa.mp4/raw?ref=v4.2.0"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %q, se esperaba %q", name, tc.got, tc.want)
		}
	}
}

func TestOrigenMalFormadoFallaCerrado(t *testing.T) {
	for _, value := range []string{
		"gitlab.example.com", "gitlab.example.com/axiom", "https://gitlab.example.com/grupo/axiom",
		"gitlab.example.com/grupo/axiom/", "gitlab.example.com/../axiom", "localhost/grupo/axiom",
		"gitlab.example.com:8443/grupo/axiom", "gitlab.example.com/grupo/axiom?x=1", "user@gitlab.example.com/grupo/axiom", " ",
	} {
		t.Run(value, func(t *testing.T) {
			setGitLabProject(t, value)
			if project, err := GitLab(); err == nil || project != nil {
				t.Fatalf("GitLab() = %v, %v; se esperaba un error", project, err)
			}
			if strings.Contains(WebURL(), "github.com") {
				t.Fatalf("WebURL() = %q vuelve a GitHub", WebURL())
			}
		})
	}
}

func TestElTokenSoloVaAlHostDelProyectoPorHTTPS(t *testing.T) {
	setGlab(t, "")
	t.Setenv("GITLAB_TOKEN", " token-de-prueba ")
	for _, tc := range []struct {
		name, project, url, want string
	}{
		{"host del proyecto", testProject, "https://gitlab.example.com/api/v4/x", "Bearer token-de-prueba"},
		{"sin TLS", testProject, "http://gitlab.example.com/api/v4/x", ""},
		{"otro puerto", testProject, "https://gitlab.example.com:8443/x", ""},
		{"otro host", testProject, "https://github.com/x", ""},
		{"sufijo parecido", testProject, "https://gitlab.example.com.evil.test/x", ""},
		{"versión pública", "", "https://gitlab.example.com/api/v4/x", ""},
		{"origen no válido", "gitlab.example.com", "https://gitlab.example.com/x", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setGitLabProject(t, tc.project)
			req, err := http.NewRequest(http.MethodGet, tc.url, nil)
			if err != nil {
				t.Fatal(err)
			}
			Authorize(req)
			if got := req.Header.Get("Authorization"); got != tc.want {
				t.Fatalf("Authorization = %q, se esperaba %q", got, tc.want)
			}
		})
	}
}

func TestTokenDeGlab(t *testing.T) {
	setGitLabProject(t, testProject)
	project, err := GitLab()
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("GITLAB_TOKEN", "")
	calls := setGlab(t, "token-de-glab")
	if got := project.token(); got != "token-de-glab" {
		t.Fatalf("token() = %q", got)
	}
	if want := [][]string{{"glab", "config", "get", "token", "--host", "gitlab.example.com"}}; !reflect.DeepEqual(*calls, want) {
		t.Fatalf("orden = %v, se esperaba %v", *calls, want)
	}

	t.Setenv("GITLAB_TOKEN", "token-de-entorno")
	if got := project.token(); got != "token-de-entorno" || len(*calls) != 1 {
		t.Fatalf("GITLAB_TOKEN debe ganar sin llamar a glab: %q, %d llamadas", got, len(*calls))
	}

	t.Setenv("GITLAB_TOKEN", "")
	setGlab(t, "")
	if got := project.token(); got != "" {
		t.Fatalf("token() sin glab = %q, se esperaba vacío", got)
	}
}

func TestAccessHint(t *testing.T) {
	setGitLabProject(t, testProject)
	for _, status := range []int{401, 403, 404} {
		hint := AccessHint(status)
		for _, want := range []string{"GITLAB_TOKEN", "read_api", "glab auth login --hostname gitlab.example.com", testProject} {
			if !strings.Contains(hint, want) {
				t.Errorf("AccessHint(%d) = %q, falta %q", status, hint, want)
			}
		}
	}
	if hint := AccessHint(500); hint != "" {
		t.Errorf("AccessHint(500) = %q, se esperaba vacío", hint)
	}
}

// TestLaRutaDocumentadaEsLaDeLaVariable ata el `-X` que se documenta al paquete: una ruta
// equivocada no da error al enlazar y dejaría el binario con GitHub.
func TestLaRutaDocumentadaEsLaDeLaVariable(t *testing.T) {
	want := "-X " + reflect.TypeOf(Project{}).PkgPath() + ".GitLabProject="
	for _, path := range []string{filepath.Join("..", "..", "docs", "usage.md"), "releaseorigin.go"} {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(content), want) {
			t.Errorf("%s no contiene %q", path, want)
		}
	}
}

// TestSoloElOrigenNombraGitLabProject impide que otro código de producción lea o cambie el
// origen: solo lo asignan el enlazador y las pruebas.
func TestSoloElOrigenNombraGitLabProject(t *testing.T) {
	root := filepath.Join("..", "..")
	var found []string
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() && entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(content), "releaseorigin.GitLabProject") {
				rel, _ := filepath.Rel(root, path)
				found = append(found, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"internal/releaseorigin/releaseorigin.go"}; !slices.Equal(found, want) {
		t.Fatalf("nombran releaseorigin.GitLabProject: %v, se esperaba solo %v", found, want)
	}
}
