package communitytool

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// countingRunner cuenta las ejecuciones del instalador de CodeGraph; en estas
// pruebas ninguna debe llegar a ejecutarse.
func countingRunner(calls *int) RunnerFunc {
	return RunnerFunc(func(string, ...string) error {
		*calls++
		return errors.New("the CodeGraph installer must not run")
	})
}

func openCodeConfigFile(home, extension string) string {
	return filepath.Join(home, ".config", "opencode", "opencode"+extension)
}

func assertUnchanged(t *testing.T, path, before string) {
	t.Helper()
	after, err := os.ReadFile(path)
	if err != nil || string(after) != before {
		t.Fatalf("%s bytes changed: %q, error=%v", path, after, err)
	}
}

// TestReconcileOpenCodeCodeGraphNativeValidPreservesBytes: una entrada nativa
// válida (también con --no-watch, --no-telemetry o ejecutable absoluto) es
// cableado efectivo: ni instalador ni reescritura, en dos pasadas.
func TestReconcileOpenCodeCodeGraphNativeValidPreservesBytes(t *testing.T) {
	for _, extension := range []string{".json", ".jsonc"} {
		for _, tt := range []struct{ name, command string }{
			{"canonical", `["codegraph","serve","--mcp"]`},
			{"no watch", `["codegraph","serve","--mcp","--no-watch"]`},
			{"no telemetry", `["codegraph","serve","--mcp","--no-telemetry"]`},
			{"absolute POSIX", `["/opt/bin/codegraph","serve","--mcp"]`},
			{"absolute Windows and no watch", `["C:\\Tools\\codegraph.exe","serve","--mcp","--no-watch"]`},
		} {
			t.Run(extension+"/"+tt.name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", "")
				path := openCodeConfigFile(home, extension)
				comment := ""
				if extension == ".jsonc" {
					comment = "// comentario del usuario\n"
				}
				// enabled no es el interruptor de una entrada nativa, y la entrada
				// heredada obsoleta tampoco se reescribe.
				before := fmt.Sprintf("{\n%s\"userMetadata\":{\"keep\":true},\"mcp\":{\"codegraph\":{\"type\":\"local\",\"command\":[\"other\"]},\"servers\":{\"codegraph\":{\"type\":\"local\",\"command\":%s,\"enabled\":false,\"disabled\":false}}}}\n", comment, tt.command)
				mustWrite(t, path, before)
				calls := 0
				for attempt := 0; attempt < 2; attempt++ {
					if NeedsOpenCodeCodeGraphReconcile(home) {
						t.Errorf("attempt %d: valid native wiring needs reconciliation", attempt)
					}
					result, err := ReconcileOpenCodeCodeGraph(home, countingRunner(&calls))
					if err != nil || result.Changed || len(result.Files) != 0 {
						t.Errorf("attempt %d: reconcile = (%#v, %v), want unchanged success", attempt, result, err)
					}
					assertUnchanged(t, path, before)
				}
				if calls != 0 {
					t.Errorf("installer calls = %d, want zero", calls)
				}
			})
		}
	}
}

// TestReconcileOpenCodeCodeGraphNativeUnmetCondition: una entrada nativa
// deshabilitada o mal formada no se pasa al instalador (que solo escribe la
// forma heredada): la conciliación para con un diagnóstico accionable y una
// entrada heredada canónica no la reactiva.
func TestReconcileOpenCodeCodeGraphNativeUnmetCondition(t *testing.T) {
	for _, extension := range []string{".json", ".jsonc"} {
		for _, tt := range []struct {
			name, entry, reason string
		}{
			{"wrong program", `{"type":"local","command":["other","serve","--mcp"]}`, "command must be"},
			{"unsupported option", `{"type":"local","command":["codegraph","serve","--mcp","--invented"]}`, "command must be"},
			{"typed command element", `{"type":"local","command":["codegraph","serve","--mcp",42]}`, "command must be"},
			{"empty pinned path", `{"type":"local","command":["codegraph","serve","--mcp","--path="]}`, "command must be"},
			{"wrong type", `{"type":"remote","command":["codegraph","serve","--mcp"]}`, "type must be local"},
			{"disabled", `{"type":"local","command":["codegraph","serve","--mcp"],"disabled":true}`, "enable or remove this entry to complete sync"},
			{"null disabled", `{"type":"local","command":["codegraph","serve","--mcp"],"disabled":null}`, "disabled must be false"},
		} {
			t.Run(extension+"/"+tt.name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", "")
				path := openCodeConfigFile(home, extension)
				before := fmt.Sprintf("{\"userMetadata\":\"keep\",\"mcp\":{\"codegraph\":{\"type\":\"local\",\"command\":[\"codegraph\",\"serve\",\"--mcp\"]},\"servers\":{\"codegraph\":%s}}}\n", tt.entry)
				mustWrite(t, path, before)
				calls := 0
				for attempt := 0; attempt < 2; attempt++ {
					if !NeedsOpenCodeCodeGraphReconcile(home) {
						t.Errorf("attempt %d: unmet native condition hidden by legacy wiring", attempt)
					}
					result, err := ReconcileOpenCodeCodeGraph(home, countingRunner(&calls))
					if err == nil {
						t.Fatalf("attempt %d: reconcile error = nil, want native diagnostic", attempt)
					}
					for _, want := range []string{path, "mcp.servers.codegraph", "edit", tt.reason} {
						if !strings.Contains(err.Error(), want) {
							t.Errorf("diagnostic %q must name %q", err, want)
						}
					}
					if result.Changed || len(result.Files) != 0 {
						t.Errorf("attempt %d: native refusal reported writes: %#v", attempt, result)
					}
					assertUnchanged(t, path, before)
				}
				if calls != 0 {
					t.Errorf("installer calls = %d, want zero", calls)
				}
			})
		}
	}
}

// TestReconcileOpenCodeCodeGraphSettingsFilePriority: con opencode.json y
// opencode.jsonc a la vez, manda la entrada de CodeGraph del jsonc; el json
// solo se consulta si el jsonc no tiene entrada.
func TestReconcileOpenCodeCodeGraphSettingsFilePriority(t *testing.T) {
	valid := `{"type":"local","command":["codegraph","serve","--mcp"]}`
	disabled := `{"type":"local","command":["codegraph","serve","--mcp"],"disabled":true}`
	invalid := `{"type":"local","command":["other"]}`
	wrap := func(entry string) string { return `{"mcp":{"servers":{"codegraph":` + entry + `}}}` }
	for _, tt := range []struct {
		name, json, jsonc      string
		configured, diagnostic bool
	}{
		{"JSONC without entry", wrap(valid), "// metadatos\n" + `{"metadata":"keep"}`, true, false},
		{"valid JSONC over invalid JSON", wrap(invalid), wrap(valid), true, false},
		{"valid JSONC over disabled JSON", wrap(disabled), wrap(valid), true, false},
		{"disabled JSONC over valid JSON", wrap(valid), wrap(disabled), false, true},
		{"invalid JSONC over valid JSON", wrap(valid), wrap(invalid), false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", "")
			jsonPath, jsoncPath := openCodeConfigFile(home, ".json"), openCodeConfigFile(home, ".jsonc")
			mustWrite(t, jsonPath, tt.json)
			mustWrite(t, jsoncPath, tt.jsonc)
			calls := 0
			if got := NeedsOpenCodeCodeGraphReconcile(home); got == tt.configured {
				t.Errorf("needs reconcile = %v, configured = %v", got, tt.configured)
			}
			result, err := ReconcileOpenCodeCodeGraph(home, countingRunner(&calls))
			if (err != nil) != tt.diagnostic || result.Changed || len(result.Files) != 0 {
				t.Errorf("reconcile = (%#v, %v), want unchanged, error=%v", result, err, tt.diagnostic)
			}
			if err != nil && !strings.Contains(err.Error(), jsoncPath) {
				t.Errorf("diagnostic %q must name %q", err, jsoncPath)
			}
			assertUnchanged(t, jsonPath, tt.json)
			assertUnchanged(t, jsoncPath, tt.jsonc)
			if calls != 0 {
				t.Errorf("installer calls = %d, want zero", calls)
			}
		})
	}
}

// TestReconcileOpenCodeCodeGraphPinnedPathIsUserConfig: una entrada, nativa o
// heredada, que fija un proyecto con --path, --path= o -p es configuración del
// usuario, sea cual sea su interruptor de activación: ni instalador, ni error,
// ni reescritura.
func TestReconcileOpenCodeCodeGraphPinnedPathIsUserConfig(t *testing.T) {
	for _, extension := range []string{".json", ".jsonc"} {
		for _, tt := range []struct{ name, settings string }{
			{"native long path", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path","/other"]}}}}`},
			{"native equals path", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path=/work/my project"]}}}}`},
			{"native short path", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["C:\\Tools\\codegraph.exe","serve","-p","C:\\Work\\project","--mcp","--no-watch"]}}}}`},
			{"native disabled pinned path", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path","/other"],"disabled":true}}}}`},
			{"native pinned ignores enabled", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path","/x"],"enabled":false}}}}`},
			{"legacy pinned path", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path","/other"],"enabled":true}}}`},
			{"legacy short path", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","-p","/other","--no-watch","--mcp"]}}}`},
		} {
			t.Run(extension+"/"+tt.name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", "")
				path := openCodeConfigFile(home, extension)
				mustWrite(t, path, tt.settings)
				calls := 0
				for attempt := 0; attempt < 2; attempt++ {
					if NeedsOpenCodeCodeGraphReconcile(home) {
						t.Errorf("attempt %d: pinned path needs reconciliation", attempt)
					}
					result, err := ReconcileOpenCodeCodeGraph(home, countingRunner(&calls))
					if err != nil || result.Changed || len(result.Files) != 0 {
						t.Errorf("attempt %d: reconcile = (%#v, %v), want skipped success", attempt, result, err)
					}
					assertUnchanged(t, path, tt.settings)
				}
				if calls != 0 {
					t.Errorf("installer calls = %d, want zero", calls)
				}
			})
		}
	}
}

// TestInstallCodeGraphPinnedNativePathIsUserConfig: install y status tratan un
// proyecto fijado como configurado por el usuario.
func TestInstallCodeGraphPinnedNativePathIsUserConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", "")
	path := openCodeConfigFile(home, ".json")
	mustWrite(t, path, `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--path","/other"]}}}}`)
	if _, err := InjectCodeGraphGuidance(home); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	detector := DetectorFunc(func(string) (string, error) { return "/bin/codegraph", nil })
	previous := codeGraphInstalledVersion
	codeGraphInstalledVersion = func(string) (string, bool) { return codeGraphPin.Version, true }
	t.Cleanup(func() { codeGraphInstalledVersion = previous })
	calls := 0
	if _, err := InstallWithHome(model.CommunityToolCodeGraph, filepath.Join(home, "work"), home, countingRunner(&calls), detector); err != nil {
		t.Errorf("InstallWithHome() with pinned native path: %v", err)
	}
	if calls != 0 {
		t.Errorf("runner calls = %d, want zero", calls)
	}
	assertUnchanged(t, path, string(before))
	found := false
	for _, agent := range DetectStatus(model.CommunityToolCodeGraph, home, detector).Agents {
		if agent.Agent != model.AgentOpenCode {
			continue
		}
		found = true
		if !agent.Detected || !agent.Configured {
			t.Errorf("OpenCode status = detected %v configured %v (%q), want configured by the user pin", agent.Detected, agent.Configured, agent.Reason)
		}
	}
	if !found {
		t.Error("status did not report OpenCode")
	}
}
