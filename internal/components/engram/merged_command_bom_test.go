package engram

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// A config saved with a UTF-8 BOM still reports the engram command the user
// already declared, so a reinstall keeps it instead of resetting it.
func TestExistingMergedEngramCommandAcceptsUTF8BOM(t *testing.T) {
	const bom = "\xEF\xBB\xBF"
	for _, tc := range []struct {
		name  string
		agent model.AgentID
		raw   string
	}{
		{"mcpServers", model.AgentClaudeCode, `{"mcpServers":{"engram":{"command":"/custom/engram","args":["mcp"]}}}`},
		{"opencode native", model.AgentOpenCode, `{"mcp":{"servers":{"engram":{"type":"local","command":["/custom/engram","mcp"]}}}}`},
		{"jsonc comment", model.AgentClaudeCode, "{\n  // note\n  \"mcpServers\": {\"engram\": {\"command\": \"/custom/engram\",},},\n}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := existingMergedEngramCommand([]byte(bom+tc.raw), tc.agent)
			if !ok || got != "/custom/engram" {
				t.Fatalf("existingMergedEngramCommand() = (%q, %v), want /custom/engram", got, ok)
			}
		})
	}
}
