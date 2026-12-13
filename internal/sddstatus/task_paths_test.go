package sddstatus

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-177 (RF-CLI-16): en un multirepo las rutas de código de las tareas empiezan por el nombre del
// repositorio declarado; las de `..` y las absolutas se rechazan.

func TestNonPortableTaskPathsFindsDotDotAndAbsolutePathsOnRealCheckboxes(t *testing.T) {
	t.Parallel()
	plan := strings.Join([]string{
		"- [ ] 1.1 Editar `../repo-frontend/src/a.ts` y `repo-frontend/src/b.ts`",
		"- [ ] 1.2 Comparar con `C:/repos/maquina/repo-backend/x.go` (read-only)",
		"- [ ] 1.3 Leer `/home/ana/repo/y.go`, `~/notas/z.md` y `\\\\servidor\\share\\w.md`",
		"- [ ] 1.4 Probar `GET /api/health`, la ruta `/api/health`, `https://example.com/a/../b` y `npm --prefix ../x test`",
		"- [ ] 1.5 Otra vez `../repo-frontend/src/a.ts` y `repo-frontend\\..\\otro\\c.ts`",
		"Texto suelto con `../fuera/de/casilla.go`",
		"```markdown",
		"- [ ] 9.1 Ejemplo `../ejemplo/vallado.go`",
		"```",
		"",
	}, "\n")

	got := NonPortableTaskPaths(plan)
	want := []string{
		"../repo-frontend/src/a.ts",
		"C:/repos/maquina/repo-backend/x.go",
		"/home/ana/repo/y.go",
		"~/notas/z.md",
		`\\servidor\share\w.md`,
		`repo-frontend\..\otro\c.ts`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NonPortableTaskPaths = %q, se esperaba %q", got, want)
	}
}

// multirepoRoleChange monta el canónico con los roles backend y frontend, sus planes y el registro
// de `ensure` con un worktree de rol en cada repositorio de código.
func multirepoRoleChange(t *testing.T, tasksByRole map[string]string) (workspacetest.Workspace, string, map[string]string) {
	t.Helper()
	ws := workspacetest.Canonical(t)
	for _, repo := range []string{ws.Specs, ws.Backend, ws.Frontend} {
		switchTo(t, repo, "main")
	}
	changeRoot := seedMultiRoleChange(t, ws.Specs, branchChange, kickoff.ExecutionContinuous, tasksByRole, "backend", "frontend")
	worktrees := map[string]string{"backend": linkedWorktreeDir(t), "frontend": linkedWorktreeDir(t)}
	saveRegistry(t, ws.Specs, branch.ModeWorktree,
		registeredRepo(t, ws.Specs, branch.RepoSpecsInPlace),
		registeredRepo(t, ws.Backend, branch.RepoCode, branch.RecordBranch{Name: "feat/x-backend", Kind: branch.KindRole, RoleID: "backend", Worktree: worktrees["backend"]}),
		registeredRepo(t, ws.Frontend, branch.RepoCode, branch.RecordBranch{Name: "feat/x-frontend", Kind: branch.KindRole, RoleID: "frontend", Worktree: worktrees["frontend"]}),
	)
	return ws, changeRoot, worktrees
}

// Escenario «La ruta con el nombre del repositorio cae en el worktree del rol».
func TestRepositoryPrefixedTaskPathsResolveToTheRoleWorktree(t *testing.T) {
	t.Parallel()
	ws, changeRoot, worktrees := multirepoRoleChange(t, map[string]string{
		"backend":  "- [ ] 1.1 Editar `repo-backend/src/servicio.go`\n",
		"frontend": "- [ ] 1.1 Editar `repo-frontend/src/vista.ts` y `repo-frontend/src/nueva/pantalla.ts`\n",
	})

	status := resolveFrom(t, ws.Specs, branchChange)
	for _, unwanted := range []string{"blocked(edit_authority_missing)", taskPathNotPortablePrefix} {
		if containsReason(status.BlockedReasons, unwanted) {
			t.Errorf("las rutas con el nombre del repositorio no deben bloquear: %v", status.BlockedReasons)
		}
	}
	if status.ApplyState != ApplyReady || status.Consent != nil {
		t.Errorf("applyState = %q consent = %+v, se esperaba ready sin sobre de consentimiento", status.ApplyState, status.Consent)
	}

	bctx := resolveBranchContext(branchQuery{workspaceRoot: ws.Specs, changeRoot: changeRoot, change: branchChange,
		plans: []planText{{name: "tasks.backend.md"}, {name: "tasks.frontend.md"}}})
	for _, plan := range bctx.plans {
		role := strings.TrimSuffix(strings.TrimPrefix(plan.name, "tasks."), ".md")
		from := filepath.Join(ws.Specs, "repo-"+role, "src", "a.go")
		if got, want := plan.rebaseThen(bctx.rebase)(from), filepath.Join(worktrees[role], "src", "a.go"); got != want {
			t.Errorf("%s: rebase(%s) = %s, se esperaba %s", plan.name, from, got, want)
		}
		if want := []string{"repo-backend", "repo-frontend", "repo-specs"}; !reflect.DeepEqual(plan.repositories, want) {
			t.Errorf("%s: repositories = %v, se esperaba %v", plan.name, plan.repositories, want)
		}
		if other := filepath.Join(ws.Specs, "docs", "notas.md"); plan.rebaseThen(bctx.rebase)(other) != other {
			t.Errorf("%s: una ruta del repositorio de specs que no nombra un repositorio no se mueve", plan.name)
		}
	}
}

// Escenario «Una ruta con `..` o absoluta se rechaza»: también marcada (read-only), sin sobre de
// consentimiento, y el motivo nombra el fichero, las rutas y los repositorios declarados.
func TestDotDotAndAbsoluteTaskPathsBlockApplyInAMultirepo(t *testing.T) {
	t.Parallel()
	abs := filepath.ToSlash(filepath.Join(t.TempDir(), "repo-backend", "src", "x.go"))
	ws, _, _ := multirepoRoleChange(t, map[string]string{
		"backend":  "- [ ] 1.1 Comparar con `" + abs + "` (read-only)\n",
		"frontend": "- [ ] 1.1 Editar `../repo-frontend/src/vista.ts`\n",
	})

	status := resolveFrom(t, ws.Specs, branchChange)
	if status.ApplyState != ApplyBlocked || status.Consent != nil {
		t.Fatalf("applyState = %q consent = %+v, se esperaba blocked sin sobre de consentimiento", status.ApplyState, status.Consent)
	}
	wantContains(t, "blockedReasons", status.BlockedReasons, taskPathNotPortablePrefix,
		"tasks.backend.md, tasks.frontend.md", "`"+abs+"`", "`../repo-frontend/src/vista.ts`", `"repo-frontend"`, "`repo-backend/src/...`")
	if containsReason(status.BlockedReasons, "blocked(edit_authority_missing)") {
		t.Errorf("una ruta no portable no se ofrece a concesión: %v", status.BlockedReasons)
	}
}

// Sin el aviso R30: una ruta con el nombre del repositorio ya no pide `../<repo>/...` ni una ruta
// absoluta.
func TestRepositoryPrefixedTaskPathsNoLongerAskForDotDot(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Canonical(t)
	seedReadyChange(t, ws.Specs, "inc-demo", "- [ ] 1.1 Modificar `repo-backend/src/servicio.go` y `repo-frontend/app/vista.ts`\n")
	status := resolveWithInstructions(t, ws.Master, "inc-demo")
	for _, unwanted := range []string{"tasks.md cita", "../<repo>/...", taskPathNotPortablePrefix} {
		wantNotContains(t, "notes", status.Notes, unwanted)
		wantNotContains(t, "blockedReasons", status.BlockedReasons, unwanted)
	}
}

// En monorepo-embedded nada cambia: `..` sigue siendo un destino que la autoridad de edición pesa.
func TestDotDotTaskPathsKeepTheirMeaningInAMonorepo(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Embedded(t, ".")
	seedReadyChange(t, ws.Master, "demo", "- [ ] 1.1 Editar `../otro/a.go`\n")
	status := resolveFrom(t, ws.Master, "demo")
	if containsReason(status.BlockedReasons, taskPathNotPortablePrefix) {
		t.Errorf("en un monorepo no se rechazan las rutas con ..: %v", status.BlockedReasons)
	}
	if !containsReason(status.BlockedReasons, "blocked(edit_authority_missing)") {
		t.Errorf("la ruta fuera del repositorio sigue exigiendo autoridad: %v", status.BlockedReasons)
	}
}

// RF-CLI-05 con la forma nueva: la guarda de ramas consulta el repositorio que nombra la ruta.
func TestTouchedCodeRepositoriesFollowTheRepositoryPrefix(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Canonical(t)
	switchTo(t, ws.Specs, "main")
	switchTo(t, ws.Backend, "main")
	changeRoot := seedReadyChange(t, ws.Specs, branchChange, "- [ ] 1.1 Editar `repo-backend/src/a.go`\n")
	if roots, want := touchedFrom(branchQuery{workspaceRoot: ws.Specs, changeRoot: changeRoot, change: branchChange,
		plans: []planText{{name: "tasks.md", text: "- [ ] 1.1 Editar `repo-backend/src/a.go`\n"}}}), []string{ws.Backend}; !reflect.DeepEqual(roots, want) {
		t.Errorf("touchedCodeRepositories = %v, se esperaba %v", roots, want)
	}
}

// touchedFrom son los repositorios de código que consulta la guarda de ramas, con los planes y la
// reubicación que resolveBranchContext le pasa.
func touchedFrom(q branchQuery) []string {
	facts := resolveRegisteredFacts(q)
	return touchedCodeRepositories(q, facts.plans, facts.rebase)
}

// codeWorktree monta con ficheros un worktree enlazado del repositorio repo en la rama branchName, con
// su `.git` apuntando a `<repo>/.git/worktrees/<name>`, el `commondir` y el `HEAD`. Devuelve su raíz.
func codeWorktree(t *testing.T, repo, name, branchName string) string {
	t.Helper()
	dir := realPath(t, t.TempDir())
	gitDir := filepath.Join(repo, ".git", "worktrees", name)
	write(t, filepath.Join(dir, ".git"), "gitdir: "+gitDir+"\n")
	write(t, filepath.Join(gitDir, "commondir"), "../..\n")
	write(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/"+branchName+"\n")
	write(t, filepath.Join(dir, "src", "a.go"), "package src\n")
	return dir
}

// H-196 (RF-CLI-05 y RF-CLI-16): con el worktree del rol dueño del plan registrado, la guarda de ramas
// consulta ese worktree y no el checkout principal del repositorio.
func TestTouchedCodeRepositoriesFollowTheRoleWorktree(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Canonical(t)
	for _, repo := range []string{ws.Specs, ws.Backend} {
		switchTo(t, repo, "main")
	}
	plan := "- [ ] 1.1 Editar `repo-backend/src/a.go`\n"
	changeRoot := seedMultiRoleChange(t, ws.Specs, branchChange, kickoff.ExecutionCheckpointed, map[string]string{"backend": plan}, "backend")
	worktree := codeWorktree(t, ws.Backend, "x-backend", "feat/x-backend")
	saveRegistry(t, ws.Specs, branch.ModeWorktree,
		registeredRepo(t, ws.Specs, branch.RepoSpecsInPlace),
		registeredRepo(t, ws.Backend, branch.RepoCode, branch.RecordBranch{Name: "feat/x-backend", Kind: branch.KindRole, RoleID: "backend", Worktree: worktree}),
	)
	roots := touchedFrom(branchQuery{workspaceRoot: ws.Specs, changeRoot: changeRoot, change: branchChange,
		plans: []planText{{name: "tasks.backend.md", text: plan}}})
	if want := []string{worktree}; !reflect.DeepEqual(roots, want) {
		t.Errorf("touchedCodeRepositories = %v, se esperaba el worktree del rol %v", roots, want)
	}
}

// H-196: multirepo con el worktree del cambio registrado en `repo-backend` y su checkout principal en
// main. Con el worktree en la rama del cambio, apply no queda en wrong_branch; con el worktree en otra
// rama, sí.
func TestBranchGuardConsultsTheRegisteredWorktreeOfACodeRepository(t *testing.T) {
	useBranchGuard(t)
	ws := workspacetest.Canonical(t)
	switchTo(t, ws.Specs, "main")
	switchTo(t, ws.Backend, "main")
	seedReadyChange(t, ws.Specs, branchChange, "- [ ] 1.1 Editar `repo-backend/src/a.go`\n")
	worktree := codeWorktree(t, ws.Backend, "x", "feat/x")
	saveRegistry(t, ws.Specs, branch.ModeWorktree,
		registeredRepo(t, ws.Specs, branch.RepoSpecsInPlace),
		registeredRepo(t, ws.Backend, branch.RepoCode, changeBranch("feat/x", worktree)),
	)

	status := resolveFrom(t, ws.Specs, branchChange)
	wantNotWrongBranch(t, status)
	if status.ApplyState != ApplyReady {
		t.Errorf("applyState = %q (motivos %v), se esperaba ready con el worktree en la rama del cambio", status.ApplyState, status.BlockedReasons)
	}

	write(t, filepath.Join(ws.Backend, ".git", "worktrees", "x", "HEAD"), "ref: refs/heads/otra\n")
	wantWrongBranchStatus(t, resolveFrom(t, ws.Specs, branchChange), filepath.Base(worktree), "otra", "feat/x", "axiom branch ensure --cwd ")
}
