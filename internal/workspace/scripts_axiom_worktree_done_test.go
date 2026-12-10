package workspace

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// H-125: con el worktree como directorio actual de otra sesión, `git worktree remove` vacía la
// carpeta pero no puede borrarla y `axiom branch done` falla con el registro de git huérfano. El
// envoltorio poda los worktrees, repite `done` una vez y retira la carpeta vacía; si vuelve a
// fallar, termina con error después de podar.
func TestScriptsAxiomWorktreeDonePrunesAndRetries(t *testing.T) {
	type runner func(t *testing.T, f *wrapperFixture) (string, string, int)
	shell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		return f.run(t, bashPath(t), "scripts/axiom-worktree.sh", "done", "demo")
	}
	powershell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		return f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), "done", "demo")...)
	}

	cases := []struct {
		label     string
		fails     string
		code      int
		doneCalls int
		want      string
	}{
		{"la repetición completa el desmontaje", "1", 0, 2, "se repite una vez"},
		{"si vuelve a fallar termina con error tras podar", "2", 1, 2, "ni tras podar"},
	}

	for name, run := range map[string]runner{"sh": shell, "ps1": powershell} {
		for _, tc := range cases {
			t.Run(name+"/"+tc.label, func(t *testing.T) {
				f := newWrapperFixture(t)
				if name == "sh" {
					f.installBashStubs(t)
				} else {
					f.installPowerShellStubs(t)
				}
				// Un worktree real cuya carpeta quedó vacía: su registro en git es huérfano.
				worktree := f.worktreePath("demo")
				if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
					t.Fatal(err)
				}
				f.git(t, f.proj, "worktree", "add", "-q", "-b", "inc/demo", worktree, "main")
				entries, err := os.ReadDir(worktree)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if err := os.RemoveAll(filepath.Join(worktree, entry.Name())); err != nil {
						t.Fatal(err)
					}
				}
				f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "main", true))
				f.env = append(f.env, "AXIOM_STUB_DONE_FAILS="+tc.fails)

				stdout, stderr, code := run(t, f)
				out := stdout + stderr
				if code != tc.code {
					t.Fatalf("done salió con %d, se esperaba %d\n%s", code, tc.code, out)
				}
				if !strings.Contains(out, tc.want) {
					t.Errorf("la salida no dice %q:\n%s", tc.want, out)
				}
				calls := regexp.MustCompile(`(?m)^axiom branch done --cwd `).FindAllString(f.logText(t), -1)
				if len(calls) != tc.doneCalls {
					t.Errorf("done lanzó `axiom branch done` %d veces, se esperaban %d:\n%s", len(calls), tc.doneCalls, f.logText(t))
				}
				if list := f.git(t, f.proj, "worktree", "list", "--porcelain"); strings.Count(list, "worktree ") != 1 {
					t.Errorf("done no podó el registro huérfano del worktree:\n%s", list)
				}
				if _, err := os.Stat(worktree); !os.IsNotExist(err) {
					t.Errorf("done no retiró la carpeta vacía del worktree %s (err %v)", worktree, err)
				}
				if _, err := os.Stat(filepath.Dir(worktree)); !os.IsNotExist(err) {
					t.Errorf("done no retiró la carpeta vacía del cambio %s (err %v)", filepath.Dir(worktree), err)
				}
			})
		}
	}
}
