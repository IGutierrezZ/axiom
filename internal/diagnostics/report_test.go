package diagnostics

import (
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
)

func TestStatusView(t *testing.T) {
	t.Parallel()
	for in, want := range map[doctor.Status]string{doctor.StatusPass: "ok", doctor.StatusWarn: "warning", doctor.StatusFail: "error"} {
		if got := statusView(in); got != want {
			t.Errorf("statusView(%s) = %s, want %s", in, got, want)
		}
	}
}

func TestActionsViewOffersButtonsOnlyForAllowlistedRemedies(t *testing.T) {
	t.Parallel()
	skills := actionsView("fix-skills")
	if len(skills) != 2 || skills[0].ID != "skill-check" || skills[0].NeedsConfirmation || skills[1].ID != "skill-index-refresh" || !skills[1].NeedsConfirmation {
		t.Fatalf("fix-skills = %+v", skills)
	}
	if sync := actionsView("sync"); len(sync) != 1 || sync[0].ID != "sync" || !sync[0].NeedsConfirmation || sync[0].Label == "" {
		t.Fatalf("sync = %+v", sync)
	}
	for _, id := range []string{"install", "repair-state", "free-disk-space", "fix-workspace"} {
		if len(actionsView(doctor.RemedyID(id))) != 0 {
			t.Errorf("%s debe ser manual", id)
		}
	}
}

func TestNewReportHealthyFollowsFailures(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
	result := doctor.Report{Checks: []doctor.Result{
		{Name: "disk:space", Scope: doctor.ScopeGlobal, Status: doctor.StatusWarn, Detail: "poco espacio"},
		{Name: "state:json", Scope: doctor.ScopeProject, Status: doctor.StatusFail, Detail: "corrupto", Remedy: doctor.NewRemedy("sync", "Ejecuta axiom sync")},
	}}
	report := NewReport(result, "/p", now)
	if report.Healthy || report.Project != "/p" || report.Timestamp != "2026-12-04T10:00:00Z" || len(report.Checks) != 2 {
		t.Fatalf("report = %+v", report)
	}
	st := report.Checks[1]
	if st.Status != "error" || st.Category != "project" || st.RemedyID != "sync" || st.Recommendation == "" || len(st.Actions) != 1 {
		t.Fatalf("state:json = %+v", st)
	}
	if NewReport(doctor.Report{Checks: result.Checks[:1]}, "", now).Healthy != true {
		t.Fatal("un aviso no debe hacer el informe no sano")
	}
}
