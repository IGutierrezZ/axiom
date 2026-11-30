package dashboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v3/internal/gitcommon"
)

// Comprobación del remoto del repositorio de specs. El GET de sync-status no toca la red; el
// fetch lo dispara el panel al cargarse o al volver a primer plano (POST /api/workspace/specs/fetch)
// y comparte el sello del autofetch del CLI, de modo que pestañas, PWA y órdenes suman un único
// fetch cada 5 minutos.

// specsFetchTimeout acota el fetch por debajo del WriteTimeout del servidor (15 s).
var specsFetchTimeout = 10 * time.Second

// specsGitFetch es la costura que ejecuta el fetch; las pruebas la sustituyen.
var specsGitFetch = runSpecsGitFetch

// nonInteractiveGitEnv evita que git o el gestor de credenciales abran un diálogo de contraseña.
func nonInteractiveGitEnv() []string {
	return append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never")
}

func runSpecsGitFetch(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "git", "fetch", "--quiet")
	cmd.Dir = dir
	cmd.Env = nonInteractiveGitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("tiempo agotado: %w", ctx.Err())
		}
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// specsCommonDir devuelve el git common dir del repositorio de specs.
func specsCommonDir(specsDir string) (string, bool) {
	gitRoot, ok := gitcommon.GitRootFromFiles(specsDir)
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
func lastRemoteFetch(specsDir string) (time.Time, bool) {
	common, ok := specsCommonDir(specsDir)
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

// specsFlight es un fetch en vuelo compartido por todas las peticiones del mismo repositorio.
type specsFlight struct {
	done chan struct{}
	ran  bool
	err  error
}

var (
	specsFlightsMu sync.Mutex
	specsFlights   = map[string]*specsFlight{}
)

// FetchSpecsRemote trae el remoto del repositorio de specs si el último fetch es anterior al
// intervalo del autofetch (5 min) o si force es cierto, y devuelve el estado actualizado. Las
// peticiones simultáneas comparten un solo fetch. Un fallo del fetch no es un error: se informa
// en FetchError.
func (s *Service) FetchSpecsRemote(ctx context.Context, force bool) (*SpecsSyncStatusDTO, error) {
	_, specsDir := s.specsRepoDir()
	ran, fetchErr := fetchSpecsShared(ctx, specsDir, force)
	status, err := s.GetSpecsSyncStatus(ctx)
	if err != nil {
		return nil, err
	}
	status.Fetched = ran && fetchErr == nil
	if fetchErr != nil {
		status.FetchError = "No se pudo comprobar el remoto: " + fetchErr.Error()
		status.SyncWarning = "No se pudo contactar con el repositorio remoto (posible modo offline, sin red o sin credenciales)."
	}
	return status, nil
}

func fetchSpecsShared(ctx context.Context, specsDir string, force bool) (ran bool, err error) {
	common, ok := specsCommonDir(specsDir)
	if !ok {
		return false, nil
	}
	specsFlightsMu.Lock()
	if flight, busy := specsFlights[common]; busy {
		specsFlightsMu.Unlock()
		select {
		case <-flight.done:
			return flight.ran, flight.err
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
	flight := &specsFlight{done: make(chan struct{})}
	specsFlights[common] = flight
	specsFlightsMu.Unlock()

	defer func() {
		specsFlightsMu.Lock()
		delete(specsFlights, common)
		specsFlightsMu.Unlock()
		close(flight.done)
	}()

	flight.ran, flight.err = doSpecsFetch(specsDir, common, force)
	return flight.ran, flight.err
}

// doSpecsFetch hace el fetch con su propio contexto: aunque se cierre la petición que lo lanzó,
// las que lo comparten reciben el resultado.
func doSpecsFetch(specsDir, common string, force bool) (bool, error) {
	if !force {
		if last, ok := engine.ReadAutofetchStamp(common, time.Now()); ok && time.Since(last) < engine.AutofetchInterval() {
			return false, nil
		}
	}
	remote := exec.Command("git", "remote")
	remote.Dir = specsDir
	out, err := remote.Output()
	if err != nil {
		return false, errors.New("no se pudo consultar los remotos del repositorio")
	}
	if len(strings.Fields(string(out))) == 0 {
		return false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), specsFetchTimeout)
	defer cancel()
	if err := specsGitFetch(ctx, specsDir); err != nil {
		return true, err
	}
	_ = engine.WriteAutofetchStamp(common, time.Now())
	return true, nil
}
