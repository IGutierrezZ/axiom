package uninstall

import (
	"fmt"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

// snapshotPlan copia los destinos del plan en un respaldo nuevo antes de tocar
// nada y devuelve su manifiesto y su carpeta. El manifiesto registra el origen, la
// versión y, en el ámbito workspace, la raíz del proyecto (backup.ProjectRootFor),
// para que `axiom restore` lo restaure aunque el proyecto no cuelgue de home.
func (s *Service) snapshotPlan(p plan) (backup.Manifest, string, error) {
	snapshotDir := filepath.Join(s.backupRoot, s.now().UTC().Format("20060102150405.000000000"))
	manifest, err := s.snapshotter.Create(snapshotDir, p.backupTargets)
	if err != nil {
		return backup.Manifest{}, "", fmt.Errorf("create uninstall snapshot: %w", err)
	}

	manifest.Source = backup.BackupSourceUninstall
	manifest.Description = "pre-uninstall snapshot"
	manifest.CreatedByVersion = s.appVersion
	manifest.ProjectRoot = backup.ProjectRootFor(s.homeDir, s.workspaceDir, p.backupTargets)
	if err := backup.WriteManifest(filepath.Join(snapshotDir, backup.ManifestFilename), manifest); err != nil {
		return backup.Manifest{}, "", fmt.Errorf("write uninstall manifest metadata: %w", err)
	}
	return manifest, snapshotDir, nil
}
