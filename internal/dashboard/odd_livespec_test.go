package dashboard

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/livespec"
)

// RF-OLS-01: la sección `## Spec viva` NO DEBE alterar el listado ni el recuento de
// casillas del documento ODD. El listado no cuenta las casillas de las vallas (H-154), y
// ParseFeatureDoc sigue rechazando una casilla dentro de la delta.

const oddWithoutSpecSection = `# ODD · facturacion

## Objetivo

Emitir facturas.

## Tareas

- [x] 1.1 Modelo
- [ ] 1.2 Servicio
- [ ] 1.3 Pantalla

## Cierre

Pendiente.
`

const oddSpecSection = "\n## Spec viva\n\n### Capacidad: facturacion\n\n```openspec\n" +
	"## ADDED Requirements\n\n### Requirement: Alta de factura (REQ-31.1)\n\nEl sistema DEBE dar de alta una factura.\n\n" +
	"#### Scenario: Alta correcta\n\n- **DADO** un formulario válido\n- **CUANDO** se envía\n- **ENTONCES** se crea la factura\n```\n"

func TestParseODDDocCountsTheSameWithAndWithoutTheSpecSection(t *testing.T) {
	t.Parallel()
	without := parseODDDoc(oddWithoutSpecSection)
	with := parseODDDoc(oddWithoutSpecSection + oddSpecSection)

	if without.Total != 3 || without.Completed != 1 {
		t.Fatalf("sin sección: Total=%d Completed=%d, se esperaba 3 y 1", without.Total, without.Completed)
	}
	if with.Total != without.Total || with.Completed != without.Completed || with.Title != without.Title {
		t.Errorf("con sección = %+v, sin sección = %+v: el recuento no debe cambiar", with, without)
	}
	if _, err := livespec.ParseFeatureDoc("facturacion", []byte(oddWithoutSpecSection+oddSpecSection)); err != nil {
		t.Errorf("el documento de la prueba debe ser válido para la spec viva: %v", err)
	}
}

func TestParseODDDocIgnoresCheckboxesInsideFencesAndTheDeltaStillMayNotHaveThem(t *testing.T) {
	t.Parallel()
	withCheckbox := oddWithoutSpecSection + strings.Replace(oddSpecSection, "- **DADO** un formulario válido", "- [ ] un formulario válido", 1)

	if got := parseODDDoc(withCheckbox); got.Total != 3 || got.Completed != 1 {
		t.Fatalf("Total=%d Completed=%d: el listado no cuenta la casilla de la valla (H-154)", got.Total, got.Completed)
	}
	_, err := livespec.ParseFeatureDoc("facturacion", []byte(withCheckbox))
	if err == nil || !strings.Contains(err.Error(), "checkbox_in_delta") {
		t.Errorf("ParseFeatureDoc debe rechazar la casilla de la delta: %v", err)
	}
}

// RF-RID-14 / D11: la sección `## Identificadores asignados` no tiene casillas ni altera el
// listado, y el documento sigue siendo válido para la spec viva.
func TestParseODDDocIgnoresTheLiveSpecIDTraceSection(t *testing.T) {
	t.Parallel()
	trace := "\n## Identificadores asignados\n\n```yaml\nschema: axiom.requirement-ids/v1\npattern: REQ-<n>.<m>\n" +
		"assignments:\n  - provisional: prov:31:1\n    definitive: REQ-31.1\n    capability: facturacion\n    requirement: Alta de factura (REQ-31.1)\n```\n"
	base := oddWithoutSpecSection + oddSpecSection
	without := parseODDDoc(base)
	with := parseODDDoc(base + trace)
	if with.Total != without.Total || with.Completed != without.Completed || with.Title != without.Title {
		t.Errorf("con traza = %+v, sin traza = %+v: el recuento no debe cambiar", with, without)
	}
	if _, err := livespec.ParseFeatureDoc("facturacion", []byte(base+trace)); err != nil {
		t.Errorf("el documento con traza debe ser válido para la spec viva: %v", err)
	}
}
