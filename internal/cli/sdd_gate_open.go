package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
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
// (RF-GAT-35): una aprobación es terminal (D-08), y registrada antes de tiempo quedaría latente y
// contaría sola, sobre otro artefacto, en cuanto la compuerta se abriera. El criterio es el del
// estado (sddstatus.GateOpeningFor). Un rechazo no queda latente como aprobación y se admite; un
// cambio sin sellar o `continuous` no tiene compuertas que abrir. Es la última lectura antes de escribir:
// las negativas propias de la cesión, del modo de revisión y de la evidencia conservan su precedencia.
func requireGateOpen(parsed kickoff.GateRecordArgs, loc workspace.Location, changeRoot, workspaceRoot string) error {
	if parsed.Decision != kickoff.DecisionApproved {
		return nil
	}
	opening, err := sddstatus.GateOpeningFor(changeRoot, loc.Master, parsed.Gate)
	if err != nil || !opening.Gated || opening.Open {
		return err
	}
	return gateCoded(sddgate.GateCodeNotOpen, fmt.Errorf("no se puede aprobar la compuerta %q del cambio %q: todavía no está abierta (%s); no se ha escrito nada. Consulta `axiom sdd status %s --cwd %s` y apruébala cuando la proyecte como pendiente",
		parsed.Gate, parsed.Change, opening.Reason, pathquote.ShellWord(parsed.Change), pathquote.Quote(workspaceRoot)))
}

// gateNoticeContextDelta es la fuente del aviso de RF-GAT-36 y gateContextWarnings su sumidero.
const gateNoticeContextDelta = "context_delta"

var gateContextWarnings io.Writer = os.Stderr

// gateActor es el actor del registro: --actor o, sin él, la identidad git de la raíz del workspace;
// sin identidad completa se conserva "cli" y el aviso se emite solo si el registro llega a escribirse.
func gateActor(actor, workspaceRoot string) (string, string) {
	if actor != "" {
		return actor, ""
	}
	return defaultActor(workspaceRoot, gateActorTarget)
}

// designContextNotice es el aviso de RF-GAT-36 al aprobar design sin el delta de contexto que el
// contexto técnico mantenido exige (RF-GAT-03, RF-CTX-11). Es informativo: nunca impide registrar.
func designContextNotice(parsed kickoff.GateRecordArgs, loc workspace.Location, changeRoot string) string {
	if parsed.Gate != kickoff.GateDesign || parsed.Decision != kickoff.DecisionApproved {
		return ""
	}
	delta, missing := sddstatus.MissingContextDelta(loc, changeRoot)
	if !missing {
		return ""
	}
	return fmt.Sprintf("se ha aprobado la compuerta design sin el delta de contexto %s: regístralo con el impacto previsto o «Sin impacto: <motivo>»; el archivo lo exigirá (RF-CTX-11)", pathquote.Quote(delta))
}
