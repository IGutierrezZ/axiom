package engram

import (
	"strings"
	"testing"
)

// El protocolo completo guarda una vez por petición (gentle-ai aa985662): una petición
// con varios arreglos se guarda una vez, al terminarla, en lugar de un guardado inmediato
// tras cada disparador. La regla vive fuera de los bloques capture:on/off, así que vale
// con la captura de prompts activada y desactivada.
func TestProtocolFullUsesPerRequestSaveCadence(t *testing.T) {
	for _, capture := range []bool{true, false} {
		got := protocolFull(capture)

		for _, want := range []string{
			"Call `mem_save` WITHOUT BEING ASKED after any of these:",
			"A request with several fixes is saved once, when the request is done, unless one fix has a non-obvious root cause worth its own entry. The save may share a turn with other tool calls; it does not need a turn of its own.",
			`If yes, call mem_save before your final answer."`,
		} {
			if !strings.Contains(got, want) {
				t.Errorf("protocolFull(%v) sin el texto de cadencia %q", capture, want)
			}
		}

		for _, stale := range []string{
			"Call `mem_save` IMMEDIATELY",
			"call mem_save NOW",
		} {
			if strings.Contains(got, stale) {
				t.Errorf("protocolFull(%v) conserva el guardado inmediato por disparador %q", capture, stale)
			}
		}
	}
}

// El cambio de cadencia no se lleva por delante las reglas que la rodean.
func TestProtocolFullKeepsRulesAroundSaveCadence(t *testing.T) {
	got := protocolFull(true)

	for _, want := range []string{
		"### PROACTIVE SAVE TRIGGERS (mandatory — do NOT wait for user to ask)",
		"- Bug fix completed (include root cause)",
		"Self-check after EVERY task",
		"### DELIVERY GUARANTEE — saving is not replying",
		"- **title**:",
		"- **type**:",
		"- **scope**:",
		"- **topic_key**",
		"### SESSION CLOSE PROTOCOL (mandatory)",
		"### AFTER COMPACTION",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("protocolFull(true) perdió la regla %q", want)
		}
	}
}
