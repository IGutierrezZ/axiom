package sddstatus

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

const missingContextDeltaCause = "Falta el delta de contexto"

// TestMissingContextDeltaNoteOnlyWhenDue fija H-72: la causa de archivo «Falta el delta de contexto»
// siempre bloquea archive, pero solo entra en notes cuando el delta ya debería existir: con design
// hecho y fuera de la parada design, donde avisa RF-GAT-36 con su propia nota.
func TestMissingContextDeltaNoteOnlyWhenDue(t *testing.T) {
	t.Run("antes de design: sin nota y archive bloqueado", func(t *testing.T) {
		ws := embeddedChange(t, declMaintainedOnly, "", tasksPending)
		changeRoot := filepath.Join(ws.Home, "changes", "demo")
		for _, artifact := range []string{"design.md", "tasks.md", "specs"} {
			if err := os.RemoveAll(filepath.Join(changeRoot, artifact)); err != nil {
				t.Fatal(err)
			}
		}
		status := resolveWithInstructions(t, ws.Master, "demo")
		if status.Dependencies.Archive != DependencyBlocked {
			t.Fatalf("archive = %q: la ausencia del delta sigue bloqueando el archivo", status.Dependencies.Archive)
		}
		wantNotContains(t, "notes", status.Notes, missingContextDeltaCause)
	})

	t.Run("parada design abierta: solo la nota de la compuerta", func(t *testing.T) {
		ws := embeddedChange(t, declMaintainedOnly, "", tasksPending)
		changeRoot := filepath.Join(ws.Home, "changes", "demo")
		sealFullstackKickoff(t, changeRoot, "demo", kickoff.ExecutionCheckpointed)
		approveGatesForStatusTest(t, changeRoot, kickoff.GateSpec)
		status := resolveWithInstructions(t, ws.Master, "demo")
		wantContains(t, "notes", status.Notes, designContextNoteMarker)
		wantNotContains(t, "notes", status.Notes, missingContextDeltaCause)
	})

	t.Run("design aprobada: la causa vuelve a notes", func(t *testing.T) {
		ws := embeddedChange(t, declMaintainedOnly, "", tasksPending)
		changeRoot := filepath.Join(ws.Home, "changes", "demo")
		sealFullstackKickoff(t, changeRoot, "demo", kickoff.ExecutionCheckpointed)
		approveGatesForStatusTest(t, changeRoot, kickoff.GateSpec, kickoff.GateDesign)
		status := resolveWithInstructions(t, ws.Master, "demo")
		if !strings.Contains(joined(status.Notes), missingContextDeltaCause) {
			t.Fatalf("notes = %v: con design aprobada la causa debe avisar", status.Notes)
		}
	})
}
