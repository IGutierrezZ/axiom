# ODD: evidencia de la compuerta integration y tareas diferidas con un único analizador (diferidas-y-evidencia)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/diferidas-y-evidencia.md`. Espejo Engram: `odd/diferidas-y-evidencia/tasks`.
> Rama: `fix/diferidas-y-evidencia` · worktree `C:\repos\axiom-wt\diferidas-y-evidencia\axiom` · base `origin/main` `efbc3f6c9`.
> Sesión S18 de la ronda 2 de correcciones tras la prueba de migración (F7). Hallazgos H-81, H-102, H-84, H-85, H-86, H-87 y H-72; cierra los candidatos C1 a C4 de `odd/tasks/tareas-diferidas.md`.

Tipo: bug

## Objetivo

1. **H-81.** `gate record --evidence-kind deployment` exige `--evidence`, como `attestation`: esa evidencia cierra las tareas diferidas y sin texto no deja rastro.
2. **H-102.** `gate record --commit` con una clase distinta de `pr_merged` (o sin clase) se rechaza en lugar de descartarse sin aviso.
3. **H-85.** Un único analizador de casillas de tareas, compartido por `multirole` (barrera, panel) y `sddstatus`.
4. **H-84.** `ExtractPendingTasks` y la migración del panel al acumulativo no barren las tareas diferidas.
5. **H-87.** Con almacén Engram, `taskProgress.deferredTasks` lista las diferidas que ya cuenta `taskProgress.deferred`.
6. **H-86.** El comentario de `roleApplyGateOpen` atribuye `RolePending` a `CountTasks`.
7. **H-72.** La nota «Falta el delta de contexto» sale solo cuando toca, no desde la primera fase.

## Exploración (en `efbc3f6c9`)

### H-81 · `deployment` sin `--evidence`

- Causa confirmada: `ValidateGateRecordArgs` (`internal/kickoff/args.go:583-586`) solo exige `--evidence` con `attestation`. `evidenceRefFromArgs` (`internal/cli/sdd_gate_evidence.go:27-32`) guarda `--evidence` vacío como `evidence_ref` y `VerifyIntegrationEvidence` (`internal/kickoff/integration.go:43-47`) no comprueba nada que no sea `pr_merged`.
- Consecuencia: `deploymentClosesDeferred` (`internal/sddstatus/deferred_tasks.go:104-111`) cierra las diferidas con esa aprobación sin referencia del entorno.
- La validación es compartida: la CLI (`internal/cli/sdd_gate_core.go:47`) y el panel (`internal/dashboard/service_gates.go:470`) llaman a `kickoff.ValidateGateRecordArgs`; corregirla ahí cubre los dos.
- Documentación afectada: `docs/manual-de-inicio.md:217` solo menciona `attestation`. `docs/migracion-sdd-propio.md:264` ya muestra `--evidence "<entorno o URL>"`.

### H-102 · `--commit` descartado

- Causa confirmada: `ParseGateRecordArgs` acepta `--commit` con cualquier clase (`internal/kickoff/args.go:512-518`) y `evidenceRefFromArgs` solo lo usa con `pr_merged` (`sdd_gate_evidence.go:28-30`); con `deployment` o `attestation` el SHA se pierde, y sin `--evidence-kind` (`--gate spec --commit x`) también (`sdd_gate_core.go:145`).
- Patrón de rechazo existente: `validateCommitReviewShape` (`internal/cli/sdd_gate_commit_review.go:74`) rechaza `--commit-review` fuera de su compuerta nombrando la orden válida.
- ¿Dónde más? `--evidence` con `pr_merged` también se descarta (`sdd_gate_evidence.go:28`), y `--base-ref` con `deployment`/`attestation` se guarda sin significado (`sdd_gate_core.go:151`). Fuera del triaje: candidatos.

### H-85 · dos analizadores de casillas

- `multirole.CountTasks` (`internal/multirole/barrier.go:16-43`) reconoce solo `- [ ]`/`- [x]`/`- [X]` tras recortar espacios y cuenta casillas dentro de bloques de código.
- `sddstatus.scanTaskPlan` (`internal/sddstatus/deferred_tasks.go:36-72`) usa `taskCheckbox` (`status.go:1521`: viñeta `-`, `*` o numerada) y salta bloques ``` y ~~~ (`fencedCodeRun`, `status.go:1536`).
- Llamantes de `CountTasks`: la barrera (`barrier.go:100`) y el panel (`internal/dashboard/service.go:421,428,492`). Con el analizador compartido dentro de `CountTasks`, el panel no cambia de código.
- `sddstatus` ya importa `multirole` (`deferred_tasks.go:7`), así que el analizador vive en `multirole` y `sddstatus` lo reutiliza.
- ¿Dónde más? `internal/dashboard/odd_listing.go:31` (casillas del documento ODD, formato distinto y deliberado: solo `- [ ]` sin sangría), `internal/livespec/odddoc.go:49` (detector de casillas en deltas) e `internal/sddstatus/edit_authority.go:401` (prefijo de unidad de trabajo, sin saltar bloques de código). No son recuentos de plan de tareas; se anotan como candidatos.

### H-84 · migración de las diferidas

- `ExtractPendingTasks` (`barrier.go:47-67`) extrae toda `- [ ]`, también `- [ ] QA-10 … [diferida: …]`, aunque la barrera (`barrier.go:144-145`) avisa con `Tasks.Pending`, que ya excluye las diferidas: aviso y lista no cuadran.
- La migración del panel (`internal/dashboard/service.go:1060-1075`) marca cada `- [ ]` del origen como `- [x] ~~(migrada a acumulativo <rol>)~~`: la diferida pasa a contar como completada en el origen, lo que contradice RF-ARC-20 («una tarea `pending` … NUNCA se describe como completada»), y deja de cerrarse con la evidencia `deployment`.
- Decisión del triaje: «excluir o migrar con su marca». Se elige **excluir**: la diferida es una tarea viva del cambio que la compuerta `integration` con `deployment` cierra (RF-ARC-20); migrarla la sacaría del plan que la cierra. Excluida, conserva la marca en el plan de origen y en todas las vistas (`status`, verify, informe de archivo, panel), que es lo que pide la verificación en F7.2. RF-FAN-05 habla de «tareas no concluidas»: la delta lo precisa.

### H-87 · Engram cuenta pero no lista

- `resolveEngramStatus` cuenta con `countTaskProgressText` (`status.go:885`), pero `decorateDeferredTasks` (`deferred_tasks.go:78-80`, llamado en `status.go:516`) lee `ArtifactPaths.Tasks` como ficheros, y en Engram son claves (`sdd/<cambio>/tasks`, `status.go:1101-1103`): `readText` no encuentra nada y `deferredTasks` sale vacío.

### H-86 · comentario

- `internal/kickoff/machine.go:116-121` dice que «CountTasks always returns a value for a role it actually inspected»; `RolePending` lo calcula `sddstatus` (`governance.go:520-541`, `countTaskProgress`). Es el único comentario que queda con esa atribución (`grep -rn RolePending internal`); `docs/archive/ROADMAP.md` es histórico y no se toca.

### H-72 · nota del delta de contexto

- `blockArchiveOnDeclarations` (`internal/sddstatus/workspace_declarations.go:146-160`) añade a `notes` todas las causas de archivo «siempre»; la del delta (`:177-183`) sale desde la propuesta, cuando el delta todavía no puede existir (lo escribe `sdd-design`, RF-CTX-06).
- El aviso de la parada `design` (`designGateContextNote`, `design_context_note.go:40-55`, RF-GAT-36) ya cubre la fase de diseño; con las dos notas a la vez, la temprana duplica y tapa la buena (H-55).
- Decisión: la causa del delta sigue bloqueando el archivo (`dependencies.archive`, y `blockedReasons` cuando la ruta sería `archive`), pero solo entra en `notes` cuando `design` está hecho y la parada `design` no está abierta (ahí habla RF-GAT-36). El resto de causas no cambia.

### Decisiones del triaje

Siguen válidas con lo encontrado: ninguna pide tocar `internal/dashboard` fuera del bloque de migración de `service.go` (el panel hereda H-81, H-102 y H-85 por las funciones compartidas).

## Alcance autorizado

- `internal/kickoff/args.go`, `internal/kickoff/machine.go` (comentario) y sus pruebas.
- `internal/multirole/barrier.go`, `internal/multirole/deferred.go` (o fichero nuevo del analizador) y sus pruebas.
- `internal/sddstatus/deferred_tasks.go`, `status.go`, `workspace_declarations.go` y sus pruebas.
- `internal/dashboard/service.go`: solo el bloque de migración al acumulativo, y su prueba.
- `docs/manual-de-inicio.md`, `docs/usage.md`.
- Spec viva por `axiom archive integrate --odd diferidas-y-evidencia`: `sdd-archive-lifecycle` (RF-ARC-19) y `multi-role-fan-out` (RF-FAN-05).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; aun así se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/<paquete> -run '<pruebas>'`; en `internal/cli`, solo `-run`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas; sin escritor delegado, ningún disparador se cumple). Previsión: ~400 líneas.

- [x] **T1 · H-81** `deployment` exige `--evidence` en `ValidateGateRecordArgs`; docs (`manual-de-inicio.md`, `usage.md`) y delta RF-ARC-19. RED: `TestValidateGateRecordArgs/deployment_sin_evidencia` y `…_en_blanco` daban `nil`. GREEN: `go test ./internal/kickoff`, `./internal/cli -run TestRunSDDGateRecord…` y `./internal/workspace -run Docs` en verde. Commit `fe62d6c70`.
- [x] **T2 · H-102** `--commit` solo con `--evidence-kind pr_merged`, también sin clase; docs y delta RF-ARC-19. RED: `TestValidateGateRecordArgs/commit_con_attestation`, `commit_con_deployment` y `commit_sin_clase` daban `nil`. GREEN: `go test ./internal/kickoff`, `./internal/cli -run 'TestRunSDDGateRecord|TestRecordGate'` y `./internal/dashboard -run Gate` en verde. Commit: ver Progreso.
- [x] **T3 · H-85** analizador único `multirole.ScanTaskLines` (`internal/multirole/task_scan.go`) con la gramática `multirole.TaskCheckbox` (viñetas `-`, `*` y numeradas; salta bloques ``` y ~~~); lo usan `CountTasks` (barrera y panel), `DeferredReason` y `sddstatus.scanTaskPlan`, y `sddstatus.taskCheckbox` es la misma expresión. `fencedCodeRun` pasa de `sddstatus` a `multirole`. RED: `TestTaskProgressMatchesTheBarrierCount` (status 4 casillas, barrera 3: contaba la del bloque de código y no `*` ni numeradas) y `TestScanTaskLines…` sin compilar. GREEN: `go test ./internal/multirole`, `./internal/sddstatus` (completo, 62 s) y `./internal/dashboard` en verde. Commit: ver Progreso.
- [x] **T4 · H-84** `ExtractPendingTasks` y la migración del panel (`MigrateIncompleteTasksToCumulative`, solo su bloque de recorrido) excluyen las diferidas con `multirole.ScanTaskLines`; la línea migrada conserva su viñeta. Delta RF-FAN-05. RED: `TestExtractPendingTasksLeavesDeferredTasksInThePlan`, `TestEvaluateBarrierDoesNotMigrateDeferredTasks` (2 tareas a migrar con 1 pendiente) y `TestMigrateIncompleteTasksLeavesDeferredTasksInThePlan` (el acumulativo recogía `QA-10` y el ejemplo del bloque; RED observado revirtiendo `service.go` con un parche). GREEN: `go test ./internal/multirole` y `./internal/dashboard -run 'TestMigrateIncompleteTasks|Increment|Roles|Progress'` en verde. Commit: ver Progreso.
- [x] **T5 · H-87** `resolveEngramStatus` lista `deferredTasks` desde el texto de la observación `tasks` (estado `pending`: Engram no tiene gobernanza) y `decorateDeferredTasks` ya no lo pisa con almacén Engram. RED: `TestEngramStatusListsDeferredTasks` (`deferred` 1 y `deferredTasks` vacío). GREEN: `go test ./internal/sddstatus -run 'Deferred|Engram'` en verde. Commit: ver Progreso.
- [x] **T6 · H-86** comentario de `roleApplyGateOpen` (`internal/kickoff/machine.go`): `RolePending` lo llena `sddstatus` (`governance.go`, `countTaskProgress`), no `CountTasks`. Solo comentario: sin RED posible; `go vet ./internal/kickoff` en verde. Commit: ver Progreso.
- [x] **T7 · H-72** `declarationCauses` devuelve aparte la causa del delta y `blockArchiveOnDeclarations` solo la lleva a `notes` cuando `contextDeltaNoteDue` (design hecho y sin la parada `design` abierta, donde avisa RF-GAT-36); sigue bloqueando `archive` y entrando en `blockedReasons` cuando la ruta sería `archive`. RED: `TestMissingContextDeltaNoteOnlyWhenDue` (la nota salía sin `design.md` y junto a la de la parada). GREEN: `go test ./internal/sddstatus -run 'TestMissingContextDeltaNoteOnlyWhenDue|TestArchiveBlocked…|TestDesignGateWarns…|Declaration|Context'` en verde. Commit: ver Progreso.
- [x] **T8 · Cierre** `axiom archive integrate --odd diferidas-y-evidencia --path .` compuso RF-ARC-19 (`sdd-archive-lifecycle`) y RF-FAN-05 (`multi-role-fan-out`); el `--check` posterior da `already_integrated` en las dos. Comprobaciones finales: `go test ./internal/sddstatus ./internal/multirole ./internal/kickoff` completos y `./internal/cli -run 'SDDStatus|Deferred|ContextDelta|TechnicalContext|RoleBarrier|Barrier'` en verde. Commit: ver Progreso.

## Criterios de aceptación

- `gate record --gate integration --decision approved --evidence-kind deployment` sin `--evidence` se rechaza nombrando `--evidence` y no escribe `gates.yaml`; el panel da el mismo error.
- `gate record … --evidence-kind attestation --evidence x --commit <sha>` se rechaza nombrando `--commit` y `pr_merged`.
- `CountTasks` y `taskProgress` dan el mismo total, completadas, pendientes y diferidas para un plan con `*`, numeradas y casillas en bloques de código.
- Una tarea `[diferida: …]` de un rol `deferred` no aparece en `BarrierReport.DeferredTasks` ni se migra al acumulativo, y su línea de origen no cambia.
- Con almacén Engram, `taskProgress.deferredTasks` lista cada diferida con `tasks.md`, línea, texto, motivo y estado.
- Con `technical_context.maintained` y sin `design.md`, `notes` no lleva «Falta el delta de contexto»; `dependencies.archive` sigue `blocked`.

## Comprobaciones aplicables

- `go test ./internal/kickoff ./internal/multirole ./internal/sddstatus`.
- `go test ./internal/dashboard -run '<migración>'` y `./internal/cli -run '<gate record>'`.
- `scripts/pre-pr-check.sh` (lo ejecuta `pr`).

## Spec viva

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Las Evidencias `attestation` y `deployment` Exigen un Texto y `--commit` Solo Acompaña a `pr_merged` (RF-ARC-19)

`axiom sdd gate record --gate integration --evidence-kind attestation` DEBE exigir `--evidence "<texto>"` no vacío con lo que se comprobó, porque Axiom no puede verificar una atestación y el texto es la única evidencia registrada. `--evidence-kind deployment` DEBE exigir igualmente `--evidence "<entorno o URL>"` no vacío: Axiom tampoco puede verificar un despliegue, y esa aprobación cierra las tareas diferidas (RF-ARC-20). Sin el texto, DEBE rechazar con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. `--commit` solo lo registra la evidencia `pr_merged`: con otra clase, o sin `--evidence-kind`, `gate record` DEBE rechazarlo con un error de uso que nombra `--commit` y `pr_merged` sin escribir `gates.yaml`, en lugar de descartar el commit. El panel aplica la misma validación.
(Previously: solo `attestation` exigía `--evidence`; `deployment` se aceptaba sin texto y cerraba las tareas diferidas sin rastro del entorno, y `--commit` con `deployment` o `attestation` se aceptaba y no se guardaba)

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
```

### Capacidad: multi-role-fan-out

```openspec
## MODIFIED Requirements

### Requirement: Trazabilidad y Migración de Tareas Diferidas (RF-FAN-05)

El motor DEBE ser capaz de extraer las tareas no concluidas de roles con política `deferred` al momento de archivar y formatearlas para su migración al incremento acumulativo continuo (`openspec/changes/e2e-cumulative/tasks.md`), preservando el vínculo de trazabilidad con el incremento de origen (`[Ref: <cambio>]`). Solo se extraen y migran las tareas pendientes corrientes: una tarea marcada `[diferida: <motivo>]` NO DEBE extraerse ni migrarse, ni por la barrera ni por la migración del panel, y su línea de origen NO DEBE cambiar, porque sigue en su plan hasta que `integration` se aprueba con evidencia `deployment` (RF-ARC-20). Las casillas se reconocen con la misma gramática que `axiom sdd status`, así que una casilla dentro de un bloque de código no es una tarea.
(Previously: se extraía y migraba toda casilla sin marcar, también una tarea diferida, que en el origen quedaba marcada como completada)

#### Scenario: Formateo de tarea diferida con referencia al incremento archivado
- **DADO** un rol `e2e` en el cambio `inc-02-auth` con una tarea pendiente `- [ ] Probar flujo OAuth2 con Google`
- **CUANDO** el motor extrae las tareas diferidas
- **ENTONCES** la tarea generada incluye la referencia `[Ref: inc-02-auth] Probar flujo OAuth2 con Google`
- **Y** vincula la ruta de la especificación archivada correspondiente

#### Scenario: Una tarea diferida no se migra al acumulativo
- **DADO** un rol `qa` con `- [ ] 1.2 pendiente` y `- [ ] QA-10 E2E en pre [diferida: despliegue]` en su plan
- **CUANDO** se migran sus tareas no concluidas al acumulativo
- **ENTONCES** solo `1.2 pendiente` pasa al acumulativo y queda marcada como migrada en el origen
- **Y** la línea de `QA-10` sigue sin cambios en el plan de origen
```

## Candidatos a hallazgo

- **`--evidence` con `pr_merged` se descarta sin aviso.** `evidenceRefFromArgs` (`internal/cli/sdd_gate_evidence.go:28-30`) guarda solo `--commit` con `pr_merged`: el texto de `--evidence` se pierde, el mismo patrón que H-102 en la otra dirección.
- **`--base-ref` con `deployment` o `attestation` se guarda sin significado.** `sdd_gate_core.go:151` copia `evidence.BaseRef` a `evidence_base_ref` aunque solo `pr_merged` lo use para la comprobación de ancestro.
- **El formulario de `integration` del panel muestra siempre el campo Commit.** `internal/dashboard/assets/js/screens/detalle-puerta.js:109` lo pinta con cualquier clase y `evidenceValue` (`:172`) lo envía; tras H-102 el núcleo lo rechaza fuera de `pr_merged` con un mensaje de CLI. Debería mostrarse solo con `pr_merged` (superficie del panel, fuera de esta sesión).
- **El detector de autoridad de edición lee casillas dentro de bloques de código.** `internal/sddstatus/edit_authority.go:64,401,433,448` usa la gramática de casillas línea a línea sin saltar bloques ``` ni ~~~, al contrario que `ScanTaskLines`: un ejemplo de un bloque puede exigir autoridad sobre una ruta.

## Verificación en F7

- `integration` con `deployment` sin `--evidence` se rechaza (CLI y panel).
- QA-10 diferida conserva la marca en todas las vistas (status, verify, informe de archivo, panel) y no se migra al acumulativo.

## Progreso

- Exploración hecha; documento creado.
- T1 `fe62d6c70`, T2 `87b661849`, T3 `223ee3e19`, T4 `958f70038`, T5 `5111f1f1d`, T6 `b854db0c5`, T7 `140e63d0c` (SHA tras fusionar con autosquash los arreglos de la guarda de tamaño: una línea menos en `service.go` en T4 y la línea base de `status.go` bajada en T5), T8: commit de cierre con la integración.
- La suite de `internal/dashboard` completa pasó sin fallos de prueba tras T3; su guarda de checkout saltó porque hice el commit de T3 mientras corría (no es un fallo del cambio).
- Siguiente paso: `scripts/axiom-worktree.ps1 pr diferidas-y-evidencia -Lane odd`, `wait`, merge con merge commit y `done`.
