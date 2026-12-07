package cli

import (
	"slices"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

type rollbackRestoreStep struct {
	id           string
	state        *runtimeState
	homeDir      string
	workspaceDir string
	// openCodeConfigDir is the selected OpenCode global config directory. It is a
	// restore root of its own because XDG_CONFIG_HOME can place it outside HOME,
	// while the snapshot still covers managed files under it. Empty when OpenCode
	// is not selected.
	openCodeConfigDir string
}

func (s rollbackRestoreStep) ID() string {
	return s.id
}

func (s rollbackRestoreStep) Run() error {
	return nil
}

func (s rollbackRestoreStep) Rollback() error {
	defer s.state.cleanupRollbackSnapshot()
	manifest := s.state.manifest
	if len(manifest.Entries) == 0 {
		return nil
	}
	return (backup.RestoreService{Roots: s.roots(manifest.OriginalPaths())}).Restore(manifest)
}

// roots devuelve las raíces del rollback de un snapshot con esos destinos: las de
// rollbackRoots más la carpeta de OpenCode del ámbito, salvo que WithConfigRoots ya
// la haya admitido (XDG_CONFIG_HOME fuera de home).
func (s rollbackRestoreStep) roots(targets []string) []string {
	roots := rollbackRoots(s.homeDir, s.workspaceDir, targets)
	if s.openCodeConfigDir != "" && !slices.Contains(roots, s.openCodeConfigDir) {
		roots = append(roots, s.openCodeConfigDir)
	}
	return roots
}

// rollbackRoots returns the directories this install/sync run could
// legitimately have written under, for validating rollback's manifest
// entries against a caller-known root instead of anything the manifest
// itself declares.
//
// homeDir is always included. workspaceDir is included too when set and
// distinct from homeDir: componentInjectionDirScoped resolves most
// component targets there under ScopeWorkspace, while project tools retain
// their cwd independently of agent artifact scope.
// Both values are exactly what backupTargets/syncBackupTargets used to
// compute what this run actually snapshotted, so allowing rollback to
// write within them is not wider than what this run could already do.
//
// backup.MachineRoots añade el directorio de lanzadores de Axiom cuando
// AXIOM_STATE_DIR lo deja fuera de home: el lanzador de OpenCode entra en el
// manifiesto (backupTargets y syncBackupTargets lo incluyen) y, sin esa raíz, un
// install fallido no podría restaurarlo.
//
// backup.WithConfigRoots añade las carpetas de configuración de producto que el
// entorno saca de home (%APPDATA% redirigido, XDG_CONFIG_HOME) cuando algún destino
// del snapshot de esta ejecución cae dentro; targets solo eligen cuáles de esas
// carpetas, derivadas del entorno del proceso, aplican. Es la misma regla que usa
// la restauración por defecto (`axiom restore` y el panel).
func rollbackRoots(homeDir, workspaceDir string, targets []string) []string {
	roots := []string{homeDir}
	if workspaceDir != "" && workspaceDir != homeDir {
		roots = append(roots, workspaceDir)
	}
	roots = append(roots, backup.MachineRoots(homeDir)...)
	return backup.WithConfigRoots(roots, homeDir, targets)
}
