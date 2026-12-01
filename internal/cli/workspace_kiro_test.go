package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
)

// Las pruebas de este fichero cubren Kiro (IDE y CLI) con --scope workspace: todo
// lo que Axiom escribe va a <proyecto>/.kiro, que leen los dos, y no se toca
// ~/.kiro ni nada más de HOME.

func TestRunInstallWorkspaceKiroStaysInTheProject(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	home, workspace, _ := footprintEnv(t)
	seedFootprintHome(t, home)
	before := homeSnapshotWithoutState(t, home)

	if _, err := RunInstall([]string{"--scope", "workspace", "--agent", "kiro"}, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}

	steering, err := os.ReadFile(filepath.Join(workspace, ".kiro", "steering", "axiom.md"))
	if err != nil {
		t.Fatalf("falta .kiro/steering/axiom.md: %v", err)
	}
	if strings.HasPrefix(string(steering), "---") || !strings.Contains(string(steering), "<!-- axiom:sdd-orchestrator -->") {
		t.Errorf("el steering de Axiom debe llevar el orquestador y ningún front matter")
	}
	for _, rel := range []string{
		filepath.Join(".kiro", "agents", "sdd-apply.md"),
		filepath.Join(".kiro", "agents", "jd-judge-a.md"),
		filepath.Join(".kiro", "skills", "sdd-init", "SKILL.md"),
		filepath.Join(".kiro", "hooks", "axiom-skill-registry.json"),
	} {
		if _, err := os.Stat(filepath.Join(workspace, rel)); err != nil {
			t.Errorf("falta %s: %v", rel, err)
		}
	}
	agent, _ := os.ReadFile(filepath.Join(workspace, ".kiro", "agents", "sdd-apply.md"))
	if strings.Contains(string(agent), "~/.kiro") || !strings.Contains(string(agent), ".kiro/skills/sdd-apply/SKILL.md") {
		t.Errorf("los agentes del proyecto deben leer las skills de .kiro/skills del proyecto")
	}
	if mcp, _ := readJSONObject(t, filepath.Join(workspace, ".kiro", "settings", "mcp.json"))["mcpServers"].(map[string]any); mcp["engram"] == nil {
		t.Errorf("falta mcpServers.engram en .kiro/settings/mcp.json: %v", mcp)
	}
	assertNothingUnder(t, workspace, "AGENTS.md")
	assertSameTree(t, "home", before, homeSnapshotWithoutState(t, home))
}

// Desinstalar Kiro del proyecto lo deja como estaba: se conservan el steering, los
// hooks, los servidores MCP y el AGENTS.md del equipo.
func TestUninstallWorkspaceKiroKeepsTheTeamsContent(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	home, workspace, _ := footprintEnv(t)
	seedFootprintHome(t, home)
	seed := map[string]string{
		"AGENTS.md": "# Reglas del equipo\n",
		filepath.Join(".kiro", "steering", "equipo.md"): "---\ninclusion: always\n---\nUsa Go 1.27.\n",
		filepath.Join(".kiro", "hooks", "lint.json"):    `{"version":"v1","hooks":[{"name":"lint","trigger":"PostFileSave","action":{"type":"command","command":"make lint"}}]}`,
		filepath.Join(".kiro", "settings", "mcp.json"):  `{"mcpServers":{"mi-servidor":{"command":"node","args":["s.js"]}}}`,
		filepath.Join(".kiro", "agents", "revisor.md"):  "---\nname: revisor\ndescription: Revisor del equipo\n---\nRevisa.\n",
	}
	for rel, content := range seed {
		mustWriteFile(t, filepath.Join(workspace, rel), []byte(content))
	}

	if _, err := RunInstall([]string{"--scope", "workspace", "--agent", "kiro"}, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	runWorkspaceUninstall(t, "--all", "--scope", "workspace")

	want := make([]string, 0, len(seed))
	for rel := range seed {
		want = append(want, filepath.ToSlash(rel))
	}
	sort.Strings(want)
	if got := workspaceFileList(t, workspace); !slices.Equal(got, want) {
		t.Fatalf("el proyecto no quedó como antes de instalar.\nahora: %v\nantes: %v", got, want)
	}
	for rel, content := range seed {
		if filepath.Ext(rel) != ".json" {
			if got, _ := os.ReadFile(filepath.Join(workspace, rel)); string(got) != content {
				t.Errorf("%s cambió:\n%s", rel, got)
			}
			continue
		}
		var expected any
		if err := json.Unmarshal([]byte(content), &expected); err != nil {
			t.Fatal(err)
		}
		if got := parsedWorkspaceFile(t, filepath.Join(workspace, rel)); !reflect.DeepEqual(got, expected) {
			t.Errorf("%s no quedó como antes:\nahora %v\nantes %v", rel, got, expected)
		}
	}
}
