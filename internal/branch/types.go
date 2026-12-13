// Package branch es el dominio de `axiom branch` (INC-25, D-01, design §4.1): los
// tipos, la política de ramas, el resultado `axiom.branch-result/v1` y los puertos
// con los que el motor lee y escribe git, el registro local y las preferencias
// personales.
//
// No ejecuta nada: toda invocación de git pasa por gitcommon.Run (RF-BRA-01) y una
// prueba de arquitectura (internal/gitcommon/architecture_test.go) fija que ningún
// fichero de este árbol lanza procesos ni abre la red. Los textos para el usuario y
// las etiquetas están en castellano; los identificadores y los tokens estables del
// JSON, en inglés, cada token con su campo hermano `<campo>Label` (RF-BRA-02, G-4).
package branch

// Lane es el carril del cambio: `sdd` (por defecto) u `odd` (RF-BRA-14).
type Lane string

const (
	LaneSDD Lane = "sdd"
	LaneODD Lane = "odd"
)

// Mode es el modo de trabajo, una preferencia personal que vive en el hub
// (RF-BRA-08): un worktree por rama, la propia carpeta del proyecto, o preguntar.
type Mode string

const (
	ModeWorktree Mode = "worktree"
	ModeInPlace  Mode = "in_place"
	ModeAsk      Mode = "ask"
)

// Los orígenes del modo de trabajo materializado de un cambio (RF-BRA-08, design §4.4):
// la respuesta a `ask`, la bandera `--mode`, la preferencia personal del hub o el valor
// por defecto. El registro local los guarda y `status` los informa con su etiqueta.
const (
	ModeSourceAnswer  = "answer"
	ModeSourceFlag    = "flag"
	ModeSourceHub     = "hub"
	ModeSourceDefault = "default"
)

// RepoRole es el papel de un repositorio según la topología (RF-BRA-05).
type RepoRole string

const (
	RepoChangeBranch RepoRole = "change_branch"
	RepoSpecsInPlace RepoRole = "specs_in_place"
	RepoCode         RepoRole = "code"
)

// BranchKind distingue la rama del cambio, las ramas de rol y la de archivado
// (RF-BRA-04, RF-BRA-13).
type BranchKind string

const (
	KindChange  BranchKind = "change"
	KindRole    BranchKind = "role"
	KindArchive BranchKind = "archive"
)

// Context dice si una consulta de rama es la ordinaria o la del archivado.
type Context string

const (
	ContextOrdinary Context = "ordinary"
	ContextArchive  Context = "archive"
)

// Consultant es quien consulta el veredicto de rama (RF-BRA-19).
type Consultant string

const (
	ConsultantWrite  Consultant = "write"
	ConsultantStatus Consultant = "status"
	ConsultantApply  Consultant = "apply"
	ConsultantGuard  Consultant = "guard"
)

// VerdictKind es la respuesta a «¿esta rama es la que corresponde?» (RF-BRA-19).
type VerdictKind string

const (
	VerdictCorrect       VerdictKind = "correct"
	VerdictWrongBranch   VerdictKind = "wrong_branch"
	VerdictNotApplicable VerdictKind = "not_applicable"
)

// MergeLayer es la capa de la detección de fusión de `done` que confirmó la
// integración de una rama (RF-BRA-17, RF-BRA-18).
type MergeLayer string

const (
	LayerAncestry       MergeLayer = "ancestry"
	LayerEquivalentTree MergeLayer = "equivalent_tree"
	LayerPRMerged       MergeLayer = "pr_merged"
	LayerForced         MergeLayer = "forced"
)

// DoneOutcome es lo que `done` hizo con una rama del plan (design §4.3, RF-BRA-18): la eliminó
// con su worktree, la conservó porque no se pudo procesar (cada motivo lleva su código tipado) o
// ya no existía.
type DoneOutcome string

const (
	OutcomeRemoved DoneOutcome = "removed"
	OutcomeKept    DoneOutcome = "kept"
	OutcomeAbsent  DoneOutcome = "absent"
)

// Status es el estado tipado de un resultado (design D-02). Es un token estable en
// inglés y su etiqueta en castellano se obtiene con Label.
type Status string

const (
	StatusReady            Status = "ready"
	StatusDecisionRequired Status = "decision_required"
	StatusRefused          Status = "refused"
	StatusPartial          Status = "partial" // solo `done`
	StatusNotStarted       Status = "not_started"
	StatusError            Status = "error"
)

// Code es el código tipado con el que se identifica un resultado que no es «listo»:
// nunca se identifica por el texto del mensaje (spec, «Códigos tipados»).
type Code string

const (
	CodeDecisionRequired           Code = "decision_required"
	CodeDirtyWorktree              Code = "dirty_worktree"
	CodeWrongBranch                Code = "wrong_branch"
	CodeSpecsRepoNotOnIntegration  Code = "specs_repo_not_on_integration"
	CodeBaseNotFound               Code = "base_not_found"
	CodeFetchFailed                Code = "fetch_failed"
	CodePathTooLong                Code = "path_too_long"
	CodeInvalidName                Code = "invalid_name"
	CodeConfigInvalid              Code = "config_invalid"
	CodeGitFailed                  Code = "git_failed"
	CodePlanConflict               Code = "plan_conflict"
	CodeBranchCheckedOutElsewhere  Code = "branch_checked_out_elsewhere"
	CodeNotAGitRepository          Code = "not_a_git_repository"
	CodeMergeNotConfirmed          Code = "merge_not_confirmed"
	CodeChangeNotIntegrated        Code = "change_not_integrated"
	CodeArchiveBranchNotApplicable Code = "archive_branch_not_applicable"
	// CodeBranchNotFromBase es el rechazo de `ensure` al adoptar una `origin/<rama>` que no
	// desciende de la base del repositorio (H-80): no se crea nada.
	CodeBranchNotFromBase Code = "branch_not_from_base"
	// CodeDetachedHead e CodeIntegrationBranch son los rechazos de la publicación de documentos
	// (RF-PUB-03): el repositorio no está en ninguna rama, o está en la de integración de un
	// repositorio donde no se publica. Los devuelve `Engine.PublicationTarget`.
	CodeDetachedHead      Code = "detached_head"
	CodeIntegrationBranch Code = "integration_branch"

	// Rechazos de `ensure --role` (RF-BRA-33): el rol no se puede aplicar o no consta en el roster
	// sellado del cambio.
	CodeRoleNotApplicable Code = "role_not_applicable"
	CodeKickoffNotSealed  Code = "kickoff_not_sealed"
	CodeRoleNotInRoster   Code = "role_not_in_roster"

	// Barrera de `ensure --role` con un tracker activo: el rol no tiene Task vinculada, o el fichero
	// de vínculos no se puede leer (falla cerrado).
	CodeTaskNotBound             Code = "task_not_bound"
	CodeIntegrationsLinksInvalid Code = "integrations_links_invalid"

	// CodeScopeNotApplicable es el rechazo de `axiom branch scope` ante un cambio del carril `odd` o
	// con un kickoff sin instantánea de repositorios (RF-BRA-35).
	CodeScopeNotApplicable Code = "scope_not_applicable"

	// Rechazos de la plantilla de nombre de rama (design D-11): una variable sin valor y una
	// plantilla válida que no aplica a la rama.
	CodeBranchTemplateUnresolved    Code = "branch_template_unresolved"
	CodeBranchTemplateNotApplicable Code = "branch_template_not_applicable"
)

// PendingReasonAwaitingRole es el motivo de una rama pendiente que espera la entrada de su rol
// (design D-10, `Details["reason"]` del veredicto y `reason` de las ramas pendientes).
const PendingReasonAwaitingRole = "awaiting_role"

// Exceptions son las excepciones por cambio de `ensure` (`--prefix`, `--branch`,
// `--base` y `--kind`, RF-BRA-12). Se registran en el registro local (Record).
type Exceptions struct {
	Prefix string `json:"prefix"`
	Branch string `json:"branch"`
	Base   string `json:"base"`
	// Kind es `--kind`: el valor de `{kind}` (`feature` o `fix`) cuando no lo da un work item.
	// Vacío, `{kind}` sale del work item o vale `feature`. Se omite vacío para no cambiar los
	// registros de antes.
	Kind string `json:"kind,omitempty"`
	// Branches son los `--branch <repo>=<rama>` (H-79): el nombre de la rama del cambio de un solo
	// repositorio del plan, por su nombre (el mismo de `--promotion <repo>=…`). Gana a Branch en
	// ese repositorio. Se omite vacío para no cambiar los registros de antes.
	Branches map[string]string `json:"branches,omitempty"`
	// Promotions son los `--promotion <repo>=<modo>` dados antes del sellado para un repositorio que
	// aún no está en el plan (H-194): el sellado los lleva a la instantánea. Se omite vacío.
	Promotions map[string]Promotion `json:"promotions,omitempty"`
}

// BranchFor es el `--branch` que rige en un repositorio: el cualificado con su nombre o, si no lo
// hay, el sin cualificar.
func (e Exceptions) BranchFor(repository string) string {
	if name, ok := e.Branches[repository]; ok {
		return name
	}
	return e.Branch
}

// HasBranch dice si hay algún `--branch`, cualificado o no.
func (e Exceptions) HasBranch() bool { return e.Branch != "" || len(e.Branches) > 0 }

// IsZero dice si no hay ninguna excepción.
func (e Exceptions) IsZero() bool {
	return e.Prefix == "" && e.Base == "" && e.Kind == "" && !e.HasBranch() && len(e.Promotions) == 0
}

// WorktreeEntry es un worktree que git conoce (`git worktree list --porcelain`).
type WorktreeEntry struct {
	Path     string // absoluta, limpia y con el separador del sistema
	Head     string // SHA al que apunta HEAD
	Branch   string // nombre corto de la rama; vacío con HEAD desacoplado
	Detached bool
}

// RegistrySchema es el esquema del registro local (design §4.4).
const RegistrySchema = "axiom.branch-registry/v1"

// Record es el plan materializado de un cambio, tal como lo guarda el registro
// local en el git common dir del repositorio del planning home (RF-BRA-15, design
// §4.4). Es estado local no versionado: borrarlo no daña el repositorio y `ensure`
// lo reconstruye.
type Record struct {
	Schema        string       `json:"schema"`
	Lane          Lane         `json:"lane"`
	Change        string       `json:"change"`
	Mode          Mode         `json:"mode"`
	ModeSource    string       `json:"modeSource"`
	Exceptions    Exceptions   `json:"exceptions"`
	ArchivePrefix string       `json:"archivePrefix"`
	PlanningRepo  string       `json:"planningRepo"`
	Repositories  []RecordRepo `json:"repositories"`
}

// RecordRepo es un repositorio del plan registrado.
type RecordRepo struct {
	Name      string         `json:"name"`
	GitRoot   string         `json:"gitRoot"`
	CommonDir string         `json:"commonDir"`
	Role      RepoRole       `json:"role"`
	Branches  []RecordBranch `json:"branches"`
	// Promotion es el modo de promoción materializado (`branch` o `release`, nunca `ask`) y
	// PromotionSource su origen. Solo los repositorios de dos etapas los llevan: sin
	// `main_branch` el registro es idéntico al de siempre.
	Promotion       Promotion `json:"promotion,omitempty"`
	PromotionSource string    `json:"promotionSource,omitempty"`
}

// RecordBranch es una rama del plan registrada, con su worktree si lo hay o, en el modo
// `in_place`, `inPlace` cuando está desplegada en el propio repositorio en lugar de en un
// worktree (design §4.4). Una rama nunca lleva las dos cosas.
type RecordBranch struct {
	Name     string     `json:"name"`
	Kind     BranchKind `json:"kind"`
	RoleID   string     `json:"role,omitempty"`
	Worktree string     `json:"worktree,omitempty"`
	InPlace  bool       `json:"inPlace,omitempty"`
	// Template es la plantilla con la que se renderizó Name; solo las entradas con plantilla son
	// nombres congelados (C-07-f, design D-09). Vacía sin plantilla: el registro no cambia.
	Template string `json:"template,omitempty"`
}

// RevEntry es un commit de `git rev-list --parents`: su SHA y los de sus padres (ninguno en el
// commit raíz, más de uno en una fusión).
type RevEntry struct {
	SHA     string
	Parents []string
}

// CommitPaths es un commit con las rutas que toca (`git log --name-only --no-renames`): relativas a
// la raíz del repositorio, con «/». Un commit de fusión lleva sus padres y ninguna ruta, porque
// git no lista los ficheros de una fusión.
type CommitPaths struct {
	SHA     string
	Parents []string
	Paths   []string
}
