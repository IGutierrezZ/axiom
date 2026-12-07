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
