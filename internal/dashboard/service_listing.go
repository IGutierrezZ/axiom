package dashboard

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Listados que agregan los cambios de los worktrees registrados y los pendientes de archivar (INC-25,
// RF-WEB-11 y RF-BRA-21, design D-16, D-17 y D-20). El dashboard no reimplementa ni la lectura del
// registro local ni la precedencia ni la evaluación de pendientes: las toma de engine.RegisteredChanges
// y engine.PendingArchive, los mismos que usan `axiom sdd status` y `axiom branch status`.

// incrementLocation es dónde vive un incremento y de dónde se leen sus artefactos. WorktreePath y
// Branch solo están cuando el cambio se lee de un worktree registrado y no del checkout principal.
type incrementLocation struct {
	path         string
	kind         string // "active" o "archived"
	worktreePath string
	branch       string
}

// registeredIncrements devuelve, por nombre, el cambio activo que gana la precedencia entre los de los
// worktrees registrados (RF-WEB-11, D-16): el del worktree de archivado antes que el del worktree del
// cambio. Solo cuentan los worktrees que tienen la carpeta del cambio. Los avisos son los del motor
// (worktree desaparecido, registro ilegible). La agregación es la del motor, la misma que usa la TUI.
func registeredIncrements(loc workspace.Location) (map[string]engine.RegisteredChange, []string) {
	return engine.Default().RegisteredChangesByName(context.Background(), loc)
}

// locateIncrement busca el incremento por nombre: primero el cambio activo de un worktree registrado
// (prevalece sobre el del checkout principal), después el activo del checkout principal, el archivado
// exacto y, por último, el archivado cuyo nombre sin fecha es el pedido o empieza por él seguido de
// guion (ej. `inc-01` en `2026-09-14-inc-01-algo`). Un nombre que no sea un único componente de ruta
// se rechaza con pathsafe.ErrInvalidComponent antes de componer ninguna ruta, y varias candidatas
// archivadas son un error que las nombra. Un fallo de Locate se propaga tal cual, con su causa y su
// continuación.
func (s *Service) locateIncrement(name string) (incrementLocation, error) {
	if err := pathsafe.Component(name); err != nil {
		return incrementLocation{}, err
	}
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		return incrementLocation{}, err
	}
	root := loc.PlanningHome

	// 1. Cambio activo en un worktree registrado
	registered, _ := registeredIncrements(loc)
	if change, ok := registered[name]; ok {
		return incrementLocation{path: change.ChangeRoot, kind: "active", worktreePath: change.WorktreeRoot, branch: change.Branch}, nil
	}

	// 2. Probar en activos
	activePath := filepath.Join(root, "changes", name)
	if dirExists(activePath) {
		return incrementLocation{path: activePath, kind: "active"}, nil
	}

	// 3. Probar en archivados exacto
	archivePath := filepath.Join(root, "changes", "archive", name)
	if dirExists(archivePath) {
		return incrementLocation{path: archivePath, kind: "archived"}, nil
	}

	// 4. Probar en archivados por el nombre sin fecha
	archiveDir := filepath.Join(root, "changes", "archive")
	var candidates []string
	if entries, err := os.ReadDir(archiveDir); err == nil {
		for _, e := range entries {
			if e.IsDir() && archivedNameMatches(e.Name(), name) {
				candidates = append(candidates, e.Name())
			}
		}
	}
	switch len(candidates) {
	case 0:
		return incrementLocation{}, fmt.Errorf("incremento '%s' no encontrado", name)
	case 1:
		return incrementLocation{path: filepath.Join(archiveDir, candidates[0]), kind: "archived"}, nil
	default:
		return incrementLocation{}, fmt.Errorf("el nombre '%s' es ambiguo entre varios incrementos archivados (%s): usa el nombre completo",
			name, strings.Join(candidates, ", "))
	}
}

// archivedDatePrefix es el prefijo de fecha que el archivado antepone al nombre del cambio.
var archivedDatePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

// archivedNameMatches dice si la carpeta archivada dir corresponde al nombre pedido: su nombre sin
// la fecha del archivado es name, o empieza por name seguido de guion.
func archivedNameMatches(dir, name string) bool {
	rest := archivedDatePrefix.ReplaceAllString(dir, "")
	return rest == name || strings.HasPrefix(rest, name+"-")
}

// pendingArchiveNote es el aviso de los cambios pendientes de archivar (RF-BRA-21): nombra cada uno con
// la orden que lo archiva. Es informativo, no un error.
func pendingArchiveNote(pending []branch.PendingChange) string {
	items := make([]string, 0, len(pending))
	for _, change := range pending {
		items = append(items, fmt.Sprintf("%s (%s)", change.Change, change.Continuation))
	}
	return fmt.Sprintf("cambios pendientes de archivar (%d): %s", len(pending), strings.Join(items, "; "))
}
