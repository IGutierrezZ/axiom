package assets

import (
	"io/fs"
	"strings"
	"testing"
)

// kiroReadOnlyAgents son los agentes de Kiro que no pueden escribir ficheros ni
// ejecutar shell: los jueces de Judgment Day (RF-ORQ-16) y el recolector de
// investigación, que en Cursor es readonly.
var kiroReadOnlyAgents = map[string]bool{
	"jd-judge-a.md":   true,
	"jd-judge-b.md":   true,
	"sdd-research.md": true,
}

// TestKiroAgentsUseTheCurrentKiroSchema fija el contrato de los agentes de Kiro
// (IDE 1.0 y CLI V3, https://kiro.dev/docs/custom-agents/configuration-reference/):
// front matter con tools e includeMcpJson, sin modelo fijo, sin los campos de
// Kiro CLI 2.x y sin la herramienta subagent (una fase no delega).
func TestKiroAgentsUseTheCurrentKiroSchema(t *testing.T) {
	entries, err := fs.ReadDir(FS, "kiro/agents")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{
		"sdd-init.md": true, "sdd-explore.md": true, "sdd-propose.md": true, "sdd-research.md": true,
		"sdd-spec.md": true, "sdd-design.md": true, "sdd-tasks.md": true, "sdd-apply.md": true,
		"sdd-verify.md": true, "sdd-archive.md": true, "sdd-onboard.md": true,
		"jd-judge-a.md": true, "jd-judge-b.md": true, "jd-fix-agent.md": true,
	}
	if len(entries) != len(want) {
		t.Fatalf("kiro/agents tiene %d ficheros, quiero %d", len(entries), len(want))
	}
	for _, entry := range entries {
		name := entry.Name()
		if !want[name] {
			t.Errorf("agente inesperado %s", name)
			continue
		}
		content := MustRead("kiro/agents/" + name)
		end := strings.Index(content[4:], "\n---\n")
		if !strings.HasPrefix(content, "---\n") || end < 0 {
			t.Fatalf("%s: sin front matter", name)
		}
		front := content[:end+4]
		for _, required := range []string{"name: " + strings.TrimSuffix(name, ".md"), "description:", "tools: [", "includeMcpJson: true"} {
			if !strings.Contains(front, required) {
				t.Errorf("%s: falta %q en el front matter", name, required)
			}
		}
		for _, forbidden := range []string{"model:", "allowedTools", "toolsSettings", "toolAliases", "keyboardShortcut", "\"subagent\"", "@builtin", "\"*\"", "{{"} {
			if strings.Contains(front, forbidden) {
				t.Errorf("%s: el front matter no debe llevar %q", name, forbidden)
			}
		}
		readOnly := kiroReadOnlyAgents[name]
		writes := strings.Contains(front, "\"write\"") || strings.Contains(front, "\"shell\"")
		denies := strings.Contains(front, "capability: fs_write\n      effect: deny") && strings.Contains(front, "capability: shell\n      effect: deny")
		if readOnly && (writes || !denies) {
			t.Errorf("%s debe ser de solo lectura: sin write ni shell y con deny de fs_write y shell", name)
		}
		if !readOnly && (!writes || denies) {
			t.Errorf("%s debe poder escribir y ejecutar shell", name)
		}
	}
}
