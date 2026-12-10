package sddpublish

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// H-144: lo que cae bajo `sdd.legacy_sources` es documentación al publicar. El commit que marca el
// original como migrado (guía, §7, paso 7) no cuenta como código: `publish` lo sube con el cambio, y
// el marcado aún sin confirmar se confirma con los documentos del cambio.
func TestPublishLegacySourcesAreDocumentation(t *testing.T) {
	t.Parallel()
	repo, bare := newMonorepo(t)
	// La configuración y el legado llegan por la integración publicada.
	runGit(t, repo, "switch", "-q", "main")
	writeFile(t, filepath.Join(repo, "axiom.yaml"), monorepoConfig+"sdd:\n  legacy_sources:\n    - legado\n")
	writeFile(t, filepath.Join(repo, "legado", "increments", "0042", "metadata.yml"), "estado: abierto\n")
	writeFile(t, filepath.Join(repo, "legado", "REGISTRO.md"), "| 0042 | abierto |\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "configuración y legado")
	runGit(t, repo, "push", "-q", "origin", "main")
	runGit(t, repo, "switch", "-q", "feat/x")
	runGit(t, repo, "merge", "-q", "--ff-only", "main")

	// El original se marca como migrado en un commit propio, sin subir, y el registro queda sin confirmar.
	writeFile(t, filepath.Join(repo, "legado", "increments", "0042", "metadata.yml"), "estado: Migrado a Axiom\n")
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-q", "-m", "docs: marcar el original como migrado")
	marking := runGit(t, repo, "rev-parse", "HEAD")
	writeFile(t, filepath.Join(repo, "legado", "REGISTRO.md"), "| 0042 | Migrado a Axiom |\n")
	editDesign(t, repo, "diseño nuevo\n")

	result := run(t, repo, Request{})

	wantPublished(t, result)
	if want := []string{"legado/REGISTRO.md", "openspec/changes/x/design.md"}; result.Commit == nil || !reflect.DeepEqual(result.Commit.Paths, want) {
		t.Fatalf("commit = %+v, se esperaba con %v", result.Commit, want)
	}
	if !slices.Contains(result.Push.Commits, marking) {
		t.Errorf("el push debe subir el commit del marcado %s: %v", marking, result.Push.Commits)
	}
	if got := runGit(t, bare, "rev-parse", "refs/heads/feat/x"); got != runGit(t, repo, "rev-parse", "HEAD") {
		t.Errorf("el remoto tiene %s, se esperaba HEAD", got)
	}
	if status := runGit(t, repo, "status", "--porcelain", "--untracked-files=all"); strings.TrimSpace(status) != "" {
		t.Errorf("no queda nada sin confirmar:\n%s", status)
	}
}
