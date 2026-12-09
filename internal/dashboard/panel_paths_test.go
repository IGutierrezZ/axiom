package dashboard

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
)

func TestPanelDir(t *testing.T) {
	base := t.TempDir()
	if got, err := panelDir("  "+base+"  ", "falta"); err != nil || got != filepath.Clean(base) {
		t.Fatalf("panelDir absoluta = %q, %v; quería %q", got, err, filepath.Clean(base))
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := panelDir("sub", ""); err != nil || got != filepath.Join(cwd, "sub") {
		t.Errorf("panelDir relativa = %q, %v; quería %q", got, err, filepath.Join(cwd, "sub"))
	}
	if got, err := panelDir("", ""); err != nil || got != cwd {
		t.Errorf("panelDir vacía sin missing = %q, %v; quería la carpeta de trabajo %q", got, err, cwd)
	}
	if _, err := panelDir(" ", "falta la ruta"); err == nil || err.Error() != "falta la ruta" {
		t.Errorf("panelDir vacía con missing = %v; quería «falta la ruta»", err)
	}
	// En Windows ya la rechaza filepath.Abs; en el resto, pathsafe.LocalPath.
	if got, err := panelDir(base+"\x00x", ""); err == nil || got != "" {
		t.Errorf("panelDir con NUL = %q, %v; quería un rechazo", got, err)
	} else if runtime.GOOS != "windows" && !errors.Is(err, pathsafe.ErrInvalidLocalPath) {
		t.Errorf("panelDir con NUL = %v; quería ErrInvalidLocalPath", err)
	}
	if runtime.GOOS == "windows" {
		if got, err := panelDir("C:", ""); err != nil || got != `C:\` {
			t.Errorf(`panelDir("C:") = %q, %v; quería C:\`, got, err)
		}
	}
}
