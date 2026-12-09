# ODD: separador de un requisito modificado y espera de la PR (integrate-separador-y-espera-pr)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/integrate-separador-y-espera-pr.md`. Espejo Engram: `odd/integrate-separador-y-espera-pr/tasks`.
> Rama: `fix/integrate-separador-y-espera-pr` · worktree `C:\repos\axiom-wt\integrate-separador-y-espera-pr\axiom` · base `origin/main` `7dc46c5e1`.

Tipo: bug

## Objetivo

Corregir los dos candidatos que dejó `kind-bug-sin-work-item` (PR #473):

1. **Separador perdido.** `axiom archive integrate --odd` (y cualquier composición) quita la línea `---` que cerraba un requisito sustituido por MODIFIED.
2. **PR dada por lista antes de tiempo.** `gh pr checks <n> --required --watch`, que recomiendan `CLAUDE.md`, `AGENTS.md` y el verbo `pr` del envoltorio, terminó en verde y `gh pr merge` se negó («the base branch policy prohibits the merge»).

## Exploración (en `7dc46c5e1`)

### Separador

- Causa: `parseSpecDocument` (`internal/openspecdoc/compose.go:175`) corta los segmentos en cada `### Requirement:` y cada `## `, así que el `---` y las líneas en blanco que siguen a un requisito pertenecen a su segmento. MODIFIED sustituye el texto entero del segmento por el bloque de la delta (`compose.go:464`), y el bloque de la delta no trae el separador: se pierde.
- Evidencia: en #473, RF-BRA-12 de `change-branch-lifecycle` perdió el `---` que lo separaba de RF-BRA-13.
- RF-ARC-12 (`sdd-archive-lifecycle`) exige conservar byte a byte lo que no pertenece a un bloque editado; el separador entre requisitos es contenido entre bloques.

### Espera de la PR

- El diagnóstico de #473 («hasta que acaba CodeQL») era incorrecto. El ruleset activo de `main` exige tres checks: `Go Format`, `Unit Tests` y `Verify PR Origin & Authority` (`gh api repos/IGutierrezZ/axiom/rulesets/23886794`). `Unit Tests` (`.github/workflows/ci.yml:749`) agrega los jobs de pruebas con `needs`, y GitHub no lo crea hasta que terminan. `gh pr checks --required --watch` solo conoce los checks ya creados: salió con los otros dos en verde y `Unit Tests` aún sin existir, y por eso la fusión se negó.
- `gh pr view --json mergeStateStatus` sí lo sabe: `BLOCKED` mientras falta un obligatorio; `CLEAN` o `UNSTABLE` (un informativo falló) cuando se puede fusionar.
- Ambos envoltorios (`scripts/axiom-worktree.ps1:233`, `scripts/axiom-worktree.sh`) imprimen el consejo erróneo; `CLAUDE.md:15` y `AGENTS.md:21` lo fijan como regla.

## Decisiones

- **Separador.** Al sustituir un requisito por MODIFIED, si el segmento de la canónica terminaba en una línea de separación (`---`, `***` o `___`) seguida o precedida solo de líneas en blanco, esa cola se conserva detrás del bloque nuevo, salvo que el bloque de la delta ya termine en un separador. RENAMED, REMOVED y ADDED no cambian.
- **Espera.** Verbo nuevo `wait <slug>` en los dos envoltorios: lee la rama del cambio de `axiom branch status`, consulta cada 30 s `mergeStateStatus` y termina con 0 en `CLEAN`, `UNSTABLE` o `HAS_HOOKS`; con 1 si la PR tiene conflictos (`DIRTY`), está desfasada (`BEHIND`) o es borrador (`DRAFT`), si falla un check obligatorio (`gh pr checks --required` sale con 1) o si se agota la espera (90 min). `AXIOM_WORKTREE_POLL_SECONDS` y `AXIOM_WORKTREE_WAIT_LIMIT` ajustan el intervalo y el número de consultas (las pruebas los ponen a 0 y a pocos intentos). `pr` y la documentación remiten a `wait`; no se usa auto-merge.

## Alcance autorizado

- `internal/openspecdoc/compose.go` y sus pruebas.
- `scripts/axiom-worktree.ps1`, `scripts/axiom-worktree.sh` e `internal/workspace/scripts_axiom_worktree_test.go`.
- `CLAUDE.md` y `AGENTS.md` (regla de PR lista).
- Spec viva por `axiom archive integrate --odd integrate-separador-y-espera-pr`: `sdd-archive-lifecycle` (RF-ARC-12) y `change-branch-lifecycle` (RF-BRA-25).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/openspecdoc/ -run '<pruebas>'` y `go test ./internal/workspace/ -run TestScriptsAxiomWorktree`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para las dos (unidades pequeñas, independientes y entendidas; sin escritor delegado). Previsión: ~250 líneas.

- [x] **T1 · Separador** MODIFIED conserva la cola de separación del requisito sustituido (`keepSeparatorTail`, `compose.go`), y `NormalizeBody` la ignora al comparar, para que una segunda integración vea `already` y un ADDED repetido no diverja (este segundo fallo ya existía). RED observado: `TestComposeModifiedKeepsTheSeparator*` y `TestClassifyInIgnoresTheSeparatorThatClosesARequirement`. GREEN: `go test ./internal/openspecdoc/ ./internal/livespec/ ./internal/sddstatus/` y `./internal/cli/ -run 'Archive|Compose|Integrat'` en verde. Commit: ver Progreso.
- [x] **T2 · Espera** verbo `wait` en los dos envoltorios (`Get-ChangeBranch` y `change_branch` comparten con `pr` la lectura de la rama), `pr` remite a él, y `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` cambian la regla y añaden `wait` a los verbos con `-Lane odd`. RED observado ejecutando `TestScriptsAxiomWorktreeWaitUntilThePRCanBeMerged` y `TestScriptsAxiomWorktreePrPointsToWait` contra los envoltorios de `HEAD` (los nuevos se escribieron antes que la prueba; se copiaron aparte y se restauraron). GREEN: `go test ./internal/workspace/ -run TestScriptsAxiomWorktree` en verde (sh y ps1). Commit: ver Progreso.
- [ ] **T3 · Cierre** `axiom archive integrate --odd integrate-separador-y-espera-pr` y registro de commits.

## Criterios de aceptación

- Una delta MODIFIED sobre un requisito seguido de `\n---\n\n` deja el `---` en su sitio; sin separador, la salida no cambia.
- `wait` termina con 0 cuando `mergeStateStatus` pasa de `BLOCKED` a `CLEAN`, y con 1, nombrando la causa, ante un obligatorio fallido o `DIRTY`.
- `pr`, `CLAUDE.md` y `AGENTS.md` ya no presentan `gh pr checks --required --watch` como criterio de PR lista.

## Spec viva

Pendiente de redactar en T3.

## Progreso

- Worktree creado con `scripts/axiom-worktree.ps1 new integrate-separador-y-espera-pr -Lane odd -Prefix fix`.

## Siguiente paso

T1.
