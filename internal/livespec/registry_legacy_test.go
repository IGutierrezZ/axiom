package livespec

import (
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
