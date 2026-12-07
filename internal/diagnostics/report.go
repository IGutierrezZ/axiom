// Package diagnostics da forma al diagnóstico de Axiom para quien lo consume fuera
// del texto de `axiom doctor`: el informe JSON (`axiom doctor --json` y
// `GET /api/ecosystem/doctor`) y el paquete de diagnóstico anonimizado
// (`axiom doctor --bundle` y su descarga desde el panel). Lo usan la CLI y el panel;
// no importa ninguno de los dos.
package diagnostics

import (
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
)

// Check es una comprobación del doctor en el vocabulario del informe.
type Check struct {
	Name     string `json:"name"`
	Category string `json:"category"` // sección: "global" (la máquina) o "project" (el proyecto)
	Status   string `json:"status"`   // "ok", "warning", "error"
	Details  string `json:"details"`
	// Recommendation es el remedio que propone el doctor, si lo hay.
	Recommendation string `json:"recommendation,omitempty"`
	// RemedyID es el remedio que propone el doctor (vacío si no hay).
	RemedyID string `json:"remedy_id,omitempty"`
	// Actions son las acciones ejecutables del remedio, de una lista cerrada del
	// servidor; sin ellas el remedio es manual y la interfaz no muestra botón.
	Actions []Action `json:"actions,omitempty"`
}

// Report agrupa los diagnósticos del doctor para un proyecto concreto.
type Report struct {
	Timestamp string `json:"timestamp"`
	// Project es la raíz del proyecto que se ha examinado; quien consume el
	// informe lo compara con el proyecto abierto para descartar respuestas viejas.
	Project string `json:"project"`
	// Healthy es false si alguna comprobación, global o del proyecto, ha fallado.
	Healthy bool    `json:"healthy"`
	Checks  []Check `json:"checks"`
}

// Action es una acción de remedio que el panel puede ejecutar con
// POST /api/ecosystem/doctor/action.
type Action struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Mode es automatic o confirmation.
	Mode string `json:"mode"`
	// NeedsConfirmation es true cuando la acción escribe y debe confirmarla una persona.
	NeedsConfirmation bool `json:"needs_confirmation"`
}

var actionLabel = map[doctor.ActionID]string{
	doctor.ActionSkillCheck:        "Ejecutar axiom skill check",
	doctor.ActionSkillIndexRefresh: "Regenerar índice de skills",
	doctor.ActionSync:              "Ejecutar axiom sync",
}

// NewReport traduce el resultado del doctor sobre la raíz project al informe.
func NewReport(result doctor.Report, project string, now time.Time) Report {
	report := Report{
		Timestamp: now.UTC().Format(time.RFC3339),
		Project:   project,
		Healthy:   !result.Failed(),
		Checks:    make([]Check, 0, len(result.Checks)),
	}
	for _, c := range result.Checks {
		check := Check{
			Name:     string(c.Name),
			Category: string(c.Scope),
			Status:   statusView(c.Status),
			Details:  c.Detail,
		}
		if c.Remedy != nil {
			check.Recommendation = c.Remedy.Description
			check.RemedyID = string(c.Remedy.ID)
			check.Actions = actionsView(c.Remedy.ID)
		}
		report.Checks = append(report.Checks, check)
	}
	return report
}

// statusView traduce el estado del doctor al vocabulario del informe.
func statusView(status doctor.Status) string {
	switch status {
	case doctor.StatusPass:
		return "ok"
	case doctor.StatusWarn:
		return "warning"
	default:
		return "error"
	}
}

// actionsView traduce las acciones del remedio al contrato del informe.
func actionsView(id doctor.RemedyID) []Action {
	var out []Action
	for _, a := range doctor.ActionsFor(id) {
		out = append(out, Action{ID: string(a.ID), Label: actionLabel[a.ID], Mode: string(a.Mode), NeedsConfirmation: a.NeedsConfirmation()})
	}
	return out
}
