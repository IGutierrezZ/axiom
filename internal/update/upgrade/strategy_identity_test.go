package upgrade

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// TestStrategyMessagesNeverNameUpstream scans the real output of the strategy
// functions for upstream identity strings (F6.1, gate 1).
func TestStrategyMessagesNeverNameUpstream(t *testing.T) {
	origHomebrew := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrew })
	homebrewPackageInstalled = func(string) bool { return false }

	origDetectOS := detectOS
	t.Cleanup(func() { detectOS = origDetectOS })
	detectOS = func() string { return "linux" }

	origLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = origLookPath })
	lookPathFn = func(string) (string, error) { return t.TempDir() + `/axiom`, nil }

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(string, ...string) *exec.Cmd { return mockCmd("false") } // no go install / no downloads

	forkTool := update.ToolInfo{
		Name:         "axiom",
		Owner:        "IGutierrezZ",
		Repo:         "axiom",
		GoImportPath: "github.com/IGutierrezZ/axiom/cmd/axiom",
	}

	forbidden := []string{"Gentleman-Programming/gentle-ai", "cmd/gentle-ai"}

	collect := func(name string, err error) {
		if err == nil {
			return
		}
		msg := err.Error()
		for _, f := range forbidden {
			if strings.Contains(msg, f) {
				t.Errorf("%s message names upstream %q: %s", name, f, msg)
			}
		}
	}

	// binaryUpgrade on Windows with self-tool.
	r := update.UpdateResult{Tool: forkTool, LatestVersion: "1.0.0", Status: update.UpdateAvailable}
	_, err := runStrategy(context.Background(), r, system.PlatformProfile{OS: "windows", GoAvailable: true})
	collect("runStrategy Windows self-tool", err)

	// binaryUpgrade on Linux with self-tool (falls to downloadAndReplace which
	// will fail without network — that error is allowed).
	_, err = runStrategy(context.Background(), r, system.PlatformProfile{OS: "linux", GoAvailable: true})
	collect("runStrategy Linux self-tool", err)

	// Default fallback (unsupported method).
	_, err = runStrategy(context.Background(), r, system.PlatformProfile{OS: "windows", GoAvailable: true, PackageManager: "winget"})
	collect("runStrategy unsupported method fallback", err)
}
