package dashboard

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// El hijo relanzado escribe en ui.log en modo añadir: no pisa lo anterior.
func TestOpenUILogAppends(t *testing.T) {
	t.Parallel()
	f, path, err := OpenUILog()
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("primero\n")
	_ = f.Close()
	f, path2, err := OpenUILog()
	if err != nil || path2 != path {
		t.Fatalf("OpenUILog = %v, %q (antes %q)", err, path2, path)
	}
	_, _ = f.WriteString("segundo\n")
	_ = f.Close()
	if path == os.DevNull {
		t.Skip("sin directorio de caché de usuario")
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "primero\nsegundo\n") {
		t.Fatalf("ui.log = %q, quiero ambas líneas en orden", data)
	}
}

// ui.log solo lo lee su usuario: uno nuevo nace con 0600 en una carpeta 0700, y uno
// que una versión anterior dejó con 0644 se restringe al abrirlo. En Windows los
// bits de Go no expresan esos permisos.
func TestOpenUILogRestrictsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("los permisos POSIX no se aplican en Windows")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))

	f, path, err := OpenUILog()
	if err != nil || path == os.DevNull {
		t.Fatalf("OpenUILog = %v, %q", err, path)
	}
	_ = f.Close()
	assertMode(t, path, 0o600)
	assertMode(t, filepath.Dir(path), 0o700)

	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	f, _, err = OpenUILog()
	if err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	assertMode(t, path, 0o600)
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Fatalf("%s: modo %o, quiero %o", path, got, want)
	}
}
