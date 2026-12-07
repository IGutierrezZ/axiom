package sdd

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

const delegatedVerificationGate = "Delegated Verification Gate (MANDATORY)"

// assertGateCarries comprueba que el gate compartido lleva cada frase y que llega al
// orquestador renderizado de Claude Code y de Codex.
func assertGateCarries(t *testing.T, wants []string) {
	t.Helper()
	gate := sharedOrchestratorSection(delegatedVerificationGate)
	claude := renderSDDOrchestratorAsset(model.AgentClaudeCode)
	if lazy, err := renderClaudeSessionPreflight(); err == nil {
		claude += lazy
	} else {
		t.Fatal(err)
	}
	codex := renderSDDOrchestratorAsset(model.AgentCodex)
	for _, want := range wants {
		if !strings.Contains(gate, want) {
			t.Errorf("el gate de verificación delegada no lleva %q", want)
		}
		if !strings.Contains(claude, want) {
			t.Errorf("el orquestador de Claude Code no renderiza %q", want)
		}
		if !strings.Contains(codex, want) {
			t.Errorf("el orquestador de Codex no renderiza %q", want)
		}
	}
}

// TestVerificationGateParentActsOnExhaustedCorrections fija que el padre decide el
// siguiente paso cuando un writer agota sus correcciones (gentle-ai 6daddcf1): nombra
// la causa y actúa, inline si es pequeño y se entiende, si no un writer nuevo con una
// hipótesis nueva, y nunca repite el mismo intento.
func TestVerificationGateParentActsOnExhaustedCorrections(t *testing.T) {
	assertGateCarries(t, []string{
		"- **Exhausted corrections**: a writer that exhausts its corrections returns `partial` with the evidence and the diagnosed cause of its loop; that ends its cycle, not the unit.",
		"The parent, not the user, names that cause and acts on it: it fixes it inline only when the fix is small and understood, and otherwise launches a new bounded writer whose handoff carries the diagnosis, the new evidence, and a new hypothesis.",
		"Never repeat the same attempt: the same cause again, or no new hypothesis, leaves the unit blocked while independent authorized work continues.",
		"Ask the user only for a genuinely human decision.",
	})
}

// TestVerificationGateVerifierDoesNotRerunTheWritersSuite fija que el verificador
// independiente no repite la suite que informó el writer, salvo el comando fallido
// exacto del usuario, y que su método sigue el tipo de cambio (gentle-ai 1ac23b15).
func TestVerificationGateVerifierDoesNotRerunTheWritersSuite(t *testing.T) {
	assertGateCarries(t, []string{
		"- **Independent verifier**: it does not re-run the suite the writer reported, because the parent spot check covers the writer's results;",
		"the exception is a failure the user reported, whose exact command the parent passes verbatim and the verifier runs, even when it is that suite, against the baseline and against the change.",
		"Its method follows the change kind the parent names: an external tool or environment change is reproduced in the real case with the real tool and the verifier's own probes;",
		"prompt or contract text is compared sentence by sentence with the baseline, reporting each lost qualifier and each contradiction;",
		"other code gets probes aimed at what the change can break.",
	})
}
