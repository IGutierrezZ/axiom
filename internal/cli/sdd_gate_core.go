package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
)

// Fuentes de los avisos que RecordGate recoge como datos (D2 del diseño de puertas-desde-ui).
const (
	gateNoticeBranchGuard         = "branch_guard"
	gateNoticeActorIdentity       = "actor_identity"
	gateNoticeIntegrationDispatch = "integration_dispatch"
	// gateNoticeIntegrationDelivered son las entregas con éxito (H-168): no son avisos, se nombran.
	gateNoticeIntegrationDelivered = "integration_delivered"
)

func gateCoded(code string, err error) error {
	if err == nil {
		return nil
	}
	return &sddgate.GateRecordError{Code: code, Err: err}
}

// RecordGate valida y registra la decisión de una puerta: es el único escritor de `gates.yaml` de
// `gate record`. Conserva el orden de comprobaciones de la CLI y emite el evento de integración una
// sola vez, tras anexar el registro.
func RecordGate(ctx context.Context, in sddgate.GateRecordInput) (sddgate.GateRecordOutcome, error) {
	outcome := sddgate.GateRecordOutcome{Change: in.Change, CommitReview: in.CommitReview}
	fail := func(err error) (sddgate.GateRecordOutcome, error) { return outcome, err }
	notice := func(source string) func(string) {
		return func(text string) { outcome.AddNotice(source, text) }
	}
	if err := ctx.Err(); err != nil {
		return fail(err)
	}

	parsed := kickoff.GateRecordArgs{
		CWD: in.CWD, Change: in.Change, Gate: in.Gate, Decision: in.Decision, Reason: in.Reason,
		Actor: in.Actor, HandOff: in.HandOff, EvidenceKind: in.EvidenceKind, Commit: in.Commit,
		BaseRef: in.BaseRef, Evidence: in.Evidence,
	}
	if err := kickoff.ValidateGateRecordArgs(parsed); err != nil {
		return fail(gateCoded(sddgate.GateCodeArgsInvalid, err))
	}
	commitReview := in.CommitReview
	if commitReview != "" {
		if _, err := parseCommitReviewMode(string(commitReview)); err != nil {
			return fail(gateCoded(sddgate.GateCodeArgsInvalid, err))
		}
	}
	if err := validateCommitReviewShape(parsed, commitReview); err != nil {
		return fail(gateCoded(sddgate.GateCodeArgsInvalid, err))
	}
	loc, changeRoot, err := resolveGovernanceChangeRoot(parsed.CWD, parsed.Change)
	if err != nil {
		return fail(err)
	}
	workspaceRoot := loc.WorkspaceRoot
	outcome.WorkspaceRoot = workspaceRoot
	parsed = completeGateBaseRef(parsed, loc)
	// Guarda A (RF-BRA-20): una sola consulta cubre AppendGate de esta invocación; la compuerta
	// de integración se registra en la rama de archivado (G-10).
	writerContext := branch.ContextOrdinary
	if parsed.Gate == kickoff.GateIntegration {
		writerContext = branch.ContextArchive
	}
	if err := guardChangeWriterCollect(changeRoot, parsed.Change, "sdd gate record", writerContext, notice(gateNoticeBranchGuard)); err != nil {
		return fail(err)
	}

	sealed, err := kickoff.Load(changeRoot)
	if err != nil {
		return fail(err)
	}
	if parsed.HandOff {
		if err := requireHandOffStops(parsed, sealed, workspaceRoot); err != nil {
			return fail(err)
		}
	}
	if commitReview != "" {
		if err := requireCommitReviewStops(parsed, sealed, workspaceRoot); err != nil {
			return fail(err)
		}
		// Sin cesión, prepareHandOff no corre: la puerta aún pendiente se comprueba aquí antes de
		// calcular nada más y otra vez bajo el cerrojo (RF-GAT-20).
		if !parsed.HandOff {
			ledger, err := kickoff.LoadGates(changeRoot)
			if err != nil {
				return fail(err)
			}
			if err := gateStillPendingCheck(parsed, workspaceRoot)(ledger); err != nil {
				return fail(err)
			}
		}
	}

	var roster []multirole.RoleAssignment
	if sealed != nil {
		roster = rosterFromKickoff(*sealed)
	}
	isRoleApply := isRoleApplyGate(parsed.Gate)
	if err := requireRosterGate(parsed, sealed, roster, workspaceRoot); err != nil {
		return fail(err)
	}

	actor, actorWarning := gateActor(parsed.Actor, workspaceRoot)
	digest, err := gateArtifactDigest(changeRoot, parsed.Gate, sealed)
	if err != nil {
		return fail(err)
	}
	if in.ExpectedDigest != "" && digest != in.ExpectedDigest {
		return fail(gateCoded(sddgate.GateCodeDigestChanged, fmt.Errorf("el artefacto de la compuerta %q del cambio %q cambió desde que lo viste; vuelve a abrir el detalle o consulta `axiom sdd status %s --cwd %s` y decide sobre la versión actual",
			parsed.Gate, parsed.Change, pathquote.ShellWord(parsed.Change), pathquote.Quote(workspaceRoot))))
	}
	// Exit 2 of a stop: every check is a read and runs BEFORE gates.yaml is written (DD-02).
	var handOff *handOffPrepared
	if parsed.HandOff {
		handOff, err = prepareHandOff(parsed, loc, changeRoot, roster, digest)
		if err != nil {
			return fail(err)
		}
	}
	record := kickoff.GateRecord{
		Gate:           parsed.Gate,
		Decision:       parsed.Decision,
		Reason:         parsed.Reason,
		ArtifactDigest: digest,
		HandedOff:      handOff != nil,
		CommitReview:   commitReview,
		Actor:          actor,
		RecordedAt:     time.Now().UTC(),
	}
	if handOff != nil {
		// The phase handed over is persisted as computed NOW: the roster moves on afterwards.
		record.HandedOffTo = handOff.handedOffTo
	}
	// Evidence verification runs, and can refuse, BEFORE kickoff.AppendGate:
	// an unconfirmed pr_merged ancestor must append nothing to gates.yaml
	// (task 21.1's second case), which is only guaranteed by checking first.
	if parsed.EvidenceKind != "" {
		evidence, evidenceErr := verifyGateEvidence(workspaceRoot, parsed)
		if evidenceErr != nil {
			return fail(gateCoded(sddgate.GateCodeEvidenceRefused, evidenceErr))
		}
		record.EvidenceKind = evidence.Kind
		record.EvidenceRef = evidence.Ref
		record.EvidenceBaseRef = evidence.BaseRef
		record.Verified = evidence.Verified
	}
	if err := requireGateOpen(parsed, loc, changeRoot, workspaceRoot); err != nil {
		return fail(err)
	}
	if handOff != nil || commitReview != "" || in.ExpectedDigest != "" {
		// The "still pending" check is repeated under the ledger lock: two recorders (exit 2 and
		// exit 3, two approvals with a commit review mode, or the dashboard with a seen digest) racing on the same pending gate must
		// leave a single approved record.
		err = kickoff.AppendGateChecked(changeRoot, record, gateStillPendingCheck(parsed, workspaceRoot))
	} else {
		err = kickoff.AppendGate(changeRoot, record)
	}
	if err != nil {
		return fail(err)
	}
	outcome.Record = record
	if actorWarning != "" {
		notice(gateNoticeActorIdentity)(actorWarning)
	}
	if text := designContextNotice(parsed, loc, changeRoot); text != "" {
		notice(gateNoticeContextDelta)(text)
	}
	emitGateIntegrationEvent(loc, changeRoot, record, notice(gateNoticeIntegrationDispatch), notice(gateNoticeIntegrationDelivered))

	// RF-GAT-15: aprobar publica, pero `gate record` solo registra. Calcula (sin ejecutar) la orden de
	// `axiom sdd publish` que sigue al registro, para que el orquestador la ejecute una vez.
	publish := resolveGatePublish(parsed, workspaceRoot, handOff)
	outcome.Publish = publish.target
	outcome.PublishUnavailable = publish.unavailable
	if handOff != nil {
		plan := handOff.plan
		outcome.HandedOffTo = handOff.handedOffTo
		outcome.Delivery = &plan
	}

	if isRoleApply && sealed != nil {
		closedValue := false
		outcome.LastRoleClosed = &closedValue
		if parsed.Decision == kickoff.DecisionApproved {
			closed, pending, evalErr := lastBlockingRoleJustClosed(changeRoot, roster, parsed.Gate)
			if evalErr != nil {
				return fail(evalErr)
			}
			closedValue = closed
			outcome.PendingNonBlocking = pending
		}
	}
	return outcome, nil
}
