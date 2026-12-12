package skillregistry

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func atlGitIgnored(t *testing.T, dir, path string) bool {
	t.Helper()
	return exec.Command("git", "-C", dir, "check-ignore", "-q", path).Run() == nil
}

// H-159: dentro de un repositorio git, `.atl/` se excluye en `.git/info/exclude` y el `.gitignore`
// del equipo no se crea ni se toca; repetirlo no cambia nada.
func TestEnsureATLIgnoredInGitUsesInfoExcludeAndLeavesGitignoreAlone(t *testing.T) {
	cwd := newGitRepo(t)
	exclude := filepath.Join(cwd, ".git", "info", "exclude")

	for i := 0; i < 2; i++ {
		if err := EnsureATLIgnored(cwd); err != nil {
			t.Fatalf("EnsureATLIgnored() #%d = %v", i+1, err)
		}
	}

	if _, err := os.Stat(filepath.Join(cwd, ".gitignore")); !os.IsNotExist(err) {
		t.Errorf("no debe crearse .gitignore en un repositorio git; stat = %v", err)
	}
	if !atlGitIgnored(t, cwd, RegistryRelPath) || !atlGitIgnored(t, cwd, CacheRelPath) {
		t.Error("git debe ignorar el índice y su caché")
	}
	data, err := os.ReadFile(exclude)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "\n/.atl/\n") != 1 {
		t.Errorf("info/exclude debe tener /.atl/ una sola vez:\n%s", data)
	}
}

// Si el `.gitignore` ya cubre `.atl/` (el propio repositorio de Axiom), no se escribe nada más.
func TestEnsureATLIgnoredKeepsAnExistingGitignoreRule(t *testing.T) {
	cwd := newGitRepo(t)
	writeSkill(t, filepath.Join(cwd, ".gitignore"), ".atl/\n")
	exclude := filepath.Join(cwd, ".git", "info", "exclude")
	before, _ := os.ReadFile(exclude)

	if err := EnsureATLIgnored(cwd); err != nil {
		t.Fatalf("EnsureATLIgnored() = %v", err)
	}

	if after, _ := os.ReadFile(exclude); string(after) != string(before) {
		t.Errorf("info/exclude no debe cambiar:\n%s", after)
	}
	if got, _ := os.ReadFile(filepath.Join(cwd, ".gitignore")); string(got) != ".atl/\n" {
		t.Errorf(".gitignore = %q, debe quedar igual", got)
	}
}

// Fuera de git se conserva el comportamiento: la regla va al `.gitignore`.
func TestEnsureATLIgnoredOutsideGitKeepsTheGitignoreRule(t *testing.T) {
	cwd := t.TempDir()

	if err := EnsureATLIgnored(cwd); err != nil {
		t.Fatalf("EnsureATLIgnored() = %v", err)
	}

	got, err := os.ReadFile(filepath.Join(cwd, ".gitignore"))
	if err != nil || !strings.Contains(string(got), atlIgnoreEntry+"\n") {
		t.Errorf(".gitignore = %q, %v; quiero la regla de .atl/", got, err)
	}
}
