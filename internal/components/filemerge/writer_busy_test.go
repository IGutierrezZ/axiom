package filemerge

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/fileprim"
)

var errHeldForTest = errors.New("retenido por un antivirus")

// stubBusyRetry sustituye la política de reintento por una que trata
// errHeldForTest como pasajero y no espera de verdad.
func stubBusyRetry(t *testing.T) *[]time.Duration {
	t.Helper()
	sleeps := []time.Duration{}
	original := busyRetry
	t.Cleanup(func() { busyRetry = original })
	busyRetry = fileprim.BusyPolicy{
		Delays:    fileprim.BusyDelays,
		Sleep:     func(delay time.Duration) { sleeps = append(sleeps, delay) },
		Transient: func(err error) bool { return errors.Is(err, errHeldForTest) },
	}
	return &sleeps
}

// Una retención breve del destino (#2319, cuando el renombrado falla en lugar
// de anularse en silencio) ya no hace fallar la escritura de configuración.
func TestWriteFileAtomicRetriesARenameWhileTheDestinationIsHeld(t *testing.T) {
	sleeps := stubBusyRetry(t)
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	failures := 2
	origRename := renameFn
	t.Cleanup(func() { renameFn = origRename })
	renameFn = func(from, to string) error {
		if failures > 0 {
			failures--
			return errHeldForTest
		}
		return os.Rename(from, to)
	}

	result, err := WriteFileAtomic(path, []byte("{\"nuevo\":true}\n"), 0o644)
	if err != nil {
		t.Fatalf("WriteFileAtomic() = %v; la retención breve debía superarse", err)
	}
	if !result.Changed {
		t.Fatalf("result = %+v; want Changed", result)
	}
	if got, _ := os.ReadFile(path); string(got) != "{\"nuevo\":true}\n" {
		t.Fatalf("contenido = %q; want el nuevo", got)
	}
	if len(*sleeps) != 2 {
		t.Fatalf("sleeps = %v; want dos esperas", *sleeps)
	}
}

func TestWriteFileAtomicNamesTheHeldDestinationWhenRetriesRunOut(t *testing.T) {
	stubBusyRetry(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	origRename := renameFn
	t.Cleanup(func() { renameFn = origRename })
	renameFn = func(string, string) error { return errHeldForTest }

	_, err := WriteFileAtomic(path, []byte("{\"nuevo\":true}\n"), 0o644)
	if !errors.Is(err, errHeldForTest) {
		t.Fatalf("WriteFileAtomic() = %v; debe conservar la causa", err)
	}
	if !strings.Contains(err.Error(), path+" sigue en uso por otro programa") {
		t.Fatalf("WriteFileAtomic() = %q; debe nombrar el destino retenido", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "{}\n" {
		t.Fatalf("contenido = %q; el original debía quedar intacto", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("entradas = %d; el temporal debía borrarse", len(entries))
	}
}
