package adoptcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Adopción a documentos de spec tipados (H-95): las entradas `## ADDED Entries` de
// specs/<capacidad>/<tipo>.md son un destino de adopción con procedencia y cobertura, pero
// sin identificador ni escenarios. Todos los textos son inventados.

const (
	glosarioDoc = "## Paciente\n\nPersona atendida.\n\n## Cita\n\nReserva de hora.\n"
	modeloDoc   = "## Cliente\n\nEntidad de prueba.\n"

	glosarioDelta = `# Delta de glosario

## ADDED Entries

### Paciente

Persona atendida por el centro.

Origen: docs/00_Glosario.md#paciente

### Cita

Reserva de hora.

Origen: docs/00_Glosario.md#cita
`
	modeloDelta = "# Delta\n\n## ADDED Entries\n\n### Cliente\n\nEntidad de prueba.\n\nOrigen: docs/modelo.md#cliente\n"
)

// newEntriesFixture monta un cambio que adopta un glosario y un modelo de datos solo con
// entradas: sin spec.md ni adoption.md, con ambos tipos activados y sin `sdd.id_pattern`.
func newEntriesFixture(t *testing.T) *checkFixture {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/00_Glosario.md": glosarioDoc, "docs/modelo.md": modeloDoc})
	f := &checkFixture{
		loc:        workspace.Location{WorkspaceRoot: root, PlanningHome: filepath.Join(root, "openspec")},
		changeRoot: filepath.Join(root, "openspec", "changes", checkChange),
		pattern:    reqid.Default(),
	}
	f.loc.Declarations = workspace.Declarations{SDD: &workspace.SDDConfig{SpecDocuments: []string{"glosario", "modelo-datos"}}}
	f.writeScopedInventory(t, "docs/00_Glosario.md", "docs/modelo.md")
	f.write(t, "specs/proyecto/glosario.md", glosarioDelta)
	f.write(t, "specs/proyecto/modelo-datos.md", modeloDelta)
	return f
}

func TestCheck_GlosarioYModeloDeDatosSinDescartarNada(t *testing.T) {
	f := newEntriesFixture(t)
	report := f.check(t)
	if !report.Passed {
		t.Fatalf("un cambio solo de entradas debe pasar sin spec.md ni adoption.md: %+v", report.Failures)
	}
	if _, err := os.Stat(filepath.Join(f.changeRoot, "specs", "proyecto", "spec.md")); err == nil {
		t.Fatal("el fixture no debe tener spec.md")
	}
}

func TestCheck_DeltaTipadaConModifiedSeRechaza(t *testing.T) {
	f := newEntriesFixture(t)
	f.write(t, "specs/proyecto/glosario.md", glosarioDelta+"\n## MODIFIED Entries\n\n### Cita\n\nOtra.\n\nOrigen: docs/00_Glosario.md#cita\n")
	report := f.check(t)
	requireFailure(t, report, RuleFormat, "specs/proyecto/glosario.md", "MODIFIED Entries", "ADDED Entries")
	f.write(t, "specs/proyecto/glosario.md", "# Delta\n\n## ADDED Entries\n")
	requireFailure(t, f.check(t), RuleFormat, "specs/proyecto/glosario.md", "ninguna entrada")
}

func TestCheck_TipoNoActivadoSeRechaza(t *testing.T) {
	f := newEntriesFixture(t)
	f.loc.Declarations = workspace.Declarations{SDD: &workspace.SDDConfig{SpecDocuments: []string{"modelo-datos"}}}
	report := f.check(t)
	requireFailure(t, report, RuleFormat, "specs/proyecto/glosario.md", "sdd.spec_documents")

	// Sin la clave `sdd.spec_documents` (ni bloque `sdd`) tampoco se admite.
	f.loc.Declarations = workspace.Declarations{}
	requireFailure(t, f.check(t), RuleFormat, "specs/proyecto/glosario.md", "sdd.spec_documents")
}

func TestCheck_EntradaSinOrigenSeRechaza(t *testing.T) {
	f := newEntriesFixture(t)
	f.write(t, "specs/proyecto/modelo-datos.md", "# Delta\n\n## ADDED Entries\n\n### Cliente\n\nEntidad de prueba.\n")
	report := f.check(t)
	requireFailure(t, report, RuleOrigin, "Cliente", "la entrada", "specs/proyecto/modelo-datos.md", "Origen:")
	requireFailure(t, report, RuleCoverage, "docs/modelo.md#cliente")
}

func TestCheck_TituloDeEntradaRepetidoOYaIntegrado(t *testing.T) {
	f := newEntriesFixture(t)
	f.write(t, "specs/proyecto/glosario.md", glosarioDelta+"\n### Paciente\n\nOtra vez.\n\nOrigen: docs/00_Glosario.md#cita\n")
	requireFailure(t, f.check(t), RuleUniqueness, "Paciente", "glosario", "specs/proyecto/glosario.md")

	f.write(t, "specs/proyecto/glosario.md", glosarioDelta)
	writeTree(t, f.loc.PlanningHome, map[string]string{"specs/proyecto/glosario.md": "# Glosario\n\n### Cita\n\nYa integrada.\n"})
	report := f.check(t)
	requireFailure(t, report, RuleUniqueness, "Cita", "spec viva", "specs/proyecto/glosario.md")
	if got := failuresOf(report, RuleUniqueness); len(got) != 1 {
		t.Fatalf("solo «Cita» existe ya en la spec viva: %+v", got)
	}
}

func TestCheck_UnidadConIDsSoloEnEntradasNoExigePatron(t *testing.T) {
	f := newEntriesFixture(t)
	writeTree(t, f.loc.WorkspaceRoot, map[string]string{"docs/00_Glosario.md": "## RF-050 Paciente\n\nPersona atendida.\n\n## Cita\n\nReserva de hora.\n"})
	f.writeScopedInventory(t, "docs/00_Glosario.md", "docs/modelo.md")
	f.write(t, "specs/proyecto/glosario.md", strings.Replace(glosarioDelta, "docs/00_Glosario.md#paciente", "docs/00_Glosario.md#rf-050-paciente", 1))
	report := f.check(t)
	if got := failuresOf(report, RulePatternUndeclared); len(got) != 0 {
		t.Fatalf("un ID que solo migra a una entrada no exige patrón: %+v", got)
	}
	if got := failuresOf(report, RuleForeignIDConflict); len(got) != 0 {
		t.Fatalf("ni da conflicto de ID: %+v", got)
	}
	if !report.Passed {
		t.Fatalf("el cambio debe pasar: %+v", report.Failures)
	}
}

func TestCheck_UnidadYaAdoptadaPorUnaEntrada(t *testing.T) {
	f := newEntriesFixture(t)
	f.writeOther(t, map[string]string{
		"changes/archive/2026-12-01-adopcion-g/specs/otra/glosario.md": "# Delta\n\n## ADDED Entries\n\n### Paciente (otro)\n\nTexto.\n\nOrigen: docs/00_Glosario.md#paciente\n",
	})
	report := f.check(t)
	requireFailure(t, report, RuleUnitAlreadyAdopted, "docs/00_Glosario.md#paciente", "adopcion-g", "archivado", "entrada «Paciente (otro)»", "glosario")
}

func TestCheck_OrigenDeEntradaFueraDelAlcance(t *testing.T) {
	f := newEntriesFixture(t)
	writeTree(t, f.loc.WorkspaceRoot, map[string]string{"docs/otro.md": "## Otro\n\nTexto.\n"})
	f.write(t, "specs/proyecto/modelo-datos.md", modeloDelta+"\n### Otro\n\nTexto.\n\nOrigen: docs/otro.md#otro\n")
	report := f.check(t)
	requireFailure(t, report, RuleOrigin, "docs/otro.md#otro", "de la entrada «Otro» (`modelo-datos`)", "fuera del alcance del inventario")
}

func TestCheck_SinDeltasTipadasElMensajeSinDeltaNoCambia(t *testing.T) {
	const want = "el cambio no tiene ninguna delta en specs/<capacidad>/spec.md; redacta la delta de adopción con `## ADDED Requirements`"
	f := newCheckFixture(t)
	if err := os.RemoveAll(filepath.Join(f.changeRoot, "specs")); err != nil {
		t.Fatal(err)
	}
	withoutDeclaredPattern(f)
	got := failuresOf(f.check(t), RuleFormat)
	if len(got) != 1 || got[0].Subject != "specs/<capacidad>/spec.md" || got[0].Detail != want {
		t.Fatalf("sin sdd.spec_documents el mensaje no cambia: %+v", got)
	}

	// Con la clave declarada, el detalle añade el documento tipado y el subject se conserva.
	f.loc.Declarations = workspace.Declarations{SDD: &workspace.SDDConfig{SpecDocuments: []string{"glosario"}}}
	got = failuresOf(f.check(t), RuleFormat)
	if len(got) != 1 || got[0].Subject != "specs/<capacidad>/spec.md" || !strings.Contains(got[0].Detail, "ni en un documento tipado") ||
		!strings.Contains(got[0].Detail, "## ADDED Entries") {
		t.Fatalf("con sdd.spec_documents el detalle nombra el documento tipado: %+v", got)
	}
}
