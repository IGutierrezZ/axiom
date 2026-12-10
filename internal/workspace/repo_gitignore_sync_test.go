package workspace

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// H-133: `axiom sync --scope=workspace` en el checkout principal escribe en la raíz las skills de
// proyecto de Codex (.agents/skills/) y la configuración y el marcador del agente por defecto de
// OpenCode. El .gitignore versionado los ignora, para que no queden sin seguimiento (y `axiom
// version` no salga `+dirty`), sin ocultar ficheros con esos nombres fuera de la raíz. Se prueba
// con `git check-ignore` en un repositorio temporal que lleva una copia del .gitignore real.
func TestRepoGitignoreIgnoresWorkspaceSyncOutput(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", ".gitignore"))
	if err != nil {
		t.Fatalf("leer el .gitignore del repositorio: %v", err)
	}
	repo := t.TempDir()
	gitIn := func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		return cmd.Run()
	}
	if err := gitIn("init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		".agents/skills/sdd-apply/SKILL.md",
		".agents/tasks/plan.md",
		"opencode.json",
		".axiom-default-agent.json",
	} {
		if err := gitIn("check-ignore", "-q", "--", rel); err != nil {
			t.Errorf("git no ignora %s, que escribe `axiom sync` en la raíz", rel)
		}
	}
	for _, rel := range []string{"internal/agents/opencode/testdata/opencode.json", "AGENTS.md", "odd/tasks/x.md"} {
		if err := gitIn("check-ignore", "-q", "--", rel); err == nil {
			t.Errorf("git ignora %s, que no es salida de `axiom sync` en la raíz", rel)
		}
	}
}
