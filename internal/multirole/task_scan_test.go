package multirole

import "testing"

// taskPlanGrammarFixture mezcla las viñetas que admite el plan (`-`, `*` y numeradas), una diferida y
// casillas de ejemplo dentro de bloques de código, que no son tareas (H-85).
const taskPlanGrammarFixture = "# Tareas\n" +
	"- [x] 1.1 Hecha\n" +
	"* [ ] 1.2 Pendiente con asterisco\n" +
	"1. [X] 1.3 Hecha numerada\n" +
	"2) [ ] 1.4 Pendiente numerada\n" +
	"  - [ ] QA-10 E2E en pre [diferida: despliegue]\n" +
	"```markdown\n" +
	"- [ ] ejemplo dentro de un bloque\n" +
	"- [x] otro ejemplo\n" +
	"```\n" +
	"~~~~\n" +
	"- [ ] ejemplo con tildes\n" +
	"~~~\n" +
	"- [ ] sigue dentro: el cierre es más corto que la apertura\n" +
	"~~~~\n" +
	"- [ ] 1.5 Pendiente tras los bloques\n" +
	"-[ ] sin espacio: no es casilla\n"

// TestCountTasksUsesTheSharedGrammar fija H-85: CountTasks cuenta con la misma gramática que
// `axiom sdd status` (viñetas `-`, `*` y numeradas; nada dentro de bloques de código).
func TestCountTasksUsesTheSharedGrammar(t *testing.T) {
	got := CountTasks(taskPlanGrammarFixture)
	want := RoleTaskProgress{Total: 6, Completed: 2, Pending: 3, Deferred: 1, Percent: float64(2) / float64(6) * 100.0}
	if got != want {
		t.Fatalf("CountTasks() = %+v, se esperaba %+v", got, want)
	}
}

// TestScanTaskLinesReportsEachCheckbox fija lo que el analizador devuelve de cada casilla: línea
// (desde 1), texto tras la casilla, si está marcada y el motivo de la diferida.
func TestScanTaskLinesReportsEachCheckbox(t *testing.T) {
	lines := ScanTaskLines(taskPlanGrammarFixture)
	if len(lines) != 6 {
		t.Fatalf("ScanTaskLines() devolvió %d casillas, se esperaban 6: %+v", len(lines), lines)
	}
	deferred := lines[4]
	if deferred.Line != 6 || deferred.Checked || deferred.DeferredReason != "despliegue" || deferred.Text != "QA-10 E2E en pre [diferida: despliegue]" {
		t.Fatalf("casilla diferida = %+v", deferred)
	}
	if !deferred.Deferred() || deferred.Pending() {
		t.Fatalf("la diferida no es pendiente: Deferred() = %v, Pending() = %v", deferred.Deferred(), deferred.Pending())
	}
	if last := lines[5]; last.Line != 16 || !last.Pending() || last.Text != "1.5 Pendiente tras los bloques" {
		t.Fatalf("última casilla = %+v", last)
	}
}
