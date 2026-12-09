package cli

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-22: mientras axiom.yaml siga sin seguimiento en su repositorio git, doctor lo avisa.
func TestDoctorWarnsAboutAnUnversionedConfig(t *testing.T) {
	stubDoctorWorld(t)
	home := t.TempDir()
	t.Chdir(t.TempDir())
	ws := workspacetest.Embedded(t, ".")
	workspacetest.InitGit(t, ws.Master)
	// Un repositorio con historia, como uno real: sin índice no hay seguimiento que leer.
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "README.md"), "# proyecto\n")
	for _, args := range [][]string{{"add", "README.md"}, {"commit", "-q", "-m", "inicial"}} {
		full := append([]string{"-C", ws.Master, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false"}, args...)
		if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"), "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\n")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: ws.Master})

	r, ok := got[doctor.CheckProjectConfigVersioned]
	if !ok || r.Status != doctor.StatusWarn || r.Remedy == nil {
		t.Fatalf("config sin versionar = %+v (presente %v), se esperaba un aviso con remedio", r, ok)
	}
}
