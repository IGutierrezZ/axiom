package upgrade

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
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

// selfImportPath is the module path axiom publishes its command under.
// It is asserted against the registry below so the tests and the shipped
// declaration cannot drift apart.
const selfImportPath = "github.com/IGutierrezZ/axiom/v4/cmd/axiom"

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

// TestRegistryDeclaresAxiomGoImportPath pins the declaration that makes the
// Windows self-upgrade possible. Without it, Windows has no import path to
// install from and falls back to the source-install refusal.
func TestRegistryDeclaresAxiomGoImportPath(t *testing.T) {
	if got := registrySelfTool(t).GoImportPath; got != selfImportPath {
		t.Fatalf("axiom GoImportPath = %q, want %q", got, selfImportPath)
	}
}

// TestAxiomOnWindowsStableUpgradesThroughPublishedBinary is the policy: Windows
// publishes a zip covered by the minisign-signed checksums.txt, so a stable
// upgrade downloads and verifies it, even when Go is available. Only a beta
// (main@sha) still compiles locally through go install.
func TestAxiomOnWindowsStableUpgradesThroughPublishedBinary(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: true}
	if got := effectiveMethod(registrySelfTool(t), profile); got != update.InstallBinary {
		t.Fatalf("effectiveMethod on Windows with Go = %q, want %q", got, update.InstallBinary)
	}
	stable := update.UpdateResult{Tool: registrySelfTool(t), LatestVersion: "2.2.0", Status: update.UpdateAvailable}
	if got := upgradeMethod(stable, profile); got != update.InstallBinary {
		t.Fatalf("upgradeMethod stable on Windows = %q, want %q", got, update.InstallBinary)
	}
	beta := update.UpdateResult{Tool: registrySelfTool(t), LatestVersion: "main@abc1234", Status: update.UpdateAvailable}
	if got := upgradeMethod(beta, profile); got != update.InstallGoInstall {
		t.Fatalf("upgradeMethod beta on Windows with Go = %q, want %q", got, update.InstallGoInstall)
	}
}

// TestAxiomOnLinuxNeverRoutesToGoInstall is a regression guard for the
// authenticated-download requirement. Linux upgrades must keep downloading the
// signed release asset and verifying it with minisign; declaring a GoImportPath
// for the Windows path must never move Linux off that trust anchor.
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
// Windows). A stable result goes to the binary; a beta keeps the local build.
func TestAxiomLegacyScriptDeclarationNeverReachesScriptUpgradeOnWindows(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	tests := []struct {
		name         string
		beta         bool
		goAvailable  bool
		goImportPath string
		goModulePath string
		want         update.InstallMethod
	}{
		{name: "beta with Go available and resolvable module routes to go install", beta: true, goAvailable: true, goImportPath: selfImportPath, goModulePath: "github.com/IGutierrezZ/axiom/v4", want: update.InstallGoInstall},
		{name: "stable with Go available routes to the binary", goAvailable: true, goImportPath: selfImportPath, goModulePath: "github.com/IGutierrezZ/axiom/v4", want: update.InstallBinary},
		{name: "beta without Go available routes to source build", beta: true, goAvailable: false, goImportPath: selfImportPath, want: update.InstallSourceBuild},
		{name: "beta without an import path routes to source build", beta: true, goAvailable: true, want: update.InstallSourceBuild},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tool := update.ToolInfo{
				Name:          "axiom",
				Owner:         "IGutierrezZ",
				Repo:          "axiom",
				InstallMethod: update.InstallScript,
				GoImportPath:  tc.goImportPath,
				GoModulePath:  tc.goModulePath,
			}
			profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: tc.goAvailable}
			version := "2.2.0"
			if tc.beta {
				version = "main@abc1234"
			}
			got := upgradeMethod(update.UpdateResult{Tool: tool, LatestVersion: version, Status: update.UpdateAvailable}, profile)
			if got == update.InstallScript {
				t.Fatal("a legacy script declaration reached scriptUpgrade on Windows")
			}
			if got != tc.want {
				t.Fatalf("upgradeMethod = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestAxiomUpgradeWindowsPreservesResolvedAppDataDestination proves the
// public upgrade boundary refuses before a backup or go install can create a
// filesystem mutation.
// No real Windows execution happens here: the platform profile and detectOS are
// synthetic, which is the only way to exercise Windows ".exe" behavior from a
// Linux host.
func TestAxiomUpgradeWindowsPreservesResolvedAppDataDestination(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	origDetectOS := detectOS
	t.Cleanup(func() { detectOS = origDetectOS })
	detectOS = func() string { return "windows" }

	appDataBin := filepath.Join(t.TempDir(), "AppData", "Local", "axiom", "bin")
	active := writeFakeBinary(t, appDataBin, "axiom.exe")
	goPath := t.TempDir()
	destination := filepath.Join(goPath, "bin", "axiom.exe")

	var goInstallCalls int
	origExecCommand := execCommand
	t.Cleanup(func() { execCommand = origExecCommand })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "go" && len(args) == 2 && args[0] == "env" {
			switch args[1] {
			case "GOBIN":
				return mockCmd("echo", "")
			case "GOPATH":
				return mockCmd("echo", goPath)
			}
		}
		if name == "go" && len(args) == 2 && args[0] == "install" {
			goInstallCalls++
			writeFakeBinary(t, filepath.Dir(destination), filepath.Base(destination))
			return mockCmd("true")
		}
		t.Fatalf("Windows go-install path executed unexpected command %s %v", name, args)
		return nil
	}

	origLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = origLookPath })
	lookPathFn = func(string) (string, error) { return active, nil }

	r := update.UpdateResult{
		Tool:          registrySelfTool(t),
		LatestVersion: "main@abc1234",
		Status:        update.UpdateAvailable,
	}
	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", Supported: true, GoAvailable: true}
	homeDir := t.TempDir()

	report := ExecuteWithOptions(context.Background(), []update.UpdateResult{r}, profile, homeDir, false, ExecuteOptions{})
	if len(report.Results) != 1 {
		t.Fatalf("upgrade results = %#v, want one result", report.Results)
	}
	result := report.Results[0]
	if result.Status != UpgradeSkipped || result.Err != nil {
		t.Fatalf("upgrade result = %#v, want manual-fallback skip", result)
	}
	if result.ExitRequested || report.ExitRequested {
		t.Fatalf("manual fallback requested exit: result = %#v, report = %#v", result, report)
	}
	if goInstallCalls != 0 {
		t.Errorf("go install calls = %d, want 0 before provenance is resolved", goInstallCalls)
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Errorf("go install destination %s exists after refusal: %v", destination, err)
	}
	if report.BackupID != "" || report.BackupWarning != "" {
		t.Errorf("manual fallback created a backup result: %#v", report)
	}
	backupRoot := backup.BackupRootFor(homeDir)
	if _, err := os.Stat(backupRoot); !os.IsNotExist(err) {
		t.Errorf("manual fallback created or pruned backup tree %s: %v", backupRoot, err)
	}
	for _, want := range []string{active, destination, "go install ", "No files were changed"} {
		if !strings.Contains(result.ManualHint, want) {
			t.Errorf("manual fallback must contain %q: %s", want, result.ManualHint)
		}
	}
}

func TestAxiomUpgradeWindowsAllowsResolvedGoDestination(t *testing.T) {
	origHomebrewPackageInstalled := homebrewPackageInstalled
	t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
	homebrewPackageInstalled = func(string) bool { return false }

	origDetectOS := detectOS
	t.Cleanup(func() { detectOS = origDetectOS })
	detectOS = func() string { return "windows" }

	goPath := t.TempDir()
	destination := writeFakeBinary(t, filepath.Join(goPath, "bin"), "axiom.exe")
	var goInstallCalls int
	goEnvCalls := map[string]int{}
	origExecCommand := execCommand
	t.Cleanup(func() { execCommand = origExecCommand })
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "go" && len(args) == 2 && args[0] == "env" {
			goEnvCalls[args[1]]++
			switch args[1] {
			case "GOBIN":
				return mockCmd("echo", "")
			case "GOPATH":
				return mockCmd("echo", goPath)
			}
		}
		if name == "go" && len(args) == 2 && args[0] == "install" {
			goInstallCalls++
			writeStagedSelfBinary(t, filepath.Join(goPath, "bin"))
			return mockCmd("true")
		}
		t.Fatalf("Windows go-owned upgrade executed unexpected command %s %v", name, args)
		return nil
	}

	origLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = origLookPath })
	lookPathFn = func(string) (string, error) { return destination, nil }

	homeDir := t.TempDir()
	report := ExecuteWithOptions(context.Background(), []update.UpdateResult{{
		Tool:          registrySelfTool(t),
		LatestVersion: "main@abc1234",
		Status:        update.UpdateAvailable,
	}}, system.PlatformProfile{OS: "windows", PackageManager: "winget", Supported: true, GoAvailable: true}, homeDir, false, ExecuteOptions{})
	if len(report.Results) != 1 || report.Results[0].Status != UpgradeSucceeded || report.Results[0].ExitRequested || report.ExitRequested {
		t.Fatalf("upgrade results = %#v, want a successful Go-owned upgrade", report.Results)
	}
	if goInstallCalls != 1 {
		t.Errorf("go install calls = %d, want 1 for the resolved Go-owned binary", goInstallCalls)
	}
	for _, key := range []string{"GOBIN", "GOPATH"} {
		if got := goEnvCalls[key]; got != 1 {
			t.Errorf("go env %s calls = %d, want 1 after preflight", key, got)
		}
	}
	if report.BackupID == "" {
		t.Errorf("successful Go-owned upgrade did not create a backup: %#v", report)
	}
}

func TestAxiomUpgradeWindowsRefusesUnresolvedGoProvenance(t *testing.T) {
	tests := []struct {
		name          string
		goEnvFails    bool
		lookPathFails bool
		wantHint      string
	}{
		{name: "Go destination", goEnvFails: true, wantHint: "could not determine the Go installation destination"},
		{name: "active executable", lookPathFails: true, wantHint: "could not resolve the active axiom executable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origHomebrewPackageInstalled := homebrewPackageInstalled
			t.Cleanup(func() { homebrewPackageInstalled = origHomebrewPackageInstalled })
			homebrewPackageInstalled = func(string) bool { return false }

			origDetectOS := detectOS
			t.Cleanup(func() { detectOS = origDetectOS })
			detectOS = func() string { return "windows" }

			var goInstallCalls int
			origExecCommand := execCommand
			t.Cleanup(func() { execCommand = origExecCommand })
			execCommand = func(name string, args ...string) *exec.Cmd {
				if name == "go" && len(args) == 2 && args[0] == "env" {
					if tt.goEnvFails {
						return mockCmd("false")
					}
					switch args[1] {
					case "GOBIN":
						return mockCmd("echo", "")
					case "GOPATH":
						return mockCmd("echo", t.TempDir())
					}
				}
				if name == "go" && len(args) == 2 && args[0] == "install" {
					goInstallCalls++
					return mockCmd("true")
				}
				t.Fatalf("Windows unresolved provenance executed unexpected command %s %v", name, args)
				return nil
			}

			origLookPath := lookPathFn
			t.Cleanup(func() { lookPathFn = origLookPath })
			lookPathFn = func(string) (string, error) {
				if tt.lookPathFails {
					return "", exec.ErrNotFound
				}
				return filepath.Join(t.TempDir(), "axiom.exe"), nil
			}

			homeDir := t.TempDir()
			report := ExecuteWithOptions(context.Background(), []update.UpdateResult{{
				Tool:          registrySelfTool(t),
				LatestVersion: "main@abc1234",
				Status:        update.UpdateAvailable,
			}}, system.PlatformProfile{OS: "windows", PackageManager: "winget", Supported: true, GoAvailable: true}, homeDir, false, ExecuteOptions{})
			if len(report.Results) != 1 {
				t.Fatalf("upgrade results = %#v, want one result", report.Results)
			}
			result := report.Results[0]
			if result.Status != UpgradeSkipped || result.Err != nil {
				t.Fatalf("upgrade result = %#v, want manual-fallback skip", result)
			}
			if result.ExitRequested || report.ExitRequested {
				t.Fatalf("manual fallback requested exit: result = %#v, report = %#v", result, report)
			}
			if goInstallCalls != 0 {
				t.Errorf("go install calls = %d, want 0 without resolved provenance", goInstallCalls)
			}
			if report.BackupID != "" || report.BackupWarning != "" {
				t.Errorf("manual fallback created a backup result: %#v", report)
			}
			backupRoot := backup.BackupRootFor(homeDir)
			if _, err := os.Stat(backupRoot); !os.IsNotExist(err) {
				t.Errorf("manual fallback created or pruned backup tree %s: %v", backupRoot, err)
			}
			for _, want := range []string{tt.wantHint, "go install ", "No files were changed"} {
				if !strings.Contains(result.ManualHint, want) {
					t.Errorf("manual fallback must contain %q: %s", want, result.ManualHint)
				}
			}
		})
	}
}

// TestAxiomWindowsBetaWithoutGoNamesRunnableSourceInstall covers the remaining
// honest refusal: a beta (main) build on Windows with no Go on PATH cannot be
// compiled, and the message must name a runnable command instead of a releases
// page. A stable release never reaches this path (it downloads the binary).
func TestAxiomWindowsBetaWithoutGoNamesRunnableSourceInstall(t *testing.T) {
	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	origLookPathCommand := lookPathCommand
	t.Cleanup(func() { lookPathCommand = origLookPathCommand })
	lookPathCommand = func(string) (string, error) { return "", exec.ErrNotFound }

	origLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = origLookPath })
	lookPathFn = func(string) (string, error) { return t.TempDir() + `\axiom.exe`, nil }

	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "go" && len(args) == 2 && args[0] == "env" {
			return mockCmd("echo", "")
		}
		t.Fatalf("source-build fallback executed %s %v", name, args)
		return nil
	}

	r := update.UpdateResult{
		Tool: update.ToolInfo{
			Name:          "axiom",
			Owner:         "IGutierrezZ",
			Repo:          "axiom",
			InstallMethod: update.InstallBinary,
			GoImportPath:  "github.com/IGutierrezZ/axiom/v4/cmd/axiom",
			GoModulePath:  "github.com/IGutierrezZ/axiom/v4",
		},
		LatestVersion: "main@abc1234",
		Status:        update.UpdateAvailable,
	}
	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", Supported: true, GoAvailable: false}

	if got := upgradeMethod(r, profile); got != update.InstallSourceBuild {
		t.Fatalf("upgradeMethod without resolvable go install = %q, want %q", got, update.InstallSourceBuild)
	}

	result := executeOne(context.Background(), r, profile, false)
	if result.Status != UpgradeSkipped || result.Err != nil {
		t.Fatalf("executeOne = %#v, want a non-error skip", result)
	}
	for _, required := range []string{
		"go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest",
	} {
		if !strings.Contains(result.ManualHint, required) {
			t.Errorf("manual hint is missing %q: %s", required, result.ManualHint)
		}
	}
	if strings.Contains(result.ManualHint, "/releases") {
		t.Errorf("manual hint points at a releases page with no Windows assets: %s", result.ManualHint)
	}
}
