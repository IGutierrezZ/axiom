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

// install.ps1 -Version (o AXIOM_VERSION) instala esa release en lugar de la última,
// sin consultar la API de GitHub, con la misma verificación. Se carga el script
// entero sin su `Main @args` final y se sustituyen la consulta a la API y la
// instalación por dobles: no descarga ni instala nada.
func TestInstallPs1InstallsTheRequestedVersion(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("install.ps1 runs on Windows")
	}
	powershell, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skipf("powershell.exe required: %v", err)
	}
	script := strings.ReplaceAll(readRepositoryFile(t, "scripts", "install.ps1"), "\r\n", "\n")
	trimmed := strings.TrimSuffix(strings.TrimRight(script, "\n"), "Main @args")
	if trimmed == strings.TrimRight(script, "\n") {
		t.Fatal("scripts/install.ps1 must end with Main @args")
	}

	body := trimmed + `
Remove-Item Env:AXIOM_CHANNEL -ErrorAction SilentlyContinue
Remove-Item Env:AXIOM_VERSION -ErrorAction SilentlyContinue
function Show-Banner {}
function Write-Err { param([string]$Message) }
function Stop-WithError { param([string]$Message) throw $Message }
function Get-Platform { 'amd64' }
$script:apiCalls = 0
function Invoke-RestMethod { $script:apiCalls++; return [pscustomobject]@{ tag_name = 'v9.9.9' } }
function Install-ViaBinary { param([string]$Arch, [string]$InstallDir, [string]$RequestedVersion = '') throw ('INSTALL:' + $RequestedVersion) }
function Install-ViaGo { throw 'GO' }
function Report($name, $block) {
    try { $value = & $block; Write-Output ("RESULT:{0}={1}" -f $name, $value) }
    catch { Write-Output ("RESULT:{0}=ERROR {1}" -f $name, $_.Exception.Message) }
}
Report 'requested' { Get-ReleaseVersion -Requested 'v1.2.3' }
Report 'requestedapi' { $script:apiCalls }
Report 'latest' { Get-ReleaseVersion -Requested '' }
Report 'latestapi' { $script:apiCalls }
Report 'withoutv' { Get-ReleaseVersion -Requested '1.2.3' }
Report 'prerelease' { Get-ReleaseVersion -Requested 'v1.2.3-rc.1' }
Report 'uppercase' { Get-ReleaseVersion -Requested 'V1.2.3' }
Report 'leadingzero' { Get-ReleaseVersion -Requested 'v1.02.3' }
Report 'main' { Main -Version v1.2.3 }
Report 'mainenv' { $env:AXIOM_VERSION = 'v1.2.4'; try { Main } finally { Remove-Item Env:AXIOM_VERSION } }
Report 'mainlatest' { Main }
Report 'mainbad' { Main -Version 1.2.3 }
Report 'mainbeta' { Main -Channel beta }
Report 'mainchannelenv' { $env:AXIOM_CHANNEL = 'beta'; try { Main } finally { Remove-Item Env:AXIOM_CHANNEL } }
Report 'maingo' { Main -Version v1.2.3 -Method go }
`
	// The whole script does not fit in -EncodedCommand: it runs from a file.
	harness := filepath.Join(t.TempDir(), "install-version-harness.ps1")
	if err := os.WriteFile(harness, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, powershell, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", harness)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("powershell: %v\n%s", err, output)
	}
	results := map[string]string{}
	for _, match := range regexp.MustCompile(`(?m)^RESULT:([a-z]+)=(.*?)\r?$`).FindAllStringSubmatch(string(output), -1) {
		results[match[1]] = match[2]
	}

	refused := func(v string) bool {
		return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "no es una etiqueta estable exacta") && strings.Contains(v, "vX.Y.Z")
	}
	onlyBinary := func(v string) bool {
		return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "solo se aplica al binario publicado")
	}
	expectations := map[string]func(string) bool{
		"requested":    func(v string) bool { return v == "1.2.3" },
		"requestedapi": func(v string) bool { return v == "0" },
		"latest":       func(v string) bool { return v == "9.9.9" },
		"latestapi":    func(v string) bool { return v == "1" },
		"withoutv":     refused,
		"prerelease":   refused,
		"uppercase":    refused,
		"leadingzero":  refused,
		"main":         func(v string) bool { return v == "ERROR INSTALL:v1.2.3" },
		"mainenv":      func(v string) bool { return v == "ERROR INSTALL:v1.2.4" },
		"mainlatest":   func(v string) bool { return v == "ERROR INSTALL:" },
		// El formato se comprueba en Main, antes de llegar a la instalación.
		"mainbad": refused,
		// El canal beta se retiró: -Channel es un parámetro desconocido y AXIOM_CHANNEL se
		// ignora con un aviso.
		"mainbeta": func(v string) bool {
			return strings.HasPrefix(v, "ERROR ") && strings.Contains(v, "Channel") && !strings.Contains(v, "INSTALL")
		},
		"mainchannelenv": func(v string) bool { return v == "ERROR INSTALL:" },
		"maingo":         onlyBinary,
	}
	for name, ok := range expectations {
		value, present := results[name]
		if !present || !ok(value) {
			t.Errorf("%s = %q (present %v)\n%s", name, value, present, output)
		}
	}
	if got := strings.Count(string(output), "AXIOM_CHANNEL=beta ya no tiene efecto"); got != 1 {
		t.Errorf("el aviso de AXIOM_CHANNEL aparece %d veces, quiero 1\n%s", got, output)
	}
}
