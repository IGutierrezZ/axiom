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
