package engram

import (
	"encoding/json"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// engramMCPArgs son los argumentos de `engram` para el servidor MCP: el perfil de
// herramientas del agente y, si project no está vacío, `--project <project>`, que fija
// el proyecto de Engram por encima de la detección por carpeta (H-19: en multirepo la
// maestra contiene varios repositorios y cada worktree resolvería el de su remoto).
// Antigravity arranca el servidor sin acotar las herramientas.
func engramMCPArgs(agentID model.AgentID, project string) []string {
	args := []string{"mcp", "--tools=agent"}
	if agentID == model.AgentAntigravity {
		args = []string{"mcp"}
	}
	if project != "" {
		args = append(args, "--project", project)
	}
	return args
}

// engramOverlayJSON returns the settings overlay JSON (used for merge-into-settings
// and MCPConfigFile strategies), with the resolved engram command.
func engramOverlayJSON(agentID model.AgentID, cmd, project string) []byte {
	var cfg map[string]any
	if agentID == model.AgentOpenCode {
		// OpenCode 1.3.3+ requires command as an array for type:local servers.
		// The separate "args" field is not accepted; all args must be in the
		// command array itself.
		//
		// Use the __replace__ sentinel so that MergeJSONObjects replaces the
		// entire mcp.engram object atomically instead of deep-merging into it.
		// Without this, users upgrading from v1.11.3 (which had a separate
		// "args" key) would end up with both "args" and the new array "command"
		// in their config, which is invalid for OpenCode 1.3.3.
		cfg = map[string]any{
			"mcp": map[string]any{
				"engram": map[string]any{
					"__replace__": map[string]any{
						"command": append([]string{cmd}, engramMCPArgs(model.AgentOpenCode, project)...),
						"type":    "local",
					},
				},
			},
		}
	} else {
		args := engramMCPArgs(agentID, project)
		cfg = map[string]any{
			"mcpServers": map[string]any{
				"engram": map[string]any{
					"command": cmd,
					"args":    args,
				},
			},
		}
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return append(b, '\n')
}

// copilotEngramOverlayJSON es la entrada de Engram del arnés de Copilot, la misma en
// todos sus ficheros: <COPILOT_HOME|~/.copilot>/mcp-config.json, que comparten VS Code
// Copilot y Copilot CLI, y <proyecto>/.mcp.json, que VS Code Copilot comparte con
// Claude Code. Lleva la raíz `mcpServers`, la orden y los argumentos del resto de
// agentes, `type: "stdio"` y `tools: ["*"]`. `stdio` es el único valor que documentan
// a la vez VS Code (code.visualstudio.com/docs/agents/reference/mcp-configuration) y
// Copilot CLI (`copilot mcp add --transport stdio`); `local` solo sale en los ejemplos
// de GitHub. Claude Code acepta las dos claves.
func copilotEngramOverlayJSON(cmd, project string) []byte {
	cfg := map[string]any{
		"mcpServers": map[string]any{
			"engram": map[string]any{
				"type":    "stdio",
				"command": cmd,
				"args":    engramMCPArgs(model.AgentVSCodeCopilot, project),
				"tools":   []string{"*"},
			},
		},
	}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return append(b, '\n')
}

// injectClaudeMCP escribe la entrada de Engram de Claude Code: en el ámbito de usuario,
// en su configuración de usuario; en un proyecto, en <proyecto>/.mcp.json, con el
// proyecto de Engram fijado si project no está vacío.
func injectClaudeMCP(dir string, adapter agents.Adapter, project string, userScope bool) (InjectionResult, error) {
	if userScope {
		return injectClaudeUserConfig(dir, adapter)
	}
	return injectClaudeWorkspaceMCPJSON(dir, adapter, project)
}
