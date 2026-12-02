package dashboard

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
)

// stubDoctorRunners sustituye los ejecutores en proceso y registra cada invocación.
func stubDoctorRunners(t *testing.T, skillCheckCode int) *[][]string {
	t.Helper()
	var calls [][]string
	origCheck, origIndex := runSkillCheckFn, runSkillIndexFn
	t.Cleanup(func() { runSkillCheckFn, runSkillIndexFn = origCheck, origIndex })
	runSkillCheckFn = func(args []string, stdout, _ io.Writer) int {
		calls = append(calls, append([]string{"skill-check"}, args...))
		_, _ = io.WriteString(stdout, "Resumen: 1 skills, 0 error(es), 0 aviso(s)\n")
		return skillCheckCode
	}
	runSkillIndexFn = func(args []string, stdout, _ io.Writer) int {
		calls = append(calls, append([]string{"skill-index"}, args...))
		_, _ = io.WriteString(stdout, "registry: regenerated\n")
		return 0
	}
	return &calls
}

func TestRunDoctorActionRunsAllowlistedActionsInProcess(t *testing.T) {
	calls := stubDoctorRunners(t, 0)
	rec := stubAppRun(t)
	root := t.TempDir()
	svc := NewService(root)

	resp, err := svc.RunDoctorAction("skill-check")
	if err != nil || !resp.Success || resp.Action != "skill-check" || len(resp.Output) != 1 {
		t.Fatalf("skill-check = %+v, %v", resp, err)
	}
	resp, err = svc.RunDoctorAction("skill-index-refresh")
	if err != nil || !resp.Success || resp.Output[0] != "registry: regenerated" {
		t.Fatalf("skill-index-refresh = %+v, %v", resp, err)
	}
	resp, err = svc.RunDoctorAction("sync")
	if err != nil || !resp.Success || resp.Action != "sync" {
		t.Fatalf("sync = %+v, %v", resp, err)
	}
	if len(*calls) != 2 || (*calls)[0][1] != "--path" || (*calls)[1][1] != "refresh" || (*calls)[1][2] != "--cwd" {
		t.Fatalf("invocaciones inesperadas: %v", *calls)
	}
	if len(rec.args) != 1 || strings.Join(rec.args[0], " ") != "sync --scope workspace" {
		t.Fatalf("sync = %v", rec.args)
	}
}

func TestRunDoctorActionReportsFailureAndRejectsUnknown(t *testing.T) {
	stubDoctorRunners(t, 1)
	svc := NewService(t.TempDir())
	resp, err := svc.RunDoctorAction("skill-check")
	if err != nil || resp.Success || resp.Error == "" {
		t.Fatalf("un código distinto de 0 debe ser fallo con error: %+v, %v", resp, err)
	}
	for _, id := range []string{"", "install", "skill-check --json", "../sync"} {
		if _, err := svc.RunDoctorAction(id); err != ErrUnknownDoctorAction {
			t.Errorf("RunDoctorAction(%q) err = %v, want ErrUnknownDoctorAction", id, err)
		}
	}
}

func TestRunDoctorActionRefusesWhileBusy(t *testing.T) {
	stubDoctorRunners(t, 0)
	svc := NewService(t.TempDir())
	svc.opMu.Lock()
	if _, err := svc.RunDoctorAction("skill-check"); err != ErrDoctorActionBusy {
		t.Fatalf("con otra operación en curso err = %v, want ErrDoctorActionBusy", err)
	}
	svc.opMu.Unlock()
	svc.update.mu.Lock()
	svc.update.running = true
	svc.update.mu.Unlock()
	if _, err := svc.RunDoctorAction("skill-check"); err != ErrDoctorActionBusy {
		t.Fatalf("con una actualización en curso err = %v, want ErrDoctorActionBusy", err)
	}
}

func TestLimitOutputLinesTruncatesWithNotice(t *testing.T) {
	big := strings.Repeat("é", doctorActionOutputLimit)
	got := limitOutputLines([]string{"corta", big})
	if len(got) != 3 || got[0] != "corta" || !strings.Contains(got[2], "recortada") {
		t.Fatalf("salida = %d líneas, última %q", len(got), got[len(got)-1])
	}
	total := 0
	for _, l := range got {
		total += len(l) + 1
	}
	if total > doctorActionOutputLimit+64 {
		t.Fatalf("la salida recortada pesa %d bytes", total)
	}
	if len(limitOutputLines([]string{"a", "b"})) != 2 {
		t.Fatal("una salida corta no debe recortarse")
	}
}

func TestDoctorActionsViewOffersButtonsOnlyForAllowlistedRemedies(t *testing.T) {
	skills := doctorActionsView("fix-skills")
	if len(skills) != 2 || skills[0].ID != "skill-check" || skills[0].NeedsConfirmation || skills[1].ID != "skill-index-refresh" || !skills[1].NeedsConfirmation {
		t.Fatalf("fix-skills = %+v", skills)
	}
	if sync := doctorActionsView("sync"); len(sync) != 1 || sync[0].ID != "sync" || !sync[0].NeedsConfirmation || sync[0].Label == "" {
		t.Fatalf("sync = %+v", sync)
	}
	for _, id := range []string{"install", "repair-state", "free-disk-space", "fix-workspace"} {
		if len(doctorActionsView(doctor.RemedyID(id))) != 0 {
			t.Errorf("%s debe ser manual", id)
		}
	}
}

func TestEcosystemDoctorActionEndpoint(t *testing.T) {
	stubDoctorRunners(t, 0)
	router := NewServer(NewService(t.TempDir())).Router()
	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/ecosystem/doctor/action", strings.NewReader(body))
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}
	rr := post(`{"action":"skill-check"}`)
	var resp EcosystemActionResponse
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &resp) != nil || !resp.Success || resp.Action != "skill-check" {
		t.Fatalf("skill-check = %d %s", rr.Code, rr.Body.String())
	}
	if rr := post(`{"action":"rm"}`); rr.Code != http.StatusBadRequest {
		t.Fatalf("acción desconocida = %d, want 400", rr.Code)
	}
	if rr := post(`no json`); rr.Code != http.StatusBadRequest {
		t.Fatalf("cuerpo inválido = %d, want 400", rr.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/ecosystem/doctor/action", nil)
	rr = httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET = %d, want 405", rr.Code)
	}
}
