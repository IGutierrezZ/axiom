package sddstatus

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-22: mientras axiom.yaml siga sin seguimiento en su repositorio git, el status lo avisa en
// notes, sin bloquear nada.
func TestStatusNotesAnUnversionedConfig(t *testing.T) {
	ws := embeddedWithDeclaration(t, "")
	workspacetest.InitGit(t, ws.Master)
	commitReadme(t, ws.Master)

	status, err := Resolve(ResolveOptions{CWD: ws.Master, ChangeName: "demo"})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	found := false
	for _, note := range status.Notes {
		if strings.Contains(note, "axiom.yaml") && strings.Contains(note, "no está versionado") {
			found = true
		}
	}
	if !found {
		t.Errorf("faltaba el aviso de axiom.yaml sin versionar en notes: %q", status.Notes)
	}
}

// commitReadme da historia al repositorio (un commit con README.md), como un repositorio real: sin
// índice no hay seguimiento que leer.
func commitReadme(t *testing.T, dir string) {
	t.Helper()
	workspacetest.WriteFile(t, filepath.Join(dir, "README.md"), "# proyecto\n")
	for _, args := range [][]string{{"add", "README.md"}, {"commit", "-q", "-m", "inicial"}} {
		full := append([]string{"-C", dir, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false"}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}
