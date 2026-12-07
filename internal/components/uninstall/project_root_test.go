package uninstall

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

// TestWorkspaceUninstallRecordsTheProjectRootInItsBackup: el respaldo de una
// desinstalación de ámbito workspace registra la raíz del proyecto, para que
// `axiom restore` lo restaure aunque el proyecto no cuelgue de home.
func TestWorkspaceUninstallRecordsTheProjectRootInItsBackup(t *testing.T) {
	home := t.TempDir()
	workspace := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	mcpPath := filepath.Join(workspace, ".mcp.json")
	if err := os.WriteFile(mcpPath, []byte(`{"mcpServers":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	svc, err := NewScopedService(home, workspace, "dev", Options{Scope: ScopeWorkspace})
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.executePlan(plan{backupTargets: []string{mcpPath}}, nil)
	if err != nil {
		t.Fatalf("executePlan() = %v", err)
	}
	if result.Manifest.ProjectRoot != workspace {
		t.Fatalf("Result.Manifest.ProjectRoot = %q, want %q", result.Manifest.ProjectRoot, workspace)
	}
	onDisk, err := backup.ReadManifest(filepath.Join(result.BackupPath, backup.ManifestFilename))
	if err != nil {
		t.Fatal(err)
	}
	if onDisk.ProjectRoot != workspace {
		t.Fatalf("project_root en disco = %q, want %q", onDisk.ProjectRoot, workspace)
	}
}
