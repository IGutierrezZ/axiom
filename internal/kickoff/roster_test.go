package kickoff

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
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

// H-206: el kickoff sellado solo guarda el rol y su política; ResolveRoster completa el nombre y los
// repositorios con lo que declara axiom.yaml (la clave del rol sin distinguir mayúsculas), para que
// la CLI y el panel puedan nombrarlos.
func TestResolveRosterTakesNameAndRepositoriesFromTheConfig(t *testing.T) {
	dir := t.TempDir()
	roles := []KickoffRole{
		{Role: "front", GatePolicy: "blocking", TasksFile: "tasks.front.md", VerifyFile: "verify-report.front.md"},
		{Role: "qa", GatePolicy: "blocking", TasksFile: "tasks.qa.md", VerifyFile: "verify-report.qa.md"},
		{Role: "docs", GatePolicy: "optional", TasksFile: "tasks.docs.md", VerifyFile: "verify-report.docs.md"},
	}
	if _, ok, err := Seal(dir, Kickoff{
		Schema: KickoffSchemaV1, Change: "c", SealedBy: "prueba",
		Config:    FlowConfig{FlowMode: FlowSDD, ExecutionStyle: ExecutionCheckpointed, ExecutionStyleSource: "explicit", HandoffPolicy: HandoffNone, Roles: roles},
		Lifecycle: Lifecycle{DeploymentTarget: "local", PostArchivePolicy: "bug_only"},
	}); err != nil || !ok {
		t.Fatalf("sellar: ok=%v err=%v", ok, err)
	}
	cfg := &workspace.WorkspaceConfig{Roles: map[string]workspace.RoleConfig{
		"front": {Name: "Interfaz", Repositories: []workspace.RepositoryEntry{{Path: "../App"}}},
		"QA":    {Repositories: []workspace.RepositoryEntry{{Path: "../Pruebas"}, {Path: "../App"}}},
	}}

	roster, err := ResolveRoster(dir, filepath.Join(dir, "design.md"), cfg)
	if err != nil {
		t.Fatalf("sellado: %v", err)
	}
	if len(roster.Roles) != 3 {
		t.Fatalf("elenco = %+v", roster.Roles)
	}
	front, qa, docs := roster.Roles[0], roster.Roles[1], roster.Roles[2]
	if front.Name != "Interfaz" || strings.Join(front.Repositories, ",") != "../App" {
		t.Errorf("front = %+v", front)
	}
	if qa.Name != "" || strings.Join(qa.Repositories, ",") != "../Pruebas,../App" {
		t.Errorf("qa = %+v", qa)
	}
	if docs.Name != "" || len(docs.Repositories) != 0 {
		t.Errorf("un rol que axiom.yaml no declara queda sin repositorios: %+v", docs)
	}
}
