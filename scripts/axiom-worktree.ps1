#Requires -Version 5.1
<#
.SYNOPSIS
    Envoltorio local de `axiom branch` para desarrollar Axiom.

.DESCRIPTION
    Una sola implementación de ramas y worktrees: la del producto (`axiom branch`). Este script
    aporta la costumbre local y el verbo `pr`, que el producto deja fuera (la publicación es una
    decisión de la persona):

    new  <slug> [-Lane l] [-Prefix p] [-Force]  axiom branch ensure --cwd <checkout principal> --change <slug> --lane l [--prefix p] --json.
                             Con -Lane odd, si odd/tasks/<slug>.md ya existe en la base (origin/main), para con
                             error: es el documento de otra feature. -Force solo avisa y sigue
    pr   <slug> [-Lane l]           push de la rama del cambio y PR hacia el prTarget de axiom branch status --lane l --json.
                             Antes de subir la rama ejecuta con Git Bash el scripts/pre-pr-check.sh
                             del worktree (gofmt, guardas transversales y deadcode); si falla, no sube
                             la rama ni crea la PR
    wait <slug> [-Lane l]           espera a que GitHub deje fusionar la PR de la rama del cambio
                             (`mergeStateStatus` CLEAN, UNSTABLE o HAS_HOOKS) o la PR ya está fusionada.
                             Con UNSTABLE nombra los checks fallidos o cancelados, que no la bloquean.
                             Termina con error si la PR tiene conflictos, está desfasada, es borrador o está
                             cerrada, si falla un check obligatorio o si se agotan las consultas (una cada
                             AXIOM_WORKTREE_POLL_SECONDS, 30 por defecto; AXIOM_WORKTREE_WAIT_LIMIT consultas,
                             180 por defecto). `gh pr checks --required --watch` no basta: un check obligatorio
                             agregado (`Unit Tests`) no existe hasta que terminan los jobs de los que depende.
                             Si gh dice que no hay PR, termina con error; cualquier otro fallo de gh (un error
                             del servidor) se reintenta hasta AXIOM_WORKTREE_ERROR_LIMIT fallos seguidos (5)
    -Archive                en new, pr y wait: la rama de archivado de un cambio SDD ya fusionado en lugar de
                             la del cambio (`axiom branch ensure --archive` y la rama `kind: archive` de
                             `axiom branch status`). Solo en el carril sdd; done no lo necesita: con el mismo
                             <slug> procesa la rama de archivado que guarda el registro
    done <slug> [-Lane l] [-Force]  axiom branch done --cwd <checkout principal> --change <slug> --lane l --fetch y,
                             después, el avance rápido de main. `--fetch` trae origin antes de confirmar
                             la fusión: sin él, un squash recién fusionado no se ve y da merge_not_confirmed. La rama sale del registro local que escribe
                             `ensure` (con su prefijo); `done` no admite -Prefix. Si no ve ninguna
                             rama del cambio, lo avisa en lugar de dar el cambio por desmantelado

    El registro local de ramas es por carril (`<git common dir>/axiom/branch/v1/<carril>/<cambio>.json`)
    y la guarda `axiom branch guard` clasifica `odd/tasks/*.md` como carril `odd`. Por eso un cambio ODD
    (su documento es `odd/tasks/<slug>.md`) debe usar `-Lane odd` en los cuatro verbos (`new`, `pr`,
    `wait` y `done`); sin él, el registro cae en `sdd` y la guarda esperaría el prefijo de `axiom.yaml`. `-Prefix`
    se registra por carril. Sin -Lane rige `sdd`, el carril por defecto del producto.

    Los worktrees viven en <carpeta del proyecto>-wt/<slug>/<repositorio> (p. ej. axiom-wt\<slug>\axiom).
    Necesita un `axiom` con el verbo `axiom branch` en el PATH (`go install ./cmd/axiom`).

.USAGE
    scripts/axiom-worktree.ps1 new <slug> [-Lane sdd|odd] [-Prefix feat|inc|fix|refactor] [-Archive] [-Force]
    scripts/axiom-worktree.ps1 pr <slug> [-Lane sdd|odd] [-Archive]
    scripts/axiom-worktree.ps1 wait <slug> [-Lane sdd|odd] [-Archive]
    scripts/axiom-worktree.ps1 done <slug> [-Lane sdd|odd] [-Force]
#>
param(
    [Parameter(Position = 0, Mandatory = $true)]
    [ValidateSet('new', 'pr', 'wait', 'done')]
    [string]$Verb,

    [Parameter(Position = 1, Mandatory = $true)]
    [string]$Slug,

    # Sin -Prefix rige el branch_prefix de axiom.yaml (bloque git:).
    [Parameter(Position = 2, Mandatory = $false)]
    [ValidateSet('feat', 'inc', 'fix', 'refactor')]
    [string]$Prefix,

    # Carril del registro local de ramas: `odd` para cambios con documento en odd/tasks/.
    [Parameter(Mandatory = $false)]
    [ValidateSet('sdd', 'odd')]
    [string]$Lane = 'sdd',

    [Parameter(Mandatory = $false)]
    [switch]$Force,

    # Rama de archivado de un cambio SDD ya fusionado (new, pr y wait).
    [Parameter(Mandatory = $false)]
    [switch]$Archive
)

$ErrorActionPreference = 'Continue'
# axiom escribe JSON en UTF-8; sin esto las rutas con acentos se leen en la página de códigos OEM.
try { [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false) } catch { }

$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$repoRoot  = Split-Path -Parent $scriptDir

# El checkout principal es el padre del git common dir: desde un worktree, $repoRoot ya no lo es.
$commonDir = git -C $repoRoot rev-parse --path-format=absolute --git-common-dir 2>$null
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($commonDir)) {
    $cd = (git -C $repoRoot rev-parse --git-common-dir 2>$null)
    if ($cd) {
        $commonDir = (Resolve-Path -LiteralPath (Join-Path $repoRoot $cd.Trim())).Path
    }
}
if ([string]::IsNullOrWhiteSpace($commonDir)) {
    $commonDir = Join-Path $repoRoot '.git'
}
$commonDir = ([string]($commonDir | Select-Object -First 1)).Trim()
$mainRoot  = Split-Path -Parent $commonDir

function Info { param($msg) Write-Host $msg -ForegroundColor Cyan }
function Ok   { param($msg) Write-Host $msg -ForegroundColor Green }
function Warn { param($msg) Write-Host "AVISO: $msg" -ForegroundColor Yellow }
function Fail { param($msg) Write-Host "ERROR: $msg" -ForegroundColor Red; exit 1 }

# Git Bash ejecuta scripts/pre-pr-check.sh. En Windows se toma el de Git for Windows, junto a
# `git --exec-path`, y nunca el `bash.exe` de WSL que puede resolver el PATH.
function Find-GitBash {
    if ($env:OS -eq 'Windows_NT') {
        $execPath = git --exec-path 2>$null
        if ($LASTEXITCODE -eq 0 -and $execPath) {
            $gitRoot = Split-Path -Parent (Split-Path -Parent (Split-Path -Parent ([string]$execPath).Trim()))
            $candidate = Join-Path $gitRoot 'bin\bash.exe'
            if (Test-Path -LiteralPath $candidate) { return $candidate }
        }
        return $null
    }
    $bashCmd = Get-Command bash -ErrorAction SilentlyContinue
    if ($bashCmd) { return $bashCmd.Source }
    return $null
}

# Rama del cambio según el plan del producto (`axiom branch status`): nombre, worktree y base
# del PR (`prTarget`). Con -Archive, la rama de archivado (`kind: archive`), que `status` lista
# junto a la del cambio.
function Get-ChangeBranch {
    $kind = if ($Archive) { 'archive' } else { 'change' }
    $lines = & axiom branch status --cwd $mainRoot --change $Slug --lane $Lane --json 2>&1
    $exitCode = $LASTEXITCODE
    $text = ($lines | ForEach-Object { "$_" }) -join "`n"
    if ($exitCode -ne 0) {
        Write-Host $text
        Fail "axiom branch status falló para el cambio '$Slug'."
    }
    try {
        $status = $text | ConvertFrom-Json
    } catch {
        Fail "axiom branch status no devolvió un JSON legible: $text"
    }
    foreach ($repository in @($status.repositories)) {
        foreach ($b in @($repository.branches)) {
            if ($b.kind -eq $kind) { return $b }
        }
    }
    if ($Archive) {
        Fail "axiom branch status no encontró la rama de archivado del cambio '$Slug'. Créala con: scripts/axiom-worktree.ps1 new $Slug -Archive"
    }
    Fail "axiom branch status no encontró la rama del cambio '$Slug'. Créala con: scripts/axiom-worktree.ps1 new $Slug -Lane $Lane"
}

# HOST/OWNER/REPO de origin (https o ssh) para no depender de 'gh repo set-default'.
function Get-GhRepo {
    param([string]$Dir)
    $url = ([string](git -C $Dir remote get-url origin 2>$null)).Trim() -replace '\.git$', ''
    return $url -replace '^(?:[a-zA-Z][a-zA-Z0-9+.-]*://)?(?:[^@/]+@)?([^/:]+)[:/]', '$1/'
}

# Nombra los checks fallidos o cancelados de una PR `UNSTABLE` (H-238). Es informativo: si la
# consulta falla, avisa y `wait` termina igual. La expresión de `--jq` no lleva comillas, que
# PowerShell 5.1 no pasa intactas a un ejecutable; por eso el filtro se hace aquí.
function Show-FailedChecks {
    param([string]$Branch, [string]$GhRepo)
    $output = @(& gh pr checks $Branch --repo $GhRepo --json 'name,bucket' --jq '.[] | [.bucket, .name] | @tsv' 2>&1)
    if ($LASTEXITCODE -ne 0) {
        $reason = (@($output | ForEach-Object { "$_".Trim() }) -join ' ').Trim()
        Warn "No he podido consultar los checks de la PR de $Branch`: $reason"
        return
    }
    $labels = @{ fail = 'fallido'; cancel = 'cancelado' }
    $failed = @($output | ForEach-Object {
        $bucket, $name = "$_" -split "`t", 2
        if ($name -and $labels.ContainsKey($bucket)) { "$name ($($labels[$bucket]))" }
    })
    if ($failed.Count -eq 0) {
        Info "Ningún check figura como fallido ni cancelado: puede quedar alguno informativo sin terminar."
        return
    }
    Warn "Checks fallidos o cancelados de la PR de $Branch`:"
    foreach ($check in $failed) { Write-Host "  - $check" -ForegroundColor Yellow }
}

# Retira la carpeta de un worktree del cambio que `done` dejó vacía (y la del cambio en `-wt`, si
# también queda vacía). Una carpeta con contenido no se toca; una vacía que no se puede borrar
# (abierta como directorio actual de otro proceso) se avisa.
function Remove-EmptyWorktreeDirs {
    param([string[]]$Paths)
    foreach ($path in @($Paths)) {
        if ([string]::IsNullOrWhiteSpace($path) -or -not (Test-Path -LiteralPath $path -PathType Container)) { continue }
        if (@(Get-ChildItem -LiteralPath $path -Force -ErrorAction SilentlyContinue).Count -gt 0) { continue }
        Remove-Item -LiteralPath $path -Force -ErrorAction SilentlyContinue
        if (Test-Path -LiteralPath $path) {
            Warn "Queda la carpeta vacía ${path}: la tiene abierta otro proceso (una sesión o un editor con ella como directorio actual). Ciérralo y bórrala."
            continue
        }
        $parent = Split-Path -Parent $path
        if ($parent -and @(Get-ChildItem -LiteralPath $parent -Force -ErrorAction SilentlyContinue).Count -eq 0) {
            Remove-Item -LiteralPath $parent -Force -ErrorAction SilentlyContinue
        }
    }
}

# --- Validaciones comunes ---
if ($Slug -notmatch '^[a-z0-9]+(-[a-z0-9]+)*$') {
    Fail "Slug inválido '$Slug'. Usa kebab-case en minúsculas (ej. worktree-and-pr-governance)."
}

# El carril odd no archiva: su rama de archivado no existe (`archive_branch_not_applicable`).
if ($Archive -and $Lane -ne 'sdd') {
    Fail "-Archive solo vale en el carril sdd: un cambio ODD no tiene rama de archivado."
}
if ($Archive -and $Verb -eq 'done') {
    Warn "-Archive no se aplica a done: con el mismo <slug> procesa la rama de archivado que guarda el registro."
}
# Banderas que repiten los avisos para la siguiente orden del mismo cambio.
$laneFlags = "-Lane $Lane"
if ($Archive) { $laneFlags += ' -Archive' }

git -C $repoRoot rev-parse --is-inside-work-tree 2>$null | Out-Null
if ($LASTEXITCODE -ne 0) { Fail "No es un repositorio git: $repoRoot" }

# Sin un `axiom` que traiga `axiom branch` no hay nada que envolver.
$axiomCmd = Get-Command axiom -ErrorAction SilentlyContinue
if ($axiomCmd) {
    & axiom branch --help 2>&1 | Out-Null
}
if (-not $axiomCmd -or $LASTEXITCODE -ne 0) {
    Fail 'instala un `axiom` con `axiom branch` (`go install ./cmd/axiom`).'
}


switch ($Verb) {

    'new' {
        $ensureArgs = @('--mode', 'worktree')
        if ($Prefix) { $ensureArgs += @('--prefix', $Prefix) }
        # La rama de archivado sale de la integración, que ya contiene el cambio fusionado.
        if ($Archive) { $ensureArgs += '--archive' }

        # Un documento ODD con este slug que ya está en la base es de otra feature: reutilizar el
        # slug lo pisaría (H-170). -Force solo avisa, para retomar a propósito la misma feature.
        if ($Lane -eq 'odd') {
            $base = 'origin/main'
            git -C $mainRoot rev-parse --verify --quiet "$base^{commit}" 2>$null | Out-Null
            if ($LASTEXITCODE -ne 0) { $base = 'main' }
            git -C $mainRoot cat-file -e "${base}:odd/tasks/$Slug.md" 2>$null
            if ($LASTEXITCODE -eq 0) {
                if (-not $Force) {
                    Fail "odd/tasks/$Slug.md ya existe en ${base}: es el documento de otra feature. Elige otro slug o, si retomas esa misma feature, repite con -Force."
                }
                Warn "odd/tasks/$Slug.md ya existe en ${base}; -Force: se reutiliza el slug y su documento."
            }
        }

        # `--mode worktree`: la política local exige un worktree propio y un checkout principal
        # siempre en main, sea cual sea la preferencia personal del hub.
        $lines = & axiom branch ensure --cwd $mainRoot --change $Slug --lane $Lane @ensureArgs --json 2>&1
        $exitCode = $LASTEXITCODE
        $text = ($lines | ForEach-Object { "$_" }) -join "`n"
        if ($exitCode -ne 0) {
            Write-Host $text
            Fail "axiom branch ensure rechazó el cambio '$Slug'."
        }
        try {
            $result = $text | ConvertFrom-Json
        } catch {
            Fail "axiom branch ensure no devolvió un JSON legible: $text"
        }

        $worktrees = @()
        foreach ($repository in @($result.repositories)) {
            foreach ($b in @($repository.branches)) {
                if ($b.worktree) { $worktrees += $b.worktree }
            }
        }
        if ($worktrees.Count -eq 0) {
            Fail "axiom branch ensure no devolvió ningún worktree para '$Slug'."
        }
        foreach ($path in $worktrees) { Ok "Worktree: $path" }
        Info 'Trabaja con rutas absolutas dentro de esos directorios (--cwd y git -C).'
        Info "Al verificar, ejecuta: scripts/axiom-worktree.ps1 pr $Slug $laneFlags"
    }

    'pr' {
        $changeBranch = Get-ChangeBranch
        $branch   = [string]$changeBranch.name
        $wtPath   = [string]$changeBranch.worktree
        $prTarget = [string]$changeBranch.prTarget
        if ([string]::IsNullOrWhiteSpace($wtPath) -or -not (Test-Path -LiteralPath $wtPath)) {
            Fail "La rama $branch no tiene worktree en este equipo (worktree: '$wtPath')."
        }
        if ([string]::IsNullOrWhiteSpace($prTarget)) {
            Fail "axiom branch status no propuso una rama destino (prTarget) para $branch."
        }

        $dirty = git -C $wtPath status --porcelain
        if ($dirty) {
            Fail "El worktree tiene cambios sin commitear. Haz commit de todo antes de crear el PR:`n$dirty"
        }

        # Comprobación previa: lo que la CI vigila sobre todo el repositorio y las pruebas
        # localizadas no ejecutan. Si falla, no se sube la rama ni se crea el PR.
        $preCheck = Join-Path $wtPath 'scripts\pre-pr-check.sh'
        if (Test-Path -LiteralPath $preCheck) {
            $bash = Find-GitBash
            if (-not $bash) {
                Fail "No encuentro Git Bash para ejecutar scripts/pre-pr-check.sh. Instala Git for Windows o ejecútalo a mano antes de crear el PR."
            }
            Info "Comprobación previa a la PR (gofmt, guardas transversales y deadcode)..."
            & $bash ($preCheck -replace '\\', '/')
            if ($LASTEXITCODE -ne 0) {
                Fail "La comprobación previa falló: no se ha subido la rama ni creado el PR. Corrige lo anterior, haz commit y repite: scripts/axiom-worktree.ps1 pr $Slug $laneFlags"
            }
        }
        else {
            Warn "La rama no trae scripts/pre-pr-check.sh: se omite la comprobación previa."
        }

        Info "Subiendo $branch a origin..."
        git -C $wtPath push -u origin $branch
        if ($LASTEXITCODE -ne 0) {
            Fail "git push falló. Revisa tu conexión y permisos sobre origin."
        }

        $remoteUrl = (git -C $wtPath remote get-url origin 2>$null).Trim()
        $remoteUrl = $remoteUrl -replace '\.git$', ''
        $compareUrl = "$remoteUrl/compare/$prTarget...$branch" + '?expand=1'
        $ghRepo = Get-GhRepo $wtPath

        $gh = Get-Command gh -ErrorAction SilentlyContinue
        if ($gh) {
            gh auth status 2>$null
            if ($LASTEXITCODE -eq 0) {
                Info "Creando el Pull Request mediante gh CLI (base: $prTarget)..."
                Push-Location $wtPath
                try {
                    & gh pr create --repo $ghRepo --base $prTarget --head $branch --fill
                    if ($LASTEXITCODE -eq 0) {
                        Ok "Pull Request creado exitosamente."
                        Info "Para esperar a que se pueda fusionar: scripts/axiom-worktree.ps1 wait $Slug $laneFlags"
                        return
                    }
                }
                finally {
                    Pop-Location
                }
            }
            else {
                Warn "gh está instalado pero no autenticado ('gh auth login'). Abre el PR manualmente:"
            }
        }
        else {
            Warn "gh CLI no está disponible. Abre el PR manualmente en GitHub:"
        }
        Info $compareUrl
    }

    'wait' {
        # La PR está lista cuando GitHub la deja fusionar (`mergeStateStatus`), no cuando pasan
        # los checks obligatorios que ya existen: un job agregado como `Unit Tests` no existe
        # hasta que terminan los jobs de los que depende, y `gh pr checks --required --watch`
        # puede terminar antes.
        $branch = [string](Get-ChangeBranch).name
        $ghRepo = Get-GhRepo $mainRoot
        if (-not (Get-Command gh -ErrorAction SilentlyContinue)) {
            Fail "gh CLI no está disponible: no puedo consultar el estado de la PR de $branch."
        }
        $poll  = if ($env:AXIOM_WORKTREE_POLL_SECONDS) { [int]$env:AXIOM_WORKTREE_POLL_SECONDS } else { 30 }
        $limit = if ($env:AXIOM_WORKTREE_WAIT_LIMIT) { [int]$env:AXIOM_WORKTREE_WAIT_LIMIT } else { 180 }
        $errorLimit = if ($env:AXIOM_WORKTREE_ERROR_LIMIT) { [int]$env:AXIOM_WORKTREE_ERROR_LIMIT } else { 5 }
        Info "Esperando a que la PR de $branch se pueda fusionar (consulta cada $poll s)..."
        $state = ''
        $errors = 0
        $checksWarning = ''
        for ($i = 1; $i -le $limit; $i++) {
            # `state` distingue una PR abierta de una fusionada o cerrada, cuyo `mergeStateStatus`
            # nunca llega a CLEAN: sin él, `wait` agotaba las consultas sin decir nada. La expresión
            # de `--jq` no lleva comillas, que PowerShell 5.1 no pasa intactas a un ejecutable.
            $output = @(& gh pr view $branch --repo $ghRepo --json 'mergeStateStatus,state' --jq '.mergeStateStatus, .state' 2>&1)
            $viewCode = $LASTEXITCODE
            $view = ([string]($output | Where-Object { $_ -isnot [System.Management.Automation.ErrorRecord] })).Trim()
            if ($viewCode -ne 0) {
                # H-136: solo «no hay PR» es definitivo. Cualquier otro fallo de gh (un 503, un corte de
                # red) se reintenta en la consulta siguiente, hasta $errorLimit fallos seguidos.
                $reason = (@($output | Where-Object { $_ -is [System.Management.Automation.ErrorRecord] } | ForEach-Object { "$_".Trim() }) -join ' ').Trim()
                if ($reason -match 'no pull requests found|Could not resolve to a PullRequest') {
                    Fail "No existe ninguna PR de $branch en $ghRepo. Créala con: scripts/axiom-worktree.ps1 pr $Slug $laneFlags"
                }
                $errors++
                if ($errors -ge $errorLimit) {
                    Fail "gh falló $errors veces seguidas al consultar la PR de $branch en $ghRepo`: $reason"
                }
                Warn "gh falló al consultar la PR de $branch ($errors de $errorLimit fallos seguidos): $reason. Se reintenta."
                if ($i -lt $limit) { Start-Sleep -Seconds $poll }
                continue
            }
            $errors = 0
            $fields = @($view -split '\s+')
            $previous = $state
            $state = $fields[0]
            $prState = if ($fields.Count -gt 1) { $fields[1] } else { 'OPEN' }
            if ($prState -eq 'MERGED') {
                Ok "La PR de $branch ya está fusionada. Sigue con: scripts/axiom-worktree.ps1 done $Slug -Lane $Lane"
                exit 0
            }
            if ($prState -eq 'CLOSED') {
                Fail "La PR de $branch está cerrada sin fusionar: reábrela o crea otra con: scripts/axiom-worktree.ps1 pr $Slug $laneFlags"
            }
            if ($state -ne $previous) { Info "Consulta $i de $limit`: mergeStateStatus $state." }
            switch ($state) {
                { $_ -in 'CLEAN', 'UNSTABLE', 'HAS_HOOKS' } {
                    if ($state -eq 'UNSTABLE') { Show-FailedChecks $branch $ghRepo }
                    Ok "La PR de $branch se puede fusionar (mergeStateStatus: $state). Un check informativo fallido no la bloquea."
                    exit 0
                }
                'DIRTY'  { Fail "La PR de $branch tiene conflictos con su base: resuélvelos y vuelve a esperar." }
                'BEHIND' { Fail "La PR de $branch está desfasada de su base y la política exige actualizarla." }
                'DRAFT'  { Fail "La PR de $branch es un borrador: márcala como lista para revisión." }
            }
            # H-252: la misma expresión sin comillas de Show-FailedChecks. Mandan las filas, no el código
            # de salida: `gh` sale con error y sin filas mientras no hay checks obligatorios, que es normal.
            $output = @(& gh pr checks $branch --repo $ghRepo --required --json 'name,bucket' --jq '.[] | [.bucket, .name] | @tsv' 2>&1)
            $checksCode = $LASTEXITCODE
            $rows = @($output | Where-Object { $_ -isnot [System.Management.Automation.ErrorRecord] -and "$_".Trim() })
            $failed = @($rows | ForEach-Object {
                $bucket, $name = "$_" -split "`t", 2
                if ($name -and $bucket -in 'fail', 'cancel') { $name }
            })
            if ($failed.Count -gt 0) {
                Fail "Falló un check obligatorio de la PR de $branch`: $($failed -join ', ')."
            }
            if ($checksCode -ne 0 -and $rows.Count -eq 0) {
                $reason = (@($output | ForEach-Object { "$_".Trim() }) -join ' ').Trim()
                # El mismo motivo se avisa una sola vez, no en cada consulta.
                if ($reason -notmatch 'no (required )?checks reported' -and $reason -ne $checksWarning) {
                    Warn "No he podido consultar los checks obligatorios de la PR de $branch`: $reason. Se sigue esperando."
                    $checksWarning = $reason
                }
            }
            if ($i -lt $limit) { Start-Sleep -Seconds $poll }
        }
        Fail "La PR de $branch sigue sin poder fusionarse tras $limit consultas (mergeStateStatus: $state)."
    }

    'done' {
        $doneArgs = @()
        if ($Force) { $doneArgs += '--force' }
        if ($Prefix) {
            Warn "-Prefix no se aplica a done: el nombre de la rama sale del registro local que escribió 'ensure'."
        }

        # Antes de desmontar, qué ramas del cambio existen según el plan del producto (solo lectura).
        # Una rama creada fuera de `ensure` no está en el registro y `done` no la ve: sin esta
        # comprobación el script daría por desmantelado un cambio que sigue montado.
        $existing = @()
        $worktrees = @()
        $integration = 'main'
        $statusLines = & axiom branch status --cwd $mainRoot --change $Slug --lane $Lane --json 2>&1
        if ($LASTEXITCODE -eq 0) {
            try {
                $status = (($statusLines | ForEach-Object { "$_" }) -join "`n") | ConvertFrom-Json
                $declared = @($status.repositories)[0].integrationBranch
                if ($declared) { $integration = "$declared" }
                foreach ($repository in @($status.repositories)) {
                    foreach ($b in @($repository.branches)) {
                        if ($b.exists) { $existing += $b.name }
                        if ($b.worktree) { $worktrees += [string]$b.worktree }
                    }
                }
            } catch {
                Warn "axiom branch status no devolvió un JSON legible; no se puede comprobar qué ramas existen."
                $existing = $null
            }
        } else {
            Warn "axiom branch status falló; no se puede comprobar qué ramas existen."
            $existing = $null
        }

        # `axiom branch done` confirma la fusión y desmonta el worktree y la rama local del plan.
        # `--fetch` trae origin antes de evaluar: una PR fusionada con squash solo se confirma
        # por árbol equivalente contra un origin/main que ya contenga ese commit.
        & axiom branch done --cwd $mainRoot --change $Slug --lane $Lane --fetch @doneArgs
        if ($LASTEXITCODE -ne 0) {
            # H-125: si otra sesión o un editor tiene el worktree como directorio actual, `git worktree
            # remove` vacía la carpeta pero no puede borrarla («Permission denied») y deja su registro
            # huérfano. Podarlo y repetir `done` una vez completa el desmontaje.
            Warn "axiom branch done falló: se podan los worktrees de git y se repite una vez."
            git -C $mainRoot worktree prune
            & axiom branch done --cwd $mainRoot --change $Slug --lane $Lane --fetch @doneArgs
            if ($LASTEXITCODE -ne 0) {
                Remove-EmptyWorktreeDirs $worktrees
                Fail "axiom branch done no desmanteló por completo el cambio '$Slug' ni tras podar los worktrees (revisa el mensaje anterior). Si una sesión o un editor tiene abierto el worktree, ciérralo y repite: scripts/axiom-worktree.ps1 done $Slug -Lane $Lane"
            }
        }

        # Sincronizar la rama de integración si estamos en ella en el checkout principal
        $currentBranch = (git -C $mainRoot rev-parse --abbrev-ref HEAD 2>$null).Trim()
        if ($currentBranch -eq $integration) {
            Info "Actualizando $integration local con origin/$integration..."
            git -C $mainRoot fetch origin $integration
            git -C $mainRoot merge --ff-only "origin/$integration"
            if ($LASTEXITCODE -eq 0) {
                Ok "$integration local actualizado correctamente."
            } else {
                Warn "$integration local no se pudo actualizar vía fast-forward. Realiza pull manual."
            }
        }

        git -C $mainRoot worktree prune
        Remove-EmptyWorktreeDirs $worktrees
        if ($null -ne $existing -and $existing.Count -eq 0) {
            Warn "axiom branch done no encontró ninguna rama del cambio '$Slug': no había nada que desmantelar."
            Warn "Si la rama se creó fuera de 'ensure' (sin registro local), retira a mano con git su worktree y su rama local."
            return
        }
        Ok "Ciclo de trabajo '$Slug' desmantelado y entorno limpio."
    }
}
