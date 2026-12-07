package sdd

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/assets"
	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// orchestratorTaskRules devuelve, en orden de documento, las reglas de
// permission.task del orquestador: el orden con el que OpenCode resuelve la
// última coincidencia.
func orchestratorTaskRules(t *testing.T, raw []byte) [][2]string {
	t.Helper()
	var root struct {
		Agent map[string]struct {
			Permission map[string]json.RawMessage `json:"permission"`
		} `json:"agent"`
	}
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatalf("decode settings: %v\n%s", err, raw)
	}
	decoder := json.NewDecoder(strings.NewReader(string(root.Agent["axiom-orchestrator"].Permission["task"])))
	if _, err := decoder.Token(); err != nil {
		t.Fatalf("permission.task is not an object: %v\n%s", err, raw)
	}
	var rules [][2]string
	for decoder.More() {
		key, _ := decoder.Token()
		var action string
		if err := decoder.Decode(&action); err != nil {
			t.Fatalf("decode rule %v: %v", key, err)
		}
		rules = append(rules, [2]string{key.(string), action})
	}
	return rules
}

// Una actualización que añade una fase al orquestador la deja detrás del
// "*": "deny" de permission.task, como una instalación limpia: si quedara
// delante, el catch-all la anularía y el orquestador no podría delegar en ella.
func TestSDDOverlayUpgradeKeepsNewPhaseAfterTaskDeny(t *testing.T) {
	for _, mode := range []model.SDDModeID{model.SDDModeSingle, model.SDDModeMulti} {
		t.Run(string(mode), func(t *testing.T) {
			overlay, err := assets.Read(overlayAssetPath(mode))
			if err != nil {
				t.Fatalf("read overlay: %v", err)
			}
			var parsed struct {
				Agent map[string]json.RawMessage `json:"agent"`
			}
			var orchestrator struct {
				Permission struct {
					Task struct {
						Replace map[string]string `json:"__replace__"`
					} `json:"task"`
				} `json:"permission"`
			}
			if err := json.Unmarshal([]byte(overlay), &parsed); err != nil {
				t.Fatalf("decode overlay: %v", err)
			}
			if err := json.Unmarshal(parsed.Agent["axiom-orchestrator"], &orchestrator); err != nil {
				t.Fatalf("decode overlay orchestrator: %v", err)
			}
			current := orchestrator.Permission.Task.Replace
			if current["*"] != "deny" || current["sdd-research"] != "allow" {
				t.Fatalf("overlay task permission changed shape: %v", current)
			}
			older := map[string]string{}
			for key, action := range current {
				if key != "sdd-research" {
					older[key] = action
				}
			}
			base, err := json.Marshal(map[string]any{"agent": map[string]any{"axiom-orchestrator": map[string]any{"permission": map[string]any{"task": older}}}})
			if err != nil {
				t.Fatal(err)
			}

			merged, err := filemerge.MergeJSONObjectsForPath(filepath.Join(t.TempDir(), "opencode.json"), base, []byte(overlay))
			if err != nil {
				t.Fatalf("merge: %v", err)
			}
			rules := orchestratorTaskRules(t, merged)
			if len(rules) != len(current) || rules[0] != [2]string{"*", "deny"} {
				t.Fatalf("task rules = %v, want the catch-all deny first and %d rules", rules, len(current))
			}
			for _, rule := range rules[1:] {
				if current[rule[0]] != rule[1] || rule[1] != "allow" {
					t.Fatalf("task rule %v after the catch-all, want an overlay allow; rules %v", rule, rules)
				}
			}
		})
	}
}
