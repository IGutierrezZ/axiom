package cli

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/components/sdd"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// sddInjectOptions arma las opciones de sdd.Inject de un adaptador con las asignaciones
// de modelo por fase de la selección del paso de sincronización.
func (s componentSyncStep) sddInjectOptions(adapter agents.Adapter, profiles []model.Profile, preserveOrchestratorPrompt bool) sdd.InjectOptions {
	opts := sdd.InjectOptions{
		OpenCodeModelAssignments:           s.selection.ModelAssignments,
		OpenCodeSettingsPath:               effectiveOpenCodeSettingsPath(s.homeDir, s.workspaceDir, s.scope, adapter),
		ClaudeModelAssignments:             s.selection.ClaudeModelAssignments,
		ClaudePhaseAssignments:             s.selection.ClaudePhaseAssignments,
		CopilotPhaseAssignments:            s.selection.CopilotPhaseAssignments,
		KiroPhaseAssignments:               s.selection.KiroPhaseAssignments,
		CodexModelAssignments:              s.selection.CodexModelAssignments,
		CodexCarrilModelAssignments:        s.selection.CodexCarrilModelAssignments,
		CodexPhaseModelAssignments:         s.selection.CodexPhaseModelAssignments,
		StrictTDD:                          s.selection.StrictTDD,
		PreserveOpenCodeOrchestratorPrompt: preserveOrchestratorPrompt,
		Profiles:                           profiles,
		CodeGraphGuidanceMarkdown:          codeGraphGuidanceMarkdownForSDD(s.homeDir, s.selection.CommunityTools),
	}
	if s.scope == ScopeWorkspace {
		opts.WorkspaceDir = s.workspaceDir
	}
	return opts
}

// restoreFreeTextPhaseModels devuelve a la selección las asignaciones por fase de texto
// libre (Copilot y Kiro) guardadas en el estado cuando la sincronización no trae las
// suyas. A diferencia de las de Claude, las inválidas no se descartan en silencio: un
// cambio manual erróneo en el estado dejaría el agente sin el modelo que la persona
// creía haber elegido, así que se devuelve un error que dice cómo corregirlo.
func restoreFreeTextPhaseModels(selection *model.Selection, persisted state.InstallState) error {
	if len(selection.CopilotPhaseAssignments) == 0 && len(persisted.CopilotPhaseAssignments) > 0 {
		assignments := persisted.CopilotAssignments()
		if err := model.ValidateCopilotPhaseAssignments(assignments); err != nil {
			return fmt.Errorf("copilot_phase_assignments del estado del proyecto: %w; corrígelo en .axiom/state.json o bórralo y vuelve a ejecutar `axiom sync`", err)
		}
		selection.CopilotPhaseAssignments = assignments
	}
	if len(selection.KiroPhaseAssignments) == 0 && len(persisted.KiroPhaseAssignments) > 0 {
		if err := model.ValidateKiroPhaseAssignments(persisted.KiroPhaseAssignments); err != nil {
			return fmt.Errorf("kiro_phase_assignments del estado del proyecto: %w; corrígelo en .axiom/state.json o bórralo y vuelve a ejecutar `axiom sync`", err)
		}
		selection.KiroPhaseAssignments = persisted.KiroPhaseAssignments
	}
	return nil
}
