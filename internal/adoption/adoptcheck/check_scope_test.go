package adoptcheck

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
)

// Adopción por áreas (H-18): con un inventario acotado por --source, `check` solo exige la
// cobertura de ese origen y rechaza un `Origen:` fuera del inventario.

// legadoDoc es otra área del mismo repositorio, con identificadores que chocan entre sí:
// fuera del alcance no debe producir ningún fallo.
const legadoDoc = "# Legado\n\n## RF-100 Exportar\n\nTexto.\n\n## RF-100 Importar\n\nTexto.\n\n## RNF-7 Rendimiento\n\nTexto.\n"

func newScopedFixture(t *testing.T) *checkFixture {
	t.Helper()
	f := newCheckFixture(t)
	writeTree(t, f.loc.WorkspaceRoot, map[string]string{"otros/requisitos-legado.md": legadoDoc})
	f.writeScopedInventory(t, "docs/requisitos.md")
	return f
}

func (f *checkFixture) writeScopedInventory(t *testing.T, sources ...string) {
	t.Helper()
	inv, err := adoption.Scan(f.loc.WorkspaceRoot, adoption.ScanOptions{Sources: sources})
	if err != nil {
		t.Fatal(err)
	}
	data, err := inv.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	f.write(t, adoption.InventoryFileName, string(data))
}

func TestCheck_ConAlcanceSoloExigeLaCoberturaDeEseOrigen(t *testing.T) {
	f := newScopedFixture(t)
	report := f.check(t)
	if !report.Passed {
		t.Fatalf("con el alcance docs/requisitos.md debe pasar; fallos: %+v", report.Failures)
	}
	if !reflect.DeepEqual(report.Scope, []string{"docs/requisitos.md"}) {
		t.Fatalf("scope del informe = %v", report.Scope)
	}

	// Control: el inventario del repositorio entero sí exige el área ajena.
	f.writeInventory(t)
	whole := f.check(t)
	if whole.Passed || len(failuresOf(whole, RuleCoverage)) == 0 || len(failuresOf(whole, RuleForeignIDConflict)) == 0 {
		t.Fatalf("sin alcance el área ajena debe fallar; fallos: %+v", whole.Failures)
	}
}

func TestCheck_OrigenFueraDelInventarioSeRechaza(t *testing.T) {
	f := newScopedFixture(t)
	delta := validDelta + `
### Requirement: Exportar (RF-100)

El sistema DEBE exportar.

Origen: otros/requisitos-legado.md#rf-100-exportar (RF-100)

#### Scenario: Exporta
- **DADO** datos
- **CUANDO** se exportan
- **ENTONCES** se obtiene un fichero
`
	f.write(t, "specs/proyecto/spec.md", delta)
	report := f.check(t)
	requireFailure(t, report, RuleOrigin, "otros/requisitos-legado.md", "--source docs/requisitos.md --source otros/requisitos-legado.md")
	if got := len(failuresOf(report, RuleOrigin)); got != 1 {
		t.Fatalf("un solo fallo de origen, hay %d: %+v", got, failuresOf(report, RuleOrigin))
	}
}

func TestCheck_ContinuacionesRepitenElAlcance(t *testing.T) {
	f := newScopedFixture(t)
	path := filepath.Join(f.loc.WorkspaceRoot, "docs", "requisitos.md")
	if err := os.WriteFile(path, []byte(requisitosDoc+"\nCambio.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := f.check(t)
	stale := failuresOf(report, RuleInventoryStale)
	if len(stale) != 1 || !strings.Contains(stale[0].Detail, "axiom archive adopt scan --change "+checkChange+" --source docs/requisitos.md") {
		t.Fatalf("la continuación debe repetir --source; inventory_stale = %+v", stale)
	}
}
