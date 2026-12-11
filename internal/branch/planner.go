package branch

import (
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/gitref"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// El planificador (design D-04) es una función pura: a partir de los hechos que
// reúne el motor (topología, política, roles sellados, raíces git y preferencias
// personales) produce un plan determinista de ramas por repositorio, o el rechazo
// que lo impide. No lee el disco ni ejecuta nada, de modo que sus reglas se prueban
// con tablas.

// DefaultWorktreeRoot es la raíz de worktrees por defecto cuando el hub no declara
// una: `<padre de la carpeta maestra>/<nombre de la carpeta maestra>-wt`, fuera de
// cualquier repositorio del proyecto (RF-BRA-11, design D-04 y D-08). master debe ser
// la carpeta maestra del checkout principal.
func DefaultWorktreeRoot(master string) string {
	master = filepath.Clean(master)
	return filepath.Join(filepath.Dir(master), filepath.Base(master)+"-wt")
}

// RepoFacts son los hechos de un repositorio git que entran al planificador.
type RepoFacts struct {
	GitRoot   string // absoluta y limpia
	CommonDir string // absoluto
	// RelPath es la ruta de la raíz git relativa a la carpeta maestra, con «/» (`.` si
	// es la propia carpeta maestra). Vacía cuando la raíz git queda fuera de la carpeta
	// maestra: entonces rige la política del workspace y ninguna entrada de
	// `repositories:`, cuyas rutas son relativas a ella.
	RelPath string
	// DeclaredPath es la ruta tal como la declara `axiom.yaml` (en un rol), de la que
	// sale el nombre `<repo>` del worktree (S-17). El repositorio del planning home
	// lleva `.`.
	DeclaredPath string
	// Roles son los roles de axiom.yaml cuyas rutas resuelven a esta raíz git. El motor
	// entrega los de los roles sellados del cambio (todos los declarados, con
	// `fullstack`) y el planificador los cruza con los roles del kickoff.
	Roles []string
	// Frozen son las ramas con nombre congelado por plantilla que guarda el registro local del
	// cambio para este repositorio (C-07-f, design D-09): solo las entradas con plantilla. El
	// motor las entrega ya emparejadas por la identidad del git common dir.
	Frozen []FrozenBranch
}

// FrozenBranch es una rama cuyo nombre se renderizó con una plantilla y quedó congelado en el
// registro: el nombre manda aunque la plantilla o la Task cambien después.
type FrozenBranch struct {
	Kind     BranchKind
	RoleID   string
	Name     string
	Template string
}

// TemplateValues son los valores de las variables de plantilla que el motor resuelve solo con
// lecturas de ficheros (design D-13). Los campos vacíos no tienen valor.
type TemplateValues struct {
	Kind       string            // "feature" | "fix"; "" significa feature
	Ref        string            // "" significa desconocido
	KindFrozen bool              // Kind sale de la instantánea del kickoff
	RefFrozen  bool              // Ref sale de la instantánea del kickoff
	TaskRefs   map[string]string // rol en minúsculas -> id de su Task
	LinksErr   error             // integrations.yaml ilegible con un plugin activo
	// WorkItemID y WorkItemKind son el work item de origen y el `{kind}` que da, en un cambio sin
	// instantánea; vacíos sin work item. Contra ellos se contrasta `--kind` (hallazgo C4).
	WorkItemID   string
	WorkItemKind string
}

// SkippedPath es una ruta declarada por un rol que se omite del plan sin abortarlo:
// no existe o no pertenece a ningún repositorio git (RF-BRA-06).
type SkippedPath struct {
	Path    string `json:"path"` // absoluta
	Role    string `json:"role"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

// PlanInput es todo lo que el planificador necesita. Las excepciones por cambio
// (`--prefix`, `--branch`, `--base`) van encima de la política (RF-BRA-03).
type PlanInput struct {
	// Operation es la orden de `axiom branch` que repiten las continuaciones de los
	// rechazos; Master, la carpeta maestra que estas citan con `--cwd`.
	Operation string
	Lane      Lane
	Change    string
	Topology  workspace.TopologyType
	Master    string
	// WorkspaceRoot es el del checkout; WorkspaceRel, su ruta relativa a la raíz git
	// del planning home, con «/» (`.` si coinciden), para situarlo dentro del worktree.
	WorkspaceRoot string
	WorkspaceRel  string
	PlanningRepo  RepoFacts
	CodeRepos     []RepoFacts
	// IncludedRepos son los repositorios que el carril ODD incluye bajo demanda con `--repo`
	// (RF-BRA-14): ODD no tiene roles y cada uno recibe solo la rama de la feature. Fuera del
	// carril ODD no cuentan.
	IncludedRepos []RepoFacts
	Skipped       []SkippedPath
	// HasKickoff dice si el cambio tiene `kickoff.yaml`; SealedRoles son sus roles.
	// Antes del sellado el plan solo contiene la rama del cambio en el planning home.
	HasKickoff  bool
	SealedRoles []string
	// Snapshot es la instantánea de política git del kickoff del cambio (RF-KOF-06, decisión T2),
	// o nil si no la tiene (un cambio preexistente o retro-sellado, o aún sin sellar): con ella
	// sus nombres de rama prevalecen sobre la política (planner_snapshot.go).
	Snapshot     *kickoff.GitSnapshot
	Policy       Policy
	Exceptions   Exceptions
	WorktreeRoot string
	// InPlace dice que el modo efectivo es `in_place` (RF-BRA-08): las ramas se crean igual,
	// pero se despliegan en el propio repositorio, de modo que el plan no lleva ruta de
	// worktree y ni la raíz de worktrees ni su longitud pueden impedirlo.
	InPlace bool
	// ExistingWorktrees son los worktrees que git ya conoce en los repositorios del plan,
	// incluido el checkout principal de cada uno.
	ExistingWorktrees []WorktreeEntry
	PathRules         PathRules
	// Archive pide el plan de archivado de `ensure --archive` (RF-BRA-13, design D-25): un plan
	// aparte, con solo la rama de archivado del repositorio del planning home, que no toca las
	// ramas del cambio ni las de rol. Con él, Exceptions son las de la invocación y no las del
	// cambio: Prefix es el prefijo de la rama de archivado (el del registro, si la invocación
	// no lo repite) y Branch y Base no se admiten (`plan_conflict`, supuesto S-16).
	Archive bool
	// ChangeBranch es la rama del cambio que guarda el registro local (o la que fijan las
	// excepciones registradas), de la que deriva `<rama del cambio>-archive` cuando no hay
	// `--prefix`. Vacía, la compone la política: `<prefijo>/<cambio>`. Solo cuenta con Archive.
	ChangeBranch string
	// ArchiveBranch es la rama de archivado que el registro ya guarda para el cambio. Sin
	// `--prefix`, el plan la conserva tal cual aunque la rama del cambio o la política hayan
	// cambiado desde entonces (una rama de archivado no cambia de nombre); un `--prefix` que
	// daría otro nombre es `plan_conflict`. Solo cuenta con Archive.
	ArchiveBranch string
	// Promotions es el modo de promoción ya resuelto de cada repositorio, por raíz git
	// (ResolvePromotion). Un repositorio que falta se planifica como de una sola etapa a efectos
	// de base. Nil, el plan es idéntico al que no conoce la promoción.
	Promotions map[string]ResolvedPromotion
	// EnteringRole es el rol de `ensure --role`: solo él hace salir de «pendiente» a su rama con
	// `{task_ref}` (design D-07 y D-08). Vacío en `ensure` sin rol, `status` y el sellado.
	EnteringRole string
	// Sealing dice que el plan es el del sellado: aunque el cambio ya figure con kickoff, aún no
	// tiene instantánea y rige la plantilla de la política.
	Sealing bool
	// TemplateValues son los valores de las variables de la plantilla (C-07-f).
	TemplateValues TemplateValues
	// Describe es solo de `status`: un `branch_template_unresolved` o un
	// `integrations_links_invalid` de una rama concreta la deja pendiente con su rechazo en lugar
	// de rechazar el plan entero (design D-15).
	Describe bool
}

// ChangePlan es el plan de un cambio: sus repositorios en orden estable (primero el
// del planning home y después por nombre) y, en cada uno, sus ramas (la del cambio y
// las de rol, estas en orden alfabético).
type ChangePlan struct {
	Lane         Lane
	Change       string
	WorktreeRoot string
	// WorkspaceRoot y PlanningHome son los del worktree de la rama del cambio del
	// planning home; con el repositorio de specs de un multirepo, que se trabaja in
	// situ, son los del checkout.
	WorkspaceRoot string
	PlanningHome  string
	OddDocument   string // solo en el carril ODD
	Repositories  []RepoPlan
	Skipped       []SkippedPath
	Warnings      []string
}

// RepoPlan es el plan de un repositorio.
type RepoPlan struct {
	Name      string // `<repo>` en la ruta del worktree (RF-BRA-11, S-17)
	GitRoot   string
	CommonDir string
	RelPath   string
	Role      RepoRole
	// Roles son los roles del cambio que tocan este repositorio (los sellados que lo
	// declaran, o `fullstack`), en orden alfabético.
	Roles             []string
	IntegrationBranch string
	// BaseRef es la base fijada por la excepción `--base`; vacía, la resuelve el motor
	// desde la rama de integración (design D-06).
	BaseRef string
	// MainBranch es `git.main_branch` efectivo; vacío con una sola etapa (sin rama principal, o
	// igual a la integración) y en el repositorio de specs de un multirepo, que está exento.
	MainBranch string
	// Promotion es el modo de promoción resuelto (PlanInput.Promotions): "" con una sola etapa
	// o sin resolver, `branch`, `release` o `ask` (pendiente de preguntar). PromotionSource es
	// su origen.
	Promotion       Promotion
	PromotionSource string
	// BaseBranch es la rama de la que sale la rama del cambio: MainBranch en modo `branch` e
	// IntegrationBranch en los demás repositorios de dos etapas. Vacía con una sola etapa;
	// Base() la completa. BaseRef sigue prevaleciendo sobre todo.
	BaseBranch string
	Branches   []BranchPlan
	// Pending son las ramas de plantilla que aún no tienen nombre: no se crean, no se registran,
	// no se miden ni se colocan (design D-07).
	Pending []PendingBranch
}

// PendingBranch es una rama cuyo nombre aún no se puede resolver: su plantilla usa `{task_ref}` y
// su rol no entra en este plan, o (solo en `status`) una variable no tiene valor todavía.
type PendingBranch struct {
	Kind     BranchKind
	RoleID   string // rol atribuido; vacío solo en una rama sin rol con una variable sin valor
	Template string
	Key      string // clave de axiom.yaml o localizador del kickoff.yaml de la plantilla
	Prefix   string // `{prefix}` efectivo, que la instantánea congela
	// Candidate es el nombre renderizado cuando la Task del rol ya existe; vacío si no.
	Candidate string
	// Refusal es solo de `status`: por qué la rama no se puede resolver todavía.
	Refusal *Refusal
}

// TwoStage dice que el repositorio tiene dos ramas permanentes: `main_branch` declarada y
// distinta de su integración.
func (r RepoPlan) TwoStage() bool {
	return r.MainBranch != "" && r.MainBranch != r.IntegrationBranch
}

// Base es la rama de la que salen las ramas del cambio del repositorio: BaseBranch o, si
// está vacía (un RepoPlan de una etapa o construido a mano), la integración.
func (r RepoPlan) Base() string {
	if r.BaseBranch != "" {
		return r.BaseBranch
	}
	return r.IntegrationBranch
}

// BranchPlan es una rama del plan.
type BranchPlan struct {
	Name   string
	Kind   BranchKind
	RoleID string // solo para Kind == KindRole
	// From es la rama de la que sale una rama de rol (la de seguimiento). En la rama
	// del cambio queda vacía: sale de la base del repositorio.
	From     string
	Worktree string // absoluta
	PRTarget string
	// Template es la plantilla efectiva con la que se renderizó Name (o la congelada que lo
	// nombra); vacía sin plantilla.
	Template string
}

// Plan calcula el plan de un cambio en monorepo embebido o en multirepo (RF-BRA-04,
// RF-BRA-05, RF-BRA-11, RF-BRA-14). Es determinista: la misma entrada da el mismo plan
// sea cual sea el orden de los roles y de los repositorios que se le entregan, y no
// altera su entrada. Devuelve un rechazo, sin plan, ante un nombre inválido o repetido
// (`invalid_name`), un valor inválido de la política (`config_invalid`), worktrees que
// se solaparían con otro árbol de trabajo (`plan_conflict`) o una ruta demasiado larga
// para Windows (`path_too_long`). Con PlanInput.Archive calcula, aparte, el plan de la rama de
// archivado (planArchive, RF-BRA-13).
func Plan(in PlanInput) (ChangePlan, *Refusal) {
	if in.Archive {
		return planArchive(in)
	}
	if refusal := ValidateChangeName(in.Operation, in.Master, in.Change); refusal != nil {
		return ChangePlan{}, refusal
	}
	if refusal := validateExceptions(in); refusal != nil {
		return ChangePlan{}, refusal
	}

	sealed := sealedRoles(in)
	plan := ChangePlan{
		Lane:         in.Lane,
		Change:       in.Change,
		WorktreeRoot: in.WorktreeRoot,
		Skipped:      sortedSkipped(in.Skipped),
		Warnings:     untouchedRoleWarnings(in, sealed),
	}
	selections := selectRepositories(in, sealed)
	if refusal := checkRepositoryNames(in, selections); refusal != nil {
		return ChangePlan{}, refusal
	}
	for _, selection := range selections {
		repo, refusal := planRepository(in, selection)
		if refusal != nil {
			return ChangePlan{}, refusal
		}
		plan.Repositories = append(plan.Repositories, repo)
		if tracking := trackingBranch(repo); tracking != "" {
			plan.Warnings = append(plan.Warnings, fmt.Sprintf("Publica la rama de seguimiento %s del repositorio %s en el remoto antes del primer PR de rol; axiom branch nunca ejecuta push.", tracking, repo.Name))
		}
		if warning := snapshotOverrideWarning(in, selection.facts, repo.Name); warning != "" {
			plan.Warnings = append(plan.Warnings, warning)
		}
	}
	if refusal := checkPlacement(in, plan.Repositories); refusal != nil {
		return ChangePlan{}, refusal
	}
	if refusal := checkPathLength(in, plan.Repositories); refusal != nil {
		return ChangePlan{}, refusal
	}
	plan.WorkspaceRoot, plan.PlanningHome = plannedWorkspace(in, plan.Repositories[0])
	if in.Lane == LaneODD {
		plan.OddDocument = filepath.Join(plan.WorkspaceRoot, "odd", "tasks", in.Change+".md")
	}
	return plan, nil
}

// repoSelection es un repositorio que entra al plan con los roles del cambio que lo
// tocan.
type repoSelection struct {
	facts    RepoFacts
	planning bool
	roles    []string
}

// selectRepositories elige los repositorios del plan. El del planning home entra
// siempre; los demás solo cuando algún rol sellado (o `fullstack`) los toca, y solo
// después del sellado y en el carril SDD: el carril ODD no divide en roles y, antes
// del sellado, los roles del cambio aún no se conocen (S-1). El carril ODD añade los
// repositorios que se piden con `--repo`, sin roles.
func selectRepositories(in PlanInput, sealed []string) []repoSelection {
	selections := []repoSelection{{facts: in.PlanningRepo, planning: true, roles: touchingRoles(in.PlanningRepo, sealed)}}
	if in.Lane == LaneODD {
		return append(selections, includedSelections(in.IncludedRepos)...)
	}
	if len(sealed) == 0 {
		return selections
	}
	code := slices.Clone(in.CodeRepos)
	slices.SortFunc(code, func(a, b RepoFacts) int {
		if byName := strings.Compare(repoName(a), repoName(b)); byName != 0 {
			return byName
		}
		return strings.Compare(a.GitRoot, b.GitRoot)
	})
	for _, facts := range code {
		if roles := touchingRoles(facts, sealed); len(roles) > 0 {
			selections = append(selections, repoSelection{facts: facts, roles: roles})
		}
	}
	return selections
}

// includedSelections son los repositorios incluidos con `--repo` en el carril ODD, sin roles y
// en orden estable (por nombre y, a igualdad, por raíz git).
func includedSelections(included []RepoFacts) []repoSelection {
	included = slices.Clone(included)
	slices.SortFunc(included, func(a, b RepoFacts) int {
		if byName := strings.Compare(repoName(a), repoName(b)); byName != 0 {
			return byName
		}
		return strings.Compare(a.GitRoot, b.GitRoot)
	})
	selections := make([]repoSelection, 0, len(included))
	for _, facts := range included {
		selections = append(selections, repoSelection{facts: facts})
	}
	return selections
}

// sealedRoles devuelve los roles del kickoff del cambio, sin repetidos (sin distinguir
// mayúsculas) y en orden alfabético, o ninguno si el carril es ODD o el cambio no tiene
// kickoff.
func sealedRoles(in PlanInput) []string {
	if in.Lane == LaneODD || !in.HasKickoff {
		return nil
	}
	seen := map[string]bool{}
	var roles []string
	for _, role := range in.SealedRoles {
		if key := strings.ToLower(role); role != "" && !seen[key] {
			seen[key] = true
			roles = append(roles, role)
		}
	}
	slices.SortFunc(roles, func(a, b string) int {
		if byFold := strings.Compare(strings.ToLower(a), strings.ToLower(b)); byFold != 0 {
			return byFold
		}
		return strings.Compare(a, b)
	})
	return roles
}

// touchingRoles son los roles sellados que tocan un repositorio (design D-04, S-3):
// los que lo declaran en axiom.yaml, y `fullstack`, que toca todos. Conserva el orden
// de sealed.
func touchingRoles(facts RepoFacts, sealed []string) []string {
	var roles []string
	for _, role := range sealed {
		if multirole.TouchesEveryRepository(role) || declaresRole(facts.Roles, role) {
			roles = append(roles, role)
		}
	}
	return roles
}

func declaresRole(declared []string, role string) bool {
	return slices.ContainsFunc(declared, func(candidate string) bool { return strings.EqualFold(candidate, role) })
}

// untouchedRoleWarnings avisa de cada rol sellado que no toca ningún repositorio
// declarado: un rol desconocido para axiom.yaml, o que no declara repositorios,
// no aporta ramas (RF-BRA-04). Un rol cuyas rutas se omitieron ya figura en `skipped`.
func untouchedRoleWarnings(in PlanInput, sealed []string) []string {
	var warnings []string
	for _, role := range sealed {
		if multirole.IsReservedRole(role) || declaresRole(in.PlanningRepo.Roles, role) {
			continue
		}
		if slices.ContainsFunc(in.CodeRepos, func(facts RepoFacts) bool { return declaresRole(facts.Roles, role) }) {
			continue
		}
		if slices.ContainsFunc(in.Skipped, func(skipped SkippedPath) bool { return strings.EqualFold(skipped.Role, role) }) {
			continue
		}
		warnings = append(warnings, fmt.Sprintf("El rol «%s» del kickoff no toca ningún repositorio declarado en axiom.yaml: no aporta ramas.", role))
	}
	return warnings
}

// sortedSkipped devuelve una copia ordenada de las rutas omitidas, o nil si no hay.
func sortedSkipped(skipped []SkippedPath) []SkippedPath {
	if len(skipped) == 0 {
		return nil
	}
	sorted := slices.Clone(skipped)
	slices.SortFunc(sorted, func(a, b SkippedPath) int {
		if byPath := strings.Compare(a.Path, b.Path); byPath != 0 {
			return byPath
		}
		return strings.Compare(a.Role, b.Role)
	})
	return sorted
}

// planRepository planifica las ramas de un repositorio (RF-BRA-04): con un rol (o con
// ninguno), solo `<prefijo>/<cambio>`; con dos o más, esa es la rama de seguimiento y
// cada rol saca `<prefijo>/<cambio>-<rol>` desde ella. El repositorio de specs de un
// multirepo se trabaja in situ y no recibe ramas (RF-BRA-05).
func planRepository(in PlanInput, selection repoSelection) (RepoPlan, *Refusal) {
	facts := selection.facts
	name := repoName(facts)
	effective := repoPolicy(in.Policy, facts)
	if refusal := validatePolicyValue(in, name, "integration_branch", effective.IntegrationBranch, gitref.ValidRefName); refusal != nil {
		return RepoPlan{}, refusal
	}
	repo := RepoPlan{
		Name:              name,
		GitRoot:           facts.GitRoot,
		CommonDir:         facts.CommonDir,
		RelPath:           facts.RelPath,
		Role:              repositoryRole(in.Topology, selection.planning),
		Roles:             slices.Clone(selection.roles),
		IntegrationBranch: effective.IntegrationBranch,
		BaseRef:           in.Exceptions.Base,
	}
	if repo.Role == RepoSpecsInPlace {
		return repo, nil
	}
	applyPromotion(in, facts, effective, &repo)

	// La excepción `--prefix` sustituye al prefijo de la política, que entonces no se
	// usa y no hace falta validar.
	prefix := in.Exceptions.Prefix
	if prefix == "" {
		prefix = effective.BranchPrefix
		if refusal := validatePolicyValue(in, name, "branch_prefix", prefix, gitref.ValidPrefix); refusal != nil {
			return RepoPlan{}, refusal
		}
	}
	// Precedencia del nombre de cada rama (design D-05): `--branch` (solo la del cambio),
	// instantánea, nombre congelado en el registro, plantilla efectiva y composición por defecto.
	naming := newRepoNaming(in, selection, effective, name, prefix)
	change, refusal := naming.changeBranch()
	if refusal != nil {
		return RepoPlan{}, refusal
	}
	if change.pending != nil {
		// Solo `status` (Describe) deja la rama del cambio pendiente con su rechazo, o un único
		// rol cuya Task aún no existe: la rama no se crea, no se mide ni se coloca.
		repo.Pending = append(repo.Pending, *change.pending)
		if len(selection.roles) >= 2 {
			for _, role := range selection.roles {
				repo.Pending = append(repo.Pending, PendingBranch{Kind: KindRole, RoleID: role, Template: change.pending.Template, Key: change.pending.Key, Prefix: change.pending.Prefix, Refusal: change.pending.Refusal})
			}
		}
		return repo, nil
	}
	changeBranch := change.name
	repo.Branches = []BranchPlan{{
		Name:     changeBranch,
		Kind:     KindChange,
		PRTarget: effective.IntegrationBranch,
		Worktree: plannedWorktree(in, in.Change, name),
		Template: change.template,
	}}
	if len(selection.roles) >= 2 {
		for _, role := range selection.roles {
			if refusal := validateRoleName(in, role, changeBranch); refusal != nil {
				return RepoPlan{}, refusal
			}
			roleBranch, refusal := naming.roleBranch(role, changeBranch)
			if refusal != nil {
				return RepoPlan{}, refusal
			}
			if roleBranch.pending != nil {
				repo.Pending = append(repo.Pending, *roleBranch.pending)
				continue
			}
			repo.Branches = append(repo.Branches, BranchPlan{
				Name:     roleBranch.name,
				Kind:     KindRole,
				RoleID:   role,
				From:     changeBranch,
				PRTarget: changeBranch,
				Worktree: plannedWorktree(in, in.Change+"-"+role, name),
				Template: roleBranch.template,
			})
		}
	}
	if refusal := checkTemplateCollisions(in, repo, effective); refusal != nil {
		return RepoPlan{}, refusal
	}
	return repo, nil
}

// applyPromotion rellena los campos de promoción de un repositorio de dos etapas desde el modo
// ya resuelto de PlanInput.Promotions (por raíz git) y calcula su base efectiva: la rama
// principal en modo `branch` y la integración en los demás. Un repositorio de una etapa no
// cambia ni un campo, de modo que sin `main_branch` el plan es idéntico al de siempre.
func applyPromotion(in PlanInput, facts RepoFacts, effective RepoPolicy, repo *RepoPlan) {
	if effective.MainBranch == "" || effective.MainBranch == effective.IntegrationBranch {
		return
	}
	repo.MainBranch = effective.MainBranch
	resolved := in.Promotions[facts.GitRoot]
	repo.Promotion, repo.PromotionSource = resolved.Mode, resolved.Source
	repo.BaseBranch = repo.IntegrationBranch
	if repo.Promotion == PromotionBranch {
		repo.BaseBranch = repo.MainBranch
	}
}

// plannedWorktree es la ruta del worktree de una rama: `<raíz>/<carpeta>/<repo>`, o vacía en
// el modo `in_place`, en el que las ramas se despliegan en el propio repositorio y no hay
// nada que colocar ni medir (design D-05; la ruta vacía ya está excluida de la colocación).
func plannedWorktree(in PlanInput, folder, repo string) string {
	if in.InPlace {
		return ""
	}
	return filepath.Join(in.WorktreeRoot, folder, repo)
}

// repositoryRole es el papel de un repositorio según la topología (RF-BRA-05): en
// monorepo embebido todos reciben el modelo de ramas del cambio; en multirepo, el
// repositorio de specs se trabaja in situ y los demás son de código.
func repositoryRole(topology workspace.TopologyType, planning bool) RepoRole {
	switch {
	case topology != workspace.TopologyMultirepo:
		return RepoChangeBranch
	case planning:
		return RepoSpecsInPlace
	default:
		return RepoCode
	}
}

// EffectivePolicy es la política efectiva del repositorio de facts (RF-BRA-03): la que el motor
// necesita para conocer lo declarado de su promoción y de qué capa sale.
func EffectivePolicy(policy Policy, facts RepoFacts) RepoPolicy {
	return repoPolicy(policy, facts)
}

// repoPolicy es la política efectiva de un repositorio (RF-BRA-03): la entrada de
// `repositories:` o, sin ella, la del workspace. Un repositorio fuera de la carpeta
// maestra solo hereda la del workspace.
func repoPolicy(policy Policy, facts RepoFacts) RepoPolicy {
	if facts.RelPath == "" {
		return policy.workspacePolicy()
	}
	return policy.For(facts.RelPath)
}

// repoName es el `<repo>` de la ruta del worktree (RF-BRA-11, S-17): el último
// segmento de la ruta declarada y, para `.`, el nombre del directorio de la raíz git.
func repoName(facts RepoFacts) string {
	if name := DeclaredRepositoryName(facts.DeclaredPath); name != "" {
		return name
	}
	return filepath.Base(facts.GitRoot)
}

// DeclaredRepositoryName es el `<repo>` que da una ruta declarada en axiom.yaml: su último
// segmento (`repo-backend` para `apps/repo-backend`), o vacío si no lo tiene (`.`). Es también la
// clave de `--branch <repo>=<rama>` (H-145).
func DeclaredRepositoryName(declaredPath string) string {
	declared := path.Clean(strings.ReplaceAll(strings.TrimSpace(declaredPath), `\`, "/"))
	if name := path.Base(declared); name != "." && name != ".." && name != "/" {
		return name
	}
	return ""
}

// trackingBranch devuelve la rama de seguimiento del repositorio, o la cadena vacía si
// no tiene ramas de rol.
func trackingBranch(repo RepoPlan) string {
	for _, branch := range repo.Branches {
		if branch.Kind == KindRole {
			return repo.Branches[0].Name
		}
	}
	return ""
}

// plannedWorkspace sitúa el workspaceRoot y el planning home del plan: dentro del
// worktree de la rama del cambio del planning home, con la ruta relativa que tienen en
// el checkout, o en el propio checkout cuando el repositorio no tiene worktree (el de
// specs de un multirepo, que se trabaja in situ).
func plannedWorkspace(in PlanInput, planning RepoPlan) (workspaceRoot, planningHome string) {
	workspaceRoot = in.WorkspaceRoot
	if len(planning.Branches) > 0 && planning.Branches[0].Worktree != "" {
		workspaceRoot = planning.Branches[0].Worktree
		if rel := in.WorkspaceRel; rel != "" && rel != "." {
			workspaceRoot = filepath.Join(workspaceRoot, filepath.FromSlash(rel))
		}
	}
	// Sin configuración, Roots devuelve el planning home literal bajo la raíz.
	_, planningHome = workspace.Roots(nil, workspaceRoot)
	return workspaceRoot, planningHome
}
