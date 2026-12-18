package livespec

import (
	"strings"
	"testing"
)

// H-226 (ronda 9, F7.8 F4): con core.autocrlf=true las deltas y los documentos vivos están en
// CRLF. Un documento tipado se integra con un único final de línea: el de la delta si es
// nuevo y el de la canónica si ya existe. Todos los textos son inventados.

func crlfText(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

// uniformCRLF dice que todo salto del texto es CRLF y no hay ningún `\r` suelto.
func uniformCRLF(s string) bool {
	rest := strings.ReplaceAll(s, "\r\n", "")
	return !strings.ContainsAny(rest, "\r\n")
}

func TestPlanChangeCreatesATypedDocumentWithTheLineEndingOfItsDelta(t *testing.T) {
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
		typedFile("pagos", "glosario"): crlfText(typedGlossaryDelta),
	})
	d := documentOf(t, planChange(t, loc, reg, ChangeOptions{}), "pagos", "glosario")
	want := crlfText("# Glosario: pagos\n\nIntegrado desde el cambio SDD `" + changeName + "`.\n\n### Recibo\n\nJustificante de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n")
	if d.Outcome != OutcomeCreated || d.Content != want {
		t.Fatalf("documento nuevo = %s:\n%q\nquiero:\n%q", d.Outcome, d.Content, want)
	}
}

// Sobre una canónica CRLF, la delta compone sin pasar por la reanudación, sea cual sea su final
// de línea, y el documento queda uniforme.
func TestPlanChangeComposesATypedDocumentKeepingTheCanonicalLineEnding(t *testing.T) {
	delta := "## MODIFIED Entries\n\n### Recibo\n\nJustificante firmado de un cobro.\n\n## ADDED Entries\n\n### Remesa\n\nAgrupación de recibos.\n"
	want := crlfText("# Glosario: pagos\n\nTérminos de pagos.\n\n### Recibo\n\nJustificante firmado de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n")
	for _, tt := range []struct {
		name  string
		delta string
	}{{"delta CRLF", crlfText(delta)}, {"delta LF", delta}} {
		t.Run(tt.name, func(t *testing.T) {
			loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
				"specs/pagos/glosario.md":      crlfText(typedGlossary),
				typedFile("pagos", "glosario"): tt.delta,
			})
			d := documentOf(t, planChange(t, loc, reg, ChangeOptions{}), "pagos", "glosario")
			if d.Outcome != OutcomeComposed || len(d.Skipped) != 0 {
				t.Fatalf("resultado = %s, omitidas %+v; quiero composed sin omitidas", d.Outcome, d.Skipped)
			}
			if d.Content != want || !uniformCRLF(d.Content) {
				t.Fatalf("documento:\n%q\nquiero:\n%q", d.Content, want)
			}
		})
	}
}

// La reanudación (parte ya integrada) tampoco mezcla finales de línea.
func TestPlanChangeResumesATypedDocumentKeepingTheCanonicalLineEnding(t *testing.T) {
	delta := "## MODIFIED Entries\n\n### Recibo\n\nJustificante firmado de un cobro.\n\n## ADDED Entries\n\n### Remesa\n\nAgrupación de recibos.\n\n### Lote\n\nConjunto de remesas.\n"
	partial := crlfText(typedGlossary + "\n### Remesa\n\nAgrupación de recibos.\n")
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
		"specs/pagos/glosario.md":      partial,
		typedFile("pagos", "glosario"): crlfText(delta),
	})
	d := documentOf(t, planChange(t, loc, reg, ChangeOptions{}), "pagos", "glosario")
	if d.Outcome != OutcomeResumed || len(d.Skipped) != 1 || d.Skipped[0].Requirement != "Remesa" {
		t.Fatalf("reanudación = %+v", d)
	}
	want := crlfText("# Glosario: pagos\n\nTérminos de pagos.\n\n### Recibo\n\nJustificante firmado de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n### Lote\n\nConjunto de remesas.\n\n")
	if d.Content != want || !uniformCRLF(d.Content) {
		t.Fatalf("documento:\n%q\nquiero:\n%q", d.Content, want)
	}
}

// Una canónica LF con una delta CRLF queda en LF: ningún `\r` entra en un documento LF.
func TestPlanChangeKeepsALFTypedDocumentFreeOfCarriageReturns(t *testing.T) {
	loc, reg := typedFixture(t, []string{"glosario"}, map[string]string{
		"specs/pagos/glosario.md":      typedGlossary,
		typedFile("pagos", "glosario"): crlfText("## ADDED Entries\n\n### Remesa\n\nAgrupación de recibos.\n"),
	})
	d := documentOf(t, planChange(t, loc, reg, ChangeOptions{}), "pagos", "glosario")
	if want := typedGlossary + "### Remesa\n\nAgrupación de recibos.\n"; d.Outcome != OutcomeComposed || d.Content != want {
		t.Fatalf("documento = %s:\n%q\nquiero:\n%q", d.Outcome, d.Content, want)
	}
}

// En el carril ODD la delta vive dentro del documento `odd/tasks/<feature>.md`: una spec o un
// documento tipado nuevos toman el final de línea de ese documento (con core.autocrlf=true,
// CRLF), y uno en LF sigue saliendo en LF.
func TestPlanIntegrationCreatesFromAnODDDocumentWithItsLineEnding(t *testing.T) {
	delta := "## ADDED Requirements\n\n### Requirement: Cobro (prov:1:1)\n\nEl sistema DEBE cobrar.\n"
	text := featureDoc("", "## Spec viva\n\n"+capability("pagos", fence(delta)+"\n"+typedFence("glosario", typedODDEntry)))
	for _, tt := range []struct {
		name string
		text string
		crlf bool
	}{{"documento ODD CRLF", crlfText(text), true}, {"documento ODD LF", text, false}} {
		t.Run(tt.name, func(t *testing.T) {
			loc, reg := typedODDLocation(t, []string{"glosario"}, nil)
			plan, err := PlanIntegration(loc, parseOK(t, tt.text), reg)
			if err != nil {
				t.Fatal(err)
			}
			if len(plan.Capabilities) != 1 || len(plan.Documents) != 1 || plan.Capabilities[0].Outcome != OutcomeCreated || plan.Documents[0].Outcome != OutcomeCreated {
				t.Fatalf("plan = %+v", plan)
			}
			for name, content := range map[string]string{"spec.md": plan.Capabilities[0].Content, "glosario.md": plan.Documents[0].Content} {
				if tt.crlf && !uniformCRLF(content) || !tt.crlf && strings.Contains(content, "\r") {
					t.Errorf("%s no tiene el final de línea del documento ODD:\n%q", name, content)
				}
			}
		})
	}
}
