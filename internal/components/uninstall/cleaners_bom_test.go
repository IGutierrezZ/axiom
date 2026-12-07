package uninstall

import (
	"bytes"
	"strings"
	"testing"
)

const utf8BOM = "\xEF\xBB\xBF"

// Un JSON con BOM se lee como el mismo documento sin ella: antes la desinstalación
// fallaba con «invalid character 'ï'».
func TestUnmarshalJSONObjectAcceptsBOM(t *testing.T) {
	for _, raw := range []string{
		utf8BOM + `{"user":"kept"}`,
		utf8BOM + "{\n  // nota\n  \"user\": \"kept\",\n}\n",
	} {
		root, err := unmarshalJSONObject([]byte(raw))
		if err != nil {
			t.Fatalf("unmarshalJSONObject(%q) error = %v", raw, err)
		}
		if root["user"] != "kept" {
			t.Fatalf("unmarshalJSONObject(%q) = %v", raw, root)
		}
	}
	if !jsonIsEmptyObject([]byte(utf8BOM + "{}\n")) {
		t.Fatal("jsonIsEmptyObject(BOM + {}) = false, want true")
	}
}

// Las reescrituras de la desinstalación conservan la BOM del fichero, una sola vez,
// y el resto de la salida es la misma que sin ella (fin de línea incluido).
func TestUninstallJSONRewritesKeepBOM(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		run  func([]byte) ([]byte, bool, error)
	}{
		{
			name: "removeJSONPaths CRLF",
			body: "{\r\n  \"outputStyle\": \"Axiom\",\r\n  \"userSetting\": true\r\n}\r\n",
			run: func(raw []byte) ([]byte, bool, error) {
				return removeJSONPaths(raw, jsonPath{"outputStyle"})
			},
		},
		{
			name: "removeOverlayEntries",
			body: `{"permissions":{"deny":["Read(.env)","Bash(user)"]},"user":1}`,
			run: func(raw []byte) ([]byte, bool, error) {
				return removeOverlayEntries(raw, []byte(`{"permissions":{"deny":["Read(.env)"]}}`))
			},
		},
		{
			name: "removeDefaultOpenCodeShare",
			body: `{"share":"disabled","user":1}`,
			run:  removeDefaultOpenCodeShare,
		},
		{
			name: "removeSkillRegistryHook",
			body: `{"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"axiom autofetch run"}]}]},"user":1}`,
			run: func(raw []byte) ([]byte, bool, error) {
				return removeSkillRegistryHook(raw, "")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, changed, err := tc.run([]byte(utf8BOM + tc.body))
			if err != nil || !changed {
				t.Fatalf("BOM cleanup = (%q, %v, %v), want changed", got, changed, err)
			}
			plain, plainChanged, err := tc.run([]byte(tc.body))
			if err != nil || !plainChanged {
				t.Fatalf("plain cleanup = (%q, %v, %v), want changed", plain, plainChanged, err)
			}
			if bytes.HasPrefix(plain, []byte(utf8BOM)) {
				t.Fatalf("plain cleanup gained a BOM: %q", plain)
			}
			if !bytes.Equal(got, append([]byte(utf8BOM), plain...)) {
				t.Fatalf("BOM output differs from plain output beyond the BOM:\nbom:   %q\nplain: %q", got, plain)
			}
			if !strings.Contains(string(got), `"user`) {
				t.Fatalf("cleanup lost the user's keys: %q", got)
			}
		})
	}
}
