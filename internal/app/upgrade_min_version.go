package app

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// minVersionProject es un proyecto registrado cuyo axiom.min_version es mayor que
// la versión a la que se lleva Axiom.
type minVersionProject struct {
	name, path, required string
}

// warnProjectsAboveTarget avisa, sin impedir nada, de los proyectos registrados en
// el hub que quedarán bloqueados con Axiom en version (X.Y.Z): sus órdenes que
// escriben exigen una versión mínima mayor. Un axiom.yaml ilegible se omite; un
// hub ilegible se dice, porque entonces no se ha comprobado nada.
func warnProjectsAboveTarget(w io.Writer, version string) {
	projects, err := registeredProjectsAboveVersion(version)
	if err != nil {
		_, _ = fmt.Fprintf(w, "Aviso: no se pudo leer el registro de proyectos (%v); no se comprueba su axiom.min_version.\n", err)
		return
	}
	if len(projects) == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "Aviso: con Axiom v%s, estos proyectos registrados exigen una versión mayor y sus órdenes que escriben fallarán hasta que vuelvas a actualizar:\n", version)
	for _, p := range projects {
		_, _ = fmt.Fprintf(w, "  - %s (%s): axiom.min_version %s\n", p.name, p.path, p.required)
	}
}

func registeredProjectsAboveVersion(version string) ([]minVersionProject, error) {
	manager, err := hub.NewManager("")
	if err != nil {
		return nil, err
	}
	records, err := manager.List()
	if err != nil {
		return nil, err
	}
	var projects []minVersionProject
	for _, record := range records {
		cfg, err := workspace.LoadConfig(record.Path)
		if err != nil {
			continue
		}
		if blocked := cfg.CheckMinVersion(version); blocked != nil {
			projects = append(projects, minVersionProject{name: record.Name, path: record.Path, required: blocked.Required})
		}
	}
	return projects, nil
}
