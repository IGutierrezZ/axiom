package components_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/engram"
	"github.com/IGutierrezZ/axiom/v4/internal/components/mcp"
)

func readKiroMCPServers(t *testing.T, path string) map[string]map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	var doc struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s no es JSON válido: %v", path, err)
	}
	return doc.MCPServers
}

// Kiro IDE y Kiro CLI leen el mismo settings/mcp.json, con la clave mcpServers
// (https://kiro.dev/docs/mcp/configuration/). Engram y Context7 se fusionan ahí
// sin tocar los servidores que la persona ya tenía.
func TestKiroMCPServersGoToTheSharedSettingsFile(t *testing.T) {
	home := t.TempDir()
	mcpPath := filepath.Join(home, ".kiro", "settings", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(mcpPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mcpPath, []byte(`{"mcpServers":{"propio":{"command":"propio","args":["serve"]}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := engram.Inject(home, kiroAdapter()); err != nil {
		t.Fatalf("engram.Inject(kiro) error = %v", err)
	}
	if _, err := mcp.Inject(home, home, kiroAdapter()); err != nil {
		t.Fatalf("mcp.Inject(kiro) error = %v", err)
	}

	servers := readKiroMCPServers(t, mcpPath)
	for _, name := range []string{"propio", "engram", "context7"} {
		if _, ok := servers[name]; !ok {
			t.Errorf("mcpServers no tiene %q: %v", name, servers)
		}
	}
	if servers["engram"]["command"] == "" {
		t.Errorf("engram sin command: %v", servers["engram"])
	}

	again, err := mcp.Inject(home, home, kiroAdapter())
	if err != nil || again.Changed {
		t.Fatalf("segunda inyección de Context7 = %+v, %v; quiero sin cambios", again, err)
	}
}

// En ámbito workspace el MCP va a <proyecto>/.kiro/settings/mcp.json y no se
// escribe nada en ~/.kiro.
func TestKiroWorkspaceMCPStaysInTheProject(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()

	if _, err := engram.InjectWorkspaceWithOptions(workspace, kiroAdapter(), engram.InjectOptions{}); err != nil {
		t.Fatalf("engram workspace (kiro) error = %v", err)
	}
	if _, err := mcp.Inject(home, workspace, kiroAdapter()); err != nil {
		t.Fatalf("mcp.Inject workspace (kiro) error = %v", err)
	}

	servers := readKiroMCPServers(t, filepath.Join(workspace, ".kiro", "settings", "mcp.json"))
	for _, name := range []string{"engram", "context7"} {
		if _, ok := servers[name]; !ok {
			t.Errorf("mcpServers del proyecto no tiene %q: %v", name, servers)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".kiro")); !os.IsNotExist(err) {
		t.Fatalf("el ámbito workspace no debe crear ~/.kiro (err = %v)", err)
	}
}
