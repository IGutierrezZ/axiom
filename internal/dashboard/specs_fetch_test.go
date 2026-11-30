package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/branch/engine"
)

// specsRepoWithRemote crea un repositorio con un remoto `origin` (ruta ficticia: las pruebas
// sustituyen el fetch, salvo la que usa un remoto bare real).
func specsRepoWithRemote(t *testing.T) (root, common string) {
	t.Helper()
	root = t.TempDir()
	initGitFixture(t, root)
	cmd := exec.Command("git", "remote", "add", "origin", filepath.Join(root, "no-existe.git"))
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git remote add: %v\n%s", err, out)
	}
	return root, filepath.Join(root, ".git")
}

// stubSpecsFetch sustituye el fetch y cuenta las llamadas. No se combina con t.Parallel.
func stubSpecsFetch(t *testing.T, fn func(ctx context.Context, dir string) error) *int32 {
	t.Helper()
	var calls int32
	previous := specsGitFetch
	specsGitFetch = func(ctx context.Context, dir string) error {
		atomic.AddInt32(&calls, 1)
		return fn(ctx, dir)
	}
	t.Cleanup(func() { specsGitFetch = previous })
	return &calls
}

func postFetch(t *testing.T, router http.Handler, body string) SpecsSyncStatusDTO {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/specs/fetch", strings.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST specs/fetch = %d: %s", rr.Code, rr.Body.String())
	}
	var dto SpecsSyncStatusDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &dto); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	return dto
}

func TestSpecsSyncStatusGETNeverFetches(t *testing.T) {
	root, _ := specsRepoWithRemote(t)
	calls := stubSpecsFetch(t, func(context.Context, string) error { return nil })

	svc := NewService(root)
	status, err := svc.GetSpecsSyncStatus(context.Background())
	if err != nil {
		t.Fatalf("GetSpecsSyncStatus: %v", err)
	}
	if atomic.LoadInt32(calls) != 0 {
		t.Fatalf("el GET ejecutó git fetch %d veces", *calls)
	}
	if status.LastFetch != "" {
		t.Errorf("sin fetch previo last_fetch debe ir vacío, obtenido %q", status.LastFetch)
	}
}

func TestSpecsFetchRespectsIntervalAndForce(t *testing.T) {
	root, common := specsRepoWithRemote(t)
	calls := stubSpecsFetch(t, func(context.Context, string) error { return nil })
	router := NewServer(NewService(root)).Router()

	first := postFetch(t, router, `{}`)
	if !first.Fetched || atomic.LoadInt32(calls) != 1 || first.LastFetch == "" {
		t.Fatalf("el primer POST debe hacer fetch y fijar last_fetch: %+v, llamadas=%d", first, *calls)
	}
	if _, ok := engine.ReadAutofetchStamp(common, time.Now()); !ok {
		t.Fatalf("tras un fetch correcto debe existir el sello compartido")
	}

	second := postFetch(t, router, `{}`)
	if second.Fetched || atomic.LoadInt32(calls) != 1 {
		t.Fatalf("dentro de 5 minutos no se repite el fetch: %+v, llamadas=%d", second, *calls)
	}

	forced := postFetch(t, router, `{"force": true}`)
	if !forced.Fetched || atomic.LoadInt32(calls) != 2 {
		t.Fatalf("force debe saltarse el intervalo: %+v, llamadas=%d", forced, *calls)
	}

	// Un sello de hace más de 5 minutos vuelve a permitir el fetch sin force.
	if err := engine.WriteAutofetchStamp(common, time.Now().Add(-6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	postFetch(t, router, ``)
	if atomic.LoadInt32(calls) != 3 {
		t.Fatalf("con el sello caducado debe hacer fetch, llamadas=%d", *calls)
	}
}

func TestSpecsFetchFailureIsReportedNotBlocking(t *testing.T) {
	root, common := specsRepoWithRemote(t)
	stubSpecsFetch(t, func(context.Context, string) error { return context.DeadlineExceeded })
	router := NewServer(NewService(root)).Router()

	dto := postFetch(t, router, `{"force": true}`)
	if dto.FetchError == "" || dto.Fetched {
		t.Fatalf("un fetch fallido debe informar fetch_error: %+v", dto)
	}
	if _, ok := engine.ReadAutofetchStamp(common, time.Now()); ok {
		t.Errorf("un fetch fallido no debe escribir el sello")
	}
}

func TestSpecsFetchConcurrentRequestsShareOneFetch(t *testing.T) {
	root, _ := specsRepoWithRemote(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	calls := stubSpecsFetch(t, func(context.Context, string) error {
		started <- struct{}{}
		<-release
		return nil
	})
	svc := NewService(root)

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.FetchSpecsRemote(context.Background(), true); err != nil {
				t.Errorf("FetchSpecsRemote: %v", err)
			}
		}()
	}
	<-started
	time.Sleep(100 * time.Millisecond) // deja que el resto se una al fetch en vuelo
	close(release)
	wg.Wait()
	if got := atomic.LoadInt32(calls); got != 1 {
		t.Fatalf("las peticiones simultáneas deben compartir un fetch, hubo %d", got)
	}
}

func TestSpecsFetchEnvIsNonInteractive(t *testing.T) {
	env := strings.Join(nonInteractiveGitEnv(), "\n")
	for _, want := range []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"} {
		if !strings.Contains(env, want) {
			t.Errorf("el entorno del fetch no contiene %s", want)
		}
	}
}

func TestSpecsFetchRejectsGET(t *testing.T) {
	root, _ := specsRepoWithRemote(t)
	router := NewServer(NewService(root)).Router()
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/workspace/specs/fetch", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET specs/fetch = %d, se esperaba 405", rr.Code)
	}
}
