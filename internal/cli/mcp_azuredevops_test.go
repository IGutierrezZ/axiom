package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/backup"
	"github.com/IGutierrezZ/axiom/v3/internal/components/mcp"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

func TestAzureDevOpsMCPOrganizationFollowsThePluginAndTheScope(t *testing.T) {
	tests := []struct {
		name  string
		block string
		scope InstallScope
		want  string
	}{
		{"plugin activo en workspace", adoBlock, ScopeWorkspace, "contoso"},
		{"plugin activo en ámbito de usuario", adoBlock, ScopeGlobal, ""},
		{"sin bloque", "", ScopeWorkspace, ""},
		{"plugin desactivado", "integrations:\n  azure-devops:\n    enabled: false\n    organization: contoso\n", ScopeWorkspace, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeCLIFixture(t, filepath.Join(root, "axiom.yaml"), integrationsBase+tt.block)
			if got := azureDevOpsMCPOrganization(tt.scope, root); got != tt.want {
				t.Fatalf("azureDevOpsMCPOrganization() = %q; want %q", got, tt.want)
			}
		})
	}
	if got := azureDevOpsMCPOrganization(ScopeWorkspace, t.TempDir()); got != "" {
		t.Fatalf("sin axiom.yaml = %q; want \"\"", got)
	}
}

// TestRunInstallWorkspaceInjectsAzureDevOpsMCPOnlyWithThePlugin instala el
// componente MCP en ámbito workspace con y sin el plugin azure-devops activo: con
// él, Axiom instala el servidor y <proyecto>/.mcp.json lo declara lanzado con
// `node` desde esa instalación; sin él, solo Context7. Si la instalación falla, la
// orden falla y no se escribe ninguna entrada de Azure DevOps (falla cerrada).
func TestRunInstallWorkspaceInjectsAzureDevOpsMCPOnlyWithThePlugin(t *testing.T) {
	for _, tt := range []struct {
		name       string
		block      string
		installErr error
		want       bool
	}{
		{"con plugin activo", adoBlock, nil, true},
		{"sin plugin", "", nil, false},
		{"instalación fallida", adoBlock, errors.New("npm ci: EINTEGRITY"), false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			workspace := t.TempDir()
			writeCLIFixture(t, filepath.Join(workspace, "axiom.yaml"), integrationsBase+tt.block)
			entryPoint := filepath.Join(home, ".axiom", "mcp", "azure-devops", "2.11.0", "node_modules", "@azure-devops", "mcp", "dist", "index.js")

			restoreHome := osUserHomeDir
			restoreCommand := runCommand
			restoreLookPath := cmdLookPath
			restoreBackupHome := backup.UserHomeDirFn
			restoreEnsure := ensureAzureDevOpsMCP
			originalCwd, err := os.Getwd()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				osUserHomeDir = restoreHome
				runCommand = restoreCommand
				cmdLookPath = restoreLookPath
				backup.UserHomeDirFn = restoreBackupHome
				ensureAzureDevOpsMCP = restoreEnsure
				if err := os.Chdir(originalCwd); err != nil {
					t.Errorf("no se pudo restaurar el directorio de trabajo: %v", err)
				}
			})
			osUserHomeDir = func() (string, error) { return home, nil }
			backup.UserHomeDirFn = func() (string, error) { return home, nil }
			runCommand = func(string, ...string) error { return nil }
			cmdLookPath = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }
			installs := 0
			ensureAzureDevOpsMCP = func(gotHome string) (mcp.AzureDevOpsMCPInstall, error) {
				installs++
				if gotHome != home {
					t.Errorf("ensureAzureDevOpsMCP(%q); want the user home %q", gotHome, home)
				}
				if tt.installErr != nil {
					return mcp.AzureDevOpsMCPInstall{}, tt.installErr
				}
				return mcp.AzureDevOpsMCPInstall{Dir: filepath.Dir(entryPoint), EntryPoint: entryPoint, Changed: true}, nil
			}
			if err := os.Chdir(workspace); err != nil {
				t.Fatal(err)
			}

			_, err = RunInstall([]string{
				"--scope", "workspace",
				"--agent", "claude-code",
				"--component", "context7",
			}, system.DetectionResult{})
			if tt.installErr != nil {
				if err == nil || !strings.Contains(err.Error(), "EINTEGRITY") {
					t.Fatalf("RunInstall() error = %v; want the install failure", err)
				}
			} else if err != nil {
				t.Fatalf("RunInstall() error = %v", err)
			}
			if wantInstalls := map[bool]int{true: 1, false: 0}[tt.block != ""]; installs != wantInstalls {
				t.Fatalf("ensureAzureDevOpsMCP calls = %d; want %d", installs, wantInstalls)
			}

			raw, err := os.ReadFile(filepath.Join(workspace, ".mcp.json"))
			if tt.installErr != nil {
				// La instalación revierte lo que escribió: no queda ninguna entrada
				// de Azure DevOps que apunte a una instalación sin verificar.
				if err == nil && strings.Contains(string(raw), `"azure-devops"`) {
					t.Fatalf("una instalación fallida no debe registrar azure-devops:\n%s", raw)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), `"context7"`) {
				t.Fatalf(".mcp.json debe declarar context7:\n%s", raw)
			}
			if strings.Contains(string(raw), "npx") {
				t.Fatalf(".mcp.json no debe lanzar ningún servidor con npx:\n%s", raw)
			}
			if got := strings.Contains(string(raw), `"azure-devops"`); got != tt.want {
				t.Fatalf(".mcp.json declara azure-devops = %v; want %v:\n%s", got, tt.want, raw)
			}
			if tt.want {
				servers, _ := readJSONObject(t, filepath.Join(workspace, ".mcp.json"))["mcpServers"].(map[string]any)
				entry, _ := servers["azure-devops"].(map[string]any)
				args, _ := entry["args"].([]any)
				if entry["command"] != "node" || len(args) == 0 || args[0] != entryPoint {
					t.Fatalf("azure-devops = %#v; want node %s", entry, entryPoint)
				}
			}
			if _, statErr := os.Stat(filepath.Join(home, ".claude.json")); !os.IsNotExist(statErr) {
				t.Fatalf("el ámbito workspace no debe escribir ~/.claude.json; stat = %v", statErr)
			}
		})
	}
}
