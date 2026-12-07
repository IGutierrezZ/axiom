package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// La clave de las bases cambia con la referencia suelta y con `packed-refs`; con reftable no hay clave
// (las referencias no están en ficheros) y un nombre que saldría del common dir tampoco la tiene.
func TestBaseRefsStampFollowsTheRefFiles(t *testing.T) {
	t.Parallel()
	common := t.TempDir()
	repo := branch.RepoPlan{GitRoot: t.TempDir(), IntegrationBranch: "main"}
	write := func(rel, content string) {
		t.Helper()
		path := filepath.Join(common, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stamp := func() string {
		t.Helper()
		value, ok := baseRefsStamp(common, repo)
		if !ok {
			t.Fatalf("debía haber clave")
		}
		return value
	}

	empty := stamp()
	write("refs/heads/main", "1111111111111111111111111111111111111111\n")
	local := stamp()
	if local == empty {
		t.Errorf("la rama local nueva debía cambiar la clave")
	}
	write("packed-refs", "2222222222222222222222222222222222222222 refs/remotes/origin/main\n")
	if stamp() == local {
		t.Errorf("packed-refs debía cambiar la clave")
	}

	if _, ok := baseRefsStamp(common, branch.RepoPlan{GitRoot: repo.GitRoot, BaseRef: "../fuera"}); ok {
		t.Errorf("un nombre que sale del common dir no debía tener clave")
	}
	if err := os.Mkdir(filepath.Join(common, "reftable"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, ok := baseRefsStamp(common, repo); ok {
		t.Errorf("con reftable no debía haber clave")
	}
}

// El HEAD simbólico incluye la punta de su rama; el marcador de reftable no tiene clave.
func TestHeadStampIncludesTheBranchTip(t *testing.T) {
	t.Parallel()
	common := t.TempDir()
	gitDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/inc/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, ok := headStamp(gitDir, common)
	if !ok {
		t.Fatal("debía haber clave")
	}
	if err := os.MkdirAll(filepath.Join(common, "refs", "heads", "inc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(common, "refs", "heads", "inc", "x"), []byte("3333333333333333333333333333333333333333\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if after, _ := headStamp(gitDir, common); after == before {
		t.Errorf("un commit en la rama debía cambiar la clave")
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/.invalid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := headStamp(gitDir, common); ok {
		t.Errorf("el marcador de reftable no debía tener clave")
	}
}
