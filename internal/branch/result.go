package branch

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// ResultSchema es el contrato de salida común de la familia `axiom branch`
// (design §4.3, RF-BRA-02).
const ResultSchema = "axiom.branch-result/v1"

// Códigos de salida de `axiom branch` (design D-02): 0 únicamente cuando la
// operación ha dejado el estado pedido (`ready`, o `not_started` en `status`); 1 ante
// cualquier rechazo tipado, `decision_required`, `partial` o `error`; 2 ante un error
// de uso, que no produce un resultado.
const (
	ExitReady   = 0
	ExitRefused = 1
	ExitUsage   = 2
)

// Result es el `axiom.branch-result/v1`. Las claves van en camelCase; cada valor
// enumerado lleva su token estable en inglés y, en un campo hermano, su etiqueta en
// castellano; `code` aparece solo cuando el estado no es «listo»; todas las rutas son
// absolutas; la serialización es estable y no lleva marcas de tiempo (RF-BRA-02).
//
// Se construye con NewResult, Refused y NotStarted, que mantienen el estado y su
// etiqueta emparejados (SetMode hace lo propio con el modo). Los campos de cada
// operación (por ahora, los de `status`) los rellena quien la ejecuta, y solo en un
// resultado que no es un rechazo.
type Result struct {
	Schema       string            `json:"schema"`
	Operation    string            `json:"operation"`
	Status       Status            `json:"status"`
	StatusLabel  string            `json:"statusLabel"`
	Code         Code              `json:"code,omitempty"`
	Message      string            `json:"message,omitempty"`
	Continuation string            `json:"continuation,omitempty"`
	Details      map[string]string `json:"details,omitempty"`
	// Decision es la pregunta tipada de un `decision_required` (RF-BRA-08): quien invoca la
	// presenta y repite la orden con la respuesta. Solo la lleva ese estado.
	Decision *Decision `json:"decision,omitempty"`
	Change   string    `json:"change,omitempty"`
	Lane     Lane      `json:"lane,omitempty"`
	// Mode es el modo de trabajo materializado del cambio y ModeSource, de dónde salió
	// (ModeSource*); solo se conocen cuando el cambio tiene registro local.
	Mode            Mode                   `json:"mode,omitempty"`
	ModeLabel       string                 `json:"modeLabel,omitempty"`
	ModeSource      string                 `json:"modeSource,omitempty"`
	ModeSourceLabel string                 `json:"modeSourceLabel,omitempty"`
	Topology        workspace.TopologyType `json:"topology,omitempty"`
	// WorktreeRoot es la raíz de worktrees del plan (RF-BRA-11); solo la informa `ensure`,
	// que es quien los crea.
	WorktreeRoot  string          `json:"worktreeRoot,omitempty"`
	WorkspaceRoot string          `json:"workspaceRoot,omitempty"`
	PlanningHome  string          `json:"planningHome,omitempty"`
	OddDocument   string          `json:"oddDocument,omitempty"`
	Registry      *RegistryResult `json:"registry,omitempty"`
	// Exceptions son las excepciones por cambio del registro local (RF-BRA-12): `ensure` las
	// confirma en cuanto las registra, también las `--branch <repo>=<rama>` de un repositorio que
	// aún no está en el plan (antes del sellado, H-180). Ausente sin excepciones.
	Exceptions   *Exceptions        `json:"exceptions,omitempty"`
	Repositories []RepositoryResult `json:"repositories,omitempty"`
	Skipped      []SkippedPath      `json:"skipped,omitempty"`
	// Registered son los cambios con registro local que `status` sin `--change` lista
	// (nil si no se listó; vacío pero no nil si se listó y no hay ninguno, que se imprime
	// como `[]`). PendingArchive son los cambios pendientes de archivar (RF-BRA-21): una
	// lista sin `--change` y un booleano con él (nil si no se evaluó, con un aviso que lo
	// explica); PendingArchiveContinuation es la orden para archivar el cambio pedido,
	// solo cuando está pendiente.
	Registered                 []RegisteredChange `json:"registered,omitzero"`
	PendingArchive             *PendingArchive    `json:"pendingArchive,omitempty"`
	PendingArchiveContinuation string             `json:"pendingArchiveContinuation,omitempty"`
	Warnings                   []string           `json:"warnings,omitempty"`
}

// PendingChange es un cambio pendiente de archivar: ya está en el árbol de la rama de
// integración y aún no se ha archivado (RF-BRA-21). Continuation es la orden que lo
// archiva.
type PendingChange struct {
	Change       string `json:"change"`
	Continuation string `json:"continuation"`
}

// NewPendingChange describe un cambio pendiente de archivar con la orden para archivarlo.
func NewPendingChange(change string) PendingChange {
	return PendingChange{Change: change, Continuation: archiveContinuation(change)}
}

// PendingArchive es el campo `pendingArchive` de `status` (design §4.3): sin `--change`,
// la lista de cambios pendientes de archivar de todo el proyecto (Changes, que se imprime
// `[]` si se evaluó y no hay ninguno); con él, un booleano que dice si el cambio pedido
// está pendiente (Requested).
type PendingArchive struct {
	Changes   []PendingChange
	Requested *bool
}

// MarshalJSON imprime el booleano de `--change` o, sin él, la lista.
func (p PendingArchive) MarshalJSON() ([]byte, error) {
	if p.Requested != nil {
		return json.Marshal(*p.Requested)
	}
	changes := p.Changes
	if changes == nil {
		changes = []PendingChange{}
	}
	return json.Marshal(changes)
}

// RegisteredChange es un cambio con registro local en la lista de `status` sin
// `--change` (RF-BRA-15, RF-BRA-16): su carril, su modo de trabajo materializado y su
// origen, cada token con su etiqueta, y las ramas del registro con su worktree.
type RegisteredChange struct {
	Change          string             `json:"change"`
	Lane            Lane               `json:"lane"`
	Mode            Mode               `json:"mode"`
	ModeLabel       string             `json:"modeLabel"`
	ModeSource      string             `json:"modeSource"`
	ModeSourceLabel string             `json:"modeSourceLabel"`
	Branches        []RegisteredBranch `json:"branches,omitempty"`
}

// RegisteredBranch es una rama del registro de un cambio, con el repositorio al que
// pertenece y, si lo tiene, su worktree (ruta absoluta).
type RegisteredBranch struct {
	Repository string     `json:"repository"`
	Name       string     `json:"name"`
	Kind       BranchKind `json:"kind"`
	KindLabel  string     `json:"kindLabel"`
	Role       string     `json:"role,omitempty"`
	Worktree   string     `json:"worktree,omitempty"`
}

// NewRegisteredChange resume un registro local para la lista de `status`: las ramas de
// todos sus repositorios, en el orden del registro.
func NewRegisteredChange(record Record) RegisteredChange {
	registered := RegisteredChange{
		Change:     record.Change,
		Lane:       record.Lane,
		Mode:       record.Mode,
		ModeLabel:  Label(string(record.Mode)),
		ModeSource: record.ModeSource, ModeSourceLabel: Label(record.ModeSource),
	}
	for _, repo := range record.Repositories {
		for _, recorded := range repo.Branches {
			registered.Branches = append(registered.Branches, RegisteredBranch{
				Repository: repo.Name,
				Name:       recorded.Name,
				Kind:       recorded.Kind,
				KindLabel:  Label(string(recorded.Kind)),
				Role:       recorded.RoleID,
				Worktree:   recorded.Worktree,
			})
		}
	}
	return registered
}

// RegistryResult informa del registro local del cambio (RF-BRA-15): Present es falso
// cuando el cambio no tiene registro, que no es un error (`ensure` lo reconstruye).
type RegistryResult struct {
	Present bool `json:"present"`
}

// RepositoryResult describe un repositorio del plan de un cambio en el resultado de
// `status` (RF-BRA-16). GitRoot y CommonDir son absolutas; IntegrationBranch es la de
// la política resuelta para ese repositorio (RF-BRA-03). CurrentBranch queda vacía con
// HEAD desacoplado o de forma desconocida (esta última se acompaña de un aviso en
// Result.Warnings). Role lleva su etiqueta en RoleLabel; Roles son los roles del
// cambio que tocan el repositorio.
type RepositoryResult struct {
	Name              string         `json:"name"`
	GitRoot           string         `json:"gitRoot"`
	CommonDir         string         `json:"commonDir"`
	Role              RepoRole       `json:"role"`
	RoleLabel         string         `json:"roleLabel"`
	Roles             []string       `json:"roles,omitempty"`
	IntegrationBranch string         `json:"integrationBranch"`
	CurrentBranch     string         `json:"currentBranch,omitempty"`
	Detached          bool           `json:"detached,omitempty"`
	Base              *BaseResult    `json:"base,omitempty"`
	Branches          []BranchResult `json:"branches,omitempty"`
	// PendingBranches son las ramas de plantilla que aún no tienen nombre (C-07-f, D-07 y D-15): no
	// se han creado, registrado ni medido. Aditivo: sin plantilla no aparece.
	PendingBranches []PendingBranchResult `json:"pendingBranches,omitempty"`

	// Fetched dice si el fetch implícito del autofetch trajo `origin` en un repositorio sin base
	// (el de specs in situ de un multirepo). Solo se informa con el fetch implícito.
	Fetched *bool `json:"fetched,omitempty"`

	// La promoción de un repositorio de dos etapas (RF-BRA-30): la rama principal, el modo y su
	// origen, cada token con su etiqueta. Solo aparecen con `main_branch` efectivo.
	MainBranch           string `json:"mainBranch,omitempty"`
	Promotion            string `json:"promotion,omitempty"`
	PromotionLabel       string `json:"promotionLabel,omitempty"`
	PromotionSource      string `json:"promotionSource,omitempty"`
	PromotionSourceLabel string `json:"promotionSourceLabel,omitempty"`
}

// PendingBranchResult es una rama con plantilla que todavía no se puede nombrar. Template es la
// plantilla efectiva; Name, el nombre candidato, solo cuando ya se puede renderizar (la Task del rol
// existe) y vacío si aún no resuelve. Reason es `awaiting_role` (espera a `ensure --role`) o, si la
// descripción de `status` no pudo resolver una variable, el código del rechazo, que acompañan Code,
// Message y Continuation. Continuation es la orden que la crea.
type PendingBranchResult struct {
	Kind         BranchKind `json:"kind"`
	KindLabel    string     `json:"kindLabel"`
	Role         string     `json:"role,omitempty"`
	Template     string     `json:"template"`
	Name         string     `json:"name,omitempty"`
	Reason       string     `json:"reason"`
	ReasonLabel  string     `json:"reasonLabel"`
	Code         Code       `json:"code,omitempty"`
	Message      string     `json:"message,omitempty"`
	Continuation string     `json:"continuation,omitempty"`
}

// NewPendingBranchResult describe una rama pendiente del plan. La orden que la crea es
// `axiom branch ensure --change <cambio> --role <rol>`; una rama sin rol (una variable sin valor en
// `status`) lleva la continuación de su rechazo.
func NewPendingBranchResult(pending PendingBranch, change, master string) PendingBranchResult {
	result := PendingBranchResult{
		Kind:      pending.Kind,
		KindLabel: Label(string(pending.Kind)),
		Role:      pending.RoleID,
		Template:  pending.Template,
		Name:      pending.Candidate,
		Reason:    PendingReasonAwaitingRole,
	}
	if refusal := pending.Refusal; refusal != nil {
		result.Reason = string(refusal.Code)
		result.Code, result.Message, result.Continuation = refusal.Code, refusal.Message, refusal.Continuation
	} else if pending.RoleID != "" {
		result.Continuation = fmt.Sprintf("axiom branch ensure --change %s --role %s --cwd %s", change, strings.ToLower(pending.RoleID), pathquote.Quote(master))
	}
	result.ReasonLabel = Label(result.Reason)
	return result
}

// textLine es la línea de texto de una rama pendiente: su tipo y su rol, la plantilla, el nombre si
// ya se conoce, por qué sigue pendiente y la orden que la crea.
func (p PendingBranchResult) textLine() string {
	subject := p.KindLabel
	if p.Role != "" {
		subject += " del rol " + p.Role
	}
	line := fmt.Sprintf("- Rama pendiente (%s): plantilla %s", subject, p.Template)
	if p.Name != "" {
		line += ", nombre " + p.Name
	} else {
		line += ", sin nombre todavía"
	}
	line += ", " + p.ReasonLabel
	if p.Code != "" {
		line += " [" + string(p.Code) + "]"
	}
	if p.Continuation != "" {
		line += ". Continuación: " + p.Continuation
	}
	return line
}

// BaseResult es la base de un repositorio: la referencia, su commit y de dónde sale
// (design D-06). Source es `remote-tracking` (la referencia remota que ya hay en
// local) o `local` (la rama de integración local); Fetched dice si esta ejecución
// hizo `fetch`, que `status` nunca hace.
type BaseResult struct {
	Ref     string `json:"ref"`
	SHA     string `json:"sha"`
	Source  string `json:"source"`
	Fetched bool   `json:"fetched"`
}

// BranchResult es una rama del plan y su estado en git (RF-BRA-16). Name es la rama
// esperada; Worktree, la ruta absoluta del worktree donde está desplegada (vacía si no
// lo está); Ahead y Behind, los commits que lleva de adelanto y de atraso respecto de
// ComparedTo, calculados solo con referencias locales (nil cuando no se calcularon:
// la rama no existe o no se pudo resolver su base); PRTarget, la rama destino
// propuesta para su PR.
type BranchResult struct {
	Name      string     `json:"name"`
	Kind      BranchKind `json:"kind"`
	KindLabel string     `json:"kindLabel"`
	Role      string     `json:"role,omitempty"`
	Exists    bool       `json:"exists"`
	Worktree  string     `json:"worktree,omitempty"`
	// RegisteredWorktree es el worktree que el registro local guarda para la rama,
	// aparte del que git conoce (Worktree): así se ve cuando divergen. Vacío si el cambio
	// no tiene registro o este no lista worktree para la rama.
	RegisteredWorktree string `json:"registeredWorktree,omitempty"`
	Dirty              bool   `json:"dirty"`
	ComparedTo         string `json:"comparedTo,omitempty"`
	Ahead              *int   `json:"ahead,omitempty"`
	Behind             *int   `json:"behind,omitempty"`
	PRTarget           string `json:"prTarget"`

	// PromotionStage es adónde va la siguiente PR de la rama del cambio de un repositorio de dos
	// etapas en modo `branch` (`integration` o `main`), con su etiqueta; vacío en cualquier otro
	// caso (RF-BRA-30). Con `main`, PRTarget es la rama principal.
	PromotionStage      string `json:"promotionStage,omitempty"`
	PromotionStageLabel string `json:"promotionStageLabel,omitempty"`

	// Lo que añade `ensure` (RF-BRA-27), solo para las ramas que creó esa ejecución:
	// CreatedFrom es el origen de la rama (CreatedFromBase, CreatedFromChangeBranch o
	// CreatedFromRemote) y CreatedFromRef, la referencia de partida.
	CreatedFrom    string `json:"createdFrom,omitempty"`
	CreatedFromRef string `json:"createdFromRef,omitempty"`

	// Lo que añade `done` por rama (design §4.3, RF-BRA-17, RF-BRA-18). Outcome es lo que hizo y
	// ConfirmedBy, la capa que confirmó su fusión (`forced` con `--force`; vacía si no se
	// confirmó), cada token con su etiqueta. En `done`, Worktree es el que tenía la rama (retirado
	// si Outcome es `removed`). Discarded son los ficheros con cambios sin confirmar que `--force`
	// descartó, y TipSha, la punta que tenía la rama eliminada sin fusión confirmada, para poder
	// recuperarla. Code, Message y Continuation explican por qué una rama se conservó.
	Outcome          DoneOutcome `json:"outcome,omitempty"`
	OutcomeLabel     string      `json:"outcomeLabel,omitempty"`
	ConfirmedBy      MergeLayer  `json:"confirmedBy,omitempty"`
	ConfirmedByLabel string      `json:"confirmedByLabel,omitempty"`
	Discarded        []string    `json:"discarded,omitempty"`
	TipSha           string      `json:"tipSha,omitempty"`
	Code             Code        `json:"code,omitempty"`
	Message          string      `json:"message,omitempty"`
	Continuation     string      `json:"continuation,omitempty"`
}

// Valores de BranchResult.CreatedFrom.
const (
	CreatedFromBase         = "base"
	CreatedFromChangeBranch = "change_branch"
	CreatedFromRemote       = "remote"
)

// SetPromotionStage fija adónde va la siguiente PR de la rama, con su etiqueta en castellano.
func (b *BranchResult) SetPromotionStage(stage string) {
	b.PromotionStage, b.PromotionStageLabel = stage, PromotionLabel(stage)
}

// SetOutcome fija lo que `done` hizo con la rama, con su etiqueta en castellano.
func (b *BranchResult) SetOutcome(outcome DoneOutcome) {
	b.Outcome, b.OutcomeLabel = outcome, Label(string(outcome))
}

// SetConfirmedBy fija la capa que confirmó la fusión de la rama, con su etiqueta en castellano.
func (b *BranchResult) SetConfirmedBy(layer MergeLayer) {
	b.ConfirmedBy, b.ConfirmedByLabel = layer, Label(string(layer))
}

// Keep marca la rama como conservada por el rechazo dado: su código, su mensaje y su
// continuación quedan en la rama y no se pierden al resumir el resultado de `done`.
func (b *BranchResult) Keep(refusal *Refusal) {
	b.SetOutcome(OutcomeKept)
	b.Code, b.Message, b.Continuation = refusal.Code, refusal.Message, refusal.Continuation
}

// NewRepositoryResult describe un repositorio del plan con sus ramas planificadas,
// todavía sin el estado de git: el motor rellena la rama actual, la base y, por rama,
// si existe, su worktree, su limpieza y su adelanto y atraso.
func NewRepositoryResult(repo RepoPlan) RepositoryResult {
	result := RepositoryResult{
		Name:              repo.Name,
		GitRoot:           repo.GitRoot,
		CommonDir:         repo.CommonDir,
		Role:              repo.Role,
		RoleLabel:         Label(string(repo.Role)),
		Roles:             repo.Roles,
		IntegrationBranch: repo.IntegrationBranch,
	}
	if repo.TwoStage() {
		result.MainBranch = repo.MainBranch
		if repo.Promotion != "" {
			result.Promotion, result.PromotionLabel = string(repo.Promotion), PromotionLabel(string(repo.Promotion))
		}
		if repo.PromotionSource != "" {
			result.PromotionSource, result.PromotionSourceLabel = repo.PromotionSource, PromotionLabel(repo.PromotionSource)
		}
	}
	for _, planned := range repo.Branches {
		result.Branches = append(result.Branches, BranchResult{
			Name:      planned.Name,
			Kind:      planned.Kind,
			KindLabel: Label(string(planned.Kind)),
			Role:      planned.RoleID,
			PRTarget:  planned.PRTarget,
		})
	}
	return result
}

// NewResult devuelve un resultado listo de la operación dada, con su esquema.
func NewResult(operation string) Result {
	result := Result{Schema: ResultSchema, Operation: operation}
	result.setStatus(StatusReady)
	return result
}

func (r *Result) setStatus(status Status) {
	r.Status, r.StatusLabel = status, Label(string(status))
}

// SetMode fija el modo de trabajo materializado y su origen (ModeSource*), cada uno con
// su etiqueta en castellano.
func (r *Result) SetMode(mode Mode, source string) {
	r.Mode, r.ModeLabel = mode, Label(string(mode))
	r.ModeSource, r.ModeSourceLabel = source, Label(source)
}

// Refused devuelve el resultado marcado con el rechazo: su estado sale del código
// (`decision_required` y `error` tienen estado propio; el resto es `refused`) y
// recibe el código, el mensaje, la continuación y los detalles.
func (r Result) Refused(refusal *Refusal) Result {
	r.setStatus(refusal.Code.status())
	r.Code, r.Message, r.Continuation, r.Details = refusal.Code, refusal.Message, refusal.Continuation, refusal.Details
	r.Decision = refusal.Decision
	return r
}

// Partial devuelve el resultado `partial` de `done` (design D-09): algunas ramas se
// procesaron y otras se conservaron. Lleva el código, el mensaje y la continuación de la primera
// que no se pudo procesar; el detalle de cada una está en su rama.
func (r Result) Partial(refusal *Refusal) Result {
	r.setStatus(StatusPartial)
	r.Code, r.Message, r.Continuation, r.Details = refusal.Code, refusal.Message, refusal.Continuation, refusal.Details
	return r
}

// NotStarted devuelve el resultado marcado como no iniciado: un cambio sin ramas
// creadas no es un error (RF-BRA-16) y la operación sale con ExitReady.
func (r Result) NotStarted() Result {
	r.setStatus(StatusNotStarted)
	return r
}

func (c Code) status() Status {
	switch c {
	case CodeDecisionRequired:
		return StatusDecisionRequired
	case CodeGitFailed:
		return StatusError
	default:
		return StatusRefused
	}
}

// ExitCode es el código de salida del resultado (ExitReady o ExitRefused).
func (r Result) ExitCode() int {
	switch r.Status {
	case StatusReady, StatusNotStarted:
		return ExitReady
	default:
		return ExitRefused
	}
}

// WriteJSON escribe el resultado como JSON con sangrado de dos espacios y un salto
// de línea final. No escapa HTML: una ruta o un mensaje con `<`, `>` o `&` sale tal
// cual. Las claves de Details salen ordenadas, de modo que dos escrituras del mismo
// resultado dan los mismos bytes.
func (r Result) WriteJSON(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(r)
}

// WriteText escribe el resultado como texto en castellano: un resultado que alcanzó
// el estado pedido va a stdout y todo lo demás a stderr, con la continuación en una
// línea aparte. Un resultado que no alcanzó el estado pedido pero describe ramas (`done`, que
// informa de lo que hizo con cada una) las escribe también en stdout, antes del error.
func (r Result) WriteText(stdout, stderr io.Writer) {
	failed := r.ExitCode() != ExitReady
	if failed && len(r.Repositories) == 0 {
		fmt.Fprintf(stderr, "Error [%s]: %s\nContinuación: %s\n", r.Code, r.Message, r.Continuation)
		return
	}
	if r.Change != "" {
		fmt.Fprintf(stdout, "Cambio: %s (carril %s)\n", r.Change, r.Lane)
		fmt.Fprintf(stdout, "Estado: %s\n", r.StatusLabel)
	} else if r.Lane != "" {
		fmt.Fprintf(stdout, "Proyecto: %s (carril %s)\n", r.WorkspaceRoot, r.Lane)
	}
	if r.Mode != "" {
		fmt.Fprintf(stdout, "Modo de trabajo: %s (%s)\n", r.ModeLabel, r.ModeSourceLabel)
	}
	if r.WorktreeRoot != "" {
		fmt.Fprintf(stdout, "Raíz de worktrees: %s\n", r.WorktreeRoot)
	}
	if r.Registry != nil {
		if r.Registry.Present {
			fmt.Fprintln(stdout, "Registro local: presente")
		} else {
			fmt.Fprintln(stdout, "Registro local: ausente")
		}
	}
	r.writeExceptions(stdout)
	for _, repository := range r.Repositories {
		repository.writeText(stdout)
	}
	for _, skipped := range r.Skipped {
		fmt.Fprintf(stdout, "Omitido: %s (rol %s): %s\n", skipped.Path, skipped.Role, skipped.Message)
	}
	r.writeChangeLists(stdout)
	for _, warning := range r.Warnings {
		fmt.Fprintf(stdout, "Aviso: %s\n", warning)
	}
	r.writeCreatedFromBase(stdout)
	if failed {
		fmt.Fprintf(stderr, "Error [%s]: %s\nContinuación: %s\n", r.Code, r.Message, r.Continuation)
	}
}

// writeExceptions escribe las excepciones registradas del cambio, como las banderas que las piden. Un
// `--branch <repo>=<rama>` cuyo repositorio aún no está en el resultado (antes del sellado) dice que
// entra al sellar el kickoff, para que quien la pasó sepa que se aceptó (H-180).
func (r Result) writeExceptions(stdout io.Writer) {
	if r.Exceptions == nil || r.Exceptions.IsZero() {
		return
	}
	flags := exceptionFlags(Exceptions{Prefix: r.Exceptions.Prefix, Branch: r.Exceptions.Branch, Base: r.Exceptions.Base, Kind: r.Exceptions.Kind})
	for _, repository := range slices.Sorted(maps.Keys(r.Exceptions.Branches)) {
		flag := "--branch " + repository + "=" + r.Exceptions.Branches[repository]
		if !slices.ContainsFunc(r.Repositories, func(described RepositoryResult) bool { return described.Name == repository }) {
			flag += " (" + repository + " entra en el plan al sellar el kickoff)"
		}
		flags = append(flags, flag)
	}
	// H-194: un `--promotion <repo>=<modo>` guardado antes del sellado se lee igual.
	for _, repository := range slices.Sorted(maps.Keys(r.Exceptions.Promotions)) {
		flag := "--promotion " + repository + "=" + string(r.Exceptions.Promotions[repository])
		if !slices.ContainsFunc(r.Repositories, func(described RepositoryResult) bool { return described.Name == repository }) {
			flag += " (" + repository + " entra en el plan al sellar el kickoff)"
		}
		flags = append(flags, flag)
	}
	fmt.Fprintf(stdout, "Excepciones registradas: %s\n", strings.Join(flags, ", "))
}

// writeCreatedFromBase escribe, por cada rama de cambio o de archivado que `ensure` creó desde
// la base sin `--fetch` en ese repositorio, la línea informativa de que otra persona pudo haberla
// publicado sin que esté traída a local (RF-BRA-27). RF-BRA-07 prohíbe mover una rama existente:
// la reparación es manual. Solo es texto: el JSON no lleva avisos nuevos.
func (r Result) writeCreatedFromBase(stdout io.Writer) {
	for _, repository := range r.Repositories {
		if repository.Base != nil && repository.Base.Fetched {
			continue
		}
		for _, created := range repository.Branches {
			if created.CreatedFrom == CreatedFromBase && created.Kind != KindRole {
				fmt.Fprintf(stdout, "Nota: Rama %[1]s creada desde la base: no había `origin/%[1]s` en local; si otra persona ya la publicó, borra esta rama local, ejecuta `git fetch origin` (o `--fetch` con autorización) y repite `ensure`\n", created.Name)
			}
		}
	}
}

// writeChangeLists escribe los cambios registrados y los pendientes de archivar de
// `status` sin `--change` y, con `--change`, si el cambio pedido está pendiente. Lo que no
// se evaluó no se menciona: el aviso del resultado dice por qué.
func (r Result) writeChangeLists(stdout io.Writer) {
	if r.Registered != nil {
		fmt.Fprintf(stdout, "Cambios registrados: %s\n", countOrNone(len(r.Registered)))
		for _, registered := range r.Registered {
			fmt.Fprintf(stdout, "  - %s: %s (%s)\n", registered.Change, registered.ModeLabel, registered.ModeSourceLabel)
			for _, recorded := range registered.Branches {
				line := fmt.Sprintf("    - %s: %s (%s)", recorded.Repository, recorded.Name, recorded.KindLabel)
				if recorded.Worktree != "" {
					line += ", worktree " + recorded.Worktree
				}
				fmt.Fprintln(stdout, line)
			}
		}
	}
	pending := r.PendingArchive
	switch {
	case pending == nil:
	case pending.Requested == nil:
		fmt.Fprintf(stdout, "Cambios pendientes de archivar: %s\n", countOrNone(len(pending.Changes)))
		for _, change := range pending.Changes {
			fmt.Fprintf(stdout, "  - %s: %s\n", change.Change, change.Continuation)
		}
	case *pending.Requested:
		fmt.Fprintf(stdout, "Pendiente de archivar: sí (%s)\n", r.PendingArchiveContinuation)
	}
}

// countOrNone es el recuento de una lista para el texto: «ninguno» si está vacía.
func countOrNone(count int) string {
	if count == 0 {
		return "ninguno"
	}
	return strconv.Itoa(count)
}

// writeText escribe un repositorio del resultado: con nombre, bajo su encabezado; sin
// él (un repositorio descrito solo por su raíz), sin sangrado.
func (r RepositoryResult) writeText(stdout io.Writer) {
	indent := ""
	if r.Name != "" {
		indent = "  "
		fmt.Fprintf(stdout, "%s (%s)\n", r.Name, r.RoleLabel)
	}
	fmt.Fprintf(stdout, "%sRepositorio git: %s\n", indent, r.GitRoot)
	fmt.Fprintf(stdout, "%sDirectorio común de git: %s\n", indent, r.CommonDir)
	switch {
	case r.Detached:
		fmt.Fprintf(stdout, "%sRama actual: ninguna (HEAD desacoplado)\n", indent)
	case r.CurrentBranch != "":
		fmt.Fprintf(stdout, "%sRama actual: %s\n", indent, r.CurrentBranch)
	}
	fmt.Fprintf(stdout, "%sRama de integración: %s\n", indent, r.IntegrationBranch)
	if r.MainBranch != "" {
		fmt.Fprintf(stdout, "%sRama principal: %s\n", indent, r.MainBranch)
	}
	if r.Promotion != "" {
		line := fmt.Sprintf("%sPromoción: %s", indent, r.PromotionLabel)
		if r.PromotionSourceLabel != "" {
			line += " (" + r.PromotionSourceLabel + ")"
		}
		fmt.Fprintln(stdout, line)
	}
	if len(r.Roles) > 0 {
		fmt.Fprintf(stdout, "%sRoles del cambio: %s\n", indent, strings.Join(r.Roles, ", "))
	}
	if r.Base != nil {
		fmt.Fprintf(stdout, "%sBase: %s (%s)\n", indent, r.Base.Ref, shortSHA(r.Base.SHA))
	}
	for _, branch := range r.Branches {
		fmt.Fprintf(stdout, "%s- %s (%s): %s\n", indent, branch.Name, branch.KindLabel, strings.Join(branch.textParts(), ", "))
	}
	for _, pending := range r.PendingBranches {
		fmt.Fprintf(stdout, "%s%s\n", indent, pending.textLine())
	}
}

// textParts son los datos de una rama que salen en el texto: su estado en git y el
// destino de su PR.
func (b BranchResult) textParts() []string {
	if b.Outcome != "" {
		return b.doneParts()
	}
	var parts []string
	if b.CreatedFrom == CreatedFromRemote {
		parts = append(parts, fmt.Sprintf("adoptada desde %s (seguimiento configurado)", strings.TrimPrefix(b.CreatedFromRef, "refs/remotes/")))
	}
	switch {
	case !b.Exists:
		parts = append(parts, "sin crear")
	case b.Worktree == "":
		parts = append(parts, "creada, sin worktree")
	case b.Dirty:
		parts = append(parts, "worktree "+b.Worktree, "con cambios sin confirmar")
	default:
		parts = append(parts, "worktree "+b.Worktree, "limpio")
	}
	if b.RegisteredWorktree != "" && b.RegisteredWorktree != b.Worktree {
		parts = append(parts, "worktree registrado "+b.RegisteredWorktree)
	}
	if b.Ahead != nil && b.Behind != nil {
		parts = append(parts, fmt.Sprintf("adelanto %d, atraso %d respecto de %s", *b.Ahead, *b.Behind, b.ComparedTo))
	}
	if b.PromotionStage != "" {
		return append(parts, "siguiente PR hacia "+b.PRTarget)
	}
	return append(parts, "PR hacia "+b.PRTarget)
}

// doneParts son los datos de una rama de `done` que salen en el texto: lo que se hizo con ella,
// la capa que confirmó su fusión, el worktree que tenía y, si procede, lo que `--force` descartó,
// la punta con la que se puede recuperar y el motivo por el que se conservó.
func (b BranchResult) doneParts() []string {
	parts := []string{b.OutcomeLabel}
	if b.ConfirmedBy != "" {
		parts = append(parts, "fusión confirmada por "+b.ConfirmedByLabel)
	}
	if b.Worktree != "" {
		parts = append(parts, "worktree "+b.Worktree)
	}
	if len(b.Discarded) > 0 {
		listed, more := b.Discarded, ""
		if len(listed) > maxDirtyPathsListed {
			listed, more = listed[:maxDirtyPathsListed], fmt.Sprintf(" y %d más", len(b.Discarded)-maxDirtyPathsListed)
		}
		parts = append(parts, fmt.Sprintf("descartados %d cambios sin confirmar (%s%s)", len(b.Discarded), strings.Join(listed, ", "), more))
	}
	if b.TipSha != "" {
		parts = append(parts, "punta "+shortSHA(b.TipSha)+" para recuperarla")
	}
	if b.Code != "" {
		parts = append(parts, fmt.Sprintf("%s: %s", b.Code, b.Message))
	}
	return parts
}

// shortSHA abrevia un identificador de commit a los 12 primeros caracteres.
func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// Refusal es la negativa tipada de una operación: el código estable, el mensaje en
// castellano, la continuación (siempre una orden ejecutable o una acción concreta,
// regla 11 de tasks.md) y los detalles legibles por máquina.
type Refusal struct {
	Code         Code
	Message      string
	Continuation string
	Details      map[string]string
	// Decision solo la lleva `decision_required` (RF-BRA-08).
	Decision *Decision
}

// Decision es la pregunta de un `decision_required` (design §4.3): el texto y las respuestas
// posibles, cada una con su efecto y la orden que la da. Los tokens de Answer son estables, en
// inglés; Label y Effect están en castellano.
type Decision struct {
	Question string           `json:"question"`
	Choices  []DecisionChoice `json:"choices"`
}

// DecisionChoice es una respuesta posible de una Decision: Answer es el valor de `--mode`,
// Label su etiqueta, Effect lo que hace y Invocation la orden completa que la da.
type DecisionChoice struct {
	Answer     string `json:"answer"`
	Label      string `json:"label"`
	Effect     string `json:"effect"`
	Invocation string `json:"invocation"`
}

// UnusableDirectory es el rechazo `not_a_git_repository` de un directorio de partida
// que no existe, no es un directorio o no se puede leer. reason es la frase que lo
// explica y ya nombra el directorio.
func UnusableDirectory(operation, reason string) *Refusal {
	return &Refusal{Code: CodeNotAGitRepository, Message: reason, Continuation: cwdContinuation(operation)}
}

// NotAGitRepository es el rechazo `not_a_git_repository` de un directorio que existe
// pero no pertenece a ningún repositorio git.
func NotAGitRepository(operation, dir string) *Refusal {
	return &Refusal{
		Code:         CodeNotAGitRepository,
		Message:      fmt.Sprintf("%s no pertenece a ningún repositorio git", dir),
		Continuation: initContinuation(operation, dir),
	}
}

// GitFailed es el error `git_failed`: una invocación de git falló por una causa que
// ningún otro código cubre. Nombra la operación que se intentaba (gitOperation, en
// castellano) y resume el error de git, también en Details para quien lee el JSON
// por máquina (RF-BRA-02). operation es la de `axiom branch` que se repite en la
// continuación, y dir el directorio de partida.
func GitFailed(operation, dir, gitOperation string, err error) *Refusal {
	return &Refusal{
		Code:         CodeGitFailed,
		Message:      fmt.Sprintf("git falló al %s: %v", gitOperation, err),
		Continuation: retryContinuation(operation, dir),
		Details:      map[string]string{"operation": gitOperation, "summary": err.Error()},
	}
}
