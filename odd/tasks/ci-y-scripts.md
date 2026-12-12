# ODD: CI y scripts de desarrollo (S50)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ci-y-scripts.md`, en la rama `fix/ci-y-scripts` (worktree `C:\repos\axiom-wt\ci-y-scripts\axiom`, creado desde `origin/main` `7916e301a` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/ci-y-scripts/tasks`, proyecto `axiom`.
> Sesión hija S50 de la ronda 4 de correcciones tras la prueba de migración. Hallazgos: H-172 y H-170 (P2), H-160, H-161 y H-175 (P3).

Tipo: bug

## Objetivo

Que una PR que solo toca documentos ODD pase por las guardas transversales, que `new` no reutilice en silencio el slug de un documento ODD ya fusionado, que la sincronización tras archivar funcione desde un worktree sin compilar, que los resguardos PowerShell de las pruebas lean el JSON en UTF-8 y que `axiom project add` no ignore las banderas que van detrás de la ruta.

## Problema y porqué

- `is_planning_artifact` de la CI cuenta `odd/*` como artefacto de planificación: una PR solo de `odd/` omite `Go Format`, `Unit Tests` y sus jobs hijos, también `TestRepositoryLegacyIDResidues`, que sí lee `odd/` (H-172, PR #511).
- `scripts/axiom-worktree.ps1 new` no mira si `odd/tasks/<slug>.md` ya existe en la base: S36 reutilizó un slug y pisó el documento de otra feature (H-170).
- `scripts/post-archive-sync.ps1` ejecuta `git checkout main` (falla desde un worktree) y `go install ./cmd/axiom` (choca con la regla del EDR) (H-160).
- Los resguardos `axiom.ps1` de las pruebas del envoltorio leen el JSON con `Get-Content -Raw` sin `-Encoding UTF8`: en PowerShell 5.1, una ruta temporal con caracteres no ASCII se lee mal (H-161).
- `flag.Parse` se detiene en el primer posicional: `axiom project add <ruta> --name X` registra sin nombre y sin aviso (H-175).

## Alcance autorizado

- `.github/workflows/ci.yml` (filtro de rutas y sus comentarios) y la prueba que lo fija en `internal/assets`.
- `scripts/axiom-worktree.ps1` y `scripts/axiom-worktree.sh` (`new`), `scripts/post-archive-sync.ps1`, `docs/manual-de-inicio.md` (su descripción) y las pruebas de `internal/workspace`.
- `cmd/axiom` (`project add`), su prueba y `.size-baseline.txt` (solo bajar la entrada de `main.go`).
- Este documento.
- Fuera de alcance: los ficheros de la carpeta de la migración y lo anotado en «Candidatos a hallazgo».

## Restricciones

- Sin `go test`, `go build`, `go run` ni `go install` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. RED y GREEN se ven en la CI de la PR.
- `cmd/axiom/main.go` está en su tope del trinquete de tamaños (1955 líneas): no crece.
- Ningún dato real del proyecto migrado. Un commit por tarea, Conventional Commits, sin atribución de IA. Sin identificadores heredados numéricos nuevos.

## Modo de trabajo

- TDD: desactivado en local (fuente: regla del EDR; sin ejecutor local). La prueba que reproduce cada hallazgo va en el commit de su tarea y su resultado se lee en la CI. Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: todas las tareas en línea (unidades pequeñas y entendidas; sin disparador de delegación).
- Entrega: `single-pr`. Previsión ~350 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `7916e301a`.

- **H-172 sigue.** `is_planning_artifact` (`.github/workflows/ci.yml:226-231`) devuelve 0 para `odd/* | openspec/* | docs/plan/*`; con todos los ficheros así, `artifacts_only=true` (`:301-315`) y se omiten `opencode-v2-contracts`, `go-format`, `go-tests`, `binary-smoke`, `deadcode-ratchet`, `govulncheck` y el agregador `unit-tests` (`:67`, `:95`, `:357`, `:500`, `:612`, `:639`, `:755`). Los checks obligatorios de `main` son `Go Format` y `Unit Tests`: omitidos cuentan como superados. El comentario del job `changes` (`:151-160`) dice «Ninguna prueba lee `odd/`», ya falso: `TestRepositoryLegacyIDResidues` (`internal/idmigration/repository_test.go:187`) recorre `git ls-files` y solo exime `openspec/changes/archive/` (`internal/idmigration/residues_test.go:279-281`). `internal/assets/formatter_ordering_test.go:35-47` fija el `if:` de `unit-tests`, no la lista de rutas. Corrección: `odd/*` deja de ser artefacto de planificación.
- **¿Dónde más (H-172)?** Lo mismo vale para `openspec/changes/<activo>/`, `openspec/specs/` y `docs/plan/`: la guarda de residuos los recorre y una PR solo de ellos la omite. `spec-ids` sí corre siempre (`:113-140`). Cambiarlo afecta al propósito del atajo (publicar documentos de un cambio SDD sin esperar la suite): candidato.
- **H-170 sigue.** `new` (`scripts/axiom-worktree.ps1:205-224`) llama a `axiom branch ensure` sin mirar `odd/tasks/<slug>.md`. `ensure` crea la rama desde `origin/main` sin red. El gemelo `scripts/axiom-worktree.sh:205-233` tiene el mismo hueco y comparte pruebas (`internal/workspace/scripts_axiom_worktree_test.go`): se corrigen los dos. `-Force` ya existe en los dos (`done`); se extiende a `new`. Solo aplica con `-Lane odd` (en `sdd` el documento es `openspec/changes/<slug>/`, que `ensure` ya gobierna) y sin `-Archive`.
- **H-160 sigue.** `scripts/post-archive-sync.ps1:19-34`: `Set-Location` a la raíz del script, `git checkout main`, `git pull origin main` y `go install ./cmd/axiom`; desde un worktree, `main` está en el checkout principal y el `checkout` falla, y `axiom sync --scope=workspace` (`:40`) escribiría en el worktree en lugar del workspace registrado (el checkout principal, H-133). La descripción está en `docs/manual-de-inicio.md:988`. ¿Dónde más? Ningún otro script de `scripts/` ejecuta `go install` ni cambia de rama.
- **H-161 sigue.** `internal/workspace/scripts_axiom_worktree_test.go:194-195`: `Get-Content -Raw` del JSON sin `-Encoding UTF8`. Los contadores (`:200`, `:214`) guardan dígitos: la codificación no les afecta, pero se igualan. `Add-Content` del registro no se toca: con `-Encoding UTF8`, PowerShell 5.1 abre el fichero con BOM y rompería las expresiones `^axiom …`. ¿Dónde más? `internal/update/install_script_binary_test.go:83` e `install_script_busy_test.go:59` leen contenidos ASCII escritos por la propia prueba (`new`, `old`, `repo=…`): sin efecto, no se tocan.
- **H-175 sigue.** `projectAddCommand` (`cmd/axiom/main.go:1766-1785`) hace un único `fs.Parse` y toma `fs.Args()[0]`; lo de detrás de la ruta se ignora. ¿Dónde más? `archive show <dominio> --path x` (`cmd/axiom/archive_living.go:131-133`, `parseArchiveReadFlags` en `:34-43`): candidato. Como `main.go` está en su tope, `projectAddCommand` pasa a `cmd/axiom/project_add.go` y la entrada de `main.go` baja.
- **Decisión del triaje válida** («Decisiones del usuario (ronda 4)», resto aceptado en bloque): los cinco son `corregir`.

## Tareas

- [x] **T1 · H-172.** `odd/*` sale de `is_planning_artifact`; comentarios del job `changes` y de la prueba de orden al día. Evidencia: `TestCIPlanningArtifactsLeaveOutODDDocuments` (`internal/assets/ci_planning_artifacts_test.go`) ejecuta con bash la función real de `ci.yml`: `odd/…` no es artefacto; `openspec/…` y `docs/plan/…` sí. La función extraída se probó a mano con Git Bash; `go vet ./internal/assets` limpio. RED y GREEN, en la CI.
- [x] **T2 · H-170.** `new -Lane odd` (y `--lane odd` en `.sh`) para con error si `odd/tasks/<slug>.md` existe en la base (`origin/main`, o `main` sin remoto), salvo `-Force` (`--force`), que avisa y sigue. Evidencia: `TestScriptsAxiomWorktreeShellNewRefusesAnODDSlugAlreadyInTheBase` y `…PowerShellNewRefuses…` (`internal/workspace/scripts_axiom_worktree_odd_slug_test.go`): para sin llamar a `ensure`, con force avisa y sigue, otro slug o carril `sdd` sin cambios. Prueba manual en un repositorio temporal con los dos scripts: mismos resultados (código 1 y el error; código 0 y el aviso). `go vet ./internal/workspace` limpio. RED y GREEN, en la CI (la de PowerShell, en el carril de Windows).
- [x] **T3 · H-160.** `post-archive-sync.ps1` avanza `main` en el checkout principal con `git -C <principal> pull --ff-only` (sin `checkout`; si el principal no está en `main`, para), no compila y sincroniza el checkout principal. Además lee la salida de git en UTF-8, como `axiom-worktree.ps1`: la prueba manual con una ruta no ASCII falló sin ello (`fatal: cannot change to 'C:\Users\I├▒igo…'`). Evidencia: `TestPostArchiveSyncNeitherSwitchesBranchesNorCompiles` (todas las plataformas) y `TestPostArchiveSyncRunsFromAWorktree` (Windows) en `internal/workspace/scripts_post_archive_sync_test.go`; prueba manual desde un worktree temporal: código 0, `main` avanzado, el worktree sigue en su rama, `axiom sync` en el principal. `docs/manual-de-inicio.md` al día. RED y GREEN, en la CI.
- [x] **T4 · H-161.** Los resguardos leen con `-Encoding UTF8` (JSON y contadores); el arnés `newWrapperFixture` monta todo bajo `<temporal>/raíz`, así que cada prueba del envoltorio (bash y PowerShell) reproduce el caso. `Add-Content` del registro no cambia (con `-Encoding UTF8` PowerShell 5.1 abriría el fichero con BOM). `internal/update/install_script_*_test.go` revisados: leen contenidos ASCII, sin cambios. Evidencia: `TestScriptsAxiomWorktreePowerShellDrivesAxiomBranch` y demás pruebas del envoltorio con la ruta no ASCII; `go vet ./internal/workspace` limpio. RED y GREEN, en el carril de Windows de la CI.
- [x] **T5 · H-175.** `project add` admite las banderas detrás de la ruta y rechaza (código 2) una segunda ruta, con `parseFlagsAroundPositionals` (reanuda `flag.Parse` tras cada posicional; tras `--`, todo es posicional). `projectAddCommand` se mueve sin más cambios a `cmd/axiom/project_add.go`; la entrada de `main.go` en `.size-baseline.txt` baja de 1955 a 1899. Evidencia: `TestProjectAddAppliesTheOptionsAfterThePath`, `TestProjectAddRejectsASecondPath` y `TestParseFlagsAroundPositionalsStopsAtTheTerminator` (`cmd/axiom/project_add_flags_test.go`); `go vet ./cmd/axiom` limpio. RED y GREEN, en la CI.
- [x] **T6 · Cierre.** `axiom archive integrate --odd ci-y-scripts` y comprobaciones de entrega. Evidencia: la integración informa «sin impacto en la spec» y no escribe nada; `gofmt -l cmd internal` limpio; `bash scripts/deadcode-ratchet.sh`: «no new unreachable functions»; ninguna línea añadida con identificadores heredados; tamaños revisados a mano (`main.go` baja a 1899 con su línea base; `project_add.go` y sus funciones, por debajo de los umbrales). Commits: T1 `b91a2a8b6`, T2 `1fa38d841`, T3 `e96a7bc8f`, T4 `92b9a0dc3`, T5 `f362b3fc2`.

## Criterios de aceptación

- Una PR solo de `odd/` ejecuta `Go Format` y `Unit Tests`.
- `new <slug> -Lane odd` con `odd/tasks/<slug>.md` en la base termina con error y no llama a `ensure`; con `-Force`, avisa y sigue.
- `post-archive-sync.ps1` no contiene `git checkout` ni `go install` y opera sobre el checkout principal.
- Los resguardos leen el JSON en UTF-8.
- `axiom project add <ruta> --name X` guarda el nombre; dos rutas se rechazan.

## Impacto en la spec

Sin impacto en la spec
Motivo: son la CI y los scripts de desarrollo del propio repositorio, y el orden de las banderas de `project add` no está especificado (RF-HUB-08 y RF-HUB-11 no cambian).

## Verificación en F7

- `axiom project add <ruta> --name … --topology …` con las banderas detrás de la ruta aplica nombre y topología.

## Candidatos a hallazgo

- **`openspec/*` y `docs/plan/*` siguen omitiendo las guardas.** Una PR solo de `openspec/changes/<activo>/`, `openspec/specs/` o `docs/plan/` omite `Unit Tests`, y `TestRepositoryLegacyIDResidues` recorre esas rutas (solo exime `openspec/changes/archive/`, `internal/idmigration/residues_test.go:279-281`). Decidir si el atajo de los PR de publicación se mantiene o si corre al menos esa guarda (`.github/workflows/ci.yml:226-231`).
- **Windows Full Suite falla en `internal/update` (`install.sh`).** En la PR #521 (shard `rest`, ejecución 48985746417) fallan `TestInstallScriptVerifiesTheReleaseSignature`, `TestInstallScriptMatchesTheChecksumExactly` y `TestInstallScriptInstallsTheRequestedVersion`: el `curl` falso de `internal/update/install_script_signature_test.go:176-200` no intercepta en Git Bash y el script descarga la release real (v4.1.0). La PR no toca `internal/update` ni `install.sh`; la última ejecución con shards de ese workflow fue en `main` el 2026-11-30 (46432848265, verde), así que no se sabe desde cuándo pasa.
- **`axiom archive show <dominio> --path x` ignora `--path`.** Mismo patrón que H-175 (`cmd/axiom/archive_living.go:131-133`, `parseArchiveReadFlags` en `:34-43`).

## Progreso

- 2026-12-12: exploración hecha; documento creado con 6 tareas.
- 2026-12-12: T1–T6 hechas; pendiente la CI de la PR (con `ci:windows` para ver las pruebas de PowerShell).
- 2026-12-12: CI de Linux y checks obligatorios en verde. En Windows, las pruebas de H-170 y H-161 pasan; `TestPostArchiveSyncRunsFromAWorktree` falló por su resguardo (el compartido lee `$args[1]` y el script corre con `Set-StrictMode Latest`; el script en sí terminó bien). Corregido con un resguardo propio en un commit nuevo de T3.

## Siguiente paso

Abrir la PR a mano, esperar con `wait`, fusionar y `done`.
