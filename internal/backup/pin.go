package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrBackupNotFound identifica un respaldo que no existe en la raíz de respaldos.
var ErrBackupNotFound = errors.New("respaldo no encontrado")

// SetPinned fija o suelta el respaldo con identificador id dentro de backupDir y devuelve su
// manifiesto actualizado. Un respaldo fijado no cuenta para la retención y Prune nunca lo borra.
//
// El respaldo se busca por el id de su manifiesto entre las carpetas de backupDir: nunca se
// compone una ruta con id ni se usa el root_dir del manifiesto, así que un identificador con
// separadores o «..» no sale de la raíz. Solo se reescribe el manifiesto, en la ruta de la que
// se leyó; los ficheros del respaldo no se tocan.
func SetPinned(backupDir, id string, pinned bool) (Manifest, error) {
	if id == "" {
		return Manifest{}, fmt.Errorf("%w: identificador vacío", ErrBackupNotFound)
	}
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return Manifest{}, fmt.Errorf("%w: %s", ErrBackupNotFound, id)
		}
		return Manifest{}, fmt.Errorf("list backup dir %q: %w", backupDir, err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(backupDir, e.Name(), ManifestFilename)
		m, err := ReadManifest(path)
		if err != nil || m.ID != id {
			continue
		}
		if m.Pinned == pinned {
			return m, nil
		}
		m.Pinned = pinned
		if err := WriteManifest(path, m); err != nil {
			return Manifest{}, err
		}
		return m, nil
	}
	return Manifest{}, fmt.Errorf("%w: %s", ErrBackupNotFound, id)
}
