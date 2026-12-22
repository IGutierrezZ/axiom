# ODD: avisos de los scripts del worktree (scripts-worktree-avisos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/scripts-worktree-avisos.md`. Espejo Engram: `odd/scripts-worktree-avisos/tasks`, proyecto `axiom`.
> Rama: `fix/scripts-worktree-avisos` · worktree `C:\repos\axiom-wt\scripts-worktree-avisos\axiom` · base `origin/main` `8c14aa07b`.
> Sesión hija S71 de la ronda 10 de correcciones tras la prueba de migración KVP25. Hallazgos: H-238 y H-235 (P3).

Tipo: bug

## Objetivo

Que los scripts del worktree digan qué ha fallado:

1. **H-238.** `wait` nombra cada check fallido o cancelado cuando la PR está `UNSTABLE`.
2. **H-235.** `scripts/pre-pr-check.sh` avisa con claridad cuando el bash que lo ejecuta no encuentra `go`, y `CONTRIBUTING.md` dice que en Windows hace falta Git Bash.

## Problema y porqué

- `wait` termina con éxito en `UNSTABLE` con un texto genérico. En S63 una alerta real de CodeQL quedó oculta así.
- En Windows, el `bash` del `PATH` puede ser el de WSL, que no tiene `go`. Sin él, la comprobación previa culpa a gofmt («no pudo analizar algún fichero») y da por no pasadas todas las guardas, sin decir la causa.

## Alcance autorizado

- `scripts/axiom-worktree.ps1`, `scripts/axiom-worktree.sh`, `scripts/pre-pr-check.sh` y sus pruebas en `internal/workspace`.
- `CONTRIBUTING.md` y la spec de RF-BRA-25 (`change-branch-lifecycle`), por ODD.

## Restricciones

- `UNSTABLE` sigue terminando con código 0: los checks no obligatorios no bloquean.
- `scripts/axiom-worktree.ps1` conserva su BOM UTF-8 y sus finales de línea LF.
- Sin push, PR ni merge hasta que el usuario lo autorice.

## Modo TDD

RED observado antes de GREEN (instrucción de la sesión). Ejecutor: `go test ./internal/workspace/ -count=1 -run '<pruebas>'`. La suite completa la pasa la CI.

## Decisiones

- **Consulta sin comillas.** `gh pr checks <rama> --json name,bucket --jq '.[] | [.bucket, .name] | @tsv'`, y el filtro de `fail` y `cancel` lo hace cada script: PowerShell 5.1 no pasa intactas las comillas dobles a un ejecutable. Comprobado con `gh` real: esta consulta sale con 0 también en PRs con checks fallidos (#540, #521 y #512), así que un código distinto de 0 es un fallo de la consulta.
- **Una línea por check**, con su resultado: los nombres pueden llevar comas.
- **`go` se comprueba antes del primer paso**, solo con órdenes internas de bash, y para: sin `go` ningún paso da un resultado útil.

## Tareas

Ruta: directa en línea para todas (unidades de menos de 100 líneas, ya entendidas). Entrega: `single-pr`, un commit por tarea. Previsión: unas 300 líneas, la mayor parte de la delta.

- [x] **T1 · H-238** `wait` nombra los checks fallidos o cancelados en `UNSTABLE`, en los dos scripts (`Show-FailedChecks` y `show_failed_checks`). RED: `TestScriptsAxiomWorktreeWaitNamesTheFailedChecksOfAnUnstablePR` falla en `sh` y `ps1` en sus tres casos («la salida no dice "CodeQL (fallido)"», «…"No he podido consultar los checks"»). GREEN: `go test ./internal/workspace/ -count=1 -run '^TestScriptsAxiomWorktreeWait/^sh$'` y `…/^ps1$'`: `ok` las dos, incluida la prueba anterior de `wait`. Con `gh` real, en Windows PowerShell 5.1 y en Git Bash: la PR #512 da «Govulncheck (fallido)», la #547 ninguno y la #99999 el aviso de consulta fallida.
- [x] **T2 · H-235** aviso de `go` en `scripts/pre-pr-check.sh` y línea en `CONTRIBUTING.md`. El script no tenía ninguna prueba propia (las de `pr` lo sustituyen por un resguardo): la nueva, en `internal/workspace/scripts_pre_pr_check_test.go`, ejecuta el script real sin `go` en el `PATH`. RED: `TestScriptsPrePRCheckExplainsAMissingGo` reproduce el síntoma («gofmt no pudo analizar algún fichero», «go: command not found», todas las guardas como no pasadas y `[1/3]` ejecutado). GREEN: `go test ./internal/workspace/ -count=1 -run '^TestScriptsPrePRCheckExplainsAMissingGo$'`: `ok`; con Git Bash y sin `go`, el script muestra el aviso y sale con 1.
- [x] **T3 · Cierre** `axiom archive integrate --odd scripts-worktree-avisos --path .` compuso RF-BRA-25 y `--check` da después `already_integrated`. Comprobaciones finales: `gofmt -l` y `go vet` de `internal/workspace` limpios; todas las pruebas `^TestScripts` del paquete, en cuatro partes: `ok`, sin omitidas; `scripts/pre-pr-check.sh` con Git Bash: «todo en verde»; `scripts/axiom-worktree.ps1` conserva el BOM y los finales LF.

## Criterios de aceptación

- `wait` con `UNSTABLE` sale con 0 y nombra los checks fallidos y cancelados, no los que pasan; si la consulta falla, avisa y sale con 0.
- `scripts/pre-pr-check.sh` sin `go` sale con error, sin ejecutar ningún paso y nombrando `go` y Git Bash.
- RF-BRA-25 recoge los dos comportamientos.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Dogfooding en este Repositorio (RF-BRA-25)

El repositorio de Axiom DEBE declarar en su `axiom.yaml` el bloque `git:` con `integration_branch: main` y `branch_prefix: inc`, y DEBE superar `axiom workspace validate`. `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN remitir a `axiom branch` para crear ramas y worktrees y NO DEBEN decir que el worktree se decide en apply. El destino de `scripts/axiom-worktree.ps1` y `.sh` y de `scripts/claude-hooks/guard-primary-checkout.ps1` (envoltorio fino o retirada) se resuelve en `sdd-design` (Q6). Los scripts `scripts/axiom-worktree.ps1` y `.sh` NO DEBEN fijar `main` a mano en la subida de la rama principal local tras `done`: DEBEN tomar la rama de integración resuelta del `repositories[].integrationBranch` del `axiom branch status --json` y, si no hay un JSON legible, caer a `main`; con la configuración actual de este repositorio `new`, `pr` y `done` DEBEN seguir funcionando igual. El verbo `wait <slug>` de ambos scripts DEBE dar la PR de la rama del cambio por lista solo cuando el `mergeStateStatus` de GitHub es `CLEAN`, `UNSTABLE` o `HAS_HOOKS`, o cuando la PR ya está fusionada (`MERGED`), y DEBE terminar con error si la PR tiene conflictos (`DIRTY`), está desfasada (`BEHIND`), es un borrador (`DRAFT`) o está cerrada sin fusionar (`CLOSED`), si no existe ninguna PR de la rama, si falla un check obligatorio o si se agotan las consultas; un fallo de `gh` que no dice que la PR no existe (un error del servidor, por ejemplo) DEBE reintentarse en la consulta siguiente y solo DEBE terminar con error tras `AXIOM_WORKTREE_ERROR_LIMIT` fallos seguidos (5 por defecto). Con `UNSTABLE`, `wait` DEBE nombrar cada check fallido o cancelado de la PR, sea o no obligatorio, y terminar igualmente con éxito; si esa consulta de los checks falla, DEBE avisarlo con el motivo sin cambiar el resultado. `pr` DEBE remitir a `wait` y ni los scripts ni `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN presentar `gh pr checks --required --watch` como criterio de PR lista, porque un check obligatorio agregado (`Unit Tests`) no existe hasta que terminan los jobs de los que depende. Con `-Archive` (`--archive` en `.sh`), `new` DEBE crear la rama de archivado con `axiom branch ensure --archive` y `pr` y `wait` DEBEN operar sobre la rama de `kind: archive` del `axiom branch status --json` en lugar de la del cambio; `-Archive` solo vale en el carril `sdd` y `done` no lo necesita. Si `axiom branch done` falla, `done` DEBE ejecutar `git worktree prune` y repetirlo una vez antes de terminar con error, y DEBE retirar la carpeta de un worktree del cambio que haya quedado vacía. La comprobación previa `scripts/pre-pr-check.sh` DEBE terminar con error antes de su primer paso si no encuentra `go` en el `PATH` del bash que la ejecuta, con un aviso que nombre ese bash y diga que en Windows se usa Git Bash y no el `bash.exe` de WSL; `CONTRIBUTING.md` DEBE decir ese requisito. El producto no añade ninguna exención para cambios preexistentes: un cambio activo ya fusionado, como `inc-23-knowledge-profile` mientras no se archive, aparece como cambio pendiente de archivar (RF-BRA-21) sin bloquear nada.
(Previously: `wait` daba por buena una PR `UNSTABLE` sin nombrar el check fallido, y `scripts/pre-pr-check.sh` sin `go` en el `PATH` culpaba a gofmt y a todas las guardas)

#### Scenario: `axiom.yaml` de este repositorio declara `git:`
- **DADO** el `axiom.yaml` del repositorio de Axiom
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** reporta `COMPLIANT`
- **Y** el bloque `git:` declara `integration_branch: main` y `branch_prefix: inc`

#### Scenario: La documentación remite al verbo
- **DADO** los textos de `CLAUDE.md`, `AGENTS.md` y `GEMINI.md`
- **CUANDO** se inspeccionan (pin de texto)
- **ENTONCES** cada uno remite a `axiom branch ensure`
- **Y** ninguno afirma que el worktree se crea en apply

#### Scenario: Un cambio preexistente ya fusionado figura como pendiente de archivar
- **DADO** el cambio `inc-23-knowledge-profile` presente en la referencia de integración de este repositorio sin archivar
- **CUANDO** se ejecuta `axiom branch status --json`
- **ENTONCES** figura entre los cambios pendientes de archivar y el código de salida es `0`

#### Scenario: `done` usa la integración resuelta del `status`
- **DADO** un `status --json` con `repositories[0].integrationBranch: develop` y el checkout principal en `develop`
- **CUANDO** se ejecuta `scripts/axiom-worktree.ps1 done <slug>` o `scripts/axiom-worktree.sh done <slug>`
- **ENTONCES** tras `axiom branch done` el script avanza `develop` con `--ff-only` y no `main`

#### Scenario: Sin JSON legible `done` cae a `main`
- **DADO** un `status --json` ausente o ilegible
- **CUANDO** se ejecuta `done <slug>` en cualquiera de los dos scripts
- **ENTONCES** el script usa `main` como hasta ahora y no falla por ese motivo

#### Scenario: Con la configuración actual los scripts siguen igual
- **DADO** este repositorio con `integration_branch: main` y sin `main_branch`
- **CUANDO** se ejecutan `new`, `pr` y `done` de ambos scripts
- **ENTONCES** su comportamiento y su salida no cambian, salvo que `pr` remite a `wait` tras crear la PR

#### Scenario: `wait` espera a que GitHub deje fusionar la PR
- **DADO** una PR cuyo `mergeStateStatus` es `BLOCKED` mientras el check obligatorio agregado no existe y después `CLEAN`
- **CUANDO** se ejecuta `scripts/axiom-worktree.ps1 wait <slug>` o `scripts/axiom-worktree.sh wait <slug>`
- **ENTONCES** el script sigue consultando mientras es `BLOCKED` y termina con código `0` al llegar a `CLEAN`

#### Scenario: `wait` falla ante un obligatorio fallido o conflictos
- **DADO** una PR con un check obligatorio fallido, o con `mergeStateStatus` `DIRTY`
- **CUANDO** se ejecuta `wait <slug>` en cualquiera de los dos scripts
- **ENTONCES** termina con código distinto de `0` y nombra el check fallido o los conflictos

#### Scenario: La rama de archivado se crea, se publica y se espera con `-Archive`
- **DADO** un cambio SDD ya fusionado cuyo `axiom branch status --json` lista una rama de `kind: change` y otra de `kind: archive`
- **CUANDO** se ejecutan `new <slug> -Archive`, `pr <slug> -Archive` y `wait <slug> -Archive` en cualquiera de los dos scripts
- **ENTONCES** `new` invoca `axiom branch ensure` con `--archive`
- **Y** `pr` y `wait` operan sobre la rama de archivado y no sobre la del cambio

#### Scenario: `wait` termina ante una PR ya fusionada o cerrada
- **DADO** una PR de la rama cuyo estado es `MERGED`, o `CLOSED` sin fusionar
- **CUANDO** se ejecuta `wait <slug>` en cualquiera de los dos scripts
- **ENTONCES** termina en la primera consulta: con código `0` si está fusionada y con código distinto de `0` si está cerrada

#### Scenario: `wait` reintenta un error transitorio de `gh`
- **DADO** un `gh pr view` que falla con un error del servidor y en la consulta siguiente devuelve `CLEAN`
- **CUANDO** se ejecuta `wait <slug>` en cualquiera de los dos scripts
- **ENTONCES** avisa del error, repite la consulta y termina con código `0`
- **Y** si `gh` dice que no hay ninguna PR de la rama, termina con error sin reintentar

#### Scenario: `done` poda y repite cuando `axiom branch done` falla
- **DADO** un worktree del cambio cuya carpeta quedó vacía y un `axiom branch done` que falla la primera vez
- **CUANDO** se ejecuta `done <slug>` en cualquiera de los dos scripts
- **ENTONCES** ejecuta `git worktree prune`, repite `axiom branch done`, retira la carpeta vacía y termina con código `0`
- **Y** si `axiom branch done` vuelve a fallar, termina con código distinto de `0` tras podar

#### Scenario: `wait` nombra los checks fallidos de una PR `UNSTABLE`
- **DADO** una PR con `mergeStateStatus` `UNSTABLE`, un check informativo fallido y otro cancelado
- **CUANDO** se ejecuta `wait <slug>` en cualquiera de los dos scripts
- **ENTONCES** nombra los dos checks, sin nombrar los que pasaron, y termina con código `0`

#### Scenario: Un fallo al consultar los checks no cambia el resultado de `wait`
- **DADO** una PR con `mergeStateStatus` `UNSTABLE` y un `gh pr checks` que falla
- **CUANDO** se ejecuta `wait <slug>` en cualquiera de los dos scripts
- **ENTONCES** avisa de que no ha podido consultar los checks, con el motivo, y termina con código `0`

#### Scenario: La comprobación previa sin `go` lo dice y para
- **DADO** un bash cuyo `PATH` no contiene `go`
- **CUANDO** ejecuta `scripts/pre-pr-check.sh`
- **ENTONCES** termina con código distinto de `0` sin ejecutar ninguno de sus pasos
- **Y** el aviso nombra `go`, el bash que la ejecuta y Git Bash
```

## Progreso

- 2026-12-22: documento creado y T1, T2 y T3 hechas. Commits: `ddf1c64b5` (T1), `833cd9caf` (T2) y el de cierre (T3).
- Pendiente: autorización del usuario para publicar, y la CI de la PR (la suite completa y las pruebas de `sh` en Linux y macOS no se han ejecutado en local).

## Candidatos a hallazgo (fuera de alcance)

- **La consulta de los checks obligatorios de `wait` falla en Windows PowerShell 5.1.** `scripts/axiom-worktree.ps1` pasa a `gh pr checks --required` una expresión `--jq` con comillas dobles, que PowerShell 5.1 quita: `gh` responde «function not defined: fail/0» con código 1, y `2>$null` lo oculta. Reproducido con esa expresión y `gh` real. Consecuencia: con un obligatorio fallido, `wait` no lo detecta y agota las consultas (90 min) en lugar de terminar con error, que es lo que exige RF-BRA-25. La prueba no lo ve porque su `gh` es un `.ps1`, que recibe las comillas intactas. El `.sh` no está afectado. Arreglo: la misma expresión sin comillas de `Show-FailedChecks`.
