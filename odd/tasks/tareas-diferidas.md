# ODD: tareas diferidas tras el despliegue (tareas-diferidas)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/tareas-diferidas.md`. Espejo Engram: `odd/tareas-diferidas/tasks`, proyecto `axiom`.
> Rama: `inc/tareas-diferidas` · worktree `C:\repos\axiom-wt\tareas-diferidas\axiom`.

## Objetivo

Dar a SDD una marca de tarea diferida en los ficheros de tareas (`- [ ] QA-08 … [diferida: despliegue]`) para las tareas que solo se pueden hacer con un entorno desplegado: sale del recuento de pendientes que mantiene cerrada `role-apply`, `status`, verify y el informe de archivo la listan como pendiente, y la compuerta `integration` aprobada con evidencia `deployment` la da por cerrada. Unidad U9 del triaje de la prueba de migración KVP25 (sesión S09).

## Problema y porqué

- **H-42.** Una tarea que necesita un entorno desplegado (E2E contra preproducción) no cabe en una pasada de `apply`: mientras siga `- [ ]`, `allComplete: false` bloquea `verify` y `archive`, y Axiom no distingue «pendiente de entorno» de «pendiente».
- **H-45.** El apaño fue quitarle la casilla: el estado pasa a 21/21, pero la tarea desaparece del cómputo, ya no se distingue de texto suelto y nada la recuerda al archivar.

## Exploración (código de `main` `f6bd5a748`)

- **Cuatro analizadores de casillas.** `sddstatus.countTaskProgressText` (`internal/sddstatus/status.go:1583-1626`, expresión `taskCheckbox`, salta bloques de código) alimenta `TaskProgress` (`status.go:98-103`: `Total/Completed/Pending/AllComplete`, con `AllComplete = Total>0 && Pending==0`, `:1625`); `resolveRoleTasks` suma por fichero de rol (`internal/sddstatus/role_tasks.go:65-100`); `multirole.CountTasks` (`internal/multirole/barrier.go:16`, prefijos `- [x]`/`- [ ]`, sin bloques de código) alimenta la barrera multirol (`barrier.go:97`) y el dashboard (`internal/dashboard/service.go:420,427,491`); `dashboard/odd_listing.go:31-32` es de ODD y no aplica.
- **Recuento de `role-apply` (premisa matizada).** El comentario de `kickoff.Inputs` cita `multirole.CountTasks` (`internal/kickoff/machine.go:17`), pero `RolePending` sale de `sddstatus.countTaskProgress(...).Pending` en `governanceArtifactInputs` (`internal/sddstatus/governance.go:527-541`); `roleApplyGateOpen` exige `tracked && pending == 0` (`machine.go:119`). `gate record` aplica el mismo criterio (RF-GAT-35) y su motivo de cierre dice «la compuerta se abre cuando el rol las termina **o las saca de su plan**» (`internal/sddstatus/gate_opening.go:56-58`): la propia CLI empuja al apaño de H-45.
- **Consumo de `AllComplete`.** `resolveApplyState` (`status.go:1723`) da `all_done`; `resolveDependencies` (`:1735`) y `archivePhase` (`:709`) habilitan verify y archive; `artifactBlockedReasonsForRoleTasks` (`:1651`) avisa si un fichero no tiene casillas (`Total==0`), así que una tarea diferida debe seguir contando en `Total`.
- **Roles de plan compartido.** `multirole.UsesSharedTaskFiles` (`internal/multirole/types.go:37`) da `tasks.md` a `fullstack` y a `spec-only` (S08); `governance.go` cuenta ese `tasks.md` para el rol, así que la marca vale igual para los dos sin código propio.
- **Evidencia de `integration`.** `validEvidenceKinds` = `pr_merged`, `deployment`, `attestation` (`internal/kickoff/schema.go:52`); `deployment` nunca se verifica (`internal/kickoff/integration.go:44`) y se guarda en `GateRecord.EvidenceKind` (`internal/kickoff/types.go:241`). `GateState` no la proyecta (`types.go:288-301`) y ningún código relaciona la evidencia con las tareas.
- **Verify y archivo.** Ningún informe lo escribe Go: son de los agentes. La doctrina está en `internal/assets/skills/sdd-verify/SKILL.md:69` y `references/report-format.md:6` («completed and unfinished tasks»), `internal/assets/skills/sdd-archive/SKILL.md:82-84` («Honest Partial Archive»), `sdd-tasks/SKILL.md:102-138` (formato de tareas) y `sdd-apply/SKILL.md:200-218` (marcar `[x]`). El contrato de `status` está en `internal/assets/skills/_shared/sdd-status-contract.md`.
- **¿Dónde más?** `multirole.ExtractPendingTasks` y la migración a acumulativo del dashboard (`dashboard/service.go:1070`) barren toda `- [ ]`, también una diferida: queda fuera del alcance (candidato).

## Decisiones

- **Marca.** `[diferida: <motivo>]` (también `[deferred: <motivo>]`, para repositorios en inglés) en una línea de casilla sin marcar; el motivo no puede estar vacío. Un único reconocedor, `multirole.DeferredReason`, lo usan `CountTasks` y `countTaskProgressText`. Una casilla marcada con la etiqueta cuenta como completada.
- **Recuento.** La diferida sigue en `Total`, no cuenta en `Pending` y suma en un campo nuevo `Deferred`; `AllComplete` sigue siendo `Total>0 && Pending==0`. Así `role-apply` se abre, `apply` llega a `all_done` y verify/archive quedan habilitados sin perder la tarea.
- **Listado.** `status` proyecta `taskProgress.deferred` y `taskProgress.deferredTasks` (fichero, línea, texto, motivo y estado), ambos `omitempty`: sin diferidas la salida no cambia.
- **Cierre.** Una diferida está `pending` hasta que `integration` está aprobada con evidencia `deployment`; entonces `status` la proyecta `closed`. Con `pr_merged` o `attestation` sigue `pending` y el informe de archivo la lista como pendiente (archivo honesto parcial, RF-ARC-10).
- **Doctrina.** `sdd-tasks` define la marca; `sdd-apply` no la marca ni quita la casilla; `sdd-verify` y `sdd-archive` listan las diferidas con su estado; el motivo de cierre de `role-apply` deja de sugerir sacarlas del plan. El procedimiento de la guía es de S13.

## Tareas

TDD: desactivado (sin configuración en `axiom.yaml`); se exige igualmente prueba RED por tarea (brief del coordinador). Runner: `go test` por paquete y `-run` en `internal/cli`.

- [x] **T1 · H-45 — reconocedor y recuento.** Ruta: inline. `multirole.DeferredReason`; `CountTasks` y `countTaskProgressText` cuentan `Deferred`; `TaskProgress.Deferred` y `Status.DeferredTasks` (fuera de `TaskProgress`, que se compara con `==`); proyección v2 dentro de `taskProgress` y texto; `role-apply` se abre con solo diferidas pendientes; motivo de cierre corregido. Comprobación: `go test ./internal/multirole ./internal/kickoff` y `./internal/sddstatus -run` y `./internal/cli -run Gate` focalizados.
- [x] **T2 · H-42 — cierre con evidencia `deployment`.** Ruta: inline. `GateState.EvidenceKind`; `status` proyecta `closed` con `integration` aprobada con `deployment`, y la v2 lleva `evidenceKind` en la `integration` aprobada. Comprobación: `go test ./internal/kickoff ./internal/sddstatus -run` focalizado.
- [x] **T3 · Doctrina y documentación.** Ruta: inline. `sdd-tasks`, `sdd-apply`, `sdd-verify` (+ `report-format.md`), `sdd-archive`, `sdd-status-contract.md`, `docs/usage.md`. Comprobación: `go test ./internal/assets` focalizado.
- [x] **T4 · Cierre.** `axiom archive integrate --odd tareas-diferidas` con la spec viva.

Previsión: unas 400 líneas de autor (sin `delivery.split_hint_lines` en `axiom.yaml`): una PR.

## Spec viva

### Capacidad: sdd-block-review-gates

```openspec
## ADDED Requirements

### Requirement: Una Tarea Diferida No Mantiene Cerrada `role-apply` y la Cierra `integration` con Evidencia `deployment` (RF-GAT-37)

Una tarea que solo se puede hacer con un entorno desplegado DEBE poder marcarse como diferida: una casilla sin marcar de un fichero de tareas que lleva la etiqueta `[diferida: <motivo>]` (o `[deferred: <motivo>]`) con un motivo no vacío. La tarea diferida DEBE seguir contando en el total del plan y NO DEBE contar como pendiente, de modo que NO mantiene cerrada la compuerta `role-apply` del rol (RF-GAT-35) ni impide que `apply` llegue a `all_done` ni que verify y archive queden habilitados. Vale igual para los roles de plan compartido (`fullstack` y `spec-only`, que usan `tasks.md`) y para los ficheros `tasks.<rol>.md`. Una casilla marcada con la etiqueta es una tarea completada. Una etiqueta sin motivo, o sin casilla, NO es una tarea diferida. La tarea diferida está `pending` hasta que la compuerta `integration` se aprueba con evidencia `deployment`, y DEBE quedar `closed` a partir de entonces; aprobada con `pr_merged` o `attestation`, sigue `pending`. El motivo de cierre de `role-apply` con tareas pendientes DEBE enseñar la marca y NO DEBE invitar a sacar la tarea del plan: quitar la casilla nunca es la vía para diferir una tarea.

#### Scenario: Solo queda una tarea diferida y `role-apply` se abre

- **DADO** un cambio `checkpointed` con el rol `fullstack` y un `tasks.md` con una tarea hecha y `- [ ] QA-08 E2E contra pre [diferida: despliegue]`
- **CUANDO** se ejecuta `axiom sdd gate record --gate role-apply:fullstack --decision approved`
- **ENTONCES** la compuerta está abierta y la aprobación se registra
- **Y** `axiom sdd status` proyecta `apply: all_done` con `taskProgress.deferred: 1`

#### Scenario: Con tareas pendientes el motivo de cierre enseña la marca

- **DADO** el mismo cambio con una tarea pendiente además de la diferida
- **CUANDO** se intenta aprobar `role-apply:fullstack`
- **ENTONCES** sale con `gate_not_open`, cuenta 1 tarea pendiente y nombra `[diferida: <motivo>]` en lugar de sugerir sacarla del plan

#### Scenario: `integration` con evidencia `deployment` cierra la tarea diferida

- **DADO** el cambio con `role-apply` aprobado y la tarea diferida pendiente
- **CUANDO** se aprueba `integration` con `--evidence-kind deployment`
- **ENTONCES** `axiom sdd status` proyecta la tarea diferida `closed` y la compuerta `integration` con `evidenceKind: deployment`
- **Y** aprobada con `--evidence-kind pr_merged`, la tarea diferida sigue `pending`
```

### Capacidad: sdd-archive-lifecycle

```openspec
## ADDED Requirements

### Requirement: Status, Verify y el Informe de Archivo Listan las Tareas Diferidas (RF-ARC-20)

`axiom sdd status` DEBE proyectar en `taskProgress.deferred` el número de tareas diferidas y en `taskProgress.deferredTasks` cada una con su fichero de tareas, su línea, su texto, su motivo y su estado (`pending` o `closed`); ambos campos se omiten cuando no hay tareas diferidas, de modo que un plan sin ellas proyecta lo mismo que antes. La salida de texto DEBE añadir al progreso el número de diferidas cuando las hay. El informe de verify DEBE listar las tareas diferidas aparte, como pendientes y nunca como verificadas. El informe de archivo DEBE llevar la sección `## Tareas Diferidas` con cada una y su estado: una tarea `pending` queda pendiente tras archivar y NUNCA se describe como completada; `closed` solo cuando `integration` se aprobó con evidencia `deployment`. La doctrina de `sdd-tasks` y `sdd-apply` DEBE fijar que diferir es marcar y nunca quitar la casilla.

#### Scenario: Status lista la tarea diferida pendiente

- **DADO** un cambio con `- [ ] QA-08 E2E [diferida: despliegue]` en `tasks.md`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `taskProgress.deferredTasks` lleva `tasks.md`, la línea, el texto, el motivo `despliegue` y el estado `pending`

#### Scenario: Un plan sin tareas diferidas no cambia

- **DADO** un cambio sin ninguna etiqueta `[diferida: …]`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `taskProgress` no lleva `deferred` ni `deferredTasks`

#### Scenario: El informe de archivo conserva la tarea diferida pendiente

- **DADO** un cambio archivado con `integration` aprobada con `pr_merged` y una tarea diferida
- **CUANDO** `sdd-archive` escribe el informe
- **ENTONCES** la sección `## Tareas Diferidas` lista la tarea como pendiente y no la describe como completada
```

## Para S13 (guía)

- Procedimiento de diferir una tarea tras el despliegue: dejar la casilla sin marcar y añadir `[diferida: <motivo>]`; nunca quitar la casilla. Cerrarla aprobando `integration` con `--evidence-kind deployment --evidence "<entorno o URL>"`; con otra evidencia queda pendiente en el informe de archivo.

## Candidatos a hallazgo

- **C1 · migración a acumulativo.** `multirole.ExtractPendingTasks` (`internal/multirole/barrier.go:~48`) y la migración del dashboard (`internal/dashboard/service.go:1070`) barren toda `- [ ]`, también una diferida, y la marcan `- [x] ~~(migrada…)~~`: una tarea diferida pasaría al incremento acumulativo como pendiente corriente y perdería su estado. Decidir si la diferida se excluye o se migra con su marca.
- **C2 · dos analizadores de casillas.** `multirole.CountTasks` solo reconoce `- [ ]`/`- [x]` y no salta bloques de código, mientras `sddstatus.countTaskProgressText` admite `*` y numeradas y salta bloques (`status.go:~1608`): la barrera multirol y el dashboard pueden contar distinto que `status`. Esta sesión comparte solo el reconocedor de la marca.
- **C3 · el comentario de `kickoff.Inputs` citaba `multirole.CountTasks`** como origen de `RolePending`, que sale de `sddstatus` (`governance.go:527-541`): corregido aquí; conviene revisar otros comentarios que atribuyan recuentos a `CountTasks`.
- **C4 · `deployment` sin validación.** `gate record --evidence-kind deployment` acepta `--evidence` vacío (`internal/kickoff/args.go:562-590`), a diferencia de `attestation` (RF-ARC-19); ahora esa evidencia cierra tareas diferidas, así que un registro sin referencia del entorno las cierra sin rastro.

## Progreso

- Exploración hecha; documento creado.
- T1 (`9c9a2b09a`): RED observado (compilación en `multirole`/`sddstatus`; en `internal/cli` el mensaje decía «las saca de su plan» y la compuerta seguía cerrada con solo la diferida). GREEN: `go test ./internal/sddstatus ./internal/multirole ./internal/dashboard` ok; `./internal/kickoff -run "Gate|Role"` ok; `./internal/cli -run "TestRecordGate|TestRunSDDGateRecord|SDDStatus"` ok.
- T2 (`e6b52644a`): RED observado (`GateState.EvidenceKind` inexistente; sin la proyección, la v2 no llevaba `evidenceKind`). GREEN: `go test ./internal/kickoff ./internal/sddstatus` ok; `./internal/cli -run "Gate|SDDStatus|Status"` ok.
- T3 (`3bef89270`): RED observado (`TestDeferredTaskDoctrine`: 19 textos ausentes en `sdd-tasks`, `sdd-apply`, `sdd-verify`, `report-format.md`, `sdd-archive` y `sdd-status-contract.md`). GREEN: `go test ./internal/assets` ok. Los envoltorios por agente (`claude|copilot|cursor|kiro/agents/sdd-*.md`) remiten al skill canónico y no cambian.
- Ajuste de tamaño (trinquete `TestProductionSizesDoNotGrow` en la comprobación previa): el escáner, los tipos de diferidas y la asignación de `Status.DeferredTasks` salen de `status.go` a `deferred_tasks.go` (`decorateDeferredTasks`, tras los demás decoradores); `status.go` baja de 2091 a 2068 líneas y la línea base con él. El almacén Engram no tiene ficheros de tareas: cuenta `taskProgress.deferred` pero no lista `deferredTasks`.
- T4: `axiom archive integrate --odd tareas-diferidas` asigna RF-GAT-37 (sdd-block-review-gates) y RF-ARC-20 (sdd-archive-lifecycle); `--check` previo sin rechazos.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:GAT:1
    definitive: RF-GAT-37
    capability: sdd-block-review-gates
    requirement: Una Tarea Diferida No Mantiene Cerrada `role-apply` y la Cierra `integration` con Evidencia `deployment` (RF-GAT-37)
  - provisional: prov:ARC:1
    definitive: RF-ARC-20
    capability: sdd-archive-lifecycle
    requirement: Status, Verify y el Informe de Archivo Listan las Tareas Diferidas (RF-ARC-20)
```
