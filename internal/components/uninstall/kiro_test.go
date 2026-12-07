package uninstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/components/sdd"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

func installKiroSDD(t *testing.T, home string) agents.Adapter {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentKiro)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdd.Inject(home, adapter, ""); err != nil {
		t.Fatalf("sdd.Inject(kiro): %v", err)
	}
	return adapter
}

// Desinstalar Kiro retira el fichero de hooks propio de Axiom y conserva los hooks
// de la persona en la misma carpeta.
func TestUninstallKiroRemovesItsHooksFileAndKeepsTheUsers(t *testing.T) {
	home := copilotHome(t)
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentKiro)}}); err != nil {
		t.Fatal(err)
	}
	adapter := installKiroSDD(t, home)
	ours := sdd.KiroSkillRegistryHooksFile(adapter, home)
	theirs := filepath.Join(filepath.Dir(ours), "lint-on-save.json")
	if err := os.WriteFile(theirs, []byte(`{"version":"v1","hooks":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := newCopilotService(t, home).PartialUninstall([]model.AgentID{model.AgentKiro}, allManagedComponents); err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	if exists(ours) {
		t.Errorf("%s sigue en pie", ours)
	}
	if !exists(theirs) {
		t.Errorf("la desinstalación borró el hook de la persona %s", theirs)
	}
}

// Desinstalar Kiro en global retira de ~/.kiro todo lo que Axiom escribió (steering,
// agentes, skills, hook y servidores MCP) y deja intacto lo de la persona.
func TestUninstallKiroGlobalRemovesWhatAxiomInstalled(t *testing.T) {
	home := copilotHome(t)
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentKiro)}}); err != nil {
		t.Fatal(err)
	}
	kiroDir := filepath.Join(home, ".kiro")
	users := map[string]string{
		filepath.Join("steering", "mio.md"):        "Prefiero respuestas cortas.\n",
		filepath.Join("agents", "revisor.md"):      "---\nname: revisor\ndescription: Mío\n---\nRevisa.\n",
		filepath.Join("skills", "mia", "SKILL.md"): "---\nname: mia\ndescription: Mía\n---\n",
		filepath.Join("hooks", "lint.json"):        `{"version":"v1","hooks":[]}`,
	}
	for rel, content := range users {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(kiroDir, rel)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(kiroDir, rel), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mcpPath := filepath.Join(kiroDir, "settings", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(mcpPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mcpPath, []byte(`{"mcpServers":{"mio":{"command":"node","args":["s.js"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	adapter := installCopilot(t, home, model.AgentKiro)
	for _, path := range []string{adapter.SystemPromptFile(home), filepath.Join(adapter.SubAgentsDir(home), "sdd-apply.md"), filepath.Join(adapter.SkillsDir(home), "sdd-init", "SKILL.md"), sdd.KiroSkillRegistryHooksFile(adapter, home)} {
		if !exists(path) {
			t.Fatalf("la instalación no dejó %s", path)
		}
	}

	if _, err := newCopilotService(t, home).PartialUninstall([]model.AgentID{model.AgentKiro}, allManagedComponents); err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}

	for _, path := range []string{adapter.SystemPromptFile(home), filepath.Join(adapter.SubAgentsDir(home), "sdd-apply.md"), filepath.Join(adapter.SubAgentsDir(home), "jd-judge-a.md"), filepath.Join(adapter.SkillsDir(home), "sdd-init"), sdd.KiroSkillRegistryHooksFile(adapter, home)} {
		if exists(path) {
			t.Errorf("%s sigue en pie", path)
		}
	}
	for rel, content := range users {
		if got, err := os.ReadFile(filepath.Join(kiroDir, rel)); err != nil || string(got) != content {
			t.Errorf("%s de la persona cambió o desapareció: %q, %v", rel, got, err)
		}
	}
	raw, err := os.ReadFile(mcpPath)
	if err != nil {
		t.Fatalf("mcp.json desapareció con el servidor de la persona dentro: %v", err)
	}
	if text := string(raw); strings.Contains(text, "engram") || strings.Contains(text, "context7") || !strings.Contains(text, `"mio"`) {
		t.Errorf("mcp.json debe conservar solo el servidor de la persona:\n%s", text)
	}
}

// Un fichero de hooks de Axiom que la persona editó se conserva con un aviso.
func TestUninstallKiroKeepsAnEditedHooksFile(t *testing.T) {
	home := copilotHome(t)
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentKiro)}}); err != nil {
		t.Fatal(err)
	}
	adapter := installKiroSDD(t, home)
	ours := sdd.KiroSkillRegistryHooksFile(adapter, home)
	edited := strings.Replace(string(sdd.KiroSkillRegistryHooksJSON()), `"timeout": 30`, `"timeout": 90`, 1)
	if err := os.WriteFile(ours, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := newCopilotService(t, home).PartialUninstall([]model.AgentID{model.AgentKiro}, allManagedComponents)
	if err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	if !exists(ours) {
		t.Fatalf("se borró un fichero de hooks que la persona había editado")
	}
	found := false
	for _, action := range result.ManualActions {
		if strings.Contains(action, ours) {
			found = true
		}
	}
	if !found {
		t.Errorf("no hay aviso del fichero conservado: %v", result.ManualActions)
	}
}
