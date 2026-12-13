package engine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// EnsureRequest es la petición de `ensure`. CWD debe ser un directorio absoluto. Fetch pide
// `git fetch origin` en cada repositorio del plan antes de resolver la base (`--fetch`,
// RF-BRA-10): sin él, `ensure` no hace ninguna operación remota. Mode es `--mode`: la
// respuesta a `ask` o un modo explícito (`worktree` o `in_place`); vacío si no se indicó
// (RF-BRA-08). Exceptions son `--prefix`, `--branch` y `--base`, que se registran por cambio
// (RF-BRA-12); Repos, los `--repo` (RF-BRA-12, RF-BRA-14): en el carril ODD incluyen
// repositorios y en el SDD acotan los del plan. Archive pide el plan de archivado en lugar del
// del cambio (`--archive`, RF-BRA-13, design D-25): solo crea la rama de archivado del repositorio
// del planning home, con Exceptions.Prefix como único prefijo admitido, y rechaza el cambio que
// aún no está fusionado en la base (`change_not_integrated`).
type EnsureRequest struct {
	CWD        string
	Change     string
	Lane       branch.Lane
	Fetch      bool
	Mode       branch.Mode
	Exceptions branch.Exceptions
	Repos      []string
	Archive    bool
	// Promotions son los `--promotion` (`<modo>` o `<repo>=<modo>`, RF-BRA-29): la respuesta a la
	// pregunta de promoción de un repositorio de dos etapas o su modo explícito. Vacío si no se
	// dieron.
	Promotions []branch.PromotionRequest
	// Role es `--role` ya validado por el adaptador (RF-BRA-33): el rol que entra. Solo él hace
	// salir de «pendiente» a su rama con `{task_ref}`: la crea con su base, destino y promoción
	// resueltos en este momento. Vacío, ninguna rama pendiente se crea (design D-07 y D-08).
	Role string
}

// Ensure crea lo que falta de las ramas del cambio y las despliega según el modo de trabajo
// (RF-BRA-07, RF-BRA-08, design D-05): en `worktree`, un worktree por rama; en `in_place`, la
// rama de seguimiento en el propio repositorio con `git switch`. La base se resuelve sin red
// (D-06):
//
//  1. bloquea el cambio en exclusiva (un bloqueo por cambio en el git common dir: con otra
//     ejecución en marcha, `plan_conflict`), reúne los hechos de solo lectura (gather),
//     resuelve el modo de trabajo (registro > `--mode` > hub > defecto, D-08: con `ask` y sin
//     respuesta, `decision_required` antes de cualquier otra cosa, también antes del fetch) y
//     planifica (branch.Plan);
//  2. comprueba, sin efectos, todos los repositorios del plan antes de mutar ninguno
//     (checkPlan): con `--fetch`, el `git fetch origin` de cada repositorio, antes de
//     resolver la base; que la base existe, que ninguna rama está desplegada en un
//     worktree desconocido y que las rutas planificadas están libres; en `in_place`, que
//     el repositorio tiene el árbol limpio si va a cambiar de rama (`dirty_worktree`, sin
//     modificar nada: ya en la rama esperada es un no-op, RF-BRA-09);
//  3. aplica solo lo que falta (apply): crea las ramas que no existen, desde la base o,
//     las de rol, desde la de seguimiento, y los worktrees que no existen (en `in_place`,
//     el `git switch` a la rama de seguimiento), siempre con cmd.Dir en el checkout
//     principal. Nunca mueve ni reinicia una rama existente; en `worktree` tampoco toca el
//     checkout principal;
//  4. guarda el registro local, compuesto desde el plan y el estado final de git: solo se
//     escribe si cambian sus bytes, y un registro borrado se recompone idéntico;
//  5. describe el estado final, sin acciones ni marcas de tiempo, de modo que repetir la
//     orden con el mismo estado da el mismo resultado byte a byte.
//
// Un fallo de git durante la aplicación es `git_failed` y repetir `ensure` completa lo
// pendiente; un fallo de la comprobación (incluido `fetch_failed`) no deja ni ramas, ni
// worktrees, ni registro. La única operación remota es `git fetch origin` con `--fetch`.
//
// Las excepciones por cambio (`--prefix`, `--branch`, `--base`, RF-BRA-12) se validan antes de
// bloquear nada (`invalid_name`), se contrastan con las del registro (una contradicción de lo
// materializado es `plan_conflict`, la repetición idéntica es idempotente) y se registran. En un
// multirepo, el repositorio de specs se trabaja in situ: nunca recibe ramas, worktrees ni
// checkout, y fuera de su integración se rechaza (`specs_repo_not_on_integration`, RF-BRA-05). El
// carril ODD (RF-BRA-14) no tiene roles ni kickoff y `--repo` incluye repositorios de código.
//
// Con Archive (`--archive`, design D-25) la misma secuencia planifica y crea solo la rama de
// archivado (archive.go): aplica el modo registrado del cambio, comprueba además que la base ya
// contiene el cambio fusionado, no toca las ramas del cambio ni las de rol y registra la rama con
// `kind: archive`.
func (e *Engine) Ensure(ctx context.Context, r EnsureRequest) branch.Result {
	const operation = "ensure"
	// command es la orden que repiten las continuaciones: la de archivado lleva `--archive`, de
	// modo que repetirla no cree la rama del cambio. El resultado sigue siendo el de `ensure`.
	command := operation
	if r.Archive {
		command = archiveCommand
	}
	refused := func(refusal *branch.Refusal) branch.Result {
		if refusal.Code == branch.CodeGitFailed {
			// Un fallo de git no deja un estado inconsistente: repetir `ensure` completa
			// lo que falte, de modo que la continuación es la orden con el cambio.
			refusal.Continuation = fmt.Sprintf("comprueba que git está instalado y que puedes escribir en el repositorio, y repite `axiom branch %s --change %s --cwd %s`: completa lo que falte", command, r.Change, pathquote.Quote(r.CWD))
		}
		return branch.NewResult(operation).Refused(refusal)
	}
	// Solo `worktree` e `in_place` son respuestas: `ask` es una preferencia, no un modo que
	// se materialice.
	if r.Mode != "" && r.Mode != branch.ModeWorktree && r.Mode != branch.ModeInPlace {
		return refused(branch.InvalidMode(command, r.Change, r.CWD, r.Lane, r.Mode))
	}
	// Un nombre inválido de la invocación se rechaza antes de bloquear el cambio ni leer nada.
	if refusal := branch.ValidateExceptions(command, r.CWD, r.Change, r.Exceptions); refusal != nil {
		return refused(refusal)
	}
	options := gatherOptions{exceptions: r.Exceptions, repos: r.Repos}
	if r.Archive {
		// El archivado no toca el plan del cambio: sus excepciones no se contrastan con las
		// registradas (la petición las lleva al plan de archivado) y `--repo` no tiene
		// repositorios que acotar.
		options = gatherOptions{}
	}

	// El bloqueo se toma en cuanto se conoce el git common dir y se suelta al terminar,
	// también cuando se rechaza.
	var unlock func()
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	acquire := func(commonDir string) *branch.Refusal {
		release, err := e.registry.Lock(ctx, commonDir, r.Lane, r.Change)
		if err != nil {
			return lockRefusal(err, command, r.Change, r.CWD)
		}
		unlock = release
		return nil
	}
	// gather reúne los hechos de solo lectura; con `--archive`, la entrada del planificador pasa a
	// ser la del plan de archivado, y una petición que no se puede atender se rechaza ya, antes de
	// preguntar por el modo de trabajo.
	gather := func(lock func(commonDir string) *branch.Refusal) (changeFacts, *branch.Refusal) {
		facts, refusal := e.gatherWith(ctx, command, r.CWD, r.Change, r.Lane, lock, options)
		if refusal == nil && !r.Archive {
			refusal = e.recoverPending(ctx, command, r.CWD, &facts)
		}
		if refusal == nil && r.Archive {
			refusal = useArchivePlan(&facts, r)
		}
		if refusal == nil && !r.Archive {
			// Después de recoverPending, que solo recupera candidatos ya existentes: la entrada del
			// rol no adopta ninguna rama que no haya creado ya la orden.
			facts.input.EnteringRole = r.Role
		}
		return facts, refusal
	}

	facts, refusal := gather(acquire)
	if refusal != nil {
		return refused(refusal)
	}
	mode, refusal := resolveMode(command, r, facts)
	if refusal != nil {
		return refused(refusal)
	}
	// En `in_place` las ramas se despliegan en el propio repositorio: el plan no lleva rutas
	// de worktree (ni se comprueba su colocación ni su longitud).
	facts.input.InPlace = mode.mode == branch.ModeInPlace
	// La promoción se resuelve y, con `ask` sin respuesta, se pregunta después del modo de
	// trabajo y antes de cualquier fetch o escritura. Con `--archive` no se resuelve: el plan de
	// archivado sale de la integración y conserva el modo ya registrado.
	var (
		plan              branch.ChangePlan
		promotionWarnings []string
	)
	if r.Archive {
		plan, refusal = branch.Plan(facts.input)
	} else {
		plan, promotionWarnings, refusal = e.planEnsure(ctx, &facts, ensureArgs(command, r), r.Promotions)
	}
	if refusal != nil {
		return refused(refusal)
	}
	promotions, exceptions := facts.input.Promotions, facts.input.Exceptions

	// El interruptor del autofetch se lee aquí, después de resolver el modo y la promoción, de
	// modo que un `decision_required` llega antes de cualquier red (D-04).
	fetching := fetchNone
	switch {
	case r.Fetch:
		fetching = fetchExplicit
	case e.autofetchEnabled(facts):
		fetching = fetchImplicit
	}
	pending, report, refusal := e.checkPlan(ctx, command, r.CWD, plan, facts, fetching)
	if refusal != nil {
		return refused(refusal)
	}
	if len(pending) > 0 {
		if refusal := e.apply(ctx, command, r.CWD, pending); refusal != nil {
			return refused(refusal)
		}
		// El estado final se lee de git otra vez: es el mismo camino que sigue la
		// ejecución que no tiene nada que crear, de modo que ambas describen lo mismo. El
		// cambio ya está bloqueado: esta lectura no lo vuelve a bloquear.
		if facts, refusal = gather(nil); refusal != nil {
			return refused(refusal)
		}
		facts.input.InPlace = mode.mode == branch.ModeInPlace
		// El modo de promoción ya está resuelto, y guardado el pedido antes de sellar (H-194): se reaplican.
		facts.input.Promotions, facts.input.Exceptions = promotions, exceptions
		if plan, refusal = branch.Plan(facts.input); refusal != nil {
			return refused(refusal)
		}
	}

	record := newRecord(facts, plan, mode)
	if r.Archive {
		record = newArchiveRecord(facts, plan, mode)
	}
	if err := e.registry.Save(facts.input.PlanningRepo.CommonDir, record); err != nil {
		return refused(writeRefusal(err, command, r.Change, r.CWD))
	}
	facts.record = &record

	result, refusal := e.describe(ctx, command, r.CWD, facts, plan)
	if refusal != nil {
		return refused(refusal)
	}
	reportCreated(&result, pending)
	result.Operation = operation
	// `fetched` dice qué repositorios se trajeron en esta ejecución: describe solo lee
	// referencias locales y deja `base.fetched` en falso.
	for i := range result.Repositories {
		repository := &result.Repositories[i]
		if base := repository.Base; base != nil && report.fetched[repository.GitRoot] {
			base.Fetched = true
		}
		// El repositorio de specs in situ no tiene base: su resultado va en `fetched`, solo con
		// el fetch implícito (la salida con el interruptor apagado no cambia).
		if value, ok := report.specs[repository.GitRoot]; ok {
			repository.Fetched = &value
		}
	}
	result.Warnings = append(result.Warnings, report.warnings...)
	// En `in_place` no hay worktrees: la raíz de worktrees no se informa.
	if !facts.input.InPlace {
		result.WorktreeRoot = plan.WorktreeRoot
	}
	result.Warnings = append(result.Warnings, facts.warnings...)
	result.Warnings = append(result.Warnings, promotionWarnings...)
	if facts.prefs.warning != "" {
		result.Warnings = append(result.Warnings, facts.prefs.warning)
	}
	return result
}

// ensureStep es lo que falta por crear de una rama del plan.
type ensureStep struct {
	branch string
	// createFrom es el punto de partida de la rama, o vacío si la rama ya existe.
	createFrom string
	// adopt dice que createFrom es la referencia remota local `refs/remotes/origin/<rama>` de una
	// rama ya publicada (RF-BRA-27): se crea con seguimiento, sin red. createdFrom y createdRef
	// son lo que `ensure` informa de la rama que crea (BranchResult.CreatedFrom y CreatedFromRef).
	adopt       bool
	createdFrom string
	createdRef  string
	// worktree es la ruta del worktree que falta, o vacía si la rama ya está desplegada.
	worktree string
	// switchTo dice que, en `in_place`, la rama aún no está desplegada en el propio
	// repositorio y hay que cambiar a ella con `git switch`.
	switchTo bool
}

// repositorySteps son los pasos pendientes de un repositorio del plan, con su checkout
// principal: toda creación se lanza desde él, también cuando cwd era un worktree enlazado
// (matriz de amenazas, «Selección de repositorio git»).
type repositorySteps struct {
	gitRoot      string
	name         string
	mainCheckout string
	steps        []ensureStep
	// fetched dice que la comprobación ejecutó `git fetch origin` en este repositorio.
	fetched bool
	// warning es el aviso del fetch implícito fallido de este repositorio, vacío si no falló.
	warning string
}

// fetchMode es cómo trae `ensure` el remoto (D-04): no lo trae, lo trae porque se pidió
// `--fetch` (un fallo rechaza con `fetch_failed`) o lo trae implícitamente porque el
// interruptor del autofetch está encendido (un fallo es un aviso y se sigue con la base local).
type fetchMode int

const (
	fetchNone fetchMode = iota
	fetchExplicit
	fetchImplicit
)

// autofetchFetchTimeout es el tiempo máximo del fetch implícito por repositorio; las pruebas lo
// reducen.
var autofetchFetchTimeout = 8 * time.Second

// fetchReport es lo que dejó el fetch de la comprobación del plan: los repositorios con base
// que se trajeron (por raíz git), el resultado de los de specs in situ (solo con fetch
// implícito) y los avisos de los fetch implícitos fallidos.
type fetchReport struct {
	fetched  map[string]bool
	specs    map[string]bool
	warnings []string
}

// autofetchEnabled lee la preferencia `autofetch` del hub por la identidad del proyecto. Sin
// puerto, con el proyecto sin registrar o con el hub ilegible vale apagado, sin ningún aviso
// nuevo en `ensure` (D-03, RF-HUB-07).
func (e *Engine) autofetchEnabled(facts changeFacts) bool {
	if e.prefs == nil {
		return false
	}
	master := resolveDirectory(projectMaster(facts.location, facts.input.PlanningRepo))
	enabled, _, _ := e.prefs.Autofetch(master)
	return enabled
}

// implicitFetch trae `origin` en el checkout principal con el tiempo máximo del autofetch.
// Sin `origin` configurado no hace nada ni avisa (`attempted` es falso). Un fallo, incluida la
// consulta de la configuración, devuelve el aviso en castellano y deja `fetched` en falso.
func (e *Engine) implicitFetch(ctx context.Context, repo branch.RepoPlan, mainCheckout string) (fetched bool, warning string) {
	configured, err := e.git.RemoteConfigured(ctx, mainCheckout, originRemote)
	if err == nil && !configured {
		return false, ""
	}
	if err == nil {
		err = e.writer.FetchWithin(ctx, mainCheckout, originRemote, autofetchFetchTimeout)
	}
	if err != nil {
		return false, fmt.Sprintf("el autofetch no pudo traer %s en %s (%v): se sigue con la base local", originRemote, repo.Name, err)
	}
	return true, ""
}

// checkPlan es la fase 3 de D-05: comprueba, sin efectos, todos los repositorios del plan
// antes de mutar ninguno y devuelve lo que falta por crear en cada uno, y lo que trajo el
// fetch. Con fetch, cada repositorio con ramas se trae justo antes de resolver su base. Los
// repositorios sin ramas (el de specs de un multirepo, que se trabaja in situ) no tienen nada
// que crear, pero sí que estar en su rama de integración (checkSpecsRepository, RF-BRA-05); con
// fetch implícito (y solo con él) también se traen, sin base ni avance.
func (e *Engine) checkPlan(ctx context.Context, operation, cwd string, plan branch.ChangePlan, facts changeFacts, fetching fetchMode) ([]repositorySteps, fetchReport, *branch.Refusal) {
	var pending []repositorySteps
	report := fetchReport{fetched: map[string]bool{}, specs: map[string]bool{}}
	for _, repo := range plan.Repositories {
		if len(repo.Branches) == 0 {
			if repo.Role == branch.RepoSpecsInPlace {
				if fetching == fetchImplicit {
					if listed := facts.worktrees[repo.GitRoot]; len(listed) > 0 {
						fetched, warning := e.implicitFetch(ctx, repo, listed[0].Path)
						report.specs[repo.GitRoot] = fetched
						if warning != "" {
							report.warnings = append(report.warnings, warning)
						}
					}
				}
				if refusal := e.checkSpecsRepository(ctx, operation, cwd, repo, facts); refusal != nil {
					return nil, fetchReport{}, refusal
				}
			}
			continue
		}
		steps, refusal := e.checkRepository(ctx, operation, cwd, repo, facts, fetching)
		if refusal != nil {
			return nil, fetchReport{}, refusal
		}
		report.fetched[repo.GitRoot] = steps.fetched
		if steps.warning != "" {
			report.warnings = append(report.warnings, steps.warning)
		}
		if len(steps.steps) > 0 {
			pending = append(pending, steps)
		}
	}
	return pending, report, nil
}

// checkRepository comprueba un repositorio del plan: con fetch, trae `origin`; después, que
// tiene base y, por rama, si existe, si está desplegada y dónde, y si su ruta planificada
// está libre. Devuelve el rechazo que impide aplicar el plan, o los pasos que faltan.
func (e *Engine) checkRepository(ctx context.Context, operation, cwd string, repo branch.RepoPlan, facts changeFacts, fetching fetchMode) (repositorySteps, *branch.Refusal) {
	change, master := facts.input.Change, facts.input.Master
	listed := facts.worktrees[repo.GitRoot]
	if len(listed) == 0 {
		return repositorySteps{}, gitRefusal(operation, cwd, "listar los worktrees de "+repo.GitRoot, errors.New("git no devolvió ningún worktree"))
	}
	pending := repositorySteps{name: repo.Name, gitRoot: repo.GitRoot, mainCheckout: listed[0].Path}

	// El fetch va antes de resolver la base (D-06): es lo único que cambia el resultado de
	// resolveBase. Solo trae referencias remotas locales; no crea ramas ni worktrees.
	switch fetching {
	case fetchExplicit:
		if err := e.writer.Fetch(ctx, pending.mainCheckout, originRemote); err != nil {
			return repositorySteps{}, branch.FetchFailed(operation, change, master, repo, originRemote, err)
		}
		pending.fetched = true
	case fetchImplicit:
		pending.fetched, pending.warning = e.implicitFetch(ctx, repo, pending.mainCheckout)
	}

	base, haveBase, err := e.resolveBase(ctx, repo)
	if err != nil {
		return repositorySteps{}, gitRefusal(operation, cwd, "resolver la rama de integración de "+repo.GitRoot, err)
	}
	if !haveBase {
		return repositorySteps{}, branch.BaseNotFound(operation, change, master, repo)
	}
	// La rama de archivado solo sale de una base que ya contiene el cambio fusionado (D-25).
	if facts.input.Archive {
		if refusal := e.checkIntegrated(ctx, operation, cwd, repo, facts, base, pending.fetched, fetching == fetchImplicit); refusal != nil {
			return repositorySteps{}, refusal
		}
	}

	registered := registeredWorktrees(facts.record, repo)
	deployed := map[string]branch.WorktreeEntry{}
	for _, entry := range listed {
		// Las vistas de candidato de RDD son worktrees desacoplados: no cuentan (D-07).
		if entry.Branch != "" && !entry.Detached {
			deployed[entry.Branch] = entry
		}
	}
	if facts.input.InPlace {
		return e.checkInPlaceRepository(ctx, operation, cwd, repo, facts, pending, base, deployed)
	}

	for _, planned := range repo.Branches {
		exists, err := e.git.BranchExists(ctx, repo.GitRoot, planned.Name)
		if err != nil {
			return repositorySteps{}, gitRefusal(operation, cwd, "comprobar si existe la rama "+planned.Name, err)
		}
		step := ensureStep{branch: planned.Name}
		if !exists {
			if refusal := e.startPoint(ctx, operation, cwd, repo, planned, base, &step); refusal != nil {
				return repositorySteps{}, refusal
			}
		}

		entry, isDeployed := deployed[planned.Name]
		switch {
		case isDeployed:
			known := e.samePlace(entry.Path, planned.Worktree) || (registered[planned.Name] != "" && e.samePlace(entry.Path, registered[planned.Name]))
			switch {
			case !known:
				inMain := e.samePlace(entry.Path, pending.mainCheckout)
				return repositorySteps{}, branch.BranchCheckedOutElsewhere(operation, change, master, repo, planned.Name, entry.Path, pending.mainCheckout, inMain)
			case !directoryExists(entry.Path):
				return repositorySteps{}, branch.PlannedPathConflict(operation, change, master, planned.Name, entry.Path,
					fmt.Sprintf("el worktree %s de la rama %s está registrado en git pero su directorio ya no existe", entry.Path, planned.Name),
					fmt.Sprintf("elimina su registro con `git -C %s worktree prune`", pathquote.Quote(pending.mainCheckout)))
			}
		case worktreeAt(listed, planned.Worktree, e.samePlace) != nil:
			other := worktreeAt(listed, planned.Worktree, e.samePlace)
			held := "HEAD desacoplado"
			if other.Branch != "" {
				held = "la rama " + other.Branch
			}
			return repositorySteps{}, branch.PlannedPathConflict(operation, change, master, planned.Name, planned.Worktree,
				fmt.Sprintf("la ruta %s planificada para la rama %s ya es un worktree con %s", planned.Worktree, planned.Name, held),
				fmt.Sprintf("retira ese worktree con `git -C %s worktree remove %s` o elige otro nombre de cambio", pathquote.Quote(pending.mainCheckout), pathquote.Quote(planned.Worktree)))
		default:
			if reason := occupied(planned.Worktree); reason != "" {
				return repositorySteps{}, branch.PlannedPathConflict(operation, change, master, planned.Name, planned.Worktree,
					fmt.Sprintf("la ruta %s planificada para el worktree de la rama %s %s", planned.Worktree, planned.Name, reason),
					fmt.Sprintf("mueve o borra %s, o elige otro nombre de cambio", pathquote.Quote(planned.Worktree)))
			}
			step.worktree = planned.Worktree
		}
		if step.createFrom != "" || step.worktree != "" {
			pending.steps = append(pending.steps, step)
		}
	}
	return pending, nil
}

// checkInPlaceRepository es checkRepository en modo `in_place` (RF-BRA-08, RF-BRA-09): las
// ramas del plan se crean igual (la del cambio desde la base, las de rol desde ella), pero
// solo la de seguimiento, la primera, se despliega, y en el propio repositorio, que es su
// checkout principal (limitación documentada, R26: las ramas de rol no se despliegan). Si ya
// es la rama actual del checkout principal, no hay nada que cambiar y el árbol puede estar
// sucio (no-op); si está desplegada en otro worktree, git no admite desplegarla también aquí
// (`branch_checked_out_elsewhere`); si no, hay que cambiar de rama y el árbol debe estar
// limpio: `dirty_worktree` sin efectos (git status --porcelain=v1 -z --untracked-files=normal,
// con los ficheros ignorados como limpios). pending ya lleva el checkout principal.
func (e *Engine) checkInPlaceRepository(ctx context.Context, operation, cwd string, repo branch.RepoPlan, facts changeFacts, pending repositorySteps, base baseReference, deployed map[string]branch.WorktreeEntry) (repositorySteps, *branch.Refusal) {
	change, master := facts.input.Change, facts.input.Master
	switching := false
	for i, planned := range repo.Branches {
		exists, err := e.git.BranchExists(ctx, repo.GitRoot, planned.Name)
		if err != nil {
			return repositorySteps{}, gitRefusal(operation, cwd, "comprobar si existe la rama "+planned.Name, err)
		}
		step := ensureStep{branch: planned.Name}
		if !exists {
			if refusal := e.startPoint(ctx, operation, cwd, repo, planned, base, &step); refusal != nil {
				return repositorySteps{}, refusal
			}
		}
		if i == 0 {
			entry, isDeployed := deployed[planned.Name]
			switch {
			case !isDeployed:
				step.switchTo = true
				switching = true
			case !e.samePlace(entry.Path, pending.mainCheckout):
				return repositorySteps{}, branch.BranchCheckedOutElsewhere(operation, change, master, repo, planned.Name, entry.Path, pending.mainCheckout, false)
			}
		}
		if step.createFrom != "" || step.switchTo {
			pending.steps = append(pending.steps, step)
		}
	}
	if !switching {
		return pending, nil
	}
	dirty, err := e.git.DirtyPaths(ctx, pending.mainCheckout)
	if err != nil {
		return repositorySteps{}, gitRefusal(operation, cwd, "leer el estado del repositorio "+pending.mainCheckout, err)
	}
	if len(dirty) > 0 {
		return repositorySteps{}, branch.DirtyWorktree(operation, change, cwd, facts.input.Lane, repo, pending.mainCheckout, dirty, facts.record != nil)
	}
	return pending, nil
}

// apply es la fase 4 de D-05: ejecuta solo lo que falta, repositorio a repositorio y rama
// a rama, en el orden del plan (la rama de seguimiento antes que las de rol). Un fallo de
// git para la aplicación con `git_failed`; lo ya creado se conserva y repetir `ensure`
// completa el resto.
func (e *Engine) apply(ctx context.Context, operation, cwd string, pending []repositorySteps) *branch.Refusal {
	for _, repo := range pending {
		for _, step := range repo.steps {
			if step.createFrom != "" {
				create := e.writer.CreateBranch
				if step.adopt {
					create = e.writer.CreateTrackingBranch
				}
				if err := create(ctx, repo.mainCheckout, step.branch, step.createFrom); err != nil {
					return branch.GitFailed(operation, cwd, fmt.Sprintf("crear la rama %s en %s", step.branch, repo.name), err)
				}
			}
			if step.worktree != "" {
				if err := e.writer.AddWorktree(ctx, repo.mainCheckout, step.worktree, step.branch); err != nil {
					return branch.GitFailed(operation, cwd, fmt.Sprintf("crear el worktree %s de la rama %s", step.worktree, step.branch), err)
				}
			}
			if step.switchTo {
				if err := e.writer.Switch(ctx, repo.mainCheckout, step.branch); err != nil {
					return branch.GitFailed(operation, cwd, fmt.Sprintf("cambiar el repositorio %s a la rama %s", repo.name, step.branch), err)
				}
			}
		}
	}
	return nil
}

// samePlace dice si dos rutas son el mismo lugar: el mismo directorio existente (por
// identidad, que cubre los nombres cortos 8.3 y los enlaces) o, si alguno no existe, la
// misma ruta limpia, sin distinguir mayúsculas en Windows (regla 10 de tasks.md).
func (e *Engine) samePlace(a, b string) bool {
	if pathidentity.SameDirectory(a, b) {
		return true
	}
	a, b = filepath.Clean(a), filepath.Clean(b)
	if e.goos == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// worktreeAt devuelve el worktree de la lista que está en path, o nil.
func worktreeAt(listed []branch.WorktreeEntry, path string, same func(a, b string) bool) *branch.WorktreeEntry {
	for i := range listed {
		if same(listed[i].Path, path) {
			return &listed[i]
		}
	}
	return nil
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// occupied explica por qué una ruta no está libre para un worktree nuevo, o devuelve la
// cadena vacía: no existe o es un directorio vacío, que git admite.
func occupied(path string) string {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return ""
	case err != nil:
		return fmt.Sprintf("no es accesible (%v)", err)
	case !info.IsDir():
		return "ya existe y no es un directorio"
	}
	entries, err := os.ReadDir(path)
	switch {
	case err != nil:
		return fmt.Sprintf("no se puede leer (%v)", err)
	case len(entries) > 0:
		return "ya existe y es un directorio con contenido que no es un worktree"
	}
	return ""
}

// startPoint fija de dónde sale una rama del plan que aún no existe en local (DD-13,
// RF-BRA-27). Si `refs/remotes/origin/<rama>` ya está traída a local, la rama (de cambio, de
// rol o de archivado) la adopta con seguimiento; si no, la regla de siempre: la del cambio y la
// de archivado salen de la base, y las de rol, de la de seguimiento, que el plan crea antes (va
// la primera de la lista). Solo lee referencias locales: nunca hay red.
func (e *Engine) startPoint(ctx context.Context, operation, cwd string, repo branch.RepoPlan, planned branch.BranchPlan, base baseReference, step *ensureStep) *branch.Refusal {
	remote := "refs/remotes/" + originRemote + "/" + planned.Name
	remoteSHA, published, err := e.git.ResolveCommit(ctx, repo.GitRoot, remote)
	if err != nil {
		return gitRefusal(operation, cwd, "resolver la rama publicada "+originRemote+"/"+planned.Name, err)
	}
	if published && base.sha != "" {
		// H-80: solo se adopta una rama que comparte historia con la base, la misma regla que
		// `branch scope`: un punto de bifurcación en la línea de primeros padres de la base. Una
		// rama que se quedó atrás porque la base avanzó se adopta; una historia sin relación o un
		// clon superficial, no.
		_, determined, err := e.firstParentFork(ctx, repo.GitRoot, base.sha, remoteSHA)
		if err != nil {
			return gitRefusal(operation, cwd, "comparar "+originRemote+"/"+planned.Name+" con la base "+base.ref, err)
		}
		if !determined {
			return branch.BranchNotFromBase(operation, cwd, repo, planned.Name, base.ref)
		}
	}
	switch {
	case published:
		step.createFrom, step.adopt = remote, true
		step.createdFrom, step.createdRef = branch.CreatedFromRemote, remote
	case planned.Kind == branch.KindRole:
		step.createFrom = "refs/heads/" + planned.From
		step.createdFrom, step.createdRef = branch.CreatedFromChangeBranch, step.createFrom
	default:
		step.createFrom = base.sha
		step.createdFrom, step.createdRef = branch.CreatedFromBase, base.ref
	}
	return nil
}

// reportCreated anota en el resultado de `ensure` el origen de las ramas que creó esa
// ejecución (CreatedFrom y CreatedFromRef). El texto de `ensure` deriva de ellos la línea de
// adopción y la de rama creada desde la base (branch.Result.WriteText).
func reportCreated(result *branch.Result, pending []repositorySteps) {
	for _, repo := range pending {
		for i := range result.Repositories {
			described := &result.Repositories[i]
			if described.GitRoot != repo.gitRoot {
				continue
			}
			for _, step := range repo.steps {
				if step.createFrom == "" {
					continue
				}
				for j := range described.Branches {
					created := &described.Branches[j]
					if created.Name != step.branch {
						continue
					}
					created.CreatedFrom, created.CreatedFromRef = step.createdFrom, step.createdRef
				}
			}
		}
	}
}
