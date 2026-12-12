package hub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mkGitEntry crea una entrada `.git` (directorio) en dir: basta para que la carpeta cuente como raíz
// de un repositorio en las comprobaciones que solo leen ficheros.
func mkGitEntry(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// H-174: el alta de 1 clic del panel registra un monorepo sin preguntar; una carpeta maestra con
// repositorios git dentro, o fuera de git, no la admite.
func TestQuickInitProblemRejectsMasterFoldersAndFoldersOutsideGit(t *testing.T) {
	t.Parallel()
	master := filepath.Join(t.TempDir(), "maestra")
	mkGitEntry(t, filepath.Join(master, "Repo.Specs"))
	mkGitEntry(t, filepath.Join(master, "Repo.App"))
	if got := QuickInitProblem(master); !strings.Contains(got, "repositorios git (Repo.App, Repo.Specs)") || !strings.Contains(got, "Añadir proyecto") {
		t.Errorf("carpeta maestra: %q", got)
	}

	// Una raíz git con un repositorio dentro también se manda al formulario (decisión del triaje).
	nested := filepath.Join(t.TempDir(), "con-anidado")
	mkGitEntry(t, nested)
	mkGitEntry(t, filepath.Join(nested, "vendor-repo"))
	if got := QuickInitProblem(nested); !strings.Contains(got, "vendor-repo") {
		t.Errorf("raíz git con repositorio dentro: %q", got)
	}

	outside := filepath.Join(t.TempDir(), "sin-git")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := QuickInitProblem(outside); !strings.Contains(got, "no está en ningún repositorio git") {
		t.Errorf("carpeta fuera de git: %q", got)
	}
}

func TestQuickInitProblemAcceptsARepositoryAndASubfolderOfOne(t *testing.T) {
	t.Parallel()
	repo := filepath.Join(t.TempDir(), "repo")
	mkGitEntry(t, repo)
	sub := filepath.Join(repo, "paquetes", "web")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{repo, sub} {
		if got := QuickInitProblem(dir); got != "" {
			t.Errorf("QuickInitProblem(%s) = %q, quiero vacío", dir, got)
		}
	}
}

// La tarjeta de bienvenida lee el motivo de la detección de la carpeta sin configurar.
func TestDetectReportsTheQuickInitProblem(t *testing.T) {
	t.Parallel()
	master := filepath.Join(t.TempDir(), "maestra")
	mkGitEntry(t, filepath.Join(master, "Repo.App"))
	got, err := NewDetector().Detect(master)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got.QuickInitProblem, "Repo.App") {
		t.Errorf("QuickInitProblem = %q", got.QuickInitProblem)
	}
}
