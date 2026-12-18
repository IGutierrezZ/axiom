package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/vscode"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

func TestDefaultContext7ServerJSONIsTheRemoteServer(t *testing.T) {
	content := DefaultContext7ServerJSON()
	if bytes.Contains(content, []byte("npx")) || !bytes.Contains(content, []byte(context7RemoteURL)) {
		t.Fatalf("DefaultContext7ServerJSON() = %s; want the remote server, never npx", content)
	}
}

// TestInjectContext7NeverWritesNpx recorre todos los agentes con MCP en los dos
// ámbitos y comprueba que ningún fichero que escribe la inyección de Context7
// contiene `npx` y que todos apuntan al servidor remoto.
func TestInjectContext7NeverWritesNpx(t *testing.T) {
	for _, agent := range []model.AgentID{
		model.AgentClaudeCode, model.AgentOpenCode, model.AgentGeminiCLI, model.AgentQwenCode,
		model.AgentCursor, model.AgentKiro, model.AgentTrae, model.AgentPi, model.AgentAntigravity,
		model.AgentVSCodeCopilot, model.AgentGitHubCopilotCLI, model.AgentCodex,
	} {
		for _, workspace := range []bool{false, true} {
			name := string(agent)
			if workspace {
				name += "/workspace"
			}
			t.Run(name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("COPILOT_HOME", "")
				target := home
				if workspace {
					target = t.TempDir()
				}
				adapter, err := agents.NewAdapter(agent)
				if err != nil {
					t.Fatalf("NewAdapter(%q) error = %v", agent, err)
				}
				if workspace && agent == model.AgentVSCodeCopilot {
					adapter = vscode.NewAdapter().WithWorkspace(target)
				}
				result, err := Inject(home, target, adapter)
				if err != nil {
					t.Fatalf("Inject() error = %v", err)
				}
				if len(result.Files) == 0 {
					t.Fatalf("Inject() wrote no files")
				}
				for _, path := range result.Files {
					content, err := os.ReadFile(path)
					if err != nil {
						t.Fatalf("ReadFile(%q) error = %v", path, err)
					}
					if strings.Contains(string(content), "npx") || strings.Contains(string(content), "context7-mcp") {
						t.Fatalf("%s contains a local context7 command:\n%s", path, content)
					}
					if !strings.Contains(string(content), context7RemoteURL) {
						t.Fatalf("%s does not point to %s:\n%s", path, context7RemoteURL, content)
					}
				}
			})
		}
	}
}

// TestInjectContext7MigratesNpxEntriesKeepingUserConfig migra la entrada `npx`
// que escribían las versiones anteriores en cada forma de fichero: la sustituye
// por la remota, conserva las claves del usuario y otros servidores, lleva la
// clave de API a la cabecera Authorization y no cambia nada en la segunda pasada.
func TestInjectContext7MigratesNpxEntriesKeepingUserConfig(t *testing.T) {
	legacy := map[string]any{
		"command":     "npx",
		"args":        []any{"-y", "--package=@upstash/context7-mcp@2.2.5", "--", "context7-mcp"},
		"env":         map[string]any{"CONTEXT7_API_KEY": "ctx7-test-key"},
		"disabled":    false,
		"autoApprove": []any{"resolve-library-id"},
	}
	cases := []struct {
		name      string
		agent     model.AgentID
		workspace bool
		path      func(adapter agents.Adapter, home, target string) string
		want      map[string]any
	}{
		{"claude user", model.AgentClaudeCode, false, func(_ agents.Adapter, home, _ string) string { return filepath.Join(home, ".claude.json") }, map[string]any{"type": "http", "url": context7RemoteURL}},
		{"claude workspace", model.AgentClaudeCode, true, func(_ agents.Adapter, _, target string) string { return filepath.Join(target, ".mcp.json") }, map[string]any{"type": "http", "url": context7RemoteURL}},
		{"vscode workspace", model.AgentVSCodeCopilot, true, func(a agents.Adapter, _, target string) string { return a.MCPConfigPath(target, "context7") }, map[string]any{"type": "http", "url": context7RemoteURL}},
		{"gemini", model.AgentGeminiCLI, false, func(a agents.Adapter, home, _ string) string { return a.SettingsPath(home) }, map[string]any{"httpUrl": context7RemoteURL}},
		{"qwen", model.AgentQwenCode, false, func(a agents.Adapter, home, _ string) string { return a.SettingsPath(home) }, map[string]any{"httpUrl": context7RemoteURL}},
		{"cursor", model.AgentCursor, false, func(a agents.Adapter, home, _ string) string { return a.MCPConfigPath(home, "context7") }, map[string]any{"url": context7RemoteURL}},
		{"kiro", model.AgentKiro, false, func(a agents.Adapter, home, _ string) string { return a.MCPConfigPath(home, "context7") }, map[string]any{"url": context7RemoteURL}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			target := home
			if tc.workspace {
				target = t.TempDir()
			}
			adapter, err := agents.NewAdapter(tc.agent)
			if err != nil {
				t.Fatal(err)
			}
			if tc.agent == model.AgentVSCodeCopilot {
				adapter = vscode.NewAdapter().WithWorkspace(target)
			}
			path := tc.path(adapter, home, target)
			seed, _ := json.Marshal(map[string]any{
				"theme":      "dark",
				"mcpServers": map[string]any{"context7": legacy, "mine": map[string]any{"command": "mine-server"}},
			})
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, seed, 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := Inject(home, target, adapter); err != nil {
				t.Fatalf("Inject() error = %v", err)
			}
			first, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var root map[string]any
			if err := json.Unmarshal(first, &root); err != nil {
				t.Fatalf("%s is not JSON: %v\n%s", path, err, first)
			}
			if root["theme"] != "dark" {
				t.Fatalf("unrelated config lost: %s", first)
			}
			servers := root["mcpServers"].(map[string]any)
			if _, ok := servers["mine"]; !ok {
				t.Fatalf("unrelated server lost: %s", first)
			}
			want := map[string]any{
				"disabled":    false,
				"autoApprove": []any{"resolve-library-id"},
				"headers":     map[string]any{"Authorization": "Bearer ctx7-test-key"},
			}
			for key, value := range tc.want {
				want[key] = value
			}
			if got := servers["context7"]; !reflect.DeepEqual(got, want) {
				t.Fatalf("context7 = %#v; want %#v", got, want)
			}

			if _, err := Inject(home, target, adapter); err != nil {
				t.Fatalf("second Inject() error = %v", err)
			}
			second, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(first, second) {
				t.Fatalf("second Inject() changed the file:\nfirst:\n%s\nsecond:\n%s", first, second)
			}
		})
	}
}

// TestInjectContext7SharedMCPJSONIsStableAcrossClaudeAndVSCode comprueba que
// Claude Code y VS Code Copilot, que comparten <proyecto>/.mcp.json, dejan la
// misma entrada en cualquier orden y no se la reescriben el uno al otro.
func TestInjectContext7SharedMCPJSONIsStableAcrossClaudeAndVSCode(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	claudeCode, _ := agents.NewAdapter(model.AgentClaudeCode)
	copilot := vscode.NewAdapter().WithWorkspace(workspace)
	path := filepath.Join(workspace, ".mcp.json")
	for _, adapter := range []agents.Adapter{claudeCode, copilot} {
		if _, err := Inject(home, workspace, adapter); err != nil {
			t.Fatal(err)
		}
	}
	settled, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, adapter := range []agents.Adapter{claudeCode, copilot} {
		result, err := Inject(home, workspace, adapter)
		if err != nil {
			t.Fatal(err)
		}
		if result.Changed {
			current, _ := os.ReadFile(path)
			t.Fatalf("%s rewrote the shared .mcp.json:\nbefore:\n%s\nafter:\n%s", adapter.Agent(), settled, current)
		}
	}
}

func TestContext7RemoteEntryKeepsExistingAuthentication(t *testing.T) {
	existing := map[string]any{
		"command": "npx",
		"args":    []any{"-y", "@upstash/context7-mcp", "--api-key", "from-args"},
		"headers": map[string]any{"Context7-API-Key": "from-header"},
	}
	got := context7RemoteEntry(context7URLEntry(), existing)
	want := map[string]any{"url": context7RemoteURL, "headers": map[string]any{"Context7-API-Key": "from-header"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("context7RemoteEntry() = %#v; want %#v", got, want)
	}
}

// Ronda 8 (F2 de la prueba KVP25): Claude Code descarta una entrada http con
// `tools: ["*"]`. La entrada http no lo escribe y, si un fichero anterior lo trae
// exactamente así, lo retira; una lista de `tools` del usuario se conserva.
func TestContext7HTTPEntryDropsCatchAllTools(t *testing.T) {
	if _, has := context7HTTPEntry()["tools"]; has {
		t.Fatalf("la entrada http no debe llevar tools: %#v", context7HTTPEntry())
	}
	old := map[string]any{"type": "http", "url": context7RemoteURL, "tools": []any{"*"}}
	want := map[string]any{"type": "http", "url": context7RemoteURL}
	if got := context7RemoteEntry(context7HTTPEntry(), old); !reflect.DeepEqual(got, want) {
		t.Fatalf("con tools [\"*\"] anterior: %#v; quiero %#v", got, want)
	}
	custom := map[string]any{"type": "http", "url": context7RemoteURL, "tools": []any{"resolve-library-id"}}
	got := context7RemoteEntry(context7HTTPEntry(), custom)
	if !reflect.DeepEqual(got["tools"], []any{"resolve-library-id"}) {
		t.Fatalf("una lista de tools del usuario debe conservarse: %#v", got)
	}
	// Las demás formas no cambian: fuera del http, `tools` no es cosa de Axiom.
	other := context7RemoteEntry(context7URLEntry(), map[string]any{"tools": []any{"*"}})
	if !reflect.DeepEqual(other["tools"], []any{"*"}) {
		t.Fatalf("la forma url no debe tocar tools: %#v", other)
	}
}

func TestContext7APIKeyReadsEnvAndArgs(t *testing.T) {
	cases := map[string]struct {
		entry map[string]any
		want  string
	}{
		"env":            {map[string]any{"env": map[string]any{"CONTEXT7_API_KEY": " k1 "}}, "k1"},
		"separate arg":   {map[string]any{"args": []any{"-y", "@upstash/context7-mcp", "--api-key", "k2"}}, "k2"},
		"inline arg":     {map[string]any{"args": []any{"--api-key=k3"}}, "k3"},
		"missing value":  {map[string]any{"args": []any{"--api-key"}}, ""},
		"no key":         {map[string]any{"command": "npx"}, ""},
		"non-string env": {map[string]any{"env": map[string]any{"CONTEXT7_API_KEY": 7}}, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := context7APIKey(tc.entry); got != tc.want {
				t.Fatalf("context7APIKey() = %q; want %q", got, tc.want)
			}
		})
	}
}
