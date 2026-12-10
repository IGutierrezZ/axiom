package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-150a (RF-WEB-63): sin --path y desde una carpeta sin configurar, `axiom ui` (también con
// --print-url) usa el proyecto activo del hub y lo avisa; con la carpeta configurada o con
// --path no cambia nada ni avisa.
func TestUIBaseDirWarnsWhenItUsesTheActiveHubProject(t *testing.T) {
	active := workspacetest.Embedded(t, ".")
	mgr, err := hub.NewManager(filepath.Join(t.TempDir(), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	rec, err := mgr.Register(active.Master, "Activo", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SetActive(rec.ID); err != nil {
		t.Fatal(err)
	}
	unconfigured := t.TempDir()

	var out bytes.Buffer
	if got := uiBaseDir(&out, ".", unconfigured, mgr); got != active.Master {
		t.Errorf("uiBaseDir = %q; quiero el proyecto activo %q", got, active.Master)
	}
	for _, want := range []string{"[AVISO]", unconfigured, "proyecto activo del hub, Activo", active.Master, "axiom ui --path"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("el aviso no contiene %q:\n%s", want, out.String())
		}
	}

	configured := workspacetest.Embedded(t, ".")
	for name, c := range map[string]struct{ pathFlag, baseDir string }{
		"carpeta configurada": {".", configured.Master},
		"--path explícito":    {unconfigured, unconfigured},
	} {
		out.Reset()
		if got := uiBaseDir(&out, c.pathFlag, c.baseDir, mgr); got != c.baseDir {
			t.Errorf("%s: uiBaseDir = %q; quiero %q", name, got, c.baseDir)
		}
		if out.Len() != 0 {
			t.Errorf("%s: no debe avisar:\n%s", name, out.String())
		}
	}

	out.Reset()
	if got := uiBaseDir(&out, ".", unconfigured, nil); got != unconfigured || out.Len() != 0 {
		t.Errorf("sin hub: uiBaseDir = %q, aviso %q; quiero la carpeta actual y ningún aviso", got, out.String())
	}
}

// H-110 (RF-WEB-62): un puntero .axiom-workspace que no resuelve a un axiom.yaml existente no
// es configuración, así que `axiom ui` desde esa carpeta usa el proyecto activo del hub.
func TestHasWorkspaceConfigIgnoresABrokenPointer(t *testing.T) {
	broken := workspacetest.Canonical(t)
	workspacetest.WriteFile(t, filepath.Join(broken.Master, ".axiom-workspace"), "config: repo-inexistente/axiom.yaml\n")
	if hasWorkspaceConfig(broken.Master) {
		t.Error("una carpeta con un puntero roto no está configurada")
	}
	if valid := workspacetest.Canonical(t); !hasWorkspaceConfig(valid.Master) {
		t.Error("una carpeta con un puntero que resuelve está configurada")
	}
}
