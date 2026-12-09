package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// engramMCPArgs devuelve los argumentos de la entrada engram del .mcp.json de root.
func engramMCPArgs(t *testing.T, root string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, ".mcp.json"))
	if err != nil {
		t.Fatalf("leer .mcp.json: %v", err)
	}
	var doc struct {
		MCPServers map[string]struct {
			Args []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf(".mcp.json no es JSON: %v", err)
	}
	return doc.MCPServers["engram"].Args
}

// H-19: en multirepo, la maestra contiene varios repositorios y Engram la ve
// ambigua, y desde un repositorio o un worktree resuelve el nombre de su remoto.
// setup deja el proyecto fijado: `.engram/config.json` en la maestra y
// `--project` en la entrada MCP de Engram del proyecto, que gana a la detección
// por carpeta. Un nombre que el equipo ya fijó se respeta.
func TestInstallInWorkspaceFixesTheEngramProjectInMultirepo(t *testing.T) {
	t.Run("sin configuración previa", func(t *testing.T) {
		master, _, _ := additionalDirsMultirepo(t)
		args := []string{"--agent", "claude-code,codex", "--component", "engram"}
		if _, err := InstallInWorkspace(master, args, system.DetectionResult{}); err != nil {
			t.Fatalf("InstallInWorkspace() error = %v", err)
		}
		raw, err := os.ReadFile(filepath.Join(master, ".engram", "config.json"))
		if err != nil {
			t.Fatalf("falta .engram/config.json en la maestra: %v", err)
		}
		var cfg map[string]any
		if err := json.Unmarshal(raw, &cfg); err != nil || cfg["project_name"] != "maestra" {
			t.Fatalf(".engram/config.json = %s (err %v), se esperaba project_name maestra", raw, err)
		}
		if got := engramMCPArgs(t, master); !slices.Equal(got, []string{"mcp", "--tools=agent", "--project", "maestra"}) {
			t.Errorf("args de engram en .mcp.json = %v", got)
		}
		codex, err := os.ReadFile(filepath.Join(master, ".codex", "config.toml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(codex), `args = ["mcp", "--tools=agent", "--project", "maestra"]`) {
			t.Errorf(".codex/config.toml sin --project:\n%s", codex)
		}
	})

	t.Run("nombre ya fijado por el equipo", func(t *testing.T) {
		master, _, _ := additionalDirsMultirepo(t)
		const existing = "{\n  \"project_name\": \"equipo-x\"\n}\n"
		mustWriteFile(t, filepath.Join(master, ".engram", "config.json"), []byte(existing))
		if _, err := InstallInWorkspace(master, []string{"--agent", "claude-code", "--component", "engram"}, system.DetectionResult{}); err != nil {
			t.Fatalf("InstallInWorkspace() error = %v", err)
		}
		if raw, _ := os.ReadFile(filepath.Join(master, ".engram", "config.json")); string(raw) != existing {
			t.Errorf(".engram/config.json reescrito: %s", raw)
		}
		if got := engramMCPArgs(t, master); !slices.Equal(got, []string{"mcp", "--tools=agent", "--project", "equipo-x"}) {
			t.Errorf("args de engram en .mcp.json = %v", got)
		}
	})

	t.Run("monorepo sin cambios", func(t *testing.T) {
		root, _, _ := workspaceRootFixture(t, true, false)
		if _, err := InstallInWorkspace(root, []string{"--agent", "claude-code", "--component", "engram"}, system.DetectionResult{}); err != nil {
			t.Fatalf("InstallInWorkspace() error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, ".engram", "config.json")); !os.IsNotExist(err) {
			t.Errorf("en monorepo no se esperaba .engram/config.json (err %v)", err)
		}
		if got := engramMCPArgs(t, root); !slices.Equal(got, []string{"mcp", "--tools=agent"}) {
			t.Errorf("args de engram en .mcp.json = %v", got)
		}
	})
}
