#Requires -Version 5.1
<#
.SYNOPSIS
    Axiom installer for Windows.

.DESCRIPTION
    The stable channel (default) downloads the published Windows zip of the
    latest release, checks its SHA-256 against checksums.txt and installs
    axiom.exe in a per-user folder that it adds to the user PATH. No Go is
    needed. The binary is not Authenticode-signed: its integrity comes from
    checksums.txt, which each release signs with minisign. The script requires
    minisign.exe on PATH (winget install jedisct1.minisign) and verifies that
    signature with the release keys pinned below; without it, it stops before
    downloading anything. Later upgrades (axiom upgrade) verify the signature
    from the binary.

    The beta channel (also "nightly") builds main with go install and needs Go
    1.27.4 or newer. It also runs piped (irm <raw script URL> | iex), the
    one-line install documented in the README; parameters live inside Main so no
    top-level param block breaks that form.

    -Version vX.Y.Z (or $env:AXIOM_VERSION, which also works piped) installs
    that published release instead of the latest one, for instance to go back
    to the previous version, with the same signature and checksum checks. It
    only accepts an exact stable tag and only applies to the binary install.

.EXAMPLE
    .\install.ps1

.EXAMPLE
    # Instala una version concreta (por ejemplo, la anterior).
    .\install.ps1 -Version v3.10.0

.EXAMPLE
    # Install the binary in another folder.
    .\install.ps1 -InstallDir "$env:USERPROFILE\bin"

.EXAMPLE
    .\install.ps1 -Method go -Channel beta

.EXAMPLE
    # Do not start the dashboard server when you sign in to Windows.
    .\install.ps1 -NoAutostart

.EXAMPLE
    # Install without creating the Start menu shortcut.
    .\install.ps1 -NoShortcut

.NOTES
    After a verified install on Windows the script (1) creates an "Axiom" shortcut
    in the Start menu that runs "axiom ui --detach" (starts the local dashboard
    server in the background and opens it in the browser) and (2) registers a
    per-user scheduled task named "Axiom" that runs "axiom ui --detach --no-browser"
    at sign-in (no elevation needed) and starts it once. Install the dashboard as an
    app from Chrome or Edge and pin that icon; the task keeps the server running.
    -NoShortcut skips the shortcut, -NoAutostart skips the task. Failures only warn.
    To remove the task: Unregister-ScheduledTask -TaskName Axiom -Confirm:$false
    (there is no uninstall script; delete the Start menu shortcut by hand).
#>

$ErrorActionPreference = "Stop"

# Ensure UTF-8 output so Unicode characters render correctly on all terminals.
$null = & chcp 65001 2>$null
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch {}

$GITHUB_OWNER = "IGutierrezZ"
$GITHUB_REPO = "axiom"
$BINARY_NAME = "axiom"
$AUTOSTART_TASK_NAME = "Axiom"
# Release signing keys (minisign public keys, comma-separated during a
# rotation). They must match the MINISIGN_PUBLIC_KEYS repository variable that
# the release embeds in every binary; docs/release-signing.md explains rotation.
$RELEASE_MINISIGN_PUBLIC_KEYS = "RWRN6hEVI0IMOScISOw3RQOo0FdFhdoh+rSZVQ2rghaz9f6jM/DkEgmQ"
$DEFAULT_INSTALL_DIR = Join-Path $env:LOCALAPPDATA "Programs\Axiom\bin"
# An exact stable release tag, the only kind the release pipeline signs: both
# the latest release and a requested -Version must match it.
$STABLE_TAG_PATTERN = '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'

function Write-Info    { param([string]$Message) Write-Host "[info]    $Message" -ForegroundColor Blue }
function Write-Success { param([string]$Message) Write-Host "[ok]      $Message" -ForegroundColor Green }
function Write-Warn    { param([string]$Message) Write-Host "[warn]    $Message" -ForegroundColor Yellow }
function Write-Err     { param([string]$Message) Write-Host "[error]   $Message" -ForegroundColor Red }
function Write-Step    { param([string]$Message) Write-Host "`n==> $Message" -ForegroundColor Cyan }

function Stop-WithError {
    param([string]$Message)
    Write-Err $Message
    # throw, not exit: under "irm | iex" the script runs in the caller's session
    # and exit would close the terminal before the error can be read.
    throw $Message
}

function Show-Banner {
    Write-Host ""
    Write-Host "     _             _                     " -ForegroundColor Cyan
    Write-Host "    / \   __  __ (_)  ___   _ __ ___     " -ForegroundColor Cyan
    Write-Host "   / _ \  \ \/ / | | / _ \ | '_ ` _ \    " -ForegroundColor Cyan
    Write-Host "  / ___ \  >  <  | || (_) || | | | | |   " -ForegroundColor Cyan
    Write-Host " /_/   \_\/_/\_\ |_| \___/ |_| |_| |_|   " -ForegroundColor Cyan
    Write-Host ""
    Write-Host "  Axiom - Ecosystem, Frameworks, Workflows" -ForegroundColor DarkGray
    Write-Host ""
}

function Get-Platform {
    Write-Step "Detecting platform"
    if (-not [Environment]::Is64BitOperatingSystem) {
        Stop-WithError "32-bit Windows is not supported."
    }
    $arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64" -or $env:PROCESSOR_ARCHITEW6432 -eq "ARM64") { "arm64" } else { "amd64" }
    Write-Success "Platform: Windows ($arch)"
    return $arch
}

function Test-Prerequisites {
    Write-Step "Checking prerequisites"
    if (-not (Get-Command "go" -ErrorAction SilentlyContinue)) {
        Stop-WithError "The beta channel builds main from source and needs Go 1.27.4 or newer. Install it with: winget install --id GoLang.Go -e (or from https://go.dev/dl/), open a new terminal so PATH is refreshed, then run this installer again. The stable channel needs no Go."
    }
    Write-Success "Go is available"
}

function Get-InstallMethod {
    param([string]$Forced, [string]$Channel)

    if ($Channel -eq "beta") {
        if ($Forced -eq "binary") {
            Stop-WithError "The beta channel has no published binary: it builds main with go install. Use -Method go, or the stable channel for the binary."
        }
        Write-Info "Using beta channel - installing $BINARY_NAME from main via go install"
        return "go"
    }
    if ($Forced -eq "go") {
        Write-Info "Using source installation via go install"
        return "go"
    }
    Write-Info "Using the published Windows binary"
    return "binary"
}

function Install-ViaGo {
    param([string]$Channel = "stable")

    Write-Step "Installing via go install"
    $version = if ($Channel -eq "beta") { "main" } else { "latest" }
    # /v4 is part of the module path, not decoration: Go refuses to resolve a
    # module whose tags are v4.x unless the import path carries the major
    # version suffix. The owner keeps its exact case (IGutierrezZ): Go compares the
    # module path declared in go.mod case-sensitively, so a lowercased owner fails
    # with "module declares its path as ... but was required as ...".
    $goPackage = "github.com/$GITHUB_OWNER/$GITHUB_REPO/v4/cmd/$BINARY_NAME@$version"
    Write-Info "Running: go install $goPackage"

    if ($Channel -eq "beta") {
        Add-GoEnvPattern -Name "GONOSUMDB" -Pattern "github.com/IGutierrezZ/axiom/v4"
        Add-GoEnvPattern -Name "GOPRIVATE" -Pattern "github.com/IGutierrezZ/axiom/v4"
        Add-GoEnvPattern -Name "GONOPROXY" -Pattern "github.com/IGutierrezZ/axiom/v4"
    }

    & go install $goPackage
    if ($LASTEXITCODE -ne 0) {
        Stop-WithError "Failed to install via go install. Make sure Go is properly configured."
    }

    $gobin = & go env GOBIN 2>$null
    if (-not $gobin) {
        $gopath = & go env GOPATH 2>$null
        $gobin = Join-Path $gopath "bin"
    }
    Confirm-UserPath -Dir $gobin
    Write-Success "Installed $BINARY_NAME from source via go install"
    return (Join-Path $gobin "$BINARY_NAME.exe")
}

function Get-LatestReleaseVersion {
    $api = "https://api.github.com/repos/$GITHUB_OWNER/$GITHUB_REPO/releases/latest"
    try {
        $release = Invoke-RestMethod -Uri $api -Headers @{ "User-Agent" = "axiom-install" } -UseBasicParsing
    } catch {
        Stop-WithError ("Could not read the latest release from {0}: {1}" -f $api, $_.Exception.Message)
    }
    $tag = [string]$release.tag_name
    if ($tag -cnotmatch $STABLE_TAG_PATTERN) {
        Stop-WithError ("The latest release tag is not an exact stable version: '{0}'" -f $tag)
    }
    return $tag.Substring(1)
}

# Stops unless $Tag, the version requested with -Version or AXIOM_VERSION, is an
# exact stable release tag.
function Assert-RequestedVersion {
    param([string]$Tag)
    if ($Tag -cnotmatch $STABLE_TAG_PATTERN) {
        Stop-WithError ("La version pedida '{0}' no es una etiqueta estable exacta: usa el formato vX.Y.Z, por ejemplo v3.10.0. No se ha instalado nada." -f $Tag)
    }
}

# Returns the version (without the v) of the release to install: the requested
# tag when there is one, without asking the GitHub API, or else the latest
# release. A tag that does not exist fails when its files are downloaded.
function Get-ReleaseVersion {
    param([string]$Requested)
    if (-not $Requested) {
        return Get-LatestReleaseVersion
    }
    Assert-RequestedVersion -Tag $Requested
    Write-Info ("Version pedida: {0} (no se consulta la ultima release)" -f $Requested)
    return $Requested.Substring(1)
}

# Returns the SHA-256 that checksums.txt lists for $AssetName. The name must
# appear on exactly one line and match exactly: a prefix or a second entry
# fails, so the manifest cannot be ambiguous about which digest applies.
function Get-ExpectedChecksum {
    param([string]$ChecksumsPath, [string]$AssetName)

    $found = @()
    foreach ($line in Get-Content -LiteralPath $ChecksumsPath) {
        $fields = $line.Trim() -split '\s+'
        if ($fields.Count -eq 2 -and $fields[1].TrimStart('*') -ceq $AssetName) {
            $found += $fields[0]
        }
    }
    if ($found.Count -ne 1) {
        Stop-WithError ("checksums.txt lists {0} entries for {1}; expected exactly one." -f $found.Count, $AssetName)
    }
    if ($found[0] -notmatch '^[0-9a-fA-F]{64}$') {
        Stop-WithError ("checksums.txt has a malformed digest for {0}." -f $AssetName)
    }
    return $found[0].ToLowerInvariant()
}

# The signature of checksums.txt is what authenticates the release: the
# checksum alone comes from the same place as the zip. Like install.sh, the
# install stops before downloading anything when minisign is missing.
function Assert-Minisign {
    if (-not (Get-Command "minisign" -ErrorAction SilentlyContinue)) {
        Stop-WithError "minisign is required to verify the release signature and was not found. Install it (winget install jedisct1.minisign), open a new terminal so PATH is refreshed, and run this installer again. Nothing was installed."
    }
}

# Verifies the minisign signature of checksums.txt. Returns $true when it
# verifies; a missing minisign or any failed verification stops the install.
function Test-ChecksumsSignature {
    param([string]$ChecksumsPath, [string]$SignaturePath, [string]$Tag)

    Assert-Minisign
    $minisign = Get-Command "minisign"
    $expectedComment = "repo=$GITHUB_OWNER/$GITHUB_REPO;tag=$Tag"
    foreach ($key in $RELEASE_MINISIGN_PUBLIC_KEYS.Split(',')) {
        # Windows PowerShell 5.1 turns a native command's stderr into a
        # terminating error under "Stop"; a key that does not match must only
        # move on to the next one.
        $previousPreference = $ErrorActionPreference
        $ErrorActionPreference = "Continue"
        try {
            $trusted = & $minisign.Source -V -Q -m $ChecksumsPath -x $SignaturePath -P $key.Trim() 2>$null
            $exitCode = $LASTEXITCODE
        } finally {
            $ErrorActionPreference = $previousPreference
        }
        if ($exitCode -eq 0) {
            if (([string]$trusted).Trim() -cne $expectedComment) {
                Stop-WithError ("The checksums.txt signature belongs to another release: '{0}', expected '{1}'." -f ([string]$trusted).Trim(), $expectedComment)
            }
            return $true
        }
    }
    Stop-WithError "The minisign signature of checksums.txt does not verify with the pinned release keys. Nothing was installed."
}

# Reports whether a failed move is a sharing, lock or access violation: the
# refusal Windows gives for a moment while another program (an antivirus or EDR
# scan, the search indexer) holds the file.
function Test-BusyFileError {
    param([System.Exception]$Exception)
    for ($e = $Exception; $null -ne $e; $e = $e.InnerException) {
        if ($e -is [System.UnauthorizedAccessException]) { return $true }
        $code = $e.HResult -band 0xFFFF
        if ($e -is [System.IO.IOException] -and ($code -eq 32 -or $code -eq 33)) { return $true }
    }
    return $false
}

# Moves $Path to $Destination and retries a busy refusal with the bounded
# backoff of `axiom upgrade` (about 2.6 s). Any other error is thrown at once;
# a file still held after the last attempt names $Busy and what to do.
function Move-BusyItem {
    param([string]$Path, [string]$Destination, [string]$Busy, [switch]$Force)
    $delays = @(100, 250, 500, 750, 1000)
    for ($attempt = 0; ; $attempt++) {
        try {
            Move-Item -LiteralPath $Path -Destination $Destination -Force:$Force -ErrorAction Stop
            return
        } catch {
            if (-not (Test-BusyFileError $_.Exception)) { throw }
            if ($attempt -ge $delays.Count) {
                throw ("{0} is still in use by another program (for example an antivirus scan or a running axiom): close it and run the installer again. {1}" -f $Busy, $_.Exception.Message)
            }
            Start-Sleep -Milliseconds $delays[$attempt]
        }
    }
}

# Puts $Source at $Destination. A running axiom.exe cannot be overwritten on
# Windows, only renamed, so the current one is moved aside to a unique .old
# name first and moved back if the new one cannot take its place.
function Install-BinaryFile {
    param([string]$Source, [string]$Destination)

    $aside = $null
    if (Test-Path -LiteralPath $Destination) {
        $aside = "{0}.{1}.old" -f $Destination, (Get-Date -Format "yyyyMMddTHHmmssfff")
        try {
            Move-BusyItem -Path $Destination -Destination $aside -Busy $Destination
        } catch {
            Stop-WithError ("Could not move {0} aside: {1}" -f $Destination, $_.Exception.Message)
        }
    }
    try {
        Move-BusyItem -Path $Source -Destination $Destination -Busy $Destination
    } catch {
        if ($aside) { Move-BusyItem -Path $aside -Destination $Destination -Busy $Destination -Force }
        Stop-WithError ("Could not install {0}: {1}" -f $Destination, $_.Exception.Message)
    }
    if ($aside) { Remove-Item -LiteralPath $aside -Force -ErrorAction SilentlyContinue }
    $dir = Split-Path -Parent $Destination
    Get-ChildItem -LiteralPath $dir -Filter "$BINARY_NAME.exe.*.old" -ErrorAction SilentlyContinue |
        Remove-Item -Force -ErrorAction SilentlyContinue
}

function Install-ViaBinary {
    param([string]$Arch, [string]$InstallDir, [string]$RequestedVersion = "")

    Write-Step "Installing the published Windows binary"
    Assert-Minisign
    # Windows PowerShell 5.1 may default to TLS 1.0; GitHub requires 1.2.
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $ProgressPreference = "SilentlyContinue"

    $version = Get-ReleaseVersion -Requested $RequestedVersion
    $tag = "v$version"
    $assetName = "{0}_{1}_windows_{2}.zip" -f $BINARY_NAME, $version, $Arch
    $baseUrl = "https://github.com/$GITHUB_OWNER/$GITHUB_REPO/releases/download/$tag"
    Write-Info "Release: $tag ($assetName)"

    $work = Join-Path ([IO.Path]::GetTempPath()) ("axiom-install-" + [Guid]::NewGuid().ToString("N"))
    New-Item -ItemType Directory -Path $work | Out-Null
    try {
        $zipPath = Join-Path $work $assetName
        $checksumsPath = Join-Path $work "checksums.txt"
        $signaturePath = Join-Path $work "checksums.txt.minisig"
        try {
            Invoke-WebRequest -Uri "$baseUrl/checksums.txt" -OutFile $checksumsPath -UseBasicParsing
            Invoke-WebRequest -Uri "$baseUrl/checksums.txt.minisig" -OutFile $signaturePath -UseBasicParsing
            Invoke-WebRequest -Uri "$baseUrl/$assetName" -OutFile $zipPath -UseBasicParsing
        } catch {
            Stop-WithError ("Could not download the release files from {0}: {1}" -f $baseUrl, $_.Exception.Message)
        }

        if (Test-ChecksumsSignature -ChecksumsPath $checksumsPath -SignaturePath $signaturePath -Tag $tag) {
            Write-Success "Signature of checksums.txt verified with minisign"
        }

        $expected = Get-ExpectedChecksum -ChecksumsPath $checksumsPath -AssetName $assetName
        $actual = (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($actual -ne $expected) {
            Stop-WithError ("Checksum mismatch for {0}: expected {1}, got {2}. Nothing was installed." -f $assetName, $expected, $actual)
        }
        Write-Success "SHA-256 of $assetName matches checksums.txt"

        $extractDir = Join-Path $work "extract"
        Expand-Archive -LiteralPath $zipPath -DestinationPath $extractDir
        $candidates = @(Get-ChildItem -LiteralPath $extractDir -Recurse -File -Filter "$BINARY_NAME.exe")
        if ($candidates.Count -ne 1) {
            Stop-WithError ("The release zip holds {0} copies of {1}.exe; expected exactly one." -f $candidates.Count, $BINARY_NAME)
        }

        if (-not (Test-Path -LiteralPath $InstallDir)) {
            New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
        }
        $destination = Join-Path $InstallDir "$BINARY_NAME.exe"
        $staged = Join-Path $InstallDir ("{0}.exe.new" -f $BINARY_NAME)
        Copy-Item -LiteralPath $candidates[0].FullName -Destination $staged -Force
        Install-BinaryFile -Source $staged -Destination $destination
    } finally {
        Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue
    }

    Confirm-UserPath -Dir $InstallDir
    Write-Success "Installed $BINARY_NAME $version at $destination"
    return $destination
}

function ConvertTo-PathKey {
    param([string]$Value)

    $text = $Value.Trim().Trim('"')
    # Keep a drive root such as C:\ intact; drop the trailing separator otherwise.
    if ($text.Length -gt 3) { $text = $text.TrimEnd('\', '/') }
    return $text
}

function Test-PathListContains {
    param([string]$List, [string]$Dir)

    $target = ConvertTo-PathKey $Dir
    foreach ($entry in $List.Split(';')) {
        if (-not $entry.Trim()) { continue }
        $literal = ConvertTo-PathKey $entry
        $expanded = ConvertTo-PathKey ([Environment]::ExpandEnvironmentVariables($literal))
        if ($literal -ieq $target -or $expanded -ieq $target) { return $true }
    }
    return $false
}

# Adds $Dir to the user PATH (HKCU\Environment) without touching anything else.
# Same criterion as internal/system/path.go: the raw value is read without
# expanding %VARS%, the registry value kind is kept (REG_EXPAND_SZ when the
# value does not exist), and the entry is not added twice. Returns "added" or
# "present". $SubKey only exists so a test can use a scratch key; the
# environment-change broadcast is sent for the real Environment key only.
function Add-ToUserPath {
    param([string]$Dir, [string]$SubKey = "Environment")

    $Dir = $Dir.Trim().Trim('"')
    $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($SubKey)
    $changed = $false
    try {
        $current = [string]$key.GetValue("Path", "", [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
        $kind = [Microsoft.Win32.RegistryValueKind]::ExpandString
        if ($key.GetValueNames() -contains "Path") { $kind = $key.GetValueKind("Path") }
        if (Test-PathListContains -List $current -Dir $Dir) { return "present" }
        $updated = $Dir
        if ($current.Trim()) { $updated = "{0};{1}" -f $Dir, $current }
        $key.SetValue("Path", $updated, $kind)
        $changed = $true
    } finally {
        $key.Close()
    }
    if ($changed -and $SubKey -eq "Environment") {
        try {
            Add-Type -TypeDefinition 'using System; using System.Runtime.InteropServices; public static class AxiomPathNotification { [DllImport("user32.dll", CharSet = CharSet.Unicode, SetLastError = true)] public static extern IntPtr SendMessageTimeout(IntPtr hWnd, uint msg, UIntPtr wParam, string lParam, uint flags, uint timeout, out UIntPtr result); }' -ErrorAction Stop
            $result = [UIntPtr]::Zero
            [void][AxiomPathNotification]::SendMessageTimeout([IntPtr]0xffff, 0x1a, [UIntPtr]::Zero, "Environment", 2, 1000, [ref]$result)
        } catch { }
    }
    return "added"
}

# Makes sure $Dir is reachable from new terminals: nothing when it is already in
# this session's PATH or AXIOM_NO_PERSISTENT_PATH=1; otherwise it is added to
# the user PATH and to $env:Path, and a manual hint is shown if that fails.
function Confirm-UserPath {
    param([string]$Dir)

    if (Test-PathListContains -List $env:Path -Dir $Dir) { return }
    if ($env:AXIOM_NO_PERSISTENT_PATH -ne "1" -and $env:OS -eq "Windows_NT") {
        try {
            $result = Add-ToUserPath -Dir $Dir
            $env:Path = "{0};{1}" -f $Dir, $env:Path
            if ($result -eq "added") {
                Write-Success "Added $Dir to your user PATH"
            }
            Write-Warn "Open a new terminal so the PATH change takes effect everywhere."
            return
        } catch {
            Write-Warn ("Could not update the user PATH: {0}" -f $_.Exception.Message)
        }
    }
    Write-Warn "$Dir is not in your PATH"
    Write-Warn "Add it to your PATH environment variable."
}

function Add-GoEnvPattern {
    param(
        [string]$Name,
        [string]$Pattern
    )

    $current = [Environment]::GetEnvironmentVariable($Name, "Process")
    if (-not $current) {
        Set-Item -Path "Env:$Name" -Value $Pattern
        return
    }

    $patterns = $current.Split(",", [System.StringSplitOptions]::RemoveEmptyEntries).Trim()
    if ($patterns -contains $Pattern) { return }
    Set-Item -Path "Env:$Name" -Value ("{0},{1}" -f $Pattern, $current)
}

function Test-Installation {
    param([string]$BinaryPath)

    Write-Step "Verifying installation"
    if (-not $BinaryPath -or -not (Test-Path -LiteralPath $BinaryPath)) {
        Write-Warn "Could not verify $BinaryPath."
        return
    }

    # The binary only honors AXIOM_NO_SELF_UPDATE (internal/app/selfupdate.go);
    # any other name would let this version check trigger a self-update.
    $env:AXIOM_NO_SELF_UPDATE = "1"
    $versionOutput = & $BinaryPath --version 2>&1
    Remove-Item Env:AXIOM_NO_SELF_UPDATE -ErrorAction SilentlyContinue
    Write-Success "$BINARY_NAME installed at $BinaryPath`: $versionOutput"

    # An older axiom.exe earlier in PATH (for example one built with go install)
    # would still win in new terminals.
    $resolved = Get-Command "$BINARY_NAME.exe" -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($resolved -and $resolved.Source -and ($resolved.Source -ine $BinaryPath)) {
        Write-Warn ("{0} resolves first to {1}. Remove that copy or put {2} earlier in PATH." -f $BINARY_NAME, $resolved.Source, (Split-Path -Parent $BinaryPath))
    }
    return $BinaryPath
}

function New-AxiomShortcut {
    param(
        [string]$Path,
        [string]$Target,
        [string]$Arguments,
        [string]$Description,
        [int]$WindowStyle = 1
    )

    $dir = Split-Path -Parent $Path
    if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir -Force | Out-Null }
    $shell = New-Object -ComObject WScript.Shell
    $link = $shell.CreateShortcut($Path)
    $link.TargetPath = $Target
    $link.Arguments = $Arguments
    $link.WorkingDirectory = $HOME
    $link.WindowStyle = $WindowStyle
    $link.Description = $Description
    $link.IconLocation = "$Target,0"
    $link.Save()
}

function New-AxiomShortcuts {
    param([string]$BinaryPath)

    Write-Step "Creating shortcut"
    # The shortcut is optional: any failure here warns and lets the install finish.
    if ($env:OS -ne "Windows_NT") {
        Write-Warn "Shortcuts are only created on Windows. Skipping."
        return $false
    }
    if (-not $BinaryPath) {
        Write-Warn "Axiom binary not verified; skipping shortcut."
        return $false
    }
    try {
        $startMenu = Join-Path ([Environment]::GetFolderPath("Programs")) "Axiom.lnk"
        New-AxiomShortcut -Path $startMenu -Target $BinaryPath -Arguments "ui --detach" -Description "Abre el panel local de Axiom" -WindowStyle 7
        Write-Success "Start menu shortcut: $startMenu"
        return $true
    } catch {
        Write-Warn ("Could not create the shortcut: {0}" -f $_.Exception.Message)
        return $false
    }
}

function Register-AxiomLogonTask {
    param([string]$BinaryPath)

    Write-Step "Registering sign-in autostart"
    # Optional: any failure here warns and lets the install finish. A per-user
    # task needs no elevation.
    if ($env:OS -ne "Windows_NT") {
        Write-Warn "The scheduled task is only created on Windows. Skipping."
        return $false
    }
    if (-not $BinaryPath) {
        Write-Warn "Axiom binary not verified; skipping the scheduled task."
        return $false
    }
    try {
        $user = [System.Security.Principal.WindowsIdentity]::GetCurrent().Name
        $action = New-ScheduledTaskAction -Execute $BinaryPath -Argument "ui --detach --no-browser" -WorkingDirectory $HOME
        $trigger = New-ScheduledTaskTrigger -AtLogOn -User $user
        $trigger.Delay = "PT30S"
        $principal = New-ScheduledTaskPrincipal -UserId $user -LogonType Interactive -RunLevel Limited
        $settings = New-ScheduledTaskSettingsSet `
            -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
            -ExecutionTimeLimit ([TimeSpan]::Zero) `
            -RestartCount 5 -RestartInterval (New-TimeSpan -Minutes 1) `
            -MultipleInstances IgnoreNew
        Register-ScheduledTask -TaskName $AUTOSTART_TASK_NAME -Action $action -Trigger $trigger `
            -Principal $principal -Settings $settings `
            -Description "Starts the local Axiom dashboard server when you sign in." -Force | Out-Null
        Write-Success "Scheduled task: $AUTOSTART_TASK_NAME (runs at sign-in)"
    } catch {
        Write-Warn ("Could not register the scheduled task: {0}" -f $_.Exception.Message)
        return $false
    }
    # Start it once so the server is up without signing out; failure only warns.
    try {
        Start-ScheduledTask -TaskName $AUTOSTART_TASK_NAME
        Write-Success "Dashboard server started"
    } catch {
        Write-Warn ("Could not start the scheduled task now: {0}" -f $_.Exception.Message)
    }
    return $true
}

function Show-NextSteps {
    param(
        [string]$Channel = "stable",
        [bool]$Shortcuts = $false,
        [bool]$ServerTask = $false
    )

    Write-Host ""
    Write-Host "Installation complete!" -ForegroundColor Green
    Write-Host ""
    if ($Channel -eq "beta") {
        Write-Host ('  Run ''$env:AXIOM_CHANNEL = "beta"; {0} install'' to keep using the beta channel' -f $BINARY_NAME) -ForegroundColor Cyan
    } else {
        Write-Host "  Run '$BINARY_NAME install --agent <agent>' to configure your AI agent (add --dry-run to preview)" -ForegroundColor Cyan
    }
    if ($Shortcuts -or $ServerTask) {
        Write-Host ""
        Write-Host "  Dashboard as a desktop app:" -ForegroundColor Cyan
        if ($Shortcuts) {
            Write-Host "  1. Open the 'Axiom' shortcut in the Start menu (or http://127.0.0.1:47700)." -ForegroundColor Cyan
        } else {
            Write-Host "  1. Open http://127.0.0.1:47700 in Edge or Chrome." -ForegroundColor Cyan
        }
        Write-Host "  2. Install it as an app from Chrome or Edge: install icon in the address bar," -ForegroundColor Cyan
        Write-Host "     or the 'Instalar aplicacion' button of the dashboard." -ForegroundColor Cyan
        Write-Host "  3. Pin the installed app's icon to the taskbar." -ForegroundColor Cyan
        if ($ServerTask) {
            Write-Host "  4. The server starts by itself when you sign in to Windows (task '$AUTOSTART_TASK_NAME')." -ForegroundColor Cyan
        } else {
            Write-Host "  4. The server does not start at sign-in: run 'axiom ui --detach' to start it." -ForegroundColor Cyan
        }
    }
    Write-Host "Docs: https://github.com/$GITHUB_OWNER/$GITHUB_REPO" -ForegroundColor DarkGray
    Write-Host ""
}

function Main {
    [CmdletBinding()]
    param(
        [ValidateSet("auto", "go", "binary")]
        [string]$Method = "auto",

        [ValidateSet("stable", "beta", "nightly")]
        [string]$Channel = $(if ($env:AXIOM_CHANNEL) { $env:AXIOM_CHANNEL } else { "stable" }),

        [string]$InstallDir = "",

        [string]$Version = $(if ($env:AXIOM_VERSION) { $env:AXIOM_VERSION } else { "" }),

        [switch]$Insecure,

        [switch]$NoAutostart,

        [switch]$NoShortcut
    )

    Show-Banner
    if ($Insecure) {
        Stop-WithError "-Insecure is not supported: the checksum is always verified."
    }
    if ($Channel -eq "nightly") { $Channel = "beta" }
    if ($Version) {
        Assert-RequestedVersion -Tag $Version
    }

    $installMethod = Get-InstallMethod -Forced $Method -Channel $Channel
    if ($InstallDir -and $installMethod -eq "go") {
        Stop-WithError "-InstallDir only applies to the binary install. For go install, configure go env GOBIN instead."
    }
    if ($Version -and $installMethod -eq "go") {
        Stop-WithError "-Version (o AXIOM_VERSION) solo se aplica al binario publicado, que se verifica con minisign: no se combina con el canal beta ni con -Method go. No se ha instalado nada."
    }
    $arch = Get-Platform
    if ($installMethod -eq "go") {
        Test-Prerequisites
        $installed = Install-ViaGo -Channel $Channel
    } else {
        if (-not $InstallDir) { $InstallDir = $DEFAULT_INSTALL_DIR }
        $installed = Install-ViaBinary -Arch $arch -InstallDir $InstallDir -RequestedVersion $Version
    }
    $binaryPath = Test-Installation -BinaryPath $installed
    $shortcuts = $false
    if (-not $NoShortcut) {
        $shortcuts = New-AxiomShortcuts -BinaryPath $binaryPath
    }
    $serverTask = $false
    if (-not $NoAutostart) {
        $serverTask = Register-AxiomLogonTask -BinaryPath $binaryPath
    }
    Show-NextSteps -Channel $Channel -Shortcuts $shortcuts -ServerTask $serverTask
}

Main @args
