package sddstatus

import (
	"slices"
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
		if !strings.Contains(reason, "design.md §5.5") {
			t.Errorf("%s/%s: cita de la sección incorrecta: %q", c.gate, c.store, reason)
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

// H-181 y H-163: las etiquetas y los efectos de las salidas de la pregunta, con su nota fija, están
// en castellano en toda compuerta, con el destino resuelto y sin él; las respuestas siguen siendo
// los tokens canónicos.
func TestGateQuestionChoicesAreInSpanish(t *testing.T) {
	t.Parallel()
	publication := &GatePublication{Remote: "origin", Branch: "feat/x"}
	threeWay := []string{gateAnswerRejected, gateAnswerHandOff, gateAnswerApproved}
	twoWay := []string{gateAnswerApproved, gateAnswerRejected}
	for _, c := range []struct {
		gate    string
		answers []string
		pub     *GatePublication
		labels  map[string]string
	}{
		{gate: string(kickoff.GateSpec), answers: threeWay, pub: publication, labels: map[string]string{
			gateAnswerRejected: "Iterar sobre este artefacto", gateAnswerHandOff: "Aprobar, publicar y parar", gateAnswerApproved: "Aprobar, publicar y continuar"}},
		{gate: string(kickoff.GateSpec), answers: threeWay, labels: map[string]string{
			gateAnswerRejected: "Iterar sobre este artefacto", gateAnswerHandOff: "Aprobar, publicar y parar", gateAnswerApproved: "Aprobar, publicar y continuar"}},
		{gate: string(kickoff.GateSpec), answers: twoWay, labels: map[string]string{
			gateAnswerRejected: "Iterar sobre este artefacto", gateAnswerApproved: "Aprobar y continuar"}},
		{gate: string(kickoff.GateIntegration), answers: twoWay, labels: map[string]string{
			gateAnswerRejected: "Rechazar esta compuerta", gateAnswerApproved: "Aprobar esta compuerta"}},
	} {
		choices := gateQuestionChoices("/repo", "demo", c.gate, c.answers, c.pub)
		if len(choices) != len(c.answers) {
			t.Fatalf("%s: %d salidas, se esperaban %d", c.gate, len(choices), len(c.answers))
		}
		for i, choice := range choices {
			if choice.Answer != c.answers[i] || choice.Label != c.labels[choice.Answer] {
				t.Errorf("%s: salida %d = %q / %q, se esperaba %q / %q", c.gate, i, choice.Answer, choice.Label, c.answers[i], c.labels[c.answers[i]])
			}
			if !strings.HasPrefix(choice.Effect, "Registra una decisión aprobada") && !strings.HasPrefix(choice.Effect, "Deja la compuerta") {
				t.Errorf("%s/%s: el efecto no está en castellano: %q", c.gate, choice.Answer, choice.Effect)
			}
			for _, english := range []string{"Approve", "Reject", "Iterate", "Records", "Keeps gate", "refused publication", "remain yours", "the change branch", "Whoever continues"} {
				if strings.Contains(choice.Label+choice.Effect, english) {
					t.Errorf("%s/%s: el texto conserva %q: %q / %q", c.gate, choice.Answer, english, choice.Label, choice.Effect)
				}
			}
			if choice.Answer != gateAnswerRejected && slices.Contains(c.answers, gateAnswerHandOff) && !strings.HasSuffix(choice.Effect, publicationKeepsApprovalNote) {
				t.Errorf("%s/%s: el efecto que publica debe acabar con la nota fija: %q", c.gate, choice.Answer, choice.Effect)
			}
		}
	}
	if publicationKeepsApprovalNote != "Una publicación rechazada conserva la aprobación. Los push de código, las pull requests y los merges siguen siendo tuyos." {
		t.Errorf("nota fija = %q", publicationKeepsApprovalNote)
	}
}

// H-163: los motivos de un artefacto ausente o incompleto, y de un plan sin casillas, están en
// castellano, con el plural de los planes por rol.
func TestArtifactBlockedReasonsAreInSpanish(t *testing.T) {
	t.Parallel()
	reasons := artifactBlockedReasonsForRoleTasks(map[string]ArtifactState{}, TaskProgress{}, "demo", nil, nil)
	want := []string{
		"proposal.md no existe o está incompleto.",
		"openspec/changes/demo/specs/<domain>/spec.md no existe o está incompleto.",
		"design.md no existe o está incompleto.",
		"tasks.md no existe o está incompleto.",
	}
	if !slices.Equal(reasons.expectedPlanning, want) {
		t.Errorf("motivos = %q, se esperaba %q", reasons.expectedPlanning, want)
	}
	done := map[string]ArtifactState{"proposal": ArtifactDone, "specs": ArtifactDone, "design": ArtifactDone, "tasks": ArtifactDone}
	if got := artifactBlockedReasonsForRoleTasks(done, TaskProgress{}, "demo", nil, nil).genuine; !slices.Equal(got, []string{"tasks.md no tiene casillas de tarea en Markdown."}) {
		t.Errorf("motivo sin casillas = %q", got)
	}
	if got := missingTasksReason([]string{"tasks.web.md"}); got != "tasks.web.md no existe o está incompleto." {
		t.Errorf("singular = %q", got)
	}
	if got := missingTasksReason([]string{"tasks.api.md", "tasks.web.md"}); got != "tasks.api.md, tasks.web.md no existen o están incompletos." {
		t.Errorf("plural = %q", got)
	}
}
