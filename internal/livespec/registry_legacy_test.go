package livespec

import (
	"errors"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// H-24: los identificadores del legado ocupan números (NextFree los salta) sin ser
// apariciones del registro.
func TestRegistryLegacyIDsOccupyNumbersWithoutBeingReferences(t *testing.T) {
	pattern, err := reqid.ParseList([]string{"RF-<DOM>-<NNN>", "RF-<n>-<NN>"})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := LoadRegistry(t.TempDir(), RegistryOptions{Pattern: pattern, Legacy: []string{"RF-TIM-001", "RF-TIM-004", "RF-5008-01", "no-es-un-id"}})
	if err != nil {
		t.Fatal(err)
	}
	for id, next := range map[string]string{"RF-TIM-002": "RF-TIM-005", "RF-5008-07": "RF-5008-02", "RF-USU-001": "RF-USU-001"} {
		series, _ := pattern.Series(id)
		if got := reg.NextFree(series); got != next {
			t.Errorf("NextFree(%s) = %q, quiero %q", series, got, next)
		}
	}
	if refs := reg.LookupIdentity("RF-TIM-001"); len(refs) != 0 {
		t.Errorf("un ID del legado no es una aparición: %+v", refs)
	}
}

// H-76: un ADDED con identificador definitivo que usa el legado aún no adoptado es una
// colisión salvo que su cuerpo tenga una línea `Origen:` (adopción, RF-RID-18).
func TestPlanIDsLegacyIDNeedsAnOriginToBeAdopted(t *testing.T) {
	legacy := []string{"REQ-31.2", "REQ-31.3"}
	plan := func(body string) error {
		in := idInput(t, reqid.Default(), nil, source("facturacion", added(block("Abono parcial (REQ-31.2)", body))))
		reg, err := LoadRegistry(t.TempDir(), RegistryOptions{Pattern: reqid.Default(), Legacy: legacy})
		if err != nil {
			t.Fatal(err)
		}
		in.Registry = reg
		_, err = PlanIDs(in)
		return err
	}

	err := plan("El sistema DEBE admitir abonos parciales.")
	var collision *CollisionError
	if !errors.As(err, &collision) || collision.ID != "REQ-31.2" || collision.NextFree != "REQ-31.4" || !collision.Legacy {
		t.Fatalf("sin `Origen:` debe colisionar con el legado: %v (%+v)", err, collision)
	}
	for _, want := range []string{"sdd.legacy_sources", "Origen:", "REQ-31.4"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el mensaje debe nombrar %q: %s", want, err)
		}
	}

	if err := plan("El sistema DEBE admitir abonos parciales.\n\nOrigen: docs/legado.md#abono-parcial (REQ-31.2)"); err != nil {
		t.Fatalf("con `Origen:` es una adopción y se admite: %v", err)
	}
	// Una línea `Origen:` dentro de una valla es un ejemplo, no una adopción.
	if err := plan("Texto.\n\n```\nOrigen: docs/legado.md#abono-parcial (REQ-31.2)\n```"); !errors.As(err, &collision) {
		t.Fatalf("un `Origen:` dentro de una valla no adopta: %v", err)
	}
}
