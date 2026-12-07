package uninstall

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// userPermission es la política del usuario: OpenCode resuelve por última
// coincidencia, así que "make deploy" queda anulada por el catch-all que la sigue.
// Ordenar las claves la pondría detrás de "*" y la haría ganar.
const userPermission = `"permission":{"webfetch":"ask","bash":{"make deploy":"ask","*":"allow"}}`

// keysInOrder devuelve las claves del objeto JSON en path en el orden del documento,
// ignorando un BOM inicial.
func keysInOrder(t *testing.T, raw []byte, path ...string) []string {
	t.Helper()
	current := json.RawMessage(bytes.TrimPrefix(raw, []byte(utf8BOM)))
	for _, key := range path {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(current, &object); err != nil {
			t.Fatalf("decode %v in %q: %v", path, raw, err)
		}
		next, ok := object[key]
		if !ok {
			t.Fatalf("missing %q of %v in %q", key, path, raw)
		}
		current = next
	}
	dec := json.NewDecoder(bytes.NewReader(current))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		t.Fatalf("%v is not an object in %q", path, raw)
	}
	var keys []string
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			t.Fatalf("read key of %v in %q: %v", path, raw, err)
		}
		keys = append(keys, token.(string))
		var ignored json.RawMessage
		if err := dec.Decode(&ignored); err != nil {
			t.Fatalf("read value of %v in %q: %v", path, raw, err)
		}
	}
	return keys
}

// assertUserPermissionKept comprueba que raw empieza por un solo BOM y conserva el
// orden de las reglas de userPermission.
func assertUserPermissionKept(t *testing.T, raw []byte) {
	t.Helper()
	if !bytes.HasPrefix(raw, []byte(utf8BOM)) || bytes.HasPrefix(raw[len(utf8BOM):], []byte(utf8BOM)) {
		t.Fatalf("want exactly one leading BOM, got %q", raw)
	}
	if got, want := keysInOrder(t, raw, "permission"), []string{"webfetch", "bash"}; !slices.Equal(got, want) {
		t.Fatalf("permission keys = %q, want %q (user order) in %q", got, want, raw)
	}
	if got, want := keysInOrder(t, raw, "permission", "bash"), []string{"make deploy", "*"}; !slices.Equal(got, want) {
		t.Fatalf("permission.bash rules = %q, want %q (user order) in %q", got, want, raw)
	}
}

// Cada limpieza JSON de la desinstalación reescribe el documento sin reordenar las
// reglas de permission del usuario ni perder el BOM.
func TestUninstallJSONRewritesKeepPermissionOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		run  func([]byte) ([]byte, bool, error)
	}{
		{
			name: "removeJSONPaths",
			body: `{"agent":{"sdd-apply":{"mode":"subagent"}},` + userPermission + `}`,
			run: func(raw []byte) ([]byte, bool, error) {
				return removeJSONPaths(raw, jsonPath{"agent", "sdd-apply"})
			},
		},
		{
			name: "removeOverlayEntries",
			body: `{"permission":{"webfetch":"ask","bash":{"make deploy":"ask","*":"allow","git push *":"ask"}}}`,
			run: func(raw []byte) ([]byte, bool, error) {
				return removeOverlayEntries(raw, []byte(`{"permission":{"bash":{"git push *":"ask"}}}`))
			},
		},
		{
			name: "removeManagedAgentEntries",
			body: `{"agent":{"axiom-orchestrator":{"__managed_by":"axiom/sdd"},"mio":{"mode":"subagent"}},` + userPermission + `}`,
			run:  removeManagedAgentEntries,
		},
		{
			name: "removeDefaultOpenCodeShare",
			body: `{"share":"disabled",` + userPermission + `}`,
			run:  removeDefaultOpenCodeShare,
		},
		{
			name: "instructionsEntryRemoval",
			body: `{"instructions":["AXIOM.md","MIO.md"],` + userPermission + `}`,
			run:  instructionsEntryRemoval("AXIOM.md"),
		},
		{
			name: "contextFileNameRemoval",
			body: `{"context":{"fileName":["MIO.md","AXIOM.md"]},` + userPermission + `}`,
			run:  contextFileNameRemoval("AXIOM.md", nil),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, changed, err := tc.run([]byte(utf8BOM + tc.body))
			if err != nil || !changed {
				t.Fatalf("cleanup = (%q, %v, %v), want changed", got, changed, err)
			}
			assertUserPermissionKept(t, got)
		})
	}
}

// Desinstalar el SDD y los permisos de OpenCode de un opencode.json con BOM retira lo
// de Axiom y deja el BOM y la política del usuario como estaban.
func TestOpenCodeUninstallKeepsBOMAndPermissionOrder(t *testing.T) {
	homeDir := t.TempDir()
	svc, err := NewService(homeDir, t.TempDir(), "dev")
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	adapter, ok := svc.registry.Get(model.AgentOpenCode)
	if !ok {
		t.Fatal("OpenCode adapter not found in registry")
	}
	settingsPath := adapter.SettingsPath(homeDir)
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := utf8BOM + `{
  "agent": {
    "axiom-orchestrator": {"__managed_by": "axiom/sdd"},
    "sdd-apply": {"mode": "subagent", "model": "anthropic:claude-sonnet-4"},
    "mio": {"mode": "subagent"}
  },
  "permission": {
    "webfetch": "ask",
    "bash": {"make deploy": "ask", "*": "allow", "git push *": "ask"}
  },
  "share": "disabled"
}
`
	if err := os.WriteFile(settingsPath, []byte(seed), 0o644); err != nil {
		t.Fatal(err)
	}

	ops, _, err := svc.componentOperations(adapter, model.ComponentSDD)
	if err != nil {
		t.Fatalf("componentOperations(SDD) error = %v", err)
	}
	rewrites := 0
	for _, op := range ops {
		if op.typeID != opRewriteFile || op.path != settingsPath {
			continue
		}
		rewrites++
		if _, _, err := op.apply(op.path); err != nil {
			t.Fatalf("settings rewrite error = %v", err)
		}
	}
	if rewrites == 0 {
		t.Fatalf("no settings rewrite operation for %q", settingsPath)
	}
	applyPermissionOperations(t, homeDir, model.AgentOpenCode)

	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatalf("ReadFile(settings) error = %v", err)
	}
	assertUserPermissionKept(t, raw)
	if got, want := keysInOrder(t, raw, "agent"), []string{"mio"}; !slices.Equal(got, want) {
		t.Fatalf("agent keys = %q, want %q in %q", got, want, raw)
	}
	if got := keysInOrder(t, raw); slices.Contains(got, "share") {
		t.Fatalf("share = disabled should be removed, got keys %q in %q", got, raw)
	}
}
