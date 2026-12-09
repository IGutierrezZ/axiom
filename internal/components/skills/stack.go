package skills

import (
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// stackSkills son las skills del conjunto por defecto que solo sirven a un stack,
// con las tecnologías de `roles.*.tech` que las piden (sin distinguir mayúsculas).
var stackSkills = map[model.SkillID][]string{
	model.SkillGoTesting: {"go", "golang"},
}

// DefaultSkillsForStack es DefaultSkills sin las skills de stack que ninguna de
// las tecnologías declaradas pide (H-09, RF-SKI-08). Sin tecnologías declaradas no se sabe
// el stack y devuelve el conjunto por defecto completo.
func DefaultSkillsForStack(tech []string) []model.SkillID {
	declared := map[string]struct{}{}
	for _, item := range tech {
		if name := strings.ToLower(strings.TrimSpace(item)); name != "" {
			declared[name] = struct{}{}
		}
	}
	defaults := DefaultSkills()
	if len(declared) == 0 {
		return defaults
	}
	kept := make([]model.SkillID, 0, len(defaults))
	for _, id := range defaults {
		if wanted, ok := stackSkills[id]; ok && !anyDeclared(declared, wanted) {
			continue
		}
		kept = append(kept, id)
	}
	return kept
}

func anyDeclared(declared map[string]struct{}, names []string) bool {
	for _, name := range names {
		if _, ok := declared[name]; ok {
			return true
		}
	}
	return false
}
