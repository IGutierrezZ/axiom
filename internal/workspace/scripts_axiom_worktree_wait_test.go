package workspace

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// `wait` da la PR por lista cuando GitHub la deja fusionar (`mergeStateStatus`), no cuando
// pasan los checks obligatorios que ya existen: un check agregado como `Unit Tests` no existe
// hasta que terminan los jobs de los que depende, y `gh pr checks --required --watch` puede
// terminar antes. El resguardo de `gh` devuelve una secuencia de estados.
func TestScriptsAxiomWorktreeWaitUntilThePRCanBeMerged(t *testing.T) {
	type runner func(t *testing.T, f *wrapperFixture) (string, string, int)
	shell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		return f.run(t, bashPath(t), "scripts/axiom-worktree.sh", "wait", "demo", "--lane", "odd")
	}
	powershell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		return f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), "wait", "demo", "-Lane", "odd")...)
	}

	cases := []struct {
		label, states, checks, limit string
		code, views                  int
		want                         string
	}{
		{"bloqueada hasta que existe el agregado", "BLOCKED BLOCKED CLEAN", "", "5", 0, 3, "mergeStateStatus: CLEAN"},
		{"un informativo fallido no bloquea", "UNSTABLE", "fail:CodeQL", "5", 0, 1, "mergeStateStatus: UNSTABLE"},
		{"un obligatorio fallido termina con error", "BLOCKED", "pass:Lint;fail:Unit Tests", "5", 1, 1, "Falló un check obligatorio de la PR de fix/demo: Unit Tests."},
		{"un obligatorio cancelado termina con error", "BLOCKED", "cancel:Unit Tests;pending:Lint", "5", 1, 1, "Falló un check obligatorio de la PR de fix/demo: Unit Tests."},
		{"un obligatorio pendiente sigue esperando", "BLOCKED BLOCKED CLEAN", "pass:Lint;pending:Unit Tests", "5", 0, 3, "mergeStateStatus: CLEAN"},
		{"si falla la consulta de los obligatorios sigue esperando", "BLOCKED BLOCKED CLEAN", "ERR503", "5", 0, 3, "mergeStateStatus: CLEAN"},
		{"conflictos con la base", "DIRTY", "", "5", 1, 1, "conflictos"},
		{"se agotan las consultas", "BLOCKED", "", "2", 1, 2, "tras 2 consultas"},
		// H-124: una PR ya fusionada o cerrada nunca llega a CLEAN; `wait` no debe agotar las consultas.
		{"ya fusionada", "UNKNOWN:MERGED", "", "5", 0, 1, "ya está fusionada"},
		{"cerrada sin fusionar", "UNKNOWN:CLOSED", "", "5", 1, 1, "cerrada sin fusionar"},
		// H-136: un error del servidor no es una PR inexistente; se reintenta hasta el margen de
		// fallos seguidos (AXIOM_WORKTREE_ERROR_LIMIT=2 en esta prueba).
		{"un error transitorio se reintenta", "ERR503 CLEAN", "", "5", 0, 2, "503"},
		{"sin PR termina sin reintentar", "NOTFOUND", "", "5", 1, 1, "No existe ninguna PR"},
		{"errores seguidos agotan el margen", "ERR503", "", "5", 1, 2, "2 veces seguidas"},
	}

	for name, run := range map[string]runner{"sh": shell, "ps1": powershell} {
		t.Run(name, func(t *testing.T) {
			f := newWrapperFixture(t)
			if name == "sh" {
				f.installBashStubs(t)
			} else {
				f.installPowerShellStubs(t)
			}
			f.writeJSON(t, "status.json", demoChange(f, "fix/demo", "main", false))
			base := f.env

			for _, tc := range cases {
				t.Run(tc.label, func(t *testing.T) {
					for _, p := range []string{f.log, f.log + ".view"} {
						if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
							t.Fatal(err)
						}
					}
					f.env = append(append([]string{}, base...),
						"AXIOM_STUB_MERGE_STATES="+tc.states,
						"AXIOM_STUB_CHECKS="+tc.checks,
						"AXIOM_WORKTREE_POLL_SECONDS=0",
						"AXIOM_WORKTREE_WAIT_LIMIT="+tc.limit,
						"AXIOM_WORKTREE_ERROR_LIMIT=2",
					)
					defer func() { f.env = base }()

					stdout, stderr, code := run(t, f)
					out := stdout + stderr
					if code != tc.code {
						t.Fatalf("wait salió con %d, se esperaba %d\n%s", code, tc.code, out)
					}
					if !strings.Contains(out, tc.want) {
						t.Errorf("la salida no dice %q:\n%s", tc.want, out)
					}
					log := f.logText(t)
					if !regexp.MustCompile(`(?m)^axiom branch status --cwd \S*proj --change demo --lane odd --json\s*$`).MatchString(log) {
						t.Errorf("wait no tomó la rama de `axiom branch status --lane odd`:\n%s", log)
					}
					views := regexp.MustCompile(`(?m)^gh pr view fix/demo --repo \S+ --json mergeStateStatus`).FindAllString(log, -1)
					if len(views) != tc.views {
						t.Errorf("wait consultó mergeStateStatus %d veces, se esperaban %d:\n%s", len(views), tc.views, log)
					}
				})
			}
		})
	}
}

// H-252: PowerShell 5.1 quita las comillas dobles al llamar a un ejecutable, así que la consulta de
// los obligatorios no las lleva. Un fallo de esa consulta se avisa una sola vez por motivo, y que aún
// no haya checks obligatorios no es un fallo.
func TestScriptsAxiomWorktreePowerShellWaitReportsAFailedRequiredChecksQuery(t *testing.T) {
	const warning = "No he podido consultar los checks obligatorios"
	f := newWrapperFixture(t)
	f.installPowerShellStubs(t)
	f.writeJSON(t, "status.json", demoChange(f, "fix/demo", "main", false))
	base := f.env

	for _, tc := range []struct {
		label, checks string
		warnings      int
	}{
		{"error del servidor", "ERR503", 1},
		{"todavía sin checks obligatorios", "", 0},
		{"obligatorios pendientes", "pending:Unit Tests", 0},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			f.env = append(append([]string{}, base...),
				"AXIOM_STUB_MERGE_STATES=BLOCKED",
				"AXIOM_STUB_CHECKS="+tc.checks,
				"AXIOM_WORKTREE_POLL_SECONDS=0",
				"AXIOM_WORKTREE_WAIT_LIMIT=3",
			)
			defer func() { f.env = base }()

			stdout, stderr, code := f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), "wait", "demo", "-Lane", "odd")...)
			out := stdout + stderr
			if code != 1 || !strings.Contains(out, "tras 3 consultas") {
				t.Fatalf("wait debía agotar las consultas, salió con %d:\n%s", code, out)
			}
			if got := strings.Count(out, warning); got != tc.warnings {
				t.Errorf("wait avisó %d veces, se esperaban %d:\n%s", got, tc.warnings, out)
			}
			if tc.warnings > 0 && !strings.Contains(out, "HTTP 503") {
				t.Errorf("el aviso no dice el motivo:\n%s", out)
			}
			log := f.logText(t)
			queries := regexp.MustCompile(`(?m)^gh pr checks fix/demo --repo \S+ --required --json name,bucket --jq (.*)$`).FindAllStringSubmatch(log, -1)
			if len(queries) != 3 {
				t.Fatalf("wait consultó los obligatorios %d veces, se esperaban 3:\n%s", len(queries), log)
			}
			for _, query := range queries {
				if strings.TrimSpace(query[1]) != ".[] | [.bucket, .name] | @tsv" {
					t.Errorf("la expresión de --jq no es la que no lleva comillas: %s", query[1])
				}
			}
		})
	}
}

// H-238: con `UNSTABLE` la PR se puede fusionar, pero `wait` nombra cada check fallido o
// cancelado: un aviso real (una alerta de CodeQL) no debe quedar oculto tras un éxito genérico.
func TestScriptsAxiomWorktreeWaitNamesTheFailedChecksOfAnUnstablePR(t *testing.T) {
	cases := []struct {
		label, checks string
		want, reject  []string
	}{
		{
			"nombra los fallidos y los cancelados", "pass:Unit Tests;fail:CodeQL;cancel:Windows Full Suite (rest, 2);skipping:Darwin Runtime",
			[]string{"CodeQL (fallido)", "Windows Full Suite (rest, 2) (cancelado)"}, []string{"Unit Tests", "Darwin Runtime"},
		},
		{
			"ninguno fallido", "pass:Unit Tests;pending:Windows Runtime",
			[]string{"Ningún check figura como fallido ni cancelado"}, []string{"Unit Tests", "(fallido)", "(cancelado)"},
		},
		{
			"la consulta de los checks falla", "ERR503",
			[]string{"No he podido consultar los checks", "HTTP 503"}, []string{"Ningún check"},
		},
	}

	for name, run := range map[string]func(t *testing.T, f *wrapperFixture) (string, string, int){
		"sh": func(t *testing.T, f *wrapperFixture) (string, string, int) {
			return f.run(t, bashPath(t), "scripts/axiom-worktree.sh", "wait", "demo", "--lane", "odd")
		},
		"ps1": func(t *testing.T, f *wrapperFixture) (string, string, int) {
			return f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), "wait", "demo", "-Lane", "odd")...)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newWrapperFixture(t)
			if name == "sh" {
				f.installBashStubs(t)
			} else {
				f.installPowerShellStubs(t)
			}
			f.writeJSON(t, "status.json", demoChange(f, "fix/demo", "main", false))
			base := f.env

			for _, tc := range cases {
				t.Run(tc.label, func(t *testing.T) {
					if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
						t.Fatal(err)
					}
					f.env = append(append([]string{}, base...),
						"AXIOM_STUB_MERGE_STATES=UNSTABLE",
						"AXIOM_STUB_CHECKS="+tc.checks,
						"AXIOM_WORKTREE_POLL_SECONDS=0",
						"AXIOM_WORKTREE_WAIT_LIMIT=2",
					)
					defer func() { f.env = base }()

					stdout, stderr, code := run(t, f)
					out := stdout + stderr
					if code != 0 || !strings.Contains(out, "se puede fusionar") {
						t.Fatalf("un check no obligatorio no bloquea: wait salió con %d\n%s", code, out)
					}
					for _, want := range tc.want {
						if !strings.Contains(out, want) {
							t.Errorf("la salida no dice %q:\n%s", want, out)
						}
					}
					for _, reject := range tc.reject {
						if strings.Contains(out, reject) {
							t.Errorf("la salida no debe decir %q:\n%s", reject, out)
						}
					}
					// Sin comillas dobles en `--jq`: PowerShell 5.1 no las pasa intactas a un ejecutable.
					if log := f.logText(t); !strings.Contains(log, "--json name,bucket --jq .[] | [.bucket, .name] | @tsv") {
						t.Errorf("wait no consultó los checks con la expresión sin comillas:\n%s", log)
					}
				})
			}
		})
	}
}

// `pr` ya no presenta `gh pr checks --required --watch` como criterio de PR lista: remite a `wait`.
func TestScriptsAxiomWorktreePrPointsToWait(t *testing.T) {
	for _, name := range []string{"axiom-worktree.sh", "axiom-worktree.ps1"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if strings.Contains(text, "--required --watch\"") || strings.Contains(text, "Estará lista cuando pasen los checks obligatorios") {
			t.Errorf("%s sigue dando la PR por lista con `gh pr checks --required --watch`", name)
		}
		if !regexp.MustCompile(`Para esperar a que se pueda fusionar: scripts/axiom-worktree\.(sh|ps1) wait`).MatchString(text) {
			t.Errorf("%s no remite a `wait` tras crear la PR", name)
		}
	}
}
