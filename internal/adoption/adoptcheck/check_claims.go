package adoptcheck

import (
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// checkAlreadyAdopted aplica la regla `unit_already_adopted` (RF-ADP-03): una unidad del
// inventario que otro cambio, activo o archivado, cita en un `Origen:` o descarta en su
// `adoption.md`, o que la spec viva cita en un `Origen:`, no se adopta de nuevo. Emite un
// fallo por unidad que nombra a todos los reclamantes. El propio cambio se excluye y el
// inventario de otro cambio no reclama nada. Sin inventario no se evalúa.
func (c *checker) checkAlreadyAdopted() error {
	if c.inv == nil {
		return nil
	}
	claims, err := adoption.ReadClaims(c.loc.PlanningHome, adoption.ClaimOptions{IncludeActive: true, ExcludeChange: c.change})
	if err != nil {
		return err
	}
	byUnit := map[string][]adoption.Claim{}
	for _, claim := range claims {
		key := unitKey(claim.Path, claim.Anchor)
		byUnit[key] = append(byUnit[key], claim)
	}
	for _, src := range c.inv.Sources {
		for _, u := range src.Units {
			key := unitKey(src.Path, u.Anchor)
			claimed := byUnit[key]
			if len(claimed) == 0 {
				continue
			}
			parts := make([]string, len(claimed))
			for i, claim := range claimed {
				parts[i] = describeClaim(claim)
			}
			c.fail(RuleUnitAlreadyAdopted, key,
				"la unidad ya está adoptada por otro cambio: %s; acota el alcance a las secciones pendientes con `axiom archive adopt scan --change %s --source <documento>#<ancla>` (consulta `axiom archive adopt status`)",
				strings.Join(parts, "; "), pathquote.ShellWord(c.change))
		}
	}
	return nil
}

// describeClaim redacta quién reclama una unidad y cómo: el cambio y su estado, y el origen
// (capacidad y requisito o entrada) o el descarte (con su motivo).
func describeClaim(claim adoption.Claim) string {
	who := "la spec viva"
	if claim.Change != "" {
		state := "activo"
		if claim.Archived {
			state = "archivado"
		}
		who = fmt.Sprintf("el cambio %s (%s)", claim.Change, state)
	}
	if claim.Kind == adoption.ClaimDiscard {
		reason := ""
		if claim.Reason != "" {
			reason = ": " + claim.Reason
		}
		return fmt.Sprintf("%s la descarta en su adoption.md%s", who, reason)
	}
	if claim.Document != "" {
		return fmt.Sprintf("%s la cita en un `Origen:` (capacidad `%s`, entrada «%s» de `%s`)", who, claim.Capability, claim.Requirement, claim.Document)
	}
	return fmt.Sprintf("%s la cita en un `Origen:` (capacidad `%s`, requisito «%s»)", who, claim.Capability, claim.Requirement)
}
