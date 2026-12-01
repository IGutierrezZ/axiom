package dashboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/branch/engine"
)

// repoWithFakeRemote crea un repositorio con un remoto `origin` (ruta ficticia: las pruebas
// sustituyen el fetch, salvo la que usa un remoto bare real).
func repoWithFakeRemote(t *testing.T) (root, common string) {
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

// stubRepoFetch sustituye el fetch y cuenta las llamadas. No se combina con t.Parallel.
func stubRepoFetch(t *testing.T, fn func(ctx context.Context, dir string) error) *int32 {
	t.Helper()
	var calls int32
	previous := repoGitFetch
	repoGitFetch = func(ctx context.Context, dir string) error {
		atomic.AddInt32(&calls, 1)
		return fn(ctx, dir)
	}
	t.Cleanup(func() { repoGitFetch = previous })
	return &calls
}

func postFetch(t *testing.T, router http.Handler, body string) ReposSyncStatusDTO {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/workspace/repos/fetch", strings.NewReader(body))
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST repos/fetch = %d: %s", rr.Code, rr.Body.String())
	}
	var dto ReposSyncStatusDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &dto); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	return dto
}

func TestReposFetchRespectsIntervalAndForce(t *testing.T) {
	root, common := repoWithFakeRemote(t)
	calls := stubRepoFetch(t, func(context.Context, string) error { return nil })
	router := NewServer(NewService(root)).Router()

	first := postFetch(t, router, `{}`)
	if !first.Fetched || atomic.LoadInt32(calls) != 1 || first.Repos[0].LastFetch == "" {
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

func TestReposFetchFailureIsReportedNotBlocking(t *testing.T) {
	root, common := repoWithFakeRemote(t)
	stubRepoFetch(t, func(context.Context, string) error { return context.DeadlineExceeded })
	router := NewServer(NewService(root)).Router()

	dto := postFetch(t, router, `{"force": true}`)
	if dto.Repos[0].FetchError == "" || dto.Fetched {
		t.Fatalf("un fetch fallido debe informar fetch_error: %+v", dto)
	}
	if _, ok := engine.ReadAutofetchStamp(common, time.Now()); ok {
		t.Errorf("un fetch fallido no debe escribir el sello")
	}
}

func TestReposFetchConcurrentRequestsShareOneFetch(t *testing.T) {
	root, _ := repoWithFakeRemote(t)
	release := make(chan struct{})
	started := make(chan struct{}, 8)
	calls := stubRepoFetch(t, func(context.Context, string) error {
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
			svc.FetchRepos(context.Background(), true)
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

func TestReposFetchEnvIsNonInteractive(t *testing.T) {
	env := strings.Join(nonInteractiveGitEnv(), "\n")
	for _, want := range []string{"GIT_TERMINAL_PROMPT=0", "GCM_INTERACTIVE=never"} {
		if !strings.Contains(env, want) {
			t.Errorf("el entorno del fetch no contiene %s", want)
		}
	}
}

func TestReposFetchRejectsGET(t *testing.T) {
	root, _ := repoWithFakeRemote(t)
	router := NewServer(NewService(root)).Router()
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/workspace/repos/fetch", nil))
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET repos/fetch = %d, se esperaba 405", rr.Code)
	}
}

func TestReposSyncStatusGETNeverFetches(t *testing.T) {
	root, _ := repoWithFakeRemote(t)
	calls := stubRepoFetch(t, func(context.Context, string) error { return nil })

	status := NewService(root).GetReposSyncStatus(context.Background())
	if atomic.LoadInt32(calls) != 0 {
		t.Fatalf("el GET ejecutó git fetch %d veces", *calls)
	}
	if len(status.Repos) != 1 || status.Repos[0].LastFetch != "" {
		t.Errorf("sin fetch previo last_fetch debe ir vacío: %+v", status.Repos)
	}
}

// --- Fixtures con un remoto bare real ---

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-c", "user.name=axiom-test", "-c", "user.email=axiom-test@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s en %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commitFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "add", name)
	gitIn(t, dir, "commit", "-q", "-m", "cambio "+name)
}

// remoteWithClone devuelve un remoto bare y una copia (la raíz del proyecto) con rama main y upstream.
func remoteWithClone(t *testing.T) (remote, clone string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible en el PATH")
	}
	base := t.TempDir()
	remote = filepath.Join(base, "remoto.git")
	gitIn(t, base, "init", "-q", "--bare", "-b", "main", remote)
	seed := filepath.Join(base, "semilla")
	gitIn(t, base, "clone", "-q", remote, seed)
	gitIn(t, seed, "checkout", "-q", "-B", "main")
	commitFile(t, seed, "a.txt", "a")
	gitIn(t, seed, "push", "-q", "-u", "origin", "main")
	clone = filepath.Join(base, "proyecto")
	gitIn(t, base, "clone", "-q", remote, clone)
	return remote, clone
}

// pushFromElsewhere añade un commit al remoto desde otra copia.
func pushFromElsewhere(t *testing.T, remote string) {
	t.Helper()
	other := filepath.Join(t.TempDir(), "otra")
	gitIn(t, filepath.Dir(other), "clone", "-q", remote, other)
	commitFile(t, other, "remoto.txt", "remoto")
	gitIn(t, other, "push", "-q", "origin", "main")
}

func postPull(t *testing.T, router http.Handler, id string) (int, RepoPullResultDTO) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"id": id})
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/workspace/repos/pull", strings.NewReader(string(body))))
	var dto RepoPullResultDTO
	_ = json.Unmarshal(rr.Body.Bytes(), &dto)
	return rr.Code, dto
}

func TestReposPullFastForwardsWhenBehindAndClean(t *testing.T) {
	remote, clone := remoteWithClone(t)
	pushFromElsewhere(t, remote)
	router := NewServer(NewService(clone)).Router()

	status := postFetch(t, router, `{"force": true}`)
	repo := status.Repos[0]
	if repo.Behind != 1 || !repo.CanPull || repo.BlockedReason != "" {
		t.Fatalf("detrás y limpio debe permitir pull: %+v", repo)
	}
	code, res := postPull(t, router, repo.ID)
	if code != http.StatusOK || !res.Success || res.Repo == nil || res.Repo.Behind != 0 || res.Repo.CanPull {
		t.Fatalf("pull = %d %+v", code, res)
	}
	if _, err := os.Stat(filepath.Join(clone, "remoto.txt")); err != nil {
		t.Errorf("el pull debe traer el fichero del remoto: %v", err)
	}
}

func TestReposPullBlockedWhenDirty(t *testing.T) {
	remote, clone := remoteWithClone(t)
	pushFromElsewhere(t, remote)
	if err := os.WriteFile(filepath.Join(clone, "a.txt"), []byte("local"), 0o644); err != nil {
		t.Fatal(err)
	}
	router := NewServer(NewService(clone)).Router()

	repo := postFetch(t, router, `{"force": true}`).Repos[0]
	if repo.CanPull || !repo.Dirty || repo.BlockedReason == "" {
		t.Fatalf("con cambios locales no se puede hacer pull y debe explicarse: %+v", repo)
	}
	code, res := postPull(t, router, repo.ID)
	if code != http.StatusConflict || res.Success {
		t.Fatalf("el servidor debe rechazar el pull de un repositorio sucio: %d %+v", code, res)
	}
	if _, err := os.Stat(filepath.Join(clone, "remoto.txt")); err == nil {
		t.Errorf("no debe haberse hecho pull")
	}
}

func TestReposPullBlockedWhenDiverged(t *testing.T) {
	remote, clone := remoteWithClone(t)
	pushFromElsewhere(t, remote)
	commitFile(t, clone, "local.txt", "local")
	router := NewServer(NewService(clone)).Router()

	repo := postFetch(t, router, `{"force": true}`).Repos[0]
	if !repo.Diverged || repo.CanPull || repo.Ahead != 1 || repo.Behind != 1 || repo.BlockedReason == "" {
		t.Fatalf("divergido debe bloquear el pull: %+v", repo)
	}
	if code, _ := postPull(t, router, repo.ID); code != http.StatusConflict {
		t.Fatalf("pull de un repositorio divergido = %d, se esperaba 409", code)
	}
}

func TestReposNoUpstreamIsNotUpToDate(t *testing.T) {
	_, clone := remoteWithClone(t)
	gitIn(t, clone, "checkout", "-q", "-b", "sin-upstream")
	router := NewServer(NewService(clone)).Router()

	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/workspace/repos/sync-status", nil))
	var status ReposSyncStatusDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	repo := status.Repos[0]
	if repo.HasUpstream || repo.CanPull || repo.BlockedReason == "" {
		t.Fatalf("sin upstream no debe parecer al día: %+v", repo)
	}
	if code, _ := postPull(t, router, repo.ID); code != http.StatusConflict {
		t.Fatalf("pull sin upstream = %d, se esperaba 409", code)
	}
}

func TestReposPullUnknownIDIsRejected(t *testing.T) {
	_, clone := remoteWithClone(t)
	router := NewServer(NewService(clone)).Router()
	for _, id := range []string{"", "role:nadie:0", clone, "../x"} {
		if code, _ := postPull(t, router, id); code != http.StatusNotFound {
			t.Errorf("pull con id %q = %d, se esperaba 404", id, code)
		}
	}
}

func TestReposListsSpecsAndRoleRepositoriesWithoutDuplicates(t *testing.T) {
	_, clone := remoteWithClone(t)
	roleRepo := filepath.Join(filepath.Dir(clone), "api")
	gitIn(t, filepath.Dir(clone), "init", "-q", "-b", "main", roleRepo)
	yaml := "workspace:\n  name: demo\n  topology: monorepo-embedded\nroles:\n  core:\n    name: core\n    repositories:\n      - path: .\n" +
		"  api:\n    name: api\n    repositories:\n      - path: " + filepath.ToSlash(roleRepo) + "\n"
	if err := os.WriteFile(filepath.Join(clone, "axiom.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	status := NewService(clone).GetReposSyncStatus(context.Background())
	var ids []string
	for _, r := range status.Repos {
		ids = append(ids, r.ID)
	}
	if strings.Join(ids, ",") != "specs,role:api:0" {
		t.Fatalf("ids = %v: el rol que apunta a la carpeta del proyecto no debe duplicar el repositorio de specs", ids)
	}
	if status.Repos[1].Label != "api" || status.Repos[1].Remote != "" || status.Repos[1].BlockedReason == "" {
		t.Errorf("repositorio de rol sin remoto: %+v", status.Repos[1])
	}
}

func TestReposPullAndFetchAnswerBusyWhileAnotherOperationHoldsTheRepo(t *testing.T) {
	remote, clone := remoteWithClone(t)
	pushFromElsewhere(t, remote)
	router := NewServer(NewService(clone)).Router()
	repo := postFetch(t, router, `{"force": true}`).Repos[0]
	if !repo.CanPull {
		t.Fatalf("el repositorio debía admitir pull: %+v", repo)
	}

	common, ok := repoCommonDir(clone)
	if !ok {
		t.Fatal("sin git common dir")
	}
	lock := repoLock(common)
	lock.Lock()
	released := false
	release := func() {
		if !released {
			released = true
			lock.Unlock()
		}
	}
	defer release()

	code, res := postPull(t, router, repo.ID)
	if code != http.StatusConflict || res.Success || !strings.Contains(res.Message, "ocupado") {
		t.Fatalf("con el repositorio ocupado el pull debe dar 409 «ocupado»: %d %+v", code, res)
	}
	if _, err := os.Stat(filepath.Join(clone, "remoto.txt")); err == nil {
		t.Errorf("no debe haberse hecho pull con el repositorio ocupado")
	}
	busy := postFetch(t, router, `{"force": true}`).Repos[0]
	if !strings.Contains(busy.FetchError, "ocupado") {
		t.Errorf("el fetch con el repositorio ocupado debe informar fetch_error «ocupado»: %+v", busy)
	}

	release()
	if code, _ := postPull(t, router, repo.ID); code != http.StatusOK {
		t.Fatalf("liberado el repositorio el pull debe funcionar, obtenido %d", code)
	}
}

func TestReposUnreadableWorkingTreeIsNotPullable(t *testing.T) {
	remote, clone := remoteWithClone(t)
	pushFromElsewhere(t, remote)
	router := NewServer(NewService(clone)).Router()
	postFetch(t, router, `{"force": true}`)
	// Un índice corrupto hace fallar `git status` sin afectar a rev-list ni a la rama.
	if err := os.WriteFile(filepath.Join(clone, ".git", "index"), []byte("corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	repo := NewService(clone).GetReposSyncStatus(context.Background()).Repos[0]
	if repo.Behind != 1 || repo.CanPull || repo.BlockedReason == "" {
		t.Fatalf("si no se puede leer el estado no debe ofrecerse el pull: %+v", repo)
	}
	if code, _ := postPull(t, router, repo.ID); code != http.StatusConflict {
		t.Fatalf("pull con el estado ilegible = %d, se esperaba 409", code)
	}
}
