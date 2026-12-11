package sddpublish

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// H-106: los documentos sin subir de otro cambio (y la configuración versionada) no son código ni
// documentación del cambio: son ajenos. `publish` se niega con `foreign_docs_unpublished` antes de
// confirmar nada, nombra el cambio que falta publicar y nunca propone subir la rama a mano.

// commitOtherChange confirma, sin subir, documentos del cambio y en el repositorio de specs.
func commitOtherChange(t *testing.T, specs string) string {
	t.Helper()
	writeFile(t, filepath.Join(specs, "openspec", "changes", "y", "proposal.md"), "propuesta y\n")
	writeFile(t, filepath.Join(specs, "openspec", "changes", "y", "design.md"), "diseño y\n")
	runGit(t, specs, "add", "-A")
	runGit(t, specs, "commit", "-q", "-m", "docs(sdd): publicar los documentos de y")
	return runGit(t, specs, "rev-parse", "--short=7", "HEAD")
}

func wantNoForeignPush(t *testing.T, refusal *Refusal) {
	t.Helper()
	if strings.Contains(refusal.Continuation, "push origin") {
		t.Errorf("la continuación nunca da el push de la rama, que subiría lo ajeno: %s", refusal.Continuation)
	}
}

func TestPublishRefusesForeignChangeDocsWithoutCommitting(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	foreign := commitOtherChange(t, specs)
	editDesignAt(t, specs, "diseño nuevo de x\n")
	head := runGit(t, specs, "rev-parse", "HEAD")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	result := run(t, master, Request{})

	refusal := wantRefused(t, result, CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{foreign}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], foreign)
	}
	if got, _ := refusal.Details["changes"].([]string); !slices.Equal(got, []string{"y"}) {
		t.Errorf("changes = %v, se esperaba [y]", refusal.Details["changes"])
	}
	for _, want := range []string{foreign, "y", "openspec/changes/y/design.md"} {
		if !strings.Contains(refusal.Message, want) {
			t.Errorf("el mensaje debe nombrar %q: %s", want, refusal.Message)
		}
	}
	if !strings.Contains(refusal.Continuation, "axiom sdd publish --change y") {
		t.Errorf("la continuación debe nombrar la publicación del otro cambio: %s", refusal.Continuation)
	}
	wantNoForeignPush(t, refusal)
	if result.Commit != nil || runGit(t, specs, "rev-parse", "HEAD") != head {
		t.Error("lo ajeno se comprueba antes del commit: no se confirma nada")
	}
	if got := runGit(t, specs, "status", "--porcelain", "--", "openspec/changes/x"); !strings.Contains(got, "design.md") {
		t.Errorf("los documentos de x siguen sin confirmar: %q", got)
	}
	if runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Error("no se sube nada")
	}

	// Tras publicar el otro cambio, este publica sin subir la rama a mano.
	other := publisher().Run(context.Background(), Request{CWD: master, Change: "y"})
	if other.Status != StatusPublished {
		t.Fatalf("la publicación de y = %s %+v", other.Status, other.Refusal)
	}
	wantPublished(t, run(t, master, Request{}))
	if got := runGit(t, bare, "rev-parse", "refs/heads/main"); got != runGit(t, specs, "rev-parse", "HEAD") {
		t.Errorf("el remoto tiene %s, se esperaba HEAD de specs", got)
	}
}

// commitConfig confirma, sin subir, un cambio de la configuración versionada del repositorio.
func commitConfig(t *testing.T, repo, content string) string {
	t.Helper()
	writeFile(t, filepath.Join(repo, "axiom.yaml"), content)
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "chore: configuración")
	return runGit(t, repo, "rev-parse", "--short=7", "HEAD")
}

// wantConfigWarning comprueba el aviso de H-152: nombra los commits de la configuración que han
// subido con el cambio y la orden para revisarlos.
func wantConfigWarning(t *testing.T, result Result, commits ...string) {
	t.Helper()
	if len(result.Warnings) != 1 || result.Warnings[0].Code != CodeConfigCommitsIncluded {
		t.Fatalf("warnings = %+v, se esperaba un aviso config_commits_included", result.Warnings)
	}
	warning := result.Warnings[0]
	if got, _ := warning.Details["commits"].([]string); !slices.Equal(got, commits) {
		t.Errorf("commits del aviso = %v, se esperaba %v", warning.Details["commits"], commits)
	}
	if !strings.Contains(warning.Message, "axiom.yaml") || !strings.Contains(warning.Continuation, "show --stat") || warning.Label == "" {
		t.Errorf("el aviso debe nombrar axiom.yaml y la revisión de los commits: %+v", warning)
	}
}

// H-152: sin documentos de otro cambio en la rama, este cambio es el dueño de los documentos más
// antiguos: la configuración sube con él, con un aviso en la salida, y nunca hace falta subir la rama
// a mano.
func TestPublishCarriesTheConfigCommitsWithAWarning(t *testing.T) {
	t.Parallel()
	repo, bare := newMonorepo(t)
	config := commitConfig(t, repo, monorepoConfig+"# comentario\n")
	editDesign(t, repo, "diseño nuevo\n")

	result := run(t, repo, Request{})

	wantPublished(t, result)
	wantConfigWarning(t, result, config)
	if got := runGit(t, bare, "rev-parse", "refs/heads/feat/x"); got != runGit(t, repo, "rev-parse", "HEAD") {
		t.Errorf("el remoto tiene %s, se esperaba HEAD con la configuración y los documentos", got)
	}
	if !slices.ContainsFunc(result.Push.Commits, func(sha string) bool { return strings.HasPrefix(sha, config) }) {
		t.Errorf("push.commits = %v, se esperaba el commit de la configuración %s", result.Push.Commits, config)
	}

	// Una segunda publicación sin nada nuevo no vuelve a avisar.
	again := run(t, repo, Request{})
	if again.Status != StatusUpToDate || len(again.Warnings) != 0 {
		t.Errorf("segunda publicación = %s %+v, se esperaba up_to_date sin avisos", again.Status, again.Warnings)
	}
}

// Un commit de la configuración que además toca código sigue siendo código: Axiom no sube código.
func TestPublishConfigCommitWithCodeIsCode(t *testing.T) {
	t.Parallel()
	repo, bare := newMonorepo(t)
	writeFile(t, filepath.Join(repo, "main.go"), "package main\n")
	mixed := commitConfig(t, repo, monorepoConfig+"# comentario\n")

	result := run(t, repo, Request{})

	refusal := wantRefused(t, result, CodeCodeCommitsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{mixed}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], mixed)
	}
	if paths, _ := refusal.Details["paths"].([]string); !slices.Equal(paths, []string{"main.go"}) {
		t.Errorf("paths = %v: la configuración no es código, main.go sí", refusal.Details["paths"])
	}
	if len(result.Warnings) != 0 {
		t.Errorf("con una negativa no hay aviso: %+v", result.Warnings)
	}
	if _, err := tryGit(bare, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
		t.Error("no se sube nada")
	}
}

// El caso de F6 (H-152): documentos de `y` sin subir y encima un commit de `axiom.yaml`. `x` se
// niega nombrando `y` y su continuación dice que la configuración subirá con `y`; `y`, dueño de los
// documentos más antiguos, publica los dos commits y avisa; después `x` publica sin subir `main` a mano.
func TestPublishOfTheOldestChangeCarriesTheConfigOnTop(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	foreign := commitOtherChange(t, specs)
	config := commitConfig(t, specs, "# configuración versionada del repositorio de specs\n")
	editDesignAt(t, specs, "diseño nuevo de x\n")

	refusal := wantRefused(t, run(t, master, Request{}), CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{foreign, config}) {
		t.Errorf("commits = %v, se esperaba [%s %s]", refusal.Details["commits"], foreign, config)
	}
	if !strings.Contains(refusal.Continuation, "axiom sdd publish --change y") || !strings.Contains(refusal.Continuation, "subirán, con aviso") {
		t.Errorf("la continuación debe publicar antes y y decir que la configuración sube con él: %s", refusal.Continuation)
	}
	wantNoForeignPush(t, refusal)

	other := publisher().Run(context.Background(), Request{CWD: master, Change: "y"})
	wantConfigWarning(t, other, config)
	if other.Status != StatusPublished || runGit(t, bare, "rev-parse", "refs/heads/main") != runGit(t, specs, "rev-parse", "HEAD") {
		t.Fatalf("la publicación de y = %s %+v, se esperaba que subiera sus documentos y la configuración", other.Status, other.Refusal)
	}

	result := run(t, master, Request{})
	wantPublished(t, result)
	if len(result.Warnings) != 0 {
		t.Errorf("la configuración ya subió con y: warnings = %+v", result.Warnings)
	}
}

// La publicación acotada de las marcas nunca sube la configuración: se niega como antes, y la
// continuación lleva a la publicación ordinaria, que la sube con aviso.
func TestOnlyRefusesUnpublishedConfig(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	config := commitConfig(t, specs, "# configuración versionada del repositorio de specs\n")
	writeMarks(t, specs, marksFile(t, nil, "C-01"))
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	result := run(t, master, onlyRequest())

	refusal := wantRefused(t, result, CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{config}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], config)
	}
	if !strings.Contains(refusal.Continuation, "axiom sdd publish --change x") {
		t.Errorf("la continuación debe llevar a la publicación ordinaria: %s", refusal.Continuation)
	}
	wantNoForeignPush(t, refusal)
	if result.Commit != nil || runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Error("no se confirma ni se sube nada")
	}
}

func TestOnlyRefusesForeignChangeDocs(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	foreign := commitOtherChange(t, specs)
	writeMarks(t, specs, marksFile(t, nil, "C-01"))
	head := runGit(t, specs, "rev-parse", "HEAD")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	result := run(t, master, onlyRequest())

	refusal := wantRefused(t, result, CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{foreign}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], foreign)
	}
	if !strings.Contains(refusal.Continuation, "axiom sdd publish --change y") {
		t.Errorf("la continuación debe nombrar el otro cambio: %s", refusal.Continuation)
	}
	wantNoForeignPush(t, refusal)
	if result.Commit != nil || runGit(t, specs, "rev-parse", "HEAD") != head || runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Error("no se confirma ni se sube nada")
	}
}
