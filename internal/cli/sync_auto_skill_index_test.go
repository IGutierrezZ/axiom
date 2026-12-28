package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/skillregistry"
)

func TestRunSyncAutoRegeneratesSkillIndexInMultirepo(t *testing.T) {
	home := t.TempDir()
	workspaceDir := t.TempDir()

	specsDir := filepath.Join(workspaceDir, "repo-specs")
	backendDir := filepath.Join(workspaceDir, "repo-backend")
	if err := os.MkdirAll(specsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(backendDir, 0755); err != nil {
		t.Fatal(err)
	}

	canonicalConfig := filepath.Join(specsDir, "axiom.yaml")
	configContent := `
workspace:
  name: "MultirepoAutoSync"
  topology: "multirepo"
  specs_repository: "repo-specs"
roles:
  backend:
    name: "Backend Role"
    repositories:
      - path: "repo-backend"
`
	if err := os.WriteFile(canonicalConfig, []byte(configContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Puntero en la raíz del workspace
	pointerPath := filepath.Join(workspaceDir, ".axiom-workspace")
	if err := os.WriteFile(pointerPath, []byte("config: repo-specs/axiom.yaml\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// AGENTS.md en la raíz del workspace
	agentsPath := filepath.Join(workspaceDir, "AGENTS.md")
	agentsInitial := "# Proyecto\n\n## Overview\n\n## Skills\n\n<!-- axiom:skills-index -->\n<!-- /axiom:skills-index -->\n"
	if err := os.WriteFile(agentsPath, []byte(agentsInitial), 0644); err != nil {
		t.Fatal(err)
	}

	// Crear skills en repo-specs y repo-backend
	specSkillDir := filepath.Join(specsDir, "skills", "spec-guide")
	_ = os.MkdirAll(specSkillDir, 0755)
	_ = os.WriteFile(filepath.Join(specSkillDir, "SKILL.md"), []byte("---\nname: spec-guide\ndescription: Guia de arquitectura\n---\n"), 0644)

	backendSkillDir := filepath.Join(backendDir, "skills", "backend-guide")
	_ = os.MkdirAll(backendSkillDir, 0755)
	_ = os.WriteFile(filepath.Join(backendSkillDir, "SKILL.md"), []byte("---\nname: backend-guide\ndescription: Guia de backend\n---\n"), 0644)

	selection := model.Selection{
		Agents:     []model.AgentID{model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentSkills},
	}

	result, err := RunSyncWithSelectionScoped(home, workspaceDir, ScopeWorkspace, selection)
	if err != nil {
		t.Fatalf("RunSyncWithSelectionScoped error = %v", err)
	}

	if !result.SkillRegistryRefreshed {
		t.Errorf("SkillRegistryRefreshed = false, want true")
	}
	if result.SkillsIndexed < 2 {
		t.Errorf("SkillsIndexed = %d, want at least 2", result.SkillsIndexed)
	}

	// Comprobar que AGENTS.md contiene las skills descubiertas con rutas relativas
	agentsContent, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatalf("error leyendo AGENTS.md: %v", err)
	}

	agentsStr := string(agentsContent)
	if !strings.Contains(agentsStr, "repo-specs/skills/spec-guide/SKILL.md") {
		t.Errorf("AGENTS.md no contiene la ruta relativa de spec-guide:\n%s", agentsStr)
	}
	if !strings.Contains(agentsStr, "repo-backend/skills/backend-guide/SKILL.md") {
		t.Errorf("AGENTS.md no contiene la ruta relativa de backend-guide:\n%s", agentsStr)
	}

	// Comprobar reporte de sync
	report := RenderSyncReport(result)
	registryPath := filepath.Join(workspaceDir, skillregistry.RegistryRelPath)
	if want := fmt.Sprintf("Skills indexed: %d in %s", result.SkillsIndexed, registryPath); !strings.Contains(report, want) {
		t.Errorf("RenderSyncReport() no incluye %q; reporte:\n%s", want, report)
	}
}

// H-266: tras un sync, el índice al día no es un índice con 0 skills, y el número es el del
// registro local, también sin AGENTS.md.
func TestSyncReportDistinguishesTheSkillIndexOutcome(t *testing.T) {
	home := t.TempDir()
	workspaceDir := t.TempDir()
	mustWriteFile(t, filepath.Join(workspaceDir, "axiom.yaml"), []byte("workspace:\n  name: indice\n  topology: monorepo-embedded\n"))
	mustWriteFile(t, filepath.Join(workspaceDir, "skills", "guia", "SKILL.md"), []byte("---\nname: guia\ndescription: Guia\n---\n"))
	registryPath := filepath.Join(workspaceDir, skillregistry.RegistryRelPath)
	selection := model.Selection{
		Agents:     []model.AgentID{model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentSkills},
	}
	sync := func() SyncResult {
		t.Helper()
		result, err := RunSyncWithSelectionScoped(home, workspaceDir, ScopeWorkspace, selection)
		if err != nil {
			t.Fatalf("RunSyncWithSelectionScoped error = %v", err)
		}
		// El informe solo habla del índice cuando el sync cambió algo.
		result.NoOp = false
		return result
	}
	line := func(result SyncResult) string {
		for _, l := range strings.Split(RenderSyncReport(result), "\n") {
			if strings.HasPrefix(l, "Skill") {
				return l
			}
		}
		return ""
	}

	first := sync()
	if want := fmt.Sprintf("Skills indexed: %d in %s", first.SkillsIndexed, registryPath); first.SkillsIndexed == 0 || line(first) != want {
		t.Errorf("índice regenerado: línea = %q, se esperaba %q con alguna skill", line(first), want)
	}
	if want := "Skill index unchanged: " + registryPath; line(sync()) != want {
		t.Errorf("índice al día: línea = %q, se esperaba %q", line(sync()), want)
	}

	if err := os.Remove(filepath.Join(workspaceDir, "axiom.yaml")); err != nil {
		t.Fatal(err)
	}
	if want := "Skill index skipped (no-axiom-project)"; line(sync()) != want {
		t.Errorf("índice omitido: línea = %q, se esperaba %q", line(sync()), want)
	}
}

// TestDefaultPostSyncSkillRegeneratorSkipsDifferentlySpelledHome covers the sync
// hook behind the home guard: a workspace that names the home directory in
// another case (default NTFS and APFS volumes) is still the home directory, so
// the post-sync refresh must neither create ~/.atl nor touch ~/AGENTS.md, even
// though ~/.claude/skills makes it look like a project.
func TestDefaultPostSyncSkillRegeneratorSkipsDifferentlySpelledHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "AHomeWithALongName")
	skillDir := filepath.Join(home, ".claude", "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: demo\ndescription: Demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	agentsPath := filepath.Join(home, "AGENTS.md")
	const agents = "# Notes that belong to the user\n"
	if err := os.WriteFile(agentsPath, []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}

	workspace := strings.ToUpper(home)
	if workspace == home || !pathidentity.SameDirectory(workspace, home) {
		t.Skipf("the volume is case-sensitive: %q is not an alias of %q", workspace, home)
	}

	index, skipped, err := defaultPostSyncSkillRegenerator(workspace, home)
	if err != nil {
		t.Fatalf("defaultPostSyncSkillRegenerator() error = %v", err)
	}
	if skipped != skillregistry.SkipHomeDirectory || index.SkillCount != 0 {
		t.Errorf("skipped = %q with %d skills, want the home directory skipped", skipped, index.SkillCount)
	}
	if _, statErr := os.Stat(filepath.Join(home, ".atl")); !os.IsNotExist(statErr) {
		t.Errorf("the refresh must not create .atl in the home directory: stat err = %v", statErr)
	}
	if got, readErr := os.ReadFile(agentsPath); readErr != nil || string(got) != agents {
		t.Errorf("the refresh must not touch the home AGENTS.md: %q, %v", got, readErr)
	}
}

// TestDefaultPostSyncSkillRegeneratorIsInertOutsideAxiomProjects: sync can run in
// a repository that has no axiom.yaml; the post-sync refresh must leave its
// AGENTS.md and its tree alone (the hooks and this step share one guard).
func TestDefaultPostSyncSkillRegeneratorIsInertOutsideAxiomProjects(t *testing.T) {
	home := t.TempDir()
	repo := t.TempDir()
	skillDir := filepath.Join(repo, "skills", "demo")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("---\nname: demo\ndescription: Demo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	agentsPath := filepath.Join(repo, "AGENTS.md")
	const agents = "# Reglas\n\n## Skills\n\n<!-- axiom:skills-index -->\n<!-- /axiom:skills-index -->\n"
	if err := os.WriteFile(agentsPath, []byte(agents), 0o644); err != nil {
		t.Fatal(err)
	}

	index, skipped, err := defaultPostSyncSkillRegenerator(repo, home)
	if err != nil {
		t.Fatalf("defaultPostSyncSkillRegenerator() error = %v", err)
	}
	if skipped != skillregistry.SkipNoAxiomProject || index.SkillCount != 0 {
		t.Errorf("skipped = %q with %d skills, want it skipped outside an Axiom project", skipped, index.SkillCount)
	}
	if _, statErr := os.Stat(filepath.Join(repo, ".atl")); !os.IsNotExist(statErr) {
		t.Errorf("the refresh must not create .atl: stat err = %v", statErr)
	}
	if got, readErr := os.ReadFile(agentsPath); readErr != nil || string(got) != agents {
		t.Errorf("the refresh must not touch AGENTS.md: %q, %v", got, readErr)
	}
}
