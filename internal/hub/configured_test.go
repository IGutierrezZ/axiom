package hub

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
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

// Un proyecto clonado se registra con lo que declara su axiom.yaml: la topología propuesta no
// manda sobre la declarada y, sin nombre, se usa workspace.name.
func TestRegisterTakesTopologyAndNameFromTheDeclaredConfig(t *testing.T) {
	ws := workspacetest.Canonical(t)
	loc, err := workspace.LocateAt(ws.Master)
	if err != nil || loc.Config == nil {
		t.Fatalf("el fixture canónico no resuelve su configuración: %v", err)
	}
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	rec, err := mgr.Register(ws.Master, "", "monorepo-embedded")
	if err != nil {
		t.Fatal(err)
	}
	if want := string(loc.Config.Workspace.Topology); rec.Topology != want {
		t.Errorf("topología = %q; quiero la declarada %q", rec.Topology, want)
	}
	if want := loc.Config.Workspace.Name; want != "" && rec.Name != want {
		t.Errorf("nombre = %q; quiero workspace.name %q", rec.Name, want)
	}

	rec, err = mgr.Register(ws.Master, "Local", "monorepo-embedded")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Name != "Local" {
		t.Errorf("un nombre explícito se conserva: nombre = %q", rec.Name)
	}
}

// H-120: la auto-alta del panel (Register sin nombre) no pisa el nombre que la persona dio al
// proyecto en el hub; solo sustituye el nombre de la carpeta, que es el valor por defecto.
func TestAutoRegisterKeepsACustomHubName(t *testing.T) {
	ws := workspacetest.Canonical(t)
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.Register(ws.Master, "Mi proyecto", ""); err != nil {
		t.Fatal(err)
	}
	rec, err := mgr.Register(ws.Master, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Name != "Mi proyecto" {
		t.Errorf("la auto-alta pisó el nombre del hub: nombre = %q; quiero %q", rec.Name, "Mi proyecto")
	}
	if list, err := mgr.List(); err != nil || len(list) != 1 || list[0].Name != "Mi proyecto" {
		t.Errorf("el registro guardado debe conservar el nombre: %+v, %v", list, err)
	}

	// Un nombre explícito sigue mandando.
	if rec, err = mgr.Register(ws.Master, "Otro", ""); err != nil {
		t.Fatal(err)
	}
	if rec.Name != "Otro" {
		t.Errorf("un nombre explícito debe sustituir al anterior: nombre = %q", rec.Name)
	}
}

// H-120: una entrada que solo tiene el nombre de la carpeta (el valor por defecto de un alta
// anterior) pasa a workspace.name en la siguiente alta sin nombre.
func TestAutoRegisterReplacesTheFolderName(t *testing.T) {
	ws := workspacetest.Canonical(t)
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.Register(ws.Master, filepath.Base(ws.Master), ""); err != nil {
		t.Fatal(err)
	}
	rec, err := mgr.Register(ws.Master, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Name != "ejemplo-canonico" {
		t.Errorf("nombre = %q; quiero workspace.name %q en lugar del de la carpeta", rec.Name, "ejemplo-canonico")
	}
}

// H-151c: `axiom init` sin --name sobre un axiom.yaml adoptado registra workspace.name, no el
// nombre de la carpeta; con --name manda el explícito.
func TestInitWithoutNameRegistersTheDeclaredName(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	if filepath.Base(ws.Master) == "ejemplo-embebido" {
		t.Fatal("la carpeta del fixture no debe llamarse como workspace.name")
	}
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}

	res, err := NewInitializer(mgr, nil).Init(InitOptions{Path: ws.Master})
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if res.Record.Name != "ejemplo-embebido" {
		t.Errorf("init sin --name: nombre = %q; quiero workspace.name %q", res.Record.Name, "ejemplo-embebido")
	}

	res, err = NewInitializer(nil, nil).Init(InitOptions{Path: ws.Master})
	if err != nil {
		t.Fatalf("Init sin hub: %v", err)
	}
	if res.Record.Name != "ejemplo-embebido" {
		t.Errorf("init sin hub ni --name: nombre = %q; quiero workspace.name", res.Record.Name)
	}

	res, err = NewInitializer(mgr, nil).Init(InitOptions{Path: ws.Master, Name: "Local"})
	if err != nil {
		t.Fatalf("Init con --name: %v", err)
	}
	if res.Record.Name != "Local" {
		t.Errorf("init con --name: nombre = %q; quiero %q", res.Record.Name, "Local")
	}
}

// Sin configuración efectiva el alta conserva la topología propuesta.
func TestRegisterWithoutConfigKeepsTheProposedTopology(t *testing.T) {
	mgr, err := NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := mgr.Register(t.TempDir(), "Sin config", "multirepo")
	if err != nil {
		t.Fatal(err)
	}
	if rec.Topology != "multirepo" {
		t.Errorf("topología = %q; quiero la propuesta", rec.Topology)
	}
}
