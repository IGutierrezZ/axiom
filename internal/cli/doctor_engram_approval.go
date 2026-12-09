package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/engram"
	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// claudeEngramServerName es el nombre con el que Axiom declara Engram en el
// .mcp.json del proyecto y el que Claude Code guarda en sus listas de aprobación.
const claudeEngramServerName = "engram"

// claudeProjectEngramPendingApproval devuelve la ruta de <raíz>/.mcp.json cuando el
// Engram que usaría Claude Code solo está declarado ahí y Claude Code no lo ha
// aprobado: Claude Code no carga un servidor de .mcp.json sin aprobación, así que
// sus sesiones arrancan sin Engram aunque el comando funcione.
//
// Aprobado es: `enableAllProjectMcpServers: true` o `engram` en
// `enabledMcpjsonServers` en algún settings (proyecto `.claude/settings.local.json`,
// donde Claude Code guarda la aprobación, y `.claude/settings.json`; usuario
// `~/.claude/settings.json`), salvo que `engram` figure en `disabledMcpjsonServers`.
// No lee aprobaciones antiguas de ~/.claude.json. Solo lee: nunca aprueba nada.
func claudeProjectEngramPendingApproval(homeDir, workspaceDir string, installedAgents []string) (string, bool) {
	if strings.TrimSpace(workspaceDir) == "" || !slices.Contains(installedAgents, string(model.AgentClaudeCode)) {
		return "", false
	}
	// Con un registro de usuario (~/.claude.json) Claude Code tiene Engram sin
	// depender de la aprobación del proyecto.
	if commands, err := engram.ReadPersistedStdioCommands(homeDir, []string{string(model.AgentClaudeCode)}); err != nil || len(commands) > 0 {
		return "", false
	}
	mcpPath, _, pending, ok := claudeProjectMCPApprovals(homeDir, workspaceDir)
	if !ok || !slices.Contains(pending, claudeEngramServerName) {
		return "", false
	}
	return mcpPath, true
}

// claudeProjectMCPApprovals lee los servidores que declara <raíz>/.mcp.json y
// devuelve, en orden alfabético, todos los declarados y los que Claude Code aún no
// arranca: un servidor de .mcp.json necesita `enableAllProjectMcpServers: true` o
// su nombre en `enabledMcpjsonServers` en algún settings (proyecto
// `.claude/settings.local.json`, donde Claude Code guarda la aprobación, y
// `.claude/settings.json`; usuario `~/.claude/settings.json`), y su nombre en
// `disabledMcpjsonServers` lo rechaza aunque esté aprobado (H-12). ok es false sin
// .mcp.json legible. Solo lee: nunca aprueba nada.
func claudeProjectMCPApprovals(homeDir, workspaceDir string) (mcpPath string, declared, pending []string, ok bool) {
	mcpPath = filepath.Join(workspaceDir, ".mcp.json")
	project, ok := readJSONObjectFile(mcpPath)
	if !ok {
		return mcpPath, nil, nil, false
	}
	servers, _ := project["mcpServers"].(map[string]any)
	for name := range servers {
		declared = append(declared, name)
	}
	slices.Sort(declared)

	enableAll := false
	var enabled, disabled []any
	for _, path := range []string{
		filepath.Join(workspaceDir, ".claude", "settings.local.json"),
		filepath.Join(workspaceDir, ".claude", "settings.json"),
		filepath.Join(homeDir, ".claude", "settings.json"),
	} {
		settings, ok := readJSONObjectFile(path)
		if !ok {
			continue
		}
		if all, _ := settings["enableAllProjectMcpServers"].(bool); all {
			enableAll = true
		}
		if list, isList := settings["enabledMcpjsonServers"].([]any); isList {
			enabled = append(enabled, list...)
		}
		if list, isList := settings["disabledMcpjsonServers"].([]any); isList {
			disabled = append(disabled, list...)
		}
	}
	for _, name := range declared {
		approved := enableAll || jsonStringListContains(enabled, name)
		if !approved || jsonStringListContains(disabled, name) {
			pending = append(pending, name)
		}
	}
	return mcpPath, declared, pending, true
}

// mcpApprovalDoctorChecks devuelve la comprobación `project:mcp_approval` cuando
// Claude Code está instalado en el proyecto; sin él, el .mcp.json no depende de su
// aprobación (VS Code lo condiciona a Workspace Trust, que ya se avisa al instalar).
func mcpApprovalDoctorChecks(homeDir, workspaceDir string, installedAgents []string) []doctor.Check {
	if strings.TrimSpace(workspaceDir) == "" || !slices.Contains(installedAgents, string(model.AgentClaudeCode)) {
		return nil
	}
	return []doctor.Check{{ID: doctor.CheckProjectMCPApproval, Scope: doctor.ScopeProject, Run: func(context.Context) doctor.Result {
		return checkProjectMCPApproval(homeDir, workspaceDir)
	}}}
}

func checkProjectMCPApproval(homeDir, workspaceDir string) doctor.Result {
	mcpPath, declared, pending, ok := claudeProjectMCPApprovals(homeDir, workspaceDir)
	switch {
	case !ok || len(declared) == 0:
		return doctor.Result{Status: doctor.StatusPass, Detail: "the project declares no MCP servers in .mcp.json"}
	case len(pending) > 0:
		return doctor.Result{Status: doctor.StatusWarn,
			Detail: "Claude Code has not approved these MCP servers of " + mcpPath + ": " + strings.Join(pending, ", ") + "; its sessions start without them",
			Remedy: doctor.NewRemedy(doctor.RemedyApproveMCP, "Approve them in Claude Code (run /mcp in a session of this project, or add them to enabledMcpjsonServers in .claude/settings.local.json)")}
	}
	return doctor.Result{Status: doctor.StatusPass, Detail: "Claude Code has approved every MCP server of " + mcpPath + ": " + strings.Join(declared, ", ")}
}

// readJSONObjectFile lee un objeto JSON; un fichero ausente o ilegible da false.
func readJSONObjectFile(path string) (map[string]any, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil || root == nil {
		return nil, false
	}
	return root, true
}

func jsonStringListContains(value any, want string) bool {
	items, _ := value.([]any)
	for _, item := range items {
		if text, ok := item.(string); ok && text == want {
			return true
		}
	}
	return false
}

// agentProjectDoctorChecks reúne las comprobaciones de doctor que dependen de los
// agentes instalados en el proyecto: los skills, la aprobación de sus servidores MCP y
// el `.code-workspace` de VS Code.
func agentProjectDoctorChecks(opts doctor.Options, homeDir, workspaceDir string, installedAgents []string) []doctor.Check {
	checks := skillsDoctorChecks(opts, installedAgents)
	checks = append(checks, mcpApprovalDoctorChecks(homeDir, workspaceDir, installedAgents)...)
	return append(checks, codeWorkspaceDoctorChecks(workspaceDir, installedAgents)...)
}
