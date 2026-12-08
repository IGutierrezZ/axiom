package cli

import (
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// requireRosterGate exige, para un role-apply, un kickoff sellado y un rol de su roster.
func requireRosterGate(parsed kickoff.GateRecordArgs, sealed *kickoff.Kickoff, roster []multirole.RoleAssignment, workspaceRoot string) error {
	if isRoleApplyGate(parsed.Gate) {
		if sealed == nil {
			return gateCoded(sddgate.GateCodeKickoffMissing, fmt.Errorf("no se puede registrar %q: el cambio %q no tiene un kickoff sellado con roster de roles; sella el kickoff primero, por ejemplo con `axiom sdd kickoff seal --cwd %s --change %s --execution-style checkpointed`",
				parsed.Gate, parsed.Change, pathquote.Quote(workspaceRoot), pathquote.Quote(parsed.Change)))
		}
		if !gateKeyInRoster(parsed.Gate, roster) {
			// refusal:by-design operator-knowledge: only the operator knows which sealed role they meant to target; the message already lists the complete valid roster, and no runnable command can pick a role for them -- the roster is fixed at kickoff time and this verb never re-seals it
			return gateCoded(sddgate.GateCodeRoleNotInRoster, fmt.Errorf("%q no pertenece al roster sellado de %q (roster: %s)", parsed.Gate, parsed.Change, strings.Join(rosterRoleNames(roster), ", ")))
		}
	}
	return nil
}

// requireGateOpen niega aprobar una compuerta que `axiom sdd status` todavía no proyecta
// (prov:GAT:1): una aprobación es terminal (D-08), y registrada antes de tiempo quedaría latente y
// contaría sola, sobre otro artefacto, en cuanto la compuerta se abriera. El criterio es el del
// estado (sddstatus.GateOpeningFor). Un rechazo no queda latente como aprobación y se admite; un
// cambio sin sellar o `continuous` no tiene compuertas que abrir. Es la última lectura antes de escribir:
// las negativas propias de la cesión, del modo de revisión y de la evidencia conservan su precedencia.
func requireGateOpen(parsed kickoff.GateRecordArgs, changeRoot, workspaceRoot string) error {
	if parsed.Decision != kickoff.DecisionApproved {
		return nil
	}
	opening, err := sddstatus.GateOpeningFor(changeRoot, parsed.Gate)
	if err != nil || !opening.Gated || opening.Open {
		return err
	}
	return gateCoded(sddgate.GateCodeNotOpen, fmt.Errorf("no se puede aprobar la compuerta %q del cambio %q: todavía no está abierta (%s); no se ha escrito nada. Consulta `axiom sdd status %s --cwd %s` y apruébala cuando la proyecte como pendiente",
		parsed.Gate, parsed.Change, opening.Reason, pathquote.ShellWord(parsed.Change), pathquote.Quote(workspaceRoot)))
}
