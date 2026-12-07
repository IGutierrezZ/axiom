package opencode

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeOpenCodeSettings escribe body en el fichero de configuración que
// devuelve SettingsPath y lo devuelve.
func writeOpenCodeSettings(t *testing.T, a *Adapter, home, body string) string {
	t.Helper()
	path := a.SettingsPath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestNativeCodeGraphWiring(t *testing.T) {
	for _, tt := range []struct {
		name, body string
		want       bool
	}{
		{"native", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"]}}}}`, true},
		{"legacy canonical", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"enabled":true}}}`, true},
		{"legacy no watch", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp","--no-watch"]}}}`, true},
		{"legacy disabled", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"enabled":false}}}`, false},
		{"native disabled shadows legacy", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"]},"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"disabled":true}}}}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", "")
			a := NewAdapter()
			writeOpenCodeSettings(t, a, home, tt.body)
			_, got := a.EffectiveCodeGraphWiring(home)
			if got != tt.want {
				t.Fatalf("configured=%v want %v", got, tt.want)
			}
		})
	}
}

// TestNativeCodeGraphCommandVariants fija qué órdenes de `codegraph serve`
// cuentan como cableado efectivo y cuáles fijan un proyecto (configuración del
// usuario). Las opciones son las de `codegraph serve --help` de la versión
// fijada: --mcp, -p/--path, --no-watch y --no-telemetry.
func TestNativeCodeGraphCommandVariants(t *testing.T) {
	for _, tt := range []struct {
		name, command     string
		effective, pinned bool
	}{
		{"canonical", `["codegraph","serve","--mcp"]`, true, false},
		{"no watch", `["codegraph","serve","--mcp","--no-watch"]`, true, false},
		{"no telemetry", `["codegraph","serve","--no-telemetry","--mcp"]`, true, false},
		{"absolute POSIX", `["/opt/tools/codegraph","serve","--mcp"]`, true, false},
		{"absolute Windows", `["C:\\Tools\\codegraph.exe","serve","--mcp","--no-watch"]`, true, false},
		{"absolute Windows npm shim", `["C:\\Tools\\codegraph.cmd","serve","--mcp"]`, true, false},
		{"absolute Windows forward slashes", `["c:/Tools/CodeGraph.EXE","serve","--mcp"]`, true, false},
		{"UNC path", `["\\\\server\\share\\codegraph.cmd","serve","--mcp"]`, true, false},
		// Un proyecto fijado ignora el rootUri del cliente.
		{"pinned long path", `["codegraph","serve","--mcp","--path","/other"]`, false, true},
		{"pinned equals path", `["codegraph","serve","--mcp","--path=/work/my project"]`, false, true},
		{"pinned short path and no watch", `["codegraph","serve","-p","/work/project","--no-watch","--mcp"]`, false, true},
		{"empty equals path", `["codegraph","serve","--mcp","--path="]`, false, false},
		{"missing path value", `["codegraph","serve","--mcp","--path"]`, false, false},
		{"empty path value", `["codegraph","serve","--mcp","-p",""]`, false, false},
		{"flag as path value", `["codegraph","serve","--path","--mcp"]`, false, false},
		{"pinned without mcp", `["codegraph","serve","--path","/other"]`, false, false},
		{"relative executable", `["tools/codegraph","serve","--mcp"]`, false, false},
		{"bare Windows executable", `["codegraph.exe","serve","--mcp"]`, false, false},
		{"wrong POSIX basename", `["/opt/tools/not-codegraph","serve","--mcp"]`, false, false},
		{"wrong Windows basename", `["C:\\Tools\\other.exe","serve","--mcp"]`, false, false},
		{"missing mcp", `["codegraph","serve","--no-watch"]`, false, false},
		{"wrong subcommand", `["codegraph","install","--mcp"]`, false, false},
		{"unknown flag", `["codegraph","serve","--mcp","--invented"]`, false, false},
		{"extra positional", `["codegraph","serve","--mcp","project"]`, false, false},
		{"numeric executable", `[42,"serve","--mcp"]`, false, false},
		{"numeric path", `["codegraph","serve","--mcp","--path",42]`, false, false},
		{"boolean option", `["codegraph","serve","--mcp",true]`, false, false},
		{"null option", `["codegraph","serve","--mcp",null]`, false, false},
		{"object option", `["codegraph","serve","--mcp",{}]`, false, false},
		{"string command", `"codegraph serve --mcp"`, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", "")
			a := NewAdapter()
			path := writeOpenCodeSettings(t, a, home, fmt.Sprintf(`{"mcp":{"servers":{"codegraph":{"type":"local","command":%s}}}}`, tt.command))
			gotPath, effective := a.EffectiveCodeGraphWiring(home)
			if effective != tt.effective || (effective && gotPath != path) {
				t.Errorf("EffectiveCodeGraphWiring() = (%q, %v), want configured=%v at %q", gotPath, effective, tt.effective, path)
			}
			pinnedPath, pinned := a.PinnedCodeGraphPath(home)
			if pinned != tt.pinned || (pinned && pinnedPath != path) {
				t.Errorf("PinnedCodeGraphPath() = (%q, %v), want pinned=%v at %q", pinnedPath, pinned, tt.pinned, path)
			}
			err := a.NativeCodeGraphWiringError(home)
			if wantErr := !tt.effective && !tt.pinned; (err != nil) != wantErr {
				t.Errorf("NativeCodeGraphWiringError() = %v, want error=%v", err, wantErr)
			}
		})
	}
}

// TestNativeCodeGraphWiringErrorNamesTheUnmetCondition fija que el diagnóstico
// nombra el fichero, la clave y la condición incumplida, y que sin entrada
// nativa (o con una legada) no hay diagnóstico: el instalador sigue siendo el
// camino.
func TestNativeCodeGraphWiringErrorNamesTheUnmetCondition(t *testing.T) {
	for _, tt := range []struct {
		name, body, reason string
	}{
		{"disabled", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"disabled":true}}}}`, "enable or remove this entry to complete sync"},
		{"non boolean disabled", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"disabled":"false"}}}}`, "disabled must be false"},
		{"remote type", `{"mcp":{"servers":{"codegraph":{"type":"remote","command":["codegraph","serve","--mcp"]}}}}`, "type must be local"},
		{"other program", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["other","serve","--mcp"]}}}}`, "command must be"},
		{"legacy only", `{"mcp":{"codegraph":{"type":"local","command":["other"]}}}`, ""},
		{"no entry", `{"mcp":{"servers":{"other":{"type":"local","command":["other"]}}}}`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", "")
			a := NewAdapter()
			path := writeOpenCodeSettings(t, a, home, tt.body)
			err := a.NativeCodeGraphWiringError(home)
			if tt.reason == "" {
				if err != nil {
					t.Fatalf("NativeCodeGraphWiringError() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("NativeCodeGraphWiringError() = nil, want diagnostic")
			}
			for _, want := range []string{path, "mcp.servers.codegraph", tt.reason, "codegraph serve --mcp"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("diagnostic %q must name %q", err, want)
				}
			}
		})
	}
}

// TestNativeCodeGraphSettingsFilePriority fija que opencode.jsonc manda: si
// tiene entrada de CodeGraph, opencode.json no se consulta aunque esa entrada
// sea inválida; si no tiene, la entrada de opencode.json es la autoritativa.
func TestNativeCodeGraphSettingsFilePriority(t *testing.T) {
	valid := `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"]}}}}`
	disabledLegacy := `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"enabled":false}}}`
	for _, tt := range []struct {
		name, json, jsonc string
		wantJSONC, effect bool
	}{
		{"disabled legacy JSONC shadows valid JSON", valid, disabledLegacy, true, false},
		{"valid JSONC over invalid JSON", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["other"]}}}}`, valid, true, true},
		{"JSONC without entry falls back to JSON", valid, "// sin CodeGraph\n{\"metadata\":\"keep\"}", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", "")
			a := NewAdapter()
			dir := ConfigPath(home)
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			jsonPath, jsoncPath := filepath.Join(dir, "opencode.json"), filepath.Join(dir, "opencode.jsonc")
			for file, body := range map[string]string{jsonPath: tt.json, jsoncPath: tt.jsonc} {
				if err := os.WriteFile(file, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			wantPath := jsonPath
			if tt.wantJSONC {
				wantPath = jsoncPath
			}
			gotPath, effective := a.EffectiveCodeGraphWiring(home)
			if effective != tt.effect || (effective && gotPath != wantPath) {
				t.Errorf("EffectiveCodeGraphWiring() = (%q, %v), want (%q, %v)", gotPath, effective, wantPath, tt.effect)
			}
			if err := a.NativeCodeGraphWiringError(home); err != nil {
				t.Errorf("NativeCodeGraphWiringError() = %v, want nil", err)
			}
		})
	}
}
