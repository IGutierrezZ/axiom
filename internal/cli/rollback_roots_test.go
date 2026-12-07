package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
	opencodeactivation "github.com/IGutierrezZ/axiom/v4/internal/opencode"
)

func TestRollbackRootsAddTheAxiomLauncherDirOnlyWhenStateDirIsOutsideHome(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()

	t.Setenv("AXIOM_STATE_DIR", "")
	if got := rollbackRoots(home, workspace, nil); !slices.Equal(got, []string{home, workspace}) {
		t.Fatalf("rollbackRoots() sin AXIOM_STATE_DIR = %v, want home y workspace", got)
	}

	stateDir := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", stateDir)
	want := []string{home, workspace, filepath.Join(stateDir, "bin")}
	if got := rollbackRoots(home, workspace, nil); !slices.Equal(got, want) {
		t.Fatalf("rollbackRoots() con AXIOM_STATE_DIR fuera de home = %v, want %v", got, want)
	}
}

// TestRollbackRestoresTheOpenCodeLauncherUnderAnAxiomStateDirOutsideHome reproduce un
// install que falla después de escribir el lanzador de OpenCode cuando
// AXIOM_STATE_DIR apunta fuera de HOME: el rollback debe restaurarlo, y una ruta que
// no cuelga de ninguna raíz sigue rechazándose.
func TestRollbackRestoresTheOpenCodeLauncherUnderAnAxiomStateDirOutsideHome(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	stateDir := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", stateDir)

	launcher := opencodeactivation.LauncherPaths(home, runtime.GOOS)[0]
	if !strings.HasPrefix(launcher, stateDir) {
		t.Fatalf("el lanzador %q debe vivir bajo AXIOM_STATE_DIR %q", launcher, stateDir)
	}
	if err := os.MkdirAll(filepath.Dir(launcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(launcher, []byte("original\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest, err := backup.NewSnapshotter().Create(filepath.Join(t.TempDir(), "snapshot"), []string{launcher})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(launcher, []byte("escrito por el install fallido\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	step := rollbackRestoreStep{id: "apply:rollback-restore", state: &runtimeState{manifest: manifest}, homeDir: home, workspaceDir: workspace}
	if err := step.Rollback(); err != nil {
		t.Fatalf("Rollback() error = %v", err)
	}
	if got, err := os.ReadFile(launcher); err != nil || string(got) != "original\n" {
		t.Fatalf("lanzador tras el rollback = %q, %v; want el original", got, err)
	}

	outside := filepath.Join(t.TempDir(), "fuera.json")
	rejected := rollbackRestoreStep{
		id:           "apply:rollback-restore",
		state:        &runtimeState{manifest: backup.Manifest{Entries: []backup.ManifestEntry{{OriginalPath: outside, Existed: false}}}},
		homeDir:      home,
		workspaceDir: workspace,
	}
	if err := rejected.Rollback(); err == nil || !strings.Contains(err.Error(), "allowed root") {
		t.Fatalf("Rollback() con una ruta fuera de las raíces = %v, want rechazo por raíz no permitida", err)
	}
}

// TestRollbackRestoresAnEditorUserFolderUnderARedirectedAppData reproduce un install
// o sync que falla tras escribir en la carpeta User de VS Code con %APPDATA%
// redirigido fuera del perfil: el rollback la restaura con los destinos de su propio
// snapshot, y una carpeta vecina de %APPDATA% sigue rechazándose.
func TestRollbackRestoresAnEditorUserFolderUnderARedirectedAppData(t *testing.T) {
	original := backup.ConfigRootsGOOS
	backup.ConfigRootsGOOS = "windows"
	t.Cleanup(func() { backup.ConfigRootsGOOS = original })
	base := t.TempDir()
	home := filepath.Join(base, "home")
	appData := filepath.Join(base, "redirected", "Roaming")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", appData)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("COPILOT_HOME", "")
	t.Setenv("AXIOM_STATE_DIR", "")

	settings := filepath.Join(appData, "Code", "User", "settings.json")
	if err := rollbackAfterOverwrite(t, home, settings); err != nil {
		t.Fatalf("Rollback() = %v", err)
	}
	if got, err := os.ReadFile(settings); err != nil || string(got) != "original\n" {
		t.Fatalf("settings.json tras el rollback = %q, %v; want el original", got, err)
	}

	sibling := filepath.Join(appData, "Otra", "settings.json")
	if err := rollbackAfterOverwrite(t, home, sibling); err == nil || !strings.Contains(err.Error(), "allowed root") {
		t.Fatalf("Rollback() de una vecina de APPDATA = %v, want rechazo por raíz no permitida", err)
	}
}

// rollbackAfterOverwrite copia path en un snapshot, lo sobrescribe como un install
// fallido y ejecuta el rollback de ese snapshot.
func rollbackAfterOverwrite(t *testing.T, home, path string) error {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest, err := backup.NewSnapshotter().Create(filepath.Join(t.TempDir(), "snapshot"), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("escrito por el install fallido\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	step := rollbackRestoreStep{id: "apply:rollback-restore", state: &runtimeState{manifest: manifest}, homeDir: home, workspaceDir: t.TempDir()}
	return step.Rollback()
}

// TestRollbackRestoresTheCopilotHomeOutsideHome reproduce un install fallido tras
// escribir el mcp-config.json de Copilot con COPILOT_HOME fuera de home: el rollback
// lo restaura, y una carpeta vecina sigue rechazándose.
func TestRollbackRestoresTheCopilotHomeOutsideHome(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	copilotHome := filepath.Join(base, "copilot")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("COPILOT_HOME", copilotHome)
	t.Setenv("AXIOM_STATE_DIR", "")

	mcpConfig := filepath.Join(copilotHome, "mcp-config.json")
	if err := rollbackAfterOverwrite(t, home, mcpConfig); err != nil {
		t.Fatalf("Rollback() = %v", err)
	}
	if got, err := os.ReadFile(mcpConfig); err != nil || string(got) != "original\n" {
		t.Fatalf("mcp-config.json tras el rollback = %q, %v; want el original", got, err)
	}

	sibling := filepath.Join(base, "copilot-otra", "mcp-config.json")
	if err := rollbackAfterOverwrite(t, home, sibling); err == nil || !strings.Contains(err.Error(), "allowed root") {
		t.Fatalf("Rollback() de una vecina de COPILOT_HOME = %v, want rechazo por raíz no permitida", err)
	}
}

// TestRollbackRootsDoNotRepeatTheOpenCodeConfigDir: con XDG_CONFIG_HOME fuera de
// home, WithConfigRoots ya admite la carpeta global de OpenCode y el rollback no la
// repite al añadir la del ámbito.
func TestRollbackRootsDoNotRepeatTheOpenCodeConfigDir(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	xdg := filepath.Join(base, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("COPILOT_HOME", "")
	t.Setenv("AXIOM_STATE_DIR", "")
	openCodeDir := filepath.Join(xdg, "opencode")

	roots := rollbackRestoreStep{homeDir: home, openCodeConfigDir: openCodeDir}.roots([]string{filepath.Join(openCodeDir, "opencode.json")})
	if first := slices.Index(roots, openCodeDir); first < 0 || slices.Index(roots[first+1:], openCodeDir) >= 0 {
		t.Fatalf("roots = %v, want la carpeta de OpenCode exactamente una vez", roots)
	}
}
