package dashboard

// IncrementSummaryDTO resume el estado y progreso de un cambio SDD.
type IncrementSummaryDTO struct {
	Name                 string   `json:"name"`
	Type                 string   `json:"type"` // "active" o "archived"
	Phase                string   `json:"phase"`
	TasksTotal           int      `json:"tasks_total"`
	TasksCompleted       int      `json:"tasks_completed"`
	ProgressPct          int      `json:"progress_pct"`
	Date                 string   `json:"date,omitempty"`
	PendingSpec          bool     `json:"pending_spec"`
	ReadyForDesign       bool     `json:"ready_for_design"`
	WaitingRoles         bool     `json:"waiting_roles"`
	PendingRoles         []string `json:"pending_roles,omitempty"`
	ReadyForGlobalVerify bool     `json:"ready_for_global_verify"`
	ReadyForArchive      bool     `json:"ready_for_archive"`
	ChangeType           string   `json:"change_type,omitempty"`
	IsBug                bool     `json:"is_bug"`
	// Title es el título legible de una feature ODD (el encabezado de su documento); vacío en SDD.
	Title string `json:"title,omitempty"`
	// ExternalRef es la referencia del work item de origen (`<alias>:<id>`): en SDD, la de
	// context/work-item.json; en ODD, la línea `external_ref:` de la cabecera. Vacía sin work item.
	ExternalRef string `json:"external_ref,omitempty"`
	// WorktreePath y Branch indican dónde vive un cambio que se lee de un worktree registrado
	// (RF-WEB-11): la ruta absoluta del worktree y su rama. Ausentes, el cambio está en el checkout
	// principal. Los campos de INC-25 van en camelCase (design D-20), a diferencia del resto del DTO.
	WorktreePath string `json:"worktreePath,omitempty"`
	Branch       string `json:"branch,omitempty"`
	// PendingArchive marca un cambio activo ya presente en la rama de integración que aún no se
	// ha archivado (RF-BRA-21). Es informativo: no bloquea nada.
	PendingArchive bool `json:"pendingArchive,omitempty"`
	// NextRecommended es el `nextRecommended` del status nativo de un cambio activo, y PendingGate la
	// compuerta que espera con `await-gate` (H-29). Vacíos si el status no se pudo leer: entonces las
	// banderas salen de los ficheros.
	NextRecommended string `json:"nextRecommended,omitempty"`
	PendingGate     string `json:"pendingGate,omitempty"`
}
