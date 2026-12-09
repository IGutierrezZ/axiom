package engine

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// H-59: una rama de código que ya existe (`fix/9`, publicada y traída) se adopta como la rama del
// rol con `ensure --role <rol> --branch <rama>`: un único rol en el repositorio no lleva sufijo de
// rol y la rama sale de `origin/fix/9`, no de la base. Como la instantánea del kickoff nombra otra
// rama, `ensure` avisa de que la instantánea no cambia.
func TestEnsureRoleAdoptsAnExistingCodeBranchWithTheBranchException(t *testing.T) {
	master, specs := newMultirepo(t, map[string][]string{"backend": {"repo-backend"}}, "repo-backend")
	snapshot := snapshotOf(t, master, "x", "backend")
	sealWithSnapshot(t, specs, "x", snapshot, "backend")
	backend := filepath.Join(master, "repo-backend")
	fakeRemoteRef(t, backend, "fix/9")

	result := ensureRole(t, master, "backend", func(r *EnsureRequest) { r.Exceptions = branch.Exceptions{Branch: "fix/9"} })

	wantReady(t, result)
	adopted := branchByName(t, templatedRepo(t, result, "repo-backend"), "fix/9")
	if adopted.CreatedFrom != branch.CreatedFromRemote {
		t.Errorf("createdFrom = %q, se esperaba remote", adopted.CreatedFrom)
	}
	if got := strings.TrimSpace(runGit(t, backend, "branch", "--list", "fix/*")); got == "" || strings.Contains(got, "fix/9-backend") {
		t.Fatalf("ramas fix/* = %q, se esperaba solo fix/9", got)
	}
	warned := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, "fix/9") && strings.Contains(warning, "instantánea") && strings.Contains(warning, "--branch fix/9") {
			warned = true
		}
	}
	if !warned {
		t.Errorf("avisos = %v, se esperaba uno que nombre fix/9, la instantánea y la orden a repetir", result.Warnings)
	}
}
