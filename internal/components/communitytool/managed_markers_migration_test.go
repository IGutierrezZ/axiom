package communitytool

import (
	"testing"
)

// La huella de doctor reconoce la sección que escribe Axiom y también la del
// nombre anterior (que la siguiente sincronización sustituye).
func TestHasManagedCodeGraphSectionRecognizesAxiomAndLegacyMarkers(t *testing.T) {
	for name, tc := range map[string]struct {
		content string
		want    bool
	}{
		"axiom":  {"intro\n<!-- axiom:" + codeGraphGuidanceSectionID + " -->\nx", true},
		"legacy": {"intro\n<!-- gentle-ai:" + codeGraphGuidanceSectionID + " -->\nx", true},
		"none":   {"intro only", false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := hasManagedCodeGraphSection(tc.content); got != tc.want {
				t.Fatalf("hasManagedCodeGraphSection = %t, want %t", got, tc.want)
			}
		})
	}
}
