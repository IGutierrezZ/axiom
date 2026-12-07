package uninstall

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/mcp"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

func TestIsManagedMCPServerRecognizesTheAzureDevOpsShapesAxiomWrote(t *testing.T) {
	cases := []struct {
		value string
		want  bool
	}{
		// Forma actual: node con el punto de entrada de la instalación gestionada.
		{`{"command":"node","args":["/home/yo/.axiom/mcp/azure-devops/2.2.0/node_modules/@azure-devops/mcp/dist/index.js","contoso","-d","core","work","work-items","search"]}`, true},
		{`{"type":"stdio","command":"node","args":["C:\\Users\\yo\\.axiom\\mcp\\azure-devops\\2.2.0\\node_modules\\@azure-devops\\mcp\\dist\\index.js","contoso","-d","core"],"tools":["*"]}`, true},
		{`{"type":"local","command":["node","/home/yo/.axiom/mcp/azure-devops/2.2.0/node_modules/@azure-devops/mcp/dist/index.js","contoso","-d","core"],"enabled":true}`, true},
		// Forma anterior: npx con el paquete fijado.
		{`{"command":"npx","args":["-y","@azure-devops/mcp@2.1.0","contoso","-d","core","work"]}`, true},
		{`{"type":"local","command":["npx","-y","@azure-devops/mcp@2.1.0","contoso","-d","core"],"enabled":true}`, true},
		// Del usuario: otra instalación, otra orden u otra forma.
		{`{"command":"node","args":["/opt/mio/node_modules/@azure-devops/mcp/dist/index.js","contoso","-d","core"]}`, false},
		{`{"command":"node","args":["/home/yo/.axiom/mcp/azure-devops/node_modules/@azure-devops/mcp/dist/index.js","contoso","-d"]}`, false},
		{`{"command":"node","args":["/home/yo/.axiom/mcp/azure-devops/2.2.0/node_modules/@azure-devops/mcp/dist/index.js","contoso"]}`, false},
		{`{"command":"npx","args":["-y","@azure-devops/mcp@2.1.0","contoso","--authentication","pat"]}`, false},
		{`{"command":"npx","args":["-y","otro-paquete@1.0.0","contoso","-d"]}`, false},
		{`{"type":"http","url":"https://ado.interno.example/mcp"}`, false},
	}
	for _, tc := range cases {
		var value any
		if err := jsonUnmarshalForTest(tc.value, &value); err != nil {
			t.Fatal(err)
		}
		if got := isManagedMCPServer(azureDevOpsServerName, value); got != tc.want {
			t.Errorf("isManagedMCPServer(azure-devops, %s) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

// Ida y vuelta por agente: lo que registra mcp.InjectAzureDevOps en el proyecto lo
// retira la desinstalación del componente MCP, y el servidor del usuario que comparte
// fichero con él se conserva.
func TestWorkspaceUninstallRemovesTheAzureDevOpsServerAxiomRegistered(t *testing.T) {
	probe, err := NewScopedService(t.TempDir(), t.TempDir(), "dev", Options{Scope: ScopeWorkspace})
	if err != nil {
		t.Fatal(err)
	}
	for _, agentID := range probe.registry.SupportedAgents() {
		if adapter, ok := probe.registry.Get(agentID); !ok || !adapter.SupportsMCP() {
			continue
		}
		t.Run(string(agentID), func(t *testing.T) {
			home, workspace := t.TempDir(), t.TempDir()
			svc, err := NewScopedService(home, workspace, "dev", Options{Scope: ScopeWorkspace})
			if err != nil {
				t.Fatal(err)
			}
			adapter, _ := svc.adapter(agentID)
			entryPoint := filepath.Join(home, ".axiom", "mcp", "azure-devops", "2.2.0", "node_modules", "@azure-devops", "mcp", "dist", "index.js")
			res, err := mcp.InjectAzureDevOps(home, workspace, adapter, "contoso", entryPoint)
			if err != nil {
				t.Fatalf("InjectAzureDevOps: %v", err)
			}
			if len(res.Files) == 0 {
				t.Fatal("InjectAzureDevOps no escribió nada")
			}
			userFiles := map[string]bool{}
			for _, path := range res.Files {
				userFiles[path] = addUserServerBeside(t, path)
			}

			if _, err := svc.PartialUninstall([]model.AgentID{agentID}, []model.ComponentID{model.ComponentContext7}); err != nil {
				t.Fatalf("PartialUninstall: %v", err)
			}

			for path, hasUser := range userFiles {
				content, err := os.ReadFile(path)
				if os.IsNotExist(err) {
					if hasUser {
						t.Errorf("%s se borró con el servidor del usuario dentro", path)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(string(content), "azure-devops") {
					t.Errorf("%s conserva la entrada de Axiom:\n%s", path, content)
				}
				if hasUser && !strings.Contains(string(content), "mio") {
					t.Errorf("%s perdió el servidor del usuario:\n%s", path, content)
				}
				if !hasUser {
					t.Errorf("el fichero propio del servidor %s debía borrarse:\n%s", path, content)
				}
			}
		})
	}
}

// addUserServerBeside añade un servidor MCP del usuario, `mio`, junto a la entrada
// azure-devops de path. Devuelve false si path es el fichero de un solo servidor.
func addUserServerBeside(t *testing.T, path string) bool {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(path, ".toml") {
		raw = append(raw, []byte("\n[mcp_servers.mio]\ncommand = \"mio\"\n")...)
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		return true
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for _, value := range root {
		servers, ok := value.(map[string]any)
		if !ok {
			continue
		}
		if _, found := servers[azureDevOpsServerName]; found {
			servers["mio"] = map[string]any{"command": "mio"}
			out, err := json.MarshalIndent(root, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, out, 0o644); err != nil {
				t.Fatal(err)
			}
			return true
		}
	}
	return false
}

func TestWorkspaceUninstallRemovesTheLegacyNPXAzureDevOpsServer(t *testing.T) {
	home, workspace := t.TempDir(), t.TempDir()
	mcpJSON := filepath.Join(workspace, ".mcp.json")
	seed := `{"mcpServers":{"azure-devops":{"command":"npx","args":["-y","@azure-devops/mcp@2.1.0","contoso","-d","core","work","work-items","search"]},"mio":{"command":"node"}}}`
	if err := os.WriteFile(mcpJSON, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	svc, err := NewScopedService(home, workspace, "dev", Options{Scope: ScopeWorkspace})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PartialUninstall([]model.AgentID{model.AgentClaudeCode}, []model.ComponentID{model.ComponentContext7}); err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	servers := readJSONFileForTest(t, mcpJSON)["mcpServers"].(map[string]any)
	if _, gone := servers[azureDevOpsServerName]; gone {
		t.Errorf("la entrada npx de Axiom debía retirarse: %#v", servers)
	}
	if _, kept := servers["mio"]; !kept {
		t.Errorf("el servidor del usuario debía conservarse: %#v", servers)
	}
}

func TestWorkspaceUninstallKeepsTheUsersAzureDevOpsServerAndWarns(t *testing.T) {
	workspace := t.TempDir()
	svc, err := NewScopedService(t.TempDir(), workspace, "dev", Options{Scope: ScopeWorkspace})
	if err != nil {
		t.Fatal(err)
	}
	mcpJSON := filepath.Join(workspace, ".mcp.json")
	seed := `{"mcpServers":{"azure-devops":{"type":"http","url":"https://ado.interno.example/mcp"}}}`
	if err := os.WriteFile(mcpJSON, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}
	adapter, _ := svc.adapter(model.AgentClaudeCode)
	_, ops := svc.managedMCPOperations(adapter, azureDevOpsServerName)
	for _, op := range ops {
		if _, _, err := op.apply(op.path); err != nil {
			t.Fatalf("operation on %q error = %v", op.path, err)
		}
	}
	servers := readJSONFileForTest(t, mcpJSON)["mcpServers"].(map[string]any)
	if _, kept := servers[azureDevOpsServerName]; !kept {
		t.Errorf("la entrada azure-devops del usuario debía conservarse: %#v", servers)
	}
	if len(svc.notices) != 1 || !strings.Contains(svc.notices[0], azureDevOpsServerName) {
		t.Errorf("notices = %v, want un aviso sobre azure-devops", svc.notices)
	}
}

func TestCleanCodexWorkspaceTOMLRetiresOnlyTheAzureDevOpsTableAxiomWrote(t *testing.T) {
	cases := []struct {
		name    string
		content string
		removed bool
	}{
		{"node", "[mcp_servers.azure-devops]\ncommand = \"node\"\nargs = [\"C:\\\\Users\\\\yo\\\\.axiom\\\\mcp\\\\azure-devops\\\\2.2.0\\\\node_modules\\\\@azure-devops\\\\mcp\\\\dist\\\\index.js\", \"contoso\", \"-d\", \"core\"]\n", true},
		{"npx", "[mcp_servers.azure-devops]\ncommand = \"npx\"\nargs = [\"-y\", \"@azure-devops/mcp@2.1.0\", \"contoso\", \"-d\", \"core\"]\n", true},
		{"del usuario", "[mcp_servers.azure-devops]\ncommand = \"node\"\nargs = [\"/opt/mio/index.js\", \"contoso\", \"-d\"]\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			content := "model = \"o3\"\n\n" + tc.content
			got, changed := cleanCodexWorkspaceTOML(content, azureDevOpsServerName)
			if changed != tc.removed || strings.Contains(got, "mcp_servers.azure-devops") == tc.removed {
				t.Errorf("cleanCodexWorkspaceTOML = (%q, %v), want removed=%v", got, changed, tc.removed)
			}
			if !strings.Contains(got, `model = "o3"`) {
				t.Errorf("se perdió la configuración del usuario: %q", got)
			}
		})
	}
}

// seedAzureDevOpsMCPInstall deja en la raíz de estado una instalación gestionada del
// servidor con la forma de mcp.EnsureAzureDevOpsMCP y devuelve su carpeta raíz.
func seedAzureDevOpsMCPInstall(t *testing.T, home string) string {
	t.Helper()
	dir := managedAzureDevOpsMCPDir(home)
	entryPoint := filepath.Join(dir, "2.2.0", "node_modules", "@azure-devops", "mcp", "dist", "index.js")
	if err := os.MkdirAll(filepath.Dir(entryPoint), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entryPoint, []byte("// servidor\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCompleteGlobalUninstallRemovesTheManagedAzureDevOpsMCPInstall(t *testing.T) {
	for _, tc := range []struct {
		name        string
		otherServer bool
	}{
		{name: "solo Azure DevOps"},
		{name: "con otra carpeta en mcp", otherServer: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			stateDir := filepath.Join(t.TempDir(), "estado")
			t.Setenv("AXIOM_STATE_DIR", stateDir)
			fakeUserPath(t, "linux")
			dir := seedAzureDevOpsMCPInstall(t, home)
			other := filepath.Join(stateDir, "mcp", "otro", "conservar.txt")
			if tc.otherServer {
				if err := os.MkdirAll(filepath.Dir(other), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(other, []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			result, err := newGlobalService(t, home, Options{}).CompleteUninstall()
			if err != nil {
				t.Fatalf("CompleteUninstall() error = %v", err)
			}

			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatalf("%s sigue en disco (stat: %v)", dir, err)
			}
			if !slices.Contains(result.RemovedDirectories, dir) {
				t.Errorf("RemovedDirectories = %v, want %s", result.RemovedDirectories, dir)
			}
			_, mcpErr := os.Stat(filepath.Join(stateDir, "mcp"))
			if tc.otherServer {
				if _, err := os.Stat(other); err != nil {
					t.Errorf("se borró lo que no es de Azure DevOps: %v", err)
				}
			} else if !os.IsNotExist(mcpErr) {
				t.Errorf("la carpeta mcp vacía debía retirarse (stat: %v)", mcpErr)
			}
			if _, err := os.Stat(stateDir); err != nil {
				t.Errorf("sin --purge-state la raíz de estado se conserva: %v", err)
			}
		})
	}
}

// En el proyecto la instalación compartida se queda y se dice qué orden la retira.
func TestWorkspaceUninstallKeepsTheSharedAzureDevOpsMCPInstallAndSaysSo(t *testing.T) {
	home, workspace := t.TempDir(), t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", filepath.Join(t.TempDir(), "estado"))
	dir := seedAzureDevOpsMCPInstall(t, home)
	svc, err := NewScopedService(home, workspace, "dev", Options{Scope: ScopeWorkspace})
	if err != nil {
		t.Fatal(err)
	}
	result, err := svc.PartialUninstall([]model.AgentID{model.AgentClaudeCode}, []model.ComponentID{model.ComponentContext7})
	if err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("la desinstalación de proyecto no debe borrar %s: %v", dir, err)
	}
	if !slices.ContainsFunc(result.ManualActions, func(action string) bool {
		return strings.Contains(action, dir) && strings.Contains(action, "--all --scope global")
	}) {
		t.Errorf("ManualActions = %v, want el aviso de la instalación compartida", result.ManualActions)
	}
}
