package model_test

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// TestClaudeModelAliasValid verifies that Valid accepts exactly the four
// known aliases and rejects empty, unknown, uppercase, and full-model-ID inputs.
func TestClaudeModelAliasValid(t *testing.T) {
	tests := []struct {
		name  string
		input model.ClaudeModelAlias
		want  bool
	}{
		{"fable", model.ClaudeModelFable, true},
		{"opus", model.ClaudeModelOpus, true},
		{"sonnet", model.ClaudeModelSonnet, true},
		{"haiku", model.ClaudeModelHaiku, true},
		{"empty", model.ClaudeModelAlias(""), false},
		{"junk", model.ClaudeModelAlias("junk"), false},
		{"uppercase", model.ClaudeModelAlias("FABLE"), false},
		{"full model id", model.ClaudeModelAlias("claude-fable-5"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.input.Valid(); got != tc.want {
				t.Errorf("ClaudeModelAlias(%q).Valid() = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}

// TestClaudeModelAliasString verifies that the fable alias renders as its
// literal string value.
func TestClaudeModelAliasString(t *testing.T) {
	if got := model.ClaudeModelFable.String(); got != "fable" {
		t.Errorf("ClaudeModelFable.String() = %q, want %q", got, "fable")
	}
}

func TestClaudeEffortsForModelOfficialMatrix(t *testing.T) {
	tests := []struct {
		name  string
		alias model.ClaudeModelAlias
		want  []model.ClaudeEffort
	}{
		{"fable", model.ClaudeModelFable, []model.ClaudeEffort{"", "low", "medium", "high", "xhigh", "max"}},
		{"opus", model.ClaudeModelOpus, []model.ClaudeEffort{"", "low", "medium", "high", "xhigh", "max"}},
		{"sonnet", model.ClaudeModelSonnet, []model.ClaudeEffort{"", "low", "medium", "high", "xhigh", "max"}},
		{"haiku", model.ClaudeModelHaiku, []model.ClaudeEffort{""}},
		{"invalid", model.ClaudeModelAlias("bogus"), []model.ClaudeEffort{""}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := model.ClaudeEffortsForModel(tc.alias)
			if len(got) != len(tc.want) {
				t.Fatalf("ClaudeEffortsForModel(%q) len = %d, want %d (%v)", tc.alias, len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("ClaudeEffortsForModel(%q)[%d] = %q, want %q (all: %v)", tc.alias, i, got[i], tc.want[i], got)
				}
			}
		})
	}
}

func TestClaudePhaseAssignmentsFromLegacyPreservesModelsWithDefaultEffort(t *testing.T) {
	legacy := map[string]model.ClaudeModelAlias{
		"sdd-design": model.ClaudeModelOpus,
		"sdd-apply":  model.ClaudeModelSonnet,
		"bad":        model.ClaudeModelAlias("bogus"),
	}

	got := model.ClaudePhaseAssignmentsFromLegacy(legacy)
	if got["sdd-design"].Model != model.ClaudeModelOpus || got["sdd-design"].Effort != "" {
		t.Fatalf("sdd-design assignment = %+v, want opus with default effort", got["sdd-design"])
	}
	if got["sdd-apply"].Model != model.ClaudeModelSonnet || got["sdd-apply"].Effort != "" {
		t.Fatalf("sdd-apply assignment = %+v, want sonnet with default effort", got["sdd-apply"])
	}
	if _, ok := got["bad"]; ok {
		t.Fatalf("invalid legacy alias should be ignored, got %+v", got["bad"])
	}
}

func TestClaudePhaseNamesIsACopyWithoutTheOrchestrator(t *testing.T) {
	names := model.ClaudePhaseNames()
	if len(names) != 17 || names[0] != "sdd-explore" || names[len(names)-1] != "default" {
		t.Fatalf("model.ClaudePhaseNames() = %v", names)
	}
	for _, name := range names {
		if name == "orchestrator" {
			t.Fatal("Claude Code controla el modelo de la sesión principal: no hay fase orchestrator")
		}
	}
	names[0] = "otra"
	if model.ClaudePhaseNames()[0] != "sdd-explore" {
		t.Error("ClaudePhaseNames debe devolver una copia")
	}
}

// Las clases de trabajador ODD de Claude Code (gentle-ai e91ab5e4) son claves de
// asignación admitidas, justo antes de «default», y no tienen valor en el preset:
// heredan la delegación general.
func TestClaudeODDWorkerClassesAreAssignableAndInheritDefault(t *testing.T) {
	classes := model.ClaudeODDWorkerClasses()
	if strings.Join(classes, ",") != "odd-explorer,odd-worker,odd-verify" {
		t.Fatalf("model.ClaudeODDWorkerClasses() = %v", classes)
	}
	names := model.ClaudePhaseNames()
	if got := strings.Join(names[len(names)-4:], ","); got != "odd-explorer,odd-worker,odd-verify,default" {
		t.Fatalf("las clases ODD deben ir justo antes de default: %v", names)
	}
	preset := model.ClaudeModelPresetBalanced()
	assignments := map[string]model.ClaudePhaseAssignment{}
	for _, class := range classes {
		if _, ok := preset[class]; ok {
			t.Errorf("%s no debe tener valor propio en el preset: hereda default", class)
		}
		assignments[class] = model.ClaudePhaseAssignment{Model: model.ClaudeModelOpus, Effort: model.ClaudeEffortHigh}
	}
	if problems := model.ClaudePhaseAssignmentProblems(assignments); len(problems) != 0 {
		t.Errorf("las clases ODD deben admitirse como claves: %v", problems)
	}
	classes[0] = "otra"
	if model.ClaudeODDWorkerClasses()[0] != "odd-explorer" {
		t.Error("ClaudeODDWorkerClasses debe devolver una copia")
	}
}

func TestClaudePhaseAssignmentProblemsReportsEveryViolation(t *testing.T) {
	problems := model.ClaudePhaseAssignmentProblems(map[string]model.ClaudePhaseAssignment{
		"sdd-apply":    {Model: model.ClaudeModelOpus, Effort: model.ClaudeEffortHigh},
		"sdd-design":   {Model: "gpt"},
		"sdd-archive":  {Model: model.ClaudeModelHaiku, Effort: model.ClaudeEffortHigh},
		"orchestrator": {Model: model.ClaudeModelOpus},
		"zeta":         {Model: model.ClaudeModelOpus},
	})
	joined := strings.Join(problems, "\n")
	for _, want := range []string{"sdd-design", "sdd-archive", "fases desconocidas: orchestrator, zeta"} {
		if !strings.Contains(joined, want) {
			t.Errorf("faltan %q en:\n%s", want, joined)
		}
	}
	if len(problems) != 3 || strings.Contains(joined, "sdd-apply") {
		t.Errorf("problemas = %v", problems)
	}
	if got := model.ClaudePhaseAssignmentProblems(nil); len(got) != 0 {
		t.Errorf("sin asignaciones no hay problemas: %v", got)
	}
}
