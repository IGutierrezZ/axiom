package dashboard

import (
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// selectorResponse es la respuesta de GET /api/projects que lee el selector.
type selectorResponse struct {
	ActiveWorkspace string `json:"active_workspace"`
	Projects        []struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	} `json:"projects"`
}

func projectSelector(t *testing.T, router http.Handler) selectorResponse {
	t.Helper()
	rr := request(router, http.MethodGet, "/api/projects", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/projects = %d: %s", rr.Code, rr.Body.String())
	}
	var got selectorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	return got
}

func registerActive(t *testing.T, mgr *hub.Manager, dirs ...string) []*hub.WorkspaceRecord {
	t.Helper()
	records := make([]*hub.WorkspaceRecord, len(dirs))
	for i, dir := range dirs {
		rec, err := mgr.Register(dir, "Demo App", "monorepo-embedded")
		if err != nil {
			t.Fatal(err)
		}
		records[i] = rec
	}
	if _, err := mgr.SetActive(dirs[len(dirs)-1]); err != nil {
		t.Fatal(err)
	}
	return records
}

// H-250: `axiom ui --path <uno>` con <dos> activo en el hub. El selector marca <uno>, que es el que
// se ve, y consultar la lista no cambia el activo guardado.
func TestProjectsMarkTheServedProjectAndNotTheHubActiveOne(t *testing.T) {
	t.Parallel()
	one, two := newProjectDir(t, "uno"), newProjectDir(t, "dos")
	router, mgr, hubPath := newPrefsServer(t, one)
	records := registerActive(t, mgr, one, two)
	before, err := os.ReadFile(hubPath)
	if err != nil {
		t.Fatal(err)
	}

	got := projectSelector(t, router)
	if got.ActiveWorkspace != records[0].ID {
		t.Errorf("active_workspace = %q, quiero el proyecto servido %q (el activo del hub es %q)", got.ActiveWorkspace, records[0].ID, records[1].ID)
	}
	if len(got.Projects) != 2 {
		t.Errorf("proyectos = %d, quiero 2", len(got.Projects))
	}
	if after, err := os.ReadFile(hubPath); err != nil || string(after) != string(before) {
		t.Errorf("consultar la lista cambió el hub (err=%v):\n%s", err, after)
	}

	// Cambiar de proyecto desde el selector sigue moviendo los dos: el servido y el del hub.
	if rr := request(router, http.MethodPost, "/api/projects/switch", `{"id":`+quoteJSON(records[1].ID)+`}`); rr.Code != http.StatusOK {
		t.Fatalf("POST /api/projects/switch = %d: %s", rr.Code, rr.Body.String())
	}
	if got := projectSelector(t, router); got.ActiveWorkspace != records[1].ID {
		t.Errorf("tras el cambio active_workspace = %q, quiero %q", got.ActiveWorkspace, records[1].ID)
	}
	if active, err := mgr.GetActive(); err != nil || active.ID != records[1].ID {
		t.Errorf("tras el cambio el activo del hub = %+v (err=%v), quiero %q", active, err, records[1].ID)
	}
}

// Una carpeta servida que no está en el hub no marca ningún proyecto.
func TestProjectsMarkNothingWhenTheServedFolderIsNotRegistered(t *testing.T) {
	t.Parallel()
	router, mgr, _ := newPrefsServer(t, newProjectDir(t, "sin-registrar"))
	registerActive(t, mgr, newProjectDir(t, "otro"))

	if got := projectSelector(t, router); got.ActiveWorkspace != "" {
		t.Errorf("active_workspace = %q, quiero vacío", got.ActiveWorkspace)
	}
}

// Inicio y Ecosistema descartan un diagnóstico cuyo `project` no sea la ruta del proyecto marcado
// (core/overview.js): con el activo del hub rechazaban el del proyecto que se ve.
func TestDoctorReportBelongsToTheMarkedProject(t *testing.T) {
	t.Parallel()
	one, two := newProjectDir(t, "uno"), newProjectDir(t, "dos")
	mgr, err := hub.NewManager(t.TempDir() + "/workspaces.json")
	if err != nil {
		t.Fatal(err)
	}
	registerActive(t, mgr, one, two)
	svc := NewServiceWithHub(one, mgr)
	newDoctorProbe(svc)
	router := NewServer(svc).Router()

	rr := request(router, http.MethodGet, "/api/ecosystem/doctor", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/ecosystem/doctor = %d: %s", rr.Code, rr.Body.String())
	}
	var report DoctorReport
	if err := json.Unmarshal(rr.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	got, marked := projectSelector(t, router), ""
	for _, p := range got.Projects {
		if p.ID == got.ActiveWorkspace {
			marked = p.Path
		}
	}
	if marked != report.Project {
		t.Errorf("el panel compara el diagnóstico de %q con el proyecto marcado %q y lo rechaza", report.Project, marked)
	}
}
