package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/skills"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// selectedSkillIDs returns the skill IDs to install. If the selection
// has explicit skills, those are used; otherwise the default skill set applies,
// without the stack skills that the project's roles.*.tech does not ask for.
func selectedSkillIDs(selection model.Selection) []model.SkillID {
	if len(selection.Skills) > 0 {
		// Retired skills (#70) and any id without an embedded asset are never
		// written by injection, so verification must not require them.
		// Filtering after the length check keeps an explicit list made only of
		// such IDs empty instead of falling back to the default set.
		return skills.Installable(selection.Skills)
	}

	return skills.DefaultSkillsForStack(selection.StackTech)
}

// agentSkillDirs son las carpetas de skills propias de los agentes dentro de un
// repositorio. El registro de skills solo las lee en la raíz del proyecto; en los
// repositorios de rol y de specs solo lee `skills/`.
var agentSkillDirs = []string{".github", ".claude", ".agents", ".opencode", ".cursor", ".gemini", ".codex"}

// loadProjectConfig carga el axiom.yaml del proyecto (también a través de
// .axiom-workspace). Solo en ámbito workspace; sin configuración legible devuelve nil.
func loadProjectConfig(scope InstallScope, workspaceDir string) *workspace.WorkspaceConfig {
	if scope != ScopeWorkspace || strings.TrimSpace(workspaceDir) == "" {
		return nil
	}
	cfg, err := workspace.LoadConfig(workspaceDir)
	if err != nil {
		return nil
	}
	return cfg
}

// projectStackTech reúne las tecnologías de roles.*.tech (H-09, RF-SKI-08).
func projectStackTech(cfg *workspace.WorkspaceConfig) []string {
	if cfg == nil {
		return nil
	}
	var tech []string
	for _, role := range cfg.Roles {
		tech = append(tech, role.Tech...)
	}
	return tech
}

// projectSkillRootsNotes propone declarar en workspace.skill_roots las carpetas de
// skills de los repositorios de rol y de specs que el registro no indexa (H-09, RF-SKI-08).
// Solo informa: nunca escribe axiom.yaml.
func projectSkillRootsNotes(cfg *workspace.WorkspaceConfig, workspaceDir string) []string {
	if cfg == nil {
		return nil
	}
	declared := map[string]struct{}{}
	for _, root := range cfg.Workspace.ValidSkillRoots() {
		declared[strings.ToLower(filepath.ToSlash(root))] = struct{}{}
	}
	repos := []string{cfg.Workspace.SpecsRepository}
	for _, role := range cfg.Roles {
		for _, repo := range role.Repositories {
			repos = append(repos, repo.Path)
		}
	}
	found := map[string]struct{}{}
	for _, repo := range repos {
		repo, ok := workspace.CleanSkillRoot(repo)
		if !ok {
			continue
		}
		for _, agentDir := range agentSkillDirs {
			rel := filepath.ToSlash(filepath.Join(repo, agentDir, "skills"))
			if _, done := declared[strings.ToLower(rel)]; done || !holdsSkills(filepath.Join(workspaceDir, filepath.FromSlash(rel))) {
				continue
			}
			found[rel] = struct{}{}
		}
	}
	if len(found) == 0 {
		return nil
	}
	roots := make([]string, 0, len(found))
	for rel := range found {
		roots = append(roots, rel)
	}
	sort.Strings(roots)
	return []string{fmt.Sprintf(
		"Skills propias del proyecto que el registro de skills no indexa: %s. Para usarlas, declara en axiom.yaml workspace.skill_roots: [%s].",
		strings.Join(roots, ", "), `"`+strings.Join(roots, `", "`)+`"`,
	)}
}

// holdsSkills dice si dir contiene al menos una skill (<dir>/<skill>/SKILL.md).
func holdsSkills(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, entry.Name(), "SKILL.md")); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// runProjectInstall ajusta la instalación al proyecto: filtra las skills de stack
// por roles.*.tech y, si termina bien, añade la nota de skill_roots.
func runProjectInstall(flags InstallFlags, input InstallInput, detection system.DetectionResult, homeDir, workspaceDir, rootNotice string) (InstallResult, error) {
	cfg := loadProjectConfig(input.Scope, workspaceDir)
	input.Selection.StackTech = projectStackTech(cfg)
	result, err := runInstall(flags, input, detection, homeDir, workspaceDir, rootNotice)
	if err == nil && !result.DryRun {
		result.Execution.ManualActions = append(result.Execution.ManualActions, projectSkillRootsNotes(cfg, workspaceDir)...)
	}
	return result, err
}

// runProjectSync es runSyncResolved con la nota de skill_roots del proyecto.
func runProjectSync(flags SyncFlags, scope InstallScope, homeDir, workspaceDir string) (SyncResult, error) {
	result, err := runSyncResolved(flags, scope, homeDir, workspaceDir, nil)
	if err == nil {
		result.Execution.ManualActions = append(result.Execution.ManualActions, projectSkillRootsNotes(loadProjectConfig(scope, workspaceDir), workspaceDir)...)
	}
	return result, err
}

// restoreProjectSelection es RestorePersistedSelection más las tecnologías del
// proyecto, que no se persisten: se leen de axiom.yaml en cada sync.
func restoreProjectSelection(selection *model.Selection, persisted state.InstallState, flags SyncFlags, scope InstallScope, workspaceDir string) {
	RestorePersistedSelection(selection, persisted, flags)
	selection.StackTech = projectStackTech(loadProjectConfig(scope, workspaceDir))
}
