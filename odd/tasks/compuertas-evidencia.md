# ODD: Autoridad de edición sin ejemplos y evidencia de integración coherente (compuertas-evidencia)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/compuertas-evidencia.md`. Espejo Engram: `odd/compuertas-evidencia/tasks`.
> Rama: `fix/compuertas-evidencia` · worktree `C:\repos\axiom-wt\compuertas-evidencia\axiom`.

Tipo: bug

## Objetivo

Sesión S30 de la ronda 3 de correcciones tras la prueba de migración KVP25. Cierra tres hallazgos ya triados:

- **H-116 (P2).** El detector de autoridad de edición lee las casillas de ejemplo que hay dentro de bloques de código.
- **H-113 (P3).** `--evidence` con `--evidence-kind pr_merged` se descarta sin aviso.
- **H-114 (P3).** `--base-ref` fuera de `pr_merged` se guarda sin significado, en la CLI y en el panel.

## Problema y porqué

- Un `tasks.md` que documenta el formato con un ejemplo vallado (```` ``` ```` o `~~~`) puede bloquear `apply` con `edit_authority_missing` por una ruta que nadie va a editar. El resto de lectores de casillas (barrera multirol, panel, `sdd status`) ya ignora los bloques desde H-85 con `multirole.ScanTaskLines`.
- `gate record` acepta banderas de evidencia que la clase elegida no guarda: el operador cree que quedaron registradas y se pierden (`--evidence` con `pr_merged`) o se guardan sin significado (`--base-ref` con `deployment` o `attestation`). Es el patrón de H-102 (`--commit`), ya corregido.

## Decisiones (triaje, ronda 3)

- H-116: `corregir` P2, reutilizando `multirole.ScanTaskLines`.
- H-113: `corregir` P3, rechazar `--evidence` con `pr_merged`.
- H-114: `corregir` P3, rechazar `--base-ref` fuera de `pr_merged` en la CLI y no mostrarlo ni enviarlo en el panel. Incluye la parte de `baseRef` de H-115.
- Igual que `--commit` (H-102), las dos banderas se rechazan también sin `--evidence-kind`, porque entonces tampoco se registran.

## Alcance autorizado

- `internal/sddstatus/edit_authority.go` y sus pruebas.
- `internal/kickoff/args.go`, `internal/kickoff/integration.go`, `internal/cli/sdd_gate_evidence.go` y sus pruebas.
- Panel: `internal/dashboard/assets/js/core/gate-evidence.js`, `internal/dashboard/assets/js/screens/detalle-puerta.js` y `internal/dashboard/jstest/gate-evidence.test.mjs`.
- Documentación: `docs/manual-de-inicio.md`, la ayuda de `axiom sdd gate` y la spec viva (RF-PLH-09, RF-ARC-19, RF-WEB-65).
- **No se tocan** `internal/sddstatus/status.go`, `internal/sddstatus/governance.go` ni `internal/cli/sdd_gate_digest.go` (son de S28).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales. Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): el RED y el GREEN se ven en la CI de la PR. En local, `gofmt -l`, `go vet` de los paquetes tocados, `bash scripts/deadcode-ratchet.sh` y `node --test` de la prueba del panel.

## Entrega

`single-pr`, un commit por tarea, PR abierta a mano. Previsión: unas 250 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

### H-116

- Causa confirmada en `main` (e26b40863): `detectUnauthorizedEditRoots` recorre `strings.Split(tasksText, "\n")` (`internal/sddstatus/edit_authority.go:110`) y `editTargetTokens` solo comprueba la gramática de la casilla (`:64`). `detectUnauthorizedEditRootsForCurrentWorkUnit` hace lo mismo para elegir la unidad actual y repartir líneas (`:429`, `:433`, `:448`). Ninguno salta las vallas.
- `multirole.ScanTaskLines` (`internal/multirole/task_scan.go:30-61`) ya salta ```` ``` ```` y `~~~` con la regla de cierre de CommonMark y devuelve el número de línea de cada casilla.
- Llamantes: `branch_context.go:135` y `edit_authority.go:526`, ambos a través de `detectUnauthorizedEditRootsForCurrentWorkUnit`.
- Reproducción: prueba nueva en `internal/sddstatus/edit_authority_test.go` con una casilla vallada que nombra un repositorio hermano; en `main` lo devuelve como raíz no autorizada.
- ¿Dónde más? `internal/dashboard/odd_listing.go:41-77` (`parseODDDoc`) cuenta las casillas de los documentos ODD sin saltar vallas: fuera de alcance, va a candidatos. `internal/livespec/odddoc.go:50` busca casillas dentro de vallas a propósito (la delta no debe llevarlas). El resto ya usa `ScanTaskLines` (`multirole/barrier.go`, `sddstatus/deferred_tasks.go`, `dashboard/service.go:1039`).

### H-113

- Causa confirmada: `evidenceRefFromArgs` (`internal/cli/sdd_gate_evidence.go:27-32`) toma `--commit` con `pr_merged` y descarta `--evidence`; `ValidateGateRecordArgs` (`internal/kickoff/args.go:583-606`) no lo rechaza. Sin `--evidence-kind`, `--evidence` tampoco se guarda (`internal/cli/sdd_gate_core.go:145`).
- El panel envía `text` con cualquier clase (`detalle-puerta.js:114-118`, `gate-evidence.js:19-23`) y el núcleo lo mapea a `Evidence` (`internal/dashboard/service_gates.go:470`).
- Reproducción: casos nuevos en la prueba de `ValidateGateRecordArgs`.

### H-114

- Causa confirmada: `VerifyIntegrationEvidence` devuelve la evidencia con su `BaseRef` para cualquier clase (`internal/kickoff/integration.go:44-47`) y `sdd_gate_core.go:152` la copia a `evidence_base_ref`. `completeGateBaseRef` (`internal/cli/sdd_gate_base_ref.go`) ya solo completa la rama con `pr_merged`.
- El panel pinta y envía «Rama base» con cualquier clase (`detalle-puerta.js:118`, `gate-evidence.js:19-23`).
- ¿Dónde más? `--commit` ya se rechaza (H-102). `--evidence-kind` en una compuerta distinta de `integration` se acepta y se guarda: fuera de alcance, va a candidatos.
- La decisión del triaje sigue valiendo: la CLI rechaza y el panel oculta y no envía.

## Tareas

- [x] T1 · H-116: `detectUnauthorizedEditRoots` y `detectUnauthorizedEditRootsForCurrentWorkUnit` leen las casillas con `multirole.ScanTaskLines`, así que una casilla dentro de un bloque de código no exige autoridad. Prueba nueva con una casilla vallada (sin bloqueo) junto a una real (con bloqueo). Delta de RF-PLH-09.
  **Ruta:** inline (cambio acotado a un fichero).
  **Commit:** `2acb02296`.
  **Evidencia:** `gofmt -l` y `go vet ./internal/sddstatus` limpios. Prueba `TestEditAuthorityIgnoresCheckboxesInsideFencedCodeBlocks` (`internal/sddstatus/edit_authority_fence_test.go`): su RED y su GREEN se ven en la CI de la PR.
- [x] T2 · H-113 y H-114 en la CLI: `ValidateGateRecordArgs` rechaza `--evidence` con `pr_merged` o sin `--evidence-kind`, y `--base-ref` fuera de `pr_merged`; `VerifyIntegrationEvidence` deja vacío `BaseRef` fuera de `pr_merged`. Pruebas en `internal/kickoff`. Manual, ayuda y delta de RF-ARC-19.
  **Ruta:** inline.
  **Commit:** `425f178f2`.
  **Evidencia:** `gofmt -l` y `go vet` de `./internal/kickoff`, `./internal/cli` y `./internal/dashboard` limpios. Casos nuevos en `TestValidateGateRecordArgs`, `TestVerifyIntegrationEvidence` (deployment sin rama base), `TestRunSDDGateRecordRefusesEvidenceTheLedgerWouldLose` y `TestGateRecordMapsTheRequestToTheCore`: RED y GREEN en la CI.
- [x] T3 · H-114 y H-113 en el panel: «Rama base» y Commit solo con `pr_merged`, «Texto» solo con `deployment` y `attestation`; `evidencePayload` no envía los campos que la clase no guarda. Pruebas en `gate-evidence.test.mjs`. Delta de RF-WEB-65 y cierre con `axiom archive integrate --odd compuertas-evidencia`.
  **Ruta:** inline.
  **Evidencia:** `node --test internal/dashboard/jstest/gate-evidence.test.mjs`: 7 de 7 en verde (en `main` la prueba falla al importar `evidenceAccepts`, que no existía). `TestGateEvidenceCommitOnlyWithPRMerged` fija los marcadores del formulario: GREEN en la CI.

## Verificación en F7.3

- Un `tasks.md` con casillas de ejemplo dentro de un bloque de código no bloquea `apply` con `edit_authority_missing`.
- `gate record` rechaza `--evidence` con `pr_merged` y `--base-ref` con `deployment` o `attestation`, sin escribir `gates.yaml`.
- El formulario de `integration` del panel no muestra ni envía «Rama base» con `deployment` o `attestation`, ni «Texto» con `pr_merged`.

## Candidatos a hallazgo

- `internal/dashboard/odd_listing.go:41-77` (`parseODDDoc`): el tablero cuenta como tareas las casillas de ejemplo dentro de bloques de código de un documento ODD. No usa `ScanTaskLines`.
- `gate record --evidence-kind <clase>` en una compuerta distinta de `integration` se acepta y se guarda en `gates.yaml` (`internal/cli/sdd_gate_core.go:145-153`; `ValidateGateRecordArgs` no lo rechaza), aunque solo `integration` lleva evidencia.

## Spec viva

### Capacidad: planning-home-resolution

```openspec
## MODIFIED Requirements

### Requirement: Semántica de `workspaceRoot`, `planningHome` y Autoridad de Edición en el Status (RF-PLH-09)

El status v2 DEBE reportar `actionContext.workspaceRoot` igual al `workspaceRoot` resuelto, `planningHome.path` igual a la ruta absoluta del directorio `openspec` resuelto, `planningHome.mode` igual a `repo-local`, y `changeRoot` y `artifactPaths` bajo `planningHome.path`. `actionContext.allowedEditRoots` DEBE partir de `workspaceRoot` y DEBE incluir además las raíces de los worktrees y repositorios que `axiom branch ensure` registró para el cambio (capacidad `axiom-sdd-cli-integration`, RF-CLI-06); los repositorios de código hermanos que no estén registrados por `ensure` NO DEBEN autorizarse implícitamente y siguen el flujo de autorización por cambio existente (`axiom sdd-attempt grant`). Las autorizaciones por cambio, el registro de ejecución y el rechazo de cambios archivados DEBEN operar respecto a `workspaceRoot` y al repositorio git que lo contiene. La detección de rutas sin autoridad DEBE leer las casillas del plan con la misma gramática que `axiom sdd status`: una casilla dentro de un bloque de código vallado (```` ``` ```` o `~~~`) es un ejemplo y NO DEBE exigir autoridad de edición.
(Previously: la detección leía también las casillas de ejemplo dentro de bloques de código y podía bloquear con `edit_authority_missing` por una ruta que ninguna tarea edita)

#### Scenario: Valores del status en el workspace canónico
- **DADO** el workspace canónico con el cambio `inc-99-ejemplo`
- **CUANDO** se ejecuta `axiom sdd status inc-99-ejemplo --json` desde `<maestra>`
- **ENTONCES** `planningHome.path` es `<maestra>/repo-specs/openspec`, `planningHome.mode` es `repo-local` y `changeRoot` es `<maestra>/repo-specs/openspec/changes/inc-99-ejemplo`
- **Y** `actionContext.allowedEditRoots` es `["<maestra>/repo-specs"]`

#### Scenario: Un repositorio de código hermano no registrado exige autorización por cambio
- **DADO** un `tasks.md` cuya unidad de trabajo nombra un fichero de `<maestra>/repo-backend` que `ensure` no registró para el cambio
- **CUANDO** se consulta el status del cambio
- **ENTONCES** `applyState` es `blocked` con un motivo `edit_authority_missing` que nombra `<maestra>/repo-backend`
- **Y** el repositorio no figura en `allowedEditRoots` hasta que se ejecuta `axiom sdd-attempt grant`

#### Scenario: Una casilla de ejemplo dentro de un bloque de código no exige autoridad
- **DADO** un `tasks.md` que, dentro de un bloque de código vallado, muestra una casilla de ejemplo que nombra un fichero de `<maestra>/repo-backend`, y cuyas casillas reales solo nombran ficheros de `<maestra>/repo-specs`
- **CUANDO** se consulta el status del cambio
- **ENTONCES** `applyState` no es `blocked(edit_authority_missing)`

#### Scenario: Un repositorio registrado por `ensure` figura en `allowedEditRoots`
- **DADO** el workspace canónico, el cambio `inc-99-ejemplo` y `axiom branch ensure` ejecutado para él, que registró el worktree de `repo-backend`
- **CUANDO** se consulta el status del cambio
- **ENTONCES** `actionContext.allowedEditRoots` incluye `<maestra>/repo-specs` y la raíz absoluta del worktree de `repo-backend`

#### Scenario: Los cambios archivados siguen sellados
- **DADO** un cambio en `<maestra>/repo-specs/openspec/changes/archive/2026-10-04-inc-98-previo`
- **CUANDO** se ejecuta `axiom sdd gate record --cwd <maestra> --change inc-98-previo --gate spec --decision approved`
- **ENTONCES** la operación se rechaza por tratarse de un cambio archivado
```

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Las Evidencias `attestation` y `deployment` Exigen un Texto y `--commit` Solo Acompaña a `pr_merged` (RF-ARC-19)

`axiom sdd gate record --gate integration --evidence-kind attestation` DEBE exigir `--evidence "<texto>"` no vacío con lo que se comprobó, porque Axiom no puede verificar una atestación y el texto es la única evidencia registrada. `--evidence-kind deployment` DEBE exigir igualmente `--evidence "<entorno o URL>"` no vacío: Axiom tampoco puede verificar un despliegue, y esa aprobación cierra las tareas diferidas (RF-ARC-20). Sin el texto, DEBE rechazar con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. `--commit` solo lo registra la evidencia `pr_merged`: con otra clase, o sin `--evidence-kind`, `gate record` DEBE rechazarlo con un error de uso que nombra `--commit` y `pr_merged` sin escribir `gates.yaml`, en lugar de descartar el commit. `--base-ref` es la rama contra la que se comprueba el commit de `pr_merged` y solo esa clase la registra: con otra clase, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--base-ref` y `pr_merged` sin escribir `gates.yaml`. `--evidence` solo lo registran `deployment` y `attestation`: con `pr_merged`, cuya referencia es el commit, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. El registro de una evidencia que no es `pr_merged` NO DEBE llevar `evidence_base_ref`. El panel aplica la misma validación.
(Previously: `--evidence` con `pr_merged` se aceptaba y se descartaba, y `--base-ref` con `deployment` o `attestation` se guardaba en `evidence_base_ref` sin significado)

#### Scenario: Atestación sin texto

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind attestation` sin `--evidence`
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia

#### Scenario: Despliegue sin texto

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind deployment` sin `--evidence` o con un `--evidence` en blanco
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia y las tareas diferidas siguen `pending`

#### Scenario: `--commit` con una evidencia que no lo guarda

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind attestation --evidence "merges locales" --commit abc1234`
- **ENTONCES** se rechaza nombrando `--commit` y `pr_merged`
- **Y** `gates.yaml` no cambia

#### Scenario: `--evidence` con `pr_merged`

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind pr_merged --commit abc1234 --evidence "PR 12"`
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia

#### Scenario: `--base-ref` con una evidencia que no lo guarda

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind deployment --evidence "pre" --base-ref main`
- **ENTONCES** se rechaza nombrando `--base-ref` y `pr_merged`
- **Y** `gates.yaml` no cambia
```

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: El formulario de `integration` pide Commit solo con `pr_merged` (RF-WEB-65)

El formulario de evidencia de la compuerta `integration` del panel DEBE mostrar y enviar los campos Commit y Rama base solo con la clase `pr_merged`, la única cuyo registro los guarda (RF-ARC-19), y el campo Texto solo con `deployment` y `attestation`. Un campo que la clase elegida no guarda NO DEBE verse ni enviarse, aunque se hubiera escrito antes de cambiar de clase.
(Previously: solo el campo Commit dependía de la clase; Rama base y Texto se mostraban y enviaban con cualquier clase)

#### Scenario: Atestación con un commit escrito
- **DADO** el formulario de `integration` con la clase `pr_merged` y un commit escrito
- **CUANDO** se cambia la clase a `attestation` y se aprueba
- **ENTONCES** el campo Commit está oculto
- **Y** la evidencia enviada no lleva `commit`

#### Scenario: Despliegue con una rama base escrita
- **DADO** el formulario de `integration` con la clase `pr_merged`, un commit y una rama base escritos
- **CUANDO** se cambia la clase a `deployment`, se escribe el entorno en Texto y se aprueba
- **ENTONCES** los campos Commit y Rama base están ocultos
- **Y** la evidencia enviada lleva `text` y no lleva `commit` ni `baseRef`

#### Scenario: PR fusionada con un texto escrito
- **DADO** el formulario de `integration` con la clase `attestation` y un texto escrito
- **CUANDO** se cambia la clase a `pr_merged`, se escribe el commit y se aprueba
- **ENTONCES** el campo Texto está oculto
- **Y** la evidencia enviada no lleva `text`
```

## Progreso

- 2026-12-11: worktree creado, exploración hecha y documento registrado.
- 2026-12-11: T1, T2 y T3 hechas, con un commit por tarea; la spec viva se integra en el commit de T3.

## Siguiente paso

PR a mano, CI con `wait`, merge con merge commit y `done`.
