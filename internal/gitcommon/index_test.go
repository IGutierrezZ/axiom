package gitcommon

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func indexGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false"}, args...)
	if out, err := exec.Command("git", full...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// H-22: TrackedFromFiles lee el índice sin lanzar git y coincide con lo que git sigue, en las
// versiones 2, 3 y 4 del índice (la 4 comprime los nombres por prefijo).
func TestTrackedFromFilesMatchesGitAcrossIndexVersions(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	tracked := []string{"axiom.yaml", "a/axiom.yaml", "a/b/c.txt", "a/b/cd.txt", "nombre-muy-largo-para-forzar-el-relleno-de-la-entrada.md", "z.txt"}
	untracked := []string{"sin-seguimiento.yaml", "a/b", "axiom.yam", "a/b/c.tx"}
	for _, version := range []string{"2", "3", "4"} {
		t.Run("v"+version, func(t *testing.T) {
			root := t.TempDir()
			indexGit(t, root, "init", "-q")
			for _, name := range append(append([]string{}, tracked...), untracked[0]) {
				path := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(name), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			indexGit(t, root, append([]string{"add", "--"}, tracked...)...)
			indexGit(t, root, "update-index", "--index-version", version)

			for _, name := range tracked {
				if got, err := TrackedFromFiles(root, name); err != nil || !got {
					t.Errorf("%s debía estar seguido: %v, %v", name, got, err)
				}
			}
			for _, name := range untracked {
				if got, err := TrackedFromFiles(root, name); err != nil || got {
					t.Errorf("%s no debía estar seguido: %v, %v", name, got, err)
				}
			}
		})
	}
}

// H-22: un repositorio recién creado, sin índice, no tiene seguimiento que leer; un índice
// dividido no se interpreta.
func TestTrackedFromFilesWithoutIndexAndWithASplitIndex(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	root := t.TempDir()
	indexGit(t, root, "init", "-q")
	if _, err := TrackedFromFiles(root, "axiom.yaml"); !errors.Is(err, ErrNoIndex) {
		t.Fatalf("sin índice se esperaba ErrNoIndex, no %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "axiom.yaml"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	indexGit(t, root, "add", "axiom.yaml")
	indexGit(t, root, "update-index", "--split-index")
	if _, err := TrackedFromFiles(root, "otro.yaml"); !errors.Is(err, ErrIndexUnsupported) {
		t.Errorf("con índice dividido se esperaba ErrIndexUnsupported, no %v", err)
	}
}

// H-159: TrackedPathsFromFiles da de una vez todo lo que sigue git, con las mismas versiones del
// índice que TrackedFromFiles, y sin índice devuelve ErrNoIndex.
func TestTrackedPathsFromFilesListsEveryTrackedPath(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está instalado")
	}
	tracked := []string{".claude/CLAUDE.md", "a/b/c.txt", "a/b/cd.txt", "opencode.json"}
	for _, version := range []string{"2", "4"} {
		t.Run("v"+version, func(t *testing.T) {
			root := t.TempDir()
			indexGit(t, root, "init", "-q")
			if _, err := TrackedPathsFromFiles(root); !errors.Is(err, ErrNoIndex) {
				t.Fatalf("sin índice: err = %v, quiero ErrNoIndex", err)
			}
			for _, name := range append(append([]string{}, tracked...), "sin-seguimiento.txt") {
				path := filepath.Join(root, filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(name), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			indexGit(t, root, append([]string{"add", "--"}, tracked...)...)
			indexGit(t, root, "update-index", "--index-version", version)

			got, err := TrackedPathsFromFiles(root)
			if err != nil {
				t.Fatalf("TrackedPathsFromFiles() = %v", err)
			}
			if strings.Join(got, ",") != strings.Join(tracked, ",") {
				t.Errorf("rutas = %v, quiero %v", got, tracked)
			}
		})
	}
}
