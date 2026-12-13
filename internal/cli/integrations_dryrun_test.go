package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-06: `--dry-run` muestra lo que se escribiría en el tracker sin enviarlo ni tocar ficheros locales.

func assertPlannedWrite(t *testing.T, writes []integrations.PlannedWrite, method, operation string) {
	t.Helper()
	for _, w := range writes {
		if w.Method == method && strings.Contains(w.Operation, operation) && len(w.Body) > 0 {
			return
		}
	}
	t.Fatalf("falta la escritura prevista %s «%s» en %+v", method, operation, writes)
}

func TestIntegrationsSummaryPushDryRunShowsThePatchWithoutWriting(t *testing.T) {
	e := newSummaryEnv(t, kickoff.ExecutionContinuous, "")
	before := e.workItemField(t, "System.Description")

	code, got, out, errOut := e.summaryCLI(t, "--change", "x", "--dry-run")

	if code != 0 || got.Status != trackerStatusDryRun || !got.DryRun || got.Wrote {
		t.Fatalf("código %d, salida %s, stderr %q", code, out, errOut)
	}
	assertPlannedWrite(t, got.PlannedWrites, "PATCH", "modificar el work item 100")
	if !strings.Contains(string(got.PlannedWrites[0].Body), "System.Description") {
		t.Errorf("el cuerpo previsto lleva la descripción: %s", got.PlannedWrites[0].Body)
	}
	if e.requests("PATCH") != 0 || e.workItemField(t, "System.Description") != before {
		t.Errorf("el dry-run no escribe: %d PATCH", e.requests("PATCH"))
	}
	if _, err := os.Stat(filepath.Join(e.changeRoot, integrations.TrackerNotesFile)); !os.IsNotExist(err) {
		t.Errorf("el dry-run no anota en el diario local: %v", err)
	}
}

func TestIntegrationsSummaryPushDryRunTextNamesTheWrites(t *testing.T) {
	e := newSummaryEnv(t, kickoff.ExecutionContinuous, "")

	code, out, errOut := runIntegrationsCLI(t, "", "summary", "push", "--change", "x", "--dry-run", "--cwd", e.root)

	if code != 0 || !strings.Contains(out, "dry-run") || !strings.Contains(out, "PATCH") || !strings.Contains(out, "no se ha escrito nada") {
		t.Fatalf("código %d, salida %q, stderr %q", code, out, errOut)
	}
}

func TestIntegrationsTasksCreateDryRunShowsTheTaskWithoutCreatingOrLinking(t *testing.T) {
	e := newTasksEnv(t, kickoff.ExecutionContinuous, tasksDesign)

	code, got, _, errOut := e.tasksCLI(t, "create", "--change", "x", "--dry-run")

	// H-153a: el verbo sale dry_run, como summary push y time record, no done.
	if code != 0 || !got.DryRun || got.Status != trackerStatusDryRun {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if role := roleResult(t, got, "fullstack"); role.Result != tasksResultDryRun || role.Refusal != nil {
		t.Fatalf("resultado del rol: %+v", role)
	}
	assertPlannedWrite(t, got.PlannedWrites, "POST", "crear un work item de tipo Task")
	if e.requests("POST") != countWIQL(e) || len(e.links(t)) != 0 {
		t.Errorf("el dry-run no crea la Task ni el vínculo: %d POST, vínculos %+v", e.requests("POST"), e.links(t))
	}
}

// H-107: con la Task ya creada y sin vínculo local, el plugin la encuentra por su marca sin escribir;
// el dry-run tampoco debe registrar el vínculo en integrations.yaml.
func TestIntegrationsTasksCreateDryRunFindsTheTaskByMarkWithoutLinking(t *testing.T) {
	e := newTasksEnv(t, kickoff.ExecutionContinuous, tasksDesign)
	real := trackerBindTask
	trackerBindTask = func(integrations.Folder, string, integrations.Link, time.Time) (bool, error) {
		return false, errors.New("disco lleno")
	}
	if code, _, _, _ := e.tasksCLI(t, "create", "--change", "x"); code != 1 || e.srv.Created() != 1 {
		t.Fatalf("la Task debe existir sin vínculo: código %d, creadas %d", code, e.srv.Created())
	}
	trackerBindTask = real
	linksFile := filepath.Join(e.changeRoot, integrations.LinksFile)
	before, beforeErr := os.ReadFile(linksFile)

	code, got, _, errOut := e.tasksCLI(t, "create", "--change", "x", "--dry-run")

	wantStatus := trackerStatusNoWrites // H-184: sin escrituras previstas, no_writes.
	if len(got.PlannedWrites) > 0 {
		wantStatus = trackerStatusDryRun
	}
	if code != 0 || !got.DryRun || got.Status != wantStatus || roleResult(t, got, "fullstack").Result != tasksResultFoundByMark {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	after, afterErr := os.ReadFile(linksFile)
	if !bytes.Equal(before, after) || (beforeErr == nil) != (afterErr == nil) || len(e.links(t)) != 0 {
		t.Errorf("el dry-run no registra el vínculo: antes %q (%v), después %q (%v)", before, beforeErr, after, afterErr)
	}
	if e.srv.Created() != 1 {
		t.Errorf("el dry-run no crea otra Task: %d", e.srv.Created())
	}
}

// H-198: en checkpointed, `time record --dry-run` no prevé ninguna escritura (no_writes), da el
// recordatorio y no registra nada.
func TestIntegrationsTimeRecordDryRunRemindsWithoutWritingOrRegistering(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionCheckpointed, "")

	code, got, out, errOut := e.record(t, "--hours", "2", "--dry-run")

	if code != 0 || got.Status != trackerStatusNoWrites || !got.DryRun || len(got.PlannedWrites) != 0 || got.Recorded != nil {
		t.Fatalf("código %d, salida %s, stderr %q", code, out, errOut)
	}
	if got.Reminder == nil || got.Reminder.TaskID != "205" {
		t.Errorf("el dry-run da el recordatorio: %+v", got.Reminder)
	}
	if e.requests("PATCH") != 0 || len(e.entries(t)) != 0 {
		t.Errorf("el dry-run no escribe ni registra: %d PATCH", e.requests("PATCH"))
	}
	if _, ok := e.pending(t); ok {
		t.Errorf("el dry-run no deja intención en %s", integrations.PendingTimeFile)
	}
}

// En continuous, el dry-run prevé solo la transición de cierre (dry_run).
func TestIntegrationsTimeRecordDryRunPlansOnlyTheCloseTransition(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionContinuous, "    task_state_close: Done\n")

	code, got, out, errOut := e.record(t, "--hours", "2", "--dry-run")

	if code != 0 || got.Status != trackerStatusDryRun || !got.DryRun || got.Recorded != nil || got.Transition == nil || got.Transition.State != "Done" {
		t.Fatalf("código %d, salida %s, stderr %q", code, out, errOut)
	}
	assertPlannedWrite(t, got.PlannedWrites, "PATCH", "modificar el work item 205")
	if len(got.PlannedWrites) != 1 || e.requests("PATCH") != 0 || len(e.entries(t)) != 0 {
		t.Errorf("solo la transición prevista, sin escribir ni registrar: %+v, %d PATCH", got.PlannedWrites, e.requests("PATCH"))
	}
	if !strings.Contains(string(got.PlannedWrites[0].Body), "Done") || strings.Contains(string(got.PlannedWrites[0].Body), "CompletedWork") {
		t.Errorf("la escritura prevista es la del estado, no la de horas: %s", got.PlannedWrites[0].Body)
	}
}

func TestIntegrationsTimeRecordDryRunOnlyWithHours(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionContinuous, "")

	code, _, _, errOut := e.record(t, "--close-only", "--dry-run")

	if code != integrationsExitUsage || !strings.Contains(errOut, "--dry-run") {
		t.Fatalf("código %d, stderr %q", code, errOut)
	}
}

// H-82: `emit --dry-run` entrega el evento en ensayo: lista las escrituras previstas, no entrega
// nada al plugin, no encola y no escribe integrations.yaml.
func TestIntegrationsEmitDryRunPlansWithoutDeliveringOrQueueing(t *testing.T) {
	root, changeRoot, fake := integrationsWorkspace(t, fakeBlock)
	sealForGateTest(t, root, "x")
	fake.ReturnLinks(integrations.Link{Kind: "work_item", ID: "42"})

	code, out, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.start", "--role", "fullstack", "--dry-run", "--json")

	var got integrationsEmitJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || !got.DryRun {
		t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
	}
	if len(got.Preview) != 1 || got.Preview[0].Plugin != "fake" || got.Preview[0].Result != integrations.PreviewPlanned ||
		got.Preview[0].Key != "role.start/x/fullstack" {
		t.Fatalf("vista previa = %+v", got.Preview)
	}
	assertPlannedWrite(t, got.PlannedWrites, "POST", "entregar role.start/x/fullstack")
	if len(fake.Delivered()) != 0 || len(got.Delivered)+len(got.Pending)+len(got.Abandoned) != 0 {
		t.Errorf("el dry-run no entrega: %v, salida %+v", fake.DeliveredKeys(), got)
	}
	for _, name := range []string{".integrations-outbox.yaml", integrations.LinksFile} {
		if fileExistsCLI(filepath.Join(changeRoot, name)) {
			t.Errorf("el dry-run no escribe %s", name)
		}
	}

	code, text, _ := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.start", "--role", "fullstack", "--dry-run")
	if code != 0 || !strings.Contains(text, "no se ha escrito nada") || !strings.Contains(text, "fake: planned") {
		t.Fatalf("texto: %d %q", code, text)
	}
}

func TestIntegrationsEmitDryRunFailureExitsOneWithoutQueueing(t *testing.T) {
	root, changeRoot, fake := integrationsWorkspace(t, fakeBlock)
	sealForGateTest(t, root, "x")
	fake.FailAlways(errors.New("tracker caído"))

	code, out, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.start", "--role", "fullstack", "--dry-run", "--json")

	var got integrationsEmitJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 1 || len(got.Preview) != 1 ||
		got.Preview[0].Result != integrations.PreviewFailed || !strings.Contains(got.Preview[0].Error, "tracker caído") {
		t.Fatalf("código %d, salida %s, stderr %q", code, out, errOut)
	}
	if fileExistsCLI(filepath.Join(changeRoot, ".integrations-outbox.yaml")) {
		t.Error("el dry-run no encola la entrega fallida")
	}
}

// countWIQL cuenta los POST de consulta WIQL, que son lecturas.
func countWIQL(e *tasksEnv) int {
	n := 0
	for _, r := range e.srv.Requests() {
		if r.Method == "POST" && strings.Contains(r.Path, "/wiql") {
			n++
		}
	}
	return n
}

// H-108: `sync --dry-run` ensaya el reintento de la cola: lista las escrituras previstas, no entrega
// nada al plugin, no cambia la cola ni cuenta intentos; sale con 1 si el sync real dejaría algo.
func TestIntegrationsSyncDryRunPlansTheRetryWithoutTouchingTheQueue(t *testing.T) {
	root, changeRoot, fake := integrationsWorkspace(t, fakeBlock)
	captureIntegrationWarnings(t)
	fake.FailAlways(errors.New("tracker caído"))
	dispatchIntegrationEvent(locateIntegrations(t, root), changeRoot, "gate.spec.approved", func() integrations.Event { return specEventFor("x") })
	fake.Recover()
	queue := filepath.Join(changeRoot, ".integrations-outbox.yaml")
	before, err := os.ReadFile(queue)
	if err != nil {
		t.Fatalf("la entrega fallida queda en la cola: %v", err)
	}

	code, out, errOut := runIntegrationsCLI(t, "", "sync", "--cwd", root, "--dry-run", "--json")

	var got integrationsSyncJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || !got.DryRun || got.Remaining || len(got.Changes) != 1 {
		t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
	}
	change := got.Changes[0]
	if len(change.Preview) != 1 || change.Preview[0].Key != "gate.spec.approved/x/dabc" || change.Preview[0].Result != integrations.PreviewPlanned ||
		len(change.Delivered) != 0 {
		t.Fatalf("ensayo = %+v", change)
	}
	assertPlannedWrite(t, change.PlannedWrites, "POST", "entregar gate.spec.approved/x/dabc")
	if after, err := os.ReadFile(queue); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("el dry-run no cambia la cola: %v\nantes:\n%s\ndespués:\n%s", err, before, after)
	}
	if len(fake.Delivered()) != 0 || fileExistsCLI(filepath.Join(changeRoot, integrations.LinksFile)) {
		t.Errorf("el dry-run no entrega ni vincula: %v", fake.DeliveredKeys())
	}

	code, text, _ := runIntegrationsCLI(t, "", "sync", "--cwd", root, "--dry-run")
	if code != 0 || !strings.Contains(text, "en ensayo") || !strings.Contains(text, "no se ha escrito nada") || !strings.Contains(text, "planned") {
		t.Fatalf("texto: %d %q", code, text)
	}

	fake.FailAlways(errors.New("tracker caído"))
	code, _, errOut = runIntegrationsCLI(t, "", "sync", "--cwd", root, "--dry-run")
	if code != 1 || !strings.Contains(errOut, "fallaría") || !strings.Contains(errOut, "tracker caído") {
		t.Fatalf("una entrega que fallaría sale con 1: %d %q", code, errOut)
	}
	if after, _ := os.ReadFile(queue); !bytes.Equal(before, after) {
		t.Fatal("el dry-run fallido tampoco cuenta intentos")
	}
}

// H-156: tras un push real, `summary push --dry-run` no prevé ninguna escritura y el estado lo
// dice con no_writes (código 0), en JSON y en texto.
func TestIntegrationsSummaryPushDryRunWithoutWritesSaysNoWrites(t *testing.T) {
	e := newSummaryEnv(t, kickoff.ExecutionContinuous, "")
	if code, got, out, errOut := e.summaryCLI(t, "--change", "x"); code != 0 || !got.Wrote {
		t.Fatalf("primer push: código %d, salida %s, stderr %q", code, out, errOut)
	}
	patches := e.requests("PATCH")

	code, got, out, errOut := e.summaryCLI(t, "--change", "x", "--dry-run")
	if code != 0 || got.Status != trackerStatusNoWrites || !got.DryRun || got.Wrote || len(got.PlannedWrites) != 0 {
		t.Fatalf("sin nada que escribir: código %d, salida %s, stderr %q", code, out, errOut)
	}
	code, text, errOut := runIntegrationsCLI(t, "", "summary", "push", "--change", "x", "--dry-run", "--cwd", e.root)
	if code != 0 || !strings.Contains(text, trackerStatusNoWrites) || !strings.Contains(text, "no hay nada que escribir") {
		t.Fatalf("texto: código %d, salida %q, stderr %q", code, text, errOut)
	}
	if e.requests("PATCH") != patches {
		t.Errorf("el dry-run no escribe: %d PATCH antes, %d después", patches, e.requests("PATCH"))
	}
}

// H-156: el estado común de los verbos en dry-run; done sin escrituras previstas es no_writes,
// con escrituras o con otro estado no cambia.
func TestTrackerDryRunOutputStatus(t *testing.T) {
	empty := &trackerContext{DryRun: &integrations.DryRun{}}
	if dry, writes, status := empty.dryRunOutput(trackerStatusDone); !dry || len(writes) != 0 || status != trackerStatusNoWrites {
		t.Errorf("done sin escrituras: %v %v %q", dry, writes, status)
	}
	if _, _, status := empty.dryRunOutput(trackerStatusDryRun); status != trackerStatusDryRun {
		t.Errorf("dry_run se conserva: %q", status)
	}
	if _, _, status := empty.dryRunOutput(""); status != "" {
		t.Errorf("un rechazo (estado vacío) se conserva: %q", status)
	}
	held := &trackerContext{DryRun: &integrations.DryRun{}}
	_ = held.DryRun.Hold(integrations.PlannedWrite{Method: "PATCH", Operation: "modificar", Body: []byte("{}")})
	if _, writes, status := held.dryRunOutput(trackerStatusDone); len(writes) != 1 || status != trackerStatusDone {
		t.Errorf("con escrituras previstas no es no_writes: %v %q", writes, status)
	}
}

// H-156: `time record` sale con 0 y dice que no hay nada que escribir con no_writes.
func TestTimeRecordOutputNoWrites(t *testing.T) {
	out := &timeJSON{Verb: "record", Change: "x", Role: "fullstack", Plugin: "azure-devops", Status: trackerStatusNoWrites, DryRun: true}
	var stdout, stderr bytes.Buffer
	if code := printTimeOutput(out, false, &stdout, &stderr); code != integrationsExitOK {
		t.Fatalf("código %d, stderr %q", code, stderr.String())
	}
	if text := stdout.String(); !strings.Contains(text, trackerStatusNoWrites) || !strings.Contains(text, "no hay nada que escribir") {
		t.Errorf("texto: %q", text)
	}
}

// H-184: tras un `tasks create` real, el dry-run no prevé ninguna escritura y sale con no_writes
// (código 0), en JSON y en texto.
func TestIntegrationsTasksCreateDryRunWithoutWritesSaysNoWrites(t *testing.T) {
	e := newTasksEnv(t, kickoff.ExecutionContinuous, tasksDesign)
	if code, _, out, errOut := e.tasksCLI(t, "create", "--change", "x"); code != 0 {
		t.Fatalf("primer create: código %d, salida %s, stderr %q", code, out, errOut)
	}
	posts, patches := e.requests("POST"), e.requests("PATCH")

	code, got, out, errOut := e.tasksCLI(t, "create", "--change", "x", "--dry-run")
	if code != 0 || got.Status != trackerStatusNoWrites || !got.DryRun || len(got.PlannedWrites) != 0 {
		t.Fatalf("sin nada que escribir: código %d, salida %s, stderr %q", code, out, errOut)
	}
	code, text, errOut := runIntegrationsCLI(t, "", "tasks", "create", "--change", "x", "--dry-run", "--cwd", e.root)
	if code != 0 || !strings.Contains(text, trackerStatusNoWrites) || !strings.Contains(text, "no hay nada que escribir") {
		t.Fatalf("texto: código %d, salida %q, stderr %q", code, text, errOut)
	}
	if e.requests("POST") != posts || e.requests("PATCH") != patches {
		t.Errorf("el dry-run no escribe: POST %d→%d, PATCH %d→%d", posts, e.requests("POST"), patches, e.requests("PATCH"))
	}
}
