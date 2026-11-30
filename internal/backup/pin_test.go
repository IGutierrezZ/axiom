package backup

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeManifestIn escribe un manifiesto con identificador id en la carpeta folder de backupDir:
// la carpeta y el identificador pueden ser distintos, como en los respaldos reales.
func writeManifestIn(t *testing.T, backupDir, folder, id string, pinned bool) string {
	t.Helper()
	dir := filepath.Join(backupDir, folder)
	path := filepath.Join(dir, ManifestFilename)
	if err := WriteManifest(path, Manifest{ID: id, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), RootDir: dir, Pinned: pinned}); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	return path
}

func TestSetPinnedPinsAndUnpinsByManifestID(t *testing.T) {
	backupDir := t.TempDir()
	path := writeManifestIn(t, backupDir, "carpeta-a", "20260101.000000001", false)
	writeManifestIn(t, backupDir, "carpeta-b", "otro", false)

	m, err := SetPinned(backupDir, "20260101.000000001", true)
	if err != nil || !m.Pinned {
		t.Fatalf("SetPinned(true) = %+v, %v; quiero el manifiesto fijado", m, err)
	}
	if got, _ := ReadManifest(path); !got.Pinned {
		t.Fatal("el manifiesto en disco no quedó fijado")
	}
	if other, _ := ReadManifest(filepath.Join(backupDir, "carpeta-b", ManifestFilename)); other.Pinned {
		t.Fatal("se fijó un respaldo distinto")
	}

	if m, err = SetPinned(backupDir, "20260101.000000001", false); err != nil || m.Pinned {
		t.Fatalf("SetPinned(false) = %+v, %v; quiero el manifiesto suelto", m, err)
	}
	if got, _ := ReadManifest(path); got.Pinned {
		t.Fatal("el manifiesto en disco sigue fijado")
	}
}

func TestSetPinnedRejectsUnknownAndEscapingIDs(t *testing.T) {
	backupDir := t.TempDir()
	path := writeManifestIn(t, backupDir, "carpeta-a", "real", false)
	before, _ := os.ReadFile(path)

	for _, id := range []string{"", "no-existe", "../carpeta-a", "carpeta-a", filepath.Join("..", "real")} {
		if _, err := SetPinned(backupDir, id, true); !errors.Is(err, ErrBackupNotFound) {
			t.Errorf("SetPinned(%q) = %v; quiero ErrBackupNotFound", id, err)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("un identificador desconocido reescribió un manifiesto")
	}
	if _, err := SetPinned(filepath.Join(backupDir, "no-hay"), "real", true); !errors.Is(err, ErrBackupNotFound) {
		t.Errorf("sin raíz de respaldos = %v; quiero ErrBackupNotFound", err)
	}
}

// RF-UIP-03: un respaldo manual fijado sobrevive a la poda de los automáticos.
func TestPinnedManualBackupSurvivesPrune(t *testing.T) {
	backupDir := t.TempDir()
	origBackupRootFn := BackupRootFn
	t.Cleanup(func() { BackupRootFn = origBackupRootFn })
	BackupRootFn = func() (string, error) { return backupDir, nil }

	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	makeBackupAt(t, backupDir, "manual", base, false)
	if _, err := SetPinned(backupDir, "manual", true); err != nil {
		t.Fatalf("SetPinned: %v", err)
	}
	for i := 1; i <= DefaultRetentionCount+1; i++ {
		makeBackupAt(t, backupDir, "auto-"+string(rune('0'+i)), base.Add(time.Duration(i)*time.Hour), false)
	}

	deleted, err := Prune(backupDir, DefaultRetentionCount)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}
	if len(deleted) != 1 || deleted[0] != "auto-1" {
		t.Fatalf("Prune borró %v; quiero solo el automático más antiguo", deleted)
	}
	if _, err := os.Stat(filepath.Join(backupDir, "manual")); err != nil {
		t.Fatalf("el respaldo manual fijado se podó: %v", err)
	}
}
