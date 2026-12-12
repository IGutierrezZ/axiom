package multirole

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H-169 (RF-FAN-03): el verify por rol escribe `**Estado:** limpio` o `**Estado:** no limpio — …`
// y ninguna línea `verdict:`. La barrera, `axiom role status` y `GET /api/roles` (que pasan por
// EvaluateBarrier) leen ese estado cuando el informe no tiene `verdict:`.

const verifyReportLimpio = "# Informe de verify · backend\n\n## Cumplimiento técnico\n\nSin hallazgos.\n\n" +
	"## Resumen\n\nTodo verificado.\n\n**Estado:** limpio\n"

func evaluateSingleBlockingRole(t *testing.T, report string) RoleExecutionStatus {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tasks.backend.md"), []byte("- [x] T1\n- [x] T2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "verify-report.backend.md"), []byte(report), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := EvaluateBarrier(dir, "inc-test", []RoleAssignment{{Role: "backend", GatePolicy: PolicyBlocking}})
	if err != nil {
		t.Fatalf("EvaluateBarrier: %v", err)
	}
	if len(got.Roles) != 1 {
		t.Fatalf("roles = %d, se esperaba 1", len(got.Roles))
	}
	if got.Satisfied != got.Roles[0].VerifyDone {
		t.Errorf("Satisfied = %v con VerifyDone = %v (bloqueos: %v)", got.Satisfied, got.Roles[0].VerifyDone, got.Blockers)
	}
	return got.Roles[0]
}

func TestEvaluateBarrierAcceptsEstadoLimpio(t *testing.T) {
	t.Parallel()
	role := evaluateSingleBlockingRole(t, verifyReportLimpio)
	if role.Verdict != "pass" || !role.VerifyDone || !role.Compliant {
		t.Errorf("rol = %+v: `**Estado:** limpio` debe contar como verificado (pass)", role)
	}
}

func TestEvaluateBarrierAcceptsEstadoLimpioWithCRLF(t *testing.T) {
	t.Parallel()
	role := evaluateSingleBlockingRole(t, strings.ReplaceAll(verifyReportLimpio, "\n", "\r\n"))
	if role.Verdict != "pass" || !role.VerifyDone {
		t.Errorf("rol = %+v: el estado limpio con CRLF debe contar como verificado", role)
	}
}

func TestEvaluateBarrierRejectsEstadoNoLimpio(t *testing.T) {
	t.Parallel()
	role := evaluateSingleBlockingRole(t, "## Resumen\n\n**Estado:** no limpio — faltan pruebas\n")
	if role.Verdict != "fail" || role.VerifyDone {
		t.Errorf("rol = %+v: `**Estado:** no limpio` debe ser fail", role)
	}
}

func TestEvaluateBarrierVerdictLineWinsOverEstado(t *testing.T) {
	t.Parallel()
	role := evaluateSingleBlockingRole(t, "verdict: fail\n\n**Estado:** limpio\n")
	if role.Verdict != "fail" || role.VerifyDone {
		t.Errorf("rol = %+v: la línea verdict: manda sobre **Estado:**", role)
	}
}

func TestEvaluateBarrierReadsTheLastEstado(t *testing.T) {
	t.Parallel()
	report := "## Contexto histórico\n\n**Estado:** no limpio — informe anterior\n\n## Resumen\n\n**Estado:** limpio\n"
	if role := evaluateSingleBlockingRole(t, report); role.Verdict != "pass" {
		t.Errorf("rol = %+v: manda la última línea **Estado:**", role)
	}
}

func TestEvaluateBarrierWithoutVerdictNorEstadoStaysMissing(t *testing.T) {
	t.Parallel()
	role := evaluateSingleBlockingRole(t, "# Informe\n\nTexto sin estado. Estado: limpio en prosa no cuenta.\n")
	if role.Verdict != "missing" || role.VerifyDone {
		t.Errorf("rol = %+v: sin verdict ni **Estado:** el rol sigue sin verificar", role)
	}
}
