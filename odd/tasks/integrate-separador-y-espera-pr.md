# ODD: separador de un requisito modificado y espera de la PR (integrate-separador-y-espera-pr)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/integrate-separador-y-espera-pr.md`. Espejo Engram: `odd/integrate-separador-y-espera-pr/tasks`.
> Rama: `fix/integrate-separador-y-espera-pr` · worktree `C:\repos\axiom-wt\integrate-separador-y-espera-pr\axiom` · base `origin/main` `7dc46c5e1`, rebasada sobre `80f137437` (#474 y #475).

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
- [x] **T3 · Cierre** `axiom archive integrate --odd integrate-separador-y-espera-pr --path .` compuso RF-ARC-12 y RF-BRA-25. El `axiom` instalado (de `main`, sin T1) quitó el `---` que sigue a RF-ARC-12, que es el fallo de T1; se restauró a mano y una prueba temporal en proceso confirmó que `Compose` con el código de T1 produce esos mismos bytes. Su `--check` daba RF-ARC-12 como pendiente (el segundo fallo de T1); con el código corregido, `RunArchiveIntegrate --check` en proceso da `already_integrated` en las dos capacidades. Ambas pruebas temporales se borraron. La delta copia RF-ARC-12 entero, con su cita `REQ-24.45`: se declara en `internal/idmigration/residues.yaml` (`md-code`), como en otros documentos ODD.

## Criterios de aceptación

- Una delta MODIFIED sobre un requisito seguido de `\n---\n\n` deja el `---` en su sitio; sin separador, la salida no cambia.
- `wait` termina con 0 cuando `mergeStateStatus` pasa de `BLOCKED` a `CLEAN`, y con 1, nombrando la causa, ante un obligatorio fallido o `DIRTY`.
- `pr`, `CLAUDE.md` y `AGENTS.md` ya no presentan `gh pr checks --required --watch` como criterio de PR lista.

## Spec viva

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Fidelidad de Bytes al Componer (RF-ARC-12)

La composición DEBE preservar byte a byte todo lo que no pertenece a un bloque editado: finales de línea (LF y CRLF), marca de orden de bytes (BOM) UTF-8, contenido entre bloques y final del fichero. Los bloques insertados o sustituidos DEBEN emitirse con el final de línea del documento y NUNCA DEBEN introducir un BOM; si el fichero tiene BOM, se conserva. Si el documento no termina en salto de línea y el último bloque no se edita, el final del fichero se conserva. Una línea de separación (`---`, `***` o `___`) que cierra un requisito sustituido por MODIFIED, con las líneas en blanco que la apartan de su contenido y del bloque siguiente, es contenido entre bloques: la composición DEBE conservarla tras el bloque nuevo, salvo que el bloque de la delta ya termine en un separador, y la comparación de cuerpos que decide si un requisito ya está integrado o diverge DEBE ignorarla. (Es REQ-24.45 de `spec-baseline-integration`.)
(Previously: una delta MODIFIED sustituía también el separador `---` que cerraba el requisito)

#### Scenario: Round-trip en LF, CRLF y CRLF con BOM
- **DADO** una especificación fixture en variantes LF, CRLF y CRLF con BOM
- **CUANDO** se compone un delta con ADDED, MODIFIED y REMOVED
- **ENTONCES** la salida es idéntica byte a byte a la original salvo en los bloques editados, en las tres variantes

#### Scenario: Los bloques editados usan el final de línea del documento
- **DADO** un documento CRLF y un delta en LF
- **CUANDO** se compone
- **ENTONCES** los bloques insertados o sustituidos usan CRLF y el fichero no contiene saltos LF sueltos

#### Scenario: El BOM se conserva y no se añade
- **DADO** un documento con BOM y otro sin BOM
- **CUANDO** se componen sendos deltas
- **ENTONCES** el primero conserva su BOM y el segundo no gana BOM

#### Scenario: Final de fichero sin salto de línea
- **DADO** un documento cuyo último bloque no termina en salto de línea y un delta que no lo edita
- **CUANDO** se compone
- **ENTONCES** el final del fichero conserva sus bytes

#### Scenario: MODIFIED conserva el separador que cerraba el requisito
- **DADO** una especificación con `---` entre dos requisitos y una delta MODIFIED del primero sin separador
- **CUANDO** se compone y se vuelve a clasificar la misma delta sobre el resultado
- **ENTONCES** el `---` sigue entre los dos requisitos, una sola vez y con el final de línea del documento
- **Y** la segunda clasificación da el requisito por ya integrado
```

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Dogfooding en este Repositorio (RF-BRA-25)

El repositorio de Axiom DEBE declarar en su `axiom.yaml` el bloque `git:` con `integration_branch: main` y `branch_prefix: inc`, y DEBE superar `axiom workspace validate`. `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN remitir a `axiom branch` para crear ramas y worktrees y NO DEBEN decir que el worktree se decide en apply. El destino de `scripts/axiom-worktree.ps1` y `.sh` y de `scripts/claude-hooks/guard-primary-checkout.ps1` (envoltorio fino o retirada) se resuelve en `sdd-design` (Q6). Los scripts `scripts/axiom-worktree.ps1` y `.sh` NO DEBEN fijar `main` a mano en la subida de la rama principal local tras `done`: DEBEN tomar la rama de integración resuelta del `repositories[].integrationBranch` del `axiom branch status --json` y, si no hay un JSON legible, caer a `main`; con la configuración actual de este repositorio `new`, `pr` y `done` DEBEN seguir funcionando igual. El verbo `wait <slug>` de ambos scripts DEBE dar la PR de la rama del cambio por lista solo cuando el `mergeStateStatus` de GitHub es `CLEAN`, `UNSTABLE` o `HAS_HOOKS`, y DEBE terminar con error si la PR tiene conflictos (`DIRTY`), está desfasada (`BEHIND`) o es un borrador (`DRAFT`), si falla un check obligatorio o si se agotan las consultas; `pr` DEBE remitir a `wait` y ni los scripts ni `CLAUDE.md`, `AGENTS.md` y `GEMINI.md` DEBEN presentar `gh pr checks --required --watch` como criterio de PR lista, porque un check obligatorio agregado (`Unit Tests`) no existe hasta que terminan los jobs de los que depende. El producto no añade ninguna exención para cambios preexistentes: un cambio activo ya fusionado, como `inc-23-knowledge-profile` mientras no se archive, aparece como cambio pendiente de archivar (RF-BRA-21) sin bloquear nada.
(Previously: los scripts de dogfooding fijaban `main` a mano tras `done` y daban la PR por lista con `gh pr checks --required --watch`)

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
```

## Progreso

- Worktree creado con `scripts/axiom-worktree.ps1 new integrate-separador-y-espera-pr -Lane odd -Prefix fix`.
- T1: `677dae522`. T2: `ea0d76020`. T3: commit de cierre de este documento.
- Pendiente: PR, `wait`, fusión con merge commit y `done`.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr integrate-separador-y-espera-pr -Lane odd` y espera con el nuevo `wait`.
