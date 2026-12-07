package agentguidance

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/catalog"
)

// TestRenderRoutingCloseContinuesAuthorizedWork fija la regla de continuidad del
// cierre ODD (gentle-ai 3ccb9458 y a559c650, versión final): se cierra solo cuando
// no queda ningún paso autorizado ejecutable; un hijo pendiente es una espera; solo
// paran una decisión humana real, un stop explícito, una denegación, la falta de
// consentimiento o un límite agotado; una prueba ausente no bloquea el siguiente paso
// autorizado, y no hay auto-reprompt. El resto del paso 7 se conserva detrás.
func TestRenderRoutingCloseContinuesAuthorizedWork(t *testing.T) {
	t.Parallel()

	for _, agent := range catalog.AllAgents() {
		rendered, err := RenderRouting(agent.ID)
		if err != nil {
			t.Fatalf("RenderRouting(%q) error = %v", agent.ID, err)
		}
		start := strings.Index(rendered, "7. **Close.**")
		if start < 0 {
			t.Fatalf("RenderRouting(%q) sin paso 7", agent.ID)
		}
		end := strings.Index(rendered[start:], "\n")
		step := rendered[start : start+end]

		for _, want := range []string{
			"7. **Close.** Close only when no runnable authorized step remains. Then report the verified outcome, every failed, skipped, or pending check, and the next step.",
			"A failed check is diagnosed, fixed and rerun within its limits.",
			"A pending child is a wait: completion resumes the turn without asking.",
			"Only a real human decision, explicit user stop, denial, missing consent, exhausted limit, or failure without a permitted route stops only affected work.",
			"Missing, partial, unavailable, or declined proof bars claiming completion of affected work, not independent authorized work or required authorized checks in budget.",
			"Never turn a report into a blind self-reprompt loop.",
			// Lo que el paso 7 ya decía sigue detrás de la regla.
			"When the project declares a maintained technical context, a work unit that changes something that context documents updates the affected documentation",
			"run `axiom archive integrate --odd <feature>` in the work-unit commit that closes the feature, without stopping",
		} {
			if !strings.Contains(step, want) {
				t.Errorf("RenderRouting(%q) paso 7 sin %q:\n%s", agent.ID, want, step)
			}
		}
	}
}
