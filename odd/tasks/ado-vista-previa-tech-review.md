# ODD: vista previa del paso a «Tech Review» (ado-vista-previa-tech-review)
> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ado-vista-previa-tech-review.md`. Espejo Engram: `odd/ado-vista-previa-tech-review/tasks` (proyecto `axiom`).
> Rama: `inc/ado-vista-previa-tech-review` · worktree `C:\repos\axiom-wt\ado-vista-previa-tech-review\axiom` · base `origin/main` `0bb833b3c`.
> Sesión S61, ronda 9 de la prueba de migración KVP25 → Axiom. Hallazgo H-222, opción B decidida por el usuario.

## Objetivo
La persona debe poder ver, antes de aprobar `role-apply:<rol>`, el `PATCH` que llevará la Task a «Tech Review», y ver en la salida de `time` el estado actual de la Task.

Problema observado:
- `axiom sdd gate record --gate role-apply:<rol>` registra la decisión y luego emite `role.apply.approved` (`internal/cli/sdd_gate_core.go`). Las emisiones automáticas no tienen simulación (RF-INT-35) y no se tocan.
- `axiom integrations emit --event role.apply.approved --dry-run` falla antes de la compuerta aprobada: `buildManualEvent` llama a `lastGateRecord` («emit no fabrica aprobaciones», RF-INT-12) antes de que se mire `--dry-run`.
- El estado actual de la Task sale en `time propose|record --json` (`tracker.state`) pero el texto no lo imprime.

Alcance:
1. `axiom integrations emit --dry-run --assume-approved`: ensayo con una aprobación supuesta, solo para eventos de compuerta, sin escribir `gates.yaml`, sin encolar y sin tocar el outbox.
2. El texto de `time propose` y `time record` imprime «Estado de la Task: <estado>» cuando hay lectura del tracker. El JSON no cambia.
3. Valorar incluir en la vista previa de `emit --dry-run` el estado actual observado de la Task (solo si es pequeño y no amplía el contrato neutral de plugins más de ~60 líneas).
4. Ayuda de `integrations emit` y de `sdd gate record`.
5. Spec viva: RF-INT-12 y RF-INT-35.

Fuera de alcance: `RecordGate` (`sdd_gate_core.go`, salvo la ayuda), el panel, el contrato `axiom.sdd-gate-record/v1`, cualquier verbo real contra Azure DevOps (las pruebas usan el simulador `adotest`).

## Configuración
- TDD: activo (decisión del usuario para la sesión). Runner: `go test <paquetes> -count=1 -run <pruebas>`; en `internal/cli` siempre con `-run`. Sin `AXIOM_TEST_BUILD_BINARIES`.
- Ruta de implementación: **directa en línea**. Cada unidad ronda las 100-200 líneas, no hay unidades independientes en paralelo ni se supera el presupuesto de contexto: ningún disparador de delegación se cumple.
- Entrega: `single-pr`, un commit por unidad de trabajo.

## Decisiones
- **D1. Aprobación real previa.** Si la última decisión de la compuerta ya es `approved`, `--assume-approved` ensaya con el registro real (no se supone nada, `assumedApproval: false`); en otro caso (sin decisión o `rejected`) construye un registro sintético `approved` con el digest vigente. Motivo: una compuerta ya aprobada no se puede volver a aprobar (`gate record` la rechaza), así que un ensayo «como si se aprobara ahora» no existe; lo útil es ver lo que ya se entregó.
- **D2. Ordinal hipotético.** El registro sintético usa como ordinal las aprobaciones existentes de esa compuerta + 1, que es el que tendría la que registraría `gate record` ahora; con el digest vacío es la huella de respaldo (D-09), y la clave de idempotencia coincide con la que emitiría la aprobación real.
- **D3. Actor.** `--actor` o, sin él, la identidad git por defecto (`defaultActor`), sin aviso: no se registra nada.

- **D4. Estado actual de la Task en la vista previa: fuera.** `TransitionTask` (`azuredevops/lifecycle.go`) lee el estado actual, pero en ensayo el `PATCH` se retiene con `ErrDryRun` y el `TransitionResult` no sale: `deliverTaskEvent` (`deliver.go`) solo conserva los `Warnings` de una entrega que termina, y `previewDelivery` (`integrations/preview.go`) solo ve `PreviewPlanned`. Exponerlo exige un canal nuevo en el contrato neutral (una nota en `DryRun`, `PreviewReport` y `PreviewOperation`, su JSON y su texto) más cambiar el texto de `Operation` en el plugin, con pruebas: más de las ~60 líneas que fija el encargo. El criterio de F7.9 (ver el `PATCH` a Tech Review con `test /rev` y el estado destino antes de aprobar) se cumple con `PlannedWrite` tal cual. El estado actual se ve ya en `time propose|record` (T2). Candidato **H-223**: canal de «observaciones» en `DryRun` para que el ensayo diga «Task 77: Active → Tech Review».
- **D5. Un evento de compuerta con `--assume-approved` en `emit` sigue su guarda de rama y de plugin.** El ensayo aplica las mismas validaciones que `emit --dry-run` (cambio, rol del roster, guarda de rama, vínculos); solo se sustituye la lectura de `gates.yaml`.

## Tareas
- [x] **T1 · `emit --dry-run --assume-approved`.** RED: pruebas en `internal/cli` (ensayo contra `adotest` con PATCH a Tech Review sin escribir `gates.yaml` ni outbox; sin `--dry-run` falla; evento no de compuerta falla; `--dry-run` a secas sigue fallando). GREEN: bandera, `buildManualEvent` con registro sintético, salida de texto y JSON (`assumedApproval`), ayuda de `emit` y de `gate record`. Ruta: inline.
- [x] **T2 · Estado de la Task en el texto de `time propose|record`.** RED: la salida de texto lo imprime y el JSON no cambia. GREEN: línea en `printTimeText`. Ruta: inline.
- [x] **T3 · Valoración: estado actual de la Task en la vista previa de `emit --dry-run`.** Decisión: **fuera de esta entrega**, candidato H-223 (ver «Decisiones», D4). No se escribe código.
- [ ] **T4 · Docs, spec viva y cierre.** Manual y ayudas con golden, `## Spec viva` (RF-INT-12, RF-INT-35), `axiom archive integrate --odd ado-vista-previa-tech-review`. Ruta: inline.

## Evidencia
**T1.**
- RED (`go test ./internal/cli -count=1 -run "TestIntegrationsEmitAssumeApproved|TestIntegrationsEmitDryRunStillDoesNotFabricateApprovals"`, con solo el campo JSON añadido para que compilara): fallaron los 7 tests de comportamiento (`TestIntegrationsEmitAssumeApprovedPreviewsTechReviewWithoutApproval`, `…TextSaysItIsAssumed`, `…RequiresDryRun`, `…RejectsNonGateEvents`, `…UsesTheRealApprovalWhenThereIsOne`, `…UsesTheNextApprovalOrdinal`, `…CoversSpecAndDesign`) con `Error: flag provided but not defined: -assume-approved`. `TestIntegrationsEmitDryRunStillDoesNotFabricateApprovals` pasó, como guarda de regresión.
- GREEN: los 8 tests y los subtests pasan; también `TestAssumeApprovedIsDocumentedInTheHelp` (escrito junto con la ayuda, sin RED previo porque el texto de ayuda se redactó en el mismo paso). Regresión: `-run "Emit|ApprovalOrdinal|AssumeApproved|GateRecordADO|GateIntegration|IntegrationsHelp|SDDGateHelp|GateHelp"` en `internal/cli`: ok. `go test ./internal/sizeratchet`: ok (`integrations.go` queda en 778 líneas).
- (T1) Ficheros: `internal/cli/integrations.go` (bandera, error de uso, `buildManualEvent`, ayuda), `integrations_assume.go` (nuevo: `manualGateEvent`, `lastDecisionOf`, `assumeApprovedNotice`), `integrations_events.go` (`gateIntegrationEventAt`), `sdd_gate.go` (ayuda), `integrations_assume_approved_test.go` (nuevo).

**T2.**
- RED (`go test ./internal/cli -count=1 -run "TestTimeProposeTextPrintsTheTaskState|TestTimeRecordTextPrintsTheTaskState|TestTimeJSONKeepsTheStateOnlyInTrackerState|TestTimeTextWithoutTrackerReadHasNoStateLine"`): fallaron `TestTimeProposeTextPrintsTheTaskState` y `TestTimeRecordTextPrintsTheTaskState` (subtests `registro` y `simulación`) por falta de la línea «  Estado de la Task: To Do». `…KeepsTheStateOnlyInTrackerState` y `…WithoutTrackerReadHasNoStateLine` pasaron: son guardas de que el JSON y la salida sin lectura del tracker no cambian.
- GREEN: los cuatro pasan. Regresión `-run "Time|Tracker|Lifecycle"` en `internal/cli`: ok.
- `printTimeText` se mueve de `integrations_time.go` (847 líneas, en la línea base del trinquete) a `integrations_time_text.go`; `integrations_time.go` queda en 805 y `.size-baseline.txt` baja a 805 en el mismo commit.

## Comprobaciones
(se rellena al cerrar)

## Commits con cambios pedidos
(ninguno)
