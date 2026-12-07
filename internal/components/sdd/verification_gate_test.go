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
