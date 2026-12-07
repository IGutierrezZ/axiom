package filemerge

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// bashRuleOrder returns the keys of permission.bash in document order, the order
// OpenCode uses to resolve the last matching rule.
func bashRuleOrder(t *testing.T, raw []byte) []string {
	t.Helper()
	var root struct {
		Permission map[string]json.RawMessage `json:"permission"`
	}
	if err := json.Unmarshal(normalizeJSON(raw), &root); err != nil {
		t.Fatalf("decode merged document: %v\n%s", err, raw)
	}
	decoder := json.NewDecoder(strings.NewReader(string(root.Permission["bash"])))
	if _, err := decoder.Token(); err != nil {
		t.Fatalf("permission.bash is not an object: %v\n%s", err, raw)
	}
	var keys []string
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			t.Fatal(err)
		}
		var ignored json.RawMessage
		if err := decoder.Decode(&ignored); err != nil {
			t.Fatal(err)
		}
		keys = append(keys, key.(string))
	}
	return keys
}

// A user catch-all allow overrides every rule placed before it. Added rules go
// right after it, wherever the user put it, and the user's rules keep their
// place: the rule before the catch-all keeps the resolution it had.
func TestPermissionMergeInsertsAddedRulesAfterUserCatchAllAllow(t *testing.T) {
	base := []byte(`{"permission":{"bash":{"make deploy":"ask","*":"allow","rm *":"deny"}}}`)
	overlay := []byte(`{"permission":{"bash":{"ssh *":"ask","git push":"ask"}}}`)
	want := []string{"make deploy", "*", "git push", "ssh *", "rm *"}
	for _, tc := range []struct {
		name  string
		merge func() ([]byte, error)
	}{
		{"objects", func() ([]byte, error) { return MergeJSONObjects(base, overlay) }},
		{"defaults json", func() ([]byte, error) { return MergeJSONDefaultsForPath("opencode.json", base, overlay) }},
		{"defaults jsonc", func() ([]byte, error) { return MergeJSONDefaultsForPath("opencode.jsonc", base, overlay) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.merge()
			if err != nil {
				t.Fatal(err)
			}
			if order := bashRuleOrder(t, got); !slices.Equal(order, want) {
				t.Fatalf("rule order = %q, want %q", order, want)
			}
		})
	}
}

// An initial catch-all allow keeps working as before: added rules follow it.
func TestPermissionMergeKeepsInitialUserCatchAllAllowFirst(t *testing.T) {
	got, err := MergeJSONDefaultsForPath("opencode.json", []byte(`{"permission":{"bash":{"*":"allow","rm *":"deny"}}}`), []byte(`{"permission":{"bash":{"ssh *":"ask"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if order, want := bashRuleOrder(t, got), []string{"*", "ssh *", "rm *"}; !slices.Equal(order, want) {
		t.Fatalf("rule order = %q, want %q", order, want)
	}
}

// Only a catch-all allow moves the added rules: with a user catch-all deny they
// still precede every user rule, so the user's deny keeps the last word.
func TestPermissionMergeLeavesUserCatchAllDenyLast(t *testing.T) {
	got, err := MergeJSONDefaultsForPath("opencode.json", []byte(`{"permission":{"bash":{"git status":"allow","*":"deny"}}}`), []byte(`{"permission":{"bash":{"ssh *":"ask"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if order, want := bashRuleOrder(t, got), []string{"ssh *", "git status", "*"}; !slices.Equal(order, want) {
		t.Fatalf("rule order = %q, want %q", order, want)
	}
}

// An added catch-all precedes every added rule, including keys that sort before
// '*' (a quote, for example), so last-match-wins never lets it override them.
func TestPermissionMergeKeepsAddedCatchAllAheadOfAddedRules(t *testing.T) {
	overlay := []byte(`{"permission":{"bash":{"'ssh' *":"deny","*":"allow","\"rsync\" *":"deny","git push":"ask"}}}`)
	for _, tc := range []struct {
		name, base string
		want       []string
	}{
		{"empty base", `{}`, []string{"*", `"rsync" *`, "'ssh' *", "git push"}},
		{"base with a user rule", `{"permission":{"bash":{"git status":"allow"}}}`, []string{"*", `"rsync" *`, "'ssh' *", "git push", "git status"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MergeJSONObjects([]byte(tc.base), overlay)
			if err != nil {
				t.Fatal(err)
			}
			if order := bashRuleOrder(t, got); !slices.Equal(order, tc.want) {
				t.Fatalf("rule order = %q, want %q", order, tc.want)
			}
		})
	}
}

// ruleOrderAt returns the keys of the object at path in document order.
func ruleOrderAt(t *testing.T, raw []byte, path ...string) []string {
	t.Helper()
	node := json.RawMessage(normalizeJSON(raw))
	for _, key := range path {
		var object map[string]json.RawMessage
		if err := json.Unmarshal(node, &object); err != nil {
			t.Fatalf("decode %v: %v\n%s", path, err, raw)
		}
		node = object[key]
	}
	decoder := json.NewDecoder(strings.NewReader(string(node)))
	if _, err := decoder.Token(); err != nil {
		t.Fatalf("%v is not an object: %v\n%s", path, err, raw)
	}
	var keys []string
	for decoder.More() {
		key, _ := decoder.Token()
		var ignored json.RawMessage
		if err := decoder.Decode(&ignored); err != nil {
			t.Fatalf("decode %v: %v\n%s", path, err, raw)
		}
		keys = append(keys, key.(string))
	}
	return keys
}

// Un objeto de permisos que el overlay sustituye con __replace__ es entero de
// Axiom: al actualizar, una regla nueva no puede quedar delante del "*": "deny"
// existente, porque OpenCode resuelve por última coincidencia y la anularía.
func TestReplacedTaskPermissionKeepsCatchAllFirstOnUpgrade(t *testing.T) {
	base := `{"agent":{"axiom-orchestrator":{"mode":"primary","permission":{"question":"allow","task":{"*":"deny","general":"allow","explore":"allow","sdd-init":"allow","sdd-apply":"allow"}}}}}`
	overlay := `{"agent":{"axiom-orchestrator":{"permission":{"task":{"__replace__":{"*":"deny","general":"allow","explore":"allow","sdd-init":"allow","sdd-research":"allow","sdd-apply":"allow"}}}}}}`
	want := []string{"*", "explore", "general", "sdd-apply", "sdd-init", "sdd-research"}
	task := []string{"agent", "axiom-orchestrator", "permission", "task"}
	for name, merge := range map[string]func() ([]byte, error){
		"objects":        func() ([]byte, error) { return MergeJSONObjects([]byte(base), []byte(overlay)) },
		"preserve jsonc": func() ([]byte, error) { return MergeJSONObjectsPreserveJSONC([]byte(base), []byte(overlay)) },
		"jsonc path": func() ([]byte, error) {
			return MergeJSONObjectsForPath("opencode.jsonc", []byte("// configuración\n"+base), []byte(overlay))
		},
		"fresh install": func() ([]byte, error) { return MergeJSONObjects([]byte(`{}`), []byte(overlay)) },
	} {
		t.Run(name, func(t *testing.T) {
			out, err := merge()
			if err != nil {
				t.Fatalf("merge: %v", err)
			}
			if got := ruleOrderAt(t, out, task...); !slices.Equal(got, want) {
				t.Fatalf("task order = %v, want %v\n%s", got, want, out)
			}
		})
	}
}

// Solo el objeto sustituido sigue el orden canónico: un mapa agent sustituido
// entero con agentes leídos del propio fichero conserva el orden de las reglas
// del usuario que contiene.
func TestReplacedAgentMapKeepsUserRuleOrder(t *testing.T) {
	agent := `{"revisor":{"permission":{"bash":{"git push *":"deny","*":"allow","git status":"ask"}}}}`
	base := `{"agent":` + agent + `}`
	overlay := `{"agent":{"__replace__":` + agent + `}}`
	want := []string{"git push *", "*", "git status"}
	for name, merge := range map[string]func([]byte, []byte) ([]byte, error){
		"objects":        MergeJSONObjects,
		"preserve jsonc": MergeJSONObjectsPreserveJSONC,
	} {
		out, err := merge([]byte(base), []byte(overlay))
		if err != nil {
			t.Fatalf("%s: merge: %v", name, err)
		}
		if got := ruleOrderAt(t, out, "agent", "revisor", "permission", "bash"); !slices.Equal(got, want) {
			t.Fatalf("%s: bash order = %v, want %v\n%s", name, got, want, out)
		}
	}
}
