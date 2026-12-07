package backup

import (
	"os"
	"path/filepath"
)

// ListManifests devuelve los manifiestos de todas las raíces de respaldo del HOME del usuario,
// del más reciente al más antiguo, con su origen resuelto. Lo usan `axiom backup` y el panel.
func ListManifests() []Manifest {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	roots := BackupRoots(homeDir)

	manifests := make([]Manifest, 0)

	for _, backupRoot := range roots {
		entries, err := os.ReadDir(backupRoot)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			manifestPath := filepath.Join(backupRoot, entry.Name(), ManifestFilename)
			manifest, err := ReadManifest(manifestPath)
			if err != nil {
				continue
			}
			manifest.Origin = BackupOriginForRoot(homeDir, backupRoot)
			manifests = append(manifests, manifest)
		}
	}

	// Sort by creation time (newest first) — the IDs are timestamps.
	for i := 0; i < len(manifests); i++ {
		for j := i + 1; j < len(manifests); j++ {
			if manifests[j].CreatedAt.After(manifests[i].CreatedAt) {
				manifests[i], manifests[j] = manifests[j], manifests[i]
			}
		}
	}

	return manifests
}
