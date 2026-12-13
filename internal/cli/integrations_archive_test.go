package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations/azuredevops/adotest"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

const archiveCloseBlock = "    work_item_state_archive: Resolved\n"

// newArchiveCloseEnv es el escenario de `archive close` (H-57): el cambio x con el work item 100 en
// workItemState, las Tasks vinculadas (rol → estado) y la carpeta ya archivada.
func newArchiveCloseEnv(t *testing.T, extraBlock, workItemState string, tasks map[string]string) *tasksEnv {
	t.Helper()
	e := newTasksEnvWith(t, adoBlock+extraBlock, kickoff.ExecutionContinuous, "")
	e.srv.SeedStates("User Story",
		adotest.State{Name: "New", Category: "Proposed"}, adotest.State{Name: "Active", Category: "InProgress"},
		adotest.State{Name: "Resolved", Category: "Resolved"}, adotest.State{Name: "Closed", Category: "Completed"})
	e.srv.SeedStates("Task",
		adotest.State{Name: "To Do", Category: "Proposed"}, adotest.State{Name: "Active", Category: "InProgress"},
		adotest.State{Name: "Tech Review", Category: "InProgress"}, adotest.State{Name: "Closed", Category: "Completed"},
		adotest.State{Name: "Removed", Category: "Removed"})
	e.srv.SeedWorkItem(tasksParentID, 3, map[string]any{"System.WorkItemType": "User Story", "System.Title": "Historia de origen", "System.State": workItemState})
	id := 200
	for _, role := range []string{"backend", "fullstack"} {
		state, ok := tasks[role]
		if !ok {
			continue
		}
		e.seedTask(id, "", tasksParentID, map[string]any{"System.State": state})
		e.bindLink(t, role, itoaCLI(id), nil, nil)
		id++
	}
	archived := filepath.Join(e.root, "openspec", "changes", "archive", "2026-12-09-x")
	if err := os.MkdirAll(filepath.Dir(archived), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.changeRoot, archived); err != nil {
		t.Fatal(err)
	}
	e.changeRoot = archived
	return e
}

func (e *tasksEnv) archiveCloseCLI(t *testing.T, args ...string) (int, archiveCloseJSON, string) {
	t.Helper()
	full := append([]string{"archive", "close", "--change", "x"}, args...)
	full = append(full, "--cwd", e.root, "--json")
	code, out, errOut := runIntegrationsCLI(t, "", full...)
	var got archiveCloseJSON
	if strings.TrimSpace(out) != "" {
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("la salida --json no es JSON válido: %v\n%s", err, out)
		}
	}
	return code, got, errOut
}

func (e *tasksEnv) itemState(t *testing.T, id int) string {
	t.Helper()
	wi, ok := e.srv.WorkItem(id)
	if !ok {
		t.Fatalf("el elemento %d no existe", id)
	}
	s, _ := wi.Fields["System.State"].(string)
	return s
}

func archiveItemSummary(items []archiveCloseItem) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, it.Kind+":"+it.Role+":"+it.ID+":"+it.From+">"+it.To+":"+it.Result)
	}
	return strings.Join(parts, " ")
}

func TestIntegrationsArchiveCloseDryRunListsThePlanWithoutWriting(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Active", map[string]string{"fullstack": "Tech Review"})

	code, got, errOut := e.archiveCloseCLI(t, "--dry-run")

	if code != 0 || got.Status != trackerStatusDryRun || !got.DryRun || got.Wrote || got.Schema != integrationsArchiveSchema {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if s := archiveItemSummary(got.Items); s != "work_item::100:Active>Resolved:planned task:fullstack:200:Tech Review>Closed:planned" {
		t.Fatalf("elementos = %s", s)
	}
	if len(got.PlannedWrites) != 2 || e.requests("PATCH") != 0 {
		t.Fatalf("escrituras previstas = %d, PATCH enviados = %d", len(got.PlannedWrites), e.requests("PATCH"))
	}
	if e.itemState(t, tasksParentID) != "Active" || e.itemState(t, 200) != "Tech Review" {
		t.Fatal("la vista previa no debe cambiar ningún estado")
	}
}

// H-184: con el work item y las Tasks ya en su estado de archivo, la vista previa no prevé ninguna
// escritura y sale con no_writes (código 0), en JSON y en texto.
func TestIntegrationsArchiveCloseDryRunWithoutWritesSaysNoWrites(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Active", map[string]string{"fullstack": "Tech Review"})
	if code, got, errOut := e.archiveCloseCLI(t); code != 0 || got.Status != trackerStatusDone {
		t.Fatalf("cierre real: código %d, salida %+v, stderr %q", code, got, errOut)
	}
	patches := e.requests("PATCH")

	code, got, errOut := e.archiveCloseCLI(t, "--dry-run")
	if code != 0 || got.Status != trackerStatusNoWrites || !got.DryRun || got.Wrote || len(got.PlannedWrites) != 0 {
		t.Fatalf("sin nada que cambiar: código %d, salida %+v, stderr %q", code, got, errOut)
	}
	code, text, errOut := runIntegrationsCLI(t, "", "archive", "close", "--change", "x", "--dry-run", "--cwd", e.root)
	if code != 0 || !strings.Contains(text, trackerStatusNoWrites) || !strings.Contains(text, "no hay nada que escribir") {
		t.Fatalf("texto: código %d, salida %q, stderr %q", code, text, errOut)
	}
	if e.requests("PATCH") != patches {
		t.Errorf("la vista previa no escribe: %d PATCH antes, %d después", patches, e.requests("PATCH"))
	}
}

func TestIntegrationsArchiveCloseApprovedResolvesTheWorkItemAndClosesEveryTask(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Active", map[string]string{"fullstack": "Tech Review", "backend": "Active"})

	code, got, errOut := e.archiveCloseCLI(t)

	if code != 0 || got.Status != trackerStatusDone || !got.Wrote || got.Refusal != nil {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	want := "work_item::100:Active>Resolved:changed task:backend:200:Active>Closed:changed task:fullstack:201:Tech Review>Closed:changed"
	if s := archiveItemSummary(got.Items); s != want {
		t.Fatalf("elementos = %s", s)
	}
	if e.itemState(t, tasksParentID) != "Resolved" || e.itemState(t, 200) != "Closed" || e.itemState(t, 201) != "Closed" {
		t.Fatal("el work item debe quedar Resolved y las Tasks Closed")
	}
}

func TestIntegrationsArchiveCloseAlreadyInTargetDoesNotWrite(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Resolved", map[string]string{"fullstack": "Closed"})

	code, got, errOut := e.archiveCloseCLI(t)

	if code != 0 || got.Wrote || e.requests("PATCH") != 0 {
		t.Fatalf("código %d, salida %+v, stderr %q, PATCH %d", code, got, errOut, e.requests("PATCH"))
	}
	if s := archiveItemSummary(got.Items); s != "work_item::100:Resolved>Resolved:unchanged task:fullstack:200:Closed>Closed:unchanged" {
		t.Fatalf("elementos = %s", s)
	}
}

func TestIntegrationsArchiveCloseWithoutTasksOnlyMovesTheWorkItem(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Active", nil)

	code, got, errOut := e.archiveCloseCLI(t)

	if code != 0 || e.itemState(t, tasksParentID) != "Resolved" {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if s := archiveItemSummary(got.Items); s != "work_item::100:Active>Resolved:changed" {
		t.Fatalf("elementos = %s", s)
	}
}

func TestIntegrationsArchiveCloseWithoutWorkItemStateSkipsTheWorkItem(t *testing.T) {
	e := newArchiveCloseEnv(t, "", "Active", map[string]string{"fullstack": "Tech Review"})

	code, got, errOut := e.archiveCloseCLI(t)

	if code != 0 || e.itemState(t, tasksParentID) != "Active" || e.itemState(t, 200) != "Closed" {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if s := archiveItemSummary(got.Items); s != "work_item::100:>:skipped task:fullstack:200:Tech Review>Closed:changed" {
		t.Fatalf("elementos = %s", s)
	}
}

func TestIntegrationsArchiveCloseClosedTaskIsKept(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock, "Active", map[string]string{"fullstack": "Removed"})

	code, got, errOut := e.archiveCloseCLI(t)

	if code != 0 || e.itemState(t, 200) != "Removed" || len(got.Warnings) != 1 || got.Warnings[0].Code != "task_state_kept" {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if got.Items[1].Result != archiveItemKept {
		t.Fatalf("elementos = %s", archiveItemSummary(got.Items))
	}
}

func TestIntegrationsArchiveCloseUnknownStateIsRefusedWithTheValidStates(t *testing.T) {
	e := newArchiveCloseEnv(t, archiveCloseBlock+"    task_state_archive: Cerrada\n", "Active", map[string]string{"fullstack": "Tech Review"})

	code, got, errOut := e.archiveCloseCLI(t)

	if code != integrationsExitFail || got.Refusal == nil || got.Refusal.Code != "state_unknown" || got.Status != trackerStatusPartial {
		t.Fatalf("código %d, salida %+v, stderr %q", code, got, errOut)
	}
	if !strings.Contains(got.Refusal.Text, "Tech Review") || !strings.Contains(got.Refusal.Text, "Closed") {
		t.Fatalf("el rechazo debe listar los estados válidos: %s", got.Refusal.Text)
	}
	if s := archiveItemSummary(got.Items); s != "work_item::100:Active>Resolved:changed" {
		t.Fatalf("elementos tratados antes del error = %s", s)
	}
	if e.itemState(t, 200) != "Tech Review" {
		t.Fatal("la Task no debe cambiar")
	}
}

func TestIntegrationsArchiveCloseRefusesAChangeThatIsNotArchived(t *testing.T) {
	e := newTasksEnvWith(t, adoBlock+archiveCloseBlock, kickoff.ExecutionContinuous, "")

	code, got, errOut := e.archiveCloseCLI(t)

	if code != integrationsExitFail || got.Refusal == nil || got.Refusal.Code != "change_not_archived" || len(e.srv.Requests()) != 0 {
		t.Fatalf("código %d, salida %+v, stderr %q, peticiones %d", code, got, errOut, len(e.srv.Requests()))
	}
}

func TestIntegrationsArchiveCloseWithoutPluginIsNotApplicable(t *testing.T) {
	root, _ := newGovernanceWorkspace(t, "x")

	code, out, errOut := runIntegrationsCLI(t, "", "archive", "close", "--change", "x", "--cwd", root, "--json")

	var got archiveCloseJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || got.Status != trackerStatusNotApplicable {
		t.Fatalf("código %d, salida %q (%v), stderr %q", code, out, err, errOut)
	}
}

func TestIntegrationsArchiveUsage(t *testing.T) {
	if code, _, _ := runIntegrationsCLI(t, "", "archive"); code != integrationsExitUsage {
		t.Fatalf("sin subcomando: código %d", code)
	}
	if code, _, errOut := runIntegrationsCLI(t, "", "archive", "open"); code != integrationsExitUsage || !strings.Contains(errOut, "close") {
		t.Fatalf("subcomando desconocido: código %d, stderr %q", code, errOut)
	}
	if code, _, _ := runIntegrationsCLI(t, "", "archive", "close"); code != integrationsExitUsage {
		t.Fatalf("sin --change: código %d", code)
	}
	if code, out, _ := runIntegrationsCLI(t, "", "archive", "close", "--help"); code != integrationsExitOK || !strings.Contains(out, "--dry-run") {
		t.Fatalf("ayuda: código %d, salida %q", code, out)
	}
}
