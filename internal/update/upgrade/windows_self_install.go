package upgrade

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Windows does not let a running executable be overwritten or deleted, but it
// does let it be renamed. The self-upgrade therefore moves the current binary
// aside to a unique `.old` name and moves the downloaded one, staged in the same
// volume, into place (RF-UPD-11).

// selfInstallNow stamps the aside name. Package-level so tests are deterministic.
var selfInstallNow = time.Now

// swapSelfBinary replaces dst with staged. The current dst, if any, is moved
// aside to a unique `.old` name first (a rename works even while that binary
// is running); if the new binary cannot be put in place, the old one is moved
// back. Leftover aside copies from earlier upgrades are removed when free.
// Los tres renombrados (apartar, poner y restaurar) se repiten mientras un
// antivirus o el indexador retienen el fichero un instante (renameBusy).
func swapSelfBinary(staged, dst string) error {
	aside := ""
	if _, err := os.Lstat(dst); err == nil {
		aside = uniqueAsideName(dst)
		if err := renameBusy(dst, aside, dst); err != nil {
			return fmt.Errorf("move %s aside to %s: %w", dst, aside, err)
		}
	}

	if err := atomicReplace(staged, dst); err != nil {
		if aside == "" {
			return err
		}
		if restoreErr := renameBusy(aside, dst, dst); restoreErr != nil {
			return fmt.Errorf("%w; restoring the previous binary from %s also failed: %v", err, aside, restoreErr)
		}
		return fmt.Errorf("%w; the previous binary was restored at %s", err, dst)
	}

	if aside != "" {
		// Fails while the old binary is still running; the next upgrade retries.
		_ = os.Remove(aside)
	}
	removeStaleAsideCopies(dst)
	return nil
}

// uniqueAsideName returns a free `<dst>.<stamp>.old` name. The `.old` suffix is
// what the dashboard relaunch already skips when it looks for its executable.
func uniqueAsideName(dst string) string {
	base := dst + "." + selfInstallNow().UTC().Format("20060102T150405.000000000")
	candidate := base + ".old"
	for i := 1; ; i++ {
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			return candidate
		}
		candidate = base + "-" + strconv.Itoa(i) + ".old"
	}
}

// removeStaleAsideCopies deletes the `.old` copies left by earlier swaps and the
// `~` copy `go install` leaves behind. Files still in use stay; nothing fails.
func removeStaleAsideCopies(dst string) {
	matches, _ := filepath.Glob(dst + ".*.old")
	for _, path := range append(matches, dst+"~") {
		_ = os.Remove(path)
	}
}
