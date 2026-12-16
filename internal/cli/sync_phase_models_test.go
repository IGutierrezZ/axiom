package cli

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

func TestRestoreFreeTextPhaseModelsRestoresKiroAndRejectsInvalid(t *testing.T) {
	var selection model.Selection
	persisted := state.InstallState{KiroPhaseAssignments: map[string]string{"sdd-apply": "claude-sonnet-4.6"}}
	if err := restoreFreeTextPhaseModels(&selection, persisted); err != nil || selection.KiroPhaseAssignments["sdd-apply"] != "claude-sonnet-4.6" {
		t.Fatalf("restaurar Kiro: %v %+v", err, selection.KiroPhaseAssignments)
	}

	// Lo que trae la sincronización manda sobre el estado.
	selection = model.Selection{KiroPhaseAssignments: map[string]string{"sdd-spec": "auto"}}
	if err := restoreFreeTextPhaseModels(&selection, persisted); err != nil || len(selection.KiroPhaseAssignments) != 1 || selection.KiroPhaseAssignments["sdd-spec"] != "auto" {
		t.Fatalf("la selección explícita no debe sustituirse: %v %+v", err, selection.KiroPhaseAssignments)
	}

	selection = model.Selection{}
	persisted.KiroPhaseAssignments = map[string]string{"sdd-apply": "a\nb", "orquestador": "x"}
	err := restoreFreeTextPhaseModels(&selection, persisted)
	if err == nil || !strings.Contains(err.Error(), "kiro_phase_assignments") || !strings.Contains(err.Error(), "orquestador") || selection.KiroPhaseAssignments != nil {
		t.Fatalf("un estado inválido debe fallar sin aplicarse: %v %+v", err, selection.KiroPhaseAssignments)
	}
}
