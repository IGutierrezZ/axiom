package branch

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// H-20: el rol reservado `spec-only` no toca ningún repositorio de código. Un cambio de adopción
// en multirepo sellado con él solo planifica el repositorio de specs (in situ, sin ramas) y no
// avisa de rol sin repositorios.
func TestPlanSpecOnlyTouchesNoCodeRepository(t *testing.T) {
	in := embeddedInput("adopcion", "spec-only")
	in.Topology = workspace.TopologyMultirepo
	in.CodeRepos = []RepoFacts{codeFacts("repo-backend", "backend"), codeFacts("repo-frontend", "frontend"), codeFacts("repo-qa", "qa")}
	plan := mustPlan(t, in)

	wantNames(t, "repositorios", repositoryNames(plan), "axiom")
	if got := plan.Repositories[0]; len(got.Branches) != 0 || got.Role != RepoSpecsInPlace {
		t.Errorf("repositorio de specs = %+v, se esperaba in situ y sin ramas", got)
	}
	if len(plan.Warnings) != 0 {
		t.Errorf("avisos = %v, se esperaba ninguno", plan.Warnings)
	}
}
