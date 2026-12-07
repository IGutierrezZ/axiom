package dashboard

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

func staleList(t *testing.T, router http.Handler) []StaleWorktreeDTO {
	t.Helper()
	rr := request(router, http.MethodGet, "/api/branch/stale", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/branch/stale = %d: %s", rr.Code, rr.Body.String())
	}
	var list []StaleWorktreeDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	return list
}

// Un cambio cuya rama y worktree desaparecieron pero sigue en el registro se ofrece con la acción `done`;
// resolverlo limpia el registro sin recrear la rama, y repetirlo es un 404.
func TestStaleWorktreeWithoutBranchIsResolvedWithDone(t *testing.T) {
	ws := embeddedProject(t, hub.WorktreeModeWorktree)
	svc := NewService(ws.Master)
	worktree := worktreeChange(t, svc, ws, "x")
	runGit(t, ws.Master, "worktree", "remove", "--force", worktree)
	runGit(t, ws.Master, "branch", "-D", "feat/x")
	router := NewServer(svc).Router()

	list := staleList(t, router)
	if len(list) != 1 || list[0].Change != "x" || list[0].Lane != "sdd" || list[0].Kind != "change" || list[0].BranchExists || list[0].Action != "done" || !strings.Contains(list[0].Warning, "axiom branch done --change x") {
		t.Fatalf("GET /api/branch/stale = %+v, se esperaba x con la acción done", list)
	}

	rr := request(router, http.MethodPost, "/api/branch/stale/resolve", `{"change":"x","lane":"sdd"}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"action":"done"`) || !strings.Contains(rr.Body.String(), "Ya no existían: feat/x") {
		t.Fatalf("POST resolve = %d: %s", rr.Code, rr.Body.String())
	}
	if after := staleList(t, router); len(after) != 0 {
		t.Errorf("tras resolver no debe quedar nada obsoleto: %+v", after)
	}
	if branches := runGit(t, ws.Master, "branch", "--list", "feat/x"); branches != "" {
		t.Errorf("done no debe recrear la rama: %q", branches)
	}
	if again := request(router, http.MethodPost, "/api/branch/stale/resolve", `{"change":"x","lane":"sdd"}`); again.Code != http.StatusNotFound {
		t.Errorf("repetir la resolución = %d, se esperaba 404", again.Code)
	}
}

// Con la rama aún existente, la acción es restaurar el worktree con `ensure`.
func TestStaleWorktreeWithBranchIsRestoredWithEnsure(t *testing.T) {
	ws := embeddedProject(t, hub.WorktreeModeWorktree)
	svc := NewService(ws.Master)
	worktree := worktreeChange(t, svc, ws, "x")
	runGit(t, ws.Master, "worktree", "remove", "--force", worktree)
	router := NewServer(svc).Router()

	list := staleList(t, router)
	if len(list) != 1 || !list[0].BranchExists || list[0].Action != "ensure" {
		t.Fatalf("GET /api/branch/stale = %+v, se esperaba x con la acción ensure", list)
	}

	rr := request(router, http.MethodPost, "/api/branch/stale/resolve", `{"change":"x","lane":"sdd"}`)
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"action":"ensure"`) {
		t.Fatalf("POST resolve = %d: %s", rr.Code, rr.Body.String())
	}
	if after := staleList(t, router); len(after) != 0 {
		t.Errorf("tras restaurar no debe quedar nada obsoleto: %+v", after)
	}
}

// La resolución nunca acepta nada que no sea el cambio, el carril y la clase, y valida cada uno.
func TestStaleWorktreeResolveValidatesTheRequest(t *testing.T) {
	ws := embeddedProject(t, hub.WorktreeModeWorktree)
	router := NewServer(NewService(ws.Master)).Router()

	for name, tc := range map[string]struct {
		method, body string
		want         int
	}{
		"método":          {http.MethodGet, "", http.StatusMethodNotAllowed},
		"JSON inválido":   {http.MethodPost, "{", http.StatusBadRequest},
		"nombre inválido": {http.MethodPost, `{"change":"../x"}`, http.StatusBadRequest},
		"carril inválido": {http.MethodPost, `{"change":"x","lane":"otro"}`, http.StatusBadRequest},
		"clase inválida":  {http.MethodPost, `{"change":"x","kind":"role"}`, http.StatusBadRequest},
		"no obsoleta":     {http.MethodPost, `{"change":"x"}`, http.StatusNotFound},
	} {
		if rr := request(router, tc.method, "/api/branch/stale/resolve", tc.body); rr.Code != tc.want {
			t.Errorf("%s: %d, se esperaba %d: %s", name, rr.Code, tc.want, rr.Body.String())
		}
	}
	if rr := request(router, http.MethodPost, "/api/branch/stale", ""); rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /api/branch/stale = %d, se esperaba 405", rr.Code)
	}
}

// El resumen de `done` nombra, rama a rama y en todos los repositorios, lo eliminado, lo conservado y
// lo que ya no existía.
func TestDoneSummaryNamesRemovedKeptAndAbsentBranches(t *testing.T) {
	result := branch.Result{Repositories: []branch.RepositoryResult{
		{Name: "specs", Branches: []branch.BranchResult{{Name: "feat/x", Outcome: branch.OutcomeRemoved}}},
		{Name: "api", Branches: []branch.BranchResult{
			{Name: "feat/x", Outcome: branch.OutcomeKept},
			{Name: "feat/x-archive", Outcome: branch.OutcomeAbsent},
		}},
	}}

	got := doneSummary(result)

	for _, want := range []string{"Eliminadas con su worktree: specs:feat/x.", "Conservadas (fusión no confirmada u otro motivo): api:feat/x.", "Ya no existían: api:feat/x-archive."} {
		if !strings.Contains(got, want) {
			t.Errorf("doneSummary() = %q, falta %q", got, want)
		}
	}
	if got := doneSummary(branch.Result{}); got != "No había ramas que procesar." {
		t.Errorf("doneSummary() sin ramas = %q", got)
	}
}
