package sddstatus

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

const designContextNoteMarker = "La compuerta design juzga también el delta de contexto"

// RF-GAT-36 (H-55): con contexto mantenido, la parada design sin context-impact.md avisa en
// notes con la ruta del delta, sin cambiar la ruta; con el delta, o ya aprobada design, no avisa.
func TestDesignGateWarnsAboutTheMissingContextDelta(t *testing.T) {
	setup := func(t *testing.T) (workspacetest.Workspace, string) {
		ws := embeddedChange(t, declMaintainedOnly, "", tasksPending)
		changeRoot := filepath.Join(ws.Home, "changes", "demo")
		sealFullstackKickoff(t, changeRoot, "demo", kickoff.ExecutionCheckpointed)
		approveGatesForStatusTest(t, changeRoot, kickoff.GateSpec)
		return ws, changeRoot
	}

	t.Run("parada design sin delta: aviso", func(t *testing.T) {
		ws, changeRoot := setup(t)
		status := resolveWithInstructions(t, ws.Master, "demo")
		if status.NextRecommended != "await-gate" || status.GateQuestion == nil || status.GateQuestion.Gate != string(kickoff.GateDesign) {
			t.Fatalf("nextRecommended = %q, gateQuestion = %+v: el aviso no cambia la parada design", status.NextRecommended, status.GateQuestion)
		}
		wantContains(t, "notes", status.Notes, designContextNoteMarker, `"`+masterRelative(t, ws.Master, filepath.Join(changeRoot, "context-impact.md"))+`"`)
		wantNotContains(t, "notes", status.Notes, filepath.Join(changeRoot, "context-impact.md"))
		wantNotContains(t, "blockedReasons", status.BlockedReasons, designContextNoteMarker)
	})

	t.Run("con delta: sin aviso", func(t *testing.T) {
		ws, changeRoot := setup(t)
		workspacetest.WriteFile(t, filepath.Join(changeRoot, "context-impact.md"), "# Delta\n\nSin impacto: no toca el contexto.\n")
		status := resolveWithInstructions(t, ws.Master, "demo")
		wantNotContains(t, "notes", status.Notes, designContextNoteMarker)
	})

	t.Run("design aprobada: sin aviso de la parada", func(t *testing.T) {
		ws, changeRoot := setup(t)
		approveGatesForStatusTest(t, changeRoot, kickoff.GateDesign)
		status := resolveWithInstructions(t, ws.Master, "demo")
		wantNotContains(t, "notes", status.Notes, designContextNoteMarker)
	})
}
