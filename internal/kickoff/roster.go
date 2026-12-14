package kickoff

import (
	"fmt"
	"strings"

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
	roster, err := multirole.ResolveRoster(sealedRoles, designFile, wsConfig)
	if err == nil {
		withDeclaredRoles(roster.Roles, wsConfig)
	}
	return roster, err
}

// withDeclaredRoles completa el nombre y los repositorios de cada rol con lo que declara axiom.yaml
// (H-206): el kickoff sellado solo guarda el rol y su política, así que sin esto la CLI y el panel
// no podían nombrar los repositorios del rol. Lo que ya trae el rol (design.md) se respeta.
func withDeclaredRoles(roles []multirole.RoleAssignment, wsConfig *workspace.WorkspaceConfig) {
	if wsConfig == nil {
		return
	}
	for i := range roles {
		for key, declared := range wsConfig.Roles {
			if !strings.EqualFold(key, roles[i].Role) {
				continue
			}
			if roles[i].Name == "" {
				roles[i].Name = declared.Name
			}
			if len(roles[i].Repositories) == 0 {
				for _, repository := range declared.Repositories {
					roles[i].Repositories = append(roles[i].Repositories, repository.Path)
				}
			}
			break
		}
	}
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
