//go:build windows

package fileprim

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestTransientBusyClassifiesOnlyHoldsOnWindows(t *testing.T) {
	for _, err := range []error{windows.ERROR_SHARING_VIOLATION, windows.ERROR_LOCK_VIOLATION, windows.ERROR_ACCESS_DENIED} {
		wrapped := &os.LinkError{Op: "rename", Old: "a", New: "b", Err: err}
		if !TransientBusy(wrapped) {
			t.Errorf("TransientBusy(%v) = false; want true", wrapped)
		}
	}
	for _, err := range []error{fs.ErrNotExist, windows.ERROR_FILE_NOT_FOUND, windows.ERROR_DISK_FULL, errors.New("otro")} {
		if TransientBusy(err) {
			t.Errorf("TransientBusy(%v) = true; want false", err)
		}
	}
}

// Un fichero abierto sin compartir el borrado impide reemplazarlo; en cuanto el
// otro manejador se cierra, el siguiente intento lo consigue.
func TestBusyPolicyRetriesARealSharingViolation(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "nuevo")
	destination := filepath.Join(dir, "destino")
	if err := os.WriteFile(source, []byte("nuevo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(destination, []byte("viejo"), 0o600); err != nil {
		t.Fatal(err)
	}
	pathPtr, err := windows.UTF16PtrFromString(destination)
	if err != nil {
		t.Fatal(err)
	}
	handle, err := windows.CreateFile(pathPtr, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	released := false
	t.Cleanup(func() {
		if !released {
			_ = windows.CloseHandle(handle)
		}
	})

	attempts := 0
	policy := DefaultBusyPolicy
	policy.Sleep = func(time.Duration) {
		if attempts == 2 {
			released = true
			_ = windows.CloseHandle(handle)
		}
	}
	err = policy.Do(destination, func() error {
		attempts++
		return os.Rename(source, destination)
	})
	if err != nil {
		t.Fatalf("Do = %v; el reemplazo debía lograrse al liberar el fichero", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d; want 3 (dos choques con el fichero retenido y el que lo logra)", attempts)
	}
	got, err := os.ReadFile(destination)
	if err != nil || string(got) != "nuevo" {
		t.Fatalf("destino = %q, %v; want nuevo", got, err)
	}
}
