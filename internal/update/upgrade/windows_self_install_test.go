package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeFileContent(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

func readFileContent(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestSwapSelfBinaryRestoresThePreviousBinaryWhenTheMoveFails(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "axiom.exe")
	staged := filepath.Join(dir, "stage", "axiom.exe")
	writeFileContent(t, dst, "old")
	writeFileContent(t, staged, "new")

	original := renameFn
	t.Cleanup(func() { renameFn = original })
	renameFn = func(from, to string) error {
		if from == staged {
			return errors.New("sharing violation")
		}
		return os.Rename(from, to)
	}

	err := swapSelfBinary(staged, dst)
	if err == nil || !strings.Contains(err.Error(), "the previous binary was restored") {
		t.Fatalf("err = %v, want the failure with the previous binary restored", err)
	}
	if got := readFileContent(t, dst); got != "old" {
		t.Fatalf("%s = %q, want the previous binary back in place", dst, got)
	}
}

func TestSwapSelfBinaryInstallsWhenThereIsNoPreviousBinary(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "axiom.exe")
	staged := filepath.Join(dir, "stage", "axiom.exe")
	writeFileContent(t, staged, "new")

	if err := swapSelfBinary(staged, dst); err != nil {
		t.Fatalf("swapSelfBinary: %v", err)
	}
	if got := readFileContent(t, dst); got != "new" {
		t.Fatalf("%s = %q, want the new binary", dst, got)
	}
}

func TestUniqueAsideNameSkipsNamesInUse(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "axiom.exe")
	original := selfInstallNow
	t.Cleanup(func() { selfInstallNow = original })
	selfInstallNow = func() time.Time { return time.Date(2026, 11, 26, 16, 15, 0, 0, time.UTC) }

	first := uniqueAsideName(dst)
	if !strings.HasSuffix(first, ".old") || !strings.HasPrefix(first, dst+".") {
		t.Fatalf("aside name = %q, want %s.<stamp>.old", first, dst)
	}
	writeFileContent(t, first, "taken")
	second := uniqueAsideName(dst)
	if second == first || !strings.HasSuffix(second, ".old") {
		t.Fatalf("aside name = %q, want a free name different from %q ending in .old", second, first)
	}
}
