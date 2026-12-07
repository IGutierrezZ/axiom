package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// setListHome apunta el HOME de prueba a home, sin AXIOM_STATE_DIR, para ListManifests.
func setListHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("AXIOM_STATE_DIR", "")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

// TestListManifestsNewestFirst verifies that ListManifests returns manifests sorted
// newest-first by CreatedAt timestamp, matching the spec "newest first" ordering.
func TestListManifestsNewestFirst(t *testing.T) {
	home := t.TempDir()
	backupRoot := BackupRootFor(home)

	older := Manifest{
		ID:        "older",
		CreatedAt: time.Date(2026, 3, 20, 10, 0, 0, 0, time.UTC),
		RootDir:   filepath.Join(backupRoot, "older"),
		Entries:   []ManifestEntry{},
	}
	newer := Manifest{
		ID:        "newer",
		CreatedAt: time.Date(2026, 3, 22, 15, 4, 5, 0, time.UTC),
		RootDir:   filepath.Join(backupRoot, "newer"),
		Entries:   []ManifestEntry{},
	}

	// Write older backup first.
	for _, m := range []Manifest{older, newer} {
		dir := filepath.Join(backupRoot, m.ID)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := WriteManifest(filepath.Join(dir, ManifestFilename), m); err != nil {
			t.Fatalf("WriteManifest: %v", err)
		}
	}

	// Apunta el HOME de prueba a home.
	setListHome(t, home)

	manifests := ListManifests()

	if len(manifests) != 2 {
		t.Fatalf("ListManifests() returned %d manifests, want 2", len(manifests))
	}

	// Newest must be first.
	if manifests[0].ID != "newer" {
		t.Errorf("ListManifests()[0].ID = %q, want %q (newest first)", manifests[0].ID, "newer")
	}
	if manifests[1].ID != "older" {
		t.Errorf("ListManifests()[1].ID = %q, want %q", manifests[1].ID, "older")
	}
}

// TestListManifestsWithSourceMetadata verifies that ListManifests returns manifests
// with Source metadata intact, so display labels can use the source field.
func TestListManifestsWithSourceMetadata(t *testing.T) {
	home := t.TempDir()
	backupRoot := BackupRootFor(home)

	m := Manifest{
		ID:          "test-with-source",
		CreatedAt:   time.Now().UTC(),
		RootDir:     filepath.Join(backupRoot, "test-with-source"),
		Source:      BackupSourceInstall,
		Description: "pre-install snapshot",
		Entries:     []ManifestEntry{},
	}

	dir := filepath.Join(backupRoot, m.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := WriteManifest(filepath.Join(dir, ManifestFilename), m); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}

	setListHome(t, home)

	manifests := ListManifests()

	if len(manifests) != 1 {
		t.Fatalf("ListManifests() returned %d manifests, want 1", len(manifests))
	}

	got := manifests[0]
	if got.Source != BackupSourceInstall {
		t.Errorf("Source = %q, want %q", got.Source, BackupSourceInstall)
	}
	if got.Description != "pre-install snapshot" {
		t.Errorf("Description = %q, want %q", got.Description, "pre-install snapshot")
	}
}
