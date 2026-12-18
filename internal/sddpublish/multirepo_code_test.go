package sddpublish

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-40: en un multirepo, el código de un rol vive en su repositorio y en su rama. `publish` sube los
// documentos del repositorio de specs, que dan por hechas las tareas del rol, así que debe negarse
// mientras esa rama tenga commits sin subir, igual que en el monorepo.

// withBackendCommit prepara el repositorio del rol backend con `origin` y un commit de código en la
// rama que el plan le da al cambio, sin subir. Devuelve el repositorio, su remoto, la rama y el SHA corto.
func withBackendCommit(t *testing.T, master string) (backend, bare, name, short string) {
	t.Helper()
	backend = filepath.Join(master, "repo-backend")
	bare = newBare(t)
	runGit(t, backend, "remote", "add", "origin", filepath.ToSlash(bare))
	runGit(t, backend, "push", "-q", "origin", "main")
	status := engine.Default().Status(context.Background(), master, "x", branch.LaneSDD)
	for _, repo := range status.Repositories {
		if repo.Name == "repo-backend" && len(repo.Branches) > 0 {
			name = repo.Branches[0].Name
		}
	}
	if name == "" {
		t.Fatalf("el plan no da rama al cambio en repo-backend: %+v", status)
	}
	runGit(t, backend, "switch", "-q", "-c", name)
	writeFile(t, filepath.Join(backend, "api.go"), "package api\n")
	runGit(t, backend, "add", "-A")
	runGit(t, backend, "commit", "-q", "-m", "feat: api")
	short = runGit(t, backend, "rev-parse", "--short=7", "HEAD")
	runGit(t, backend, "switch", "-q", "main")
	return backend, bare, name, short
}

func TestPublishMultirepoRefusesWhileRoleCodeIsUnpublished(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	sealBackend(t, specs)
	backend, backendBare, name, short := withBackendCommit(t, master)
	editDesignAt(t, specs, "diseño con tareas del rol hechas\n")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	result := run(t, master, Request{})

	refusal := wantRefused(t, result, CodeCodeCommitsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{short}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], short)
	}
	for _, want := range []string{"repo-backend", name, short} {
		if !strings.Contains(refusal.Message, want) {
			t.Errorf("el mensaje debe nombrar %q: %s", want, refusal.Message)
		}
	}
	if !strings.Contains(refusal.Continuation, "push origin "+name+":"+name) {
		t.Errorf("la continuación debe dar el push de la rama del rol: %s", refusal.Continuation)
	}
	if result.Commit == nil {
		t.Errorf("el commit de los documentos se conserva y se informa")
	}
	if runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Errorf("el repositorio de specs no debe recibir nada")
	}

	// Con la rama del rol subida, la publicación sigue.
	runGit(t, backend, "push", "-q", "origin", name)
	if runGit(t, backendBare, "rev-parse", "--short=7", "refs/heads/"+name) != short {
		t.Fatalf("la rama del rol no llegó a su remoto")
	}
	again := run(t, master, Request{})
	wantPublished(t, again)
	// H-40: lo que el push acaba de subir no se lista como «sin subir»; va en push.commits.
	if len(again.UnpublishedCommits) != 0 || len(again.Push.Commits) != 1 || again.Push.Commits[0] != result.Commit.SHA {
		t.Errorf("unpublishedCommits = %v, push.commits = %v; se esperaba vacío y [%s]", again.UnpublishedCommits, again.Push.Commits, result.Commit.SHA)
	}
}

// La rama del rol que aún no existe no tiene código que mirar.
func TestPublishMultirepoRefusalAttributesPathsToEachRepository(t *testing.T) {
	const feature = "inc/x"
	var pending []codeBranchUnpublished
	var paths []string
	for _, repo := range []struct{ name, file string }{{"repo-app", "app.go"}, {"repo-qa", "checks.go"}} {
		root := newRepo(t)
		runGit(t, root, "switch", "-q", "-c", feature)
		writeFile(t, filepath.Join(root, repo.file), "package example\n")
		runGit(t, root, "add", "--", repo.file)
		runGit(t, root, "commit", "-q", "-m", "feat: ejemplo")
		pending = append(pending, codeBranchUnpublished{
			branch:  branch.PublicationCodeBranch{GitRoot: root, Repository: repo.name, Branch: feature},
			commits: []string{runGit(t, root, "rev-parse", "HEAD")},
		})
		paths = append(paths, repo.name+"/"+repo.file)
	}

	got, err := publisher().roleCodeRefusal(context.Background(), pending, false, docsVoice)
	if err != nil || got == nil || got.Code != CodeCodeCommitsUnpublished {
		t.Fatalf("negativa = %+v, error = %v", got, err)
	}
	groups := strings.Split(got.Message, "; ")
	if len(groups) < 2 {
		t.Fatalf("el mensaje no separa las ramas: %s", got.Message)
	}
	for i, entry := range pending {
		want := "la rama " + feature + " de " + entry.branch.Repository
		if !strings.HasPrefix(groups[i], want) || !strings.HasSuffix(groups[i], "que tocan "+paths[i]) {
			t.Errorf("grupo %d no atribuye la ruta a su repositorio: %q", i, groups[i])
		}
	}
	if gotPaths, ok := got.Details["paths"].([]string); !ok || !slices.Equal(gotPaths, paths) {
		t.Errorf("rutas estructuradas = %v; se esperaban %v", gotPaths, paths)
	}
}

func TestPublishMultirepoIgnoresAbsentRoleBranches(t *testing.T) {
	master, specs, _ := newMultirepoSpecs(t)
	sealBackend(t, specs)
	editDesignAt(t, specs, "diseño revisado\n")
	wantPublished(t, run(t, master, Request{}))
}

// sealBackend sella el cambio con el rol backend en el repositorio de specs y lo sube, para que el
// plan dé una rama al cambio en repo-backend.
func sealBackend(t *testing.T, specs string) {
	t.Helper()
	changeRoot := filepath.Join(specs, "openspec", "changes", "x")
	_, ok, err := kickoff.Seal(changeRoot, kickoff.Kickoff{
		Schema:   kickoff.KickoffSchemaV1,
		Change:   "x",
		SealedBy: "prueba",
		Config: kickoff.FlowConfig{FlowMode: kickoff.FlowSDD, ExecutionStyle: kickoff.ExecutionCheckpointed, ExecutionStyleSource: "explicit", HandoffPolicy: kickoff.HandoffNone,
			Roles: []kickoff.KickoffRole{{Role: "backend", GatePolicy: "blocking", TasksFile: "tasks.backend.md", VerifyFile: "verify-report.backend.md"}}},
		Lifecycle: kickoff.Lifecycle{DeploymentTarget: "local", PostArchivePolicy: "bug_only"},
	})
	if err != nil || !ok {
		t.Fatalf("sellar el kickoff: %v (sellado: %v)", err, ok)
	}
	runGit(t, specs, "add", "-A")
	runGit(t, specs, "commit", "-q", "-m", "docs: kickoff")
	runGit(t, specs, "push", "-q", "origin", "main")
}

// RF-PUB-11 con H-40: el estado del status ve los mismos commits del rol con los que `publish` se niega.
func TestPublicationStateSeesTheRoleCodePublishRefuses(t *testing.T) {
	master, specs, _ := newMultirepoSpecs(t)
	sealBackend(t, specs)
	_, _, _, short := withBackendCommit(t, master)

	state := publicationStateOf(t, master)
	refusal := wantRefused(t, run(t, master, Request{}), CodeCodeCommitsUnpublished)
	if len(state.CodeBranches) != 1 || !slices.Equal(state.CodeBranches[0].Commits, []string{short}) {
		t.Fatalf("CodeBranches = %+v, se esperaba [%s]", state.CodeBranches, short)
	}
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, state.CodeBranches[0].Commits) {
		t.Errorf("publish nombra %v y el estado %v", refusal.Details["commits"], state.CodeBranches[0].Commits)
	}
}

// H-67: la publicación acotada de las marcas no da por hecho el código del rol, así que no se niega
// por él; pero avisa, sin bloquear, del código del rol sin subir.
func TestOnlyWarnsAboutRoleCodeWithoutBlocking(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	sealBackend(t, specs)
	_, _, name, short := withBackendCommit(t, master)
	writeMarks(t, specs, marksFile(t, nil, "P-01"))

	result := run(t, master, onlyRequest())

	wantPublished(t, result)
	if got := runGit(t, bare, "rev-parse", "refs/heads/main"); got != runGit(t, specs, "rev-parse", "HEAD") {
		t.Errorf("las marcas se suben igual: el remoto tiene %s", got)
	}
	if len(result.Warnings) != 1 {
		t.Fatalf("se esperaba un aviso, hay %+v", result.Warnings)
	}
	warning := result.Warnings[0]
	if warning.Code != CodeCodeCommitsUnpublished || warning.Label == "" || warning.Continuation == "" {
		t.Errorf("aviso = %+v", warning)
	}
	for _, want := range []string{"repo-backend", name, short, "marcas"} {
		if !strings.Contains(warning.Message, want) {
			t.Errorf("el aviso debe nombrar %q: %s", want, warning.Message)
		}
	}
	if strings.Contains(warning.Message, "dan por hecho") {
		t.Errorf("las marcas no dan por hecho el código del rol: %s", warning.Message)
	}
	if !strings.Contains(warning.Continuation, "push origin "+name+":"+name) {
		t.Errorf("la continuación debe dar el push de la rama del rol: %s", warning.Continuation)
	}
}

// El camino ordinario no lleva avisos: con código del rol sin subir se niega (H-40).
func TestPublishCarriesNoWarnings(t *testing.T) {
	master, specs, _ := newMultirepoSpecs(t)
	sealBackend(t, specs)
	withBackendCommit(t, master)
	editDesignAt(t, specs, "diseño\n")
	result := run(t, master, Request{})
	wantRefused(t, result, CodeCodeCommitsUnpublished)
	if len(result.Warnings) != 0 {
		t.Errorf("warnings = %+v", result.Warnings)
	}
}
