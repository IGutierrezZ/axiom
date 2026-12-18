package cli

import (
	"errors"
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/manifest"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// `emit --dry-run --assume-approved` (H-222): ensayo de la entrega de un evento de compuerta cuando la
// compuerta aún no está aprobada, para ver el PATCH que llevaría la Task a «Tech Review» antes de
// decidir `axiom sdd gate record`. Nunca escribe gates.yaml, la cola ni integrations.yaml.

const assumeApprovedFlagUsage = "con --dry-run, ensaya el evento de una compuerta no aprobada como si se aprobara ahora; no registra nada"

// errAssumeApprovedNeedsDryRun es el error de uso de --assume-approved sin --dry-run.
var errAssumeApprovedNeedsDryRun = errors.New("--assume-approved solo es válido junto a --dry-run: un ensayo no registra ninguna aprobación y, sin --dry-run, `emit` no fabrica aprobaciones. Ejecuta `axiom integrations emit --help`")

// lastDecisionOf devuelve la última decisión de la compuerta en el ledger, o nil si no hay ninguna.
func lastDecisionOf(ledger kickoff.GateLedger, gate kickoff.GateKey) *kickoff.GateRecord {
	var last *kickoff.GateRecord
	for i := range ledger.Records {
		if ledger.Records[i].Gate == gate {
			last = &ledger.Records[i]
		}
	}
	return last
}

// manualGateEvent construye el evento de compuerta de `emit` y dice si la aprobación es supuesta. Sin
// assume exige una aprobación real en gates.yaml (lastGateRecord). Con assume (solo `--dry-run`), si
// la última decisión de la compuerta ya es approved usa ese registro real (no supone nada); en otro
// caso fabrica un registro sintético `approved` con el digest vigente, el actor de --actor o el por
// defecto y el ordinal hipotético (aprobaciones + 1), que es el de la aprobación que registraría
// `gate record` ahora. No escribe nada.
func manualGateEvent(loc workspace.Location, changeRoot string, eventType manifest.EventType, gate kickoff.GateKey, role, actorFlag string, assume bool) (integrations.Event, bool, error) {
	if !assume {
		record, err := lastGateRecord(changeRoot, gate)
		if err != nil {
			return integrations.Event{}, false, err
		}
		return gateIntegrationEvent(changeRoot, eventType, role, record), false, nil
	}
	ledger, err := kickoff.LoadGates(changeRoot)
	if err != nil {
		return integrations.Event{}, false, err
	}
	if last := lastDecisionOf(ledger, gate); last != nil && last.Decision == kickoff.DecisionApproved {
		return gateIntegrationEvent(changeRoot, eventType, role, *last), false, nil
	}
	sealed, err := kickoff.Load(changeRoot)
	if err != nil {
		return integrations.Event{}, false, err
	}
	digest, err := gateArtifactDigest(changeRoot, gate, sealed)
	if err != nil {
		return integrations.Event{}, false, err
	}
	actor := actorFlag
	if actor == "" {
		actor, _ = defaultActor(loc.WorkspaceRoot, gateActorTarget)
	}
	ordinal := 1
	for _, r := range ledger.Records {
		if r.Gate == gate && r.Decision == kickoff.DecisionApproved {
			ordinal++
		}
	}
	record := kickoff.GateRecord{Gate: gate, Decision: kickoff.DecisionApproved, ArtifactDigest: digest, Actor: actor, RecordedAt: nowUTC()}
	return gateIntegrationEventAt(changeRoot, eventType, role, record, ordinal), true, nil
}

// assumeApprovedNotice es la línea de texto que dice si el ensayo ha supuesto la aprobación o ha usado
// la real; vacía si no se pidió --assume-approved.
func assumeApprovedNotice(requested bool, gate string, assumed bool) string {
	switch {
	case !requested:
		return ""
	case assumed:
		return fmt.Sprintf("Ensayo con aprobación supuesta: la compuerta %s no está aprobada; no se ha registrado nada.", gate)
	default:
		return fmt.Sprintf("La compuerta %s ya está aprobada: se ensaya con su aprobación real; no se ha supuesto nada.", gate)
	}
}
