package workspace

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// H-160: scripts/post-archive-sync.ps1 no cambia de rama (falla desde un worktree, donde main
// está en el checkout principal) ni compila (el EDR borra los binarios compilados en local).
// Avanza main en el checkout principal y sincroniza ahí.

// postArchiveSyncCode devuelve las líneas del script que no son comentario.
func postArchiveSyncCode(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scripts", "post-archive-sync.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	// Fuera el bloque de ayuda <# … #> y los comentarios de línea.
	text = regexp.MustCompile(`(?s)<#.*?#>`).ReplaceAllString(text, "")
	var code []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		code = append(code, line)
	}
	return strings.Join(code, "\n")
}

func TestPostArchiveSyncNeitherSwitchesBranchesNorCompiles(t *testing.T) {
	code := postArchiveSyncCode(t)
	for _, forbidden := range []*regexp.Regexp{
		regexp.MustCompile(`\bgit\b[^\n]*\b(checkout|switch)\b`),
		regexp.MustCompile(`\bgo\s+(install|build|run)\b`),
	} {
		if m := forbidden.FindString(code); m != "" {
			t.Errorf("post-archive-sync.ps1 no debe ejecutar %q", m)
		}
	}
	for _, want := range []string{"--git-common-dir", "pull --ff-only origin main", "axiom sync --scope=workspace"} {
		if !strings.Contains(code, want) {
			t.Errorf("post-archive-sync.ps1 debe usar %q", want)
		}
	}
}

// Lanzado desde un worktree, avanza main en el checkout principal y sincroniza ahí, sin tocar
// la rama del worktree.
func TestPostArchiveSyncRunsFromAWorktree(t *testing.T) {
	f := newWrapperFixture(t)
	powershell := powerShellPath(t)
	// Resguardo propio: el script corre con Set-StrictMode Latest, que también rige en el
	// resguardo, y el compartido lee $args[1], fuera de rango en `axiom version`.
	stub := `Add-Content -LiteralPath $env:AXIOM_STUB_LOG -Value ('axiom ' + ($args -join ' '))` + "\nexit 0\n"
	if err := os.WriteFile(filepath.Join(f.bin, "axiom.ps1"), []byte(stub), 0o644); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join("..", "..", "scripts", "post-archive-sync.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	// Un commit nuevo en origin que main todavía no tiene.
	other := filepath.Join(f.root, "otro")
	f.git(t, f.root, "clone", "-q", f.remote, other)
	if err := os.WriteFile(filepath.Join(other, "b.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.git(t, other, "add", "b.txt")
	f.git(t, other, "commit", "-q", "-m", "b")
	f.git(t, other, "push", "-q", "origin", "main")
	want := f.git(t, other, "rev-parse", "HEAD")

	worktree := f.worktreePath("demo")
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "worktree", "add", "-q", "-b", "fix/demo", worktree, "main")
	script := filepath.Join(worktree, "scripts", "post-archive-sync.ps1")
	if err := os.MkdirAll(filepath.Dir(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(script, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := f.run(t, powershell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script)
	if code != 0 {
		t.Fatalf("post-archive-sync salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if got := f.git(t, f.proj, "rev-parse", "main"); got != want {
		t.Errorf("main del checkout principal = %s, se esperaba el avance rápido a %s", got, want)
	}
	if got := f.git(t, worktree, "branch", "--show-current"); got != "fix/demo" {
		t.Errorf("el worktree cambió de rama: %s", got)
	}
	if !strings.Contains(f.logText(t), "axiom sync --scope=workspace") {
		t.Errorf("no se lanzó axiom sync --scope=workspace:\n%s", f.logText(t))
	}
}
