package upgrade

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// TestEffectiveMethodWindowsPrecedenceIsUnchanged pins the rules that run before
// and after the Windows branch, so any future change to that branch has to keep
// plugin, brew-ownership, and declared-method precedence intact.
func TestEffectiveMethodWindowsPrecedenceIsUnchanged(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })

	tests := []struct {
		name          string
		tool          update.ToolInfo
		profile       system.PlatformProfile
		brewInstalled bool
		want          update.InstallMethod
	}{
		{
			name:          "OpenCode plugin wins over go-install on Windows",
			tool:          update.ToolInfo{Name: "opencode-subagent-statusline", InstallMethod: update.InstallOpenCodePlugin, NpmPackage: "opencode-subagent-statusline", GoImportPath: "github.com/example/plugin/cmd/plugin"},
			profile:       system.PlatformProfile{OS: "windows", PackageManager: "brew", GoAvailable: true},
			brewInstalled: true,
			want:          update.InstallOpenCodePlugin,
		},
		{
			name:          "brew-owned package wins over go-install on Windows",
			tool:          update.ToolInfo{Name: "engram", InstallMethod: update.InstallBinary, GoImportPath: "github.com/Gentleman-Programming/engram/cmd/engram"},
			profile:       system.PlatformProfile{OS: "windows", PackageManager: "brew", GoAvailable: true},
			brewInstalled: true,
			want:          update.InstallBrew,
		},
		{
			name:    "stable axiom on Windows without Go still routes to the binary",
			tool:    update.ToolInfo{Name: "axiom", InstallMethod: update.InstallBinary, GoImportPath: "github.com/IGutierrezZ/axiom/v4/cmd/axiom"},
			profile: system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: false},
			want:    update.InstallBinary,
		},
		{
			name:    "stable axiom on Windows without import path still routes to the binary",
			tool:    update.ToolInfo{Name: "axiom", InstallMethod: update.InstallBinary},
			profile: system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: true},
			want:    update.InstallBinary,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			homebrewPackageInstalled = func(string) bool { return tc.brewInstalled }
			if got := effectiveMethod(tc.tool, tc.profile); got != tc.want {
				t.Errorf("effectiveMethod(%q) = %q, want %q", tc.tool.Name, got, tc.want)
			}
		})
	}
}

// registrySelfTool returns the shipped axiom registry entry. Routing tests
// use the real declaration rather than a hand-built ToolInfo so a regression in
// registry.go cannot hide behind a synthetic fixture.
func registrySelfTool(t *testing.T) update.ToolInfo {
	t.Helper()
	for _, tool := range update.Tools {
		if tool.Name == "axiom" {
			return tool
		}
	}
	t.Fatal("axiom is missing from the tool registry")
	return update.ToolInfo{}
}

// TestAxiomOnWindowsStableUpgradesThroughPublishedBinary is the policy: Windows
// publishes a zip covered by the minisign-signed checksums.txt, so a stable
// upgrade downloads and verifies it, even when Go is available. It is
// never compiled on the user's machine.
func TestAxiomOnWindowsStableUpgradesThroughPublishedBinary(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: true}
	if got := effectiveMethod(registrySelfTool(t), profile); got != update.InstallBinary {
		t.Fatalf("effectiveMethod on Windows with Go = %q, want %q", got, update.InstallBinary)
	}
}

// TestAxiomOnLinuxNeverRoutesToGoInstall is a regression guard for the
// authenticated-download requirement. Linux upgrades must keep downloading the
// signed release asset and verifying it with minisign; declaring a GoImportPath
// must never move Linux off that trust anchor.
//
// Do not delete this test. It is the only thing standing between a one-line
// routing edit and silently dropping minisign verification on Linux.
func TestAxiomOnLinuxNeverRoutesToGoInstall(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	for _, packageManager := range []string{"apt", "pacman", "dnf", "rpm-ostree", ""} {
		profile := system.PlatformProfile{OS: "linux", PackageManager: packageManager, GoAvailable: true}
		if got := effectiveMethod(registrySelfTool(t), profile); got != update.InstallBinary {
			t.Errorf("effectiveMethod on linux/%s = %q, want %q (minisign-verified download)", packageManager, got, update.InstallBinary)
		}
	}
}

// TestAxiomOnMacOSNeverRoutesToGoInstall is the macOS half of the same
// regression guard. See TestAxiomOnLinuxNeverRoutesToGoInstall.
func TestAxiomOnMacOSNeverRoutesToGoInstall(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	for _, packageManager := range []string{"brew", ""} {
		profile := system.PlatformProfile{OS: "darwin", PackageManager: packageManager, GoAvailable: true}
		if got := effectiveMethod(registrySelfTool(t), profile); got != update.InstallBinary {
			t.Errorf("effectiveMethod on darwin/%s = %q, want %q (minisign-verified download)", packageManager, got, update.InstallBinary)
		}
	}
}

// TestAxiomLegacyScriptDeclarationNeverReachesScriptUpgradeOnWindows: a legacy
// InstallScript declaration must not route to scriptUpgrade (no bash on
// Windows) nor to go install: the published binary is the only route.
func TestAxiomLegacyScriptDeclarationNeverReachesScriptUpgradeOnWindows(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	tool := update.ToolInfo{
		Name:          "axiom",
		Owner:         "IGutierrezZ",
		Repo:          "axiom",
		InstallMethod: update.InstallScript,
		GoImportPath:  "github.com/IGutierrezZ/axiom/v4/cmd/axiom",
	}
	for _, goAvailable := range []bool{true, false} {
		profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: goAvailable}
		if got := effectiveMethod(tool, profile); got != update.InstallBinary {
			t.Errorf("effectiveMethod with Go available %v = %q, want %q", goAvailable, got, update.InstallBinary)
		}
	}
}
