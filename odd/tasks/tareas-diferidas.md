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
- [ ] **T4 · Cierre.** `axiom archive integrate --odd tareas-diferidas` con la spec viva.

Previsión: unas 400 líneas de autor (sin `delivery.split_hint_lines` en `axiom.yaml`): una PR.

## Spec viva

(pendiente de T4)

## Para S13 (guía)

- Procedimiento de diferir una tarea tras el despliegue: dejar la casilla sin marcar y añadir `[diferida: <motivo>]`; nunca quitar la casilla. Cerrarla aprobando `integration` con `--evidence-kind deployment --evidence "<entorno o URL>"`; con otra evidencia queda pendiente en el informe de archivo.

## Candidatos a hallazgo

- (por completar)

## Progreso

- Exploración hecha; documento creado.
- T1 (`9c9a2b09a`): RED observado (compilación en `multirole`/`sddstatus`; en `internal/cli` el mensaje decía «las saca de su plan» y la compuerta seguía cerrada con solo la diferida). GREEN: `go test ./internal/sddstatus ./internal/multirole ./internal/dashboard` ok; `./internal/kickoff -run "Gate|Role"` ok; `./internal/cli -run "TestRecordGate|TestRunSDDGateRecord|SDDStatus"` ok.
- T2 (`e6b52644a`): RED observado (`GateState.EvidenceKind` inexistente; sin la proyección, la v2 no llevaba `evidenceKind`). GREEN: `go test ./internal/kickoff ./internal/sddstatus` ok; `./internal/cli -run "Gate|SDDStatus|Status"` ok.
- T3: RED observado (`TestDeferredTaskDoctrine`: 19 textos ausentes en `sdd-tasks`, `sdd-apply`, `sdd-verify`, `report-format.md`, `sdd-archive` y `sdd-status-contract.md`). GREEN: `go test ./internal/assets` ok. Los envoltorios por agente (`claude|copilot|cursor|kiro/agents/sdd-*.md`) remiten al skill canónico y no cambian.
