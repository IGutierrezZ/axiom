package cli

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// legacyRequirementIDs lee los identificadores de los requisitos del legado aún no adoptado
// que declara `sdd.legacy_sources` (H-24), para que la numeración de `archive integrate` y
// `sdd archive-integrate` los salte. Sin la clave no lee nada. Un origen que no existe o no
// se puede recorrer falla cerrado: ignorarlo volvería a repetir los números del legado.
func legacyRequirementIDs(loc workspace.Location, pattern reqid.Pattern) ([]string, error) {
	if loc.Declarations.SDD == nil || len(loc.Declarations.SDD.LegacySources) == 0 {
		return nil, nil
	}
	ids, err := adoption.LegacyIDs(loc.WorkspaceRoot, loc.Declarations.SDD.LegacySources, pattern)
	if err != nil {
		return nil, fmt.Errorf("los requisitos del legado declarados en sdd.legacy_sources (axiom.yaml) no se pueden leer: %w; corrige esa ruta en sdd.legacy_sources, o retírala de la lista si esa área ya se adoptó", err)
	}
	return ids, nil
}
