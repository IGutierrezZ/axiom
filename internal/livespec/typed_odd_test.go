package livespec

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Las pruebas de los documentos de spec tipados desde el documento ODD (prov:SPD:5). Todos
// los textos son inventados.

func typedFence(docType, delta string) string {
	return "```openspec " + docType + "\n" + delta + "```\n"
}

const typedODDEntry = "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n"

func TestParseFeatureDocReadsTypedFences(t *testing.T) {
	requirements := "## ADDED Requirements\n\n" + addedBlock("Cobro", "REQ-1.1", "El sistema DEBE cobrar.")
	text := featureDoc("", "## Spec viva\n\n"+
		capability("pagos", fence(requirements)+"\n"+typedFence("glosario", typedODDEntry)+"\n"+typedFence("modelo-datos", "## ADDED Entries\n\n### Cobro\n\nEntidad.\n"))+
		capability("proyecto", typedFence("glosario", "## ADDED Entries\n\n### Paciente\n\nPersona.\n")))
	doc := parseOK(t, text)
	if len(doc.Capabilities) != 1 || doc.Capabilities[0].Name != "pagos" || !doc.HasDelta() {
		t.Fatalf("capacidades = %+v", doc.Capabilities)
	}
	var got []string
	for _, d := range doc.Documents {
		got = append(got, d.Capability+"/"+d.Type)
		if d.File != "odd/tasks/"+doc.Feature+".md" || d.TextLine == 0 || !strings.HasPrefix(d.Text, "## ADDED Entries") {
			t.Fatalf("documento = %+v", d)
		}
	}
	if strings.Join(got, ",") != "pagos/glosario,pagos/modelo-datos,proyecto/glosario" {
		t.Fatalf("documentos = %v", got)
	}
}

func TestParseFeatureDocRejectsInvalidTypedFences(t *testing.T) {
	cases := []struct {
		name, block, code string
	}{
		{"duplicada", typedFence("glosario", typedODDEntry) + "\n" + typedFence("glosario", typedODDEntry), "document_duplicate"},
		{"ilegible", typedFence("glosario", "Solo prosa.\n"), "document_unparseable"},
		{"sección desconocida", typedFence("glosario", typedODDEntry+"\n## Notas\n"), "document_unknown_section"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problems := parseProblems(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", tc.block)))
			wantProblem(t, problems, tc.code, "pagos/glosario")
		})
	}
}

// H-182 / RF-SPD-05: una casilla dentro de una valla tipada es texto de la entrada, no un defecto.
func TestParseFeatureDocAcceptsACheckboxInsideATypedFence(t *testing.T) {
	block := typedFence("glosario", "## ADDED Entries\n\n### Recibo\n\n- [ ] pendiente\n")
	doc := parseOK(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", block)))
	if len(doc.Documents) != 1 || !strings.Contains(doc.Documents[0].Text, "- [ ] pendiente") {
		t.Fatalf("documentos = %+v", doc.Documents)
	}
}

// Una valla `openspec` con otra palabra que no es un tipo sigue siendo la delta de requisitos.
func TestParseFeatureDocKeepsOtherFenceInfoAsRequirements(t *testing.T) {
	requirements := "## ADDED Requirements\n\n" + addedBlock("Cobro", "REQ-1.1", "El sistema DEBE cobrar.")
	doc := parseOK(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", "```openspec delta\n"+requirements+"```\n")))
	if len(doc.Capabilities) != 1 || len(doc.Documents) != 0 {
		t.Fatalf("doc = %+v", doc)
	}
}

func typedODDLocation(t *testing.T, types []string, files map[string]string) (workspace.Location, *Registry) {
	t.Helper()
	loc, reg := planFixture(t, files)
	if types != nil {
		loc.Declarations.SDD = &workspace.SDDConfig{SpecDocuments: types}
	}
	return loc, reg
}

func TestPlanIntegrationCreatesATypedDocumentAndIsIdempotent(t *testing.T) {
	loc, reg := typedODDLocation(t, []string{"glosario"}, nil)
	doc := parseOK(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", typedFence("glosario", typedODDEntry))))
	plan, err := PlanIntegration(loc, doc, reg)
	if err != nil {
		t.Fatalf("PlanIntegration: %v", err)
	}
	if len(plan.Documents) != 1 || plan.Documents[0].Outcome != OutcomeCreated || plan.NothingToIntegrate() || plan.Impact != ImpactDelta {
		t.Fatalf("plan = %+v", plan)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	want := "# Glosario: pagos\n\nIntegrado desde el documento ODD `odd/tasks/" + doc.Feature + ".md`.\n\n### Recibo\n\nJustificante de un cobro.\n"
	if got := readSpec(t, loc, "specs/pagos/glosario.md"); got != want {
		t.Fatalf("glosario:\n%q\nquiero:\n%q", got, want)
	}

	again, err := PlanIntegration(loc, doc, reg)
	if err != nil || !again.NothingToIntegrate() || again.Documents[0].Outcome != OutcomeAlready {
		t.Fatalf("segunda ejecución = %+v, %v", again.Documents, err)
	}
	report := again.Report(nil)
	if len(report.Documents) != 1 || report.Documents[0].Path != "openspec/specs/pagos/glosario.md" {
		t.Fatalf("informe = %+v", report.Documents)
	}
}

// Una valla de un tipo no activado se rechaza, también sin la clave.
func TestPlanIntegrationRejectsADisabledTypedFence(t *testing.T) {
	for _, types := range [][]string{nil, {"modelo-datos"}} {
		loc, reg := typedODDLocation(t, types, nil)
		doc := parseOK(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", typedFence("glosario", typedODDEntry))))
		_, err := PlanIntegration(loc, doc, reg)
		docErr := documentErrorOf(t, err, CodeSpecDocumentDisabled)
		if !strings.Contains(err.Error(), "sdd.spec_documents") || docErr.Type != "glosario" {
			t.Fatalf("err = %v", err)
		}
	}
}

// Sin documentos tipados, el informe ODD no lleva el campo `documents`.
func TestPlanIntegrationReportWithoutTypedDocumentsIsUnchanged(t *testing.T) {
	loc, reg := planFixture(t, nil)
	delta := "## ADDED Requirements\n\n" + addedBlock("Alta", "REQ-31.1", "El sistema DEBE dar de alta.")
	plan, err := PlanIntegration(loc, docWith(t, "", [2]string{"facturacion", delta}), reg)
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(plan.Report(nil))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"documents"`) {
		t.Fatalf("informe = %s", out)
	}
}

// El mapa de provisionales llega a la valla tipada en la spec viva y en el propio documento ODD.
func TestPlanIntegrationSubstitutesTheMapInTypedFences(t *testing.T) {
	loc, reg := typedODDLocation(t, []string{"glosario"}, nil)
	requirements := "## ADDED Requirements\n\n### Requirement: Cobro (prov:1:1)\n\nEl sistema DEBE cobrar.\n"
	doc := parseOK(t, featureDoc("", "## Spec viva\n\n"+capability("pagos", fence(requirements)+"\n"+typedFence("glosario", "## ADDED Entries\n\n### Cobro\n\nLo regula prov:1:1.\n"))))
	plan, err := PlanIntegration(loc, doc, reg)
	if err != nil {
		t.Fatalf("PlanIntegration: %v", err)
	}
	if !strings.Contains(plan.Documents[0].Content, "Lo regula REQ-1.1.") {
		t.Fatalf("glosario:\n%s", plan.Documents[0].Content)
	}
	if !strings.Contains(plan.docText, "Lo regula REQ-1.1.") || strings.Contains(plan.docText, "Lo regula prov:1:1") {
		t.Fatalf("el documento ODD se reescribe con el definitivo:\n%s", plan.docText)
	}
}
