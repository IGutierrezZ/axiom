package state

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/model"
)

func TestPhaseModelOverridesReplaceOnlyTheAdaptersTheyName(t *testing.T) {
	selection := model.Selection{
		ClaudePhaseAssignments:  map[string]model.ClaudePhaseAssignment{"sdd-apply": {Model: model.ClaudeModelOpus}},
		ClaudeModelAssignments:  map[string]model.ClaudeModelAlias{"sdd-apply": model.ClaudeModelOpus},
		CopilotPhaseAssignments: map[string]model.CopilotPhaseAssignment{"sdd-apply": {Model: "x"}},
	}
	(*PhaseModelOverrides)(nil).ApplyTo(&selection)
	if len(selection.ClaudePhaseAssignments) != 1 {
		t.Fatal("un receptor nil no cambia nada")
	}

	// Un mapa vacío no nil quita todas las asignaciones de ese adaptador.
	(&PhaseModelOverrides{Claude: map[string]model.ClaudePhaseAssignment{}}).ApplyTo(&selection)
	if len(selection.ClaudePhaseAssignments) != 0 || selection.ClaudeModelAssignments != nil {
		t.Errorf("Claude debe quedar sin asignaciones: %+v", selection)
	}
	if len(selection.CopilotPhaseAssignments) != 1 {
		t.Error("Copilot no se nombra y debe conservarse")
	}
}
