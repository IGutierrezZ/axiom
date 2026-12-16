package cli

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// SyncInWorkspace sincroniza los adaptadores agents en el proyecto de projectDir con
// el mismo núcleo que `axiom sync --scope workspace`, sin deducir la raíz de la
// carpeta actual del proceso ni cambiarla (sin os.Chdir). overrides sustituye las
// asignaciones de modelo por fase que nombra.
func SyncInWorkspace(projectDir string, agents []model.AgentID, overrides state.PhaseModelOverrides) (SyncResult, error) {
	root, err := resolveProjectRoot(projectDir)
	if err != nil {
		return SyncResult{}, err
	}
	ids := make([]string, 0, len(agents))
	for _, agent := range agents {
		ids = append(ids, string(agent))
	}
	flags, err := ParseSyncFlags([]string{"--scope", string(ScopeWorkspace), "--agent", strings.Join(ids, ",")})
	if err != nil {
		return SyncResult{}, err
	}
	homeDir, err := osUserHomeDir()
	if err != nil {
		return SyncResult{}, fmt.Errorf("resolve user home directory: %w", err)
	}
	return runSyncResolved(flags, ScopeWorkspace, homeDir, root, &overrides)
}

// resolveProjectRoot valida que projectDir sea una carpeta existente y la devuelve
// como ruta absoluta.
func resolveProjectRoot(projectDir string) (string, error) {
	root, err := filepath.Abs(strings.TrimSpace(projectDir))
	if err != nil || strings.TrimSpace(projectDir) == "" {
		// refusal:by-design operator-knowledge: solo quien hace la petición sabe en qué carpeta está el proyecto
		return "", fmt.Errorf("raíz del proyecto inválida %q", projectDir)
	}
	if info, statErr := os.Stat(root); statErr != nil || !info.IsDir() {
		// refusal:by-design operator-knowledge: solo quien hace la petición sabe en qué carpeta está el proyecto
		return "", fmt.Errorf("la raíz del proyecto %q no existe o no es un directorio", root)
	}
	return filepath.Clean(root), nil
}

// ReadProjectPhaseModels lee el estado del proyecto de projectDir. Un proyecto sin
// estado devuelve valores vacíos y ningún error. Sin os.Chdir.
func ReadProjectPhaseModels(projectDir string) (state.ProjectPhaseModels, error) {
	store, err := projectStateStore(projectDir)
	if err != nil {
		return state.ProjectPhaseModels{}, err
	}
	current, err := store.Read()
	if errors.Is(err, os.ErrNotExist) {
		return state.ProjectPhaseModels{}, nil
	}
	if err != nil {
		return state.ProjectPhaseModels{}, fmt.Errorf("leer el estado del proyecto %s: %w", store.Path(), err)
	}
	return phaseModelsFromState(current), nil
}

func phaseModelsFromState(current state.InstallState) state.ProjectPhaseModels {
	out := state.ProjectPhaseModels{
		Agents:   append([]string(nil), current.InstalledAgents...),
		SDDMode:  string(current.SDDMode),
		Copilot:  current.CopilotAssignments(),
		Kiro:     maps.Clone(current.KiroPhaseAssignments),
		OpenCode: map[string]model.ModelAssignment{},
	}
	if len(current.ClaudePhaseAssignments) > 0 {
		out.Claude = make(map[string]model.ClaudePhaseAssignment, len(current.ClaudePhaseAssignments))
		for phase, assignment := range current.ClaudePhaseAssignments {
			out.Claude[phase] = model.ClaudePhaseAssignment{Model: model.ClaudeModelAlias(assignment.Model), Effort: model.ClaudeEffort(assignment.Effort)}
		}
	} else if len(current.ClaudeModelAssignments) > 0 {
		legacy := make(map[string]model.ClaudeModelAlias, len(current.ClaudeModelAssignments))
		for phase, alias := range current.ClaudeModelAssignments {
			legacy[phase] = model.ClaudeModelAlias(alias)
		}
		out.Claude = model.ClaudePhaseAssignmentsFromLegacy(legacy)
	}
	for phase, assignment := range current.ModelAssignments {
		out.OpenCode[phase] = model.ModelAssignment{ProviderID: assignment.ProviderID, ModelID: assignment.ModelID, Effort: assignment.Effort}
	}
	return out
}

func projectStateStore(projectDir string) (state.Store, error) {
	root, err := resolveProjectRoot(projectDir)
	if err != nil {
		return state.Store{}, err
	}
	homeDir, err := osUserHomeDir()
	if err != nil {
		return state.Store{}, fmt.Errorf("resolve user home directory: %w", err)
	}
	return StateStoreFor(ScopeWorkspace, homeDir, root), nil
}

// SaveProjectPhaseModels guarda en el estado del proyecto las asignaciones de los
// adaptadores que nombra overrides (mapa completo, no un parche) y regenera en el
// proyecto los ficheros de agents. Si la regeneración falla, devuelve el estado al
// valor anterior y el error, de modo que el estado y los ficheros no se desvían.
// Es la escritura que hace el dashboard: no cambia el directorio actual del proceso.
func SaveProjectPhaseModels(projectDir string, agents []model.AgentID, overrides state.PhaseModelOverrides) (SyncResult, error) {
	store, err := projectStateStore(projectDir)
	if err != nil {
		return SyncResult{}, err
	}
	var previous state.InstallState
	if err := withStateStoreLock(store, func() error {
		current, readErr := store.Read()
		if errors.Is(readErr, os.ErrNotExist) {
			current = state.InstallState{}
		} else if readErr != nil {
			return fmt.Errorf("leer el estado del proyecto %s: %w; ejecuta `axiom install --scope workspace` para reescribirlo", store.Path(), readErr)
		}
		previous = current
		return store.WriteReconciled(applyOverridesToState(current, overrides))
	}); err != nil {
		return SyncResult{}, err
	}

	// Sin ningún adaptador que regenerar queda guardado el estado y no hay nada que escribir.
	if len(agents) == 0 {
		return SyncResult{NoOp: true, Scope: ScopeWorkspace}, nil
	}
	result, syncErr := SyncInWorkspace(projectDir, agents, overrides)
	if syncErr == nil {
		return result, nil
	}
	if restoreErr := withStateStoreLock(store, func() error { return store.WriteReconciled(previous) }); restoreErr != nil {
		syncErr = errors.Join(syncErr, fmt.Errorf("no se pudo devolver el estado a su valor anterior: %w", restoreErr))
	}
	return result, syncErr
}

// applyOverridesToState devuelve el estado con las asignaciones sustituidas. Un mapa
// vacío quita la clave del JSON (omitempty).
func applyOverridesToState(current state.InstallState, overrides state.PhaseModelOverrides) state.InstallState {
	if overrides.Claude != nil {
		current.ClaudePhaseAssignments = claudePhaseAssignmentsToState(overrides.Claude)
		current.ClaudeModelAssignments = nil
	}
	if overrides.OpenCode != nil {
		current.ModelAssignments = modelAssignmentsToState(overrides.OpenCode)
	}
	if overrides.Copilot != nil {
		current.CopilotPhaseAssignments = state.CopilotAssignmentsToState(overrides.Copilot)
	}
	if overrides.Kiro != nil {
		current.KiroPhaseAssignments = nil
		if len(overrides.Kiro) > 0 {
			current.KiroPhaseAssignments = maps.Clone(overrides.Kiro)
		}
	}
	return current
}
