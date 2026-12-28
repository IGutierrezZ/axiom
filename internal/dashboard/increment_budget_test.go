package dashboard

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// slowGatesGateway es la pasarela doble con una parada que se resuelve cuando ya se agotó el límite
// de la ronda. Espera al contexto y no un tiempo fijo, para no depender de la carga del equipo (H-253).
type slowGatesGateway struct {
	*fakeGatesGateway
}

func (g slowGatesGateway) Stop(ctx context.Context, cwd, change string) (sddgate.GateStop, error) {
	select {
	case <-ctx.Done():
	case <-time.After(30 * time.Second): // sin límite en el contexto, la prueba falla en vez de colgarse
	}
	return g.fakeGatesGateway.Stop(ctx, cwd, change)
}

// H-62 (RF-WEB-61): la consulta del status nativo de una ronda del listado tiene un límite de tiempo.
// Agotado, los cambios que faltan conservan la inferencia por ficheros y no se guardan en la caché:
// las rondas siguientes los consultan hasta completarlos.
func TestIncrementsListingStatusHasATimeBudgetPerRound(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Embedded(t, ".")
	names := []string{"a", "b", "c"}
	for _, name := range names {
		dir := filepath.Join(ws.Home, "changes", name)
		workspacetest.WriteFile(t, filepath.Join(dir, "proposal.md"), "# "+name+"\n")
		workspacetest.WriteFile(t, filepath.Join(dir, "spec.md"), "# spec\n")
	}
	svc := NewServiceWithHub(ws.Master, nil)
	fake := &fakeGatesGateway{stop: gateStopFor("", "spec")}
	svc.SetGatesGateway(slowGatesGateway{fakeGatesGateway: fake})
	// El límite empieza antes de leer las carpetas: debe sobrar para llegar a la primera consulta.
	svc.listingStatusBudget = time.Second

	resolved := func() int {
		list, _, err := svc.GetIncrements()
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, inc := range list {
			if inc.NextRecommended == "await-gate" {
				n++
			} else if !inc.ReadyForDesign {
				t.Errorf("sin consultar, %s conserva la inferencia por ficheros: %+v", inc.Name, inc)
			}
		}
		return n
	}

	if got := resolved(); got != 1 {
		t.Errorf("primera ronda: %d cambios con el status; el límite debía cortar tras el primero", got)
	}
	if stop, _, _ := fake.counts(); stop != 1 {
		t.Errorf("primera ronda: %d consultas del status, se esperaba 1", stop)
	}
	for round := 2; round <= 3; round++ {
		if got := resolved(); got != round {
			t.Errorf("ronda %d: %d cambios con el status, se esperaban %d (lo cortado no se cachea)", round, got, round)
		}
	}
	if stop, _, _ := fake.counts(); stop != 3 {
		t.Errorf("tras tres rondas: %d consultas, se esperaban 3 (una por cambio, lo consultado se cachea)", stop)
	}
	if got := resolved(); got != 3 {
		t.Errorf("ronda estable: %d cambios con el status, se esperaban 3", got)
	}
}
