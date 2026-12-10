package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// seedSkillStackProject deja en root un axiom.yaml cuyo único rol declara tech y,
// si skills no está vacía, un estado de proyecto con esa lista explícita.
func seedSkillStackProject(t *testing.T, home, root, tech string, skills ...model.SkillID) {
	t.Helper()
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\n" + tech
	writeWorkspaceDoctorFile(t, filepath.Join(root, "axiom.yaml"), config)
	if len(skills) == 0 {
		return
	}
	if err := state.ProjectStore(home, root).Write(state.InstallState{SelectionConfigured: true, Skills: skills}); err != nil {
		t.Fatal(err)
	}
}

// H-74: una lista --skills explícita no se filtra por stack; doctor avisa de las
// skills de stack que ningún roles.*.tech pide, sin cambiar la orden.
func TestDoctorWarnsWhenExplicitSkillsDoNotMatchTheStack(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	seedSkillStackProject(t, home, root, "    tech: [\"angular\", \"dotnet\"]\n", model.SkillGoTesting, model.SkillID("skill-creator"))

	r, ok := runDoctorChecks(t, doctor.Options{Home: home, Root: root})[doctor.CheckProjectSkillStack]
	if !ok || r.Status != doctor.StatusWarn || r.Remedy == nil || r.Remedy.ID != doctor.RemedyFixSkillSelection {
		t.Fatalf("project:skill_stack = %+v (presente %v), se esperaba un aviso con remedio", r, ok)
	}
	for _, want := range []string{"go-testing", "angular, dotnet"} {
		if !strings.Contains(r.Detail, want) {
			t.Errorf("detalle = %q, falta %q", r.Detail, want)
		}
	}
	if strings.Contains(r.Detail, "skill-creator,") || strings.Contains(r.Detail, "installs skill-creator") {
		t.Errorf("detalle = %q nombra skill-creator, que no es de stack", r.Detail)
	}
}

// Con la lista coherente con el stack, pass.
func TestDoctorPassesWhenExplicitSkillsMatchTheStack(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	seedSkillStackProject(t, home, root, "    tech: [\"Go\"]\n", model.SkillGoTesting)

	r, ok := runDoctorChecks(t, doctor.Options{Home: home, Root: root})[doctor.CheckProjectSkillStack]
	if !ok || r.Status != doctor.StatusPass {
		t.Fatalf("project:skill_stack = %+v (presente %v), se esperaba pass", r, ok)
	}
}

// Sin lista explícita (el conjunto por defecto ya se filtra) o sin tech declarado
// no hay comprobación.
func TestDoctorSkipsSkillStackWithoutExplicitListOrTech(t *testing.T) {
	stubDoctorWorld(t)
	t.Chdir(t.TempDir())
	for _, tt := range []struct {
		name   string
		tech   string
		skills []model.SkillID
	}{
		{name: "sin lista explícita", tech: "    tech: [\"angular\"]\n"},
		{name: "sin tech", skills: []model.SkillID{model.SkillGoTesting}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			seedSkillStackProject(t, home, root, tt.tech, tt.skills...)
			if r, ok := runDoctorChecks(t, doctor.Options{Home: home, Root: root})[doctor.CheckProjectSkillStack]; ok {
				t.Fatalf("no debe haber project:skill_stack: %+v", r)
			}
		})
	}
}

// H-146: en un proyecto nuevo cuya semilla global no tiene selección configurada,
// `setup --agent ... --skills ...` guarda la lista y doctor presenta la comprobación.
func TestDoctorShowsSkillStackAfterExplicitAgentInstallWithoutPriorSelection(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	seedSkillStackProject(t, home, root, "    tech: [\"Go\"]\n")
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{"opencode"}}); err != nil {
		t.Fatal(err)
	}
	var fresh state.InstallState
	fresh.InstalledAgents = []string{"claude-code"}
	fresh.SetSelection(model.Selection{Components: model.DefaultComponents(), Skills: []model.SkillID{model.SkillGoTesting}})
	flags := InstallFlags{Agents: []string{"claude-code"}, Skills: []string{"go-testing"}, Scope: "workspace"}
	if err := persistInstallState(state.ProjectStore(home, root), fresh, []string{"claude-code"}, flags, "digest"); err != nil {
		t.Fatal(err)
	}

	r, ok := runDoctorChecks(t, doctor.Options{Home: home, Root: root})[doctor.CheckProjectSkillStack]
	if !ok || r.Status != doctor.StatusPass {
		t.Fatalf("project:skill_stack = %+v (presente %v), se esperaba pass", r, ok)
	}
}
