package vscode

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// onPath devuelve un lookPath que solo encuentra los lanzadores indicados.
func onPath(home string, found ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, f := range found {
			if f == name {
				return filepath.Join(home, "bin", name), nil
			}
		}
		return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
	}
}

// Copilot viene integrado en VS Code: con su lanzador en el PATH basta, sin la extensión
// github.copilot (en el equipo del usuario ~/.vscode/extensions solo tenía extensions.json).
func TestDetectFindsVSCodeLauncherWithoutCopilotExtension(t *testing.T) {
	for _, launcher := range []string{"code", "code-insiders"} {
		home := t.TempDir()
		a := NewAdapter()
		a.lookPath = onPath(home, launcher)
		installed, binaryPath, _, evidence, err := a.Detect(context.Background(), home)
		if err != nil || !installed || !evidence || binaryPath != filepath.Join(home, "bin", launcher) {
			t.Fatalf("Detect() con %s en el PATH = %v, %q, %v, %v; want true, ruta, true, nil", launcher, installed, binaryPath, evidence, err)
		}
	}
}

// Sin lanzador en el PATH, la instalación por defecto de VS Code también cuenta.
func TestDetectFindsTheDefaultInstallWithoutLauncher(t *testing.T) {
	cases := map[string][]string{
		"windows": {"AppData", "Local", "Programs", "Microsoft VS Code", "Code.exe"},
		"darwin":  {"Applications", "Visual Studio Code.app"},
	}
	for goos, rel := range cases {
		home := t.TempDir()
		a := NewAdapter()
		a.lookPath = onPath(home)
		a.goos = goos
		a.getenv = func(string) string { return "" }
		if installed, _, _, _, err := a.Detect(context.Background(), home); err != nil || installed {
			t.Fatalf("%s: Detect() sin VS Code = %v, %v; want false, nil", goos, installed, err)
		}
		path := filepath.Join(append([]string{home}, rel...)...)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		installed, binaryPath, _, evidence, err := a.Detect(context.Background(), home)
		if err != nil || !installed || !evidence || binaryPath != path {
			t.Fatalf("%s: Detect() con %s = %v, %q, %v, %v; want true, la ruta, true, nil", goos, path, installed, binaryPath, evidence, err)
		}
	}
}

// Con un HOME que no es el real (pruebas, instalaciones aisladas) no se miran las rutas del
// sistema ni las variables de entorno: lo que haya instalado en el equipo no se cuela.
func TestDetectIgnoresSystemPathsOutsideTheRealHome(t *testing.T) {
	home, programFiles := t.TempDir(), t.TempDir()
	exe := filepath.Join(programFiles, "Microsoft VS Code", "Code.exe")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	a := NewAdapter()
	a.lookPath = onPath(home)
	a.goos = "windows"
	a.getenv = func(key string) string {
		if key == "ProgramFiles" || key == "LOCALAPPDATA" {
			return programFiles
		}
		return ""
	}
	if installed, _, _, _, err := a.Detect(context.Background(), home); err != nil || installed {
		t.Fatalf("Detect() con VS Code solo en el ProgramFiles del entorno = %v, %v; want false, nil", installed, err)
	}
}

// Ni la configuración que dejó Axiom ni ~/.copilot (que también crea Copilot CLI) dicen que
// VS Code esté instalado.
func TestDetectIgnoresStaleManagedConfiguration(t *testing.T) {
	home := t.TempDir()
	a := NewAdapter()
	a.lookPath = onPath(home)
	a.goos = "linux"
	if err := os.MkdirAll(filepath.Join(home, ".copilot", "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{a.SystemPromptFile(home), a.MCPConfigPath(home, "codegraph")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	installed, _, _, _, err := a.Detect(context.Background(), home)
	if err != nil || installed {
		t.Fatalf("Detect() with stale managed config = %v, %v; want false, nil", installed, err)
	}
}

func TestStrategies(t *testing.T) {
	a := NewAdapter()

	if got := a.SystemPromptStrategy(); got != model.StrategyInstructionsFile {
		t.Fatalf("SystemPromptStrategy() = %v, want %v", got, model.StrategyInstructionsFile)
	}

	if got := a.MCPStrategy(); got != model.StrategyMCPConfigFile {
		t.Fatalf("MCPStrategy() = %v, want %v", got, model.StrategyMCPConfigFile)
	}
}

func TestSystemPromptFileUsesInstructionsExtension(t *testing.T) {
	a := NewAdapter()
	home := "/tmp/home"

	path := a.SystemPromptFile(home)
	if filepath.Ext(path) != ".md" {
		t.Fatalf("SystemPromptFile() should end with .md: %q", path)
	}

	if filepath.Base(path) != "axiom.instructions.md" {
		t.Fatalf("SystemPromptFile() = %q, want filename axiom.instructions.md", path)
	}
}

func TestSettingsPathUsesVSCodeUserProfile(t *testing.T) {
	a := NewAdapter()
	home := "/tmp/home"

	switch runtime.GOOS {
	case "darwin":
		path := a.SettingsPath(home)
		want := filepath.Join(home, "Library", "Application Support", "Code", "User", "settings.json")
		if path != want {
			t.Fatalf("SettingsPath() = %q, want %q", path, want)
		}
	case "windows":
		appData := filepath.Join(home, "AppData", "Roaming")
		t.Setenv("APPDATA", appData)
		path := a.SettingsPath(home)
		want := filepath.Join(appData, "Code", "User", "settings.json")
		if path != want {
			t.Fatalf("SettingsPath() = %q, want %q", path, want)
		}
	default:
		// A custom root never follows ambient XDG_CONFIG_HOME: containment wins.
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
		path := a.SettingsPath(home)
		want := filepath.Join(home, ".config", "Code", "User", "settings.json")
		if path != want {
			t.Fatalf("SettingsPath() = %q, want %q", path, want)
		}

		// The real user home is the only root that honors XDG_CONFIG_HOME.
		realHome, err := os.UserHomeDir()
		if err != nil {
			t.Fatalf("UserHomeDir() error = %v", err)
		}
		path = a.SettingsPath(realHome)
		want = filepath.Join(home, "xdg", "Code", "User", "settings.json")
		if path != want {
			t.Fatalf("SettingsPath(realHome) = %q, want %q", path, want)
		}
	}
}

// El MCP de usuario va al fichero del arnés de Copilot, el mismo que el de Copilot CLI:
// <COPILOT_HOME|~/.copilot>/mcp-config.json. COPILOT_HOME solo cuenta con el home real.
func TestMCPConfigPathUsesCopilotUserConfig(t *testing.T) {
	a := NewAdapter()
	home := t.TempDir()
	custom := filepath.Join(t.TempDir(), "copilot")
	t.Setenv("COPILOT_HOME", custom)

	if got, want := a.MCPConfigPath(home, "context7"), filepath.Join(home, ".copilot", "mcp-config.json"); got != want {
		t.Fatalf("MCPConfigPath() = %q, quiero %q: otra raíz no sigue COPILOT_HOME", got, want)
	}
	realHome, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("UserHomeDir() error = %v", err)
	}
	if got, want := a.MCPConfigPath(realHome, "context7"), filepath.Join(custom, "mcp-config.json"); got != want {
		t.Fatalf("MCPConfigPath(realHome) = %q, quiero %q", got, want)
	}
}

// El mcp.json del perfil de usuario (formato `servers` del arnés Local) es el destino
// de las instalaciones anteriores, del que se retiran las entradas de Axiom.
func TestLegacyMCPConfigPathUsesVSCodeUserProfile(t *testing.T) {
	a := NewAdapter()
	home := "/tmp/home"

	switch runtime.GOOS {
	case "darwin":
		path := a.LegacyMCPConfigPath(home)
		want := filepath.Join(home, "Library", "Application Support", "Code", "User", "mcp.json")
		if path != want {
			t.Fatalf("LegacyMCPConfigPath() = %q, want %q", path, want)
		}
	case "windows":
		appData := filepath.Join(home, "AppData", "Roaming")
		t.Setenv("APPDATA", appData)
		path := a.LegacyMCPConfigPath(home)
		want := filepath.Join(appData, "Code", "User", "mcp.json")
		if path != want {
			t.Fatalf("LegacyMCPConfigPath() = %q, want %q", path, want)
		}
	default:
		// A custom root never follows ambient XDG_CONFIG_HOME: containment wins.
		t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
		path := a.LegacyMCPConfigPath(home)
		want := filepath.Join(home, ".config", "Code", "User", "mcp.json")
		if path != want {
			t.Fatalf("LegacyMCPConfigPath() = %q, want %q", path, want)
		}

		// The real user home is the only root that honors XDG_CONFIG_HOME.
		realHome, err := os.UserHomeDir()
		if err != nil {
			t.Fatalf("UserHomeDir() error = %v", err)
		}
		path = a.LegacyMCPConfigPath(realHome)
		want = filepath.Join(home, "xdg", "Code", "User", "mcp.json")
		if path != want {
			t.Fatalf("LegacyMCPConfigPath(realHome) = %q, want %q", path, want)
		}
	}
}

func TestLegacySystemPromptFiles(t *testing.T) {
	home := t.TempDir()
	a := NewAdapter()
	got := a.LegacySystemPromptFiles(home)
	want := filepath.Join(a.SystemPromptDir(home), "gentle-ai.instructions.md")
	if len(got) != 1 || got[0] != want {
		t.Fatalf("LegacySystemPromptFiles() = %q, want [%q]", got, want)
	}
}
