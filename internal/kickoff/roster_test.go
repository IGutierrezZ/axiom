package kickoff

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// H-197: ResolveRoster, que comparten la CLI y el panel, da la razón al elenco sellado sobre
// design.md y, sin kickoff sellado, deja el elenco a design.md.
func TestResolveRosterPrefersTheSealedRoster(t *testing.T) {
	dir := t.TempDir()
	design := filepath.Join(dir, "design.md")
	if err := os.WriteFile(design, []byte("# Diseño\n\n```yaml\nroles:\n  - role: core\n```\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	unsealed, err := ResolveRoster(dir, design, nil)
	if err != nil {
		t.Fatalf("sin sellar: %v", err)
	}
	if unsealed.Source == multirole.RosterSourceKickoff {
		t.Errorf("sin kickoff sellado el elenco no puede venir del kickoff: %+v", unsealed)
	}

	roles := []KickoffRole{
		{Role: "front", GatePolicy: "blocking", TasksFile: "tasks.front.md", VerifyFile: "verify-report.front.md"},
		{Role: "qa", GatePolicy: "blocking", TasksFile: "tasks.qa.md", VerifyFile: "verify-report.qa.md"},
	}
	if _, ok, err := Seal(dir, Kickoff{
		Schema: KickoffSchemaV1, Change: "c", SealedBy: "prueba",
		Config:    FlowConfig{FlowMode: FlowSDD, ExecutionStyle: ExecutionCheckpointed, ExecutionStyleSource: "explicit", HandoffPolicy: HandoffNone, Roles: roles},
		Lifecycle: Lifecycle{DeploymentTarget: "local", PostArchivePolicy: "bug_only"},
	}); err != nil || !ok {
		t.Fatalf("sellar: ok=%v err=%v", ok, err)
	}

	sealed, err := ResolveRoster(dir, design, nil)
	if err != nil {
		t.Fatalf("sellado: %v", err)
	}
	if sealed.Source != multirole.RosterSourceKickoff || len(sealed.Roles) != 2 || sealed.Roles[0].Role != "front" || sealed.Roles[1].Role != "qa" {
		t.Errorf("el elenco sellado debe mandar: %+v", sealed)
	}
	if sealed.Conflict == nil {
		t.Error("design.md declara core y el kickoff front y qa: el desacuerdo debe quedar a la vista")
	}
}
