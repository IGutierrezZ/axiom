package app

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// warnProjectsAboveTarget avisa, sin impedir nada, de los proyectos registrados en
// el hub que quedarán bloqueados con Axiom en version (X.Y.Z): sus órdenes que
// escriben exigen una versión mínima mayor. Un axiom.yaml ilegible se omite; un
// hub ilegible se dice, porque entonces no se ha comprobado nada. El panel muestra
// el mismo texto antes de lanzar la vuelta atrás.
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
		_, _ = fmt.Fprintf(w, "  - %s (%s): axiom.min_version %s\n", p.Name, p.Path, p.Required)
	}
}

func registeredProjectsAboveVersion(version string) ([]hub.MinVersionProject, error) {
	manager, err := hub.NewManager("")
	if err != nil {
		return nil, err
	}
	return manager.ProjectsAboveVersion(version)
}
