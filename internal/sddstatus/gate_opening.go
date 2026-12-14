package sddstatus

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// GateOpening dice si una compuerta está abierta con las mismas entradas con que
// `axiom sdd status` la proyecta (RF-GAT-35). Gated es falso sin kickoff sellado
// o con un kickoff `continuous`: ahí no hay compuertas que abrir. Reason explica,
// en castellano, por qué una compuerta gobernada sigue cerrada, con las rutas
// relativas a la carpeta maestra (H-203, como H-192).
type GateOpening struct {
	Gated  bool
	Open   bool
	Reason string
}

// GateOpeningFor evalúa la apertura de gate en changeRoot con governanceInputs y
// kickoff.EvaluateGates, el mismo cálculo que loadGovernance: `gate record` lo
// usa para no aprobar lo que el estado no proyecta. displayRoot es la carpeta
// maestra a la que Reason relativiza sus rutas.
func GateOpeningFor(changeRoot, displayRoot string, gate kickoff.GateKey) (GateOpening, error) {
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
	return GateOpening{Gated: true, Reason: gateClosedReason(changeRoot, displayRoot, gate, *sealed, inputs, states)}, nil
}

// gateClosedReason nombra la condición de apertura que falta.
func gateClosedReason(changeRoot, displayRoot string, gate kickoff.GateKey, sealed kickoff.Kickoff, inputs kickoff.Inputs, states []kickoff.GateState) string {
	if gate == kickoff.GateIntegration {
		return integrationClosedReason(changeRoot, displayRoot, inputs, states)
	}
	for _, role := range sealed.Config.Roles {
		if kickoff.RoleApplyGate(role.Role) != gate {
			continue
		}
		tasksFile := displayFile(displayRoot, filepath.Join(changeRoot, role.TasksFile))
		pending, tracked := inputs.RolePending[role.Role]
		if !tracked {
			return fmt.Sprintf("no existe el fichero de tareas del rol %q, %s", role.Role, tasksFile)
		}
		return fmt.Sprintf("el rol %q tiene %d tareas pendientes en %s; la compuerta se abre cuando el rol las termina o marca las que esperan a un entorno desplegado con `[diferida: <motivo>]` (nunca quitando la casilla)", role.Role, pending, tasksFile)
	}
	return "su artefacto todavía no existe o está vacío"
}

// integrationClosedReason explica la regla de kickoff.EvaluateGates para
// `integration`: con `verify-report.md`, o, fuera de ISO, con todos los roles
// blocking aprobados.
func integrationClosedReason(changeRoot, displayRoot string, inputs kickoff.Inputs, states []kickoff.GateState) string {
	report := displayFile(displayRoot, filepath.Join(changeRoot, "verify-report.md"))
	if inputs.VerifyRequired {
		return fmt.Sprintf("el cambio ISO exige su informe de verificación %s; ejecuta antes la fase verify", report)
	}
	var open []string
	for _, role := range inputs.Roles {
		if kickoff.IsBlockingRole(role) && kickoff.RoleGateStatus(role, states) != "approved" {
			open = append(open, role.Role)
		}
	}
	if len(open) == 0 {
		return fmt.Sprintf("ningún rol blocking cierra el cambio y falta el informe de verificación %s", report)
	}
	return fmt.Sprintf("faltan roles blocking sin la compuerta role-apply aprobada (%s) y no hay informe de verificación %s", strings.Join(open, ", "), report)
}

// displayFile es path entre comillas tal como la nombra un texto para la persona: relativa a
// displayRoot si está dentro de ella (displayPaths, H-192), absoluta si no.
func displayFile(displayRoot, path string) string {
	return pathquote.Quote(displayPaths(displayRoot, []string{path})[0])
}
