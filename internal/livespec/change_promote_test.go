package livespec

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// H-148 (prov:ARC:1): la capacidad nueva de un cambio de adopción, escrita como delta solo
// ADDED, llega a la spec viva con su título real y `## Requirements`; la delta del cambio no
// cambia. Todos los textos son inventados.
func TestPlanChangePromotesANewCapabilityWrittenAsAnAddedOnlyDelta(t *testing.T) {
	delta := "# Delta para Documentos (Gestión Documental)\n\n## ADDED Requirements\n\n### Requirement: Alta (REQ-60.1)\n\nEl sistema DEBE dar de alta.\n\nOrigen: docs/req.md#alta\n"
	loc, reg := changeFixture(t, reqid.Default(), map[string]string{changeFile("documentos"): delta})
	plan := planChange(t, loc, reg, ChangeOptions{})

	got := capabilityOf(t, plan, "documentos")
	want := "# Documentos (Gestión Documental)\n\n## Requirements\n\n### Requirement: Alta (REQ-60.1)\n\nEl sistema DEBE dar de alta.\n\nOrigen: docs/req.md#alta\n"
	if got.Outcome != OutcomeCreated || got.Content != want {
		t.Fatalf("documentos = %+v\nquiero el contenido %q", got, want)
	}
	if _, err := plan.Apply(); err != nil {
		t.Fatal(err)
	}
	living := readFile(t, filepath.Join(loc.PlanningHome, "specs", "documentos", "spec.md"))
	if strings.Contains(living, "Delta para") || strings.Contains(living, "## ADDED Requirements") {
		t.Errorf("la spec viva no hereda la forma de la delta:\n%s", living)
	}
	if !readSame(t, filepath.Join(loc.PlanningHome, "changes", changeName, filepath.FromSlash("specs/documentos/spec.md")), delta) {
		t.Error("la delta del cambio no cambia")
	}
}
