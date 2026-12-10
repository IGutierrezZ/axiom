package sddstatus

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-151d: la cabecera, el motivo y el valor de la pregunta de una compuerta, y el motivo de bloqueo
// de una compuerta abierta, están en castellano.
func TestGateQuestionNarrativeIsInSpanish(t *testing.T) {
	t.Parallel()
	publication := &GatePublication{Remote: "origin", Branch: "feat/x"}
	for _, c := range []struct {
		gate, store string
		pub         *GatePublication
	}{
		{gate: string(kickoff.GateSpec), pub: publication},
		{gate: string(kickoff.GateSpec)},
		{gate: string(kickoff.GateSpec), store: string(ArtifactStoreEngram)},
		{gate: string(kickoff.GateIntegration)},
	} {
		headline, reason, value := gateQuestionNarrative("demo", c.gate, c.store, c.pub)
		if !strings.HasPrefix(headline, "La compuerta de revisión ") || !strings.HasPrefix(reason, "el cambio \"demo\" todavía no ha aprobado") {
			t.Errorf("%s/%s: cabecera o motivo no están en castellano: %q / %q", c.gate, c.store, headline, reason)
		}
		for _, english := range []string{"Block review gate", "Iterate keeps", "Approving unblocks", "gate ledger", "the change branch"} {
			if strings.Contains(headline+reason+value, english) {
				t.Errorf("%s/%s: el texto conserva %q: %q", c.gate, c.store, english, value)
			}
		}
		if !strings.HasSuffix(value, "queda registrada en el registro de compuertas del cambio para auditarla después.") {
			t.Errorf("%s/%s: valor = %q", c.gate, c.store, value)
		}
	}
}

func TestGovernanceBlockedReasonIsInSpanish(t *testing.T) {
	t.Parallel()
	pending, ok := governanceBlockedReason(&Governance{Gates: []kickoff.GateState{{Key: kickoff.GateSpec, Status: "pending"}}})
	if !ok || !strings.HasPrefix(pending, "La compuerta de revisión \"spec\" espera una decisión: ejecuta `axiom sdd gate record --gate spec") {
		t.Errorf("motivo pendiente = %q (ok %v)", pending, ok)
	}
	rejected, ok := governanceBlockedReason(&Governance{Gates: []kickoff.GateState{{Key: kickoff.GateSpec, Status: "rejected", Reason: "falta un caso"}}})
	if !ok || rejected != "La compuerta de revisión \"spec\" se rechazó: falta un caso" {
		t.Errorf("motivo rechazado = %q (ok %v)", rejected, ok)
	}
}
