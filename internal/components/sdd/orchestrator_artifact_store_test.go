package sdd

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// H-251: ningún orquestador, tampoco el de los agentes sin preflight propia
// (Trae), puede fijar `engram` como almacén por defecto.
func TestNoOrchestratorDefaultsTheArtifactStoreToEngram(t *testing.T) {
	for _, agent := range []model.AgentID{
		model.AgentClaudeCode, model.AgentOpenCode, model.AgentCodex, model.AgentCursor, model.AgentGeminiCLI,
		model.AgentQwenCode, model.AgentAntigravity, model.AgentVSCodeCopilot, model.AgentGitHubCopilotCLI,
		model.AgentKiro, model.AgentTrae,
	} {
		t.Run(string(agent), func(t *testing.T) {
			content := composeOrchestratorPrompt(agent)
			if strings.Contains(content, "Artifact store: default `engram`") {
				t.Error("el orquestador fija engram como almacén por defecto")
			}
			if agent == model.AgentTrae && !strings.Contains(content, "Artifact store: use the `artifactStore` that `axiom sdd status` reports.") {
				t.Error("falta la remisión al almacén que informa axiom sdd status")
			}
		})
	}
}
