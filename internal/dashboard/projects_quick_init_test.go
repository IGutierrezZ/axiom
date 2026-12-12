package dashboard

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// H-174: el alta de 1 clic (POST /api/projects/init sin topología) registraba como monorepo una
// carpeta maestra con repositorios git dentro. El servidor la rechaza como defensa y la tarjeta de
// bienvenida manda a «Añadir proyecto…».

// quickInitMaster crea una carpeta maestra sin axiom.yaml con dos repositorios git dentro.
func quickInitMaster(t *testing.T) string {
	t.Helper()
	master := filepath.Join(t.TempDir(), "maestra")
	for _, repo := range []string{"Repo.Specs", "Repo.App"} {
		if err := os.MkdirAll(filepath.Join(master, repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return master
}

func TestProjectsInitWithoutTopologyRejectsAMasterFolder(t *testing.T) {
	t.Parallel()
	master := quickInitMaster(t)
	router, _, _ := newPrefsServer(t, master)

	rr := request(router, http.MethodPost, "/api/projects/init", `{"path":`+quoteJSON(master)+`}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/projects/init = %d, quiero 400: %s", rr.Code, rr.Body.String())
	}
	var got struct {
		Violations []string `json:"violations"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if joined := strings.Join(got.Violations, "\n"); !strings.Contains(joined, "repositorios git (Repo.App, Repo.Specs)") {
		t.Errorf("falta la violación del alta de 1 clic en:\n%s", joined)
	}
	for _, name := range []string{"axiom.yaml", "openspec", ".axiom"} {
		if _, err := os.Stat(filepath.Join(master, name)); !os.IsNotExist(err) {
			t.Errorf("el alta rechazada no debe crear %s (err=%v)", name, err)
		}
	}
}

func TestProjectsInitWithoutTopologyRejectsAFolderOutsideGit(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "sin-git")
	router, _, _ := newPrefsServer(t, t.TempDir())

	rr := request(router, http.MethodPost, "/api/projects/init", `{"path":`+quoteJSON(dir)+`}`)
	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "no está en ningún repositorio git") {
		t.Fatalf("POST /api/projects/init = %d, quiero 400 con la violación: %s", rr.Code, rr.Body.String())
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("el alta rechazada no debe crear %s (err=%v)", dir, err)
	}
}

// Con topología explícita (el formulario «Añadir proyecto…») la regla del 1 clic no se aplica.
func TestProjectsInitWithTopologyIgnoresTheQuickInitRule(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "sin-git")
	router, _, _ := newPrefsServer(t, t.TempDir())

	rr := request(router, http.MethodPost, "/api/projects/init", `{"path":`+quoteJSON(dir)+`,"topology":"monorepo-embedded"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/projects/init = %d: %s", rr.Code, rr.Body.String())
	}
}

// La tarjeta de bienvenida lee el motivo de GET /api/workspace de la carpeta sin configurar.
func TestWorkspaceOfAMasterFolderCarriesTheQuickInitProblem(t *testing.T) {
	t.Parallel()
	router, _, _ := newPrefsServer(t, quickInitMaster(t))

	rr := request(router, http.MethodGet, "/api/workspace", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/workspace = %d: %s", rr.Code, rr.Body.String())
	}
	var ws struct {
		IsConfigured bool `json:"is_configured"`
		DetectedTech struct {
			QuickInitProblem string `json:"quick_init_problem"`
		} `json:"detected_tech"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &ws); err != nil {
		t.Fatal(err)
	}
	if ws.IsConfigured || !strings.Contains(ws.DetectedTech.QuickInitProblem, "Repo.App") {
		t.Errorf("workspace = %+v", ws)
	}
}

func TestWelcomeCardSendsBlockedFoldersToTheAddProjectForm(t *testing.T) {
	t.Parallel()
	html, inicio, projects := readAsset(t, "index.html"), readAsset(t, "js/screens/inicio.js"), readAsset(t, "js/projects.js")
	hero := html[strings.Index(html, `id="zero-config-hero"`):]
	hero = hero[:strings.Index(hero, "</section>")]
	for _, id := range []string{`id="btn-init-project"`, `id="btn-init-open-add"`, `id="zero-config-blocked"`} {
		if !strings.Contains(hero, id) {
			t.Errorf("la tarjeta de bienvenida no contiene %s", id)
		}
	}
	for _, want := range []string{"quick_init_problem", "$('#btn-init-project').hidden = Boolean(blocked)", "$('#btn-init-open-add').hidden = !blocked"} {
		if !strings.Contains(inicio, want) {
			t.Errorf("inicio.js no contiene %q", want)
		}
	}
	wire := regexp.MustCompile(`(?s)\$\('#btn-init-open-add'\)\.addEventListener\('click',.*?\}\);`).FindString(projects)
	if !strings.Contains(wire, "openAdd()") || !strings.Contains(wire, "fillFromPicker(state.workspace.root)") {
		t.Errorf("«Añadir proyecto…» de la tarjeta debe abrir el formulario con la carpeta:\n%s", wire)
	}
}
