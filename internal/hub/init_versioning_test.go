package hub

import (
	"os"
	"path/filepath"
	"testing"
)

// skipInsideGit salta la prueba si dir ya está dentro de un repositorio git: entonces la
// spec sí estaría versionada y el aviso no aplica.
func skipInsideGit(t *testing.T, dir string) {
	t.Helper()
	for current := dir; ; {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			t.Skipf("el directorio temporal %s está dentro de un repositorio git", dir)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return
		}
		current = parent
	}
}

// H-02: un alta multirepo que deja la spec en una carpeta que no está en ningún repositorio
// git lo avisa: la spec quedaría fuera de git y nadie más la vería.
func TestInitMultirepoWarnsWhenTheSpecIsNotVersioned(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	skipInsideGit(t, master)

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if !notesContain(res.Notes, "no está en ningún repositorio git") {
		t.Errorf("faltaba el aviso de spec sin versionar en las notas: %q", res.Notes)
	}
}

// H-02: con el repositorio de specs propio ya versionado no hay aviso.
func TestInitMultirepoDoesNotWarnWhenTheSpecsRepositoryIsVersioned(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	if err := os.MkdirAll(filepath.Join(master, "repo-specs", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if notesContain(res.Notes, "no está en ningún repositorio git") {
		t.Errorf("con el repositorio de specs versionado no debía avisarse: %q", res.Notes)
	}
}
