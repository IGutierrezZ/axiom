# scripts-worktree

Tipo: bug

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/scripts-worktree.md`. Espejo en Engram: topic `odd/scripts-worktree/tasks`, proyecto `axiom`.
> Sesión S38 de la ronda 3 de correcciones (KVP25). Rama `fix/scripts-worktree`, worktree `C:\repos\axiom-wt\scripts-worktree\axiom`.

## Objetivo

Que el envoltorio local `scripts/axiom-worktree.{ps1,sh}` sirva para todo el ciclo de un cambio de este repositorio: la rama de archivado SDD (H-124), un `done` que no queda a medias cuando una sesión tiene el worktree abierto (H-125) y un `wait` que no confunde un error transitorio de `gh` con una PR inexistente (H-136). Y que el checkout principal no quede con ficheros sin seguimiento tras un `axiom sync` (H-133), que hoy marcan `axiom version` como `+dirty`.

## Problema y porqué

Decisiones del triaje (`C:\repos\kvp25-migracion\TRIAJE.md` › «Ronda 3»): `corregir` P3 H-124 y H-133; `mejorar` P3 H-125 y H-136.

- **H-124.** `pr` y `wait` solo buscan la rama de tipo `change` y `new` no crea la de archivado. S15 abrió la PR de archivo a mano y `wait` se quedó colgado sin salida (consultaba la PR ya fusionada del cambio, cuyo `mergeStateStatus` nunca llega a `CLEAN`).
- **H-125.** Con el worktree como directorio actual de otra sesión, `git worktree remove` vacía la carpeta pero no puede borrarla («Permission denied»): `axiom branch done` falla, el script termina antes de `git worktree prune` y el registro de git queda huérfano. Se arreglaba a mano con `prune` y repitiendo `done`, y quedaba una carpeta vacía.
- **H-136.** Con un 503 de `gh`, `wait` lo presentó como «PR no encontrada» y terminó.
- **H-133.** `axiom sync --scope=workspace` en el checkout principal escribe `.agents/skills/` (Codex), `opencode.json` y `.axiom-default-agent.json` (OpenCode), que `.gitignore` no cubre.

## Exploración

- **H-124 confirmado.** `scripts/axiom-worktree.ps1:111-130`: `Get-ChangeBranch` devuelve solo `kind -eq 'change'`; `new` (`:159-190`) no pasa `--archive`. `.sh:126-142`: el `awk` de `change_branch` imprime solo con `kind == "change"`; `new` (`:151-175`) igual. El producto ya da lo necesario: `axiom branch ensure --archive` admite `--prefix`, `--mode`, `--fetch`, `--cwd`, `--json` y `--lane` (`internal/cli/branch.go:215`, `:274`, `:294-330`) y `axiom branch status` añade la rama de archivado al plan con `kind: archive` (`internal/branch/engine/status.go:59-62`, `internal/branch/engine/archive_plan.go:103-125`, `internal/branch/types.go:57`). El carril odd no archiva (`archive_branch_not_applicable`, `internal/cli/branch.go:173`). El cuelgue de `wait`: consultaba la PR del cambio, ya fusionada, y solo distinguía `mergeStateStatus` (`ps1:280-292`, `.sh:245-258`); una PR `MERGED` o `CLOSED` agotaba las 180 consultas sin decir nada.
- **H-125 confirmado.** `ps1:338-341` hace `Fail` (sale) si `axiom branch done` falla, antes de `git worktree prune` (`ps1:356`). `.sh:297-300` y `:309`, igual.
- **H-136 confirmado.** `ps1:280-283`: cualquier código distinto de 0 de `gh pr view` se presenta como «gh no encontró la PR» y sale; `.sh:245-248`, igual. El `InvokeMethodOnNull` no se reproduce en el código actual (`[string]$null` es `""`), pero el diagnóstico erróneo sí.
- **H-133 confirmado.** `C:\repos\axiom` (checkout principal, solo lectura): `.agents/skills/` (13 skills, 2026-12-10 16:12), `.axiom-default-agent.json` (16:12, `schema: axiom.opencode-default-agent`) y `opencode.json` (23:51). Los escriben los adaptadores de workspace de Codex (`internal/agents/codex/workspace.go:25-26`, `:77`) y OpenCode (`internal/components/opencodedefault/ownership.go`). `.gitignore:41` solo ignora `.agents/tasks/`. `scripts/post-archive-sync.ps1:37` ejecuta `axiom sync --scope=workspace` en la raíz del repositorio del script: el checkout principal es un workspace registrado, así que es el sitio correcto y la salida es configuración por persona, igual que `.claude/` u `.opencode/` (ya ignoradas, `.gitignore:30-38`). No se cambia dónde sincroniza. Go marca `+dirty` cuando `git status --porcelain` lista ficheros sin seguimiento; ignorarlos lo quita.
- **¿Dónde más?** `gh pr view` solo lo usa `wait`; `scripts/require-ci-success.sh:32` y `scripts/verify-release-assets.sh:76` usan `gh api` en la CI, donde el fallo debe ser duro. Los documentos que describen los verbos: `CLAUDE.md:15-17`, `AGENTS.md:19-23`, `GEMINI.md:51-55`, `CONTRIBUTING.md:21-58` y `docs/manual-de-inicio.md:297` (este aún dice «`new`, `pr` y `done`», sin `wait`).
- **Pruebas existentes.** `internal/workspace/scripts_axiom_worktree_test.go` y `scripts_axiom_worktree_wait_test.go`: arnés en proceso con resguardos de `axiom` y `gh` (bash y .ps1). Las nuevas pruebas siguen ese arnés.
- **Decisión del triaje.** Sigue siendo válida para los cuatro hallazgos.

## Alcance

- `scripts/axiom-worktree.ps1` y `.sh`: `-Archive`/`--archive` en `new`, `pr` y `wait`; `wait` reconoce `MERGED`/`CLOSED`, avisa al cambiar de estado, separa «no existe la PR» de un error transitorio y reintenta; `done` poda y repite una vez si falla, y retira la carpeta vacía que quede.
- `.gitignore`: `.agents/`, `.axiom-default-agent.json`, `opencode.json`.
- `scripts/post-archive-sync.ps1`: solo un comentario que deja constancia de la revisión.
- Documentación: `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `CONTRIBUTING.md`, `docs/manual-de-inicio.md`.
- Spec viva: RF-BRA-25 (`change-branch-lifecycle`).

Fuera de alcance: código Go de producción.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (Cortex XDR): RED y GREEN en la CI de la PR. Valen `gofmt`, `go vet` y el deadcode instalado.
- PR a mano (`git push -u` y `gh pr create`) tras `gofmt -l` y `bash scripts/deadcode-ratchet.sh`; `wait` y `done` del propio script sí se usan.
- Fixtures sintéticos; nada de KVP25.

## TDD

- Modo: activado, con RED y GREEN observados en la CI (decisión del usuario del 2026-12-10, `PLAN-CORRECCIONES.md` §8.1).
- Ejecutor: `go test ./internal/workspace -run 'TestScriptsAxiomWorktree|TestRepoGitignore'`, solo en la CI.

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas por fichero; sin disparadores de delegación).

- [x] **T1 · H-124 · `-Archive` en `new`, `pr` y `wait`; `wait` reconoce una PR fusionada o cerrada.** Pruebas: `TestScriptsAxiomWorktreeArchiveBranch` (`new -Archive` pasa `--archive`; `pr`/`wait -Archive` toman la rama `kind: archive`; `-Archive` en el carril odd se rechaza) y dos casos nuevos de `TestScriptsAxiomWorktreeWaitUntilThePRCanBeMerged` (`MERGED` → 0, `CLOSED` → error). Documentos: `CLAUDE.md`, `AGENTS.md`, `GEMINI.md`, `CONTRIBUTING.md`, `docs/manual-de-inicio.md`. Commit `8f4dfb8c1`.
- [x] **T2 · H-125 · `done` poda y repite al fallar.** Prueba: `TestScriptsAxiomWorktreeDonePrunesAndRetries` (worktree real vaciado; `axiom branch done` falla una vez → poda, repite, 0 y carpeta retirada; falla dos veces → error tras podar). Documentos: `CLAUDE.md`, `AGENTS.md`, `CONTRIBUTING.md`. Commit `50ed9cc8e`.
- [x] **T3 · H-136 · `wait` distingue «no existe» de un error transitorio.** Prueba: tres casos nuevos de `TestScriptsAxiomWorktreeWaitUntilThePRCanBeMerged` (503 y después `CLEAN` → 0 tras reintentar; «no pull requests found» → error sin reintentar; 503 seguidos hasta `AXIOM_WORKTREE_ERROR_LIMIT=2` → error). Commit `5865ede1e`.
- [x] **T4 · H-133 · `.gitignore` y revisión de `post-archive-sync.ps1`; cierre con `axiom archive integrate --odd scripts-worktree`.** Prueba: `TestRepoGitignoreIgnoresWorkspaceSyncOutput` (`git check-ignore` con el `.gitignore` real ignora `.agents/`, `opencode.json` y `.axiom-default-agent.json` en la raíz, y no un `opencode.json` de `testdata`).

## Evidencia

- **RED.** Sin `go test` local; razonado con `ruta:línea` en `## Exploración`: en `main`, `Get-ChangeBranch` y `change_branch` solo aceptan `kind: change`, `wait` sale ante cualquier fallo de `gh` y no mira `state`, y `done` sale antes de `git worktree prune`. H-133: `git status` del checkout principal lista los tres como `??`.
- **Humo local de los scripts** (resguardos de `axiom` y `gh` en el scratchpad, sin binarios Go): `.sh` y `.ps1` observados en `wait -Archive` (consulta `inc/demo-archive`), `MERGED` → 0, `CLOSED` → 1, `-Lane odd -Archive` → rechazo, `pr -Archive` → nombra `inc/demo-archive`; `done` con un fallo → poda, repite, 0 y carpeta retirada; con dos → 1 tras podar; `wait` con `ERR503 CLEAN` → 0 (2 consultas), `NOTFOUND` → 1 (1 consulta), `ERR503` con margen 2 → 1 (2 consultas). El humo destapó que PowerShell pasaba `mergeStateStatus,state` como array a un `.ps1`: se entrecomilla (`--json 'mergeStateStatus,state'`). `git check-ignore` con el `.gitignore` nuevo: ignora los tres, no `testdata/opencode.json`.
- `gofmt -l internal/workspace` y `go vet ./internal/workspace`: limpios. Analizador de PowerShell: 0 errores. `bash -n`: limpio.
- **GREEN:** en la CI de la PR.

## Criterios de aceptación

- Las pruebas nuevas fallan en `main` (RED en la CI del primer push de cada tarea o razonado con `ruta:línea`) y pasan en la PR.
- `wait` de esta misma PR termina bien y `done` desmonta el cambio.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Dogfooding en este Repositorio (RF-BRA-25)

El repositorio de Axiom DEBE declarar en su `axiom.yaml` el bloque `git:` con `integration_branch: main` y `branch_prefix: inc`, y DEBE superar `axiom workspace validate`. `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN remitir a `axiom branch` para crear ramas y worktrees y NO DEBEN decir que el worktree se decide en apply. El destino de `scripts/axiom-worktree.ps1` y `.sh` y de `scripts/claude-hooks/guard-primary-checkout.ps1` (envoltorio fino o retirada) se resuelve en `sdd-design` (Q6). Los scripts `scripts/axiom-worktree.ps1` y `.sh` NO DEBEN fijar `main` a mano en la subida de la rama principal local tras `done`: DEBEN tomar la rama de integración resuelta del `repositories[].integrationBranch` del `axiom branch status --json` y, si no hay un JSON legible, caer a `main`; con la configuración actual de este repositorio `new`, `pr` y `done` DEBEN seguir funcionando igual. El verbo `wait <slug>` de ambos scripts DEBE dar la PR de la rama del cambio por lista solo cuando el `mergeStateStatus` de GitHub es `CLEAN`, `UNSTABLE` o `HAS_HOOKS`, o cuando la PR ya está fusionada (`MERGED`), y DEBE terminar con error si la PR tiene conflictos (`DIRTY`), está desfasada (`BEHIND`), es un borrador (`DRAFT`) o está cerrada sin fusionar (`CLOSED`), si no existe ninguna PR de la rama, si falla un check obligatorio o si se agotan las consultas; un fallo de `gh` que no dice que la PR no existe (un error del servidor, por ejemplo) DEBE reintentarse en la consulta siguiente y solo DEBE terminar con error tras `AXIOM_WORKTREE_ERROR_LIMIT` fallos seguidos (5 por defecto); `pr` DEBE remitir a `wait` y ni los scripts ni `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN presentar `gh pr checks --required --watch` como criterio de PR lista, porque un check obligatorio agregado (`Unit Tests`) no existe hasta que terminan los jobs de los que depende. Con `-Archive` (`--archive` en `.sh`), `new` DEBE crear la rama de archivado con `axiom branch ensure --archive` y `pr` y `wait` DEBEN operar sobre la rama de `kind: archive` del `axiom branch status --json` en lugar de la del cambio; `-Archive` solo vale en el carril `sdd` y `done` no lo necesita. Si `axiom branch done` falla, `done` DEBE ejecutar `git worktree prune` y repetirlo una vez antes de terminar con error, y DEBE retirar la carpeta de un worktree del cambio que haya quedado vacía. El producto no añade ninguna exención para cambios preexistentes: un cambio activo ya fusionado, como `inc-23-knowledge-profile` mientras no se archive, aparece como cambio pendiente de archivar (RF-BRA-21) sin bloquear nada.
(Previously: `pr` y `wait` solo operaban sobre la rama del cambio, `wait` trataba cualquier fallo de `gh` como una PR inexistente y `done` terminaba sin podar los worktrees si `axiom branch done` fallaba)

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
```

## Candidatos a hallazgo

- **`axiom sync` no excluye de git lo que escribe en la raíz de un proyecto.** `opencode.json`, `.axiom-default-agent.json` y `.agents/skills/` quedan sin seguimiento en cualquier proyecto con ámbito workspace (y un binario compilado allí sale `+dirty`), mientras que el estado de proyecto sí se excluye en `.git/info/exclude` (`internal/state/project_ignore.go:28`). Aquí se resuelve solo para este repositorio con `.gitignore`.
- **`scripts/post-archive-sync.ps1:21-31` ejecuta `git checkout main` en la raíz del script y `go install ./cmd/axiom`.** Lo segundo choca con la regla de Cortex XDR (sin binarios compilados en local) y lo primero falla si se lanza desde un worktree (`main` está en el checkout principal).
- **Los resguardos PowerShell de `internal/workspace/scripts_axiom_worktree_test.go` leen el JSON con `Get-Content -Raw` sin `-Encoding UTF8`.** Con un `t.TempDir()` con caracteres no ASCII (un perfil de usuario con tilde), las rutas de worktree llegan mal al script. Solo afecta a ejecuciones locales.

## Verificación en F7

- No se prueba en F7.3 (ficha S38). La preparación de F7.3 comprobará que `axiom version` ya no sale `+dirty` tras un `axiom sync` en el checkout principal.

## Progreso

- 2026-12-11: worktree creado, exploración hecha y documento escrito.
- 2026-12-11: T1 a T4 hechas; spec viva integrada en el commit de T4.

## Siguiente paso

- PR a mano, `wait`, merge con merge commit y `done`.
