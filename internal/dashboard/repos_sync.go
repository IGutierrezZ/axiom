package dashboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Sincronización de los repositorios del proyecto (specs y repositorios de cada rol). El GET de
// estado no toca la red; el fetch lo dispara el panel al cargarse o al volver a primer plano
// (POST /api/workspace/repos/fetch) y comparte el sello del autofetch del CLI, de modo que
// pestañas, PWA y órdenes suman un único fetch cada 5 minutos por repositorio. El pull solo se
// ofrece, y solo se ejecuta, cuando es un avance rápido limpio.

const (
	// repoFetchTimeout acota el fetch de cada repositorio.
	repoFetchTimeout = 8 * time.Second
	// reposFetchBudget acota el fetch de todos los repositorios por debajo del WriteTimeout del
	// servidor (15 s).
	reposFetchBudget = 9 * time.Second
	// repoRequestBudget acota toda una petición (cerrojo, consultas, fetch o pull y refresco de estado)
	// con margen bajo el WriteTimeout del servidor (15 s).
	repoRequestBudget = 13 * time.Second
	// repoPullReserve es lo que se reserva, tras el pull, para refrescar el estado.
	repoPullReserve = 2 * time.Second
	// gitWaitDelay es lo que se espera a que se cierren las tuberías tras matar a git por tiempo:
	// sus hijos (git-remote-https, ssh) pueden mantenerlas abiertas y bloquear Wait.
	gitWaitDelay = 2 * time.Second
	// repoGitReadTimeout acota cada consulta de solo lectura a git.
	repoGitReadTimeout = 5 * time.Second
	// repoParallelism limita los repositorios que se trabajan a la vez.
	repoParallelism = 4
)

var (
	// ErrRepoNotFound indica que el identificador no corresponde a ningún repositorio del proyecto.
	ErrRepoNotFound = errors.New("repositorio no encontrado")
	// ErrRepoNotPullable indica que el repositorio no admite un pull seguro; el mensaje dice por qué.
	ErrRepoNotPullable = errors.New("el repositorio no se puede actualizar")
	// ErrRepoBusy indica que otra operación (fetch o pull) tiene el repositorio.
	ErrRepoBusy = errors.New("ocupado: hay otra operación en curso en este repositorio")
)

// repoGitFetch es la costura que ejecuta el fetch; las pruebas la sustituyen.
var repoGitFetch = runRepoGitFetch

// nonInteractiveGitEnv evita que git o el gestor de credenciales abran un diálogo de contraseña.
func nonInteractiveGitEnv() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never")
}

// gitCmd prepara una orden de git sin interacción y con espera acotada tras cancelarla.
func gitCmd(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = nonInteractiveGitEnv()
	cmd.WaitDelay = gitWaitDelay
	return cmd
}

func runRepoGitFetch(ctx context.Context, dir string) error {
	cmd := gitCmd(ctx, dir, "fetch", "--quiet")
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("tiempo agotado: %w", ctx.Err())
		}
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// repoCommonDir devuelve el git common dir del repositorio que contiene dir.
func repoCommonDir(dir string) (string, bool) {
	gitRoot, ok := gitcommon.GitRootFromFiles(dir)
	if !ok {
		return "", false
	}
	common, err := gitcommon.CommonDirFromFiles(gitRoot)
	if err != nil {
		return "", false
	}
	return common, true
}

// lastRemoteFetch devuelve cuándo se trajo el remoto por última vez: el sello compartido del
// autofetch y, si no existe, la fecha de FETCH_HEAD.
func lastRemoteFetch(dir string) (time.Time, bool) {
	common, ok := repoCommonDir(dir)
	if !ok {
		return time.Time{}, false
	}
	if last, ok := engine.ReadAutofetchStamp(common, time.Now()); ok {
		return last, true
	}
	if info, err := os.Stat(filepath.Join(common, "FETCH_HEAD")); err == nil {
		return info.ModTime(), true
	}
	return time.Time{}, false
}

// repoFlight es un fetch en vuelo compartido por todas las peticiones del mismo repositorio.
type repoFlight struct {
	done chan struct{}
	ran  bool
	err  error
}

var (
	repoFlightsMu sync.Mutex
	repoFlights   = map[string]*repoFlight{}

	repoLocksMu sync.Mutex
	repoLocks   = map[string]*sync.Mutex{}
)

// repoLock devuelve el cerrojo del repositorio: el fetch y el pull no se solapan.
func repoLock(common string) *sync.Mutex {
	repoLocksMu.Lock()
	defer repoLocksMu.Unlock()
	lock, ok := repoLocks[common]
	if !ok {
		lock = &sync.Mutex{}
		repoLocks[common] = lock
	}
	return lock
}

// fetchRepoShared trae el remoto de dir si el último fetch es anterior al intervalo del autofetch
// o si force es cierto. Las peticiones simultáneas al mismo repositorio comparten un fetch.
func fetchRepoShared(ctx context.Context, dir string, force bool, deadline time.Time) (ran bool, err error) {
	common, ok := repoCommonDir(dir)
	if !ok {
		return false, nil
	}
	repoFlightsMu.Lock()
	if flight, busy := repoFlights[common]; busy {
		repoFlightsMu.Unlock()
		select {
		case <-flight.done:
			return flight.ran, flight.err
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
	flight := &repoFlight{done: make(chan struct{})}
	repoFlights[common] = flight
	repoFlightsMu.Unlock()

	defer func() {
		repoFlightsMu.Lock()
		delete(repoFlights, common)
		repoFlightsMu.Unlock()
		close(flight.done)
	}()

	flight.ran, flight.err = doRepoFetch(dir, common, force, deadline)
	return flight.ran, flight.err
}

// doRepoFetch hace el fetch con su propio contexto: aunque se cierre la petición que lo lanzó,
// las que lo comparten reciben el resultado.
func doRepoFetch(dir, common string, force bool, deadline time.Time) (bool, error) {
	if !force {
		if last, ok := engine.ReadAutofetchStamp(common, time.Now()); ok && time.Since(last) < engine.AutofetchInterval() {
			return false, nil
		}
	}
	rctx, rcancel := context.WithDeadline(context.Background(), deadline)
	defer rcancel()
	out, err := gitCmd(rctx, dir, "remote").Output()
	if err != nil {
		return false, errors.New("no se pudo consultar los remotos del repositorio")
	}
	if len(strings.Fields(string(out))) == 0 {
		return false, nil
	}
	lock := repoLock(common)
	if !lock.TryLock() {
		return false, ErrRepoBusy
	}
	defer lock.Unlock()
	limit := time.Now().Add(repoFetchTimeout)
	if deadline.Before(limit) {
		limit = deadline
	}
	ctx, cancel := context.WithDeadline(context.Background(), limit)
	defer cancel()
	if err := repoGitFetch(ctx, dir); err != nil {
		return true, err
	}
	_ = engine.WriteAutofetchStamp(common, time.Now())
	return true, nil
}

// projectRepo es un repositorio del proyecto con su identificador, generado por el servidor.
type projectRepo struct {
	id    string
	label string
	kind  string
	dir   string
}

// projectRepos lista los repositorios git distintos del proyecto: el de specs y los de cada rol,
// reducidos por su git common dir (en monorepo-embedded sale uno solo). Las carpetas que no son
// repositorios git se conservan para poder explicarlo en el panel. Los identificadores son
// «specs» y «role:<rol>:<n>», con n el orden de la entrada dentro del rol.
func (s *Service) projectRepos() []projectRepo {
	root := s.getRootPath()
	loc, err := workspace.LocateAt(root)
	if err != nil {
		loc = workspace.Location{Master: root}
	}
	var repos []projectRepo
	seen := map[string]bool{}
	perRole := map[string]int{}
	for _, entry := range workspace.ProjectRepositories(loc) {
		index := perRole[entry.Role]
		if entry.Kind == workspace.RepoKindRole {
			perRole[entry.Role]++
		}
		key := filepath.Clean(entry.Dir)
		if common, ok := repoCommonDir(entry.Dir); ok {
			key = common
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		repo := projectRepo{kind: entry.Kind, dir: entry.Dir, id: "specs", label: "specs"}
		if entry.Kind == workspace.RepoKindRole {
			repo.id = "role:" + entry.Role + ":" + strconv.Itoa(index)
			repo.label = entry.Role
			if base := filepath.Base(entry.Dir); base != "" && base != "." && base != entry.Role {
				repo.label += " · " + base
			}
		}
		repos = append(repos, repo)
	}
	return repos
}

func (s *Service) findRepo(id string) (projectRepo, bool) {
	for _, repo := range s.projectRepos() {
		if repo.id == id {
			return repo, true
		}
	}
	return projectRepo{}, false
}

// gitRead ejecuta una consulta de solo lectura de git y devuelve su salida limpia.
func gitRead(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, repoGitReadTimeout)
	defer cancel()
	out, err := gitCmd(ctx, dir, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// repoStatus consulta el estado de un repositorio sin tocar la red. Una rama sin upstream no se
// presenta como «al día»: blocked_reason lo dice.
func repoStatus(ctx context.Context, repo projectRepo) RepoSyncDTO {
	dto := RepoSyncDTO{ID: repo.id, Label: repo.label, Kind: repo.kind, Path: repo.dir}
	if info, err := os.Stat(repo.dir); err != nil || !info.IsDir() {
		dto.BlockedReason = "La carpeta del repositorio no existe"
		return dto
	}
	if _, ok := repoCommonDir(repo.dir); !ok {
		dto.BlockedReason = "La carpeta no es un repositorio git"
		return dto
	}
	dto.IsGitRepo = true
	if last, ok := lastRemoteFetch(repo.dir); ok {
		dto.LastFetch = last.UTC().Format(time.RFC3339)
	}
	if branch, err := gitRead(ctx, repo.dir, "symbolic-ref", "--short", "-q", "HEAD"); err == nil {
		dto.Branch = branch
	} else {
		dto.Detached = true
	}
	status, statusErr := gitRead(ctx, repo.dir, "status", "--porcelain")
	dto.Dirty = statusErr == nil && status != ""
	if remotes, err := gitRead(ctx, repo.dir, "remote"); err == nil {
		if fields := strings.Fields(remotes); len(fields) > 0 {
			dto.Remote = fields[0]
		}
	}
	if upstream, err := gitRead(ctx, repo.dir, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err == nil && upstream != "" {
		dto.HasUpstream = true
		if counts, err := gitRead(ctx, repo.dir, "rev-list", "--left-right", "--count", "HEAD...@{u}"); err == nil {
			if parts := strings.Fields(counts); len(parts) >= 2 {
				dto.Ahead, _ = strconv.Atoi(parts[0])
				dto.Behind, _ = strconv.Atoi(parts[1])
			}
		}
	}
	dto.Diverged = dto.Ahead > 0 && dto.Behind > 0
	dto.CanPull = dto.Behind > 0 && dto.Ahead == 0 && dto.HasUpstream && !dto.Detached && !dto.Dirty && statusErr == nil
	dto.BlockedReason = repoBlockedReason(dto)
	if statusErr != nil && dto.BlockedReason == "" {
		// Sin poder leer el árbol de trabajo no se sabe si hay cambios locales: se bloquea.
		dto.BlockedReason = "No se pudo leer el estado del árbol de trabajo (cambios locales)"
	}
	return dto
}

// repoBlockedReason explica en castellano por qué no se puede comparar o actualizar el
// repositorio; vacío si no hay nada que explicar (al día, solo por delante o con Pull disponible).
func repoBlockedReason(dto RepoSyncDTO) string {
	switch {
	case dto.Detached:
		return "HEAD desacoplado: no hay rama que actualizar"
	case dto.Remote == "":
		return "Sin remoto configurado"
	case !dto.HasUpstream:
		return "La rama no tiene rama remota asociada"
	case dto.Behind > 0 && dto.Diverged:
		return "Ha divergido del remoto: hay commits locales y remotos"
	case dto.Behind > 0 && dto.Dirty:
		return "Hay cambios locales sin confirmar"
	}
	return ""
}

// GetReposSyncStatus devuelve el estado de todos los repositorios del proyecto, sin red.
func (s *Service) GetReposSyncStatus(ctx context.Context) *ReposSyncStatusDTO {
	ctx, cancel := context.WithTimeout(ctx, repoRequestBudget)
	defer cancel()
	return reposStatusOf(ctx, s.projectRepos())
}

func reposStatusOf(ctx context.Context, repos []projectRepo) *ReposSyncStatusDTO {
	result := &ReposSyncStatusDTO{Repos: make([]RepoSyncDTO, len(repos)), LastChecked: time.Now().Format(time.RFC3339)}
	forEachRepo(repos, func(i int, repo projectRepo) { result.Repos[i] = repoStatus(ctx, repo) })
	return result
}

// forEachRepo ejecuta fn para cada repositorio, a lo sumo repoParallelism a la vez.
func forEachRepo(repos []projectRepo, fn func(i int, repo projectRepo)) {
	sem := make(chan struct{}, repoParallelism)
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			fn(i, repo)
		}()
	}
	wg.Wait()
}

// FetchRepos trae el remoto de cada repositorio (en paralelo, con tiempo propio) y devuelve el
// estado actualizado. Un fallo de un repositorio no es un error: viaja en su fetch_error.
func (s *Service) FetchRepos(ctx context.Context, force bool) *ReposSyncStatusDTO {
	ctx, cancel := context.WithTimeout(ctx, repoRequestBudget)
	defer cancel()
	repos := s.projectRepos()
	deadline := time.Now().Add(reposFetchBudget)
	errs := make([]error, len(repos))
	ran := make([]bool, len(repos))
	forEachRepo(repos, func(i int, repo projectRepo) {
		ran[i], errs[i] = fetchRepoShared(ctx, repo.dir, force, deadline)
	})
	result := reposStatusOf(ctx, repos)
	for i := range result.Repos {
		if errs[i] != nil {
			result.Repos[i].FetchError = "No se pudo comprobar el remoto: " + errs[i].Error()
		} else if ran[i] {
			result.Fetched = true
		}
	}
	return result
}

// PullRepo hace git pull --ff-only del repositorio identificado por id. La ruta sale del
// proyecto, nunca del cliente, y la política se vuelve a comprobar con el cerrojo del
// repositorio tomado, justo antes de ejecutar el pull. Todo cuelga de un único plazo que deja
// margen bajo el WriteTimeout del servidor; si otra operación tiene el repositorio, responde
// ocupado en vez de esperar.
func (s *Service) PullRepo(ctx context.Context, id string) (*RepoPullResultDTO, error) {
	repo, ok := s.findRepo(id)
	if !ok {
		return nil, ErrRepoNotFound
	}
	deadline := time.Now().Add(repoRequestBudget)
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	if common, ok := repoCommonDir(repo.dir); ok {
		lock := repoLock(common)
		if !lock.TryLock() {
			return &RepoPullResultDTO{Message: "No se puede actualizar: " + ErrRepoBusy.Error()}, ErrRepoBusy
		}
		defer lock.Unlock()
	}
	before := repoStatus(ctx, repo)
	if !before.CanPull {
		reason := before.BlockedReason
		if reason == "" {
			reason = "no hay cambios entrantes"
		}
		return &RepoPullResultDTO{Message: "No se puede actualizar: " + reason, Repo: &before}, fmt.Errorf("%w: %s", ErrRepoNotPullable, reason)
	}
	pullCtx, cancelPull := context.WithDeadline(ctx, deadline.Add(-repoPullReserve))
	defer cancelPull()
	out, err := gitCmd(pullCtx, repo.dir, "pull", "--ff-only").CombinedOutput()
	output := strings.TrimSpace(string(out))
	// El refresco del estado es best-effort: usa lo que quede del plazo de la petición.
	after := repoStatus(ctx, repo)
	if err != nil {
		msg := fmt.Sprintf("Error actualizando %s: %v", repo.label, err)
		if pullCtx.Err() != nil {
			msg = fmt.Sprintf("Tiempo agotado actualizando %s. Si git quedó a medias, puede haber un index.lock sobrante en el repositorio; bórralo solo si no hay otro git en marcha.", repo.label)
		}
		return &RepoPullResultDTO{Message: msg, Output: output, Repo: &after}, err
	}
	return &RepoPullResultDTO{Success: true, Message: fmt.Sprintf("Repositorio %s actualizado.", repo.label), Output: output, Repo: &after}, nil
}
