package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// H-11: init deja el proyecto como activo del hub y lo dice con claridad: qué proyecto queda
// activo, cuál lo era, que `axiom ui` sin --path abrirá el nuevo y cómo volver al anterior.
func TestInitSaysClearlyWhichProjectBecomesActive(t *testing.T) {
	manager, project := prefsHub(t)
	registrationConsole(t, false, nil)
	previous := filepath.Join(filepath.Dir(project), "anterior")
	if err := os.MkdirAll(previous, 0o755); err != nil {
		t.Fatal(err)
	}
	rec, err := manager.RegisterWithWorktreePrefs(previous, "anterior", "monorepo-embedded", hub.WorktreePrefs{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.SetActive(rec.ID); err != nil {
		t.Fatal(err)
	}

	code, out := initProject(t, "--path", project, "--name", "nuevo")

	if code != 0 {
		t.Fatalf("init salió con %d:\n%s", code, out)
	}
	for _, want := range []string{"Proyecto activo del hub: nuevo", "antes: anterior", "`axiom ui` sin --path abrirá este proyecto", "axiom project switch " + rec.ID} {
		if !strings.Contains(out, want) {
			t.Errorf("la salida no contiene %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "[ACTIVO]") {
		t.Errorf("la marca ambigua [ACTIVO] debía sustituirse por el texto claro:\n%s", out)
	}
}

// H-11: sin proyecto activo anterior no se ofrece volver a ninguno.
func TestInitWithoutAPreviousActiveProjectOnlySaysWhichOneIsActive(t *testing.T) {
	_, project := prefsHub(t)
	registrationConsole(t, false, nil)

	code, out := initProject(t, "--path", project, "--name", "nuevo")

	if code != 0 {
		t.Fatalf("init salió con %d:\n%s", code, out)
	}
	if !strings.Contains(out, "Proyecto activo del hub: nuevo") {
		t.Errorf("faltaba el proyecto activo:\n%s", out)
	}
	if strings.Contains(out, "antes:") || strings.Contains(out, "axiom project switch") {
		t.Errorf("sin proyecto anterior no se ofrece volver:\n%s", out)
	}
}
