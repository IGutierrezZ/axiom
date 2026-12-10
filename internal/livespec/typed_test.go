package livespec

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Las pruebas de los documentos de spec tipados en la integración SDD (prov:SPD:2,
// prov:SPD:4). Todos los textos son inventados.

const (
	typedGlossaryDelta = "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n"
	typedModelDelta    = "## ADDED Entries\n\n### Cobro\n\n| Campo | Tipo |\n|---|---|\n| importe | decimal |\n"
	typedGlossary      = "# Glosario: pagos\n\nTérminos de pagos.\n\n### Recibo\n\nJustificante de un cobro.\n"
)

func typedFile(capability, docType string) string {
	return "changes/" + changeName + "/specs/" + capability + "/" + docType + ".md"
}

// typedFixture monta el planning home con los ficheros dados y activa los tipos dados.
func typedFixture(t *testing.T, types []string, files map[string]string) (workspace.Location, *Registry) {
	t.Helper()
	loc, reg := changeFixture(t, reqid.Default(), files)
	if types != nil {
		loc.Declarations.SDD = &workspace.SDDConfig{SpecDocuments: types}
	}
	return loc, reg
}

func documentOf(t *testing.T, plan ChangeIntegration, capability, docType string) DocumentPlan {
	t.Helper()
	for _, d := range plan.Documents {
		if d.Capability == capability && d.Type == docType {
			return d
		}
	}
	t.Fatalf("el documento %s/%s no está en %+v", capability, docType, plan.Documents)
	return DocumentPlan{}
}

func readSpec(t *testing.T, loc workspace.Location, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(loc.PlanningHome, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Un cambio añade entradas de glosario y de modelo de datos: se crean los dos documentos, sin
// spec.md, y una segunda ejecución no escribe nada.
func TestPlanChangeCreatesTypedDocumentsAndIsIdempotent(t *testing.T) {
	loc, reg := typedFixture(t, []string{"glosario", "modelo-datos"}, map[string]string{
		typedFile("pagos", "glosario"):     typedGlossaryDelta,
		typedFile("pagos", "modelo-datos"): typedModelDelta,
	})
	plan := planChange(t, loc, reg, ChangeOptions{})
	if len(plan.Capabilities) != 0 {
		t.Fatalf("sin spec.md no hay capacidades de requisitos: %+v", plan.Capabilities)
	}
	if d := documentOf(t, plan, "pagos", "glosario"); d.Outcome != OutcomeCreated || d.Existed {
		t.Fatalf("glosario = %+v", d)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	want := "# Glosario: pagos\n\nIntegrado desde el cambio SDD `" + changeName + "`.\n\n### Recibo\n\nJustificante de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n"
	if got := readSpec(t, loc, "specs/pagos/glosario.md"); got != want {
		t.Fatalf("glosario:\n%q\nquiero:\n%q", got, want)
	}
	if got := readSpec(t, loc, "specs/pagos/modelo-datos.md"); !strings.HasPrefix(got, "# Modelo de datos: pagos\n") || !strings.Contains(got, "| importe | decimal |") {
		t.Fatalf("modelo de datos:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(loc.PlanningHome, "specs", "pagos", "spec.md")); !os.IsNotExist(err) {
		t.Fatalf("no se crea spec.md: %v", err)
	}

	again := planChange(t, loc, reg, ChangeOptions{})
	if !again.NothingToIntegrate() || documentOf(t, again, "pagos", "glosario").Outcome != OutcomeAlready {
		t.Fatalf("la segunda ejecución no escribe: %+v", again.Documents)
	}
	report := again.Report(nil)
	if len(report.Documents) != 2 || report.Documents[0].Path != "openspec/specs/pagos/glosario.md" || report.Documents[0].Outcome != OutcomeAlready {
		t.Fatalf("informe = %+v", report.Documents)
	}
}

// Sobre un documento existente: compone; con parte ya integrada, reanuda solo lo pendiente.
func TestPlanChangeComposesAndResumesATypedDocument(t *testing.T) {
	delta := "## MODIFIED Entries\n\n### Recibo\n\nJustificante firmado de un cobro.\n\n## ADDED Entries\n\n### Remesa\n\nAgrupación de recibos.\n"
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
		"specs/pagos/glosario.md":      typedGlossary,
		typedFile("pagos", "glosario"): delta,
	})
	plan := planChange(t, loc, reg, ChangeOptions{})
	d := documentOf(t, plan, "pagos", "glosario")
	if d.Outcome != OutcomeComposed || !strings.Contains(d.Content, "Justificante firmado") || !strings.HasSuffix(d.Content, "### Remesa\n\nAgrupación de recibos.\n") {
		t.Fatalf("composición = %+v", d)
	}

	partial := typedGlossary + "\n### Remesa\n\nAgrupación de recibos.\n"
	loc, reg = typedFixture(t, []string{"glosario"}, map[string]string{
		"specs/pagos/glosario.md":      partial,
		typedFile("pagos", "glosario"): delta,
	})
	d = documentOf(t, planChange(t, loc, reg, ChangeOptions{}), "pagos", "glosario")
	if d.Outcome != OutcomeResumed || len(d.Skipped) != 1 || d.Skipped[0].Section != "ADDED" || d.Skipped[0].Requirement != "Remesa" {
		t.Fatalf("reanudación = %+v", d)
	}
}

func documentErrorOf(t *testing.T, err error, code string) *DocumentError {
	t.Helper()
	var docErr *DocumentError
	if !errors.As(err, &docErr) || docErr.Code != code {
		t.Fatalf("err = %v; quiero un *DocumentError %s", err, code)
	}
	if report := projectError(err); report.Code != code || report.Continuation == "" {
		t.Fatalf("proyección = %+v", report)
	}
	return docErr
}

func TestPlanChangeRejectsTypedDocuments(t *testing.T) {
	cases := []struct {
		name, code, entry string
		files             map[string]string
	}{
		{"documento ausente", CodeDocumentMissing, "Recibo", map[string]string{
			typedFile("pagos", "glosario"): "## MODIFIED Entries\n\n### Recibo\n\nOtro.\n",
		}},
		{"ADDED divergente", CodeEntryDiverged, "Recibo", map[string]string{
			"specs/pagos/glosario.md":      typedGlossary,
			typedFile("pagos", "glosario"): "## ADDED Entries\n\n### Recibo\n\nOtro cuerpo.\n",
		}},
		{"tipo no activado", CodeSpecDocumentDisabled, "", map[string]string{
			typedFile("pagos", "seguridad"): "## ADDED Entries\n\n### Cifrado\n\nAES.\n",
		}},
		{"ilegible", CodeDocumentUnparseable, "", map[string]string{
			typedFile("pagos", "glosario"): "Solo prosa.\n",
		}},
		{"composición", CodeDocumentCompositionFailed, "", map[string]string{
			"specs/pagos/glosario.md":      typedGlossary,
			typedFile("pagos", "glosario"): "## REMOVED Entries\n\n### Recibo\n",
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loc, reg := typedFixture(t, []string{"glosario"}, tc.files)
			_, err := PlanChange(loc, changeName, ChangeOptions{}, reg)
			docErr := documentErrorOf(t, err, tc.code)
			if docErr.Entry != tc.entry || docErr.Capability != "pagos" {
				t.Fatalf("rechazo = %+v", docErr)
			}
		})
	}
}

// Un tipo no activado nombra el fichero y la clave.
func TestPlanChangeDisabledTypeNamesTheFileAndTheKey(t *testing.T) {
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{typedFile("pagos", "seguridad"): "## ADDED Entries\n\n### Cifrado\n\nAES.\n"})
	_, err := PlanChange(loc, changeName, ChangeOptions{}, reg)
	if err == nil || !strings.Contains(err.Error(), "openspec/changes/"+changeName+"/specs/pagos/seguridad.md") || !strings.Contains(err.Error(), "sdd.spec_documents") {
		t.Fatalf("err = %v", err)
	}
}

// Sin `sdd.spec_documents` no se lee ningún documento tipado: el plan y el informe son los de
// siempre, sin el campo `documents`.
func TestPlanChangeWithoutTheKeyIgnoresTypedFiles(t *testing.T) {
	loc, reg := typedFixture(t, nil, map[string]string{
		typedFile("pagos", "glosario"): "basura que no se lee",
		changeFile("pagos"):            "## ADDED Requirements\n\n### Requirement: Cobro (REQ-1.1)\n\nEl sistema DEBE cobrar.\n",
	})
	plan := planChange(t, loc, reg, ChangeOptions{})
	if len(plan.Documents) != 0 || len(plan.Capabilities) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	out, err := json.Marshal(plan.Report(nil))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"documents"`) {
		t.Fatalf("sin documentos tipados el informe no cambia: %s", out)
	}
}

// Los documentos tipados van en el mismo conjunto atómico que los spec.md y reciben la
// sustitución del mapa de provisionales.
func TestPlanChangeTypedDocumentsShareTheAtomicSetAndTheMap(t *testing.T) {
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
		changeFile("pagos"):            "## ADDED Requirements\n\n### Requirement: Cobro (prov:1:1)\n\nEl sistema DEBE cobrar.\n",
		typedFile("pagos", "glosario"): "## ADDED Entries\n\n### Cobro\n\nLo regula prov:1:1.\n",
	})
	plan := planChange(t, loc, reg, ChangeOptions{})
	written, err := plan.Apply()
	if err != nil {
		t.Fatal(err)
	}
	if got := readSpec(t, loc, "specs/pagos/glosario.md"); !strings.Contains(got, "Lo regula REQ-1.1.") {
		t.Fatalf("el glosario recibe el definitivo:\n%s", got)
	}
	if got := readSpec(t, loc, typedFile("pagos", "glosario")); !strings.Contains(got, "Lo regula REQ-1.1.") {
		t.Fatalf("la delta del cambio se reescribe con el definitivo:\n%s", got)
	}
	var names []string
	for _, p := range written {
		names = append(names, filepath.Base(p))
	}
	if strings.Join(names, ",") != "spec.md,glosario.md,spec.md,glosario.md,ids.yaml" {
		t.Fatalf("escritos = %v", names)
	}
}

// prov:SPD:2: el registro y check-ids ignoran las entradas tipadas, aunque su título tenga la
// forma de un identificador.
func TestRegistryIgnoresTypedEntries(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"specs/pagos/spec.md":                      "# P\n\n### Requirement: Cobro (REQ-1.1)\n\nEl sistema DEBE cobrar.\n",
		"specs/pagos/glosario.md":                  "# Glosario: pagos\n\n### REQ-1.1\n\nTérmino que parece un identificador.\n",
		"specs/proyecto/glosario.md":               "# Glosario: proyecto\n\n### Requirement: REQ-1.2\n\nNo es un requisito.\n",
		"changes/otro/specs/pagos/modelo-datos.md": "## ADDED Entries\n\n### Requirement: Cobro (REQ-1.1)\n\nNo es un requisito.\n",
	})
	reg, err := LoadRegistry(root, RegistryOptions{Pattern: reqid.Default()})
	if err != nil {
		t.Fatal(err)
	}
	if refs := reg.LookupIdentity("REQ-1.1"); len(refs) != 1 || filepath.Base(refs[0].Path) != "spec.md" {
		t.Fatalf("REQ-1.1 = %+v", refs)
	}
	if refs := reg.LookupIdentity("REQ-1.2"); len(refs) != 0 {
		t.Fatalf("REQ-1.2 = %+v", refs)
	}
}
