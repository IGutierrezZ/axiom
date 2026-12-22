package sdd

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/assets"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// H-255 (RF-PRE-12): los artefactos SDD se guardan en OpenSpec y en Engram. La
// guarda de inicio de todos los agentes comprueba las dos copias, y seguir sin
// Engram no la detiene.
func TestInitGuardChecksBothCopiesOnEveryRuntime(t *testing.T) {
	guards := map[string]string{
		// Claude carga el flujo SDD completo desde este fichero, bajo demanda.
		"claude-code (sdd-orchestrator-workflow.md)": assets.MustRead("claude/sdd-orchestrator-workflow.md"),
	}
	for _, agent := range []model.AgentID{
		model.AgentOpenCode, model.AgentCodex, model.AgentCursor, model.AgentGeminiCLI, model.AgentQwenCode,
		model.AgentAntigravity, model.AgentVSCodeCopilot, model.AgentGitHubCopilotCLI, model.AgentKiro, model.AgentTrae,
	} {
		guards[string(agent)] = composeOrchestratorPrompt(agent)
	}
	for name, content := range guards {
		t.Run(name, func(t *testing.T) {
			_, guard, found := strings.Cut(content, "### SDD Init Guard (MANDATORY)\n")
			if !found {
				t.Fatal("falta la guarda de inicio")
			}
			guard, _, _ = strings.Cut(guard, "\n### ")
			for _, required := range []string{
				"Use the `artifactStore` that `axiom sdd status` reports.",
				"In `hybrid` mode, check both copies.",
				"If every copy you checked contains initialized project context and testing capabilities, proceed normally",
				"If any of those copies is missing, ",
				"If Engram is unavailable in `hybrid` mode, rely on the files, report the Engram copy as pending, and continue.",
			} {
				if !strings.Contains(guard, required) {
					t.Errorf("falta %q", required)
				}
			}
			if strings.Contains(guard, "1. Search Engram:") {
				t.Error("la guarda decide mirando solo Engram")
			}
		})
	}
}
