package hub

import "github.com/IGutierrezZ/axiom/v3/internal/workspace"

// MinVersionProject es un proyecto registrado cuyo axiom.min_version es mayor que
// una versión de Axiom.
type MinVersionProject struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Required string `json:"required"`
}

// ProjectsAboveVersion devuelve los proyectos registrados que quedarían bloqueados
// con Axiom en version (X.Y.Z): sus órdenes que escriben exigen una versión mínima
// mayor. Un axiom.yaml ilegible se omite; un registro ilegible es un error, porque
// entonces no se ha comprobado nada. Lo usan `axiom upgrade --to` y el panel.
func (m *Manager) ProjectsAboveVersion(version string) ([]MinVersionProject, error) {
	records, err := m.List()
	if err != nil {
		return nil, err
	}
	var projects []MinVersionProject
	for _, record := range records {
		cfg, err := workspace.LoadConfig(record.Path)
		if err != nil {
			continue
		}
		if blocked := cfg.CheckMinVersion(version); blocked != nil {
			projects = append(projects, MinVersionProject{Name: record.Name, Path: record.Path, Required: blocked.Required})
		}
	}
	return projects, nil
}
