package settings

import (
	"testing"
)

// `axiom.min_version` se muestra en Ajustes con su valor y su línea, sin editarse:
// rige en cuanto se guarda y la sube a mano quien mantiene el proyecto.
func TestCatalogShowsMinVersionReadOnly(t *testing.T) {
	snap := readSnapshot(t, monoDoc+"axiom:\n  min_version: \"3.12.0\"\n")
	e := mustEntry(t, snap, "axiom.min_version")
	if e.Editable || e.ReadOnlyReason == "" {
		t.Errorf("axiom.min_version debe ser de solo lectura: %+v", e)
	}
	if e.Section != "axiom" || e.Value != "3.12.0" || !e.Declared || e.Line != 11 {
		t.Errorf("entrada = %+v", e)
	}

	absent := mustEntry(t, readSnapshot(t, monoDoc), "axiom.min_version")
	if absent.Declared || absent.Value != nil {
		t.Errorf("sin la clave no hay valor: %+v", absent)
	}
}

// `engram.capture_prompts` se muestra en Ajustes con su valor, su línea y su valor
// por defecto, sin editarse: rige en el siguiente `axiom sync`.
func TestCatalogShowsCapturePromptsReadOnly(t *testing.T) {
	snap := readSnapshot(t, monoDoc+"engram:\n  capture_prompts: false\n")
	e := mustEntry(t, snap, "engram.capture_prompts")
	if e.Editable || e.ReadOnlyReason == "" {
		t.Errorf("engram.capture_prompts debe ser de solo lectura: %+v", e)
	}
	if e.Section != "engram" || e.Value != false || !e.Declared || e.Line != 11 || e.Default != "true" {
		t.Errorf("entrada = %+v", e)
	}

	absent := mustEntry(t, readSnapshot(t, monoDoc), "engram.capture_prompts")
	if absent.Declared || absent.Value != nil || absent.Default != "true" {
		t.Errorf("sin la clave no hay valor y el defecto es true: %+v", absent)
	}
}
