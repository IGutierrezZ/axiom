package adoption

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Unidades reclamadas por otros cambios (RF-ADP-03): «cubre» se lee de forma literal, por
// `Origen:` de una delta o por un descarte de `adoption.md`. Todos los textos son inventados.

func deltaWithOrigin(heading, origin string) string {
	return "# Delta\n\n## ADDED Requirements\n\n### Requirement: " + heading + "\n\nEl sistema DEBE algo.\n\nOrigen: " + origin + "\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n"
}

func claimKeys(claims []Claim) []string {
	var out []string
	for _, c := range claims {
		out = append(out, strings.Join([]string{c.Path + "#" + c.Anchor, c.Kind, c.Change, c.Capability}, "|"))
	}
	return out
}

func TestReadClaims_LeeOrigenYDescartadoDeActivosYArchivados(t *testing.T) {
	home := t.TempDir()
	writeTree(t, home, map[string]string{
		"changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Area A (RF-001)", "docs/req.md#area-a (RF-001)"),
		"changes/archive/2026-12-01-adopcion-a/adoption.md":         "# Adopción\n\n## Descartado\n\n- docs/req.md#glosario: no es un requisito\n",
		"changes/adopcion-c/specs/cap-c/spec.md":                    deltaWithOrigin("Area C (RF-003)", "docs/req.md#area-c (RF-003)"),
		"changes/adopcion-c/adoption.md":                            "# Adopción\n\n## Descartado\n\n- docs/req.md#area-b: sin motivo de negocio\n- docs/req.md#area-z:\n",
		"changes/archive/no-es-un-cambio/specs/cap-x/spec.md":       deltaWithOrigin("X (RF-900)", "docs/req.md#x (RF-900)"),
	})
	got, err := ReadClaims(home, ClaimOptions{IncludeActive: true})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docs/req.md#area-a|origin|adopcion-a|cap-a",
		"docs/req.md#area-b|discard|adopcion-c|",
		"docs/req.md#area-c|origin|adopcion-c|cap-c",
		"docs/req.md#area-z|discard|adopcion-c|",
		"docs/req.md#glosario|discard|adopcion-a|",
	}
	if keys := claimKeys(got); !reflect.DeepEqual(keys, want) {
		t.Fatalf("reclamaciones = %v\nquería %v", keys, want)
	}
	for _, c := range got {
		switch c.Change {
		case "adopcion-a":
			if !c.Archived {
				t.Errorf("adopcion-a está archivado: %+v", c)
			}
		case "adopcion-c":
			if c.Archived {
				t.Errorf("adopcion-c está activo: %+v", c)
			}
		}
	}
	if got[0].Requirement != "Area A (RF-001)" || got[1].Reason != "sin motivo de negocio" {
		t.Fatalf("requisito o motivo sin leer: %+v", got)
	}
}

func TestReadClaims_SpecVivaSinCambio(t *testing.T) {
	home := t.TempDir()
	writeTree(t, home, map[string]string{
		"specs/cap-v/spec.md": "# Spec\n\n## Requirements\n\n### Requirement: Viva (RF-010)\n\nEl sistema DEBE vivir.\n\nOrigen: docs/req.md#area-v (RF-010)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n",
	})
	got, err := ReadClaims(home, ClaimOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Change != "" || got[0].Archived || got[0].Capability != "cap-v" ||
		got[0].Path != "docs/req.md" || got[0].Anchor != "area-v" || got[0].Kind != ClaimOrigin || got[0].Requirement != "Viva (RF-010)" {
		t.Fatalf("la spec viva debe reclamar sin cambio: %+v", got)
	}
}

func TestReadClaims_DeduplicaLaSpecVivaConElArchivado(t *testing.T) {
	home := t.TempDir()
	delta := deltaWithOrigin("Area A (RF-001)", "docs/req.md#area-a (RF-001)")
	writeTree(t, home, map[string]string{
		"changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": delta,
		"specs/cap-a/spec.md": "# Spec\n\n## Requirements\n\n### Requirement: Area A (RF-001)\n\nEl sistema DEBE algo.\n\nOrigen: docs/req.md#area-a (RF-001)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n",
	})
	got, err := ReadClaims(home, ClaimOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Change != "adopcion-a" || !got[0].Archived {
		t.Fatalf("debe quedar la reclamación que conoce el cambio: %+v", got)
	}
}

func TestReadClaims_ExcluyeElCambioYSinActivosSoloArchivados(t *testing.T) {
	home := t.TempDir()
	writeTree(t, home, map[string]string{
		"changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Area A (RF-001)", "docs/req.md#area-a (RF-001)"),
		"changes/adopcion-b/specs/cap-b/spec.md":                    deltaWithOrigin("Area B (RF-002)", "docs/req.md#area-b (RF-002)"),
		"changes/adopcion-c/specs/cap-c/spec.md":                    deltaWithOrigin("Area C (RF-003)", "docs/req.md#area-c (RF-003)"),
	})
	changes := func(opts ClaimOptions) []string {
		t.Helper()
		claims, err := ReadClaims(home, opts)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, c := range claims {
			out = append(out, c.Change)
		}
		return out
	}
	if got := changes(ClaimOptions{}); !reflect.DeepEqual(got, []string{"adopcion-a"}) {
		t.Fatalf("sin IncludeActive solo los archivados: %v", got)
	}
	if got := changes(ClaimOptions{IncludeActive: true, ExcludeChange: "adopcion-b"}); !reflect.DeepEqual(got, []string{"adopcion-a", "adopcion-c"}) {
		t.Fatalf("con ExcludeChange no aparece el propio cambio: %v", got)
	}
	if got := changes(ClaimOptions{IncludeActive: true, ExcludeChange: "adopcion-a"}); !reflect.DeepEqual(got, []string{"adopcion-b", "adopcion-c"}) {
		t.Fatalf("ExcludeChange también excluye un archivado: %v", got)
	}
}

func TestReadClaims_InventarioAjenoNoReclama(t *testing.T) {
	home := t.TempDir()
	writeTree(t, home, map[string]string{
		"changes/adopcion-b/adoption-inventory.yaml":                    "schema: axiom.openspec-adoption-inventory/v1\nsources:\n  - path: docs/req.md\n    sha256: abc\n    kind: markdown\n    units:\n      - anchor: area-a\n        title: Area A\n        line: 3\n",
		"changes/archive/2026-12-01-adopcion-a/adoption-inventory.yaml": "schema: axiom.openspec-adoption-inventory/v1\nsources:\n  - path: docs/req.md\n    sha256: abc\n    kind: markdown\n    units:\n      - anchor: area-a\n        title: Area A\n        line: 3\n",
	})
	got, err := ReadClaims(home, ClaimOptions{IncludeActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("un inventario no reclama nada: %+v", got)
	}
}

func TestReadClaims_SinCarpetasNoReclamaNada(t *testing.T) {
	got, err := ReadClaims(t.TempDir(), ClaimOptions{IncludeActive: true})
	if err != nil || len(got) != 0 {
		t.Fatalf("sin changes/ ni specs/ no hay reclamaciones: %+v, %v", got, err)
	}
}

func TestReadClaims_FicheroIlegibleEsError(t *testing.T) {
	home := t.TempDir()
	// Una carpeta con el nombre del fichero no se puede leer como fichero y no es «ausente».
	if err := os.MkdirAll(filepath.Join(home, "changes", "adopcion-b", "specs", "cap-b", "spec.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := ReadClaims(home, ClaimOptions{IncludeActive: true})
	if err == nil || !strings.Contains(err.Error(), "spec.md") {
		t.Fatalf("un fichero ilegible debe ser un error que lo nombre: %v", err)
	}
}

func entryDelta(op, title, origin string) string {
	return "# Delta\n\n## " + op + " Entries\n\n### " + title + "\n\nDefinición de prueba.\n\nOrigen: " + origin + "\n"
}

func TestReadClaims_EntradasTipadas(t *testing.T) {
	home := t.TempDir()
	writeTree(t, home, map[string]string{
		"changes/archive/2026-12-01-adopcion-g/specs/proyecto/glosario.md": entryDelta("ADDED", "Paciente", "docs/00_Glosario.md#paciente"),
		"changes/adopcion-m/specs/proyecto/glosario.md":                    entryDelta("MODIFIED", "Cita", "docs/00_Glosario.md#cita"),
		"specs/proyecto/modelo-datos.md":                                   "# Modelo de datos\n\n### Cliente\n\nEntidad de prueba.\n\nOrigen: docs/modelo.md#cliente\n",
		"changes/adopcion-m/specs/proyecto/otro.md":                        entryDelta("ADDED", "Ajeno", "docs/x.md#x"),
	})
	got, err := ReadClaims(home, ClaimOptions{IncludeActive: true})
	if err != nil {
		t.Fatal(err)
	}
	type row struct{ anchor, change, capability, document, requirement string }
	var rows []row
	for _, c := range got {
		rows = append(rows, row{c.Path + "#" + c.Anchor, c.Change, c.Capability, c.Document, c.Requirement})
	}
	want := []row{
		{"docs/00_Glosario.md#cita", "adopcion-m", "proyecto", "glosario", "Cita"},
		{"docs/00_Glosario.md#paciente", "adopcion-g", "proyecto", "glosario", "Paciente"},
		{"docs/modelo.md#cliente", "", "proyecto", "modelo-datos", "Cliente"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("reclamaciones = %+v\nquería %+v", rows, want)
	}
	if !got[1].Archived || got[0].Archived || got[2].Archived {
		t.Fatalf("archivado mal marcado: %+v", got)
	}
}
