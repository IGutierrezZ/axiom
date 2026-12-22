package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/testenv"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// sandboxHome is the throwaway home directory every test in this package runs
// under. It is empty only if TestMain did not run.
var sandboxHome string

// TestMain keeps the dashboard test binary away from the machine it runs on.
//
// The service resolves os.UserHomeDir for the hub catalog, backups, the
// doctor, the skills index mirror and the install state, and several handlers
// reach tools that write outside the process (sync, upgrade, codegraph). Pointing
// HOME/USERPROFILE at a throwaway directory for the whole binary — the same
// pattern as internal/app and internal/cli — makes
// those paths hermetic even for a test that forgets to isolate itself.
// AXIOM_NO_PERSISTENT_PATH keeps any real axiom binary a test starts as a
// subprocess (not a Go test binary, so it bypasses the in-process guard) from
// writing the developer's real user PATH.
//
// Tests that run a side-effecting flow (sync, upgrade)
// must also use a t.TempDir() project and, where the production code shells out,
// the package seams (runAppArgsFn, upgradeSequenceReportFn) or a stand-in binary
// on PATH, so nothing is written to the repository checkout either. The
// repository guard (repo_guard_test.go) fails the run if any of them still does.
func TestMain(m *testing.M) {
	os.Exit(runTests(m))
}

func runTests(m *testing.M) int {
	// testenv.IsolateGit fija el HOME aislado y el entorno de git una sola vez, de modo
	// que las pruebas con git no necesitan t.Setenv y pueden marcarse con t.Parallel().
	// Siguen en serie las que fijan entorno, cambian de directorio, sustituyen una
	// variable del paquete (los seams *Fn, installAdapters, discoverOpenCodeCatalog,
	// relaunchDelay) o escriben preferencias en el hub compartido (setWorktreePrefs).
	_, cleanup, err := testenv.IsolateGit("dashboard")
	if err != nil {
		fmt.Fprintf(os.Stderr, "dashboard tests: %v\n", err)
		return 1
	}
	defer cleanup()
	home := os.Getenv("HOME")

	for key, value := range map[string]string{
		"LOCALAPPDATA":                filepath.Join(home, "AppData", "Local"),
		"APPDATA":                     filepath.Join(home, "AppData", "Roaming"),
		"XDG_CACHE_HOME":              filepath.Join(home, ".cache"),
		system.NoPersistentPathEnvVar: "1",
	} {
		if err := os.Setenv(key, value); err != nil {
			fmt.Fprintf(os.Stderr, "dashboard tests: set %s: %v\n", key, err)
			return 1
		}
	}
	// A developer's own AXIOM_STATE_DIR is cleared, not pinned to one shared
	// directory: system.AxiomDir must keep following the sandbox home.
	if err := os.Unsetenv(system.EnvStateDirAxiom); err != nil {
		fmt.Fprintf(os.Stderr, "dashboard tests: unset %s: %v\n", system.EnvStateDirAxiom, err)
		return 1
	}
	sandboxHome = home
	// El techo del descubrimiento ascendente de workspace.Locate es el directorio
	// temporal: un marcador (`.axiom-workspace`, `axiom.yaml` u `openspec/`) en un
	// ancestro de ese directorio no puede alterar el resultado de las pruebas (R29).
	workspace.DiscoveryCeilingOverride = []string{os.TempDir()}
	// La versión instalada se lee ejecutando el binario que lanzaría un reinicio, que
	// en las pruebas es el propio binario de pruebas: se sustituye por una sonda que
	// no lee nada (las pruebas que la necesitan inyectan la suya en el comprobador).
	installedVersionFn = noInstalledVersion

	// Los agentes se dan por detectados, también en la CLI real que ejecutan las pruebas;
	// las que prueban la detección la fijan (stubDetectAgents).
	agents.DetectedOverride = func(model.AgentID, string) bool { return true }

	guard := newRepoGuard()
	// Las órdenes de la CLI que cmd/axiom inyecta en producción.
	SetCommands(cliCommands())
	code := m.Run()
	if report := guard.changes(); report != "" {
		fmt.Fprintln(os.Stderr, report)
		if code == 0 {
			code = 1
		}
	}
	return code
}

// TestSandboxHomeIsInForce pins the TestMain contract: if the sandbox is ever
// dropped, the package would silently go back to touching the real home.
func TestSandboxHomeIsInForce(t *testing.T) {
	if sandboxHome == "" {
		t.Fatal("sandboxHome está vacío: TestMain no aisló el HOME del paquete")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("os.UserHomeDir() falló: %v", err)
	}
	sandboxInfo, err := os.Stat(sandboxHome)
	if err != nil {
		t.Fatalf("Stat(%s): %v", sandboxHome, err)
	}
	homeInfo, err := os.Stat(home)
	if err != nil {
		t.Fatalf("Stat(%s): %v", home, err)
	}
	if !os.SameFile(sandboxInfo, homeInfo) {
		t.Errorf("os.UserHomeDir() = %s, want the sandbox home %s", home, sandboxHome)
	}
}
