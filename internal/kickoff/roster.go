package kickoff

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// ResolveRoster devuelve el elenco de roles de un cambio con la misma regla para la CLI (`role
// list|status|barrier`) y el panel (H-197): lee el kickoff sellado de changeDir, si lo hay, y delega
// la precedencia y la clasificación en multirole.ResolveRoster (D-06), que da la razón al elenco
// sellado sobre design.md. Sin kickoff sellado, el elenco sale de designFile.
func ResolveRoster(changeDir, designFile string, wsConfig *workspace.WorkspaceConfig) (multirole.Roster, error) {
	sealedRoles, err := sealedRosterRoles(changeDir)
	if err != nil {
		return multirole.Roster{}, fmt.Errorf("leer el kickoff sellado: %w", err)
	}
	return multirole.ResolveRoster(sealedRoles, designFile, wsConfig)
}

// sealedRosterRoles convierte los roles de un kickoff sellado en multirole.RoleAssignment. Un cambio
// sin kickoff.yaml (Load devuelve nil, nil) da un elenco vacío, que multirole.ResolveRoster trata
// como «aún sin sellar».
func sealedRosterRoles(changeDir string) ([]multirole.RoleAssignment, error) {
	sealed, err := Load(changeDir)
	if err != nil || sealed == nil {
		return nil, err
	}
	roles := make([]multirole.RoleAssignment, 0, len(sealed.Config.Roles))
	for _, r := range sealed.Config.Roles {
		roles = append(roles, multirole.RoleAssignment{Role: r.Role, GatePolicy: r.GatePolicy})
	}
	return roles, nil
}
