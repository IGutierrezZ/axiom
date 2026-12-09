package sddstatus

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-45: una diferida sigue en Total, no cuenta como pendiente y se lista con su línea, texto y motivo.
func TestCountTaskProgressSeparatesDeferredTasks(t *testing.T) {
	t.Parallel()
	progress, deferred := scanTaskPlan("# Tareas\n\n- [x] 1.1 Hecha\n- [ ] QA-08 E2E contra pre [diferida: despliegue]\n\n```md\n- [ ] ejemplo [diferida: x]\n```\n")
	if progress.Total != 2 || progress.Completed != 1 || progress.Pending != 0 || progress.Deferred != 1 || !progress.AllComplete {
		t.Fatalf("progress = %+v, want Total 2, Completed 1, Pending 0, Deferred 1, AllComplete", progress)
	}
	want := DeferredTask{Line: 4, Text: "QA-08 E2E contra pre [diferida: despliegue]", Reason: "despliegue", State: DeferredPending}
	if len(deferred) != 1 || deferred[0] != want {
		t.Fatalf("deferred = %+v, want [%+v]", deferred, want)
	}
}

// H-42/H-45: con solo diferidas por hacer, el rol de plan compartido (fullstack o spec-only) abre
// role-apply, apply queda all_done y status lista la diferida como pendiente con su fichero.
func TestDeferredTasksOpenRoleApplyForSharedTaskRoles(t *testing.T) {
	t.Parallel()
	for _, role := range []string{"fullstack", "spec-only"} {
		t.Run(role, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			changeRoot := seedReadyChange(t, root, "inc-01-diferidas", "- [x] 1.1 Hecha\n- [ ] QA-08 E2E [diferida: despliegue]\n")
			sealDeferredTestChange(t, changeRoot, role)

			status, err := Resolve(ResolveOptions{CWD: root, ChangeName: "inc-01-diferidas"})
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if status.ApplyState != ApplyAllDone || status.TaskProgress.Deferred != 1 || status.TaskProgress.Pending != 0 {
				t.Fatalf("ApplyState = %q, TaskProgress = %+v; want all_done with one deferred task", status.ApplyState, status.TaskProgress)
			}
			got := status.DeferredTasks
			if len(got) != 1 || got[0].File != "tasks.md" || got[0].Reason != "despliegue" || got[0].State != DeferredPending {
				t.Fatalf("DeferredTasks = %+v, want tasks.md / despliegue / pending", got)
			}
			gate := gateStateOf(t, status, kickoff.RoleApplyGate(role))
			if gate.Status != "pending" {
				t.Fatalf("role-apply:%s = %q, want an open pending gate", role, gate.Status)
			}
		})
	}
}

func sealDeferredTestChange(t *testing.T, changeRoot, role string) {
	t.Helper()
	if _, ok, err := kickoff.Seal(changeRoot, kickoff.Kickoff{
		Schema: kickoff.KickoffSchemaV1, Change: filepath.Base(changeRoot), SealedBy: "test",
		Config: kickoff.FlowConfig{
			FlowMode: kickoff.FlowSDD, ExecutionStyle: kickoff.ExecutionCheckpointed,
			ExecutionStyleSource: "explicit", HandoffPolicy: kickoff.HandoffNone,
			Roles: []kickoff.KickoffRole{{Role: role, GatePolicy: "blocking", TasksFile: "tasks.md", VerifyFile: "verify-report.md"}},
		},
		Lifecycle: kickoff.Lifecycle{DeploymentTarget: "staging", PostArchivePolicy: "bug_only"},
	}); err != nil || !ok {
		t.Fatalf("kickoff.Seal = (%v, %v)", ok, err)
	}
}
