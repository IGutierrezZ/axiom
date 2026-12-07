package cli

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

// newPrepareBackupStep construye el paso que copia los destinos de un install o un
// sync en un respaldo nuevo bajo backupRoot antes de escribir nada.
func newPrepareBackupStep(homeDir, workspaceDir, backupRoot string, targets []string, targetErr error, state *runtimeState, source backup.BackupSource, description string) prepareBackupStep {
	return prepareBackupStep{
		id:           "prepare:backup-snapshot",
		snapshotter:  backup.NewSnapshotter(),
		snapshotDir:  filepath.Join(backupRoot, time.Now().UTC().Format("20060102150405.000000000")),
		targets:      targets,
		targetErr:    targetErr,
		state:        state,
		backupRoot:   backupRoot,
		source:       source,
		description:  description,
		appVersion:   AppVersion,
		homeDir:      homeDir,
		workspaceDir: workspaceDir,
	}
}

type prepareBackupStep struct {
	id          string
	snapshotter backup.Snapshotter
	snapshotDir string
	targets     []string
	targetErr   error
	state       *runtimeState

	// backupRoot is the parent directory of all backup snapshots.
	// When set, deduplication (DuplicateManifest) and retention pruning (Prune) are
	// enabled. When empty, both are skipped (backward-compatible default).
	backupRoot string

	// source and description are optional metadata written into the manifest.
	// When set, they help users identify what created the backup.
	source      backup.BackupSource
	description string

	// appVersion is the axiom version that created this backup.
	// When set, it is written into the manifest as CreatedByVersion.
	appVersion string

	// homeDir y workspaceDir son los de esta ejecución: con ellos el manifiesto
	// registra la raíz del proyecto (backup.ProjectRootFor) cuando algún destino cae
	// en un proyecto distinto de home, para que `axiom restore` y el panel puedan
	// restaurarlo desde cualquier directorio.
	homeDir      string
	workspaceDir string
}

func (s prepareBackupStep) ID() string {
	return s.id
}

func manifestTargetsMatch(manifest backup.Manifest, targets []string) bool {
	current := make(map[string]struct{}, len(targets))
	for _, target := range targets {
		current[filepath.Clean(target)] = struct{}{}
	}
	historical := make(map[string]struct{}, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		historical[entry.OriginalPath] = struct{}{}
	}
	if len(current) != len(historical) {
		return false
	}
	for target := range current {
		if _, ok := historical[target]; !ok {
			return false
		}
	}
	return true
}

func (s prepareBackupStep) Run() error {
	if s.targetErr != nil {
		return fmt.Errorf("resolve backup targets: %w", s.targetErr)
	}
	// Deduplication: skip snapshot creation when content is identical to the
	// most recent backup. Only active when backupRoot is set.
	if s.backupRoot != "" {
		checksum, err := backup.ComputeChecksum(s.targets)
		if err == nil && checksum != "" {
			if manifest, duplicate, dupErr := backup.DuplicateManifest(s.backupRoot, checksum); dupErr != nil {
				log.Printf("backup: check duplicate: %v", dupErr)
			} else if duplicate && manifestTargetsMatch(manifest, s.targets) {
				rollbackDir, err := os.MkdirTemp("", "axiom-rollback-*")
				if err != nil {
					return fmt.Errorf("create transaction snapshot directory: %w", err)
				}
				manifest, err := s.snapshotter.Create(rollbackDir, s.targets)
				if err != nil {
					_ = os.RemoveAll(rollbackDir)
					return fmt.Errorf("create transaction snapshot: %w", err)
				}
				s.state.manifest = manifest
				s.state.rollbackSnapshotDir = rollbackDir
				return nil
			}
		}
	}

	manifest, err := s.snapshotter.Create(s.snapshotDir, s.targets)
	if err != nil {
		return fmt.Errorf("create backup snapshot: %w", err)
	}

	// Annotate with source metadata, version and project root when provided, then
	// re-write. FileCount is already populated by Snapshotter.Create.
	manifest.ProjectRoot = backup.ProjectRootFor(s.homeDir, s.workspaceDir, s.targets)
	if s.source != "" || s.appVersion != "" || manifest.ProjectRoot != "" {
		manifest.Source = s.source
		manifest.Description = s.description
		manifest.CreatedByVersion = s.appVersion
		manifestPath := filepath.Join(s.snapshotDir, backup.ManifestFilename)
		if err := backup.WriteManifest(manifestPath, manifest); err != nil {
			// Non-fatal: metadata annotation failed but the snapshot is intact.
			// The backup is still usable: restore works from the project or with
			// home-only entries. We lose the label and the recorded project root.
			log.Printf("backup: annotate manifest: %v", err)
		}
	}

	s.state.manifest = manifest
	s.state.createdBackupDir = s.snapshotDir

	// Retention pruning: remove oldest unpinned backups beyond the limit.
	// Non-fatal: a prune failure must not prevent the install/sync from succeeding.
	if s.backupRoot != "" {
		if _, pruneErr := backup.Prune(s.backupRoot, backup.DefaultRetentionCount); pruneErr != nil {
			log.Printf("backup: prune: %v", pruneErr)
		}
	}

	return nil
}
