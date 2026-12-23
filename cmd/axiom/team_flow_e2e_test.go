package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/app"
	"github.com/IGutierrezZ/axiom/v4/internal/cli"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/testenv"
)

// Prueba de punta a punta del recorrido de un equipo nuevo: `init`, `sync --agent
// claude-code`, un cambio SDD sellado con sus cuatro puertas e integrado en la spec viva,
// un cambio ODD con `## Spec viva` integrado con `archive integrate --odd` y, al final,
// `archive check-ids`. Corre en proceso con los mismos despachadores que `main` (sin
// compilar el binario), sobre un repositorio temporal, con HOME y git aislados, sin red y
// sin remoto: cada orden lee lo que dejó la anterior. Vive en este paquete y no en `e2e/`
// porque `init`, `sdd` y `archive` solo se despachan aquí (`initCommand`, `runSDD`,
// `runArchive`). Todos los textos son inventados.

const (
	teamSDDChange  = "alta-clientes"
	teamODDFeature = "exportar-informes"
	teamActor      = "responsable"
)

const teamSDDDelta = `## ADDED Requirements

### Requirement: Alta de cliente (prov:a:1)

El sistema DEBE dar de alta un cliente con su nombre y su correo.

#### Scenario: Alta correcta

- GIVEN un nombre y un correo válidos
- WHEN se pide el alta
- THEN el cliente queda registrado
`

const teamODDDoc = `# ODD · exportar-informes

Cubre: prov:b:1

## Objetivo

Exportar los informes de clientes.

## Tareas

- [x] T1 Exportación en CSV

## Spec viva

### Capacidad: informes

` + "```openspec" + `
## ADDED Requirements

### Requirement: Exportación de informes (prov:b:1)

El sistema DEBE exportar el informe de clientes en CSV.

#### Scenario: Exportación correcta

- GIVEN clientes registrados
- WHEN se pide la exportación
- THEN se obtiene un CSV con una fila por cliente
` + "```" + `
`

// teamFlow es el repositorio del equipo y el HOME aislado en el que trabaja.
type teamFlow struct {
	repo string
	home string
}

func TestNewTeamFlowEndToEnd(t *testing.T) {
	testenv.RequireGit(t)
	started := time.Now()
	f := newTeamFlow(t)

	f.initAndSync(t)
	f.sddChange(t)
	f.oddChange(t)

	f.ok(t, "archive check-ids", runArchive([]string{"check-ids", "--path", f.repo}, &bytes.Buffer{}, &bytes.Buffer{}))
	t.Logf("recorrido completo en %s", time.Since(started).Round(time.Millisecond))
}

// newTeamFlow aísla HOME, la configuración de git y la autoactualización, y crea un
// repositorio con un primer commit en main.
func newTeamFlow(t *testing.T) *teamFlow {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	repo := filepath.Join(root, "equipo")
	// La carpeta de Claude Code lo da por detectado: axiom sync solo configura agentes del equipo.
	for _, dir := range []string{home, filepath.Join(home, ".claude"), repo} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	gitConfig := filepath.Join(home, "gitconfig")
	// Con la identidad en el gitconfig, el sello y las puertas registran al autor de prueba.
	identity := "[user]\n\tname = " + testenv.GitAuthorName + "\n\temail = " + testenv.GitAuthorEmail + "\n"
	if err := os.WriteFile(gitConfig, []byte(testenv.GitConfig+identity), 0o644); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"HOME":                        home,
		"USERPROFILE":                 home,
		"XDG_CONFIG_HOME":             filepath.Join(home, ".config"),
		"XDG_DATA_HOME":               filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME":              filepath.Join(home, ".local", "state"),
		"XDG_CACHE_HOME":              filepath.Join(home, ".cache"),
		"LOCALAPPDATA":                filepath.Join(home, "AppData", "Local"),
		"APPDATA":                     filepath.Join(home, "AppData", "Roaming"),
		"GIT_CONFIG_GLOBAL":           gitConfig,
		"GIT_CONFIG_NOSYSTEM":         "1",
		"GIT_AUTHOR_NAME":             testenv.GitAuthorName,
		"GIT_AUTHOR_EMAIL":            testenv.GitAuthorEmail,
		"GIT_COMMITTER_NAME":          testenv.GitAuthorName,
		"GIT_COMMITTER_EMAIL":         testenv.GitAuthorEmail,
		"GIT_TERMINAL_PROMPT":         "0",
		"AXIOM_NO_SELF_UPDATE":        "1",
		system.NoPersistentPathEnvVar: "1",
	} {
		t.Setenv(key, value)
	}
	t.Setenv(system.EnvStateDirAxiom, "")
	if err := os.Unsetenv(system.EnvStateDirAxiom); err != nil {
		t.Fatal(err)
	}

	testenv.Git(t, repo, "init", "-q", "--initial-branch=main")
	writeTeamFile(t, filepath.Join(repo, "README.md"), "# Equipo\n")
	testenv.Git(t, repo, "add", "-A")
	testenv.Git(t, repo, "commit", "-q", "-m", "chore: primer commit")
	return &teamFlow{repo: repo, home: home}
}

// initAndSync inicializa el proyecto en el hub aislado y sincroniza Claude Code en él.
func (f *teamFlow) initAndSync(t *testing.T) {
	t.Helper()
	f.ok(t, "init", initCommand([]string{"--path", f.repo, "--name", "Equipo", "--worktree-mode", "in_place"}, &bytes.Buffer{}, &bytes.Buffer{}))
	requireTeamFile(t, filepath.Join(f.repo, "axiom.yaml"))
	hubCatalog := filepath.Join(system.AxiomDir(f.home), "workspaces.json")
	if catalog := readTeamFile(t, hubCatalog); !strings.Contains(catalog, filepath.Base(f.repo)) {
		t.Fatalf("el hub aislado no registra el proyecto:\n%s", catalog)
	}

	var out bytes.Buffer
	if err := app.RunArgsFrom([]string{"sync", "--agent", "claude-code"}, &out, f.repo); err != nil {
		t.Fatalf("sync --agent claude-code: %v\n%s", err, out.String())
	}
	for _, managed := range []string{".claude/CLAUDE.md", ".claude/settings.json", ".claude/skills/sdd-apply/PHASE.md", ".mcp.json"} {
		requireTeamFile(t, filepath.Join(f.repo, filepath.FromSlash(managed)))
	}
	f.commit(t, "chore: inicializar axiom y sincronizar claude code")
}

// sddChange recorre un cambio SDD: rama, sello, artefactos, las cuatro puertas aprobadas,
// fusión en main, rama de archivado e integración en la spec viva.
func (f *teamFlow) sddChange(t *testing.T) {
	t.Helper()
	f.ensure(t, "--change", teamSDDChange)
	featureBranch := f.branch(t)
	f.sdd(t, "kickoff", "seal", "--cwd", f.repo, "--change", teamSDDChange, "--execution-style", "checkpointed", "--handoff-policy", "none", "--explainer-html", "no")

	change := filepath.Join(f.repo, "openspec", "changes", teamSDDChange)
	requireTeamFile(t, filepath.Join(change, "kickoff.yaml"))
	writeTeamFile(t, filepath.Join(change, "proposal.md"), "# Propuesta: alta de clientes\n\nDar de alta clientes.\n")
	writeTeamFile(t, filepath.Join(change, "specs", "clientes", "spec.md"), teamSDDDelta)
	f.gate(t, "spec")
	writeTeamFile(t, filepath.Join(change, "design.md"), "# Diseño: alta de clientes\n\nUn servicio de alta.\n")
	f.gate(t, "design")
	writeTeamFile(t, filepath.Join(change, "tasks.md"), "# Tareas\n\n- [x] 1.1 Servicio de alta\n  Cubre: prov:a:1\n")
	f.gate(t, "tasks")
	f.gate(t, "role-apply:fullstack")
	ledger, err := kickoff.LoadGates(change)
	if err != nil {
		t.Fatalf("leer gates.yaml: %v", err)
	}
	want := []kickoff.GateKey{kickoff.GateSpec, kickoff.GateDesign, kickoff.GateTasks, kickoff.RoleApplyGate("fullstack")}
	if len(ledger.Records) != len(want) {
		t.Fatalf("gates.yaml = %+v, quería las puertas %v", ledger.Records, want)
	}
	for i, record := range ledger.Records {
		if record.Gate != want[i] || record.Decision != kickoff.DecisionApproved || record.ArtifactDigest == "" {
			t.Errorf("puerta %d = %+v, quería %s aprobada con el resumen de su artefacto", i, record, want[i])
		}
	}
	f.commit(t, "feat: alta de clientes")

	f.merge(t, featureBranch)
	f.ensure(t, "--change", teamSDDChange, "--archive")
	f.sdd(t, "archive-integrate", "--cwd", f.repo, "--change", teamSDDChange)
	spec := readTeamFile(t, filepath.Join(f.repo, "openspec", "specs", "clientes", "spec.md"))
	if !strings.Contains(spec, "Alta de cliente (REQ-") || strings.Contains(spec, "prov:") {
		t.Fatalf("la spec viva debe llevar el requisito con su número definitivo:\n%s", spec)
	}
	f.commit(t, "docs(openspec): integrar alta-clientes en la spec viva")
	f.merge(t, f.branch(t))
}

// oddChange recorre un cambio ODD: rama del carril odd, documento con `## Spec viva` e
// integración con `archive integrate --odd`.
func (f *teamFlow) oddChange(t *testing.T) {
	t.Helper()
	f.ensure(t, "--lane", "odd", "--change", teamODDFeature)
	doc := filepath.Join(f.repo, "odd", "tasks", teamODDFeature+".md")
	writeTeamFile(t, doc, teamODDDoc)
	f.commit(t, "docs(odd): exportar-informes")

	f.ok(t, "archive integrate --odd", runArchive([]string{"integrate", "--odd", teamODDFeature, "--path", f.repo}, &bytes.Buffer{}, &bytes.Buffer{}))
	spec := readTeamFile(t, filepath.Join(f.repo, "openspec", "specs", "informes", "spec.md"))
	if !strings.Contains(spec, "Exportación de informes (REQ-") || strings.Contains(spec, "prov:") {
		t.Fatalf("la spec viva debe llevar el requisito ODD con su número definitivo:\n%s", spec)
	}
	if rewritten := readTeamFile(t, doc); strings.Contains(rewritten, "Cubre: prov:") || !strings.Contains(rewritten, "Exportación de informes (REQ-") || !strings.Contains(rewritten, "## Identificadores asignados") {
		t.Fatalf("el documento ODD debe citar el número definitivo y su traza:\n%s", rewritten)
	}
	f.commit(t, "docs(openspec): integrar exportar-informes en la spec viva")
	f.merge(t, f.branch(t))
}

func (f *teamFlow) ensure(t *testing.T, args ...string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	full := append([]string{"ensure", "--cwd", f.repo, "--mode", "in_place", "--json"}, args...)
	if code := cli.RunBranch(full, &stdout, &stderr); code != 0 {
		t.Fatalf("branch %s: código %d\n%s\n%s", strings.Join(full, " "), code, stdout.String(), stderr.String())
	}
}

func (f *teamFlow) gate(t *testing.T, gate string) {
	t.Helper()
	f.sdd(t, "gate", "record", "--cwd", f.repo, "--change", teamSDDChange, "--gate", gate, "--decision", "approved", "--actor", teamActor)
}

func (f *teamFlow) sdd(t *testing.T, args ...string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := runSDD(args, &stdout, &stderr); code != 0 {
		t.Fatalf("sdd %s: código %d\n%s\n%s", strings.Join(args, " "), code, stdout.String(), stderr.String())
	}
}

func (f *teamFlow) ok(t *testing.T, step string, code int) {
	t.Helper()
	if code != 0 {
		t.Fatalf("%s: código %d", step, code)
	}
}

func (f *teamFlow) branch(t *testing.T) string {
	t.Helper()
	return testenv.Git(t, f.repo, "branch", "--show-current")
}

// commit confirma todo lo pendiente: el modo in_place exige un árbol limpio para cambiar
// de rama.
func (f *teamFlow) commit(t *testing.T, message string) {
	t.Helper()
	testenv.Git(t, f.repo, "add", "-A")
	if status := testenv.Git(t, f.repo, "status", "--porcelain"); status == "" {
		return
	}
	testenv.Git(t, f.repo, "commit", "-q", "-m", message)
}

// merge fusiona la rama en main con un commit de fusión, como una PR aprobada.
func (f *teamFlow) merge(t *testing.T, branch string) {
	t.Helper()
	testenv.Git(t, f.repo, "switch", "-q", "main")
	testenv.Git(t, f.repo, "merge", "-q", "--no-ff", "--no-edit", branch)
}

func writeTeamFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTeamFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer %s: %v", path, err)
	}
	return string(data)
}

func requireTeamFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("falta %s: %v", path, err)
	}
}
