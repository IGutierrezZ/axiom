package catalog

import "github.com/IGutierrezZ/axiom/v3/internal/model"

// AgentHasWorkspaceMode indica si el adaptador del agente puede alojar su configuración en la
// raíz del proyecto. Los demás solo tienen configuración global: con --scope workspace se omiten
// enteros en lugar de escribir en la carpeta de usuario.
//
// Pi no tiene modo workspace porque lo que Axiom le escribe no cabe del todo en el proyecto: la
// documentación oficial respalda `pi install -l` (paquetes en .pi/settings.json), pero
// `pi-engram init` solo tiene modo de usuario (~/.pi/agent/mcp.json), Axiom además escribe
// ~/.pi/npm/package.json y el APPEND_SYSTEM.md de usuario, y no hay documentación de rutas de
// proyecto para esos ficheros.
//
// Copilot CLI tampoco. Su configuración de Axiom (copilot-instructions.md, mcp-config.json,
// settings.json y skills) vive en <COPILOT_HOME|~/.copilot>, y no hay una ruta de proyecto
// documentada para ella: aplicarle una raíz de proyecto escribiría <proyecto>/.copilot, que el
// CLI no lee. Lo que sí lee del proyecto (AGENTS.md y .github/copilot-instructions.md) lo comparte
// con VS Code Copilot, que mantiene su modo workspace. Pendiente de decisión de producto: si
// Copilot CLI debe recibir un modo workspace propio.
func AgentHasWorkspaceMode(id model.AgentID) bool {
	switch id {
	case model.AgentTrae, model.AgentAntigravity, model.AgentPi, model.AgentGitHubCopilotCLI:
		return false
	default:
		return true
	}
}

// AgentSupportsWorkspace indica si el agente se puede instalar con --scope workspace: es
// seleccionable y su adaptador tiene modo workspace. Los no seleccionables (Qwen Code) cuentan
// como sin modo workspace: un estado de proyecto que los conserve no escribe nada por ellos.
func AgentSupportsWorkspace(id model.AgentID) bool {
	return IsSelectableAgent(id) && AgentHasWorkspaceMode(id)
}

// WorkspaceUnsupportedReason explica en castellano por qué el agente no se puede instalar con
// --scope workspace, o devuelve "" si se puede.
func WorkspaceUnsupportedReason(id model.AgentID) string {
	if AgentSupportsWorkspace(id) {
		return ""
	}
	switch id {
	case model.AgentPi:
		return "su configuración vive en la carpeta de usuario y no cabe en el proyecto"
	default:
		return "solo tiene configuración global: no admite el modo workspace"
	}
}
