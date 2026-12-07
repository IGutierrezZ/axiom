package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/fileprim"
)

var errHeldByScanner = errors.New("retenido por el EDR")

// stubBusyRetry trata errHeldByScanner como pasajero y no espera de verdad.
func stubBusyRetry(t *testing.T) *[]time.Duration {
	t.Helper()
	sleeps := []time.Duration{}
	original := busyRetry
	t.Cleanup(func() { busyRetry = original })
	busyRetry = fileprim.BusyPolicy{
		Delays:    fileprim.BusyDelays,
		Sleep:     func(delay time.Duration) { sleeps = append(sleeps, delay) },
		Transient: func(err error) bool { return errors.Is(err, errHeldByScanner) },
	}
	return &sleeps
}

// Cada uno de los tres renombrados del cambio de binario (apartar el actual y
// poner el nuevo; restaurar en la prueba siguiente) supera una retención breve.
func TestSwapSelfBinaryRetriesMovesWhileAScannerHoldsTheFiles(t *testing.T) {
	sleeps := stubBusyRetry(t)
	dir := t.TempDir()
	dst := filepath.Join(dir, "axiom.exe")
	staged := filepath.Join(dir, "stage", "axiom.exe")
	writeFileContent(t, dst, "old")
	writeFileContent(t, staged, "new")

	held := map[string]int{dst: 1, staged: 2}
	original := renameFn
	t.Cleanup(func() { renameFn = original })
	renameFn = func(from, to string) error {
		if held[from] > 0 {
			held[from]--
			return errHeldByScanner
		}
		return os.Rename(from, to)
	}

	if err := swapSelfBinary(staged, dst); err != nil {
		t.Fatalf("swapSelfBinary: %v", err)
	}
	if got := readFileContent(t, dst); got != "new" {
		t.Fatalf("%s = %q, want the new binary", dst, got)
	}
	if len(*sleeps) != 3 {
		t.Fatalf("sleeps = %v, want one wait for the aside move and two for the install", *sleeps)
	}
}

func TestSwapSelfBinaryRestoresThroughARetryAndNamesTheHeldBinary(t *testing.T) {
	stubBusyRetry(t)
	dir := t.TempDir()
	dst := filepath.Join(dir, "axiom.exe")
	staged := filepath.Join(dir, "stage", "axiom.exe")
	writeFileContent(t, dst, "old")
	writeFileContent(t, staged, "new")

	restoreHeld := 1
	original := renameFn
	t.Cleanup(func() { renameFn = original })
	renameFn = func(from, to string) error {
		switch {
		case from == staged:
			return errHeldByScanner
		case to == dst && restoreHeld > 0:
			restoreHeld--
			return errHeldByScanner
		}
		return os.Rename(from, to)
	}

	err := swapSelfBinary(staged, dst)
	if !errors.Is(err, errHeldByScanner) {
		t.Fatalf("err = %v, want the held cause", err)
	}
	if !strings.Contains(err.Error(), dst+" sigue en uso por otro programa") || !strings.Contains(err.Error(), "the previous binary was restored") {
		t.Fatalf("err = %q, want the held binary named and the previous one restored", err)
	}
	if got := readFileContent(t, dst); got != "old" {
		t.Fatalf("%s = %q, want the previous binary back in place", dst, got)
	}
}
