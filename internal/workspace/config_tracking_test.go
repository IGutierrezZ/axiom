package workspace_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

func trackingGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// H-22: TrackConfig dice si axiom.yaml está sin seguimiento en su repositorio git, y el aviso
// nombra el fichero, el repositorio y la continuación.
func TestTrackConfigReportsAnUntrackedConfig(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.InitGit(t, ws.Master)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "README.md"), "# proyecto\n")
	trackingGit(t, ws.Master, "add", "README.md")
	trackingGit(t, ws.Master, "commit", "-q", "-m", "inicial")
	config := filepath.Join(ws.Master, "axiom.yaml")

	tracking, ok := workspace.TrackConfig(config)
	if !ok || !tracking.Untracked {
		t.Fatalf("axiom.yaml sin seguimiento: tracking = %+v, ok = %v", tracking, ok)
	}
	warning := workspace.UntrackedConfigWarning(tracking)
	for _, want := range []string{"axiom.yaml", "no está versionado", "git -C", "push"} {
		if !strings.Contains(warning, want) {
			t.Errorf("el aviso no contiene %q: %s", want, warning)
		}
	}

	trackingGit(t, ws.Master, "add", "axiom.yaml")
	trackingGit(t, ws.Master, "commit", "-q", "-m", "config")
	if tracking, ok := workspace.TrackConfig(config); !ok || tracking.Untracked {
		t.Errorf("axiom.yaml confirmado: tracking = %+v, ok = %v", tracking, ok)
	}
}

// H-22: fuera de git no hay seguimiento que leer.
func TestTrackConfigOutsideGitIsNotApplicable(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	if err := exec.Command("git", "-C", ws.Master, "rev-parse").Run(); err == nil {
		t.Skip("el directorio temporal está dentro de un repositorio git")
	}
	if _, ok := workspace.TrackConfig(filepath.Join(ws.Master, "axiom.yaml")); ok {
		t.Error("fuera de git TrackConfig no aplica")
	}
}
