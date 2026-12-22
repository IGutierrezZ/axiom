package upgrade

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// TestAxiomWindowsStableUpgradeRoutesToBinaryDownload pins that a stable
// Windows self-upgrade goes to the authenticated binary download: with no
// trust anchor configured it fails closed at "authenticate release", without
// running any go/git command and without degrading to a manual fallback.
func TestAxiomWindowsStableUpgradeRoutesToBinaryDownload(t *testing.T) {
	originalExec := execCommand
	t.Cleanup(func() { execCommand = originalExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Fatalf("stable Windows upgrade executed %s %v", name, args)
		return nil
	}

	originalLookPathCommand := lookPathCommand
	t.Cleanup(func() { lookPathCommand = originalLookPathCommand })
	lookPathCommand = func(string) (string, error) { return "", exec.ErrNotFound }

	originalLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = originalLookPath })
	lookPathFn = func(string) (string, error) { return t.TempDir() + `\axiom.exe`, nil }

	originalKeys := releaseMinisignPublicKeys
	t.Cleanup(func() { releaseMinisignPublicKeys = originalKeys })
	releaseMinisignPublicKeys = ""

	r := update.UpdateResult{
		Tool:          registrySelfTool(t),
		LatestVersion: "2.2.0",
		Status:        update.UpdateAvailable,
	}
	if r.Tool.Owner != "IGutierrezZ" || r.Tool.Repo != "axiom" {
		t.Fatalf("registry identity = %s/%s, want IGutierrezZ/axiom", r.Tool.Owner, r.Tool.Repo)
	}
	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", Supported: true, GoAvailable: true}

	exitRequested, err := runStrategy(context.Background(), r, profile)
	if exitRequested {
		t.Fatal("stable Windows upgrade requested process exit")
	}
	if err == nil || !strings.Contains(err.Error(), "authenticate release") {
		t.Fatalf("runStrategy error = %v, want fail-closed \"authenticate release\"", err)
	}
	if _, ok := AsManualFallback(err); ok {
		t.Fatalf("stable Windows upgrade degraded to a manual fallback: %v", err)
	}
	var fallback *ManualFallbackError
	if errors.As(err, &fallback) {
		t.Fatalf("error chain contains a ManualFallbackError: %v", err)
	}

	result := executeOne(context.Background(), r, profile, false)
	if result.Method != update.InstallBinary {
		t.Fatalf("executeOne method = %q, want %q", result.Method, update.InstallBinary)
	}
	if result.Status == UpgradeSkipped || result.ManualHint != "" {
		t.Fatalf("executeOne result = %#v, want a failure, not a manual skip", result)
	}
}
