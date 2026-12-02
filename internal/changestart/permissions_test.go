package changestart

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/branch"
	"github.com/IGutierrezZ/axiom/v3/internal/integrations"
)

// assertPrivateTree comprueba que todo el árbol root (incluido root) tiene
// ficheros 0o600 y directorios 0o700. En Windows los bits de Go no expresan
// permisos de otros usuarios: allí solo se comprueba que los ficheros siguen
// siendo escribibles (0o600 no los deja de solo lectura).
func assertPrivateTree(t *testing.T, root string) {
	t.Helper()
	files := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		perm := info.Mode().Perm()
		if runtime.GOOS == "windows" {
			if !d.IsDir() && perm&0o200 == 0 {
				t.Errorf("%s quedó de solo lectura en Windows", path)
			}
			return nil
		}
		switch {
		case d.IsDir() && perm != contextDirMode:
			t.Errorf("directorio %s con permisos %v, quiero %v", path, perm, os.FileMode(contextDirMode))
		case !d.IsDir() && perm != contextFileMode:
			t.Errorf("fichero %s con permisos %v, quiero %v", path, perm, os.FileMode(contextFileMode))
		}
		if !d.IsDir() {
			files++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && files == 0 {
		t.Fatalf("%s no contiene ficheros que comprobar", root)
	}
}

// El staging de la fase 1, con el work item y sus adjuntos, solo lo lee la
// persona dueña: ficheros 0o600 y directorios 0o700.
func TestStartStagingIsPrivate(t *testing.T) {
	env := newRepo(t)
	tr := newStub()
	tr.item.Attachments = []integrations.ItemAttachment{attached("a.png", fakeBase+"a", 0)}
	tr.blobs = map[string]fakeBlob{fakeBase + "a": {data: pngBytes, ct: "image/png"}}
	res := mustStart(t, env, tr)
	if !exists(filepath.Join(res.Staging, "context", "attachments", "a.png")) {
		t.Fatal("el adjunto debe estar en el staging")
	}
	assertPrivateTree(t, res.Staging)
}

// El contexto adoptado en el repositorio (SDD y ODD) conserva los permisos
// restringidos aunque el staging de origen tuviera otros.
func TestAdoptedContextIsPrivate(t *testing.T) {
	for _, lane := range []Lane{LaneSDD, LaneODD} {
		t.Run(string(lane), func(t *testing.T) {
			env := preparedEnv(t, branch.Lane(lane))
			seedFullStaging(t, env, "2525")
			mustAdopt(t, env, newAdoptTracker(), lane)
			assertPrivateTree(t, destDir(env, lane))
		})
	}
}

// Reescribir un work-item.json que una versión anterior dejó con 0o644 lo deja
// en 0o600: la costura aplica el modo también a un fichero que ya existía.
func TestContextWriteTightensExistingFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows los bits de Go no expresan permisos de otros usuarios")
	}
	path := filepath.Join(t.TempDir(), "context", "work-item.json")
	writeFile(t, path, "{}\n")
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	seams := fsSeams{}.withDefaults()
	if err := seams.WriteFile(path, []byte("{\"x\":1}\n"), contextFileMode); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != contextFileMode {
		t.Fatalf("permisos = %v, quiero %v", info.Mode().Perm(), os.FileMode(contextFileMode))
	}
}
