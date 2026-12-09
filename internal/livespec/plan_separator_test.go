package livespec

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// RF-ARC-12: el separador `---` que cierra un requisito en la canónica no forma parte del
// requisito. Tras integrar un MODIFIED (que conserva el separador), una segunda integración
// lo clasifica `already`, y un ADDED ya presente seguido de un separador tampoco diverge.
func TestClassifyInIgnoresTheSeparatorThatClosesARequirement(t *testing.T) {
	canon := "# Pagos\n\n## Requirements\n\n" +
		"### Requirement: Cobro (REQ-30.1)\n\nCuerpo viejo.\n\n---\n\n" +
		"### Requirement: Reembolso (REQ-30.2)\n\nOtro cuerpo.\n"
	pattern := reqid.Default()
	cd := func(delta string) CapabilityDelta {
		return CapabilityDelta{Name: "pagos", Delta: openspecdoc.ParseDelta(delta), Text: delta}
	}

	modified := "## MODIFIED Requirements\n\n### Requirement: Cobro (REQ-30.1)\n\nCuerpo nuevo.\n"
	composed, err := openspecdoc.Compose(canon, modified, openspecdoc.ComposeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	item, err := classifyIn(cd(modified), "p", true, composed, pattern)
	if err != nil {
		t.Fatal(err)
	}
	if len(item.pending.Modified) != 0 {
		t.Errorf("el MODIFIED ya integrado sigue pendiente; canónica:\n%s", composed)
	}

	added := "## ADDED Requirements\n\n### Requirement: Cobro (REQ-30.1)\n\nCuerpo viejo.\n"
	item, err = classifyIn(cd(added), "p", true, canon, pattern)
	if err != nil {
		t.Fatalf("un ADDED presente con el mismo cuerpo y un separador detrás diverge: %v", err)
	}
	if len(item.pending.Added) != 0 {
		t.Errorf("ADDED pendiente = %v", item.pending.Added)
	}
}
