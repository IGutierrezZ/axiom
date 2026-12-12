package sddpublish

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// H-164: dos cambios con commits de documentos sin subir mezclados en la misma rama se negaban el
// uno al otro con `foreign_docs_unpublished`. Con `--include-change` (Request.IncludeChanges) la
// persona los publica juntos; sin la bandera nunca se publica trabajo ajeno.

// commitChangeDocs confirma, sin subir, un documento del cambio name en el repositorio de specs.
func commitChangeDocs(t *testing.T, specs, name, content string) string {
	t.Helper()
	writeFile(t, filepath.Join(specs, "openspec", "changes", name, "design.md"), content)
	runGit(t, specs, "add", "-A")
	runGit(t, specs, "commit", "-q", "-m", "docs(sdd): documentos de "+name)
	return runGit(t, specs, "rev-parse", "--short=7", "HEAD")
}

func TestPublishIncludeChangeUnblocksTwoMixedChanges(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	other := commitOtherChange(t, specs)
	own := commitChangeDocs(t, specs, "x", "diseño nuevo de x\n")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	// Sin la bandera, cada cambio niega al otro: es el bloqueo mutuo.
	refusal := wantRefused(t, run(t, master, Request{}), CodeForeignDocsUnpublished)
	want := "axiom sdd publish --change x --include-change y"
	if !strings.Contains(refusal.Continuation, want) || refusal.Details["includeInvocation"] != want {
		t.Errorf("la negativa debe proponer repetir con la bandera (%q): %s %v", want, refusal.Continuation, refusal.Details["includeInvocation"])
	}
	wantNoForeignPush(t, refusal)
	reverse := publisher().Run(context.Background(), Request{CWD: master, Change: "y"})
	if reverse.Status != StatusRefused || reverse.Refusal.Code != CodeForeignDocsUnpublished || !strings.Contains(reverse.Refusal.Continuation, "--change y --include-change x") {
		t.Fatalf("y también se niega por x y propone la bandera: %s %+v", reverse.Status, reverse.Refusal)
	}
	if runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Fatal("sin la bandera no se sube nada")
	}

	// Con la bandera, los dos suben juntos y la salida los lista.
	result := run(t, master, Request{IncludeChanges: []string{"y"}})
	wantPublished(t, result)
	if got := runGit(t, bare, "rev-parse", "refs/heads/main"); got != runGit(t, specs, "rev-parse", "HEAD") {
		t.Errorf("el remoto tiene %s, se esperaba HEAD con los dos cambios", got)
	}
	for _, sha := range []string{other, own} {
		if !slices.ContainsFunc(result.Push.Commits, func(pushed string) bool { return strings.HasPrefix(pushed, sha) }) {
			t.Errorf("push.commits = %v, se esperaba %s", result.Push.Commits, sha)
		}
	}
	if !reflect.DeepEqual(result.IncludedChanges, []IncludedChange{{Change: "y", Commits: []string{other}}}) {
		t.Errorf("includedChanges = %+v, se esperaba y con %s", result.IncludedChanges, other)
	}
	if result.Commit != nil || len(result.Warnings) != 0 {
		t.Errorf("sin documentos sucios no hay commit ni avisos: commit=%+v warnings=%+v", result.Commit, result.Warnings)
	}
}

func TestPublishIncludeChangeStillRefusesAChangeItDoesNotName(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	commitOtherChange(t, specs)
	third := commitChangeDocs(t, specs, "z", "diseño de z\n")
	editDesignAt(t, specs, "diseño nuevo de x\n")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	refusal := wantRefused(t, run(t, master, Request{IncludeChanges: []string{"y"}, Branch: "main"}), CodeForeignDocsUnpublished)
	if got, _ := refusal.Details["changes"].([]string); !slices.Equal(got, []string{"z"}) {
		t.Errorf("changes = %v, solo z sigue siendo ajeno", refusal.Details["changes"])
	}
	if got, _ := refusal.Details["commits"].([]string); !slices.Equal(got, []string{third}) {
		t.Errorf("commits = %v, se esperaba solo el de z (%s)", refusal.Details["commits"], third)
	}
	if want := "axiom sdd publish --change x --branch main --include-change y --include-change z"; !strings.Contains(refusal.Continuation, want) {
		t.Errorf("la continuación repite la orden con la rama y los dos cambios (%q): %s", want, refusal.Continuation)
	}
	if strings.Contains(refusal.Message, "openspec/changes/y/") {
		t.Errorf("el cambio incluido no es ajeno: %s", refusal.Message)
	}
	wantNoForeignPush(t, refusal)
	if runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Error("no se sube nada")
	}
}

// Un commit del cambio incluido que también toca código sigue siendo código: Axiom no lo sube.
func TestPublishIncludedChangeWithCodeIsStillCode(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	writeFile(t, filepath.Join(specs, "openspec", "changes", "y", "design.md"), "diseño y\n")
	writeFile(t, filepath.Join(specs, "src", "a.go"), "package a\n")
	runGit(t, specs, "add", "-A")
	runGit(t, specs, "commit", "-q", "-m", "mezcla")
	before := runGit(t, bare, "rev-parse", "refs/heads/main")

	refusal := wantRefused(t, run(t, master, Request{IncludeChanges: []string{"y"}}), CodeCodeCommitsUnpublished)
	if got, _ := refusal.Details["paths"].([]string); !slices.Equal(got, []string{"src/a.go"}) {
		t.Errorf("paths = %v, se esperaba solo el código", refusal.Details["paths"])
	}
	if runGit(t, bare, "rev-parse", "refs/heads/main") != before {
		t.Error("no se sube nada")
	}
}

func TestPublishIncludeChangeRejectsAnInvalidRequest(t *testing.T) {
	master, specs, _ := newMultirepoSpecs(t)
	head := runGit(t, specs, "rev-parse", "HEAD")
	for name, request := range map[string]Request{
		"el propio cambio":       {IncludeChanges: []string{"x"}},
		"una ruta":               {IncludeChanges: []string{"a/b"}},
		"vacío":                  {IncludeChanges: []string{""}},
		"la publicación acotada": {IncludeChanges: []string{"y"}, Only: []string{"pruebas-estado.yaml"}},
	} {
		t.Run(name, func(t *testing.T) {
			wantRefused(t, run(t, master, request), CodeIncludeChangeRejected)
		})
	}
	if runGit(t, specs, "rev-parse", "HEAD") != head {
		t.Error("una petición inválida no confirma nada")
	}
}
