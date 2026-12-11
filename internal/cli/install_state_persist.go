package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// persistInstallState escribe el estado de instalación tras una instalación
// correcta: fusiona con el estado previo y sella la versión del binario y el
// digest de los recursos gestionados.
func persistInstallState(store state.Store, newState state.InstallState, agentIDs []string, flags InstallFlags, writer string) error {
	return withStateStoreLock(store, func() error {
		// La fusión parte del estado previo (en un proyecto nuevo, la semilla global),
		// que conserva la versión de quien lo escribió; la del binario que acaba de
		// instalar se sella después, como el digest (H-10).
		installedVersion := newState.InstalledBinaryVersion
		if len(flags.Agents) > 0 {
			merged, mergeErr := mergeExplicitAgentInstallState(store, newState, agentIDs, flags)
			if mergeErr != nil {
				return fmt.Errorf("merge explicit agent install state: %w", mergeErr)
			}
			newState = merged
		} else {
			existing, err := store.Read()
			if errors.Is(err, os.ErrNotExist) {
				existing = state.InstallState{}
			} else if err != nil {
				return err
			}
			newState = mergeFullInstallState(existing, newState)
		}
		if installedVersion != "" {
			newState.InstalledBinaryVersion = installedVersion
		}
		newState.ManagedAssetDigest = writer
		return store.WriteReconciled(newState)
	})
}

func mergeFullInstallState(existing, fresh state.InstallState) state.InstallState {
	merged := existing
	merged.InstalledAgents = fresh.InstalledAgents
	merged.SelectionConfigured, merged.Components, merged.Skills = fresh.SelectionConfigured, fresh.Components, fresh.Skills
	merged.SDDMode, merged.StrictTDD = fresh.SDDMode, fresh.StrictTDD
	merged.CommunityTools, merged.CommunityToolsConfigured = fresh.CommunityTools, fresh.CommunityToolsConfigured
	merged.ClaudeModelAssignments, merged.ClaudePhaseAssignments = fresh.ClaudeModelAssignments, fresh.ClaudePhaseAssignments
	merged.CodexModelAssignments = fresh.CodexModelAssignments
	// Una instalación sin asignaciones de Copilot no las borra: se conservan las que
	// ya hubiera en el estado del proyecto.
	if fresh.CopilotPhaseAssignments != nil {
		merged.CopilotPhaseAssignments = fresh.CopilotPhaseAssignments
	}
	merged.CodexOrchestratorAssignment = fresh.CodexOrchestratorAssignment
	merged.CodexCarrilModelAssignments, merged.CodexPhaseModelAssignments = fresh.CodexCarrilModelAssignments, fresh.CodexPhaseModelAssignments
	merged.ModelAssignments = fresh.ModelAssignments
	if fresh.BackgroundIntent != "" {
		merged.BackgroundIntent = fresh.BackgroundIntent
	}
	if fresh.PiBackgroundIntent != "" {
		merged.PiBackgroundIntent = fresh.PiBackgroundIntent
	}
	return merged
}

// mergeExplicitAgentInstallState merges a fresh single-agent install's state
// into the previously persisted ~/.axiom/state.json (so `install --agent
// X` preserves other previously installed agents and model assignments).
//
// When the existing state file is simply absent (first install, or an agent
// installed before state persistence existed), there is nothing to merge
// from — newState is used as-is. Any OTHER read failure (corrupted JSON,
// unreadable file) returns an error instead of silently falling through: the
// caller must not report a successful install while never persisting state
// (install/sync surface audit finding 2). Blindly merging from unreadable
// data would itself be wrong, so this does not attempt best-effort recovery
// — it fails loudly instead, matching the original conservative intent of
// refusing to merge from data that cannot be trusted.
func mergeExplicitAgentInstallState(store state.Store, newState state.InstallState, agentIDs []string, flags InstallFlags) (state.InstallState, error) {
	existing, readErr := store.Read()
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			return newState, nil
		}
		return state.InstallState{}, fmt.Errorf("read existing install state to merge agents %v: %w", agentIDs, readErr)
	}

	merged := state.MergeAgents(existing, agentIDs)
	if newState.ModelAssignments != nil {
		merged.ModelAssignments = newState.ModelAssignments
	}
	if newState.ClaudeModelAssignments != nil {
		merged.ClaudeModelAssignments = newState.ClaudeModelAssignments
	}
	if newState.ClaudePhaseAssignments != nil {
		merged.ClaudePhaseAssignments = newState.ClaudePhaseAssignments
		merged.ClaudeModelAssignments = nil
	}
	if newState.CopilotPhaseAssignments != nil {
		merged.CopilotPhaseAssignments = newState.CopilotPhaseAssignments
	}
	if newState.CodexOrchestratorAssignment != nil {
		merged.CodexOrchestratorAssignment = newState.CodexOrchestratorAssignment
	}
	if newState.CodexModelAssignments != nil {
		merged.CodexModelAssignments = newState.CodexModelAssignments
	}
	if newState.CodexCarrilModelAssignments != nil {
		merged.CodexCarrilModelAssignments = newState.CodexCarrilModelAssignments
	}
	if newState.CodexPhaseModelAssignments != nil {
		merged.CodexPhaseModelAssignments = newState.CodexPhaseModelAssignments
	}
	explicitSelection := len(flags.Components) > 0 || len(flags.Skills) > 0 || flags.SDDMode != ""
	if !merged.SelectionConfigured && explicitSelection && newState.SelectionConfigured {
		// Sin selección previa no hay nada que conservar campo a campo: se adopta la
		// selección completa de esta ejecución, que es lo que se acaba de instalar,
		// para que sync la restaure y doctor vea la lista explícita (H-146).
		merged.SelectionConfigured = true
		merged.Components = append([]model.ComponentID(nil), newState.Components...)
		merged.Skills = append([]model.SkillID(nil), newState.Skills...)
		merged.SDDMode, merged.StrictTDD = newState.SDDMode, newState.StrictTDD
	} else if merged.SelectionConfigured {
		if len(flags.Components) > 0 {
			merged.Components = newState.Components
		}
		if len(flags.Skills) > 0 {
			merged.Skills = newState.Skills
		}
		if flags.SDDMode != "" {
			merged.SDDMode = newState.SDDMode
		}
	}
	if newState.BackgroundIntent != "" {
		merged.BackgroundIntent = newState.BackgroundIntent
	}
	if newState.PiBackgroundIntent != "" {
		merged.PiBackgroundIntent = newState.PiBackgroundIntent
	}
	return merged, nil
}
