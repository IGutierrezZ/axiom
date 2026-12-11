package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// pendingRolesOf devuelve, en el orden de assignedRoles, los roles de un cambio activo con design
// que aún tienen trabajo (ODD-2.1 y ODD-2.2): sin fichero de tareas, con tareas pendientes o,
// según el flujo, sin cerrar.
//
//   - Con paradas (checkpointed), el rol se cierra con su compuerta `role-apply:<rol>` aprobada. La
//     verificación por rol es informativa: con la compuerta aprobada no se exige
//     `verify-report.<rol>.md` (H-147).
//   - Sin paradas, en un cambio con varios roles (o con un rol que no comparte `tasks.md`), el rol
//     se cierra con su `verify-report.<rol>.md` con `verdict: pass`.
//
// roleTaskFiles son los `tasks.<rol>.md` encontrados en path; k es el kickoff sellado, o nil.
func pendingRolesOf(path string, assignedRoles []string, roleTaskFiles map[string]string, k *kickoff.Kickoff) []string {
	ledger, _ := kickoff.LoadGates(path)
	checkpointed := k != nil && k.Config.ExecutionStyle == kickoff.ExecutionCheckpointed
	needsVerify := len(assignedRoles) > 1 || (len(assignedRoles) == 1 && !multirole.UsesSharedTaskFiles(assignedRoles[0]))

	var pending []string
	for _, role := range assignedRoles {
		rolePending := roleTasksPending(path, role, roleTaskFiles)
		switch {
		case checkpointed:
			if !roleApplyApproved(ledger, role) {
				rolePending = true
			}
		case needsVerify:
			if !roleVerifyPassed(path, role) {
				rolePending = true
			}
		}
		if rolePending {
			pending = append(pending, role)
		}
	}
	return pending
}

// roleTasksPending dice si el rol no tiene fichero de tareas o le quedan tareas (o no tiene ninguna).
// Un rol que comparte `tasks.md` lo usa cuando no tiene `tasks.<rol>.md`.
func roleTasksPending(path, role string, roleTaskFiles map[string]string) bool {
	tFile, ok := roleTaskFiles[role]
	if !ok && multirole.UsesSharedTaskFiles(role) && fileExists(filepath.Join(path, "tasks.md")) {
		tFile, ok = filepath.Join(path, "tasks.md"), true
	}
	if !ok {
		return true
	}
	data, err := os.ReadFile(tFile)
	if err != nil {
		return false
	}
	prog := multirole.CountTasks(string(data))
	return prog.Pending > 0 || prog.Total == 0
}

// roleApplyApproved dice si la última decisión de la compuerta `role-apply:<rol>` es una aprobación.
func roleApplyApproved(ledger kickoff.GateLedger, role string) bool {
	gate := kickoff.RoleApplyGate(role)
	for i := len(ledger.Records) - 1; i >= 0; i-- {
		if ledger.Records[i].Gate == gate {
			return ledger.Records[i].Decision == kickoff.DecisionApproved
		}
	}
	return false
}

// roleVerifyPassed dice si `verify-report.<rol>.md` existe y dice `verdict: pass`.
// Un informe presente pero ilegible no marca el rol como pendiente.
func roleVerifyPassed(path, role string) bool {
	vFile := filepath.Join(path, fmt.Sprintf("verify-report.%s.md", role))
	if !fileExists(vFile) {
		return false
	}
	data, err := os.ReadFile(vFile)
	if err != nil {
		return true
	}
	return strings.Contains(strings.ToLower(string(data)), "verdict: pass")
}
