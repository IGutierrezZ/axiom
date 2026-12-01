package dashboard

import (
	"github.com/IGutierrezZ/axiom/v3/internal/acceptancetests/marks"
	"github.com/IGutierrezZ/axiom/v3/internal/branch"
	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/integrations/manifest"
)

// WorkspaceDTO representa el estado global y configuración del espacio de trabajo.
type WorkspaceDTO struct {
	Name            string              `json:"name"`
	Topology        string              `json:"topology"`
	SpecsRepository string              `json:"specs_repository"`
	Root            string              `json:"root"`
	Roles           map[string]RoleMeta `json:"roles"`
	Compliant       bool                `json:"compliant"`
	Message         string              `json:"message"`
	IsConfigured    bool                `json:"is_configured"`
	DetectedTech    interface{}         `json:"detected_tech,omitempty"`
	// BranchPolicy es la política de ramas efectiva del proyecto (RF-WEB-01): la del bloque `git:`
	// con los valores por defecto aplicados. Solo lectura (RF-WEB-10).
	BranchPolicy BranchPolicyDTO `json:"branchPolicy"`
	// Repositories son las entradas de `repositories:` tal como se declararon, en solo lectura
	// (RF-WEB-01, RF-WEB-10). Es siempre un array, vacío sin entradas.
	Repositories []RepositoryPolicyDTO `json:"repositories"`
}

// SettingDTO es una clave del catálogo de ajustes del proyecto (RF-WEB-18) con su valor tal como
// está escrito en axiom.yaml. Value es null cuando la clave no está declarada.
type SettingDTO struct {
	Key            string   `json:"key"`
	Section        string   `json:"section"`
	Label          string   `json:"label"`
	Description    string   `json:"description"`
	Effect         string   `json:"effect"`
	Type           string   `json:"type"`
	Allowed        []string `json:"allowed,omitempty"`
	Topologies     []string `json:"topologies"`
	Editable       bool     `json:"editable"`
	ReadOnlyReason string   `json:"readOnlyReason,omitempty"`
	Required       bool     `json:"required"`
	Default        string   `json:"default,omitempty"`
	Declared       bool     `json:"declared"`
	Value          any      `json:"value"`
	Plugin         string   `json:"plugin,omitempty"`
	Format         string   `json:"format,omitempty"`
	Min            *int     `json:"min,omitempty"`
	Max            *int     `json:"max,omitempty"`
	Line           int      `json:"line,omitempty"`
}

// SettingsDTO es la respuesta de `GET /api/settings`: el catálogo expandido para el axiom.yaml
// del proyecto, con la revisión que debe devolver el siguiente PUT.
type SettingsDTO struct {
	ConfigPath         string       `json:"configPath"`
	Revision           string       `json:"revision"`
	Topology           string       `json:"topology"`
	ISO                bool         `json:"iso"`
	Writable           bool         `json:"writable"`
	WriteBlockedReason string       `json:"writeBlockedReason,omitempty"`
	DocumentErrors     []string     `json:"documentErrors"`
	Entries            []SettingDTO `json:"entries"`
}

// SettingsPutRequest es el cuerpo de `PUT /api/settings`: un lote de cambios de claves del catálogo
// sobre la revisión leída. Un valor null retira la clave.
type SettingsPutRequest struct {
	Revision string         `json:"revision"`
	Changes  map[string]any `json:"changes"`
}

// SettingsPutResponse es la respuesta correcta de `PUT /api/settings`.
type SettingsPutResponse struct {
	Settings *SettingsDTO `json:"settings"`
	Changed  bool         `json:"changed"`
	Warnings []string     `json:"warnings"`
}

// PersonalSettingsDTO son las preferencias personales del proyecto activo que viven en el hub y no
// en axiom.yaml (RF-WEB-20): hoy, si el proyecto se sincroniza solo con `git fetch`.
type PersonalSettingsDTO struct {
	Autofetch bool   `json:"autofetch"`
	Path      string `json:"path"`
}

// settingsErrorBody es el cuerpo de error de /api/settings: código tipado, mensaje en castellano y,
// con `validation_failed`, una violación por elemento.
type settingsErrorBody struct {
	Code       string   `json:"code,omitempty"`
	Error      string   `json:"error"`
	Violations []string `json:"violations,omitempty"`
}

// BranchPolicyDTO es la política de ramas efectiva del workspace.
type BranchPolicyDTO struct {
	IntegrationBranch string `json:"integrationBranch"`
	BranchPrefix      string `json:"branchPrefix"`
}

// RepositoryPolicyDTO es una entrada de `repositories:`. Un campo vacío (omitido en el JSON)
// significa que el repositorio hereda el valor del workspace.
type RepositoryPolicyDTO struct {
	Path              string `json:"path"`
	IntegrationBranch string `json:"integrationBranch,omitempty"`
	BranchPrefix      string `json:"branchPrefix,omitempty"`
}

// RoleMeta describe un rol dentro del espacio de trabajo.
type RoleMeta struct {
	Name         string   `json:"name"`
	GatePolicy   string   `json:"gate_policy"`
	Repositories []string `json:"repositories"`
	Tech         []string `json:"tech"`
}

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
	// WorktreePath y Branch indican dónde vive un cambio que se lee de un worktree registrado
	// (RF-WEB-11): la ruta absoluta del worktree y su rama. Ausentes, el cambio está en el checkout
	// principal. Los campos de INC-25 van en camelCase (design D-20), a diferencia del resto del DTO.
	WorktreePath string `json:"worktreePath,omitempty"`
	Branch       string `json:"branch,omitempty"`
	// PendingArchive marca un cambio activo ya presente en la rama de integración que aún no se
	// ha archivado (RF-BRA-21). Es informativo: no bloquea nada.
	PendingArchive bool `json:"pendingArchive,omitempty"`
}

// ArtifactFileDTO es un fichero de artefacto del cambio (una spec de dominio o un plan de tareas).
// Path es relativo a la carpeta del cambio y usa `/` (p. ej. `specs/a/spec.md`, `tasks.core.md`).
type ArtifactFileDTO struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// IncrementDetailDTO contiene el detalle estructurado de un cambio y sus artefactos.
type IncrementDetailDTO struct {
	Summary     IncrementSummaryDTO `json:"summary"`
	HasProposal bool                `json:"has_proposal"`
	HasSpec     bool                `json:"has_spec"`
	HasDesign   bool                `json:"has_design"`
	HasTasks    bool                `json:"has_tasks"`
	HasVerify   bool                `json:"has_verify"`
	HasArchive  bool                `json:"has_archive"`
	Proposal    string              `json:"proposal,omitempty"`
	// Specs y Tasks listan todos los ficheros del artefacto (nunca null). HasSpec y HasTasks son
	// verdaderos cuando la lista no está vacía.
	Specs         []ArtifactFileDTO `json:"specs"`
	Design        string            `json:"design,omitempty"`
	Tasks         []ArtifactFileDTO `json:"tasks"`
	VerifyReport  string            `json:"verify_report,omitempty"`
	ArchiveReport string            `json:"archive_report,omitempty"`
	BarrierReport *BarrierDTO       `json:"barrier_report,omitempty"`
	// Explainer es el estado del HTML explicativo del cambio (nunca null).
	Explainer IncrementExplainerDTO `json:"explainer"`
	// AcceptanceTests es la batería pruebas.md del cambio (RF-WEB-17). Se omite (nil) para
	// incrementos ODD, sin carpeta de cambio o archivados; la pestaña lo trata como no activo.
	AcceptanceTests *IncrementAcceptanceTestsDTO `json:"acceptance_tests,omitempty"`
}

// IncrementAcceptanceTestsDTO resume la batería de pruebas de aceptación para la pestaña «Pruebas».
// Se calcula con la misma función que `axiom sdd tests check` y `axiom sdd status`.
type IncrementAcceptanceTestsDTO struct {
	Active       bool                   `json:"active"`
	Environments []string               `json:"environments,omitempty"`
	Error        string                 `json:"error,omitempty"`
	Present      bool                   `json:"present"`
	Warning      string                 `json:"warning,omitempty"`
	Cases        []AcceptanceCaseDTO    `json:"cases"`
	Scenarios    AcceptanceCoverageDTO  `json:"scenarios"`
	Requirements AcceptanceCoverageDTO  `json:"requirements"`
	CaseCount    int                    `json:"case_count"`
	Findings     []AcceptanceFindingDTO `json:"findings"`
	// Marks son las marcas de ejecución por entorno de pruebas.md (C-06-d, RF-WEB-17). Se omite
	// cuando no se pudo localizar el workspace.
	Marks *AcceptanceMarksDTO `json:"marks,omitempty"`
}

// MarksRefusalDTO es un rechazo tipado: código estable, mensaje en castellano y continuación.
type MarksRefusalDTO struct {
	Code         string `json:"code"`
	Error        string `json:"error"`
	Continuation string `json:"continuation"`
}

// AcceptanceMarksDTO es la proyección de las marcas para la pestaña «Pruebas». Con Available
// falso solo lleva Unavailable (la pestaña queda de solo lectura); con Available verdadero lleva
// la matriz, el resumen que calcula `axiom sdd status` (el mismo texto) y las pendientes de publicar.
type AcceptanceMarksDTO struct {
	Available   bool             `json:"available"`
	Unavailable *MarksRefusalDTO `json:"unavailable,omitempty"`
	// Environments son los entornos declarados, en su orden.
	Environments []string `json:"environments,omitempty"`
	// Cells son los pares aplicables (caso, entorno) con su marca vigente.
	Cells []MarkCellDTO `json:"cells,omitempty"`
	// Summary y SummaryText son el resumen por entorno de sddstatus.AcceptanceMarksFor.
	Summary     []marks.EnvSummary `json:"summary,omitempty"`
	SummaryText string             `json:"summaryText,omitempty"`
	Orphans     int                `json:"orphans"`
	Invalid     int                `json:"invalid"`
	// Pending son las marcas locales ausentes de la versión publicada; PendingUnavailable el
	// rechazo tipado cuando no se pudo leer (entonces Pending va vacío).
	Pending            []MarkEntryDTO   `json:"pending"`
	PendingUnavailable *MarksRefusalDTO `json:"pendingUnavailable,omitempty"`
	// Remote y Branch son el remoto y la rama de la publicación.
	Remote string `json:"remote,omitempty"`
	Branch string `json:"branch,omitempty"`
	// NoteMax y CommitMax son los límites (en caracteres) que valida el servidor.
	NoteMax   int `json:"noteMax"`
	CommitMax int `json:"commitMax"`
	// Error es un fichero de marcas o una batería ilegible: sin matriz ni recuentos.
	Error string `json:"error,omitempty"`
}

// MarkEntryDTO es una marca de ejecución.
type MarkEntryDTO struct {
	Case        string `json:"case"`
	Environment string `json:"environment"`
	Result      string `json:"result"`
	By          string `json:"by"`
	At          string `json:"at"`
	Commit      string `json:"commit"`
	PlanDigest  string `json:"plan_digest"`
	Note        string `json:"note"`
}

// MarkCellDTO es el estado de un par aplicable. State es el resultado vigente (ok, ko, blocked,
// n/a), `stale` o `unmarked`; Current es la marca vigente y Stale la última caducada.
type MarkCellDTO struct {
	Case        string        `json:"case"`
	Environment string        `json:"environment"`
	State       string        `json:"state"`
	Current     *MarkEntryDTO `json:"current,omitempty"`
	Stale       *MarkEntryDTO `json:"stale,omitempty"`
}

// AcceptanceCoverageDTO es un recuento cubiertos sobre total.
type AcceptanceCoverageDTO struct {
	Covered int `json:"covered"`
	Total   int `json:"total"`
}

// AcceptanceCaseDTO es una fila de la tabla de pruebas.md (nueve columnas y su línea).
type AcceptanceCaseDTO struct {
	Line          int    `json:"line"`
	ID            string `json:"id"`
	Role          string `json:"role"`
	Type          string `json:"type"`
	Priority      string `json:"priority"`
	Preconditions string `json:"preconditions"`
	Steps         string `json:"steps"`
	Expected      string `json:"expected"`
	Cubre         string `json:"cubre"`
	Environments  string `json:"environments"`
}

// AcceptanceFindingDTO es un hallazgo del cruce de pruebas.md con las specs delta.
type AcceptanceFindingDTO struct {
	Code    string `json:"code"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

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
	Percent   float64 `json:"percent"`
}

// DeferredTaskDTO es una tarea no concluida de un rol diferido, con su trazabilidad de origen.
type DeferredTaskDTO struct {
	Change       string `json:"change"`
	Role         string `json:"role"`
	TaskText     string `json:"task_text"`
	SpecRef      string `json:"spec_ref"`
	ChangeDirRef string `json:"change_dir_ref"`
}

// HandoffDTO es el contrato JSON propio del dashboard para un relevo handoff.md.
// Desacopla la API de handoff.Handoff, cuyos tipos no llevan etiquetas json.
type HandoffDTO struct {
	Metadata HandoffMetadataDTO `json:"metadata"`
	Sections HandoffSectionsDTO `json:"sections"`
}

// HandoffMetadataDTO refleja el frontmatter del handoff; timestamp va en RFC 3339 o vacío si no existe.
type HandoffMetadataDTO struct {
	Change    string `json:"change"`
	FromPhase string `json:"from_phase"`
	ToPhase   string `json:"to_phase"`
	FromRole  string `json:"from_role"`
	ToRole    string `json:"to_role"`
	Timestamp string `json:"timestamp"`
	Status    string `json:"status"`
}

// HandoffSectionsDTO contiene el texto de las cinco secciones obligatorias del handoff.
type HandoffSectionsDTO struct {
	ExecutiveSummary   string `json:"executive_summary"`
	Artifacts          string `json:"artifacts"`
	Decisions          string `json:"decisions"`
	RisksAndBlockers   string `json:"risks_and_blockers"`
	DirectInstructions string `json:"direct_instructions"`
}

// SkillDTO representa una skill disponible en el proyecto.
type SkillDTO struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Description string `json:"description"`
	Trigger     string `json:"trigger,omitempty"`
}

// SkillProposalDTO representa una propuesta pendiente de aprobación en el buzón transitorio.
type SkillProposalDTO struct {
	Name          string            `json:"name"`
	Origin        string            `json:"origin"`
	Source        string            `json:"source"`
	Verified      bool              `json:"verified"`
	Role          string            `json:"role,omitempty"`
	DetectedBy    string            `json:"detected_by"`
	Justification string            `json:"justification"`
	CreatedAt     string            `json:"created_at"`
	SkillMD       string            `json:"skill_md"`
	SHA256        map[string]string `json:"sha256,omitempty"`
}

// SkillActionDTO modela las solicitudes de escaneo, aprobación o rechazo de skills.
type SkillActionDTO struct {
	Name    string `json:"name,omitempty"`
	Role    string `json:"role,omitempty"`
	Offline bool   `json:"offline,omitempty"`
}

// ProjectListDTO encapsula la lista de proyectos registrados y el activo.
type ProjectListDTO struct {
	ActiveWorkspace string        `json:"active_workspace"`
	Projects        []interface{} `json:"projects"`
}

// ProjectSwitchRequest representa la solicitud para conmutar el workspace activo.
type ProjectSwitchRequest struct {
	ID   string `json:"id,omitempty"`
	Path string `json:"path,omitempty"`
}

// ProjectAddRequest representa la solicitud para registrar un proyecto en el Hub. Las
// preferencias personales de worktree (RF-HUB-07) son opcionales: vacías, no se guarda ninguna.
type ProjectAddRequest struct {
	Path         string `json:"path"`
	Name         string `json:"name,omitempty"`
	Topology     string `json:"topology,omitempty"`
	WorktreeMode string `json:"worktree_mode,omitempty"`
	WorktreeRoot string `json:"worktree_root,omitempty"`
}

// ProjectInitRequest representa la solicitud para inicializar un proyecto.
type ProjectInitRequest struct {
	Path     string `json:"path,omitempty"`
	Name     string `json:"name,omitempty"`
	Topology string `json:"topology,omitempty"`
	// SpecsRepository es, solo en multirepo, el repositorio de especificaciones propio
	// (ruta relativa a la carpeta del proyecto).
	SpecsRepository string          `json:"specs_repository,omitempty"`
	Roles           []hub.RoleInput `json:"roles,omitempty"`
	// Adapters son los adaptadores (agentes) que se instalan en el proyecto, en modo
	// workspace, una vez escrito. Opcional: sin ninguno el proyecto queda sin adaptadores.
	Adapters     []string `json:"adapters,omitempty"`
	WorktreeMode string   `json:"worktree_mode,omitempty"`
	WorktreeRoot string   `json:"worktree_root,omitempty"`
}

// WorktreePrefsDTO son unas preferencias personales de worktree (RF-HUB-07): el modo y la
// raíz de worktrees. Es el cuerpo del PUT de `/api/projects/active/worktree-prefs` y, en las
// respuestas, la forma de `worktree_prefs` (lo guardado en el hub, donde un campo vacío es «sin
// preferencia») y de `effective_worktree_prefs` (lo que rige, con los valores por defecto
// aplicados, nunca vacío). Los campos se emiten siempre, también vacíos.
type WorktreePrefsDTO struct {
	Mode string `json:"mode"`
	Root string `json:"root"`
}

// ProjectDTO es un proyecto del listado `GET /api/projects`: su entrada del hub más las
// preferencias de worktree guardadas y las efectivas. Los campos de la entrada se mantienen
// planos, de modo que los clientes anteriores siguen leyendo el listado igual.
type ProjectDTO struct {
	hub.WorkspaceRecord
	WorktreePrefs          WorktreePrefsDTO `json:"worktree_prefs"`
	EffectiveWorktreePrefs WorktreePrefsDTO `json:"effective_worktree_prefs"`
}

// ProjectWorktreePrefsDTO es la respuesta de `GET|PUT /api/projects/active/worktree-prefs`:
// el proyecto activo y sus preferencias de worktree, guardadas y efectivas.
type ProjectWorktreePrefsDTO struct {
	ID                     string           `json:"id"`
	Path                   string           `json:"path"`
	WorktreePrefs          WorktreePrefsDTO `json:"worktree_prefs"`
	EffectiveWorktreePrefs WorktreePrefsDTO `json:"effective_worktree_prefs"`
}

// MigrateCumulativeRequest representa la solicitud para transferir tareas pendientes de un rol no bloqueante.
type MigrateCumulativeRequest struct {
	Change string `json:"change"`
	Role   string `json:"role"`
}

// CreateIncrementRequest define los parámetros para crear un nuevo incremento SDD.
type CreateIncrementRequest struct {
	Name         string `json:"name"`
	Intent       string `json:"intent"`
	Type         string `json:"type,omitempty"`          // "feature", "fix", "refactor", "architecture"
	ProposalBody string `json:"proposal_body,omitempty"` // INC-19: cuerpo ya renderizado (promoción ODD), sustituye la plantilla generada cuando no está vacío
	// Mode es la respuesta a un `decision_required` (RF-WEB-09): `worktree` o `in_place`. Vacío, rige
	// el modo efectivo que resuelve `ensure` (registro, hub o `worktree`); el valor se registra por cambio.
	Mode string `json:"mode,omitempty"`
}

// CreateIncrementResponse reporta el resultado de la creación de un incremento.
type CreateIncrementResponse struct {
	Success bool   `json:"success"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

// IncrementActionRequest define la acción a ejecutar sobre un incremento activo.
type IncrementActionRequest struct {
	Name string `json:"name"`
}

// IncrementActionResponse reporta el resultado de una acción SDD (continue, verify, etc.).
type IncrementActionResponse struct {
	Success    bool   `json:"success"`
	ChangeName string `json:"change_name"`
	Action     string `json:"action"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
}

// CreateHandoffRequest define los campos para crear o actualizar un handoff estructurado.
type CreateHandoffRequest struct {
	Change           string `json:"change"`
	FromPhase        string `json:"from_phase"`
	ToPhase          string `json:"to_phase"`
	FromRole         string `json:"from_role"`
	ToRole           string `json:"to_role"`
	Status           string `json:"status"`
	ExecutiveSummary string `json:"executive_summary"`
	Artifacts        string `json:"artifacts"`
	Decisions        string `json:"decisions"`
	Risks            string `json:"risks"`
	Instructions     string `json:"instructions"`
}

// CreateHandoffResponse reporta el resultado del registro del handoff.
type CreateHandoffResponse struct {
	Success  bool   `json:"success"`
	Change   string `json:"change"`
	FilePath string `json:"file_path"`
	Message  string `json:"message"`
}

// DoctorCheck representa el resultado de un chequeo individual del doctor. Es el
// resultado estructurado de internal/doctor con los estados que ya entiende la
// interfaz (pass/warn/fail se traducen a ok/warning/error).
type DoctorCheck struct {
	Name     string `json:"name"`
	Category string `json:"category"` // sección: "global" (la máquina) o "project" (el proyecto abierto)
	Status   string `json:"status"`   // "ok", "warning", "error"
	Details  string `json:"details"`
	// Recommendation es el remedio que propone el doctor, si lo hay.
	Recommendation string `json:"recommendation,omitempty"`
	// RemedyID es el remedio que propone el doctor (vacío si no hay).
	RemedyID string `json:"remedy_id,omitempty"`
	// Actions son las acciones ejecutables del remedio, de una lista cerrada del
	// servidor; sin ellas el remedio es manual y la interfaz no muestra botón.
	Actions []DoctorAction `json:"actions,omitempty"`
}

// DoctorReport agrupa los diagnósticos del doctor para un proyecto concreto.
type DoctorReport struct {
	Timestamp string `json:"timestamp"`
	// Project es la raíz del proyecto que se ha examinado; quien consume el
	// informe lo compara con el proyecto abierto para descartar respuestas viejas.
	Project string `json:"project"`
	// Healthy es false si alguna comprobación, global o del proyecto, ha fallado.
	Healthy bool          `json:"healthy"`
	Checks  []DoctorCheck `json:"checks"`
}

// BackupItem describe un snapshot o respaldo gestionado en ~/.axiom/backups/.
type BackupItem struct {
	Name        string `json:"name"`
	Created     string `json:"created"`
	Description string `json:"description"`
	Pinned      bool   `json:"pinned"`
	// Source es la operación que creó el respaldo (install, sync, upgrade, uninstall o manual);
	// vacío en los manifiestos antiguos.
	Source    string   `json:"source,omitempty"`
	Files     []string `json:"files,omitempty"`
	SizeBytes int64    `json:"size_bytes,omitempty"`
}

// BackupActionRequest define la solicitud para crear, restaurar, fijar o soltar un respaldo.
// Pinned solo lo usa POST /api/ecosystem/backups/pin, que lo exige.
type BackupActionRequest struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Pinned      *bool  `json:"pinned,omitempty"`
}

// EcosystemSyncRequest encapsula los parámetros de sincronización desde la API.
type EcosystemSyncRequest struct {
	Scope string `json:"scope,omitempty"`
}

// EcosystemUpgradeRequest encapsula los parámetros de actualización de herramientas desde la API.
type EcosystemUpgradeRequest struct {
	Channel string `json:"channel,omitempty"`
}

// EcosystemActionResponse reporta el resultado de operaciones como Sync o Upgrade.
//
// Sequence y Phases son adiciones opcionales (D-07): solo el endpoint encadenado
// upgrade->sync los puebla. Cualquier otro consumidor del DTO (por ejemplo
// POST /api/ecosystem/backups/restore) no se ve obligado a poblarlos y los
// lectores que no conozcan phases leen exactamente el documento anterior.
type EcosystemActionResponse struct {
	Success  bool             `json:"success"`
	Action   string           `json:"action"`
	Message  string           `json:"message"`
	Output   []string         `json:"output,omitempty"`
	Error    string           `json:"error,omitempty"`
	Sequence string           `json:"sequence,omitempty"`
	Phases   *EcosystemPhases `json:"phases,omitempty"`
}

// EcosystemPhases agrupa el reporte por fases de la cadena upgrade->sync,
// en orden de ejecución (D-07, RF-UPD-04).
type EcosystemPhases struct {
	Upgrade UpgradePhaseReport `json:"upgrade"`
	Sync    SyncPhaseReport    `json:"sync"`
}

// UpgradePhaseReport describe la fase upgrade de la cadena.
//
// Los campos obligatorios del contrato (success, status, restart_required,
// manual_hint) van SIN omitempty para que siempre estén presentes en el JSON
// (D-07).
type UpgradePhaseReport struct {
	Success         bool     `json:"success"`
	Status          string   `json:"status"`
	RestartRequired bool     `json:"restart_required"`
	ManualHint      string   `json:"manual_hint"`
	Output          []string `json:"output,omitempty"`
	Error           string   `json:"error,omitempty"`
}

// SyncPhaseReport describe la fase sync de la cadena.
//
// Los campos obligatorios del contrato (success, executed, skipped_reason) van
// SIN omitempty para que siempre estén presentes en el JSON (D-07).
type SyncPhaseReport struct {
	Success       bool     `json:"success"`
	Executed      bool     `json:"executed"`
	SkippedReason string   `json:"skipped_reason"`
	Files         []string `json:"files,omitempty"`
	Output        []string `json:"output,omitempty"`
	Error         string   `json:"error,omitempty"`
}

// ModelConfigItem describe la configuración o asignación de un modelo de IA.
type ModelConfigItem struct {
	Agent       string `json:"agent"`
	Role        string `json:"role"`
	Model       string `json:"model"`
	Reasoning   string `json:"reasoning,omitempty"`
	Environment string `json:"environment,omitempty"`
}

// ModelAssignmentsDTO agrupa la configuración de modelos de IA y la persona activa.
//
// ActivePersona y Assignments (la lista plana de opencode.json) se mantienen tal como
// eran; Adapters añade, por cada adaptador instalado en el proyecto abierto, sus
// asignaciones por fase y las opciones elegibles. AdaptersError no vacío dice por qué no
// se pudieron leer (por ejemplo, un estado del proyecto ilegible).
type ModelAssignmentsDTO struct {
	ActivePersona string             `json:"active_persona"`
	Assignments   []ModelConfigItem  `json:"assignments"`
	Adapters      []AdapterModelsDTO `json:"adapters"`
	AdaptersError string             `json:"adapters_error,omitempty"`
}

// PhaseModelDTO es el modelo y el esfuerzo de una fase. Model vacío significa sin
// asignación (la fase hereda); Effort vacío, el esfuerzo por defecto del modelo. Para
// OpenCode Model es «proveedor/modelo» y Effort la variante; para Claude Code, un alias
// (opus, sonnet…); para Copilot, el nombre «Modelo (copilot)» en texto libre.
type PhaseModelDTO struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

// EffortModelOptionDTO es un modelo elegible con los esfuerzos que admite.
type EffortModelOptionDTO struct {
	ID      string   `json:"id"`
	Efforts []string `json:"efforts"`
}

// ProviderOptionDTO es un proveedor del catálogo de OpenCode con sus modelos.
type ProviderOptionDTO struct {
	ID     string                  `json:"id"`
	Name   string                  `json:"name"`
	Models []CatalogModelOptionDTO `json:"models"`
}

// CatalogModelOptionDTO es un modelo del catálogo de OpenCode y sus variantes (esfuerzos).
type CatalogModelOptionDTO struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Variants []string `json:"variants"`
}

// ModelOptionsDTO son las opciones elegibles de un adaptador. Models (Claude Code),
// Providers (OpenCode) y Suggestions (Copilot, con FreeText) son excluyentes según el
// adaptador. CatalogError explica por qué falta el catálogo de OpenCode.
type ModelOptionsDTO struct {
	Models       []EffortModelOptionDTO `json:"models,omitempty"`
	Providers    []ProviderOptionDTO    `json:"providers,omitempty"`
	CatalogError string                 `json:"catalog_error,omitempty"`
	Suggestions  []string               `json:"suggestions,omitempty"`
	FreeText     bool                   `json:"free_text,omitempty"`
}

// AdapterModelsDTO es el bloque de un adaptador: sus fases en orden, las asignaciones
// guardadas, los valores por defecto cuando no hay asignación y las opciones. Destinations
// dice dónde se regeneran los ficheros al guardar y Notes avisa de límites que le tocan.
type AdapterModelsDTO struct {
	ID           string                   `json:"id"`
	Name         string                   `json:"name"`
	Phases       []string                 `json:"phases"`
	Assignments  map[string]PhaseModelDTO `json:"assignments"`
	Defaults     map[string]PhaseModelDTO `json:"defaults,omitempty"`
	Options      ModelOptionsDTO          `json:"options"`
	Destinations []string                 `json:"destinations,omitempty"`
	Notes        []string                 `json:"notes,omitempty"`
}

// ModelsSaveRequest es el cuerpo de POST /api/ecosystem/models: el adaptador y las fases a
// cambiar. Una fase con Model vacío se quita; las que no aparecen se conservan.
type ModelsSaveRequest struct {
	Adapter     string                   `json:"adapter"`
	Assignments map[string]PhaseModelDTO `json:"assignments"`
}

// ModelsSaveResponse es el resultado de guardar: las asignaciones resultantes del
// adaptador, los ficheros regenerados (relativos al proyecto si caben en él) y avisos de
// lo que no se regeneró desde aquí.
type ModelsSaveResponse struct {
	Adapter     string                   `json:"adapter"`
	Assignments map[string]PhaseModelDTO `json:"assignments"`
	Regenerated []string                 `json:"regenerated"`
	Notes       []string                 `json:"notes,omitempty"`
}

// SpecsSyncStatusDTO reporta el estado de sincronización Git del repositorio de especificaciones (ODD-5.4).
type SpecsSyncStatusDTO struct {
	IsGitRepo   bool   `json:"is_git_repo"`
	Path        string `json:"path"`
	Branch      string `json:"branch"`
	Remote      string `json:"remote"`
	Behind      int    `json:"behind"`
	Ahead       int    `json:"ahead"`
	SyncWarning string `json:"sync_warning,omitempty"`
	LastChecked string `json:"last_checked"`
	// LastFetch es el instante (RFC 3339) del último fetch correcto; vacío si nunca se comprobó.
	LastFetch string `json:"last_fetch,omitempty"`
}

// ProjectAgentDTO es un agente del catálogo visto desde el proyecto activo
// (GET /api/agents): si Axiom lo admite, si se detecta en el equipo, si está
// instalado en el proyecto y si se puede instalar en él (ámbito workspace).
// Reason explica en castellano por qué no se puede instalar en el proyecto.
type ProjectAgentDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Supported bool   `json:"supported"`
	Detected  bool   `json:"detected"`
	Installed bool   `json:"installed"`
	Workspace bool   `json:"workspace"`
	Reason    string `json:"reason,omitempty"`
}

// ProjectAgentsDTO es la respuesta de GET /api/agents. Project dice si la raíz activa es un
// proyecto de Axiom (sin él no se puede instalar). Recorded dice si el estado
// del proyecto registra su lista de agentes: sin ella ninguno figura como
// instalado (la lista global no cuenta). StateError lleva el motivo cuando el
// estado del proyecto no se pudo leer.
type ProjectAgentsDTO struct {
	ProjectRoot string            `json:"project_root"`
	Project     bool              `json:"project"`
	Recorded    bool              `json:"recorded"`
	StateError  string            `json:"state_error,omitempty"`
	Agents      []ProjectAgentDTO `json:"agents"`
}

// AgentInstallRequest es el cuerpo de POST /api/agents/install: un único agente.
type AgentInstallRequest struct {
	Agent string `json:"agent"`
}

// AgentInstallResponse es el resultado de instalar un agente en el proyecto activo.
type AgentInstallResponse struct {
	Success bool     `json:"success"`
	Agent   string   `json:"agent"`
	Message string   `json:"message"`
	Agents  []string `json:"agents,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// IncrementExplainerDTO resume el HTML explicativo de un cambio para la pestaña «Explicación».
type IncrementExplainerDTO struct {
	Sealed  string         `json:"sealed"`  // yes|no
	Enabled bool           `json:"enabled"` // sealed yes y almacén de ficheros
	Error   string         `json:"error,omitempty"`
	Items   []ExplainerDTO `json:"items"` // spec y design con Enabled; [] sin activación
}

// ExplainerDTO es la frescura del HTML de un tipo.
type ExplainerDTO struct {
	Kind  string `json:"kind"`            // spec|design
	State string `json:"state,omitempty"` // fresh|stale|missing; vacío sin md de origen o con error
	Error string `json:"error,omitempty"`
}

// IntegrationsDTO es la respuesta de `GET /api/integrations` (prov:WEB:3): el manifiesto de cada
// plugin, sus valores de axiom.yaml, la procedencia de sus secretos y la identidad persistida.
// Nunca lleva el valor de un secreto, un fragmento ni su longitud.
type IntegrationsDTO struct {
	ConfigPath     string                   `json:"configPath"`
	Revision       string                   `json:"revision"`
	Writable       bool                     `json:"writable"`
	WriteBlocked   string                   `json:"writeBlockedReason,omitempty"`
	DocumentErrors []string                 `json:"documentErrors"`
	Plugins        []IntegrationPluginDTO   `json:"plugins"`
	WorkItems      WorkItemApplicabilityDTO `json:"workItems"`
}

// IntegrationPluginDTO es el estado de un plugin del catálogo.
type IntegrationPluginDTO struct {
	Manifest      manifest.Manifest `json:"manifest"`
	Enabled       bool              `json:"enabled"`
	Declared      bool              `json:"declared"`
	Entries       []SettingDTO      `json:"entries"`
	Secrets       []SecretStatusDTO `json:"secrets"`
	Identities    []IdentityDTO     `json:"identities"`
	IdentityError string            `json:"identityError,omitempty"`
}

// SecretStatusDTO es la procedencia de un secreto declarado: solo `source`, nunca el valor.
type SecretStatusDTO struct {
	Name     string `json:"name"`
	Source   string `json:"source"`
	EnvVar   string `json:"envVar"`
	Required bool   `json:"required"`
}

// IdentityDTO es una identidad resuelta y persistida en el almacén local de identidades.
type IdentityDTO struct {
	Account     string `json:"account"`
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Source      string `json:"source"`
	ResolvedAt  string `json:"resolvedAt"`
}

// WorkItemApplicabilityDTO dice si el alta desde un work item aplica y, si no, por qué.
type WorkItemApplicabilityDTO struct {
	Applicable bool   `json:"applicable"`
	Plugin     string `json:"plugin,omitempty"`
	RefAlias   string `json:"refAlias,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// IntegrationSecretResponse es la respuesta de guardar o eliminar un PAT: solo la procedencia
// resultante. ShadowedByEnv es true cuando una variable de entorno tapa el valor del almacén.
type IntegrationSecretResponse struct {
	Plugin        string `json:"plugin"`
	Name          string `json:"name"`
	Source        string `json:"source"`
	EnvVar        string `json:"envVar"`
	ShadowedByEnv bool   `json:"shadowedByEnv"`
}

// IntegrationConnectResponse es la respuesta de «Probar conexión»: la identidad resuelta y
// persistida y, si la organización ya tenía una, la que se sustituye.
type IntegrationConnectResponse struct {
	Identity   IdentityDTO  `json:"identity"`
	ResolvedAt string       `json:"resolvedAt"`
	Replaced   *IdentityDTO `json:"replaced,omitempty"`
}

// IntegrationCandidateDTO es un miembro del equipo entre los que elegir la identidad.
type IntegrationCandidateDTO struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

// integrationsErrorBody es el cuerpo de error de /api/integrations*: código tipado, mensaje en
// castellano y, según el caso, la variable de entorno que guía al usuario o los candidatos de
// identidad. Nada de lo que contiene deriva de un secreto.
type integrationsErrorBody struct {
	Code       string                    `json:"code"`
	Error      string                    `json:"error"`
	EnvVar     string                    `json:"envVar,omitempty"`
	Candidates []IntegrationCandidateDTO `json:"candidates,omitempty"`
}

// ChangeIntegrationsDTO es la pestaña «Integraciones» de un cambio (D-07): vínculos, tasks por
// rol, outbox de solo lectura y actores por fase. Nunca lleva payloads, claves de idempotencia,
// errores crudos del tracker ni secretos. Cada lectura que falla deja vacía su sección y añade una
// frase fija a Errors.
type ChangeIntegrationsDTO struct {
	Name            string                `json:"name"`
	Archived        bool                  `json:"archived"`
	Empty           bool                  `json:"empty"`
	WorkItems       []ChangeLinkDTO       `json:"workItems"`
	Roles           []ChangeRoleDTO       `json:"roles"`
	Outbox          []ChangeOperationDTO  `json:"outbox"`
	OutboxTotal     int                   `json:"outboxTotal"`
	OutboxTruncated bool                  `json:"outboxTruncated"`
	Kickoff         ChangeKickoffActorDTO `json:"kickoff"`
	Gates           []ChangeGateActorDTO  `json:"gates"`
	Errors          []string              `json:"errors"`
}

// ChangeLinkDTO es un work item o una Task enlazados. URL solo se publica si supera safeExternalURL;
// PluginTitle sale del manifiesto («Abrir en <PluginTitle>») y cae en el id del plugin si el
// manifiesto ya no está en el catálogo.
type ChangeLinkDTO struct {
	Plugin        string   `json:"plugin"`
	PluginTitle   string   `json:"pluginTitle"`
	Kind          string   `json:"kind"`
	ID            string   `json:"id"`
	URL           string   `json:"url,omitempty"`
	EstimateHours *float64 `json:"estimateHours,omitempty"`
	StartedAt     string   `json:"startedAt,omitempty"`
}

// ChangeRoleDTO agrupa por rol su Task (nil: «sin Task»), sus imputaciones y el tiempo pendiente.
type ChangeRoleDTO struct {
	Role    string                `json:"role"`
	Task    *ChangeLinkDTO        `json:"task"`
	Entries []ChangeTimeEntryDTO  `json:"entries"`
	Pending *ChangePendingTimeDTO `json:"pending"`
}

// ChangeTimeEntryDTO es una imputación registrada. Actor vacío: «sin registrar».
type ChangeTimeEntryDTO struct {
	Plugin  string `json:"plugin"`
	ItemID  string `json:"itemId"`
	Minutes int    `json:"minutes"`
	Date    string `json:"date"`
	Actor   string `json:"actor"`
}

// ChangePendingTimeDTO es el tiempo pendiente de imputar de un rol: solo minutos, fecha y elemento.
type ChangePendingTimeDTO struct {
	Minutes int    `json:"minutes"`
	Date    string `json:"date"`
	ItemID  string `json:"itemId"`
}

// ChangeOperationDTO es una operación de la outbox, de solo lectura y redactada.
type ChangeOperationDTO struct {
	Plugin        string `json:"plugin"`
	Event         string `json:"event"`
	Role          string `json:"role,omitempty"`
	Gate          string `json:"gate,omitempty"`
	State         string `json:"state"`
	Attempts      int    `json:"attempts"`
	EnqueuedAt    string `json:"enqueuedAt"`
	LastAttemptAt string `json:"lastAttemptAt,omitempty"`
	Reason        string `json:"reason,omitempty"`
}

// ChangeKickoffActorDTO dice quién selló el kickoff. Sealed false: el cambio no tiene
// kickoff.yaml (por ejemplo, un cambio creado desde el dashboard); SealedBy vacío con Sealed true
// es un kickoff anterior a C-07-a. El cliente muestra «sin sellar» y «sin registrar».
type ChangeKickoffActorDTO struct {
	Sealed   bool   `json:"sealed"`
	SealedBy string `json:"sealedBy"`
}

// ChangeGateActorDTO es una decisión del registro de puertas con su autor (vacío: «sin registrar»).
type ChangeGateActorDTO struct {
	Gate       string `json:"gate"`
	Decision   string `json:"decision"`
	Actor      string `json:"actor"`
	RecordedAt string `json:"recordedAt,omitempty"`
}

// WorkItemStartRequest es el cuerpo de `POST /api/integrations/start` (D-08): exactamente uno de Ref
// (primer intento, ejecuta la fase 1) o Change (reintento sobre un staging existente, sin repetir la
// fase 1). Mode responde a un `decision_required` de `ensure`.
type WorkItemStartRequest struct {
	Ref    string `json:"ref,omitempty"`
	Change string `json:"change,omitempty"`
	Intent string `json:"intent,omitempty"`
	Type   string `json:"type,omitempty"`
	Mode   string `json:"mode,omitempty"`
}

// WorkItemStartResponse es el alta correcta. Warnings reúne los avisos de las fases 1 y 2.
type WorkItemStartResponse struct {
	Success     bool     `json:"success"`
	Name        string   `json:"name"`
	Path        string   `json:"path"`
	ExternalRef string   `json:"externalRef"`
	Warnings    []string `json:"warnings"`
}

// WorkItemDiscardRequest es el cuerpo de `POST /api/integrations/start/discard`.
type WorkItemDiscardRequest struct {
	Change  string `json:"change"`
	Confirm bool   `json:"confirm"`
}

// WorkItemDiscardResponse es el descarte correcto del staging.
type WorkItemDiscardResponse struct {
	Change   string   `json:"change"`
	Status   string   `json:"status"`
	Warnings []string `json:"warnings"`
}

// workItemErrorBody es el cuerpo de error del alta: código tipado, mensaje y continuación, la etapa
// que falló (start, ensure, folder, adopt), el cambio derivado y, tras la fase 1, las acciones que la
// interfaz ofrece (`retry`, `discard`). En `decision_required` lleva además la decisión de `ensure`.
// Nada de lo que contiene deriva de un secreto ni de texto del work item.
type workItemErrorBody struct {
	Code         string           `json:"code"`
	Error        string           `json:"error"`
	Continuation string           `json:"continuation,omitempty"`
	Stage        string           `json:"stage,omitempty"`
	Change       string           `json:"change,omitempty"`
	Reason       string           `json:"reason,omitempty"`
	Actions      []string         `json:"actions,omitempty"`
	EnvVar       string           `json:"envVar,omitempty"`
	Status       string           `json:"status,omitempty"`
	StatusLabel  string           `json:"statusLabel,omitempty"`
	Decision     *branch.Decision `json:"decision,omitempty"`
}

// DoctorAction es una acción de remedio que la interfaz puede ejecutar con
// POST /api/ecosystem/doctor/action.
type DoctorAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	// Mode es automatic o confirmation.
	Mode string `json:"mode"`
	// NeedsConfirmation es true cuando la acción escribe y debe confirmarla una persona.
	NeedsConfirmation bool `json:"needs_confirmation"`
}

// DoctorActionRequest es el cuerpo de POST /api/ecosystem/doctor/action.
type DoctorActionRequest struct {
	Action string `json:"action"`
}

// StaleWorktreeDTO es una entrada del registro local cuyo worktree ya no existe, con la acción que la
// resuelve (`done` si la rama ya no existe, `ensure` si existe) y el aviso de texto que la nombra, el mismo
// de `X-Axiom-Notes`. Lo devuelve `GET /api/branch/stale`.
type StaleWorktreeDTO struct {
	Change       string `json:"change"`
	Lane         string `json:"lane"`
	Kind         string `json:"kind"`
	Branch       string `json:"branch"`
	Worktree     string `json:"worktree"`
	BranchExists bool   `json:"branch_exists"`
	Action       string `json:"action"`
	Warning      string `json:"warning"`
}

// ResolveStaleRequest identifica la entrada obsoleta a resolver. El servidor la localiza por sí mismo:
// nunca recibe rutas ni órdenes. Kind es `change` (por defecto) o `archive`.
type ResolveStaleRequest struct {
	Change string `json:"change"`
	Lane   string `json:"lane"`
	Kind   string `json:"kind"`
}

// ResolveStaleResponse es el resultado de resolver una entrada obsoleta.
type ResolveStaleResponse struct {
	Success bool   `json:"success"`
	Action  string `json:"action"`
	Change  string `json:"change"`
	Message string `json:"message"`
}

// RepoSyncDTO es el estado de sincronización Git de un repositorio del proyecto (el de specs o uno
// de rol). El identificador lo genera el servidor; el cliente nunca envía rutas.
type RepoSyncDTO struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Kind        string `json:"kind"` // specs o role
	Path        string `json:"path"`
	IsGitRepo   bool   `json:"is_git_repo"`
	Branch      string `json:"branch"`
	Remote      string `json:"remote"`
	HasUpstream bool   `json:"has_upstream"`
	Ahead       int    `json:"ahead"`
	Behind      int    `json:"behind"`
	Dirty       bool   `json:"dirty"`
	Diverged    bool   `json:"diverged"`
	Detached    bool   `json:"detached"`
	// LastFetch es el instante (RFC 3339) del último fetch correcto; vacío si nunca se comprobó.
	LastFetch string `json:"last_fetch,omitempty"`
	// CanPull es cierto solo con cambios entrantes que se pueden aplicar como avance rápido limpio.
	CanPull bool `json:"can_pull"`
	// BlockedReason explica en castellano por qué no se compara o no se puede actualizar.
	BlockedReason string `json:"blocked_reason,omitempty"`
	// FetchError explica por qué no se pudo comprobar el remoto (solo en POST de fetch).
	FetchError string `json:"fetch_error,omitempty"`
}

// ReposSyncStatusDTO agrupa el estado de todos los repositorios del proyecto.
type ReposSyncStatusDTO struct {
	Repos       []RepoSyncDTO `json:"repos"`
	LastChecked string        `json:"last_checked"`
	// Fetched indica que esta respuesta ha ejecutado algún fetch (solo en POST de fetch).
	Fetched bool `json:"fetched,omitempty"`
}

// RepoPullResultDTO describe el resultado de hacer pull de un repositorio.
type RepoPullResultDTO struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Output  string       `json:"output,omitempty"`
	Repo    *RepoSyncDTO `json:"repo,omitempty"`
}
