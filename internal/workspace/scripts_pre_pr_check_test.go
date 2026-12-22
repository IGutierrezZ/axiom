package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H-235: en Windows, el `bash` del PATH puede ser el de WSL, que no tiene `go`. Sin él, la
// comprobación previa culpaba a gofmt y a todas las guardas: debe decir la causa y parar antes
// de su primer paso. Se ejecuta el script real con un PATH que solo contiene un directorio vacío
// (Git Bash le añade los suyos, donde tampoco está `go`).
func TestScriptsPrePRCheckExplainsAMissingGo(t *testing.T) {
	if testing.Short() {
		t.Skip("las pruebas que ejecutan bash se saltan con -short")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "pre-pr-check.sh"))
	if err != nil {
		t.Fatal(err)
	}
	bash := bashPath(t)
	f := &wrapperFixture{proj: t.TempDir()}
	for _, entry := range os.Environ() {
		if name, _, _ := strings.Cut(entry, "="); !strings.EqualFold(name, "PATH") {
			f.env = append(f.env, entry)
		}
	}
	f.env = append(f.env, "PATH="+t.TempDir())

	stdout, stderr, code := f.run(t, bash, filepath.ToSlash(script))
	if code == 0 {
		t.Fatalf("la comprobación previa sin go debía fallar\nstdout: %s\nstderr: %s", stdout, stderr)
	}
	for _, want := range []string{"no encuentro `go` en el PATH", "/bash)", "Git Bash", "WSL"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("el aviso no dice %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stdout, "[1/3]") {
		t.Errorf("la comprobación previa ejecutó sus pasos sin go:\n%s", stdout)
	}
}
