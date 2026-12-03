package update

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The binary install of install.ps1 (F1-10) checks the zip against
// checksums.txt and the signature of that manifest, which needs minisign.exe. These tests run the real functions in powershell.exe with a fake
// minisign written as a .cmd script, so nothing is compiled.
func TestInstallPs1BinaryVerificationFunctions(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("install.ps1 runs on Windows")
	}
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skipf("powershell.exe required: %v", err)
	}
	script := readRepositoryFile(t, "scripts", "install.ps1")
	functions := extractPowerShellBlock(t, script, "# Returns the SHA-256 that checksums.txt lists", "function Install-ViaBinary {")

	dir := t.TempDir()
	digest := strings.Repeat("ab", 32)
	writeFile := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	writeFile("checksums.txt", strings.ToUpper(digest)+"  axiom_1.2.3_windows_amd64.zip\n"+
		strings.Repeat("cd", 32)+"  axiom_1.2.3_windows_amd64.zip.extra\n"+
		strings.Repeat("ef", 32)+"  axiom_1.2.3_linux_amd64.tar.gz\n")
	writeFile("dup.txt", digest+"  axiom_1.2.3_windows_amd64.zip\n"+digest+"  axiom_1.2.3_windows_amd64.zip\n")
	writeFile("sig", "signature")
	// Fake minisign: prints the trusted comment held in a file and exits with
	// the code held in another, like `minisign -V -Q`.
	fakeBin := filepath.Join(dir, "fakebin")
	writeFile(filepath.Join("fakebin", "minisign.cmd"), "@echo off\r\ntype \"%~dp0comment.txt\"\r\nset /p code=<\"%~dp0code.txt\"\r\nexit /b %code%\r\n")
	writeFile(filepath.Join("install", "axiom.exe"), "old")
	writeFile("axiom.exe.new", "new")

	body := `
$ErrorActionPreference = 'Stop'
$GITHUB_OWNER = 'IGutierrezZ'
$GITHUB_REPO = 'axiom'
$BINARY_NAME = 'axiom'
$RELEASE_MINISIGN_PUBLIC_KEYS = 'KEYONE,KEYTWO'
function Write-Err { param([string]$Message) }
function Stop-WithError { param([string]$Message) throw $Message }
` + functions + `
$dir = '` + dir + `'
$fake = '` + fakeBin + `'
function Report($name, $block) {
    try { $value = & $block; Write-Output ("RESULT:{0}={1}" -f $name, $value) }
    catch { Write-Output ("RESULT:{0}=ERROR {1}" -f $name, $_.Exception.Message) }
}
Report 'exact' { Get-ExpectedChecksum -ChecksumsPath (Join-Path $dir 'checksums.txt') -AssetName 'axiom_1.2.3_windows_amd64.zip' }
Report 'missing' { Get-ExpectedChecksum -ChecksumsPath (Join-Path $dir 'checksums.txt') -AssetName 'axiom_1.2.3_windows_arm64.zip' }
Report 'duplicate' { Get-ExpectedChecksum -ChecksumsPath (Join-Path $dir 'dup.txt') -AssetName 'axiom_1.2.3_windows_amd64.zip' }
$env:Path = $env:SystemRoot + '\System32'
Report 'nominisign' { Test-ChecksumsSignature -ChecksumsPath (Join-Path $dir 'checksums.txt') -SignaturePath (Join-Path $dir 'sig') -Tag 'v1.2.3' }
$env:Path = $fake + ';' + $env:SystemRoot + '\System32'
Set-Content -LiteralPath (Join-Path $fake 'comment.txt') -Value 'repo=IGutierrezZ/axiom;tag=v1.2.3'
Set-Content -LiteralPath (Join-Path $fake 'code.txt') -Value '0'
Report 'verified' { Test-ChecksumsSignature -ChecksumsPath (Join-Path $dir 'checksums.txt') -SignaturePath (Join-Path $dir 'sig') -Tag 'v1.2.3' }
Set-Content -LiteralPath (Join-Path $fake 'comment.txt') -Value 'repo=IGutierrezZ/axiom;tag=v9.9.9'
Report 'othertag' { Test-ChecksumsSignature -ChecksumsPath (Join-Path $dir 'checksums.txt') -SignaturePath (Join-Path $dir 'sig') -Tag 'v1.2.3' }
Set-Content -LiteralPath (Join-Path $fake 'code.txt') -Value '1'
Report 'badsignature' { Test-ChecksumsSignature -ChecksumsPath (Join-Path $dir 'checksums.txt') -SignaturePath (Join-Path $dir 'sig') -Tag 'v1.2.3' }
Install-BinaryFile -Source (Join-Path $dir 'axiom.exe.new') -Destination (Join-Path $dir 'install\axiom.exe')
Write-Output ("RESULT:installed={0}" -f (Get-Content -LiteralPath (Join-Path $dir 'install\axiom.exe') -Raw).Trim())
Write-Output ("RESULT:leftovers={0}" -f @(Get-ChildItem -LiteralPath (Join-Path $dir 'install') -Filter '*.old').Count)
`
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePowerShellCommand(body))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("powershell: %v\n%s", err, output)
	}
	results := map[string]string{}
	for _, match := range regexp.MustCompile(`(?m)^RESULT:([a-z]+)=(.*?)\r?$`).FindAllStringSubmatch(string(output), -1) {
		results[match[1]] = match[2]
	}

	expectations := map[string]func(string) bool{
		"exact":     func(v string) bool { return v == digest },
		"missing":   func(v string) bool { return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "0 entries") },
		"duplicate": func(v string) bool { return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "2 entries") },
		"nominisign": func(v string) bool {
			return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "minisign is required")
		},
		"verified":     func(v string) bool { return v == "True" },
		"othertag":     func(v string) bool { return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "another release") },
		"badsignature": func(v string) bool { return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "does not verify") },
		"installed":    func(v string) bool { return v == "new" },
		"leftovers":    func(v string) bool { return v == "0" },
	}
	for name, ok := range expectations {
		value, present := results[name]
		if !present || !ok(value) {
			t.Errorf("%s = %q (present %v)\n%s", name, value, present, output)
		}
	}
}

// Both installers pin the release keys that the binary receives at build time
// from MINISIGN_PUBLIC_KEYS, which is not in the repository: one key, or two
// during a rotation, in the canonical grammar of the updater, and the same
// value in install.ps1 (F1-10) and install.sh (F1-5).
func TestInstallScriptsPinTheSameReleaseKeys(t *testing.T) {
	canonical := regexp.MustCompile(`^RW[A-Za-z0-9+/]{54}(,RW[A-Za-z0-9+/]{54})?$`)
	ps1 := regexp.MustCompile(`(?m)^\$RELEASE_MINISIGN_PUBLIC_KEYS = "([^"]*)"`).FindStringSubmatch(readRepositoryFile(t, "scripts", "install.ps1"))
	if ps1 == nil || !canonical.MatchString(ps1[1]) {
		t.Fatalf("install.ps1 must pin one or two canonical minisign public keys, got %v", ps1)
	}
	sh := regexp.MustCompile(`(?m)^RELEASE_MINISIGN_PUBLIC_KEYS="([^"]*)"`).FindStringSubmatch(readInstallSh(t))
	if sh == nil || !canonical.MatchString(sh[1]) {
		t.Fatalf("install.sh must pin one or two canonical minisign public keys, got %v", sh)
	}
	if sh[1] != ps1[1] {
		t.Errorf("install.sh pins %q but install.ps1 pins %q", sh[1], ps1[1])
	}
}

// The binary install, which stops before downloading when minisign is missing,
// is part of the documented contract (F1-10); the updater never runs a remote script.
func TestWindowsInstallScriptInstallsTheVerifiedReleaseZip(t *testing.T) {
	installer := readRepositoryFile(t, "scripts", "install.ps1")
	for _, required := range []string{
		"function Install-ViaBinary",
		`"{0}_{1}_windows_{2}.zip"`,
		"checksums.txt.minisig",
		"Get-FileHash -LiteralPath $zipPath -Algorithm SHA256",
		"function Assert-Minisign",
		"minisign is required to verify the release signature",
		"winget install jedisct1.minisign",
		`"repo=$GITHUB_OWNER/$GITHUB_REPO;tag=$Tag"`,
		`Join-Path $env:LOCALAPPDATA "Programs\Axiom\bin"`,
		"Confirm-UserPath -Dir $InstallDir",
	} {
		if !strings.Contains(installer, required) {
			t.Errorf("install.ps1 is missing %q", required)
		}
	}
	for _, forbidden := range []string{"Unblock-File", "Set-ExecutionPolicy", "-SkipCertificateCheck"} {
		if strings.Contains(installer, forbidden) {
			t.Errorf("install.ps1 must not contain %q", forbidden)
		}
	}
	strategy := readRepositoryFile(t, "internal", "update", "upgrade", "strategy.go")
	instructions := readRepositoryFile(t, "internal", "update", "instructions.go")
	for name, content := range map[string]string{"strategy.go": strategy, "instructions.go": instructions} {
		for _, forbidden := range []string{"scripts/install.ps1", "ExecutionPolicy", "Invoke-Expression"} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s runs a remote Windows script path %q", name, forbidden)
			}
		}
	}
}
