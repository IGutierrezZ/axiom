package workspace

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Arnés en proceso del envoltorio local `scripts/axiom-worktree.{sh,ps1}` (S12.19).
//
// Un `axiom` compilado en el PATH no es viable en este entorno (el EDR borra los
// binarios sueltos), así que cada prueba sustituye `axiom` y `gh` por un resguardo
// que registra sus argumentos y devuelve un JSON fijo con la forma real de
// `axiom.branch-result/v1`. Se comprueba qué órdenes lanza el envoltorio y qué hace
// con lo que devuelven, sobre un repositorio temporal con un remoto desnudo local.
// Ninguna prueba toca el repositorio real ni la red, ni crea worktrees fuera de
// t.TempDir().

type stubBranch struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Exists   bool   `json:"exists"`
	Worktree string `json:"worktree,omitempty"`
	Dirty    bool   `json:"dirty"`
	PRTarget string `json:"prTarget"`
}

type stubRepository struct {
	Name              string       `json:"name"`
	Role              string       `json:"role"`
	IntegrationBranch string       `json:"integrationBranch,omitempty"`
	Branches          []stubBranch `json:"branches"`
}

type stubResult struct {
	Schema       string           `json:"schema"`
	Operation    string           `json:"operation"`
	Status       string           `json:"status"`
	Change       string           `json:"change"`
	Repositories []stubRepository `json:"repositories"`
}

type wrapperFixture struct {
	root, proj, remote, bin, home, log string
	env                                []string
}

func (f *wrapperFixture) git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = f.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// newWrapperFixture monta un repositorio `proj` con un commit y un remoto desnudo
// local, copia los scripts reales dentro de `proj/scripts` y prepara el directorio
// de resguardos. Una prueba pasa por aquí solo si git está disponible.
func newWrapperFixture(t *testing.T) *wrapperFixture {
	t.Helper()
	if testing.Short() {
		t.Skip("las pruebas con git real se saltan con -short")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}

	// Una carpeta con un carácter no ASCII, como el perfil de muchos usuarios de Windows: los
	// resguardos y los scripts deben leer las rutas en UTF-8 (H-161).
	root := filepath.Join(t.TempDir(), "raíz")
	f := &wrapperFixture{
		root:   root,
		proj:   filepath.Join(root, "proj"),
		remote: filepath.Join(root, "origin.git"),
		bin:    filepath.Join(root, "bin"),
		home:   filepath.Join(root, "home"),
		log:    filepath.Join(root, "axiom-stub.log"),
	}
	for _, dir := range []string{f.proj, f.bin, f.home, filepath.Join(f.proj, "scripts")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitConfig := filepath.Join(f.home, "gitconfig")
	if err := os.WriteFile(gitConfig, []byte("[user]\n\tname = t\n\temail = t@example.com\n[init]\n\tdefaultBranch = main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.env = append(os.Environ(),
		"PATH="+f.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+f.home,
		"USERPROFILE="+f.home,
		"GIT_CONFIG_GLOBAL="+gitConfig,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"AXIOM_STUB_LOG="+f.log,
		"AXIOM_STUB_ENSURE_JSON="+filepath.Join(root, "ensure.json"),
		"AXIOM_STUB_STATUS_JSON="+filepath.Join(root, "status.json"),
		"AXIOM_STUB_HELP_EXIT=0",
	)

	f.git(t, f.proj, "init", "-q", "-b", "main", ".")
	if err := os.WriteFile(filepath.Join(f.proj, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "add", "a.txt")
	f.git(t, f.proj, "commit", "-q", "-m", "init")
	f.git(t, root, "init", "-q", "--bare", "-b", "main", f.remote)
	f.git(t, f.proj, "remote", "add", "origin", f.remote)
	f.git(t, f.proj, "push", "-q", "origin", "main")

	for _, name := range []string{"axiom-worktree.sh", "axiom-worktree.ps1"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "scripts", name))
		if err != nil {
			t.Fatalf("no se pudo leer scripts/%s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(f.proj, "scripts", name), raw, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *wrapperFixture) writeJSON(t *testing.T, name string, value stubResult) {
	t.Helper()
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.root, name), append(raw, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// installBashStubs instala `axiom` y `gh` como guiones de bash.
func (f *wrapperFixture) installBashStubs(t *testing.T) {
	t.Helper()
	axiom := `#!/usr/bin/env bash
echo "axiom $*" >> "$AXIOM_STUB_LOG"
if [ "$1 $2" = "branch --help" ]; then exit "${AXIOM_STUB_HELP_EXIT:-0}"; fi
case "$1 $2" in
  "branch ensure") cat "$AXIOM_STUB_ENSURE_JSON" ;;
  "branch status") cat "$AXIOM_STUB_STATUS_JSON" ;;
  "branch done")
    # Las primeras AXIOM_STUB_DONE_FAILS llamadas fallan como un borrado denegado.
    n=$(( $(cat "$AXIOM_STUB_LOG.done" 2>/dev/null || echo 0) + 1 ))
    echo "$n" > "$AXIOM_STUB_LOG.done"
    if [ "$n" -le "${AXIOM_STUB_DONE_FAILS:-0}" ]; then echo "error: Permission denied" >&2; exit 1; fi
    echo "done ok" ;;
esac
`
	// `pr view` devuelve, consulta a consulta, los estados de AXIOM_STUB_MERGE_STATES (el
	// último se repite). Un estado `X:Y` imprime `mergeStateStatus` y `state` en dos líneas, como `--jq '.mergeStateStatus, .state'`;
	// `ERR503` falla como un error del servidor y `NOTFOUND` como una rama sin PR.
	// `pr checks` responde con los `resultado:nombre` de AXIOM_STUB_CHECKS, separados por `;`, en el
	// formato que pide `--jq` (H-252): resultado y nombre con `@tsv`, o solo los nombres de los
	// fallidos y cancelados con el `select` del .sh. Cualquier otra expresión falla, como en `gh`.
	// `ERR503` falla como un error del servidor y, sin checks, falla como `gh` cuando no hay ninguno.
	gh := `#!/usr/bin/env bash
echo "gh $*" >> "$AXIOM_STUB_LOG"
case "$1 $2" in
  "pr view")
    [ -n "${AXIOM_STUB_MERGE_STATES:-}" ] || exit 1
    n=$(( $(cat "$AXIOM_STUB_LOG.view" 2>/dev/null || echo 0) + 1 ))
    echo "$n" > "$AXIOM_STUB_LOG.view"
    tok="$(echo "$AXIOM_STUB_MERGE_STATES" | awk -v n="$n" '{ print (n <= NF) ? $n : $NF }')"
    case "$tok" in
      ERR503) echo "HTTP 503: Service Unavailable" >&2; exit 1 ;;
      NOTFOUND) echo "no pull requests found for branch \"$3\"" >&2; exit 1 ;;
    esac
    echo "$tok" | tr ':' '\n' ;;
  "pr checks")
    if [ "${AXIOM_STUB_CHECKS:-}" = "ERR503" ]; then echo "HTTP 503: Service Unavailable" >&2; exit 1; fi
    if [ -z "${AXIOM_STUB_CHECKS:-}" ]; then echo "no required checks reported on the '$3' branch" >&2; exit 1; fi
    rows="$(printf '%s' "$AXIOM_STUB_CHECKS" | tr ';' '\n' | sed $'s/:/\t/')"
    case "${!#}" in
      '.[] | [.bucket, .name] | @tsv') printf '%s\n' "$rows" ;;
      '.[] | select(.bucket == "fail" or .bucket == "cancel") | .name')
        printf '%s\n' "$rows" | awk -F '\t' '$1 == "fail" || $1 == "cancel" { print $2 }' ;;
      *) echo "failed to parse jq expression: ${!#}" >&2; exit 1 ;;
    esac ;;
esac
exit 0
`
	for name, body := range map[string]string{"axiom": axiom, "gh": gh} {
		if err := os.WriteFile(filepath.Join(f.bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// installPowerShellStubs instala `axiom` y `gh` como guiones .ps1.
func (f *wrapperFixture) installPowerShellStubs(t *testing.T) {
	t.Helper()
	axiom := `Add-Content -LiteralPath $env:AXIOM_STUB_LOG -Value ('axiom ' + ($args -join ' '))
if ($args[0] -eq 'branch' -and $args[1] -eq '--help') { exit [int]$env:AXIOM_STUB_HELP_EXIT }
switch ("$($args[0]) $($args[1])") {
    'branch ensure' { Get-Content -Raw -Encoding UTF8 -LiteralPath $env:AXIOM_STUB_ENSURE_JSON }
    'branch status' { Get-Content -Raw -Encoding UTF8 -LiteralPath $env:AXIOM_STUB_STATUS_JSON }
    'branch done'   {
        # Las primeras AXIOM_STUB_DONE_FAILS llamadas fallan como un borrado denegado.
        $counter = "$env:AXIOM_STUB_LOG.done"
        $n = 1
        if (Test-Path -LiteralPath $counter) { $n = [int](Get-Content -Encoding UTF8 -LiteralPath $counter) + 1 }
        Set-Content -LiteralPath $counter -Value $n
        if ($n -le [int]("0" + $env:AXIOM_STUB_DONE_FAILS)) { 'error: Permission denied'; exit 1 }
        'done ok'
    }
}
exit 0
`
	gh := `Add-Content -LiteralPath $env:AXIOM_STUB_LOG -Value ('gh ' + ($args -join ' '))
if ($args[0] -eq 'pr' -and $args[1] -eq 'view') {
    $states = @("$env:AXIOM_STUB_MERGE_STATES" -split ' ' | Where-Object { $_ })
    if ($states.Count -eq 0) { exit 1 }
    $counter = "$env:AXIOM_STUB_LOG.view"
    $n = 1
    if (Test-Path -LiteralPath $counter) { $n = [int](Get-Content -Encoding UTF8 -LiteralPath $counter) + 1 }
    Set-Content -LiteralPath $counter -Value $n
    $token = $states[[Math]::Min($n, $states.Count) - 1]
    if ($token -eq 'ERR503') { Write-Error 'HTTP 503: Service Unavailable'; exit 1 }
    if ($token -eq 'NOTFOUND') { Write-Error ('no pull requests found for branch ' + $args[2]); exit 1 }
    $token -split ':'
}
if ($args[0] -eq 'pr' -and $args[1] -eq 'checks') {
    # A un guion .ps1 le llegan las comillas dobles que PowerShell 5.1 quita al llamar a gh.exe: una
    # expresión que las lleve falla aquí igual que fallaría en el ejecutable.
    if ($args[-1] -ne '.[] | [.bucket, .name] | @tsv') { Write-Error ('failed to parse jq expression: ' + $args[-1]); exit 1 }
    if ($env:AXIOM_STUB_CHECKS -eq 'ERR503') { Write-Error 'HTTP 503: Service Unavailable'; exit 1 }
    if (-not $env:AXIOM_STUB_CHECKS) { Write-Error ('no required checks reported on the ' + $args[2] + ' branch'); exit 1 }
    "$env:AXIOM_STUB_CHECKS" -split ';' | Where-Object { $_ } | ForEach-Object { $_ -replace '^([^:]+):', ('$1' + [char]9) }
    exit 0
}
exit 0
`
	for name, body := range map[string]string{"axiom.ps1": axiom, "gh.ps1": gh} {
		if err := os.WriteFile(filepath.Join(f.bin, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func (f *wrapperFixture) logText(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(f.log)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// worktreePath es la ruta que `axiom branch ensure` devolvería para el cambio.
func (f *wrapperFixture) worktreePath(change string) string {
	return filepath.Join(f.root, "proj-wt", change, "proj")
}

func (f *wrapperFixture) run(t *testing.T, name string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = f.proj
	cmd.Env = f.env
	var out, errBuf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errBuf
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		return out.String(), errBuf.String(), exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("%s %s: %v", name, strings.Join(args, " "), err)
	}
	return out.String(), errBuf.String(), 0
}

// bashPath devuelve el bash que ejecuta el envoltorio. En Windows se evita el
// `bash.exe` de WSL que resuelve el PATH y se usa el de Git for Windows.
func bashPath(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")} {
			if base == "" {
				continue
			}
			for _, candidate := range []string{
				filepath.Join(base, "Git", "bin", "bash.exe"),
				filepath.Join(base, "Programs", "Git", "bin", "bash.exe"),
			} {
				if _, err := os.Stat(candidate); err == nil {
					return candidate
				}
			}
		}
		t.Skip("no hay Git Bash en este equipo")
	}
	path, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash no está disponible")
	}
	return path
}

func demoChange(f *wrapperFixture, branch, prTarget string, withWorktree bool) stubResult {
	b := stubBranch{Name: branch, Kind: "change", Exists: true, PRTarget: prTarget}
	if withWorktree {
		b.Worktree = f.worktreePath("demo")
	}
	return stubResult{
		Schema: "axiom.branch-result/v1", Status: "ready", Change: "demo",
		Repositories: []stubRepository{{Name: "proj", Role: "change_branch", Branches: []stubBranch{b}}},
	}
}

func TestScriptsAxiomWorktreeShellNewRunsAxiomBranchEnsure(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)
	f.writeJSON(t, "ensure.json", demoChange(f, "inc/demo", "main", true))

	t.Run("con prefijo", func(t *testing.T) {
		stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "new", "demo", "inc")
		if code != 0 {
			t.Fatalf("new salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if !strings.Contains(stdout, f.worktreePath("demo")) {
			t.Errorf("new no muestra la ruta del worktree %q:\n%s", f.worktreePath("demo"), stdout)
		}
		want := regexp.MustCompile(`(?m)^axiom branch ensure --cwd \S*proj --change demo --lane sdd --mode worktree --prefix inc --json$`)
		if !want.MatchString(f.logText(t)) {
			t.Errorf("new no lanzó `axiom branch ensure --cwd <principal> --change demo --lane sdd --mode worktree --prefix inc --json`:\n%s", f.logText(t))
		}
	})

	t.Run("sin prefijo rige el de axiom.yaml", func(t *testing.T) {
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if _, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "new", "demo"); code != 0 {
			t.Fatalf("new salió con %d\nstderr: %s", code, stderr)
		}
		if strings.Contains(f.logText(t), "--prefix") {
			t.Errorf("new sin prefijo no debe pasar --prefix:\n%s", f.logText(t))
		}
	})

	t.Run("no crea ni toca nada por su cuenta", func(t *testing.T) {
		if got := f.git(t, f.proj, "worktree", "list", "--porcelain"); strings.Count(got, "worktree ") != 1 {
			t.Errorf("el envoltorio creó un worktree por su cuenta:\n%s", got)
		}
		if got := f.git(t, f.proj, "branch", "--list"); strings.Contains(got, "demo") {
			t.Errorf("el envoltorio creó una rama por su cuenta:\n%s", got)
		}
	})
}

func TestScriptsAxiomWorktreeShellPrTakesTheBaseFromPrTarget(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)

	worktree := f.worktreePath("demo")
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "worktree", "add", "-q", "-b", "inc/demo", worktree, "main")
	f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "release", true))

	t.Run("worktree con cambios sin confirmar", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(worktree, "dirty.txt"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "pr", "demo")
		if code == 0 || !strings.Contains(stderr, "cambios sin commitear") {
			t.Fatalf("pr debía rechazar un worktree sucio, salió con %d:\n%s", code, stderr)
		}
		if strings.Contains(f.logText(t), "gh pr create") {
			t.Error("pr abrió un PR con el worktree sucio")
		}
		if err := os.Remove(filepath.Join(worktree, "dirty.txt")); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("sube la rama y abre el PR hacia prTarget", func(t *testing.T) {
		stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "pr", "demo")
		if code != 0 {
			t.Fatalf("pr salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "se omite la comprobación previa") {
			t.Errorf("pr no avisó de que la rama no trae scripts/pre-pr-check.sh:\n%s", stdout)
		}
		log := f.logText(t)
		if !strings.Contains(log, "axiom branch status --cwd") || !strings.Contains(log, "--change demo --lane sdd --json") {
			t.Errorf("pr no consultó `axiom branch status --cwd ... --change demo --lane sdd --json`:\n%s", log)
		}
		if !strings.Contains(log, "--base release --head inc/demo") {
			t.Errorf("pr no tomó la base de prTarget (release):\n%s", log)
		}
		if strings.Contains(log, "--label") {
			t.Errorf("pr no debe etiquetar el PR:\n%s", log)
		}
		if got := f.git(t, f.remote, "branch", "--list", "inc/demo"); !strings.Contains(got, "inc/demo") {
			t.Errorf("pr no publicó la rama en origin:\n%s", got)
		}
	})

	t.Run("comprobación previa en rojo: ni sube la rama ni abre el PR", func(t *testing.T) {
		f.commitPrePRCheck(t, worktree, prePRCheckRed)
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "pr", "demo")
		if code == 0 || !strings.Contains(stderr, "PRECHECK-ROJO") || !strings.Contains(stderr, "La comprobación previa falló") {
			t.Fatalf("pr debía parar con la comprobación previa en rojo, salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if strings.Contains(f.logText(t), "gh pr create") {
			t.Error("pr abrió un PR con la comprobación previa en rojo")
		}
		if f.git(t, f.remote, "rev-parse", "inc/demo") == f.git(t, worktree, "rev-parse", "HEAD") {
			t.Error("pr subió la rama con la comprobación previa en rojo")
		}
	})

	t.Run("comprobación previa en verde: se ejecuta antes de subir la rama", func(t *testing.T) {
		f.commitPrePRCheck(t, worktree, prePRCheckGreen)
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "pr", "demo")
		if code != 0 {
			t.Fatalf("pr salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		log := f.logText(t)
		if check, create := strings.Index(log, "pre-pr-check"), strings.Index(log, "gh pr create"); check < 0 || create < check {
			t.Errorf("pr no ejecutó la comprobación previa antes de crear el PR:\n%s", log)
		}
		if f.git(t, f.remote, "rev-parse", "inc/demo") != f.git(t, worktree, "rev-parse", "HEAD") {
			t.Error("pr no subió la rama con la comprobación previa en verde")
		}
	})
}

// Cuerpos de scripts/pre-pr-check.sh para las pruebas de `pr`: el rojo falla con
// una marca reconocible y el verde deja constancia en el registro de resguardos.
const (
	prePRCheckRed   = "echo PRECHECK-ROJO >&2\nexit 1\n"
	prePRCheckGreen = "echo pre-pr-check >> \"$AXIOM_STUB_LOG\"\n"
)

// commitPrePRCheck deja en el worktree un scripts/pre-pr-check.sh con body y lo
// confirma: `pr` rechaza un worktree con cambios sin confirmar.
func (f *wrapperFixture) commitPrePRCheck(t *testing.T, worktree, body string) {
	t.Helper()
	dir := filepath.Join(worktree, "scripts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pre-pr-check.sh"), []byte("#!/usr/bin/env bash\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, worktree, "add", "scripts/pre-pr-check.sh")
	f.git(t, worktree, "commit", "-q", "-m", "pre-pr-check")
}

func TestScriptsAxiomWorktreeShellDoneRunsAxiomBranchDone(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)
	f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "main", true))

	stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "done", "demo")
	if code != 0 {
		t.Fatalf("done salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	log := f.logText(t)
	if !regexp.MustCompile(`(?m)^axiom branch done --cwd \S*proj --change demo --lane sdd --fetch$`).MatchString(log) {
		t.Errorf("done no lanzó `axiom branch done --cwd <principal> --change demo --lane sdd --fetch`:\n%s", log)
	}
	if strings.Contains(log, "--force") {
		t.Errorf("done sin -Force no debe pasar --force:\n%s", log)
	}
	if !strings.Contains(stdout, "desmantelado") {
		t.Errorf("done no confirma el desmontaje:\n%s", stdout)
	}

	if _, _, code := f.run(t, bash, "scripts/axiom-worktree.sh", "done", "demo", "--force"); code != 0 {
		t.Fatalf("done --force salió con %d", code)
	}
	if !strings.Contains(f.logText(t), "--change demo --lane sdd --fetch --force") {
		t.Errorf("done --force no pasó --force a axiom:\n%s", f.logText(t))
	}
}

// Una rama creada fuera de `ensure` no está en el registro: `axiom branch status` no ve
// ninguna rama del cambio y `done` no retira nada. El envoltorio no debe darlo por
// desmantelado.
func TestScriptsAxiomWorktreeShellDoneWarnsWhenNoBranchExists(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)
	absent := demoChange(f, "inc/demo", "main", false)
	absent.Repositories[0].Branches[0].Exists = false
	f.writeJSON(t, "status.json", absent)

	stdout, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "done", "demo", "fix")
	if code != 0 {
		t.Fatalf("done salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if !strings.Contains(f.logText(t), "axiom branch done --cwd") {
		t.Errorf("done no lanzó `axiom branch done`:\n%s", f.logText(t))
	}
	if strings.Contains(stdout, "desmantelado") {
		t.Errorf("done anunció el desmontaje sin ninguna rama del cambio:\n%s", stdout)
	}
	for _, want := range []string{"nada que desmantelar", "a mano con git", "no se aplica a done"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("done no avisa %q:\n%s", want, stdout)
		}
	}
}

// Un cambio ODD (documento en odd/tasks/) debe registrarse en el carril `odd`: el
// envoltorio reenvía --lane a ensure, status y done, y rechaza un carril inválido.
func TestScriptsAxiomWorktreeShellForwardsLane(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)

	worktree := f.worktreePath("demo")
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "worktree", "add", "-q", "-b", "fix/demo", worktree, "main")
	f.writeJSON(t, "ensure.json", demoChange(f, "fix/demo", "main", true))
	f.writeJSON(t, "status.json", demoChange(f, "fix/demo", "main", true))

	for _, step := range []struct {
		verb string
		args []string
		want string
	}{
		{"new", []string{"fix", "--lane", "odd"}, `(?m)^axiom branch ensure --cwd \S*proj --change demo --lane odd --mode worktree --prefix fix --json$`},
		{"pr", []string{"--lane", "odd"}, `(?m)^axiom branch status --cwd \S*proj --change demo --lane odd --json$`},
		{"done", []string{"--lane=odd", "--force"}, `(?m)^axiom branch done --cwd \S*proj --change demo --lane odd --fetch --force$`},
	} {
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		args := append([]string{"scripts/axiom-worktree.sh", step.verb, "demo"}, step.args...)
		if stdout, stderr, code := f.run(t, bash, args...); code != 0 {
			t.Fatalf("%s --lane odd salió con %d\nstdout: %s\nstderr: %s", step.verb, code, stdout, stderr)
		}
		if !regexp.MustCompile(step.want).MatchString(f.logText(t)) {
			t.Errorf("%s --lane odd no reenvió --lane odd a axiom:\n%s", step.verb, f.logText(t))
		}
	}

	if _, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", "new", "demo", "--lane", "otro"); code == 0 || !strings.Contains(stderr, "Carril inválido") {
		t.Errorf("--lane otro debía rechazarse con «Carril inválido», salió con %d:\n%s", code, stderr)
	}
}

func TestScriptsAxiomWorktreeShellStopsWithoutAxiomBranch(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	bash := bashPath(t)
	f.env = append(f.env, "AXIOM_STUB_HELP_EXIT=1")

	for _, verb := range []string{"new", "pr", "done"} {
		_, stderr, code := f.run(t, bash, "scripts/axiom-worktree.sh", verb, "demo")
		if code == 0 {
			t.Errorf("%s debía terminar con error sin `axiom branch`", verb)
		}
		if !strings.Contains(stderr, "instala un `axiom` con `axiom branch` (`go install ./cmd/axiom`)") {
			t.Errorf("%s no explica cómo instalar `axiom branch`:\n%s", verb, stderr)
		}
	}
	for _, line := range strings.Split(f.logText(t), "\n") {
		if strings.HasPrefix(line, "axiom branch ensure") || strings.HasPrefix(line, "axiom branch done") {
			t.Errorf("el envoltorio lanzó %q sin comprobar `axiom branch --help`", line)
		}
	}
}

func powerShellPath(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		t.Skip("el envoltorio de PowerShell se prueba solo en Windows")
	}
	path, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skip("powershell.exe no está disponible")
	}
	return path
}

func powerShellArgs(script string, args ...string) []string {
	return append([]string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", script}, args...)
}

func TestScriptsAxiomWorktreePowerShellDrivesAxiomBranch(t *testing.T) {
	f := newWrapperFixture(t)
	f.installPowerShellStubs(t)
	powershell := powerShellPath(t)
	script := filepath.Join("scripts", "axiom-worktree.ps1")

	worktree := f.worktreePath("demo")
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "worktree", "add", "-q", "-b", "inc/demo", worktree, "main")
	f.writeJSON(t, "ensure.json", demoChange(f, "inc/demo", "main", true))
	f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "release", true))

	t.Run("new", func(t *testing.T) {
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "new", "demo", "-Prefix", "inc")...)
		if code != 0 {
			t.Fatalf("new salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if !strings.Contains(stdout, worktree) {
			t.Errorf("new no muestra la ruta del worktree %q:\n%s", worktree, stdout)
		}
		want := regexp.MustCompile(`(?m)^axiom branch ensure --cwd \S*proj --change demo --lane sdd --mode worktree --prefix inc --json\s*$`)
		if !want.MatchString(f.logText(t)) {
			t.Errorf("new no lanzó `axiom branch ensure --cwd <principal> --change demo --lane sdd --mode worktree --prefix inc --json`:\n%s", f.logText(t))
		}
	})

	t.Run("carril odd en new, pr y done", func(t *testing.T) {
		for _, step := range []struct {
			verb string
			args []string
			want string
		}{
			{"new", []string{"-Prefix", "fix"}, `(?m)^axiom branch ensure --cwd \S*proj --change demo --lane odd --mode worktree --prefix fix --json\s*$`},
			{"pr", nil, `(?m)^axiom branch status --cwd \S*proj --change demo --lane odd --json\s*$`},
			{"done", []string{"-Force"}, `(?m)^axiom branch done --cwd \S*proj --change demo --lane odd --fetch --force\s*$`},
		} {
			if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			args := append([]string{step.verb, "demo", "-Lane", "odd"}, step.args...)
			if stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, args...)...); code != 0 {
				t.Fatalf("%s -Lane odd salió con %d\nstdout: %s\nstderr: %s", step.verb, code, stdout, stderr)
			}
			if !regexp.MustCompile(step.want).MatchString(f.logText(t)) {
				t.Errorf("%s -Lane odd no reenvió --lane odd a axiom:\n%s", step.verb, f.logText(t))
			}
		}
	})

	t.Run("carril inválido", func(t *testing.T) {
		if _, _, code := f.run(t, powershell, powerShellArgs(script, "new", "demo", "-Lane", "otro")...); code == 0 {
			t.Error("-Lane otro debía rechazarse")
		}
	})

	t.Run("pr", func(t *testing.T) {
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "pr", "demo")...)
		if code != 0 {
			t.Fatalf("pr salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if !strings.Contains(f.logText(t), "--base release --head inc/demo") {
			t.Errorf("pr no tomó la base de prTarget (release):\n%s", f.logText(t))
		}
		// Sin etiqueta: el único check de PR Validation mira el autor, y etiquetar
		// al crear lanzaría un segundo run por el evento `labeled`.
		if strings.Contains(f.logText(t), "--label") {
			t.Errorf("pr no debe etiquetar el PR:\n%s", f.logText(t))
		}
		if got := f.git(t, f.remote, "branch", "--list", "inc/demo"); !strings.Contains(got, "inc/demo") {
			t.Errorf("pr no publicó la rama en origin:\n%s", got)
		}
		if !strings.Contains(stdout, "se omite la comprobación previa") {
			t.Errorf("pr no avisó de que la rama no trae scripts/pre-pr-check.sh:\n%s", stdout)
		}
	})

	// La comprobación previa se ejecuta con el Git Bash de Git for Windows: la marca
	// del script en la salida prueba que se encontró y se lanzó.
	t.Run("pr con la comprobación previa en rojo", func(t *testing.T) {
		f.commitPrePRCheck(t, worktree, prePRCheckRed)
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "pr", "demo")...)
		if code == 0 || !strings.Contains(stdout+stderr, "PRECHECK-ROJO") || !strings.Contains(stdout, "La comprobación previa falló") {
			t.Fatalf("pr debía parar con la comprobación previa en rojo, salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if strings.Contains(f.logText(t), "gh pr create") {
			t.Error("pr abrió un PR con la comprobación previa en rojo")
		}
		if f.git(t, f.remote, "rev-parse", "inc/demo") == f.git(t, worktree, "rev-parse", "HEAD") {
			t.Error("pr subió la rama con la comprobación previa en rojo")
		}
	})

	t.Run("pr con la comprobación previa en verde", func(t *testing.T) {
		f.commitPrePRCheck(t, worktree, prePRCheckGreen)
		if err := os.Remove(f.log); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "pr", "demo")...)
		if code != 0 {
			t.Fatalf("pr salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		log := f.logText(t)
		if check, create := strings.Index(log, "pre-pr-check"), strings.Index(log, "gh pr create"); check < 0 || create < check {
			t.Errorf("pr no ejecutó la comprobación previa antes de crear el PR:\n%s", log)
		}
		if f.git(t, f.remote, "rev-parse", "inc/demo") != f.git(t, worktree, "rev-parse", "HEAD") {
			t.Error("pr no subió la rama con la comprobación previa en verde")
		}
	})

	t.Run("done", func(t *testing.T) {
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "done", "demo", "-Force")...)
		if code != 0 {
			t.Fatalf("done salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if !regexp.MustCompile(`(?m)^axiom branch done --cwd \S*proj --change demo --lane sdd --fetch --force\s*$`).MatchString(f.logText(t)) {
			t.Errorf("done no lanzó `axiom branch done --cwd <principal> --change demo --lane sdd --fetch --force`:\n%s", f.logText(t))
		}
		if !strings.Contains(stdout, "desmantelado") {
			t.Errorf("done no confirma el desmontaje:\n%s", stdout)
		}
	})

	t.Run("done sin ninguna rama del cambio", func(t *testing.T) {
		absent := demoChange(f, "inc/demo", "main", false)
		absent.Repositories[0].Branches[0].Exists = false
		f.writeJSON(t, "status.json", absent)
		defer f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "release", true))

		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "done", "demo", "-Prefix", "fix")...)
		if code != 0 {
			t.Fatalf("done salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		if strings.Contains(stdout, "desmantelado") {
			t.Errorf("done anunció el desmontaje sin ninguna rama del cambio:\n%s", stdout)
		}
		// Con tildes a propósito: el script lleva BOM y PowerShell 5.1 debe mostrarlas bien.
		for _, want := range []string{"no había nada que desmantelar", "a mano con git", "-Prefix no se aplica a done", "escribió 'ensure'"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("done no avisa %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("sin axiom branch", func(t *testing.T) {
		f.env = append(f.env, "AXIOM_STUB_HELP_EXIT=1")
		stdout, stderr, code := f.run(t, powershell, powerShellArgs(script, "new", "demo")...)
		if code == 0 {
			t.Fatal("new debía terminar con error sin `axiom branch`")
		}
		if !strings.Contains(stdout+stderr, "instala un `axiom` con `axiom branch` (`go install ./cmd/axiom`)") {
			t.Errorf("new no explica cómo instalar `axiom branch`:\n%s%s", stdout, stderr)
		}
	})
}

// behindIntegration deja el checkout principal en `branch` con su origin/<branch>
// un commit por delante: tras `done`, solo un fast-forward de esa rama lo alcanza.
// Devuelve el commit que debe tener la rama local al terminar.
func (f *wrapperFixture) behindIntegration(t *testing.T, branch string) string {
	t.Helper()
	if branch != "main" {
		f.git(t, f.proj, "checkout", "-q", "-b", branch)
		f.git(t, f.proj, "push", "-q", "origin", branch)
	}
	if err := os.WriteFile(filepath.Join(f.proj, "ahead.txt"), []byte(branch+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "add", "ahead.txt")
	f.git(t, f.proj, "commit", "-q", "-m", "ahead")
	f.git(t, f.proj, "push", "-q", "origin", branch)
	tip := f.git(t, f.proj, "rev-parse", "HEAD")
	f.git(t, f.proj, "reset", "-q", "--hard", "HEAD~1")
	if got := f.git(t, f.proj, "rev-parse", "HEAD"); got == tip {
		t.Fatal("la rama local no quedó por detrás de origin")
	}
	return tip
}

// RF-BRA-25: `done` avanza la rama de integración que declara `axiom branch status`
// y cae en `main` cuando el JSON no la trae.
func TestScriptsAxiomWorktreeDoneSyncsTheResolvedIntegrationBranch(t *testing.T) {
	type runner func(t *testing.T, f *wrapperFixture) (string, string, int)
	shell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		f.installBashStubs(t)
		return f.run(t, bashPath(t), "scripts/axiom-worktree.sh", "done", "demo")
	}
	powershell := func(t *testing.T, f *wrapperFixture) (string, string, int) {
		f.installPowerShellStubs(t)
		return f.run(t, powerShellPath(t), powerShellArgs(filepath.Join("scripts", "axiom-worktree.ps1"), "done", "demo")...)
	}

	for name, run := range map[string]runner{"sh": shell, "ps1": powershell} {
		for _, tc := range []struct{ label, integration, declared string }{
			{"develop declarada", "develop", "develop"},
			{"sin el campo rige main", "main", ""},
		} {
			t.Run(name+"/"+tc.label, func(t *testing.T) {
				f := newWrapperFixture(t)
				tip := f.behindIntegration(t, tc.integration)
				status := demoChange(f, "inc/demo", "main", false)
				status.Repositories[0].IntegrationBranch = tc.declared
				f.writeJSON(t, "status.json", status)

				stdout, stderr, code := run(t, f)
				if code != 0 {
					t.Fatalf("done salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
				}
				if got := f.git(t, f.proj, "rev-parse", "HEAD"); got != tip {
					t.Errorf("done no avanzó %s con fast-forward: HEAD=%s, esperado %s\n%s", tc.integration, got, tip, stdout)
				}
			})
		}
	}

	t.Run("sh/fuera de la integración no toca la rama", func(t *testing.T) {
		f := newWrapperFixture(t)
		tip := f.behindIntegration(t, "main")
		status := demoChange(f, "inc/demo", "main", false)
		status.Repositories[0].IntegrationBranch = "develop"
		f.writeJSON(t, "status.json", status)

		if _, stderr, code := shell(t, f); code != 0 {
			t.Fatalf("done salió con %d\nstderr: %s", code, stderr)
		}
		if got := f.git(t, f.proj, "rev-parse", "HEAD"); got == tip {
			t.Error("done avanzó main aunque la integración declarada es develop")
		}
	})
}

// RF-BRA-25: `pr` toma la base de prTarget, también cuando es la rama principal de la
// segunda etapa.
func TestScriptsAxiomWorktreePrTargetsTheMainBranchOfTheSecondStage(t *testing.T) {
	f := newWrapperFixture(t)
	f.installBashStubs(t)
	worktree := f.worktreePath("demo")
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		t.Fatal(err)
	}
	f.git(t, f.proj, "worktree", "add", "-q", "-b", "inc/demo", worktree, "main")
	f.writeJSON(t, "status.json", demoChange(f, "inc/demo", "master", true))

	if stdout, stderr, code := f.run(t, bashPath(t), "scripts/axiom-worktree.sh", "pr", "demo"); code != 0 {
		t.Fatalf("pr salió con %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
	}
	if !strings.Contains(f.logText(t), "--base master --head inc/demo") {
		t.Errorf("pr no tomó la base de prTarget (master):\n%s", f.logText(t))
	}
}
