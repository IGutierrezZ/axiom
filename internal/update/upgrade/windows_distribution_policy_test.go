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

func TestWindowsBetaAxiomUpgradeUsesShippedRegistryGoTarget(t *testing.T) {
	const (
		mainSHA = "abc1234"
		module  = "github.com/IGutierrezZ/axiom/v4"
	)

	var tool update.ToolInfo
	for _, candidate := range update.Tools {
		if candidate.Name == "axiom" {
			tool = candidate
			break
		}
	}
	if tool.GoImportPath == "" {
		t.Fatal("shipped axiom registry entry must declare GoImportPath")
	}

	gobin := t.TempDir()
	destination := writeFakeBinary(t, gobin, "axiom.exe")
	originalLookPath := lookPathFn
	t.Cleanup(func() { lookPathFn = originalLookPath })
	lookPathFn = func(string) (string, error) { return destination, nil }

	originalExec := execCommand
	t.Cleanup(func() { execCommand = originalExec })
	var gotName string
	var gotArgs []string
	var gotCmd *exec.Cmd
	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "go" && len(args) == 2 && args[0] == "env" {
			return mockCmd("echo", gobin)
		}
		gotName = name
		gotArgs = args
		writeStagedSelfBinary(t, gobin)
		gotCmd = mockCmd("true")
		return gotCmd
	}

	r := update.UpdateResult{Tool: tool, LatestVersion: "main@" + mainSHA, Status: update.UpdateAvailable}
	profile := system.PlatformProfile{OS: "windows", PackageManager: "winget", GoAvailable: true, Supported: true}
	if _, err := runStrategy(context.Background(), r, profile); err != nil {
		t.Fatalf("runStrategy beta Windows self-upgrade: %v", err)
	}

	wantTarget := tool.GoImportPath + "@main"
	if gotName != "go" || len(gotArgs) != 2 || gotArgs[0] != "install" || gotArgs[1] != wantTarget {
		t.Fatalf("go command = %q %v, want go install %s", gotName, gotArgs, wantTarget)
	}
	for _, want := range []string{
		"GONOSUMDB=" + module,
		"GOPRIVATE=" + module,
		"GONOPROXY=" + module,
	} {
		if gotCmd == nil || !envContains(gotCmd.Env, want) {
			t.Fatalf("go install env missing %q in %v", want, gotCmd.Env)
		}
	}
}
