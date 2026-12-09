package skills

import (
	"slices"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// H-09: las skills de stack del conjunto por defecto (go-testing) solo se instalan
// cuando roles.*.tech las pide; sin tecnologías declaradas no se filtra nada.
func TestDefaultSkillsForStackFiltersStackSkillsByDeclaredTech(t *testing.T) {
	for _, tt := range []struct {
		name      string
		tech      []string
		wantGoTst bool
	}{
		{name: "sin tecnologías declaradas", tech: nil, wantGoTst: true},
		{name: "solo espacios", tech: []string{"  "}, wantGoTst: true},
		{name: "stack sin Go", tech: []string{"dotnet", "angular", "cypress"}, wantGoTst: false},
		{name: "go en minúsculas", tech: []string{"react", "go"}, wantGoTst: true},
		{name: "Go con mayúscula y espacios", tech: []string{" Go "}, wantGoTst: true},
		{name: "golang", tech: []string{"golang"}, wantGoTst: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := DefaultSkillsForStack(tt.tech)
			if slices.Contains(got, model.SkillGoTesting) != tt.wantGoTst {
				t.Fatalf("DefaultSkillsForStack(%q) contiene go-testing = %v, quiero %v", tt.tech, !tt.wantGoTst, tt.wantGoTst)
			}
			for _, id := range DefaultSkills() {
				if id != model.SkillGoTesting && !slices.Contains(got, id) {
					t.Fatalf("DefaultSkillsForStack(%q) perdió %s, que no es de stack", tt.tech, id)
				}
			}
		})
	}
}
