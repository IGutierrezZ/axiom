package upgrade

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/update"
)

// TestEffectiveMethodSelfToolRouting pins the D-02 routing table for the
// self-tool across platforms (F5.1).
func TestEffectiveMethodSelfToolRouting(t *testing.T) {
	origHomebrew := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrew })
	homebrewPackageInstalled = func(string) bool { return false }

	forkTool := update.ToolInfo{
		Name:         "axiom",
		Owner:        "IGutierrezZ",
		Repo:         "axiom",
		GoImportPath: "github.com/IGutierrezZ/axiom/cmd/axiom",
		GoModulePath: "github.com/IGutierrezZ/axiom/v3",
	}

	upstreamTool := update.ToolInfo{
		Name:         "axiom",
		Owner:        "Gentleman-Programming",
		Repo:         "gentle-ai",
		GoImportPath: "github.com/IGutierrezZ/axiom/v3/cmd/axiom",
		GoModulePath: "github.com/IGutierrezZ/axiom/v3",
	}

	tests := []struct {
		name    string
		tool    update.ToolInfo
		profile system.PlatformProfile
		want    update.InstallMethod
	}{
		{
			name:    "self-tool Windows stable, !GoInstallResolvable → InstallBinary",
			tool:    forkTool,
			profile: system.PlatformProfile{OS: "windows", GoAvailable: true},
			want:    update.InstallBinary,
		},
		{
			name:    "self-tool Windows stable, GoInstallResolvable → InstallBinary",
			tool:    upstreamTool,
			profile: system.PlatformProfile{OS: "windows", GoAvailable: true},
			want:    update.InstallBinary,
		},
		{
			name:    "self-tool Linux → InstallBinary",
			tool:    forkTool,
			profile: system.PlatformProfile{OS: "linux", GoAvailable: true},
			want:    update.InstallBinary,
		},
		{
			name:    "self-tool macOS → InstallBinary",
			tool:    upstreamTool,
			profile: system.PlatformProfile{OS: "darwin", GoAvailable: true},
			want:    update.InstallBinary,
		},
		{
			name:    "self-tool Windows stable without Go → InstallBinary",
			tool:    upstreamTool,
			profile: system.PlatformProfile{OS: "windows", GoAvailable: false},
			want:    update.InstallBinary,
		},
		{
			name:    "foreign tool Windows → declared method unchanged",
			tool:    update.ToolInfo{Name: "engram", InstallMethod: update.InstallBinary, GoImportPath: "github.com/x/y/cmd/y"},
			profile: system.PlatformProfile{OS: "windows", GoAvailable: true},
			want:    update.InstallGoInstall,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := effectiveMethod(tc.tool, tc.profile)
			if got != tc.want {
				t.Errorf("effectiveMethod(%q, %s) = %q, want %q", tc.tool.Name, tc.profile.OS, got, tc.want)
			}
		})
	}
}

// TestSelfToolNeverRoutesToHomebrew pins that a same-named upstream formula,
// reported as installed by Homebrew, never captures Axiom's own upgrade: it
// is Gentleman-Programming's formula, not ours.
func TestSelfToolNeverRoutesToHomebrew(t *testing.T) {
	origInstalled := homebrewPackageInstalled
	origOwnership := homebrewOwnershipDetector
	t.Cleanup(func() {
		homebrewPackageInstalled = origInstalled
		homebrewOwnershipDetector = origOwnership
	})
	homebrewPackageInstalled = func(string) bool { return true }
	homebrewOwnershipDetector = func(string) (update.HomebrewOwnership, error) {
		return update.HomebrewFormula, nil
	}

	tool := update.ToolInfo{Name: "axiom", Owner: "IGutierrezZ", Repo: "axiom", InstallMethod: update.InstallBinary}
	profile := system.PlatformProfile{OS: "darwin", PackageManager: "brew"}

	if got := effectiveMethod(tool, profile); got == update.InstallBrew {
		t.Fatalf("effectiveMethod(self tool) = %q, must not be brew", got)
	}
}

// TestUpgradeMethodSelfToolBetaRouting pins that only a beta (main@sha) self
// upgrade on Windows still compiles locally; a stable release is the binary.
func TestUpgradeMethodSelfToolBetaRouting(t *testing.T) {
	origHomebrew := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrew })
	homebrewPackageInstalled = func(string) bool { return false }

	resolvable := update.ToolInfo{
		Name:         "axiom",
		Owner:        "IGutierrezZ",
		Repo:         "axiom",
		GoImportPath: "github.com/IGutierrezZ/axiom/v3/cmd/axiom",
		GoModulePath: "github.com/IGutierrezZ/axiom/v3",
	}
	unresolvable := resolvable
	unresolvable.GoModulePath = ""

	tests := []struct {
		name    string
		tool    update.ToolInfo
		version string
		profile system.PlatformProfile
		want    update.InstallMethod
	}{
		{"windows beta with Go → go install", resolvable, "main@abc1234", system.PlatformProfile{OS: "windows", GoAvailable: true}, update.InstallGoInstall},
		{"windows beta without Go → source build", resolvable, "main@abc1234", system.PlatformProfile{OS: "windows", GoAvailable: false}, update.InstallSourceBuild},
		{"windows beta unresolvable module → source build", unresolvable, "main@abc1234", system.PlatformProfile{OS: "windows", GoAvailable: true}, update.InstallSourceBuild},
		{"windows stable with Go → binary", resolvable, "2.2.0", system.PlatformProfile{OS: "windows", GoAvailable: true}, update.InstallBinary},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := update.UpdateResult{Tool: tc.tool, LatestVersion: tc.version, Status: update.UpdateAvailable}
			if got := upgradeMethod(r, tc.profile); got != tc.want {
				t.Errorf("upgradeMethod = %q, want %q", got, tc.want)
			}
		})
	}
}
