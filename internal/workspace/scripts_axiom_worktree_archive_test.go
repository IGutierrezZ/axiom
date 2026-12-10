package workspace

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// H-124: la rama de archivado de un cambio SDD ya fusionado se crea, se publica y se espera con
// el envoltorio. `new -Archive` pide `axiom branch ensure --archive`, y `pr` y `wait` con
// -Archive toman la rama `kind: archive` de `axiom branch status` en lugar de la del cambio.
func TestScriptsAxiomWorktreeArchiveBranch(t *testing.T) {
	type runner func(t *testing.T, f *wrapperFixture, verb string, args ...string) (string, string, int)
	shell := func(t *testing.T, f *wrapperFixture, verb string, args ...string) (string, string, int) {
		return f.run(t, bashPath(t), append([]string{"scripts/axiom-worktree.sh", verb, "demo"}, args...)...)
	}
	powershell := func(t *testing.T, f *wrapperFixture, verb string, args ...string) (string, string, int) {
		return f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), append([]string{verb, "demo"}, args...)...)...)
	}
	flags := map[string]struct{ archive, oddLane []string }{
		"sh":  {[]string{"--archive"}, []string{"--lane", "odd", "--archive"}},
		"ps1": {[]string{"-Archive"}, []string{"-Lane", "odd", "-Archive"}},
	}

	for name, run := range map[string]runner{"sh": shell, "ps1": powershell} {
		t.Run(name, func(t *testing.T) {
			f := newWrapperFixture(t)
			if name == "sh" {
				f.installBashStubs(t)
			} else {
				f.installPowerShellStubs(t)
			}
			// `status` lista la rama del cambio, ya fusionada, y la de archivado, sin worktree en
			// este equipo.
			plan := demoChange(f, "inc/demo", "main", false)
			plan.Repositories[0].Branches = append(plan.Repositories[0].Branches,
				stubBranch{Name: "inc/demo-archive", Kind: "archive", Exists: true, PRTarget: "main"})
			f.writeJSON(t, "status.json", plan)
			f.writeJSON(t, "ensure.json", demoChange(f, "inc/demo-archive", "main", true))
			base := f.env
			reset := func(t *testing.T) {
				t.Helper()
				for _, p := range []string{f.log, f.log + ".view"} {
					if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
				}
				f.env = base
			}
			archive := flags[name].archive

			t.Run("new pide la rama de archivado", func(t *testing.T) {
				reset(t)
				stdout, stderr, code := run(t, f, "new", archive...)
				if code != 0 {
					t.Fatalf("new salió con %d\n%s%s", code, stdout, stderr)
				}
				if !regexp.MustCompile(`(?m)^axiom branch ensure --cwd \S*proj --change demo --lane sdd --mode worktree --archive --json\s*$`).MatchString(f.logText(t)) {
					t.Errorf("new con archivado no pasó --archive a `axiom branch ensure`:\n%s", f.logText(t))
				}
				if !strings.Contains(stdout, "pr demo") || !strings.Contains(stdout, archive[0]) {
					t.Errorf("new no remite a `pr` con %s:\n%s", archive[0], stdout)
				}
			})

			t.Run("pr toma la rama de archivado", func(t *testing.T) {
				reset(t)
				stdout, stderr, code := run(t, f, "pr", archive...)
				out := stdout + stderr
				// Sin worktree en este equipo `pr` se detiene, y el mensaje nombra la rama que eligió.
				if code == 0 || !strings.Contains(out, "La rama inc/demo-archive no tiene worktree") {
					t.Errorf("pr con archivado no eligió la rama de archivado (salida %d):\n%s", code, out)
				}
			})

			t.Run("wait espera la PR de archivo", func(t *testing.T) {
				reset(t)
				f.env = append(append([]string{}, base...), "AXIOM_STUB_MERGE_STATES=CLEAN", "AXIOM_WORKTREE_POLL_SECONDS=0")
				stdout, stderr, code := run(t, f, "wait", archive...)
				if code != 0 {
					t.Fatalf("wait salió con %d\n%s%s", code, stdout, stderr)
				}
				log := f.logText(t)
				if !regexp.MustCompile(`(?m)^gh pr view inc/demo-archive --repo `).MatchString(log) {
					t.Errorf("wait no consultó la PR de la rama de archivado:\n%s", log)
				}
				if regexp.MustCompile(`(?m)^gh pr view inc/demo --repo `).MatchString(log) {
					t.Errorf("wait consultó la PR del cambio en lugar de la de archivo:\n%s", log)
				}
			})

			t.Run("el carril odd no archiva", func(t *testing.T) {
				reset(t)
				stdout, stderr, code := run(t, f, "new", flags[name].oddLane...)
				if code == 0 || !strings.Contains(stdout+stderr, "solo vale en el carril sdd") {
					t.Errorf("el archivado en el carril odd debía rechazarse (salida %d):\n%s%s", code, stdout, stderr)
				}
				if strings.Contains(f.logText(t), "axiom branch ensure") {
					t.Errorf("el rechazo no debía llegar a `axiom branch ensure`:\n%s", f.logText(t))
				}
			})
		})
	}
}
