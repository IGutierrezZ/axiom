package kiro

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

func lookPathWith(found map[string]string, failure error) func(string) (string, error) {
	return func(name string) (string, error) {
		if path, ok := found[name]; ok {
			return path, nil
		}
		if failure != nil {
			return "", failure
		}
		return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
	}
}

func TestDetect(t *testing.T) {
	home := filepath.Join("home", "persona")
	kiroDir := filepath.Join(home, ".kiro")
	permission := errors.New("permiso denegado")

	tests := []struct {
		name            string
		stat            statResult
		found           map[string]string
		lookErr         error
		wantInstalled   bool
		wantBinary      string
		wantConfigPath  string
		wantConfigFound bool
		wantErr         bool
	}{
		{
			name:            "solo la carpeta compartida ~/.kiro",
			stat:            statResult{isDir: true},
			wantInstalled:   true,
			wantConfigPath:  kiroDir,
			wantConfigFound: true,
		},
		{
			name:           "Kiro CLI en el PATH sin ~/.kiro",
			stat:           statResult{err: os.ErrNotExist},
			found:          map[string]string{"kiro-cli": "/usr/local/bin/kiro-cli"},
			wantInstalled:  true,
			wantBinary:     "/usr/local/bin/kiro-cli",
			wantConfigPath: kiroDir,
		},
		{
			name:            "lanzador de Kiro IDE en el PATH",
			stat:            statResult{isDir: true},
			found:           map[string]string{"kiro": "/usr/local/bin/kiro"},
			wantInstalled:   true,
			wantBinary:      "/usr/local/bin/kiro",
			wantConfigPath:  kiroDir,
			wantConfigFound: true,
		},
		{
			name:            "con los dos binarios gana el de Kiro CLI",
			stat:            statResult{isDir: true},
			found:           map[string]string{"kiro": "/bin/kiro", "kiro-cli": "/bin/kiro-cli"},
			wantInstalled:   true,
			wantBinary:      "/bin/kiro-cli",
			wantConfigPath:  kiroDir,
			wantConfigFound: true,
		},
		{
			name:           "ni binario ni carpeta",
			stat:           statResult{err: os.ErrNotExist},
			wantConfigPath: kiroDir,
		},
		{
			name:           "~/.kiro es un fichero",
			stat:           statResult{isDir: false},
			wantConfigPath: kiroDir,
		},
		{
			name:    "error inesperado al leer ~/.kiro",
			stat:    statResult{err: permission},
			wantErr: true,
		},
		{
			name:           "error inesperado al buscar el binario",
			stat:           statResult{err: os.ErrNotExist},
			lookErr:        permission,
			wantConfigPath: kiroDir,
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &Adapter{
				lookPath: lookPathWith(tt.found, tt.lookErr),
				statPath: func(string) statResult { return tt.stat },
			}

			installed, binary, configPath, configFound, err := a.Detect(context.Background(), home)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Detect() error = %v, wantErr %v", err, tt.wantErr)
			}
			if installed != tt.wantInstalled {
				t.Errorf("installed = %v, want %v", installed, tt.wantInstalled)
			}
			if binary != tt.wantBinary {
				t.Errorf("binaryPath = %q, want %q", binary, tt.wantBinary)
			}
			if configPath != tt.wantConfigPath {
				t.Errorf("configPath = %q, want %q", configPath, tt.wantConfigPath)
			}
			if configFound != tt.wantConfigFound {
				t.Errorf("configFound = %v, want %v", configFound, tt.wantConfigFound)
			}
		})
	}
}

// Las rutas son las mismas para la carpeta de usuario y para la raíz de un
// proyecto: Kiro IDE y Kiro CLI leen ~/.kiro y <proyecto>/.kiro con la misma forma.
func TestPathsHangFromKiroRoot(t *testing.T) {
	a := NewAdapter()
	for _, root := range []string{filepath.Join("home", "persona"), filepath.Join("repos", "proyecto")} {
		kiro := filepath.Join(root, ".kiro")
		checks := map[string][2]string{
			"GlobalConfigDir":  {a.GlobalConfigDir(root), kiro},
			"SystemPromptDir":  {a.SystemPromptDir(root), filepath.Join(kiro, "steering")},
			"SystemPromptFile": {a.SystemPromptFile(root), filepath.Join(kiro, "steering", "axiom.md")},
			"SkillsDir":        {a.SkillsDir(root), filepath.Join(kiro, "skills")},
			"SubAgentsDir":     {a.SubAgentsDir(root), filepath.Join(kiro, "agents")},
			"MCPConfigPath":    {a.MCPConfigPath(root, "engram"), filepath.Join(kiro, "settings", "mcp.json")},
		}
		for name, got := range checks {
			if got[0] != got[1] {
				t.Errorf("%s(%q) = %q, want %q", name, root, got[0], got[1])
			}
		}
		legacy := a.LegacySystemPromptFiles(root)
		if len(legacy) != 1 || legacy[0] != filepath.Join(kiro, "steering", "gentle-ai.md") {
			t.Errorf("LegacySystemPromptFiles(%q) = %v", root, legacy)
		}
	}
}

func TestStrategiesAndCapabilities(t *testing.T) {
	a := NewAdapter()
	if a.Agent() != model.AgentKiro {
		t.Fatalf("Agent() = %q, want %q", a.Agent(), model.AgentKiro)
	}
	if a.Tier() != model.TierFull {
		t.Errorf("Tier() = %q, want %q", a.Tier(), model.TierFull)
	}
	if got := a.SystemPromptStrategy(); got != model.StrategyFileReplace {
		t.Errorf("SystemPromptStrategy() = %v, want StrategyFileReplace", got)
	}
	if got := a.MCPStrategy(); got != model.StrategyMCPConfigFile {
		t.Errorf("MCPStrategy() = %v, want StrategyMCPConfigFile", got)
	}
	if !a.SupportsSkills() || !a.SupportsSystemPrompt() || !a.SupportsMCP() {
		t.Errorf("Kiro debe admitir skills, prompt de sistema y MCP")
	}
	if !a.SupportsSubAgents() || a.EmbeddedSubAgentsDir() != "kiro/agents" {
		t.Errorf("Kiro debe admitir subagentes desde kiro/agents")
	}
	if a.SupportsOutputStyles() || a.SupportsSlashCommands() {
		t.Errorf("Kiro no declara estilos de salida ni comandos")
	}
	if a.SettingsPath(filepath.Join("home", "persona")) != "" {
		t.Errorf("SettingsPath debe estar vacío: Axiom no escribe en un settings.json de Kiro")
	}
}

func TestInstallCommandIsNotInstallable(t *testing.T) {
	_, err := NewAdapter().InstallCommand(system.PlatformProfile{})
	var notInstallable AgentNotInstallableError
	if !errors.As(err, &notInstallable) || notInstallable.Agent != model.AgentKiro {
		t.Fatalf("InstallCommand() error = %v, want AgentNotInstallableError", err)
	}
}
