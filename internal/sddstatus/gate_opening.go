package sddstatus

import (
	"fmt"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// GateOpening dice si una compuerta está abierta con las mismas entradas con que
// `axiom sdd status` la proyecta (prov:GAT:1). Gated es falso sin kickoff sellado
// o con un kickoff `continuous`: ahí no hay compuertas que abrir. Reason explica,
// en castellano, por qué una compuerta gobernada sigue cerrada.
type GateOpening struct {
	Gated  bool
	Open   bool
	Reason string
}

// GateOpeningFor evalúa la apertura de gate en changeRoot con governanceInputs y
// kickoff.EvaluateGates, el mismo cálculo que loadGovernance: `gate record` lo
// usa para no aprobar lo que el estado no proyecta.
func GateOpeningFor(changeRoot string, gate kickoff.GateKey) (GateOpening, error) {
	sealed, err := kickoff.Load(changeRoot)
	if err != nil || sealed == nil || sealed.Config.ExecutionStyle == kickoff.ExecutionContinuous {
		return GateOpening{}, err
	}
	inputs, err := governanceInputs(changeRoot, *sealed)
	if err != nil {
		return GateOpening{}, err
	}
	states, err := kickoff.EvaluateGates(inputs)
	if err != nil {
		return GateOpening{}, err
	}
	for _, state := range states {
		if state.Key == gate {
			return GateOpening{Gated: true, Open: true}, nil
		}
	}
	return GateOpening{Gated: true, Reason: gateClosedReason(changeRoot, gate, *sealed, inputs)}, nil
}

// gateClosedReason nombra la condición de apertura que falta.
func gateClosedReason(changeRoot string, gate kickoff.GateKey, sealed kickoff.Kickoff, inputs kickoff.Inputs) string {
	if gate == kickoff.GateIntegration {
		return fmt.Sprintf("falta el informe de verificación %s", pathquote.Quote(filepath.Join(changeRoot, "verify-report.md")))
	}
	for _, role := range sealed.Config.Roles {
		if kickoff.RoleApplyGate(role.Role) != gate {
			continue
		}
		tasksFile := pathquote.Quote(filepath.Join(changeRoot, role.TasksFile))
		pending, tracked := inputs.RolePending[role.Role]
		if !tracked {
			return fmt.Sprintf("no existe el fichero de tareas del rol %q, %s", role.Role, tasksFile)
		}
		return fmt.Sprintf("el rol %q tiene %d tareas pendientes en %s; la compuerta se abre cuando el rol las termina o las saca de su plan", role.Role, pending, tasksFile)
	}
	return "su artefacto todavía no existe o está vacío"
}
