package workspace

import (
	"reflect"
	"testing"
)

// H-24: `sdd.legacy_sources` es una lista no vacía de rutas sin repetir.
func TestDecodeSDDLegacySources(t *testing.T) {
	got, err := decodeSDD(sddNode(t, "sdd:\n  legacy_sources:\n    - docs/requisitos.md\n    - legado/\n"))
	if err != nil || got == nil || !reflect.DeepEqual(got.LegacySources, []string{"docs/requisitos.md", "legado/"}) {
		t.Fatalf("decodeSDD = %+v, %v", got, err)
	}
	if got, err := decodeSDD(sddNode(t, "sdd:\n  iso: true\n")); err != nil || got.LegacySources != nil {
		t.Fatalf("sin la clave no hay legado: %+v, %v", got, err)
	}
	invalid := []struct {
		name, source string
		wants        []string
	}{
		{"texto", "sdd:\n  legacy_sources: docs/requisitos.md\n", []string{"sdd.legacy_sources (línea 2)", "lista no vacía de rutas"}},
		{"lista vacía", "sdd:\n  legacy_sources: []\n", []string{"sdd.legacy_sources (línea 2)", "lista no vacía"}},
		{"elemento vacío", "sdd:\n  legacy_sources:\n    - docs/a.md\n    - \"\"\n", []string{"sdd.legacy_sources (línea 4)", "cada elemento"}},
		{"elemento mapa", "sdd:\n  legacy_sources:\n    - {a: b}\n", []string{"sdd.legacy_sources (línea 3)", "cada elemento"}},
		{"repetida", "sdd:\n  legacy_sources: [docs/a.md, docs/a.md]\n", []string{"sdd.legacy_sources (línea 2)", `"docs/a.md"`, "repetida"}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeSDD(sddNode(t, tc.source))
			if got != nil {
				t.Errorf("un bloque inválido no devuelve configuración: %+v", got)
			}
			wantErrorContains(t, err, tc.wants...)
		})
	}
}
