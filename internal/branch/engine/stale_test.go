package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// Un cambio ya fusionado cuya rama y worktree desaparecieron pero sigue en el registro: `done` lo trata
// como rama ausente y borra la entrada, que es lo que el aviso recomienda (a diferencia de `ensure`, que
// recrearía la rama).
func TestDoneCleansTheRegistryOfAStaleChangeWhoseBranchIsGone(t *testing.T) {
	repo := embeddedCoreProject(t)
	wantReady(t, ensureWith(t, hubWorktree, EnsureRequest{CWD: repo, Change: "x"}))
	worktree := plannedWorktree(t, repo, "x", filepath.Base(repo))
	runGit(t, repo, "worktree", "remove", "--force", worktree)
	runGit(t, repo, "branch", "-D", "feat/x")
	if _, err := os.Stat(worktree); !os.IsNotExist(err) {
		t.Fatalf("el worktree debía haber desaparecido: %v", err)
	}

	loc := locationOf(t, repo)
	stale := Default().StaleWorktrees(t.Context(), loc)
	if len(stale) != 1 || stale[0].Change != "x" || stale[0].BranchExists || stale[0].Action() != StaleActionDone {
		t.Fatalf("StaleWorktrees() = %+v, se esperaba una entrada de x con la acción done", stale)
	}

	result := doneOf(t, doneRequest(repo))

	wantReady(t, result)
	wantOutcome(t, branchByName(t, onlyRepository(t, result), "feat/x"), branch.OutcomeAbsent, "", "")
	wantNoRegistryFile(t, repo, "x")
	if again := Default().StaleWorktrees(t.Context(), loc); len(again) != 0 {
		t.Errorf("tras `done` no debe quedar nada obsoleto: %+v", again)
	}
}
