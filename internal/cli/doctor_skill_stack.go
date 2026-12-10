package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/skills"
	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

const skillStackFixRemedy = "Keep them if the project needs them; otherwise re-run 'axiom setup --scope workspace --skills <list>' without them"

// skillStackDoctorChecks devuelve `project:skill_stack` cuando el estado del
// proyecto guarda una lista de skills explícita y axiom.yaml declara algún
// roles.*.tech: sin lista explícita el conjunto por defecto ya se filtra por stack,
// y sin tecnologías no hay stack con el que comparar (H-74, RF-SKI-09). Un estado
// ilegible no añade nada: lo informa `state:json`.
func skillStackDoctorChecks(opts doctor.Options, store state.Store) []doctor.Check {
	root := strings.TrimSpace(opts.Root)
	if root == "" || !store.IsProject() {
		return nil
	}
	installed, err := store.Read()
	if err != nil || len(installed.Skills) == 0 {
		return nil
	}
	tech := projectStackTech(loadProjectConfig(ScopeWorkspace, root))
	if len(tech) == 0 {
		return nil
	}
	selected := append([]model.SkillID(nil), installed.Skills...)
	return []doctor.Check{{ID: doctor.CheckProjectSkillStack, Scope: doctor.ScopeProject, Run: func(context.Context) doctor.Result {
		return checkSkillStack(selected, tech)
	}}}
}

// checkSkillStack compara la lista explícita con roles.*.tech. Solo informa: la
// orden explícita no se filtra y la instalación no cambia.
func checkSkillStack(selected []model.SkillID, tech []string) doctor.Result {
	unasked := skills.UnaskedStackSkills(selected, tech)
	if len(unasked) == 0 {
		return doctor.Result{Status: doctor.StatusPass, Detail: fmt.Sprintf("explicit skill list (%s) matches roles.*.tech", joinSkillIDs(selected))}
	}
	return doctor.Result{
		Status: doctor.StatusWarn,
		Detail: fmt.Sprintf("the explicit skill list installs %s, which no roles.*.tech asks for (declared: %s); the list is not filtered",
			joinSkillIDs(unasked), strings.Join(tech, ", ")),
		Remedy: doctor.NewRemedy(doctor.RemedyFixSkillSelection, skillStackFixRemedy),
	}
}

func joinSkillIDs(ids []model.SkillID) string {
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = string(id)
	}
	return strings.Join(names, ", ")
}
