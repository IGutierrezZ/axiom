package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

// TestRestoreOfAWorkspaceBackupOutsideHomeFromAnotherDirectory: un install o sync
// de ámbito workspace con el proyecto fuera de home registra la raíz del proyecto
// en el manifiesto, y `axiom restore <id>` lo restaura aunque corra en otro
// directorio, como el botón de restaurar del panel (que llama a RunRestore).
func TestRestoreOfAWorkspaceBackupOutsideHomeFromAnotherDirectory(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	project := filepath.Join(base, "project")
	restoreHomeDir(t, home)
	homeFile := filepath.Join(home, ".claude.json")
	settings := filepath.Join(project, ".claude", "settings.json")
	for _, path := range []string{homeFile, settings} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	backupRoot := backup.BackupRootFor(home)
	snapshotDir := filepath.Join(backupRoot, "20261207000000.000000000")
	step := prepareBackupStep{
		id:           "prepare:backup-snapshot",
		snapshotter:  backup.NewSnapshotter(),
		snapshotDir:  snapshotDir,
		targets:      []string{homeFile, settings},
		state:        &runtimeState{},
		backupRoot:   backupRoot,
		source:       backup.BackupSourceInstall,
		description:  "pre-install snapshot",
		appVersion:   "dev",
		homeDir:      home,
		workspaceDir: project,
	}
	if err := step.Run(); err != nil {
		t.Fatalf("prepareBackupStep.Run() = %v", err)
	}
	manifest, err := backup.ReadManifest(filepath.Join(snapshotDir, backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.ProjectRoot != project {
		t.Fatalf("project_root = %q, want %q", manifest.ProjectRoot, project)
	}

	for _, path := range []string{homeFile, settings} {
		if err := os.WriteFile(path, []byte("modificado\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(t.TempDir())
	var out strings.Builder
	if err := RunRestore([]string{manifest.ID, "--yes"}, &out); err != nil {
		t.Fatalf("RunRestore() = %v\n%s", err, out.String())
	}
	for _, path := range []string{homeFile, settings} {
		if got, err := os.ReadFile(path); err != nil || string(got) != "original\n" {
			t.Fatalf("%s tras el restore = %q, %v; want el original", path, got, err)
		}
	}
}

// TestPrepareBackupStepRecordsNoProjectRootWhenEverythingIsInHome: sin destinos en
// un proyecto distinto de home el manifiesto no registra raíz de proyecto.
func TestPrepareBackupStepRecordsNoProjectRootWhenEverythingIsInHome(t *testing.T) {
	home := t.TempDir()
	homeFile := filepath.Join(home, ".claude.json")
	if err := os.WriteFile(homeFile, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshotDir := filepath.Join(backup.BackupRootFor(home), "20261207000000.000000000")
	step := prepareBackupStep{
		id:           "prepare:backup-snapshot",
		snapshotter:  backup.NewSnapshotter(),
		snapshotDir:  snapshotDir,
		targets:      []string{homeFile},
		state:        &runtimeState{},
		source:       backup.BackupSourceSync,
		homeDir:      home,
		workspaceDir: home,
	}
	if err := step.Run(); err != nil {
		t.Fatalf("prepareBackupStep.Run() = %v", err)
	}
	manifest, err := backup.ReadManifest(filepath.Join(snapshotDir, backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.ProjectRoot != "" {
		t.Fatalf("project_root = %q, want vacío", manifest.ProjectRoot)
	}
}
