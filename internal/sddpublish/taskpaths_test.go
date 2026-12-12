package sddpublish

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// H-177 (prov:CLI:1), escenario «La publicación no sube rutas no portables»: en un multirepo, unas
// tareas con `..` o una ruta absoluta se niegan antes de confirmar nada; con el nombre del
// repositorio se publican.

func TestPublishMultirepoRefusesNonPortableTaskPaths(t *testing.T) {
	master, specs, bare := newMultirepoSpecs(t)
	abs := filepath.ToSlash(filepath.Join(master, "repo-backend", "src", "a.go"))
	change := filepath.Join(specs, "openspec", "changes", "x")
	writeFile(t, filepath.Join(change, "tasks.md"), "- [ ] 1.1 Editar `../repo-backend/src/a.go`\n")
	writeFile(t, filepath.Join(change, "tasks.backend.md"), "- [ ] 1.1 Comparar con `"+abs+"` (read-only)\n")
	head := runGit(t, specs, "rev-parse", "HEAD")
	seen := observe(t)

	result := run(t, master, Request{})

	refusal := wantRefused(t, result, CodeTaskPathsNotPortable)
	for _, want := range []string{"tasks.md, tasks.backend.md", "`../repo-backend/src/a.go`", "`" + abs + "`", "no se ha escrito nada"} {
		if !strings.Contains(refusal.Message, want) {
			t.Errorf("el mensaje %q debe contener %q", refusal.Message, want)
		}
	}
	if !strings.Contains(refusal.Continuation, "nombre del repositorio declarado en axiom.yaml") {
		t.Errorf("la continuación debe pedir el nombre del repositorio: %q", refusal.Continuation)
	}
	if want := []string{"../repo-backend/src/a.go", abs}; !reflect.DeepEqual(refusal.Details["paths"], want) {
		t.Errorf("details.paths = %v, se esperaba %v", refusal.Details["paths"], want)
	}
	if got := runGit(t, specs, "rev-parse", "HEAD"); got != head {
		t.Errorf("no debe crear ningún commit: HEAD pasó de %s a %s", head, got)
	}
	if found := pushes(*seen); len(found) != 0 || runGit(t, bare, "rev-parse", "refs/heads/main") != head {
		t.Errorf("no debe subir nada: pushes = %v", found)
	}
}

func TestPublishMultirepoPublishesRepositoryPrefixedTaskPaths(t *testing.T) {
	master, specs, _ := newMultirepoSpecs(t)
	writeFile(t, filepath.Join(specs, "openspec", "changes", "x", "tasks.md"), "- [ ] 1.1 Editar `repo-backend/src/a.go`\n")

	wantPublished(t, run(t, master, Request{}))
}

// En un monorepo nada cambia: unas tareas con `..` se publican.
func TestPublishMonorepoKeepsDotDotTaskPaths(t *testing.T) {
	t.Parallel()
	repo, _ := newMonorepo(t)
	writeFile(t, filepath.Join(repo, "openspec", "changes", "x", "tasks.md"), "- [ ] 1.1 Editar `../otro/a.go`\n")

	wantPublished(t, run(t, repo, Request{}))
}
