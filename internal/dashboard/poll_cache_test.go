package dashboard

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// sharedCalls dice cuántas llamadas esperan la ejecución en curso de key.
func (f *flight[T]) sharedCalls(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	if call, ok := f.calls[key]; ok {
		return call.shared
	}
	return -1
}

// waitFor espera hasta que cond se cumpla o falla la prueba.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("no se cumplió a tiempo: %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

// F1-2: N peticiones simultáneas de la misma clave ejecutan el trabajo una sola vez y todas reciben su
// resultado; otra clave no se agrupa con ella y, terminada la ejecución, la siguiente vuelve a ejecutar.
func TestFlightRunsTheWorkOnceForSimultaneousCalls(t *testing.T) {
	t.Parallel()
	const callers = 8
	var f flight[int]
	var runs atomic.Int32
	release := make(chan struct{})
	work := func() (int, error) {
		runs.Add(1)
		<-release
		return 42, nil
	}

	results := make([]int, callers)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { defer wg.Done(); results[0], _ = f.do("proyecto", work) }()
	waitFor(t, "la primera llamada empieza el trabajo", func() bool { return runs.Load() == 1 })
	for i := 1; i < callers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); results[i], _ = f.do("proyecto", work) }()
	}
	waitFor(t, "las demás llamadas se unen a la ejecución", func() bool { return f.sharedCalls("proyecto") == callers-1 })

	if value, err := f.do("otro", func() (int, error) { return 7, nil }); value != 7 || err != nil {
		t.Errorf("otra clave debía ejecutarse aparte: %d, %v", value, err)
	}
	close(release)
	wg.Wait()

	if got := runs.Load(); got != 1 {
		t.Errorf("el trabajo se ejecutó %d veces, se esperaba 1", got)
	}
	for i, value := range results {
		if value != 42 {
			t.Errorf("la llamada %d recibió %d, se esperaba 42", i, value)
		}
	}
	if _, _ = f.do("proyecto", work); runs.Load() != 2 {
		t.Errorf("terminada la ejecución, la siguiente llamada debía volver a ejecutar el trabajo")
	}
}

// Un pánico del trabajo no deja a quienes esperaban con un resultado vacío que parezca correcto.
func TestFlightReportsAnInterruptedRunToTheWaiters(t *testing.T) {
	t.Parallel()
	var f flight[[]string]
	started := make(chan struct{})
	release := make(chan struct{})
	go func() {
		defer func() { _ = recover() }()
		_, _ = f.do("k", func() ([]string, error) {
			close(started)
			<-release
			panic("fallo")
		})
	}()
	<-started
	var err error
	done := make(chan struct{})
	go func() { _, err = f.do("k", func() ([]string, error) { return nil, nil }); close(done) }()
	waitFor(t, "la segunda llamada se une", func() bool { return f.sharedCalls("k") == 1 })
	close(release)
	<-done
	if !errors.Is(err, errFlightInterrupted) {
		t.Errorf("quien esperaba debía recibir errFlightInterrupted, recibió %v", err)
	}
}

// La evaluación de una carpeta se reutiliza mientras su huella no cambie, y cambiar un fichero (o
// añadir uno) la invalida.
func TestInspectionCacheReusesAFolderUntilAFileChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tasks := filepath.Join(dir, "tasks.md")
	workspacetest.WriteFile(t, tasks, "- [ ] 1.1 a\n")
	var cache inspectionCache
	inspections := 0
	evaluate := func() (IncrementSummaryDTO, bool) {
		inspections++
		return IncrementSummaryDTO{Name: "x", PendingRoles: []string{"fullstack"}}, true
	}
	round := func() IncrementSummaryDTO {
		seen := map[string]bool{}
		summary := cache.summary(dir, "x", "active", seen, evaluate)
		cache.retain(seen)
		return summary
	}

	first := round()
	first.PendingRoles[0] = "modificado"
	if second := round(); inspections != 1 || second.PendingRoles[0] != "fullstack" {
		t.Fatalf("sin cambios debía reutilizarse una copia intacta: %d evaluaciones, %v", inspections, second.PendingRoles)
	}

	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(tasks, later, later); err != nil {
		t.Fatal(err)
	}
	if round(); inspections != 2 {
		t.Errorf("cambiar un fichero debía invalidar la entrada: %d evaluaciones", inspections)
	}
	workspacetest.WriteFile(t, filepath.Join(dir, "design.md"), "# d\n")
	if round(); inspections != 3 {
		t.Errorf("añadir un fichero debía invalidar la entrada: %d evaluaciones", inspections)
	}
	if cache.summary(dir, "x", "archived", map[string]bool{}, evaluate); inspections != 4 {
		t.Errorf("otro tipo no debía reutilizar la entrada: %d evaluaciones", inspections)
	}
	cache.retain(map[string]bool{})
	if len(cache.entries) != 0 {
		t.Errorf("retain debía olvidar las carpetas no consultadas: %v", cache.entries)
	}
}

// De extremo a extremo: el listado refleja el progreso nuevo de un cambio activo en cuanto cambia su
// fichero de tareas, aunque la ronda anterior quedara en la caché.
func TestIncrementsListingSeesAChangedTasksFile(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Embedded(t, ".")
	tasks := filepath.Join(ws.Home, "changes", "x", "tasks.md")
	workspacetest.WriteFile(t, tasks, "- [ ] 1.1 a\n- [ ] 1.2 b\n")
	svc := NewService(ws.Master)

	if item := getListing(t, svc).summary(t, "x", "active"); item.TasksCompleted != 0 || item.TasksTotal != 2 {
		t.Fatalf("progreso inicial erróneo: %+v", item)
	}
	workspacetest.WriteFile(t, tasks, "- [x] 1.1 a\n- [ ] 1.2 b\n- [ ] 1.3 c\n")
	if item := getListing(t, svc).summary(t, "x", "active"); item.TasksCompleted != 1 || item.TasksTotal != 3 {
		t.Errorf("el listado no vio el fichero de tareas cambiado: %+v", item)
	}
}
