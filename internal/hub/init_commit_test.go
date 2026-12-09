package hub

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v en %s: %v\n%s", args, dir, err, output)
	}
	return strings.TrimSpace(string(output))
}

// H-22: el alta multirepo confirma en local el axiom.yaml que escribe en el repositorio de specs,
// para que viaje por git con lo que se publique después, y deja el push a la persona.
func TestInitCommitsTheNewConfigInTheSpecsRepository(t *testing.T) {
	requireGit(t)
	master := filepath.Join(t.TempDir(), "maestra")
	specs := newGitRepository(t, filepath.Join(master, "repo-specs"))

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if log := gitOutput(t, specs, "log", "--format=%s", "--", "axiom.yaml"); log == "" {
		t.Fatal("axiom.yaml no se confirmó en el repositorio de specs")
	}
	if status := gitOutput(t, specs, "status", "--porcelain", "--", "axiom.yaml"); status != "" {
		t.Errorf("axiom.yaml debía quedar confirmado y limpio: %q", status)
	}
	if !notesContain(res.Notes, "git -C") || !notesContain(res.Notes, "push") {
		t.Errorf("la nota debía dejar el push a la persona con la orden: %q", res.Notes)
	}
}

// H-22: el commit solo lleva axiom.yaml: lo que la persona ya tenía preparado sigue preparado.
func TestInitCommitsOnlyTheConfig(t *testing.T) {
	requireGit(t)
	project := newGitRepository(t, filepath.Join(t.TempDir(), "proyecto"))
	if err := os.WriteFile(filepath.Join(project, "otro.txt"), []byte("preparado\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, project, "add", "otro.txt")

	if _, err := NewInitializer(nil, nil).Init(InitOptions{Path: project, Name: "Mono"}); err != nil {
		t.Fatalf("Init falló: %v", err)
	}
	if files := gitOutput(t, project, "show", "--name-only", "--format=", "HEAD"); files != "axiom.yaml" {
		t.Errorf("el commit del alta debía llevar solo axiom.yaml y lleva %q", files)
	}
	if staged := gitOutput(t, project, "diff", "--cached", "--name-only"); staged != "otro.txt" {
		t.Errorf("otro.txt debía seguir preparado; preparado ahora: %q", staged)
	}
}

// H-22: fuera de git no hay nada que confirmar ni nota de commit.
func TestInitOutsideGitDoesNotCommit(t *testing.T) {
	project := filepath.Join(t.TempDir(), "proyecto")
	skipInsideGit(t, project)

	res, err := NewInitializer(nil, nil).Init(InitOptions{Path: project, Name: "Mono"})
	if err != nil {
		t.Fatalf("Init falló: %v", err)
	}
	if notesContain(res.Notes, "Se ha confirmado") || notesContain(res.Notes, "No se pudo confirmar") {
		t.Errorf("fuera de git no hay commit: %q", res.Notes)
	}
}
