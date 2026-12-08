package engine

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// H-30 (RF-BRA-05): `status` aplica la misma comprobación del repositorio de specs que `ensure`,
// de modo que no dice `ready` cuando `ensure` va a rechazar.
func TestStatusMultirepoRefusesASpecsRepositoryOutsideItsIntegrationBranch(t *testing.T) {
	t.Parallel()
	master, specs := newMultirepo(t, map[string][]string{"backend": {"repo-backend"}}, "repo-backend")
	sealChangeAt(t, specs, "x", "backend")
	runGit(t, specs, "switch", "-q", "-c", "feat/otro")

	result := status(t, master, "x", branch.LaneSDD)

	wantRefusal(t, result, branch.CodeSpecsRepoNotOnIntegration, branch.StatusRefused)
	for _, want := range []string{"feat/otro", "main", "repo-specs"} {
		if !strings.Contains(result.Message, want) {
			t.Errorf("el mensaje %q debe contener %q", result.Message, want)
		}
	}
	if !strings.Contains(result.Continuation, "switch main") || !strings.Contains(result.Continuation, "axiom branch status --change x") {
		t.Errorf("la continuación %q debe cambiar a main y repetir status", result.Continuation)
	}
}

// H-30: si la integración efectiva del repositorio de specs no existe en él (lo hereda de
// `git.integration_branch`), la continuación no propone `git switch` a una rama inexistente: dice
// cómo fijar la rama del repositorio de specs.
func TestEnsureMultirepoSpecsIntegrationMissingSaysHowToSetIt(t *testing.T) {
	t.Parallel()
	master, specs := newMultirepo(t, map[string][]string{"backend": {"repo-backend"}}, "repo-backend")
	writeFile(t, filepath.Join(master, "axiom.yaml"), configFor("multirepo", "repo-specs", map[string][]string{"backend": {"repo-backend"}}, "git:\n  integration_branch: develop\n"))
	sealChangeAt(t, specs, "x", "backend")

	for name, result := range map[string]branch.Result{
		"ensure": ensureWith(t, hubWorktree, EnsureRequest{CWD: master, Change: "x", Lane: branch.LaneSDD}),
		"status": status(t, master, "x", branch.LaneSDD),
	} {
		t.Run(name, func(t *testing.T) {
			wantRefusal(t, result, branch.CodeSpecsRepoNotOnIntegration, branch.StatusRefused)
			if strings.Contains(result.Continuation, "switch develop") {
				t.Errorf("la continuación %q propone cambiar a una rama que no existe", result.Continuation)
			}
			for _, want := range []string{"repositories[repo-specs].integration_branch", "Ajustes", "axiom.yaml", "integration_branch: main"} {
				if !strings.Contains(result.Continuation, want) {
					t.Errorf("la continuación %q debe contener %q", result.Continuation, want)
				}
			}
		})
	}
}
