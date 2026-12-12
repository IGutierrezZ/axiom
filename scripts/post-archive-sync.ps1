<#
.SYNOPSIS
    Sincronización local tras archivar un incremento en Axiom.
.DESCRIPTION
    Avanza en rápido la rama main del checkout principal y ejecuta en él axiom sync --scope=workspace,
    para dejar el entorno local al día con los cambios recién archivados. Funciona igual lanzado desde
    el checkout principal o desde un worktree: nunca cambia de rama ni compila (H-160). El `axiom` del
    PATH no se recompila aquí (el EDR borra los binarios compilados en local): se actualiza con el
    instalador de una release.
#>
[CmdletBinding()]
param(
    [switch]$SkipPull
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"
# git escribe las rutas en UTF-8; sin esto, una ruta con acentos se lee en la página de códigos OEM.
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

Write-Host "=== Axiom Post-Archive Local Sync ===" -ForegroundColor Cyan

$ScriptRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path

# El checkout principal es el padre del git common dir: desde un worktree, la raíz del script no lo es.
$CommonDir = git -C $ScriptRoot rev-parse --path-format=absolute --git-common-dir
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($CommonDir)) {
    Write-Error "No se pudo resolver el repositorio de $ScriptRoot."
    exit 1
}
$MainRoot = Split-Path -Parent ([string]$CommonDir).Trim()

if (-not $SkipPull) {
    Write-Host "[1/2] Avanzando main en el checkout principal ($MainRoot)..." -ForegroundColor Yellow
    # El checkout principal está siempre en main: el script no cambia de rama, solo avanza en rápido.
    $Branch = ([string](git -C $MainRoot branch --show-current)).Trim()
    if ($Branch -ne 'main') {
        Write-Error "El checkout principal está en '$Branch' y no en main; este script no cambia de rama."
        exit 1
    }
    git -C $MainRoot pull --ff-only origin main
    if ($LASTEXITCODE -ne 0) {
        Write-Error "No se pudo avanzar main en rápido en $MainRoot."
        exit $LASTEXITCODE
    }
} else {
    Write-Host "[1/2] Omitiendo el avance de main (SkipPull activo)..." -ForegroundColor DarkGray
}

Write-Host "[2/2] Ejecutando sincronización de agentes por workspace..." -ForegroundColor Yellow
# El checkout principal es el workspace registrado de este repositorio: se sincroniza ahí, también
# cuando el script se lanza desde un worktree. Lo que escribe en la raíz (.claude/, .opencode/,
# .agents/, opencode.json, .axiom-default-agent.json...) es configuración de cada persona y lo ignora
# .gitignore (H-133).
Set-Location -LiteralPath $MainRoot
axiom sync --scope=workspace
if ($LASTEXITCODE -ne 0) {
    Write-Error "Fallo en axiom sync --scope=workspace."
    exit $LASTEXITCODE
}

Write-Host "=== Entorno local de Axiom actualizado con éxito ===" -ForegroundColor Green
axiom version
