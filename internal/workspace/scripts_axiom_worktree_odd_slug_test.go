package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H-170: `new` con el carril odd no reutiliza en silencio el slug de un documento ODD que ya
// está en la base (origin/main): para con error sin llamar a `axiom branch ensure`, salvo con
// -Force (--force en bash), que avisa y sigue. Otro slug, o el carril sdd, no se ven afectados.

// commitODDDocument confirma odd/tasks/<slug>.md en main y lo sube a origin, como un documento
// de otra feature ya fusionado.
func (f *wrapperFixture) commitODDDocument(t *testing.T, slug string) {
	t.Helper()
	dir := filepath.Join(f.proj, "odd", "tasks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, slug+".md"), []byte("# ODD: otra feature\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "add", "odd")
	f.git(t, f.proj, "commit", "-q", "-m", "docs(odd): otra feature")
	f.git(t, f.proj, "push", "-q", "origin", "main")
}

// oddSlugCase lanza `new` y devuelve la salida combinada, el código y si llegó a `ensure`.
type oddSlugRunner func(t *testing.T, slug string, extra ...string) (out string, code int, ensured bool)

func checkODDSlugGuard(t *testing.T, run oddSlugRunner, forceFlag string) {
	t.Run("slug con documento en la base: para", func(t *testing.T) {
		out, code, ensured := run(t, "demo", "odd")
		if code == 0 {
			t.Fatalf("new debía parar con odd/tasks/demo.md en la base:\n%s", out)
		}
		if !strings.Contains(out, "odd/tasks/demo.md ya existe en origin/main") || !strings.Contains(out, forceFlag) {
			t.Errorf("el error debe nombrar el documento, la base y %s:\n%s", forceFlag, out)
		}
		if ensured {
			t.Error("new no debe llamar a axiom branch ensure si para")
		}
	})
	t.Run("con force: avisa y sigue", func(t *testing.T) {
		out, code, ensured := run(t, "demo", "odd", forceFlag)
		if code != 0 {
			t.Fatalf("new %s salió con %d:\n%s", forceFlag, code, out)
		}
		if !strings.Contains(out, "AVISO") || !strings.Contains(out, "odd/tasks/demo.md ya existe") {
			t.Errorf("new %s debe avisar del documento existente:\n%s", forceFlag, out)
		}
		if !ensured {
			t.Error("new con force debe llamar a axiom branch ensure")
		}
	})
	t.Run("otro slug o carril sdd: sin cambios", func(t *testing.T) {
		for _, c := range []struct{ slug, lane string }{{"otro", "odd"}, {"demo", "sdd"}} {
			out, code, ensured := run(t, c.slug, c.lane)
			if code != 0 || !ensured || strings.Contains(out, "ya existe") {
				t.Errorf("new %s (carril %s) debía seguir sin aviso; código %d, ensure %v:\n%s", c.slug, c.lane, code, ensured, out)
			}
		}
	})
}

func (f *wrapperFixture) resetLog(t *testing.T) {
	t.Helper()
	if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestScriptsAxiomWorktreeShellNewRefusesAnODDSlugAlreadyInTheBase(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)
	f.writeJSON(t, "ensure.json", demoChange(f, "fix/demo", "main", true))
	f.commitODDDocument(t, "demo")

	checkODDSlugGuard(t, func(t *testing.T, slug string, extra ...string) (string, int, bool) {
		f.resetLog(t)
		args := []string{"scripts/axiom-worktree.sh", "new", slug, "--lane", extra[0]}
		args = append(args, extra[1:]...)
		stdout, stderr, code := f.run(t, bash, args...)
		return stdout + stderr, code, strings.Contains(f.logText(t), "axiom branch ensure")
	}, "--force")
}

func TestScriptsAxiomWorktreePowerShellNewRefusesAnODDSlugAlreadyInTheBase(t *testing.T) {
	f := newWrapperFixture(t)
	f.installPowerShellStubs(t)
	powershell := powerShellPath(t)
	script := filepath.Join("scripts", "axiom-worktree.ps1")
	f.writeJSON(t, "ensure.json", demoChange(f, "fix/demo", "main", true))
	f.commitODDDocument(t, "demo")

	checkODDSlugGuard(t, func(t *testing.T, slug string, extra ...string) (string, int, bool) {
		f.resetLog(t)
		args := []string{"new", slug, "-Lane", extra[0]}
		args = append(args, extra[1:]...)
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, args...)...)
		return stdout + stderr, code, strings.Contains(f.logText(t), "axiom branch ensure")
	}, "-Force")
}
