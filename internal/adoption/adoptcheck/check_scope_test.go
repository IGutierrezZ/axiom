package adoptcheck

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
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

// Adopción por secciones de un documento compartido (H-18/H-90): con un alcance
// `documento#ancla`, la vigencia del inventario y la cobertura solo dependen de esa sección.

const areasDoc = "# Doc\n\n## RF-001 Area A\n\nTexto de A.\n\n### RF-002 Detalle A1\n\nDetalle de A1.\n\n## RF-003 Area B\n\nTexto de B.\n\n### RF-004 Detalle B1\n\nDetalle de B1.\n"

const areasDelta = `# Delta para proyecto

## ADDED Requirements

### Requirement: Area A (RF-001)

El sistema DEBE cubrir el área A.

Origen: docs/areas.md#rf-001-area-a (RF-001)

#### Scenario: Area A
- **DADO** un contexto
- **CUANDO** se usa
- **ENTONCES** funciona

### Requirement: Detalle A1 (RF-002)

El sistema DEBE cubrir el detalle A1.

Origen: docs/areas.md#rf-002-detalle-a1 (RF-002)

#### Scenario: Detalle A1
- **DADO** un contexto
- **CUANDO** se usa
- **ENTONCES** funciona
`

// newSectionFixture crea un workspace con docs/areas.md, un inventario acotado a la sección
// «Area A» y una delta que cubre sus dos unidades (area-a y a1).
func newSectionFixture(t *testing.T) *checkFixture {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/areas.md": areasDoc})
	f := &checkFixture{
		loc:        workspace.Location{WorkspaceRoot: root, PlanningHome: filepath.Join(root, "openspec")},
		changeRoot: filepath.Join(root, "openspec", "changes", checkChange),
	}
	withDeclaredPattern(t, f, "RF-<NNN>")
	f.writeScopedInventory(t, "docs/areas.md#rf-001-area-a")
	f.write(t, "specs/proyecto/spec.md", areasDelta)
	f.write(t, adoption.DiscardsFileName, "# Adopción\n")
	return f
}

func (f *checkFixture) editDoc(t *testing.T, rel, old, new string) {
	t.Helper()
	path := filepath.Join(f.loc.WorkspaceRoot, filepath.FromSlash(rel))
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s no contiene %q", rel, old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCheck_AlcanceDeSeccionSoloExigeEsaSeccion(t *testing.T) {
	f := newSectionFixture(t)
	report := f.check(t)
	if !report.Passed {
		t.Fatalf("con el alcance docs/areas.md#rf-001-area-a debe pasar; fallos: %+v", report.Failures)
	}
	if !reflect.DeepEqual(report.Scope, []string{"docs/areas.md#rf-001-area-a"}) {
		t.Fatalf("scope del informe = %v", report.Scope)
	}

	// Control: sin ancla el documento entero exige también el área B.
	f.writeScopedInventory(t, "docs/areas.md")
	whole := f.check(t)
	if whole.Passed || len(failuresOf(whole, RuleCoverage)) == 0 {
		t.Fatalf("sin ancla las unidades del área B deben fallar por cobertura; fallos: %+v", whole.Failures)
	}
}

func TestCheck_EditarOtraSeccionNoDesactualizaElInventario(t *testing.T) {
	f := newSectionFixture(t)
	f.editDoc(t, "docs/areas.md", "Texto de B.", "Texto de B editado.")
	report := f.check(t)
	if got := failuresOf(report, RuleInventoryStale); len(got) != 0 {
		t.Fatalf("editar el área B no debe desactualizar el inventario de A; fallos: %+v", got)
	}
	if !report.Passed {
		t.Fatalf("debe pasar; fallos: %+v", report.Failures)
	}
}

func TestCheck_EditarLaSeccionDelAlcanceLaDesactualiza(t *testing.T) {
	f := newSectionFixture(t)
	f.editDoc(t, "docs/areas.md", "Detalle de A1.", "Detalle de A1 editado.")
	report := f.check(t)
	requireFailure(t, report, RuleInventoryStale, "docs/areas.md", "cambió")
}

func TestCheck_AnclaDelAlcanceDesaparecidaEsInventoryStale(t *testing.T) {
	f := newSectionFixture(t)
	f.editDoc(t, "docs/areas.md", "## RF-001 Area A", "## RF-001 Zona A")
	report := f.check(t)
	requireFailure(t, report, RuleInventoryStale, "docs/areas.md", "`#rf-001-area-a`", "ya no existe",
		"axiom archive adopt scan --change "+checkChange+adoption.SourceFlags([]string{"docs/areas.md#rf-001-area-a"}))
}

func TestCheck_OrigenDeOtraSeccionDelMismoDocumentoSeRechaza(t *testing.T) {
	f := newSectionFixture(t)
	delta := areasDelta + `
### Requirement: Area B (RF-003)

El sistema DEBE cubrir el área B.

Origen: docs/areas.md#rf-003-area-b (RF-003)

#### Scenario: Area B
- **DADO** un contexto
- **CUANDO** se usa
- **ENTONCES** funciona
`
	f.write(t, "specs/proyecto/spec.md", delta)
	report := f.check(t)
	requireFailure(t, report, RuleOrigin, "docs/areas.md#rf-003-area-b", "fuera del alcance", "docs/areas.md#rf-001-area-a",
		adoption.SourceFlags([]string{"docs/areas.md#rf-001-area-a", "docs/areas.md#rf-003-area-b"}))
	if got := len(failuresOf(report, RuleOrigin)); got != 1 {
		t.Fatalf("un solo fallo de origen, hay %d: %+v", got, failuresOf(report, RuleOrigin))
	}
}

func TestCheck_ContinuacionRepiteLasAnclas(t *testing.T) {
	f := newSectionFixture(t)
	f.editDoc(t, "docs/areas.md", "Texto de A.", "Texto de A editado.")
	report := f.check(t)
	stale := failuresOf(report, RuleInventoryStale)
	want := "axiom archive adopt scan --change " + checkChange + adoption.SourceFlags([]string{"docs/areas.md#rf-001-area-a"})
	if len(stale) != 1 || !strings.Contains(stale[0].Detail, want) {
		t.Fatalf("la continuación debe repetir el --source con su ancla (%s); inventory_stale = %+v", want, stale)
	}
}
