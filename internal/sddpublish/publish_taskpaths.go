package sddpublish

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// taskPathsNotPortable niega publicar un cambio de un multirepo cuyas tareas nombran rutas con `..`
// o absolutas (H-177): dependen de dónde está cada carpeta en una máquina y no deben llegar a la spec
// del equipo. Lo comprueba antes de cualquier operación de git, así que no escribe nada. Fuera de un
// multirepo, o sin la carpeta del cambio, devuelve nil.
func taskPathsNotPortable(location workspace.Location, change string) *Refusal {
	if location.Config == nil || location.Config.Workspace.Topology != workspace.TopologyMultirepo {
		return nil
	}
	changeDir := filepath.Join(location.PlanningHome, "changes", change)
	plans, _ := filepath.Glob(filepath.Join(changeDir, "tasks.*.md"))
	plans = append([]string{filepath.Join(changeDir, "tasks.md")}, plans...)
	var files, paths []string
	for _, plan := range plans {
		data, err := os.ReadFile(plan)
		if err != nil {
			continue
		}
		if found := sddstatus.NonPortableTaskPaths(string(data)); len(found) != 0 {
			files = append(files, filepath.Base(plan))
			paths = append(paths, found...)
		}
	}
	if len(paths) == 0 {
		return nil
	}
	return refuse(CodeTaskPathsNotPortable,
		fmt.Sprintf("%s nombra rutas que no son portables en un multirepo: `%s`; no se ha escrito nada", strings.Join(files, ", "), strings.Join(paths, "`, `")),
		"reescribe cada ruta de código empezando por el nombre del repositorio declarado en axiom.yaml (por ejemplo `web-app/src/...`), sin `..` ni rutas absolutas, también en las marcadas (read-only), y repite la orden",
		map[string]any{"files": files, "paths": paths})
}
