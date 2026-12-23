package sdd

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// Solo cambia el SKILL.md de una fase SDD, y solo en Claude Code (H-259).
func TestInstalledSkillPathRenamesOnlyClaudePhaseFiles(t *testing.T) {
	for _, tc := range []struct {
		agent      model.AgentID
		path, want string
	}{
		{model.AgentClaudeCode, "sdd-init/SKILL.md", "sdd-init/PHASE.md"},
		{model.AgentClaudeCode, "sdd-apply/strict-tdd.md", "sdd-apply/strict-tdd.md"},
		{model.AgentClaudeCode, "sdd-verify/references/report-format.md", "sdd-verify/references/report-format.md"},
		{model.AgentClaudeCode, "judgment-day/SKILL.md", "judgment-day/SKILL.md"},
		{model.AgentOpenCode, "sdd-init/SKILL.md", "sdd-init/SKILL.md"},
		{"", "sdd-init/SKILL.md", "sdd-init/SKILL.md"},
	} {
		path, want := filepath.Join("skills", filepath.FromSlash(tc.path)), filepath.Join("skills", filepath.FromSlash(tc.want))
		if got := InstalledSkillPath(path, tc.agent); got != want {
			t.Errorf("InstalledSkillPath(%q, %q) = %q, quiero %q", path, tc.agent, got, want)
		}
	}
}
