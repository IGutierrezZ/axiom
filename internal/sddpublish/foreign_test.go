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

func TestPublishRefusesUnpublishedConfigAsForeign(t *testing.T) {
	t.Parallel()
	repo, bare := newMonorepo(t)
	writeFile(t, filepath.Join(repo, "axiom.yaml"), monorepoConfig+"# comentario\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "chore: configuración")
	config := runGit(t, repo, "rev-parse", "--short=7", "HEAD")
	editDesign(t, repo, "diseño nuevo\n")

	result := run(t, repo, Request{})

	refusal := wantRefused(t, result, CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{config}) {
		t.Errorf("commits = %v, se esperaba [%s]", refusal.Details["commits"], config)
	}
	if got, _ := refusal.Details["changes"].([]string); len(got) != 0 {
		t.Errorf("la configuración no es de ningún cambio: changes = %v", got)
	}
	if !strings.Contains(refusal.Message, "axiom.yaml") || !strings.Contains(refusal.Continuation, "log") {
		t.Errorf("debe nombrar axiom.yaml y la revisión de los commits: %s / %s", refusal.Message, refusal.Continuation)
	}
	wantNoForeignPush(t, refusal)
	if result.Commit != nil {
		t.Error("no se confirma nada")
	}
	if _, err := tryGit(bare, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
		t.Error("no se sube nada")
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
