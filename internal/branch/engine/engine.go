// Package engine es el motor de `axiom branch` (INC-25, design D-01 y §4.2): reúne los
// hechos de solo lectura de un cambio (el proyecto, su kickoff, sus repositorios y su
// estado en git), se los entrega al planificador puro de internal/branch y describe el
// resultado. Trae `Status`, de solo lectura, `Ensure`, que crea las ramas del cambio y
// sus worktrees, y `Done`, que las elimina una vez fusionadas; el resto de operaciones que
// escriben llegan con las siguientes rebanadas.
//
// No lanza procesos ni abre la red: toda lectura de git pasa por gitcommon.Run a través
// de internal/branch/gitcli (RF-BRA-01). Los textos para el usuario están en castellano.
package engine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/gitcli"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/registry"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// gitReader son las lecturas de git que usa el motor en esta rebanada. Es un subconjunto
// del puerto branch.Git: cada método se añade a él con el primer llamador que lo usa
// (tasks.md, decisión T1), y el motor pasa a depender de branch.Git entero cuando
// existan las escrituras de `ensure`.
type gitReader interface {
	TopLevel(ctx context.Context, dir string) (string, error)
	CommonDir(ctx context.Context, dir string) (string, error)
	ResolveCommit(ctx context.Context, dir, ref string) (sha string, ok bool, err error)
	BranchExists(ctx context.Context, dir, name string) (bool, error)
	Worktrees(ctx context.Context, dir string) ([]branch.WorktreeEntry, error)
	DirtyPaths(ctx context.Context, dir string) ([]string, error)
	RemoteConfigured(ctx context.Context, dir, remote string) (bool, error)
	DirtyPathsUnder(ctx context.Context, dir string, paths []string) ([]string, error)
	AheadBehind(ctx context.Context, dir, base, branch string) (ahead, behind int, err error)
	TreeDirs(ctx context.Context, dir, rev, relPath string) (dirs []string, exists bool, err error)
	FileAt(ctx context.Context, dir, rev, relPath string) (content []byte, exists bool, err error)
	IsAncestor(ctx context.Context, dir, ancestor, descendant string) (bool, error)
	MergeTreeEquivalent(ctx context.Context, dir, target, branch string) (equivalent, supported bool, err error)
	RevList(ctx context.Context, dir string, firstParent bool, revisions ...string) ([]branch.RevEntry, error)
	CommitFiles(ctx context.Context, dir string, revisions ...string) ([]branch.CommitPaths, error)
	MergeResolvedPaths(ctx context.Context, dir, sha string) ([]string, error)
	BranchCreation(ctx context.Context, dir, name string) (sha, from string, ok bool, err error)
	RemoteBranches(ctx context.Context, dir, prefix string) ([]string, error)
}

var _ gitReader = (*gitcli.Git)(nil)

// gitWriter son las operaciones de git que cambian algo y usan `ensure` y `done` (design D-05,
// fases 3 y 4, y D-09): crear la rama y desplegarla en un worktree (modo `worktree`) o en el
// propio repositorio con `Switch` (modo `in_place`), retirar el worktree y borrar la rama local en
// `done`, siempre con dir en el checkout principal, y `Fetch`, la única operación remota
// (`--fetch`, RF-BRA-10). Es un subconjunto del puerto branch.Git y, como las lecturas, crece con
// el primer llamador. Fetch sigue siendo la única operación remota; ningún método publica:
// `axiom branch` nunca ejecuta `push` (RF-BRA-01). CreateTrackingBranch adopta una referencia
// remota ya traída a local (RF-BRA-27).
type gitWriter interface {
	CreateBranch(ctx context.Context, dir, name, startPoint string) error
	CreateTrackingBranch(ctx context.Context, dir, name, remoteRef string) error
	AddWorktree(ctx context.Context, dir, path, branch string) error
	Switch(ctx context.Context, dir, branch string) error
	RemoveWorktree(ctx context.Context, dir, path string, force bool) error
	RemoveEmptyDir(ctx context.Context, path string) error
	DeleteBranch(ctx context.Context, dir, name string) error
	Fetch(ctx context.Context, dir, remote string) error
	FetchWithin(ctx context.Context, dir, remote string, timeout time.Duration) error
	FastForward(ctx context.Context, dir, ref string) error
}

var _ gitWriter = (*gitcli.Git)(nil)

// Engine es el motor de ramas.
type Engine struct {
	git      gitReader
	writer   gitWriter
	registry *registry.Store
	// prefs son las preferencias personales de worktree del hub (RF-HUB-07). nil, en las
	// pruebas que construyen el motor a mano, equivale a los valores por defecto sin leer
	// el hub.
	prefs branch.Prefs
	// goos es el sistema operativo cuyas reglas de rutas aplica el planificador
	// (branch.PathRules): en Windows rige el límite de longitud de los worktrees.
	goos string
	// now es el reloj del autofetch (sello e intervalo); nil equivale a time.Now.
	now func() time.Time
	// listing es la caché del listado del panel (listing_cache.go); nil evalúa siempre.
	listing *ListingCache
}

// Default monta el motor con las operaciones reales de git, el registro local y las reglas
// de rutas del sistema operativo en el que corre.
func Default() *Engine {
	git := gitcli.New()
	return &Engine{git: git, writer: git, registry: registry.New(), prefs: hubPrefs{}, goos: runtime.GOOS}
}

// changeFacts son los hechos de solo lectura de un cambio: la entrada del planificador y
// lo que el motor necesita después para describir el resultado.
type changeFacts struct {
	input branch.PlanInput
	// location es el proyecto que resolvió cwd: lo necesita la lista de pendientes de
	// archivar, que lee el planning home de la rama de integración.
	location workspace.Location
	// record es el registro local del cambio, o nil si no lo tiene.
	record *branch.Record
	// worktrees es `git worktree list` de cada repositorio del plan, por raíz git: se lee
	// una vez, para el planificador y para describir las ramas.
	worktrees map[string][]branch.WorktreeEntry
	// prefs son las preferencias personales de worktree del proyecto (hub): su raíz entra en
	// el plan y `ensure` resuelve con ellas el modo de trabajo.
	prefs workPrefs
	// warnings son los avisos de la selección de repositorios (`--repo`): `ensure` los añade al
	// resultado.
	warnings []string
}

// gather reúne los hechos de solo lectura de un cambio y compone la entrada del
// planificador (design §3.1): el proyecto que resuelve cwd, el kickoff y el registro
// local del cambio, las raíces git del planning home y de los repositorios que declaran
// los roles sellados, y los worktrees que git ya conoce en ellos. Devuelve el rechazo que
// impide planificar, siempre antes de leer nada con el nombre del cambio.
func (e *Engine) gather(ctx context.Context, operation, cwd, change string, lane branch.Lane) (changeFacts, *branch.Refusal) {
	return e.gatherUnder(ctx, operation, cwd, change, lane, nil)
}

// gatherUnder es gather con un gancho opcional: lock, si no es nil, se llama con el git
// common dir del repositorio del planning home en cuanto se conoce y antes de leer el
// registro ni ningún otro hecho del cambio. `ensure` bloquea ahí el cambio (design D-05), de
// modo que todo lo que lee y decide después lo hace con el cambio ya en exclusiva. Un
// rechazo del gancho aborta la lectura.
func (e *Engine) gatherUnder(ctx context.Context, operation, cwd, change string, lane branch.Lane, lock func(commonDir string) *branch.Refusal) (changeFacts, *branch.Refusal) {
	return e.gatherWith(ctx, operation, cwd, change, lane, lock, gatherOptions{})
}

// gatherWith es gatherUnder con las peticiones de `ensure` que condicionan el plan: las
// excepciones de la invocación, que se contrastan con las del registro (RF-BRA-12), y los
// repositorios de `--repo` (RF-BRA-14).
func (e *Engine) gatherWith(ctx context.Context, operation, cwd, change string, lane branch.Lane, lock func(commonDir string) *branch.Refusal, options gatherOptions) (changeFacts, *branch.Refusal) {
	if reason := directoryProblem(cwd); reason != "" {
		return changeFacts{}, branch.UnusableDirectory(operation, reason)
	}
	if refusal := branch.ValidateChangeName(operation, cwd, change); refusal != nil {
		return changeFacts{}, refusal
	}
	location, err := workspace.Locate(cwd)
	if err != nil {
		return changeFacts{}, branch.LocateRefusal(err)
	}
	if refusal := branch.ConfigRefusal(location); refusal != nil {
		return changeFacts{}, refusal
	}

	topology := topologyOf(location)
	planning, refusal := e.repositoryFacts(ctx, operation, location, location.WorkspaceRoot, ".", location.WorkspaceRoot)
	if refusal != nil {
		return changeFacts{}, refusal
	}
	workspaceRel, inside := relativeWithin(planning.GitRoot, location.WorkspaceRoot)
	if !inside {
		workspaceRel = "."
	}

	if lock != nil {
		if refusal := lock(planning.CommonDir); refusal != nil {
			return changeFacts{}, refusal
		}
	}
	// El registro vive en el git common dir del repositorio del planning home (RF-BRA-15).
	record, err := e.registry.Load(planning.CommonDir, lane, change)
	if err != nil {
		return changeFacts{}, registryRefusal(err, cwd, change)
	}
	exceptions, refusal := mergeExceptions(operation, cwd, change, lane, record, options.exceptions)
	if refusal != nil {
		return changeFacts{}, refusal
	}

	hasKickoff, sealed, snapshot, refusal := sealedRoles(cwd, location, change, lane)
	if refusal != nil {
		return changeFacts{}, refusal
	}
	if options.sealing {
		// `kickoff seal` calcula la instantánea con los roles que va a sellar: aún no hay kickoff.
		hasKickoff, sealed, snapshot = true, options.sealRoles, nil
	}
	code, skipped, refusal := e.declaredRepositories(ctx, operation, location, &planning, sealed)
	if refusal != nil {
		return changeFacts{}, refusal
	}
	chosen, refusal := e.chooseRepositories(ctx, operation, location, planning, lane, code, record, options.repos)
	if refusal != nil {
		return changeFacts{}, refusal
	}
	code, skipped = chosen.code, append(skipped, chosen.skipped...)

	// Los nombres congelados del registro entran al planificador por repositorio (D-09).
	freezeFromRecord(record, &planning, code, chosen.included)

	worktrees := map[string][]branch.WorktreeEntry{}
	var existing []branch.WorktreeEntry
	for _, facts := range slices.Concat([]branch.RepoFacts{planning}, code, chosen.included) {
		listed, err := e.git.Worktrees(ctx, facts.GitRoot)
		if err != nil {
			return changeFacts{}, gitRefusal(operation, cwd, "listar los worktrees de "+facts.GitRoot, err)
		}
		worktrees[facts.GitRoot] = listed
		existing = append(existing, listed...)
	}

	prefs := e.workPrefs(location, planning)
	facts := changeFacts{
		record:    record,
		worktrees: worktrees,
		location:  location,
		prefs:     prefs,
		warnings:  chosen.warnings,
		input: branch.PlanInput{
			Operation:     operation,
			Lane:          lane,
			Change:        change,
			Topology:      topology,
			Master:        location.Master,
			WorkspaceRoot: location.WorkspaceRoot,
			WorkspaceRel:  workspaceRel,
			PlanningRepo:  planning,
			CodeRepos:     code,
			IncludedRepos: chosen.included,
			Skipped:       skipped,
			HasKickoff:    hasKickoff,
			SealedRoles:   sealed,
			Snapshot:      snapshot,
			Policy:        branch.ResolvePolicy(location.Config),
			Exceptions:    exceptions,
			// La raíz de worktrees es la de las preferencias del hub o, sin ellas, la de por
			// defecto de la carpeta maestra del checkout principal, con la grafía que usa git
			// (en Windows, la carpeta maestra puede llegar con un nombre corto 8.3): el
			// planificador compara sus rutas con las de git por texto.
			WorktreeRoot:      prefs.root,
			ExistingWorktrees: existing,
			PathRules:         branch.PathRules{GOOS: e.goos},
			Sealing:           options.sealing,
		},
	}
	// Los valores de las variables de plantilla solo se leen si alguna plantilla interviene (D-13).
	facts.input.TemplateValues = resolveTemplateValues(facts.input, location)
	if refusal := kindConflict(operation, cwd, facts.input); refusal != nil {
		return changeFacts{}, refusal
	}
	return facts, nil
}

// topologyOf es la topología del proyecto: sin axiom.yaml rige el monorepo embebido.
func topologyOf(location workspace.Location) workspace.TopologyType {
	if location.Config != nil {
		return location.Config.Workspace.Topology
	}
	return workspace.TopologyMonorepoEmbedded
}

// resolveDirectory devuelve dir con la grafía que usa git (los enlaces simbólicos y los
// nombres cortos 8.3 resueltos), o dir tal cual si no se puede resolver.
func resolveDirectory(dir string) string {
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		return resolved
	}
	return dir
}

// registryRefusal traduce el fallo del registro local a `config_invalid`: el registro es
// estado derivado, de modo que la continuación es borrar el fichero y reconstruirlo con
// `ensure`.
func registryRefusal(err error, cwd, change string) *branch.Refusal {
	rebuild := fmt.Sprintf("axiom branch ensure --change %s --cwd %s", pathquote.ShellWord(change), pathquote.Quote(cwd))
	refusal := &branch.Refusal{
		Code:         branch.CodeConfigInvalid,
		Message:      err.Error(),
		Continuation: fmt.Sprintf("borra el fichero del registro local (es estado derivado) y reconstrúyelo con `%s`", rebuild),
	}
	var failure *registry.FileError
	if errors.As(err, &failure) {
		refusal.Continuation = fmt.Sprintf("borra %s (es estado local derivado) y reconstrúyelo con `%s`", pathquote.Quote(failure.Path), rebuild)
		refusal.Details = map[string]string{"path": failure.Path}
	}
	return refusal
}

// repositoryFacts lee la raíz git y el git common dir del repositorio que contiene dir
// (RF-BRA-06: con las consultas de git, nunca suponiendo un `.git` literal). declared es
// la ruta tal como se declaró. errorDir es el directorio que citan los rechazos.
func (e *Engine) repositoryFacts(ctx context.Context, operation string, location workspace.Location, dir, declared, errorDir string) (branch.RepoFacts, *branch.Refusal) {
	root, err := e.git.TopLevel(ctx, dir)
	if err != nil {
		return branch.RepoFacts{}, gitRefusal(operation, errorDir, "localizar la raíz del repositorio", err)
	}
	return e.completeFacts(ctx, operation, location, dir, root, declared, errorDir)
}

// completeFacts completa los hechos de un repositorio cuya raíz git ya se conoce: su
// git common dir y su ruta relativa a la carpeta maestra.
func (e *Engine) completeFacts(ctx context.Context, operation string, location workspace.Location, dir, root, declared, errorDir string) (branch.RepoFacts, *branch.Refusal) {
	common, err := e.git.CommonDir(ctx, dir)
	if err != nil {
		return branch.RepoFacts{}, gitRefusal(operation, errorDir, "localizar el directorio común de git", err)
	}
	facts := branch.RepoFacts{GitRoot: root, CommonDir: common, DeclaredPath: declared}
	// Un repositorio fuera de la carpeta maestra no puede tener entrada propia en
	// `repositories:` (sus rutas son relativas a ella): rige la política del workspace.
	if relative, inside := relativeWithin(location.Master, root); inside {
		facts.RelPath = relative
	}
	return facts, nil
}

// sealedRoles devuelve los roles sellados en el kickoff del cambio. El carril ODD no
// tiene kickoff (RF-BRA-14) y un cambio sin sellar no tiene roles aún: ambos devuelven
// hasKickoff = false. Con instantánea de política git (RF-KOF-06) la devuelve también: el plan
// conserva sus nombres de rama (decisión T2). Un kickoff que no se puede leer no se trata como
// «sin sellar» (T-10): es un rechazo.
func sealedRoles(cwd string, location workspace.Location, change string, lane branch.Lane) (hasKickoff bool, roles []string, snapshot *kickoff.GitSnapshot, refusal *branch.Refusal) {
	if lane == branch.LaneODD {
		return false, nil, nil, nil
	}
	changeRoot := filepath.Join(location.PlanningHome, "changes", change)
	sealed, err := kickoff.Load(changeRoot)
	if err != nil {
		kickoffPath := filepath.Join(changeRoot, kickoff.KickoffFileName)
		return false, nil, nil, &branch.Refusal{
			Code:         branch.CodeConfigInvalid,
			Message:      fmt.Sprintf("el kickoff del cambio %s no se puede leer: %v", change, err),
			Continuation: fmt.Sprintf("restaura o corrige %s y comprueba con `axiom sdd status %s --cwd %s`", pathquote.Quote(kickoffPath), change, pathquote.Quote(cwd)),
			Details:      map[string]string{"path": kickoffPath},
		}
	}
	if sealed == nil {
		return false, nil, nil, nil
	}
	for _, role := range sealed.Config.Roles {
		roles = append(roles, role.Role)
	}
	return true, roles, sealed.Git, nil
}

// declaredRepository es una ruta que declara un rol en axiom.yaml.
type declaredRepository struct{ role, path string }

// declaredRepositories resuelve a raíces git, sin repetidos, los repositorios que
// declaran los roles sellados del cambio (`fullstack` toca los de todos los roles), y
// asocia a cada raíz los roles que la declaran. Los que resuelven a la raíz del
// planning home se anotan en planning. Una ruta que no existe o no es un repositorio
// git se omite sin abortar (RF-BRA-06).
func (e *Engine) declaredRepositories(ctx context.Context, operation string, location workspace.Location, planning *branch.RepoFacts, sealed []string) ([]branch.RepoFacts, []branch.SkippedPath, *branch.Refusal) {
	var code []*branch.RepoFacts
	var skipped []branch.SkippedPath
	for _, declared := range declaredPaths(location.Config, sealed) {
		dir := declared.path
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(location.Master, filepath.FromSlash(strings.ReplaceAll(dir, `\`, "/")))
		}
		dir = filepath.Clean(dir)
		if reason := missingPath(dir); reason != "" {
			skipped = append(skipped, skip(dir, declared.role, reason))
			continue
		}
		root, err := e.git.TopLevel(ctx, dir)
		if errors.Is(err, gitcommon.ErrNotGitRepository) {
			skipped = append(skipped, skip(dir, declared.role, "no pertenece a ningún repositorio git"))
			continue
		}
		if err != nil {
			return nil, nil, gitRefusal(operation, location.Master, "localizar la raíz git de "+dir, err)
		}

		repository := repositoryAt(append([]*branch.RepoFacts{planning}, code...), root)
		if repository == nil {
			facts, refusal := e.completeFacts(ctx, operation, location, dir, root, declared.path, location.Master)
			if refusal != nil {
				return nil, nil, refusal
			}
			repository = &facts
			code = append(code, repository)
		}
		if !slices.Contains(repository.Roles, declared.role) {
			repository.Roles = append(repository.Roles, declared.role)
		}
	}
	values := make([]branch.RepoFacts, 0, len(code))
	for _, repository := range code {
		values = append(values, *repository)
	}
	return values, skipped, nil
}

// declaredPaths son las rutas que declaran, en axiom.yaml, los roles sellados del
// cambio, en orden estable (por rol y, dentro de cada rol, por orden de declaración).
// `fullstack` cuenta como todos los roles declarados (RF-BRA-04, S-3).
func declaredPaths(cfg *workspace.WorkspaceConfig, sealed []string) []declaredRepository {
	if cfg == nil || len(sealed) == 0 {
		return nil
	}
	fullstack := slices.ContainsFunc(sealed, multirole.TouchesEveryRepository)
	var declared []declaredRepository
	for _, role := range slices.Sorted(maps.Keys(cfg.Roles)) {
		if !fullstack && !slices.ContainsFunc(sealed, func(candidate string) bool { return strings.EqualFold(candidate, role) }) {
			continue
		}
		for _, entry := range cfg.Roles[role].Repositories {
			declared = append(declared, declaredRepository{role: role, path: entry.Path})
		}
	}
	return declared
}

// repositoryAt devuelve el repositorio de la lista cuya raíz git es root (por identidad
// de ruta, no por texto), o nil.
func repositoryAt(repositories []*branch.RepoFacts, root string) *branch.RepoFacts {
	for _, repository := range repositories {
		if pathidentity.SameDirectory(repository.GitRoot, root) {
			return repository
		}
	}
	return nil
}

// missingPath explica por qué una ruta declarada no se puede usar como directorio, o
// devuelve la cadena vacía si es un directorio al que se puede acceder.
func missingPath(dir string) string {
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "no existe"
	case err != nil:
		return fmt.Sprintf("no es accesible (%v)", err)
	case !info.IsDir():
		return "no es un directorio"
	}
	return ""
}

// skip compone la ruta omitida: nombra la ruta, el rol y el motivo (RF-BRA-06).
func skip(dir, role, reason string) branch.SkippedPath {
	return branch.SkippedPath{
		Path:    dir,
		Role:    role,
		Code:    branch.CodeNotAGitRepository,
		Message: fmt.Sprintf("la ruta %s declarada por el rol %s %s; se omite del plan", dir, role, reason),
	}
}

// directoryProblem explica por qué dir no sirve como directorio de partida, o devuelve
// la cadena vacía si es un directorio al que se puede acceder.
func directoryProblem(dir string) string {
	info, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Sprintf("el directorio %s no existe", dir)
	case err != nil:
		return fmt.Sprintf("no se pudo acceder al directorio %s: %v", dir, err)
	case !info.IsDir():
		return fmt.Sprintf("%s no es un directorio", dir)
	}
	return ""
}

// gitRefusal traduce un fallo de las lecturas de git: «no es un repositorio» es un
// rechazo (`not_a_git_repository`); cualquier otro es `git_failed`, que nombra la
// operación y resume el error de git (RF-BRA-02).
func gitRefusal(operation, dir, gitOperation string, err error) *branch.Refusal {
	if errors.Is(err, gitcommon.ErrNotGitRepository) {
		return branch.NotAGitRepository(operation, dir)
	}
	return branch.GitFailed(operation, dir, gitOperation, err)
}

// relativeWithin devuelve la ruta de descendant relativa a ancestor, con «/» (`.` si es
// el propio ancestor), y false si descendant no está dentro de él. Asciende desde
// descendant comparando cada directorio con ancestor por identidad, no por texto: git
// devuelve la grafía larga de Windows y la carpeta maestra puede llevar el nombre corto
// 8.3 (tasks.md, regla 10).
func relativeWithin(ancestor, descendant string) (string, bool) {
	var segments []string
	for current := filepath.Clean(descendant); ; {
		if pathidentity.SameDirectory(current, ancestor) {
			if len(segments) == 0 {
				return ".", true
			}
			slices.Reverse(segments)
			return path.Join(segments...), true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
		segments = append(segments, filepath.Base(current))
		current = parent
	}
}
