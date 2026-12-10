package dashboard

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// La carpeta maestra de un multirepo clonado solo tiene el puntero: el autorregistro la incorpora
// con la topología declarada, no con monorepo-embedded.
func TestAutoRegisterDetectsAPointerAndTheDeclaredTopology(t *testing.T) {
	ws := workspacetest.Canonical(t)
	mgr, err := hub.NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	autoRegister(mgr, ws.Master)

	rec, err := mgr.FindWorkspace(ws.Master)
	if err != nil {
		t.Fatalf("la carpeta maestra con puntero no se autorregistró: %v", err)
	}
	if rec.Topology != "multirepo" {
		t.Errorf("topología = %q; quiero multirepo", rec.Topology)
	}
}

// Una carpeta sin configuración no se autorregistra.
func TestAutoRegisterSkipsAnUnconfiguredFolder(t *testing.T) {
	mgr, err := hub.NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	autoRegister(mgr, dir)
	if _, err := mgr.FindWorkspace(dir); err == nil {
		t.Error("una carpeta sin axiom.yaml ni puntero quedó registrada")
	}
}
