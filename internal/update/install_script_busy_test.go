package update

import (
	"context"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Install-BinaryFile reintenta los movimientos que Windows rechaza un instante
// porque un antivirus retiene el fichero. La prueba ejecuta las funciones reales
// de install.ps1 con un Move-Item falso que falla como lo hace el retenido
// (IOException con ERROR_SHARING_VIOLATION) y un Start-Sleep que solo anota.
func TestInstallPs1RetriesMovesWhileTheBinaryIsHeld(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("install.ps1 runs on Windows")
	}
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skipf("powershell.exe required: %v", err)
	}
	script := readRepositoryFile(t, "scripts", "install.ps1")
	functions := extractPowerShellBlock(t, script, "# Reports whether a failed move is a sharing", "function Install-ViaBinary {")

	body := `
$ErrorActionPreference = 'Stop'
$BINARY_NAME = 'axiom'
function Stop-WithError { param([string]$Message) throw $Message }
$script:held = @{}
$script:codes = @{}
$script:sleeps = @()
function Start-Sleep { param([int]$Milliseconds) $script:sleeps += $Milliseconds }
function Move-Item {
    [CmdletBinding()]
    param([string]$LiteralPath, [string]$Destination, [switch]$Force)
    if ($script:held[$LiteralPath] -gt 0) {
        $script:held[$LiteralPath]--
        throw [System.IO.IOException]::new('The process cannot access the file because it is being used by another process.', $script:codes[$LiteralPath])
    }
    Microsoft.PowerShell.Management\Move-Item -LiteralPath $LiteralPath -Destination $Destination -Force:$Force -ErrorAction Stop
}
` + functions + `
$root = '` + t.TempDir() + `'
function Run($name, [int]$sourceHeld, [int]$destinationHeld, [int]$code) {
    $dir = Join-Path $root $name
    New-Item -ItemType Directory -Path $dir | Out-Null
    $source = Join-Path $dir 'axiom.exe.new'
    $destination = Join-Path $dir 'axiom.exe'
    Set-Content -LiteralPath $source -Value 'new' -NoNewline
    Set-Content -LiteralPath $destination -Value 'old' -NoNewline
    $script:held = @{ $source = $sourceHeld; $destination = $destinationHeld }
    $script:codes = @{ $source = $code; $destination = $code }
    $script:sleeps = @()
    try { Install-BinaryFile -Source $source -Destination $destination; $outcome = 'ok' }
    catch { $outcome = 'ERROR ' + $_.Exception.Message }
    $content = Get-Content -LiteralPath $destination -Raw
    Write-Output ("RESULT:{0}={1}|{2}|{3}" -f $name, $content, ($script:sleeps -join ','), $outcome)
}
$sharing = -2147024864
$notFound = -2147024894
Run 'source' 2 0 $sharing
Run 'aside' 0 1 $sharing
Run 'persistent' 99 0 $sharing
Run 'other' 1 0 $notFound
`
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePowerShellCommand(body))
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("powershell: %v\n%s", err, output)
	}
	results := map[string][]string{}
	for _, match := range regexp.MustCompile(`(?m)^RESULT:([a-z]+)=(.*?)\r?$`).FindAllStringSubmatch(string(output), -1) {
		results[match[1]] = strings.SplitN(match[2], "|", 3)
	}

	expectations := map[string]func(content, sleeps, outcome string) bool{
		// Dos rechazos del binario nuevo: dos esperas y queda instalado.
		"source": func(c, s, o string) bool { return c == "new" && s == "100,250" && o == "ok" },
		// Un rechazo al apartar el binario en uso: una espera y queda instalado.
		"aside": func(c, s, o string) bool { return c == "new" && s == "100" && o == "ok" },
		// Retenido siempre: cinco esperas, el anterior restaurado y un mensaje que dice qué hacer.
		"persistent": func(c, s, o string) bool {
			return c == "old" && s == "100,250,500,750,1000" &&
				strings.HasPrefix(o, "ERROR Could not install") && strings.Contains(o, "still in use by another program")
		},
		// Otro error no se reintenta.
		"other": func(c, s, o string) bool {
			return c == "old" && s == "" && strings.HasPrefix(o, "ERROR Could not install")
		},
	}
	for name, ok := range expectations {
		parts, present := results[name]
		if !present || len(parts) != 3 || !ok(parts[0], parts[1], parts[2]) {
			t.Errorf("%s = %q (present %v)\n%s", name, parts, present, output)
		}
	}
}
