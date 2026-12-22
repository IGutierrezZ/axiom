package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/claude"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/codex"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/gemini"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/opencode"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/qwen"
	"github.com/IGutierrezZ/axiom/v4/internal/gitidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	runtimeopencode "github.com/IGutierrezZ/axiom/v4/internal/opencode"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/testenv"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// TestMain overrides verifyEngramVersion and probeEngramProtocolFlag with
// hermetic fakes for the whole internal/cli test binary, so pre-existing
// tests never depend on a real installed engram binary being present (or
// absent) on the machine running `go test`. Individual tests that need to
// exercise the new Decision 1 version-gate / Decision 4 probe behavior
// override these vars locally (save/restore), the same pattern already used
// for cmdLookPath elsewhere in this package.
//
// Defaults intentionally mirror "engram not verifiable": empty version
// (falls back to the full protocol section, matching pre-change behavior)
// and an unsupported --protocol flag (omit it, matching pre-change setup
// invocations exactly — see the exact-argv assertions in
// run_integration_test.go).
//
// It does the same for claude/opencode/gemini/qwen's own
// LookPathOverride: since axiom never installs a
// missing agent runtime, the many tests in this
// package whose real target is protocol forwarding, engram provisioning,
// workspace resolution, or config injection — not install/detection
// behavior — used to pass only because those binaries happened to be on the
// developer's PATH, which is exactly the kind of accidental dependency this
// guards against.
// Defaulting them to "present" here makes that accidental dependency an
// intentional, hermetic one; tests that must exercise a genuine absence (the
// refusal itself) override the relevant package's LookPathOverride back to
// missing locally, the same save/restore pattern as everywhere else — see
// e.g. TestRunInstallRefusesMissingOpenCodeInsteadOfInstalling,
// and TestAgentInstallStepRefusesMissingCodexInsteadOfInstalling for that opposite,
// deliberately-kept case.
//
// resolveActorIdentity (capacidad change-actor-identity) se fija a una identidad
// determinista: sin ello, cada prueba existente de `seal` y de `gate record` lanzaría
// git y su resultado dependería de la configuración git de la máquina. Las pruebas que
// necesitan otra identidad, o la resolución real, la sustituyen localmente con
// stubActorIdentity y useRealActorIdentity.
func TestMain(m *testing.M) {
	resolveActorIdentity = func(context.Context, string) gitidentity.Identity {
		return gitidentity.New("Prueba Axiom", "prueba@ejemplo.invalid")
	}
	// Ceiling for the upward planning-home discovery (inc-24, R29): a marker
	// (`.axiom-workspace`, `axiom.yaml`, `openspec/`) in an ancestor of the
	// system temp directory, for instance in a developer's home directory,
	// must not change what the tests resolve.
	workspace.DiscoveryCeilingOverride = []string{os.TempDir()}
	// Los agentes se dan por detectados: la mayoría de las pruebas ejerce la inyección, no
	// la detección. Las que prueban la regla la restauran (realAgentDetection).
	agents.DetectedOverride = func(model.AgentID, string) bool { return true }
	runtimeopencode.VersionRunnerOverride = func(context.Context, runtimeopencode.Command) (runtimeopencode.CommandOutput, error) {
		return runtimeopencode.CommandOutput{Stdout: []byte("1.18.30")}, nil
	}
	// La comprobación del runtime GPT-5.6 de Codex ejecuta `codex --version` por su
	// propia frontera de ejecución, al margen de todo LookPathOverride. Se fija una
	// versión admitida para que un codex ausente, roto o antiguo en la máquina no
	// decida estas pruebas; las que ejercen el requisito fijan su propia sonda.
	_ = codex.SetRuntimeVersionCommandForTest("codex-cli "+codex.MinimumGPT56RuntimeVersion, nil)
	// Subprocess stand-in (#4434 regression): re-executed with the CLI
	// arguments of an emitted continuation command, this test binary must
	// run the real CLI dispatch (flag parsing, agent selection, sync
	// execution), not the test harness below -- which would swap HOME out
	// from under the captured environment the continuation was emitted
	// against. The same LookPath stubs as the harness keep agent discovery
	// hermetic.
	if os.Getenv("AXIOM_TEST_CLI_STANDIN") == "1" {
		if err := os.Unsetenv("AXIOM_CHANNEL"); err != nil {
			panic(err)
		}
		agentPresent := func(name string) (string, error) { return "/usr/local/bin/" + name, nil }
		claude.LookPathOverride = agentPresent
		opencode.LookPathOverride = agentPresent
		gemini.LookPathOverride = agentPresent
		qwen.LookPathOverride = agentPresent
		// The same routing app.RunArgs performs for the sync subcommand
		// (internal/app/app.go: cli.RunSync(args[1:]) -- it cannot be imported
		// here without an import cycle): strip the verb, reject anything else,
		// and run the real flag parsing and sync execution.
		args := os.Args[1:]
		if len(args) == 0 || args[0] != "sync" {
			fmt.Fprintf(os.Stderr, "stand-in: unsupported CLI arguments %q\n", args)
			os.Exit(1)
		}
		if _, err := RunSync(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if err := os.Unsetenv("AXIOM_CHANNEL"); err != nil {
		panic(err)
	}
	// testenv.IsolateGit fija el HOME aislado (HOME y USERPROFILE) y el entorno de git
	// una sola vez para todo el binario: los helpers isolate*Git ya no llaman a
	// t.Setenv y las pruebas que solo los usan pueden marcarse con t.Parallel().
	_, cleanupGit, err := testenv.IsolateGit("cli")
	if err != nil {
		panic(err)
	}
	testHome := os.Getenv("HOME")
	// El arnés trabaja en el ámbito global sobre el HOME aislado sin pasar --scope
	// en cada llamada; en producción la variable ya no elige el ámbito global.
	ScopeEnvGlobalOverride = true
	if err := os.Setenv(ScopeAxiomEnvVar, string(ScopeGlobal)); err != nil {
		panic(err)
	}
	// This binary is a Go test binary, so system.userPathRunningInGoTest already
	// blocks persistent user PATH writes in-process; the variable is exported so
	// any real axiom binary a test runs as a subprocess inherits the opt-out
	// instead of writing the developer's real HKCU\Environment PATH.
	if err := os.Setenv(system.NoPersistentPathEnvVar, "1"); err != nil {
		panic(err)
	}
	// Keep the other home-like locations inside the sandbox as well: the
	// Windows agent adapters read LOCALAPPDATA/APPDATA. A developer's own
	// AXIOM_STATE_DIR is cleared (not pinned to one shared directory) so state
	// keeps following the HOME each test injects, as system.AxiomDir intends.
	if err := os.Unsetenv(system.EnvStateDirAxiom); err != nil {
		panic(err)
	}
	for key, value := range map[string]string{
		"LOCALAPPDATA": filepath.Join(testHome, "AppData", "Local"),
		"APPDATA":      filepath.Join(testHome, "AppData", "Roaming"),
	} {
		if err := os.Setenv(key, value); err != nil {
			panic(err)
		}
	}

	verifyEngramVersion = func() (string, error) {
		return "", errors.New("engram version not available in tests")
	}
	probeEngramProtocolFlag = func(context.Context) (string, error) {
		return "", errors.New("engram setup --help not available in tests")
	}

	agentPresent := func(name string) (string, error) { return "/usr/local/bin/" + name, nil }
	claude.LookPathOverride = agentPresent
	opencode.LookPathOverride = agentPresent
	gemini.LookPathOverride = agentPresent
	qwen.LookPathOverride = agentPresent

	code := m.Run()
	cleanupGit()
	os.Exit(code)
}
