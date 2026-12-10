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
	declared := declaredTech(tech)
	defaults := DefaultSkills()
	if len(declared) == 0 {
		return defaults
	}
	kept := make([]model.SkillID, 0, len(defaults))
	for _, id := range defaults {
		if unasked(id, declared) {
			continue
		}
		kept = append(kept, id)
	}
	return kept
}

// UnaskedStackSkills devuelve, en su orden, las skills de stack de selected que
// ninguna de las tecnologías declaradas pide. Una lista explícita no se filtra
// (RF-SKI-08): esto solo sirve para avisar de la incoherencia (H-74). Sin
// tecnologías declaradas no se sabe el stack y no devuelve ninguna.
func UnaskedStackSkills(selected []model.SkillID, tech []string) []model.SkillID {
	declared := declaredTech(tech)
	if len(declared) == 0 {
		return nil
	}
	var out []model.SkillID
	for _, id := range selected {
		if unasked(id, declared) {
			out = append(out, id)
		}
	}
	return out
}

func declaredTech(tech []string) map[string]struct{} {
	declared := map[string]struct{}{}
	for _, item := range tech {
		if name := strings.ToLower(strings.TrimSpace(item)); name != "" {
			declared[name] = struct{}{}
		}
	}
	return declared
}

// unasked dice si id es una skill de stack que ninguna tecnología declarada pide.
func unasked(id model.SkillID, declared map[string]struct{}) bool {
	wanted, ok := stackSkills[id]
	return ok && !anyDeclared(declared, wanted)
}

func anyDeclared(declared map[string]struct{}, names []string) bool {
	for _, name := range names {
		if _, ok := declared[name]; ok {
			return true
		}
	}
	return false
}
