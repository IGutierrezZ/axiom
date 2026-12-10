package adoptcheck

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
)

// Regla unit_already_adopted (RF-ADP-03): una unidad del alcance que otro cambio ya cita en
// un `Origen:` o descarta en su `adoption.md` no se adopta dos veces. Todos los textos son
// inventados.

func otherDelta(title, origin string) string {
	return "# Delta\n\n## ADDED Requirements\n\n### Requirement: " + title + "\n\nEl sistema DEBE algo.\n\nOrigen: " + origin + "\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n"
}

func (f *checkFixture) writeOther(t *testing.T, files map[string]string) {
	t.Helper()
	writeTree(t, filepath.Join(f.loc.PlanningHome), files)
}

func TestCheck_UnidadYaAdoptadaPorOtroCambio(t *testing.T) {
	f := newSectionFixture(t)
	f.writeScopedInventory(t, "docs/areas.md")
	f.writeOther(t, map[string]string{
		"changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": otherDelta("Otra A (RF-900)", "docs/areas.md#rf-001-area-a (RF-001)"),
		"changes/adopcion-c/adoption.md":                            "# Adopción\n\n## Descartado\n\n- docs/areas.md#rf-003-area-b: fuera de alcance\n",
	})
	report := f.check(t)
	got := failuresOf(report, RuleUnitAlreadyAdopted)
	if len(got) != 2 {
		t.Fatalf("debe haber dos fallos unit_already_adopted, hay %d: %+v", len(got), report.Failures)
	}
	requireFailure(t, report, RuleUnitAlreadyAdopted, "docs/areas.md#rf-001-area-a", "adopcion-a", "archivado", "Origen", "cap-a", "Otra A (RF-900)",
		"axiom archive adopt scan --change "+checkChange, "--source <documento>#<ancla>", "axiom archive adopt status")
	requireFailure(t, report, RuleUnitAlreadyAdopted, "docs/areas.md#rf-003-area-b", "adopcion-c", "activo", "descarta", "fuera de alcance")
}

func TestCheck_AlcancesDisjuntosPasan(t *testing.T) {
	f := newSectionFixture(t) // alcance: area-a y a1
	f.writeOther(t, map[string]string{
		"changes/archive/2026-12-01-adopcion-b/specs/cap-b/spec.md": otherDelta("Otra B (RF-901)", "docs/areas.md#rf-003-area-b (RF-003)"),
		"changes/adopcion-d/adoption.md":                            "# Adopción\n\n## Descartado\n\n- docs/areas.md#rf-004-detalle-b1: no aplica\n",
	})
	report := f.check(t)
	if got := failuresOf(report, RuleUnitAlreadyAdopted); len(got) != 0 {
		t.Fatalf("alcances disjuntos no deben fallar: %+v", got)
	}
	if !report.Passed {
		t.Fatalf("el cambio debe pasar: %+v", report.Failures)
	}
}

func TestCheck_InventarioAjenoNoReclama(t *testing.T) {
	f := newSectionFixture(t)
	other, err := adoption.Scan(f.loc.WorkspaceRoot, adoption.ScanOptions{Sources: []string{"docs/areas.md#rf-001-area-a"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := other.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	f.writeOther(t, map[string]string{
		"changes/adopcion-e/" + adoption.InventoryFileName:                    string(data),
		"changes/archive/2026-12-01-adopcion-f/" + adoption.InventoryFileName: string(data),
	})
	if got := failuresOf(f.check(t), RuleUnitAlreadyAdopted); len(got) != 0 {
		t.Fatalf("el inventario de otro cambio no reclama: %+v", got)
	}
}

func TestCheck_SeExcluyeASiMismo(t *testing.T) {
	f := newSectionFixture(t)
	// El propio cambio ya cita area-a y a1 en su delta y está en changes/: no se reclama a sí mismo.
	if got := failuresOf(f.check(t), RuleUnitAlreadyAdopted); len(got) != 0 {
		t.Fatalf("un cambio no se reclama a sí mismo: %+v", got)
	}
	if !strings.Contains(areasDelta, "docs/areas.md#rf-001-area-a") {
		t.Fatal("el fixture debe citar area-a")
	}
}

// H-127: un `Origen:` sin ancla de un documento con secciones no cubre sus secciones, y el
// fallo de cobertura de cada una dice por qué y cómo citarla.
func TestCheck_OrigenSinAnclaExplicaLaCoberturaQueFalta(t *testing.T) {
	f := newSectionFixture(t) // alcance: area-a y a1
	f.write(t, "specs/proyecto/spec.md", strings.ReplaceAll(areasDelta, "Origen: docs/areas.md#rf-001-area-a (RF-001)", "Origen: docs/areas.md (RF-001)"))
	report := f.check(t)
	requireFailure(t, report, RuleCoverage, "docs/areas.md#rf-001-area-a", "se cita sin ancla", "solo se reclama un fichero entero", "`docs/areas.md#rf-001-area-a`")
	for _, failure := range failuresOf(report, RuleCoverage) {
		if failure.Subject == "docs/areas.md#rf-002-detalle-a1" {
			t.Fatalf("a1 está cubierta y no debe fallar: %+v", failure)
		}
	}
}
