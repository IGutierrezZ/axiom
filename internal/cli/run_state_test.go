package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

func TestMergeExplicitAgentInstallStatePreservesExistingAssignmentsWhenFreshStateIsEmpty(t *testing.T) {
	home := t.TempDir()
	if err := state.Write(home, state.InstallState{
		InstalledAgents: []string{"opencode"},
		ModelAssignments: map[string]state.ModelAssignmentState{
			"sdd-init": {ProviderID: "anthropic", ModelID: "claude-sonnet-4"},
		},
		ClaudeModelAssignments: map[string]string{
			"sdd-apply": "opus",
		},
		CodexModelAssignments: map[string]string{
			"sdd-apply": "low",
		},
		CodexCarrilModelAssignments: map[string]string{
			"sdd-strong": "gpt-5.5",
		},
		CodexPhaseModelAssignments: map[string]string{
			"sdd-verify": "gpt-5.4",
		},
	}); err != nil {
		t.Fatalf("state.Write: %v", err)
	}

	merged, err := mergeExplicitAgentInstallState(state.GlobalStore(home), state.InstallState{InstalledAgents: []string{"codex"}}, []string{"codex"}, InstallFlags{})
	if err != nil {
		t.Fatalf("mergeExplicitAgentInstallState() error = %v, want nil", err)
	}
	if got := merged.InstalledAgents; len(got) != 2 || got[0] != "opencode" || got[1] != "codex" {
		t.Fatalf("InstalledAgents = %#v, want [opencode codex]", got)
	}
	if merged.ModelAssignments["sdd-init"].ModelID != "claude-sonnet-4" {
		t.Fatalf("ModelAssignments not preserved: %#v", merged.ModelAssignments)
	}
	if merged.ClaudeModelAssignments["sdd-apply"] != "opus" {
		t.Fatalf("ClaudeModelAssignments not preserved: %#v", merged.ClaudeModelAssignments)
	}
	if merged.CodexModelAssignments["sdd-apply"] != "low" {
		t.Fatalf("CodexModelAssignments not preserved: %#v", merged.CodexModelAssignments)
	}
	if merged.CodexCarrilModelAssignments["sdd-strong"] != "gpt-5.5" {
		t.Fatalf("CodexCarrilModelAssignments not preserved: %#v", merged.CodexCarrilModelAssignments)
	}
	if merged.CodexPhaseModelAssignments["sdd-verify"] != "gpt-5.4" {
		t.Fatalf("CodexPhaseModelAssignments not preserved: %#v", merged.CodexPhaseModelAssignments)
	}
}

func TestMergeExplicitAgentInstallStateMergesOnlyExplicitSelectionField(t *testing.T) {
	original := state.InstallState{InstalledAgents: []string{"opencode"}, SelectionConfigured: true, Components: []model.ComponentID{model.ComponentEngram}, Skills: []model.SkillID{model.SkillCommentWriter}, SDDMode: model.SDDModeSingle, StrictTDD: true}
	fresh := state.InstallState{InstalledAgents: []string{"codex"}, SelectionConfigured: true, Components: []model.ComponentID{model.ComponentSDD}, Skills: []model.SkillID{model.SkillSDDInit}, SDDMode: model.SDDModeMulti}
	cases := []InstallFlags{{Components: []string{"sdd"}}, {Skills: []string{"sdd-init"}}, {SDDMode: "multi"}}
	wants := []string{"[sdd]|[comment-writer]|single|true", "[engram]|[sdd-init]|single|true", "[engram]|[comment-writer]|multi|true"}
	for i, flags := range cases {
		home := t.TempDir()
		if err := state.Write(home, original); err != nil {
			t.Fatal(err)
		}
		got, err := mergeExplicitAgentInstallState(state.GlobalStore(home), fresh, []string{"codex"}, flags)
		if key := fmt.Sprintf("%v|%v|%s|%t", got.Components, got.Skills, got.SDDMode, got.StrictTDD); err != nil || key != wants[i] {
			t.Errorf("flags %#v merged selection %s, err %v", flags, key, err)
		}
	}
}

func TestRunInstallPersistsConfiguredSelection(t *testing.T) {
	home := t.TempDir()
	original := osUserHomeDir
	osUserHomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { osUserHomeDir = original })
	// This test targets state persistence, not agent install behavior, so
	// simulate Cursor as already installed (its Detect checks for ~/.cursor)
	// — otherwise axiom correctly refuses to proceed for an undetected
	// desktop-app agent.
	if err := os.MkdirAll(filepath.Join(home, ".cursor"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.cursor): %v", err)
	}
	if _, err := RunInstall([]string{"--agent", "cursor", "--component", "persona", "--sdd-mode", "multi"}, system.DetectionResult{}); err != nil {
		t.Fatal(err)
	}
	got, err := state.Read(home)
	if err != nil || !got.SelectionConfigured || got.SDDMode != model.SDDModeMulti || len(got.Components) != 1 || got.Components[0] != model.ComponentPersona {
		t.Fatalf("persisted selection = %#v, err = %v", got, err)
	}
	wantDigest, err := managedAssetDigest()
	if err != nil {
		t.Fatal(err)
	}
	if got.ManagedAssetDigest != wantDigest {
		t.Fatalf("managed asset digest = %q, want %q", got.ManagedAssetDigest, wantDigest)
	}
}

func TestMergeExplicitAgentInstallStatePreservesFreshAssignments(t *testing.T) {
	home := t.TempDir()
	if err := state.Write(home, state.InstallState{
		InstalledAgents: []string{"opencode"},
		CodexModelAssignments: map[string]string{
			"sdd-apply": "low",
		},
	}); err != nil {
		t.Fatalf("state.Write: %v", err)
	}

	fresh := state.InstallState{
		InstalledAgents: []string{"codex"},
		CodexModelAssignments: codexEffortsToStrings(map[string]model.CodexEffort{
			"sdd-apply": model.CodexEffortHigh,
		}),
		CodexCarrilModelAssignments: map[string]string{
			"sdd-strong": "gpt-5.5",
		},
		CodexPhaseModelAssignments: map[string]string{
			"sdd-apply": "gpt-5.4",
		},
	}

	merged, err := mergeExplicitAgentInstallState(state.GlobalStore(home), fresh, []string{"codex"}, InstallFlags{})
	if err != nil {
		t.Fatalf("mergeExplicitAgentInstallState() error = %v, want nil", err)
	}
	if got := merged.InstalledAgents; len(got) != 2 || got[0] != "opencode" || got[1] != "codex" {
		t.Fatalf("InstalledAgents = %#v, want [opencode codex]", got)
	}
	if merged.CodexModelAssignments["sdd-apply"] != "high" {
		t.Fatalf("CodexModelAssignments[sdd-apply] = %q, want high", merged.CodexModelAssignments["sdd-apply"])
	}
	if merged.CodexCarrilModelAssignments["sdd-strong"] != "gpt-5.5" {
		t.Fatalf("CodexCarrilModelAssignments not preserved: %#v", merged.CodexCarrilModelAssignments)
	}
	if merged.CodexPhaseModelAssignments["sdd-apply"] != "gpt-5.4" {
		t.Fatalf("CodexPhaseModelAssignments not preserved: %#v", merged.CodexPhaseModelAssignments)
	}
}

// TestMergeExplicitAgentInstallStateFailsHonestlyOnCorruptState was renamed
// from TestMergeExplicitAgentInstallStateSkipsCorruptState (install/sync
// surface audit finding 2). The old assertion (ok == false, no error) let
// RunInstall silently return (result, nil) on an unreadable/corrupted
// ~/.gentle-ai/state.json — the pipeline ran to completion, but the user's
// agent selection was never persisted and the CLI reported success anyway.
// The honest contract is: an unreadable existing state during an explicit
// `--agent` install must fail loudly instead of vanishing.
func TestMergeExplicitAgentInstallStateFailsHonestlyOnCorruptState(t *testing.T) {
	home := t.TempDir()
	statePath := state.Path(home)
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(statePath, []byte("{not valid json\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, err := mergeExplicitAgentInstallState(state.GlobalStore(home), state.InstallState{InstalledAgents: []string{"codex"}}, []string{"codex"}, InstallFlags{})
	if err == nil {
		t.Fatal("mergeExplicitAgentInstallState() error = nil for corrupt state, want a non-nil error")
	}
}

// TestRunInstallFailsHonestlyWhenExistingStateIsCorruptDuringExplicitAgentInstall
// closes install/sync surface audit finding 2: previously, `gentle-ai install
// --agent X` against a corrupted ~/.gentle-ai/state.json completed the whole
// pipeline (files written, verification passed) and RunInstall returned
// (result, nil) -- reported success -- WITHOUT ever calling state.Write. The
// user believed the install fully completed; state.json stayed corrupted
// forever, silently breaking every future `axiom sync`.
func TestRunInstallFailsHonestlyWhenExistingStateIsCorruptDuringExplicitAgentInstall(t *testing.T) {
	home := t.TempDir()
	original := osUserHomeDir
	osUserHomeDir = func() (string, error) { return home, nil }
	t.Cleanup(func() { osUserHomeDir = original })

	statePath := state.Path(home)
	if err := os.MkdirAll(filepath.Dir(statePath), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(statePath, []byte("{not valid json\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	_, err := RunInstall([]string{"--agent", "cursor"}, system.DetectionResult{})
	if err == nil {
		t.Fatal("RunInstall() error = nil, want an error naming the unreadable install state instead of a silent success")
	}
}

// H-146: un --agent con --skills sobre un estado sin selección configurada (por
// ejemplo, la semilla global de un proyecto nuevo) guarda la selección de esta
// ejecución, y sync la restaura. Un --agent sin campos de selección no la fija.
func TestMergeExplicitAgentInstallStateAdoptsExplicitSelectionWithoutPriorOne(t *testing.T) {
	var fresh state.InstallState
	fresh.InstalledAgents = []string{"claude-code"}
	fresh.SetSelection(model.Selection{Components: []model.ComponentID{model.ComponentSkills, model.ComponentSDD}, Skills: []model.SkillID{model.SkillGoTesting}, SDDMode: model.SDDModeMulti})

	home := t.TempDir()
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{"opencode"}}); err != nil {
		t.Fatal(err)
	}
	got, err := mergeExplicitAgentInstallState(state.GlobalStore(home), fresh, []string{"claude-code"}, InstallFlags{Agents: []string{"claude-code"}, Skills: []string{"go-testing"}})
	if err != nil {
		t.Fatal(err)
	}
	if key := fmt.Sprintf("%t|%v|%v|%s", got.SelectionConfigured, got.Components, got.Skills, got.SDDMode); key != "true|[skills sdd]|[go-testing]|multi" {
		t.Fatalf("selección fusionada = %s, se esperaba la de la ejecución", key)
	}
	var restored model.Selection
	RestorePersistedSelection(&restored, got, SyncFlags{})
	if len(restored.Skills) != 1 || restored.Skills[0] != model.SkillGoTesting {
		t.Fatalf("sync restaura skills %v, se esperaba [go-testing]", restored.Skills)
	}

	got, err = mergeExplicitAgentInstallState(state.GlobalStore(home), fresh, []string{"claude-code"}, InstallFlags{Agents: []string{"claude-code"}})
	if err != nil || got.SelectionConfigured || len(got.Skills) != 0 {
		t.Fatalf("sin campos de selección no debe fijarse: %#v, err %v", got, err)
	}
}
