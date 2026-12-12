// Package sddgate reúne los tipos del registro y la publicación de una puerta SDD que comparten
// la CLI (`axiom sdd gate record`, `axiom sdd publish`) y el panel: la orden tipada, su resultado,
// los códigos de negativa, la parada que proyecta el status y el destino de la publicación.
// El núcleo que registra y publica vive en internal/cli.
package sddgate

import (
	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// GateRecordInput es la orden tipada de registrar la decisión de una puerta: los mismos campos que
// `axiom sdd gate record` (el dashboard la rellena sin pasar por un argv).
type GateRecordInput struct {
	CWD      string
	Change   string
	Gate     kickoff.GateKey
	Decision kickoff.GateDecision
	Reason   string
	// Actor vacío: la identidad git de la raíz del workspace, como la CLI sin --actor.
	Actor        string
	HandOff      bool
	CommitReview kickoff.CommitReviewMode // vacío: sin modo (equivale a notify)
	EvidenceKind kickoff.EvidenceKind
	Commit       string
	BaseRef      string
	Evidence     string
	// ExpectedDigest es el digest del artefacto que la persona vio al decidir (solo lo rellena el
	// dashboard). Con valor, un digest recalculado distinto se rechaza como gate_digest_changed y el
	// registro se anexa siempre bajo el cerrojo del ledger, negando una puerta ya aprobada. La CLI
	// lo deja vacío y conserva su comportamiento.
	ExpectedDigest string
}

// Códigos de GateRecordError (D3 del diseño de puertas-desde-ui).
const (
	GateCodeArgsInvalid     = "gate_args_invalid"
	GateCodeChangeNotFound  = "change_not_found"
	GateCodeChangeArchived  = "change_archived"
	GateCodeNoStops         = "gate_no_stops"
	GateCodeKickoffMissing  = "gate_kickoff_missing"
	GateCodeRoleNotInRoster = "gate_role_not_in_roster"
	GateCodeHandOffNA       = "hand_off_unavailable"
	GateCodeArtifactMissing = "gate_artifact_missing"
	GateCodeAlreadyResolved = "gate_already_resolved"
	GateCodeDigestChanged   = "gate_digest_changed"
	GateCodeEvidenceRefused = "gate_evidence_refused"
	// GateCodeNotOpen niega aprobar una compuerta que `axiom sdd status` todavía no abre (RF-GAT-35).
	GateCodeNotOpen = "gate_not_open"
)

// GateRecordError es una negativa de RecordGate con su código estable. Error() devuelve exactamente
// el mensaje de la CLI, de modo que el envoltorio es transparente.
type GateRecordError struct {
	Code string
	Err  error
}

func (e *GateRecordError) Error() string { return e.Err.Error() }
func (e *GateRecordError) Unwrap() error { return e.Err }

// GateNotice es un aviso del registro que la CLI vuelca a su sumidero de siempre y el dashboard
// devuelve en la respuesta.
type GateNotice struct {
	Source string // branch_guard | actor_identity | integration_dispatch | integration_delivered | publish
	Text   string
}

// GateRecordOutcome es el resultado de RecordGate. Notices se devuelve también con error.
type GateRecordOutcome struct {
	Change, WorkspaceRoot string
	Record                kickoff.GateRecord // tal como se anexó
	HandedOffTo           string
	Delivery              *branch.HandOffPlan // solo con la salida 2
	CommitReview          kickoff.CommitReviewMode
	Publish               *GatePublishTarget
	PublishUnavailable    string
	LastRoleClosed        *bool
	PendingNonBlocking    []kickoff.PendingRole
	Notices               []GateNotice
}

// AddNotice anexa un aviso de la fuente source.
func (o *GateRecordOutcome) AddNotice(source, text string) {
	o.Notices = append(o.Notices, GateNotice{Source: source, Text: text})
}

// GatePublishTarget es el destino de la publicación de los documentos que `gate record` calcula y no
// ejecuta (RF-GAT-15, DD-11): la misma forma que `gateQuestion.publication`. Invocation es la orden
// de `axiom sdd publish` atada a la rama con `--branch`, que el orquestador ejecuta una vez tras el
// registro. PRTarget es informativo y se omite en la integración in situ de un multirepo.
type GatePublishTarget struct {
	Remote     string `json:"remote"`
	Branch     string `json:"branch"`
	PRTarget   string `json:"prTarget,omitempty"`
	Invocation string `json:"invocation"`
}

// GateStop es la parada de puerta de un cambio tal como la proyecta `axiom sdd status` (C-06-f, D7),
// más lo necesario para reconstruir «aprobada sin publicar» tras una recarga (D9): siempre se
// devuelven la publicación del status, el último registro del ledger y el estilo de ejecución.
type GateStop struct {
	Change string
	// WorkspaceRoot es la raíz del status (`actionContext.workspaceRoot`), la que usa `Publish`.
	WorkspaceRoot string
	// RecordRoot es la raíz en la que se registra la decisión: la del status, o el worktree de
	// archivado registrado cuando la puerta es `integration`.
	RecordRoot      string
	ExecutionStyle  string
	ArtifactStore   string
	NextRecommended string
	BlockedReasons  []string
	// Question es la pregunta tipada de la puerta, con las opciones en su orden; nil sin parada.
	Question *sddstatus.SDDGovernanceGateResult
	// Digest es el de Question.Gate calculado sobre la carpeta del cambio de RecordRoot.
	Digest       string
	Publication  *sddstatus.PublicationProjection
	LastDecision *kickoff.GateRecord
}

// ChangePublishRequest es la petición del dashboard para publicar los documentos de un cambio tras
// aprobar una puerta (C-06-f): CWD es la raíz del espacio de trabajo y Branch la rama que la persona
// vio en pantalla, que siempre se ata.
type ChangePublishRequest struct{ CWD, Change, Branch string }

// ChangePublishRefusal es una negativa tipada de sddpublish, con su código, etiqueta, mensaje y
// continuación.
type ChangePublishRefusal struct {
	Code, Label, Message, Continuation string
	Details                            map[string]any
}

// ChangePublishResult es el resultado de publicar un cambio. Status es `published`, `up_to_date` o
// `refused`; con Refusal, Status es `refused`. Commit es el SHA del commit de documentos y PushedSHA
// el SHA subido. Notices lleva los avisos de la guarda.
type ChangePublishResult struct {
	Status, Remote, Branch, GitRoot, Commit, PushedSHA string
	UncommittedDocs                                    []string
	Resume                                             []string
	Refusal                                            *ChangePublishRefusal
	Notices                                            []GateNotice
}
