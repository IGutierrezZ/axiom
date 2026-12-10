package main

import (
	"fmt"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// validationTarget devuelve la carpeta maestra contra la que `workspace validate`
// evalúa las rutas, el axiom.yaml que carga y los avisos de la resolución.
//
// `--path` conserva su papel de carpeta maestra (RF-PLH-13, D-15) salvo en dos casos
// en que la maestra es otra y la resolución la conoce, como en `doctor`:
//   - `--path` tiene un axiom.yaml propio cuya maestra deducida es otra carpeta: el
//     repositorio de especificaciones de un multirepo, donde vive axiom.yaml (H-104).
//     Se valida contra la maestra que deduce workspace.LocateAt(--path).
//   - `--path` no tiene marcador propio y está en un worktree enlazado, por ejemplo el
//     de un repositorio de código de un multirepo creado fuera de la carpeta maestra:
//     se toman la maestra y la configuración de workspace.Locate(--path), de modo que
//     los repositorios de los roles no se reportan como inexistentes solo porque el
//     worktree esté fuera de ella.
//
// LocateAt, que evalúa únicamente el directorio dado, no cambia; cualquier error de
// resolución deja el comportamiento de siempre.
func validationTarget(baseDir string) (master, configFile string, notes []string) {
	master, configFile = baseDir, filepath.Join(baseDir, workspace.DefaultConfigFilename)
	own, ownErr := workspace.LocateAt(baseDir)
	if ownErr == nil && own.Origin == workspace.OriginConfig && own.Config != nil &&
		!pathidentity.SameDirectory(own.Master, baseDir) {
		note := fmt.Sprintf("%s es el repositorio de especificaciones: se valida contra la carpeta maestra %s que deduce su axiom.yaml.",
			pathquote.Quote(baseDir), pathquote.Quote(own.Master))
		return own.Master, own.ConfigPath, append([]string{note}, own.Notes...)
	}
	if gitcommon.LinkedWorktreeRoot(baseDir) == "" {
		return master, configFile, nil
	}
	if ownErr != nil || own.Origin != workspace.OriginStart {
		return master, configFile, nil
	}
	loc, err := workspace.Locate(baseDir)
	if err != nil || loc.Origin == workspace.OriginStart {
		return master, configFile, nil
	}
	master = loc.Master
	configFile = loc.ConfigPath
	if configFile == "" {
		configFile = filepath.Join(master, workspace.DefaultConfigFilename)
	}
	return master, configFile, loc.Notes
}
