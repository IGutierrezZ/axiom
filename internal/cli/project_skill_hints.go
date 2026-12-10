package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/skills"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/skillregistry"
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

// skillRepo es un repositorio del proyecto en el que buscar skills: su ruta limpia,
// relativa a la maestra, y si el registro ya indexa su carpeta skills/.
type skillRepo struct {
	rel     string
	indexed bool
}

// projectSkillRepos reúne los repositorios en los que buscar skills sin declarar: el
// de specs y los de rol (cuyo skills/ ya indexa el registro), las entradas de
// repositories: y, en multirepo, cada repositorio git directamente bajo la maestra,
// como el del SDD previo de una migración, que no se declara en ningún bloque (C3).
// Descarta las rutas que skill_roots no admitiría y no repite repositorios.
func projectSkillRepos(cfg *workspace.WorkspaceConfig, workspaceDir string) []skillRepo {
	var repos []skillRepo
	seen := map[string]struct{}{}
	add := func(path string, indexed bool) {
		rel, ok := workspace.CleanSkillRoot(path)
		if !ok {
			return
		}
		key := strings.ToLower(filepath.ToSlash(rel))
		if _, dup := seen[key]; dup {
			return
		}
		seen[key] = struct{}{}
		repos = append(repos, skillRepo{rel: rel, indexed: indexed})
	}
	add(cfg.Workspace.SpecsRepository, true)
	for _, role := range cfg.Roles {
		for _, repo := range role.Repositories {
			add(repo.Path, true)
		}
	}
	for _, repo := range cfg.Repositories {
		add(repo.Path, false)
	}
	if cfg.Workspace.Topology == workspace.TopologyMultirepo {
		entries, _ := os.ReadDir(workspaceDir)
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			if _, err := os.Stat(filepath.Join(workspaceDir, entry.Name(), ".git")); err == nil {
				add(entry.Name(), false)
			}
		}
	}
	return repos
}

// projectSkillRootsNotes propone declarar en workspace.skill_roots las carpetas de
// skills de los repositorios del proyecto y las categorías de la maestra que el
// registro no indexa (H-09, RF-SKI-08).
// Solo informa: nunca escribe axiom.yaml.
func projectSkillRootsNotes(cfg *workspace.WorkspaceConfig, workspaceDir string) []string {
	if cfg == nil {
		return nil
	}
	declared := map[string]struct{}{}
	for _, root := range cfg.Workspace.ValidSkillRoots() {
		declared[strings.ToLower(filepath.ToSlash(root))] = struct{}{}
	}
	// direct indica si la base se propone por sus skills directas: no en las
	// carpetas de skills de la maestra, que el registro ya lee a un nivel.
	type skillBase struct {
		rel    string
		direct bool
	}
	var bases []skillBase
	for _, repo := range projectSkillRepos(cfg, workspaceDir) {
		if !repo.indexed {
			bases = append(bases, skillBase{rel: filepath.Join(repo.rel, "skills"), direct: true})
		}
		for _, agentDir := range agentSkillDirs {
			bases = append(bases, skillBase{rel: filepath.Join(repo.rel, agentDir, "skills"), direct: true})
		}
	}
	bases = append(bases, skillBase{rel: "skills"})
	for _, agentDir := range agentSkillDirs {
		bases = append(bases, skillBase{rel: filepath.Join(agentDir, "skills")})
	}
	// Nombres que el registro ya indexa desde las carpetas del proyecto, raíces
	// declaradas incluidas. Las skills de usuario no cuentan: la copia del proyecto
	// gana en el índice compartido aunque exista una global con el mismo nombre.
	indexed := skillregistry.SkillNames(skillregistry.ProjectSkillDirs(workspaceDir))
	found := map[string]struct{}{}
	for _, base := range bases {
		// El registro lee un solo nivel: la base se propone por sus skills
		// directas, y cada categoría (<base>/<categoría>/<skill>/SKILL.md) aparte.
		var candidates []string
		if base.direct && holdsSkills(filepath.Join(workspaceDir, base.rel)) {
			candidates = append(candidates, base.rel)
		}
		for _, category := range skillCategories(filepath.Join(workspaceDir, base.rel)) {
			candidates = append(candidates, filepath.Join(base.rel, category))
		}
		for _, candidate := range candidates {
			rel := filepath.ToSlash(candidate)
			if _, done := declared[strings.ToLower(rel)]; done {
				continue
			}
			// Una carpeta cuyas skills ya están todas en el índice, por nombre, no
			// añade nada: suele ser una copia de una raíz declarada o de otra
			// carpeta ya propuesta (H-99). Se propone la primera que se examina.
			if addsSkills(filepath.Join(workspaceDir, candidate), indexed) {
				found[rel] = struct{}{}
			}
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

// addsSkills dice si dir tiene alguna skill cuyo nombre no está en indexed, y añade
// a indexed los nombres de dir cuando es así, para que una copia posterior de la
// misma carpeta no se proponga también.
func addsSkills(dir string, indexed map[string]bool) bool {
	names := skillregistry.SkillNames([]string{dir})
	adds := false
	for name := range names {
		if !indexed[name] {
			adds = true
		}
	}
	if adds {
		for name := range names {
			indexed[name] = true
		}
	}
	return adds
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

// skillCategories devuelve, ordenadas, las subcarpetas de dir que agrupan skills: sin
// SKILL.md propio (una skill con ejemplos anidados no es una categoría) y con al
// menos una skill directa. Baja un solo nivel de categoría.
func skillCategories(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var categories []string
	for _, entry := range entries {
		sub := filepath.Join(dir, entry.Name())
		if info, err := os.Stat(sub); err != nil || !info.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(sub, "SKILL.md")); err == nil {
			continue
		}
		if holdsSkills(sub) {
			categories = append(categories, entry.Name())
		}
	}
	return categories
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
