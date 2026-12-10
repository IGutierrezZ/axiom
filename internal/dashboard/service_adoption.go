package dashboard

import (
	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// GetAdoptionStatus calcula el avance de la adopción del legado (RF-ADP-08) con las mismas
// entradas que `axiom archive adopt status`: las rutas de technical_context y, si hay bloque
// `sdd`, `sdd.legacy_sources`. Solo lee; resuelve workspace.Locate en cada llamada, como
// planningRoot.
func (s *Service) GetAdoptionStatus() (adoption.Status, error) {
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		return adoption.Status{}, err
	}
	opts := adoption.StatusOptions{ContextPaths: loc.Declarations.TechnicalContext.DeclaredPaths()}
	if loc.Declarations.SDD != nil {
		opts.LegacySources = loc.Declarations.SDD.LegacySources
	}
	return adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)
}
