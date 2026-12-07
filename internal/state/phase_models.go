package state

import "github.com/IGutierrezZ/axiom/v4/internal/model"

// PhaseModelOverrides sustituye las asignaciones de modelo por fase de uno o más
// adaptadores durante una sincronización. Un mapa nil deja el adaptador como está
// (se restauran las asignaciones del estado); un mapa no nil, aunque esté vacío, es
// el resultado completo: vaciarlo quita todas las asignaciones del adaptador.
type PhaseModelOverrides struct {
	Claude   map[string]model.ClaudePhaseAssignment
	OpenCode map[string]model.ModelAssignment
	Copilot  map[string]model.CopilotPhaseAssignment
}

// ApplyTo escribe las sustituciones en la selección. Con un receptor nil no hace nada.
func (o *PhaseModelOverrides) ApplyTo(selection *model.Selection) {
	if o == nil {
		return
	}
	if o.Claude != nil {
		selection.ClaudePhaseAssignments = o.Claude
		// El mapa antiguo de solo modelo, si lo hubiera, ya no aplica: la elección del
		// usuario por fase lo sustituye entero.
		selection.ClaudeModelAssignments = nil
	}
	if o.OpenCode != nil {
		selection.ModelAssignments = o.OpenCode
	}
	if o.Copilot != nil {
		selection.CopilotPhaseAssignments = o.Copilot
	}
}

// ProjectPhaseModels son las asignaciones de modelo por fase guardadas en el estado
// del proyecto (.axiom/state.json), ya convertidas a los tipos del modelo.
type ProjectPhaseModels struct {
	Agents []string
	// SDDMode es el modo SDD de OpenCode guardado («single» o «multi»); vacío si no consta.
	SDDMode  string
	Claude   map[string]model.ClaudePhaseAssignment
	OpenCode map[string]model.ModelAssignment
	Copilot  map[string]model.CopilotPhaseAssignment
}
