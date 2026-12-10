package multirole

import (
	"os"
	"path/filepath"
	"testing"
)

// TestExtractPendingTasksLeavesDeferredTasksInThePlan fija H-84: una tarea diferida no es una
// pendiente corriente; se queda en su plan, que la cierra con la evidencia deployment (RF-ARC-20), y
// no se extrae para el incremento acumulativo.
func TestExtractPendingTasksLeavesDeferredTasksInThePlan(t *testing.T) {
	content := "- [x] Hecha\n- [ ] Test checkout\n- [ ] QA-10 E2E en pre [diferida: despliegue]\n* [ ] Test logout\n"
	extracted := ExtractPendingTasks("inc-test", "e2e", "spec.md", "changeDir/", content)
	if len(extracted) != 2 || extracted[0].TaskText != "Test checkout" || extracted[1].TaskText != "Test logout" {
		t.Fatalf("ExtractPendingTasks() = %+v, se esperaban solo las dos pendientes corrientes", extracted)
	}
}

// TestEvaluateBarrierDoesNotMigrateDeferredTasks fija que la lista de tareas a migrar de un rol
// `deferred` cuadra con el número de pendientes del aviso: la diferida no está en ninguno de los dos.
func TestEvaluateBarrierDoesNotMigrateDeferredTasks(t *testing.T) {
	dir := t.TempDir()
	plan := "- [x] Test login\n- [ ] Test checkout\n- [ ] QA-10 E2E en pre [diferida: despliegue]\n"
	if err := os.WriteFile(filepath.Join(dir, "tasks.e2e.md"), []byte(plan), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := EvaluateBarrier(dir, "inc-test", []RoleAssignment{{Role: "e2e", GatePolicy: PolicyDeferred}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.DeferredTasks) != report.Roles[0].Tasks.Pending || len(report.DeferredTasks) != 1 {
		t.Fatalf("DeferredTasks = %+v con %d pendientes; se esperaba solo `Test checkout`", report.DeferredTasks, report.Roles[0].Tasks.Pending)
	}
}
