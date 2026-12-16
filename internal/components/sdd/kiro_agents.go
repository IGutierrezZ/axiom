package sdd

import (
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// injectFreeTextPhaseModel aplica a un agente nativo el modelo de texto libre de su
// fase. Los agentes de Copilot llevan su marcador propio, así que no hace falta que el
// adaptador implemente ningún resolver; los de Kiro reciben la línea `model:` en el
// front matter.
func injectFreeTextPhaseModel(content string, agent model.AgentID, fileName string, opts InjectOptions) string {
	if strings.Contains(content, copilotModelFrontmatterPlaceholder) {
		return injectCopilotModelFrontmatter(content, opts.CopilotPhaseAssignments[copilotAgentPhase(fileName)])
	}
	if agent == model.AgentKiro {
		return injectKiroModelFrontmatter(content, opts.KiroPhaseAssignments[strings.TrimSuffix(fileName, ".md")])
	}
	return content
}

// injectKiroModelFrontmatter añade `model: <id>` como primera clave del front matter
// de un agente de Kiro (https://kiro.dev/docs/custom-agents/configuration-reference/).
// Las plantillas de assets/kiro/agents no llevan modelo, así que sin asignación el
// fichero queda igual y el agente usa el modelo por defecto de Kiro. Un contenido sin
// front matter se deja como está.
func injectKiroModelFrontmatter(content, modelID string) string {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return content
	}
	for _, opening := range []string{"---\r\n", "---\n"} {
		if strings.HasPrefix(content, opening) {
			newline := opening[3:]
			return opening + "model: " + copilotYAMLScalar(modelID) + newline + content[len(opening):]
		}
	}
	return content
}
