package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

func exclusionsGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false"}, args...)
	command := exec.Command("git", full...)
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// H-159: tras `setup` (instalación de proyecto) y `sync` en un proyecto ajeno, `git status` no
// muestra nada de lo que Axiom ha escrito en la raíz. El opencode.json que versiona el equipo no se
// excluye: sale como modificado, no como oculto.
func TestWorkspaceInstallAndSyncLeaveNothingUntrackedInAForeignProject(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	home, workspace, _ := footprintEnv(t)
	seedFootprintHome(t, home)
	exclusionsGit(t, workspace, "init", "-q")
	mustWriteFile(t, filepath.Join(workspace, "opencode.json"), []byte("{\n  \"theme\": \"tokyonight\"\n}\n"))
	exclusionsGit(t, workspace, "add", "--", "opencode.json")
	exclusionsGit(t, workspace, "commit", "-q", "-m", "equipo")

	if _, err := RunInstall([]string{"--scope", "workspace", "--agent", "opencode", "--agent", "claude-code"}, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	assertNoUntracked(t, workspace, "tras la instalación")

	selection := model.Selection{
		Agents:     []model.AgentID{model.AgentOpenCode, model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentEngram, model.ComponentPersona, model.ComponentSDD, model.ComponentSkills},
		Skills:     []model.SkillID{model.SkillGoTesting},
	}
	if _, err := RunSyncWithSelectionScoped(home, workspace, ScopeWorkspace, selection); err != nil {
		t.Fatalf("sync: %v", err)
	}
	assertNoUntracked(t, workspace, "tras el sync")

	exclude, err := os.ReadFile(filepath.Join(workspace, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(exclude), "/opencode.json") {
		t.Errorf("el opencode.json versionado no debe excluirse:\n%s", exclude)
	}
	if !strings.Contains(exclusionsGit(t, workspace, "status", "--porcelain"), "opencode.json") {
		t.Error("el opencode.json versionado debe seguir viéndose como modificado")
	}
}

// En ámbito global (sin raíz de proyecto) o con la raíz en HOME no se toca ningún info/exclude.
func TestExcludeRegeneratedWorkspaceFilesSkipsGlobalAndHome(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}
	home := t.TempDir()
	exclusionsGit(t, home, "init", "-q")
	exclude := filepath.Join(home, ".git", "info", "exclude")
	before, _ := os.ReadFile(exclude)
	path := filepath.Join(home, ".mcp.json")
	mustWriteFile(t, path, []byte("{}\n"))

	excludeRegeneratedWorkspaceFiles(home, "", []string{path})
	excludeRegeneratedWorkspaceFiles(home, home, []string{path})

	if after, _ := os.ReadFile(exclude); string(after) != string(before) {
		t.Errorf("info/exclude cambió:\n%s", after)
	}
}

func assertNoUntracked(t *testing.T, workspace, when string) {
	t.Helper()
	status := exclusionsGit(t, workspace, "status", "--porcelain", "--untracked-files=all")
	for _, line := range strings.Split(status, "\n") {
		if strings.HasPrefix(line, "??") {
			t.Errorf("%s quedan ficheros sin versionar que Axiom escribió:\n%s", when, status)
			return
		}
	}
}
