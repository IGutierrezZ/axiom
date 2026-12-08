package hub

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-31 (prov:WEB:3): un multirepo cuya carpeta maestra solo tiene el puntero .axiom-workspace está
// configurado en todas las lecturas del catálogo, no solo cuando la maestra tiene axiom.yaml.
func TestWorkspaceBehindAPointerIsConfigured(t *testing.T) {
	ws := workspacetest.Canonical(t)
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	rec, err := mgr.Register(ws.Master, "Canónico", "multirepo")
	if err != nil {
		t.Fatal(err)
	}
	check := func(what string, configured bool) {
		t.Helper()
		if !configured {
			t.Errorf("%s: el multirepo con puntero sale «Sin configurar»", what)
		}
	}
	check("Register", rec.IsConfigured)
	list, err := mgr.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("List = %v, %v", list, err)
	}
	check("List", list[0].IsConfigured)
	active, err := mgr.SetActive(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	check("SetActive", active.IsConfigured)
	if active, err = mgr.GetActive(); err != nil {
		t.Fatal(err)
	}
	check("GetActive", active.IsConfigured)
	found, err := mgr.FindWorkspace(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	check("FindWorkspace", found.IsConfigured)
}

// Un puntero roto no cuenta como configuración.
func TestWorkspaceWithABrokenPointerIsNotConfigured(t *testing.T) {
	ws := workspacetest.Canonical(t)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, ".axiom-workspace"), "config: repo-inexistente/axiom.yaml\n")
	if isConfiguredAt(ws.Master) {
		t.Error("un puntero a una configuración inexistente no es un proyecto configurado")
	}
	if isConfiguredAt(t.TempDir()) {
		t.Error("una carpeta vacía no es un proyecto configurado")
	}
}
