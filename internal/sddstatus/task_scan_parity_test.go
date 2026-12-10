package sddstatus

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// TestTaskProgressMatchesTheBarrierCount fija H-85: el estado y la barrera multirol (y el panel, que
// usa multirole.CountTasks) cuentan el mismo plan igual, porque comparten un único analizador.
func TestTaskProgressMatchesTheBarrierCount(t *testing.T) {
	plan := "- [x] 1.1 Hecha\n" +
		"* [ ] 1.2 Pendiente con asterisco\n" +
		"1. [ ] 1.3 Pendiente numerada\n" +
		"- [ ] QA-10 E2E [diferida: despliegue]\n" +
		"```\n- [ ] ejemplo\n```\n"
	status := countTaskProgressText(plan)
	barrier := multirole.CountTasks(plan)
	if status.Total != barrier.Total || status.Completed != barrier.Completed || status.Pending != barrier.Pending || status.Deferred != barrier.Deferred {
		t.Fatalf("status cuenta %+v y la barrera %+v: deben coincidir", status, barrier)
	}
	if status.Total != 4 || status.Pending != 2 || status.Deferred != 1 {
		t.Fatalf("taskProgress = %+v, se esperaban 4 casillas, 2 pendientes y 1 diferida", status)
	}
}
