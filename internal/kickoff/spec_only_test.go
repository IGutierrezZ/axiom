package kickoff

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// H-20: `spec-only` es un rol reservado para cambios sin código; solo en multirepo y siempre solo.
func TestSealArgsSpecOnlyIsTheOnlyRoleAndOnlyInMultirepo(t *testing.T) {
	t.Run("multirepo lo admite y usa tasks.md", func(t *testing.T) {
		parsed := sealArgs(t, "--role", "spec-only")
		if err := parsed.ApplyTopology(workspace.TopologyMultirepo); err != nil {
			t.Fatalf("ApplyTopology() error = %v", err)
		}
		k := parsed.ToKickoff("inc-99-example")
		if len(k.Config.Roles) != 1 || k.Config.Roles[0].TasksFile != "tasks.md" || k.Config.Roles[0].VerifyFile != "verify-report.md" {
			t.Fatalf("roles = %+v, se esperaba spec-only con tasks.md y verify-report.md", k.Config.Roles)
		}
		if files := RoleTaskFiles(k.Config.Roles); files != nil {
			t.Errorf("RoleTaskFiles = %v, se esperaba nil (plan compartido tasks.md)", files)
		}
	})

	refused := []struct {
		name     string
		args     []string
		topology workspace.TopologyType
		want     string
	}{
		{"combinado con otro rol", []string{"--role", "spec-only", "--role", "backend"}, workspace.TopologyMultirepo, "único rol"},
		{"combinado con fullstack", []string{"--role", "fullstack", "--role", "spec-only"}, workspace.TopologyMultirepo, "único rol"},
		{"en monorepo-embedded", []string{"--role", "spec-only"}, workspace.TopologyMonorepoEmbedded, "monorepo-embedded"},
		{"sin topología", []string{"--role", "spec-only", "--execution-style", "checkpointed"}, "", "multirepo"},
	}
	for _, tt := range refused {
		t.Run("rechaza "+tt.name, func(t *testing.T) {
			parsed := sealArgs(t, tt.args...)
			err := parsed.ApplyTopology(tt.topology)
			if err == nil || !strings.Contains(err.Error(), "spec-only") || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("ApplyTopology() error = %v, se esperaba un rechazo que nombre spec-only y %q", err, tt.want)
			}
		})
	}
}
