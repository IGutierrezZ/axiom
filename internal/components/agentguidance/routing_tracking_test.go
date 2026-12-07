package agentguidance

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/catalog"
)

// TestRenderRoutingKeepsODDTrackingWritesSimple fija el seguimiento ODD sencillo
// (gentle-ai b08033d8): relectura con la herramienta normal y sin scripts de
// comparación, sin repetir escrituras ya aplicadas tras un sync parcial, el fichero
// como fuente, el espejo una vez por transición de tarea y al cierre, y el límite de
// líneas del usuario como techo y no como gate exacto.
func TestRenderRoutingKeepsODDTrackingWritesSimple(t *testing.T) {
	t.Parallel()

	for _, agent := range catalog.AllAgents() {
		rendered, err := RenderRouting(agent.ID)
		if err != nil {
			t.Fatalf("RenderRouting(%q) error = %v", agent.ID, err)
		}
		for _, want := range []string{
			"- Read back both writes with the normal read tool; they are not atomic, but never author comparison or reconciliation scripts or gates for them.",
			"After a partial or failed sync, check which writes already applied and continue from that state; never replay an applied write.",
			"The file is the source: a mirror that differs from the file just written is refreshed from the file, never a blocker.",
			"Refresh the mirror once per task transition (a task starts, finishes, is blocked, reopened, or dropped) or material plan change, and at close;",
			"If Engram is unavailable, preserve local progress and explicitly mark the mirror pending;",
			"A user's line limit is a ceiling, never an exact-count gate; never invent acceptance gates the user did not ask for.",
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("RenderRouting(%q) sin %q", agent.ID, want)
			}
		}
		if strings.Contains(rendered, "- Read back both writes; they are not atomic.") {
			t.Errorf("RenderRouting(%q) conserva la relectura sin método", agent.ID)
		}
	}
}
