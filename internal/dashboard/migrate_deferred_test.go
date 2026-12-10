package dashboard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMigrateIncompleteTasksLeavesDeferredTasksInThePlan fija H-84: la migración al acumulativo solo
// mueve las pendientes corrientes. Una tarea `[diferida: …]` se queda sin tocar en su plan, que la
// cierra con la evidencia deployment (RF-ARC-20), y no pasa al acumulativo; una casilla de ejemplo
// dentro de un bloque de código tampoco es una tarea (analizador único, H-85).
func TestMigrateIncompleteTasksLeavesDeferredTasksInThePlan(t *testing.T) {
	t.Parallel()
	svc, ws := canonicalService(t, startAtMaster)
	deferred := "  - [ ] QA-10 E2E en pre [diferida: despliegue]"
	plan := "# Tareas\n- [x] 1.1 hecha\n* [ ] 1.2 pendiente\n" + deferred + "\n```\n- [ ] ejemplo\n```\n"
	writeFixtureFile(t, ws.Home, "changes/inc-99-ejemplo/tasks.md", plan)

	moved, err := svc.MigrateIncompleteTasksToCumulative("inc-99-ejemplo", "qa")
	if err != nil {
		t.Fatalf("MigrateIncompleteTasksToCumulative: %v", err)
	}
	if moved != 1 {
		t.Errorf("tareas migradas = %d, se esperaba 1 (solo 1.2)", moved)
	}

	origin, err := os.ReadFile(filepath.Join(ws.Home, "changes", "inc-99-ejemplo", "tasks.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(origin), "\n"+deferred+"\n") {
		t.Errorf("la diferida debe seguir intacta en su plan:\n%s", origin)
	}
	if !strings.Contains(string(origin), "* [x] ~~(migrada a acumulativo qa)~~ 1.2 pendiente") {
		t.Errorf("la pendiente corriente debe quedar marcada como migrada:\n%s", origin)
	}
	if !strings.Contains(string(origin), "```\n- [ ] ejemplo\n```") {
		t.Errorf("el ejemplo del bloque de código no se toca:\n%s", origin)
	}

	cumulative, err := os.ReadFile(filepath.Join(ws.Home, "changes", "cumulative-qa", "tasks.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cumulative), "QA-10") || strings.Contains(string(cumulative), "- [ ] ejemplo") {
		t.Errorf("el acumulativo no debe recoger la diferida ni el ejemplo:\n%s", cumulative)
	}
	if !strings.Contains(string(cumulative), "* [ ] 1.2 pendiente") {
		t.Errorf("el acumulativo debe recoger la pendiente corriente:\n%s", cumulative)
	}
}
