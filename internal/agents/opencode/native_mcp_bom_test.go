package opencode

import (
	"os"
	"path/filepath"
	"testing"
)

// A leading UTF-8 BOM must not hide the CodeGraph entry: a BOM-prefixed config
// would otherwise read as missing wiring and run the installer for nothing.
func TestCodeGraphWiringToleratesUTF8BOM(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	for _, ext := range []string{".json", ".jsonc"} {
		for _, tt := range []struct {
			name, body string
			effective  bool
		}{
			{"legacy canonical", `{"mcp":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"enabled":true}}}`, true},
			{"native canonical", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"]}}}}`, true},
			{"native with comment", "{\n  // keep\n  \"mcp\": {\"servers\": {\"codegraph\": {\"type\": \"local\", \"command\": [\"codegraph\", \"serve\", \"--mcp\"]},},},\n}\n", true},
			{"native disabled", `{"mcp":{"servers":{"codegraph":{"type":"local","command":["codegraph","serve","--mcp"],"disabled":true}}}}`, false},
		} {
			t.Run(ext+"/"+tt.name, func(t *testing.T) {
				home := t.TempDir()
				t.Setenv("XDG_CONFIG_HOME", "")
				a := NewAdapter()
				path := filepath.Join(home, ".config", "opencode", "opencode"+ext)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(bom+tt.body), 0o600); err != nil {
					t.Fatal(err)
				}
				gotPath, got := a.EffectiveCodeGraphWiring(home)
				if got != tt.effective || (got && gotPath != path) {
					t.Errorf("EffectiveCodeGraphWiring() = (%q, %v), want %v at %q", gotPath, got, tt.effective, path)
				}
			})
		}
	}
}
