package dashboard

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// GetBackups retorna los respaldos existentes registrados en el sistema.
func (s *Service) GetBackups() ([]BackupItem, error) {
	manifests := backup.ListManifests()
	items := make([]BackupItem, 0, len(manifests))
	for _, m := range manifests {
		files := make([]string, 0, len(m.Entries))
		for _, e := range m.Entries {
			if e.SnapshotPath != "" {
				files = append(files, e.OriginalPath)
			}
		}
		items = append(items, BackupItem{
			Name:        m.ID,
			Created:     m.CreatedAt.Format(time.RFC3339),
			Description: m.Description,
			Pinned:      m.Pinned,
			Source:      string(m.Source),
			Files:       files,
			SizeBytes:   backupSizeBytes(m.RootDir),
		})
	}
	return items, nil
}

// backupSizeBytes suma el tamaño de los ficheros regulares bajo la carpeta de un
// respaldo, comprimido o no. El manifiesto no guarda el tamaño, así que se calcula
// al listar; la retención limita cuántos respaldos hay. Si la carpeta no existe o
// no se puede leer, devuelve 0 y el campo se omite del JSON.
func backupSizeBytes(root string) int64 {
	if root == "" {
		return 0
	}
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// CreateBackup genera un snapshot de respaldo bajo demanda. Se guarda con origen manual y
// fijado (RF-UIP-03): la rotación que hacen install, sync y upgrade no lo borra hasta que el
// usuario lo suelte.
func (s *Service) CreateBackup(description string) (*BackupItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("obtener directorio de usuario: %w", err)
	}
	backupRoot := backup.BackupRootFor(home)
	_ = os.MkdirAll(backupRoot, 0o755)

	snapshotID := time.Now().UTC().Format("20060102150405.000000000")
	snapshotDir := filepath.Join(backupRoot, snapshotID)

	targets := []string{}
	axiomDir := system.AxiomDir(home)
	if fileExists(axiomDir) || dirExists(axiomDir) {
		targets = append(targets, axiomDir)
	}
	opencodeDir := filepath.Join(home, ".config", "opencode")
	if fileExists(opencodeDir) || dirExists(opencodeDir) {
		targets = append(targets, opencodeDir)
	}
	curWs := s.getRootPath()
	// El axiom.yaml efectivo: en la maestra de un multirepo, el del repositorio de specs (H-61). Se
	// respalda también cuando no se puede cargar.
	if loc, _, _ := s.effectiveConfig(); loc.ConfigPath != "" && fileExists(loc.ConfigPath) {
		targets = append(targets, loc.ConfigPath)
	}

	snap := backup.NewSnapshotter()
	manifest, err := snap.Create(snapshotDir, targets)
	if err != nil {
		return nil, fmt.Errorf("crear snapshot: %w", err)
	}
	manifest.Description = description
	manifest.Source = backup.BackupSourceManual
	manifest.ProjectRoot = backup.ProjectRootFor(home, curWs, targets)
	manifest.Pinned = true
	if err := backup.WriteManifest(filepath.Join(snapshotDir, backup.ManifestFilename), manifest); err != nil {
		return nil, fmt.Errorf("fijar el respaldo %s: %w", manifest.ID, err)
	}

	return &BackupItem{
		Name:        manifest.ID,
		Created:     manifest.CreatedAt.Format(time.RFC3339),
		Description: manifest.Description,
		Pinned:      manifest.Pinned,
		Source:      string(manifest.Source),
	}, nil
}

// SetBackupPinned fija o suelta un respaldo de la raíz de respaldos por su identificador. Un
// respaldo que no existe devuelve backup.ErrBackupNotFound.
func (s *Service) SetBackupPinned(name string, pinned bool) (*BackupItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("obtener directorio de usuario: %w", err)
	}
	m, err := backup.SetPinned(backup.BackupRootFor(home), name, pinned)
	if err != nil {
		return nil, err
	}
	return &BackupItem{
		Name:        m.ID,
		Created:     m.CreatedAt.Format(time.RFC3339),
		Description: m.Description,
		Pinned:      m.Pinned,
		Source:      string(m.Source),
	}, nil
}

// RestoreBackup restaura un respaldo previo por su ID. El ID se pasa como argumento posicional de
// `axiom restore`: uno que empiece por guion se leería como bandera, así que se rechaza antes.
func (s *Service) RestoreBackup(name string) (*EcosystemActionResponse, error) {
	if err := pathsafe.Component(name); err != nil || strings.HasPrefix(name, "-") {
		if err == nil {
			err = fmt.Errorf("%w %q: empieza por guion", pathsafe.ErrInvalidComponent, name)
		}
		return &EcosystemActionResponse{
			Success: false,
			Action:  "restore",
			Message: "Identificador de respaldo no válido",
			Error:   err.Error(),
		}, nil
	}
	var buf bytes.Buffer
	err := runRestore([]string{name, "--yes"}, &buf)
	rawOut := strings.TrimSpace(buf.String())
	var lines []string
	if rawOut != "" {
		lines = strings.Split(rawOut, "\n")
	}
	if err != nil {
		return &EcosystemActionResponse{
			Success: false,
			Action:  "restore",
			Message: fmt.Sprintf("Error restaurando respaldo %s", name),
			Error:   err.Error(),
			Output:  lines,
		}, nil
	}
	return &EcosystemActionResponse{
		Success: true,
		Action:  "restore",
		Message: fmt.Sprintf("Respaldo %s restaurado correctamente", name),
		Output:  lines,
	}, nil
}
