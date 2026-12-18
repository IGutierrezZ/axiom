package dashboard

import (
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/handoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// BarrierDTO es el contrato JSON propio del dashboard para la barrera de sincronización
// multi-rol. Desacopla la API de multirole.BarrierReport, que no lleva etiquetas json.
type BarrierDTO struct {
	Satisfied     bool              `json:"satisfied"`
	Change        string            `json:"change"`
	Blockers      []string          `json:"blockers"`
	Warnings      []string          `json:"warnings"`
	Roles         []RoleStatusDTO   `json:"roles"`
	DeferredTasks []DeferredTaskDTO `json:"deferred_tasks"`
}

// RoleStatusDTO consolida el estado de un rol frente a la barrera (una entrada por rol).
type RoleStatusDTO struct {
	Role         string          `json:"role"` // identificador canónico del rol
	Name         string          `json:"name"` // nombre descriptivo opcional (puede ir vacío)
	GatePolicy   string          `json:"gate_policy"`
	Repositories []string        `json:"repositories"`
	Deliverables []string        `json:"deliverables"`
	TasksFound   bool            `json:"tasks_found"`
	Tasks        TaskProgressDTO `json:"tasks"`
	ApplyDone    bool            `json:"apply_done"`
	VerifyDone   bool            `json:"verify_done"`
	Verdict      string          `json:"verdict"` // "pass", "fail" o "missing"
	Compliant    bool            `json:"compliant"`
}

// TaskProgressDTO es el desglose numérico de tareas de un rol.
type TaskProgressDTO struct {
	Total     int     `json:"total"`
	Completed int     `json:"completed"`
	Pending   int     `json:"pending"`
	Deferred  int     `json:"deferred"` // con marcador [diferida: …]: cuentan en el total, nunca como pendientes (H-206)
	Percent   float64 `json:"percent"`
}

// DeferredTaskDTO es una tarea no concluida de un rol diferido, con su trazabilidad de origen, o una
// tarea con marcador [diferida: …] de cualquier rol, que sigue en su plan con motivo y estado.
type DeferredTaskDTO struct {
	Change       string `json:"change"`
	Role         string `json:"role"`
	TaskText     string `json:"task_text"`
	SpecRef      string `json:"spec_ref"`
	ChangeDirRef string `json:"change_dir_ref"`
	Reason       string `json:"reason,omitempty"`
	State        string `json:"state,omitempty"`
}

// NewBarrierDTO convierte el informe de barrera del dominio al contrato JSON del dashboard.
// Devuelve nil si el informe es nil. Las listas vacías se serializan como [] y no como null.
func NewBarrierDTO(r *multirole.BarrierReport) *BarrierDTO {
	if r == nil {
		return nil
	}
	dto := &BarrierDTO{
		Satisfied:     r.Satisfied,
		Change:        r.Change,
		Blockers:      nonNilStrings(r.Blockers),
		Warnings:      nonNilStrings(r.Warnings),
		Roles:         make([]RoleStatusDTO, 0, len(r.Roles)),
		DeferredTasks: make([]DeferredTaskDTO, 0, len(r.DeferredTasks)),
	}
	for _, rs := range r.Roles {
		dto.Roles = append(dto.Roles, RoleStatusDTO{
			Role:         rs.Assignment.Role,
			Name:         rs.Assignment.Name,
			GatePolicy:   string(rs.Assignment.GatePolicy),
			Repositories: nonNilStrings(rs.Assignment.Repositories),
			Deliverables: nonNilStrings(rs.Assignment.Deliverables),
			TasksFound:   rs.TasksFound,
			Tasks: TaskProgressDTO{
				Total:     rs.Tasks.Total,
				Completed: rs.Tasks.Completed,
				Pending:   rs.Tasks.Pending,
				Deferred:  rs.Tasks.Deferred,
				Percent:   rs.Tasks.Percent,
			},
			ApplyDone:  rs.ApplyDone,
			VerifyDone: rs.VerifyDone,
			Verdict:    rs.Verdict,
			Compliant:  rs.Compliant,
		})
	}
	for _, dt := range r.DeferredTasks {
		dto.DeferredTasks = append(dto.DeferredTasks, DeferredTaskDTO{
			Change:       dt.Change,
			Role:         dt.Role,
			TaskText:     dt.TaskText,
			SpecRef:      dt.SpecRef,
			ChangeDirRef: dt.ChangeDirRef,
			Reason:       dt.Reason,
			State:        dt.State,
		})
	}
	return dto
}

// NewHandoffDTO convierte un relevo del dominio al contrato JSON del dashboard.
// Devuelve nil si el relevo es nil.
func NewHandoffDTO(h *handoff.Handoff) *HandoffDTO {
	if h == nil {
		return nil
	}
	ts := ""
	if !h.Metadata.Timestamp.IsZero() {
		ts = h.Metadata.Timestamp.Format(time.RFC3339)
	}
	return &HandoffDTO{
		Metadata: HandoffMetadataDTO{
			Change:    h.Metadata.Change,
			FromPhase: string(h.Metadata.FromPhase),
			ToPhase:   string(h.Metadata.ToPhase),
			FromRole:  h.Metadata.FromRole,
			ToRole:    h.Metadata.ToRole,
			Timestamp: ts,
			Status:    string(h.Metadata.Status),
		},
		Sections: HandoffSectionsDTO{
			ExecutiveSummary:   h.Sections.ExecutiveSummary,
			Artifacts:          h.Sections.Artifacts,
			Decisions:          h.Sections.Decisions,
			RisksAndBlockers:   h.Sections.RisksAndBlockers,
			DirectInstructions: h.Sections.DirectInstructions,
		},
	}
}

// nonNilStrings garantiza que una lista vacía se serialice como [] en JSON.
func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
