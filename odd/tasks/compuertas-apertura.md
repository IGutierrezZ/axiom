# ODD: `gate record` solo aprueba compuertas abiertas (compuertas-apertura)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/compuertas-apertura.md`. Espejo Engram: `odd/compuertas-apertura/tasks`, proyecto `axiom`.
> Rama: `fix/compuertas-apertura` · worktree `C:\repos\axiom-wt\compuertas-apertura\axiom`.

Tipo: bug

## Objetivo

Que `axiom sdd gate record` aplique el mismo criterio de apertura que `axiom sdd status` (`kickoff.EvaluateGates`), que la compuerta `integration` no dependa de un verify opcional fuera de ISO, y que la falta de `context-impact.md` se vea en la compuerta `design` y no solo al archivar. Hallazgos H-44, H-54, H-46 y H-55 de la prueba de migración (unidad U1 del triaje).

## Problema y porqué

- **H-44.** `RecordGate` acepta `role-apply:<rol>` aunque el rol tenga tareas pendientes; `status` no proyecta la compuerta hasta que el rol no tiene pendientes, y como una aprobación es terminal (D-08) queda latente y se activa sola sobre un `tasks.<rol>.md` distinto del revisado.
- **H-54.** `integration` solo se abre con `verify-report.md`; sin él `record` registra, `status` lo ignora y repite «la compuerta integration no está aprobada». Contradice RF-ARC-10 (`sdd-archive-lifecycle`): fuera de ISO un verify ausente no bloquea el archivado.
- **H-46.** Con todo aprobado y sin verify, `nextRecommended` es `resolve-blockers`, aunque el bloqueo de `integration` solo afecta a `archive`.
- **H-55.** Con contexto mantenido, la falta de `context-impact.md` solo aparece como causa de bloqueo de archivo; ni `gate record --gate design` ni la parada `design` lo señalan.

## Exploración (código de `main` `c6b9b9d69`)

- **H-44 confirmado.** `internal/cli/sdd_gate_core.go:33-209` (`RecordGate`) valida argumentos, roster, digest, cesión y evidencia, pero nunca evalúa si la compuerta está abierta. `internal/kickoff/machine.go:116-119` (`roleApplyGateOpen`) solo abre `role-apply:<rol>` con el rol seguido y 0 pendientes; `machine.go:252-257` (`resolveGateStatus`) devuelve `approved` con el primer registro aprobado, sin mirar el digest (terminal, D-08). Las entradas reales del estado las calcula `internal/sddstatus/governance.go:415-463` (`loadGovernance` + `governanceArtifactInputs`).
- **H-54 confirmado.** `machine.go:85` abre `integration` solo con `in.VerifyFound` (`governance.go:451`, `verify-report.md` con contenido). `archiveDependencyFromGovernance` (`governance.go:565-577`) bloquea el archivado con el mensaje de registrar `integration`, que `record` acepta y `status` ignora.
- **H-46 confirmado.** `internal/sddstatus/status.go:1820-1862` (`resolveNextRecommended`): sin compuerta abierta no aprobada, con `apply` terminado y `archive` estrechado a `blocked` por la gobernanza, cae a `resolve-blockers`. Con `integration` abierta y pendiente la ruta sería `await-gate` (`governanceNextRecommended`, `status.go:1870`). En ISO, `iso.verifyRoute` (`internal/sddstatus/iso.go:337-354`) ya convierte `resolve-blockers` y `await-gate` de `integration` en `verify` mientras falta la matriz.
- **H-55, causa matizada.** `blockArchiveOnDeclarations` (`internal/sddstatus/workspace_declarations.go:135-150`) ya añade «Falta el delta de contexto …» a `notes` en cualquier fase, pero como causa de archivo genérica (`declarationCauses`, `:155-186`); no hay aviso ligado a la parada `design` ni en `gate record --gate design`, que es donde RF-GAT-03 manda señalarlo.
- **¿Dónde más pasa?** Las otras compuertas (`spec`, `design`, `tasks`) siguen el mismo patrón: `record` aprueba con el artefacto ausente (digest vacío) y `status` no la proyecta hasta que existe. El dashboard ya lo evita (`internal/dashboard/service_gates.go:437-447` exige que la puerta sea la proyectada), y `internal/cli/gates_gateway.go` delega en `RecordGate`, así que el arreglo en el núcleo cubre CLI y pasarela. `lastBlockingRoleJustClosed` (`internal/cli/sdd_gate.go:232`) y `handedOffToFor` (`internal/cli/sdd_gate_handoff.go:112`) evalúan con `RolePending` a 0 como sustituto: con la apertura comprobada antes de escribir, esa suposición pasa a ser cierta.
- **Ligar la aprobación terminal al digest.** Cambiaría D-08 (aprobación terminal, RF-GAT-31 lo cita para `pruebas.md` «para no bloquear a `sdd-apply` contra sus propias casillas»): es una decisión de producto, fuera del triaje. Con la apertura comprobada, el camino de H-44 (aprobar antes de terminar) desaparece; queda el caso de editar las tareas tras aprobar, que va a candidatos.
- **Decisión de H-54 (con la exploración).** Fuera de ISO, `integration` se abre con `verify-report.md` o cuando todos los roles `blocking` tienen su `role-apply` aprobado (`kickoff.LastBlockingRoleClosed`); en ISO sigue exigiendo `verify-report.md`. Así el verify sigue siendo opcional (RF-ARC-10, instrucciones del orquestador), `record` y `status` coinciden y H-46 se resuelve solo: la ruta pasa a `await-gate` de `integration`, cuya presentación ya declara el verify conjunto como información (RF-GAT-26).
- **Guarda de tamaños.** `RecordGate` está en la línea base con 177 líneas y `status.go` con 2149 (`.size-baseline.txt`): no pueden crecer. La lógica nueva va en ficheros nuevos.

## Decisiones

- `record` rechaza solo las **aprobaciones** de una compuerta que no está abierta (código `gate_not_open`), en cambios sellados `checkpointed`. Un rechazo temprano no queda latente como aprobación (si al abrirse el digest coincide, la compuerta sale `rejected`, que es lo decidido; si no, vuelve a `pending`), así que se mantiene. Un cambio sin sellar o `continuous` no cambia.
- El criterio sale de `sddstatus` (mismas entradas que `status`): un único cálculo, sin copia en `cli`.
- H-55: aviso informativo, nunca bloqueo nuevo: nota de `status` mientras la parada abierta es `design`, y aviso de `gate record --gate design --decision approved`.

## Spec viva

### Capacidad: sdd-block-review-gates

```openspec
## ADDED Requirements

### Requirement: `gate record` Solo Aprueba una Compuerta Abierta (RF-GAT-35)

En un cambio sellado `checkpointed`, `axiom sdd gate record --decision approved` DEBE aplicar a la compuerta el mismo criterio de apertura que `axiom sdd status`, con las mismas entradas: `spec`, `design` y `tasks` se abren cuando existe su artefacto; `role-apply:<rol>` se abre cuando el fichero de tareas del rol existe y no tiene tareas pendientes; `integration` se abre cuando existe `verify-report.md` o, en un cambio no ISO, cuando todos los roles `blocking` tienen su `role-apply` aprobado. En un cambio ISO, `integration` DEBE seguir exigiendo `verify-report.md`. Si la compuerta no está abierta, `gate record` DEBE rechazar la aprobación con el código `gate_not_open`, sin escribir `gates.yaml`, y el mensaje DEBE decir por qué no está abierta (tareas pendientes del rol con su fichero, artefacto ausente, roles sin aprobar o verify ausente en ISO) y cómo consultarlo con `axiom sdd status`. Un rechazo (`--decision rejected`) y los cambios sin sellar o sellados `continuous` NO cambian.

#### Scenario: Aprobar un rol con tareas pendientes se rechaza

- **DADO** un cambio `checkpointed` con el rol `fullstack` y una tarea sin marcar en `tasks.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate role-apply:fullstack --decision approved`
- **ENTONCES** sale con el código `gate_not_open`, nombra las tareas pendientes y `tasks.md`
- **Y** `gates.yaml` no cambia

#### Scenario: `integration` se abre sin verify fuera de ISO

- **DADO** un cambio `checkpointed` no ISO con el `role-apply` de su único rol `blocking` aprobado y sin `verify-report.md`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** la compuerta `integration` figura como `pending` y la ruta es `await-gate`, no `resolve-blockers`
- **Y** `axiom sdd gate record --gate integration --decision approved` con evidencia la registra y `status` la proyecta `approved`

#### Scenario: `integration` exige el verify en un cambio ISO

- **DADO** un cambio ISO `checkpointed` con todos sus `role-apply` aprobados y sin `verify-report.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate integration --decision approved`
- **ENTONCES** sale con el código `gate_not_open` y el mensaje nombra `verify-report.md`

### Requirement: La Compuerta `design` Avisa de la Falta del Delta de Contexto (RF-GAT-36)

Con `technical_context.maintained` declarado y un almacén de ficheros, mientras la compuerta abierta de un cambio `checkpointed` sea `design` y falte `context-impact.md`, `axiom sdd status` DEBE añadir a `notes` un aviso que nombre la compuerta `design` y la ruta del delta, y `axiom sdd gate record --gate design --decision approved` DEBE registrar la aprobación con un aviso equivalente. El aviso es informativo: NO DEBE cambiar `nextRecommended`, las dependencias ni el resultado de `gate record`.

#### Scenario: La parada `design` sin delta lleva el aviso

- **DADO** un cambio `checkpointed` con contexto mantenido, `design.md` escrito, la compuerta `design` pendiente y sin `context-impact.md`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** `notes` incluye el aviso de la compuerta `design` con la ruta de `context-impact.md`
- **Y** la ruta sigue siendo `await-gate`

#### Scenario: Aprobar `design` sin delta avisa

- **DADO** el mismo cambio
- **CUANDO** se aprueba `design` con `axiom sdd gate record`
- **ENTONCES** la aprobación queda registrada y la salida lleva el aviso del delta ausente
```

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con cada prueba nueva vista en rojo antes del arreglo (requisito del plan coordinado). Ejecutor: `go test ./internal/kickoff ./internal/sddstatus` y `go test ./internal/cli -run '<pruebas de gate record>'`; `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas de producción, sin disparadores de delegación). Previsión: unas 150 líneas de producción y unas 350 de pruebas; una PR.

- [x] **T1 (H-44).** `sddstatus.GateOpeningFor` (`internal/sddstatus/gate_opening.go`) evalúa la apertura con las entradas que `loadGovernance` comparte vía `governanceInputs`; `RecordGate` llama a `requireGateOpen` (`internal/cli/sdd_gate_open.go`) como última lectura antes de escribir y niega con `gate_not_open` la aprobación de una compuerta cerrada (las negativas de cesión, modo de revisión y evidencia conservan su precedencia). Pruebas nuevas: `TestRecordGateRefusesRoleApplyWithPendingTasks` y `TestRunSDDGateRecordRefusesAClosedGate` (`internal/cli/sdd_gate_open_test.go`), con el helper `openGatesForTest` aplicado a las 21 pruebas existentes que aprobaban compuertas sin su artefacto. Documentación en `docs/manual-de-inicio.md`. `RecordGate` baja de 177 a 173 líneas (`.size-baseline.txt`).
- [x] **T2 (H-54, H-46).** `kickoff.Inputs.VerifyRequired` (lo rellena `governanceInputs` con `sealed.IsISO()`) e `integrationGateOpen` (`internal/kickoff/machine.go`): `integration` se abre con `verify-report.md` o, fuera de ISO, con `LastBlockingRoleClosed`. `gate_opening.go` explica la negativa (ISO sin verify, o roles `blocking` sin aprobar). Pruebas nuevas: `TestEvaluateGatesIntegrationOpensWithoutVerifyOnceBlockingRolesClose` (`internal/kickoff/machine_integration_test.go`), `TestResolveOpensIntegrationWithoutVerifyOnceTheRoleIsApproved` (`internal/sddstatus/integration_gate_test.go`) y `TestRecordGateIntegrationWithoutVerify` (`internal/cli/sdd_gate_open_test.go`). Commit de T1: `6f73ec8b4`.
- [x] **T3 (H-55).** `sddstatus.MissingContextDelta` y `designGateContextNote` (`internal/sddstatus/design_context_note.go`): mientras la parada abierta es `design` y falta `context-impact.md` con contexto mantenido, `notes` lo nombra; `gate record --gate design --decision approved` registra con el aviso `context_delta` (`designContextNotice`, `internal/cli/sdd_gate_open.go`). `RecordGate` baja a 171 líneas (`gateActor`). Pruebas nuevas: `TestDesignGateWarnsAboutTheMissingContextDelta` (`internal/sddstatus/design_context_note_test.go`) y `TestRecordGateDesignWarnsAboutTheMissingContextDelta` (`internal/cli/sdd_gate_open_test.go`). Commit de T2: `adfe74170`.
- [x] **T4.** Cierre: rama rebasada sobre `origin/main` (S01, S03, S04 y S05 fusionadas, sin conflictos) con el `fixup!` de T1 absorbido; `axiom archive integrate --odd compuertas-apertura` asigna RF-GAT-35 y RF-GAT-36 en `openspec/specs/sdd-block-review-gates/spec.md`, y el código y las pruebas citan los definitivos. La PR, los checks obligatorios, el merge commit y `done` quedan fuera de este commit.

## Criterios de aceptación

- `gate record` rechaza aprobar `role-apply:<rol>` con tareas pendientes y no escribe `gates.yaml`.
- Sin `verify-report.md`, un cambio no ISO con los roles `blocking` aprobados proyecta `integration` pendiente, la ruta es `await-gate` y aprobarla con evidencia deja `archive` listo.
- En ISO, aprobar `integration` sin verify se rechaza nombrando el verify.
- Con contexto mantenido y sin delta, la parada `design` y su aprobación avisan.
- Las pruebas existentes de los paquetes tocados siguen en verde.

## Verificación en F7

- Repetir en KVP25 el ciclo de US-5693 hasta `integration` y el archivo sin rodeos: aprobar `role-apply` con tareas pendientes debe rechazarse; sin verify, `integration` debe aparecer como parada y archivar tras aprobarla.

## Candidatos a hallazgo

- **Aprobación terminal tras editar el artefacto.** Con la apertura comprobada ya no se puede aprobar antes de tiempo, pero una compuerta aprobada sigue `approved` aunque su artefacto cambie después (D-08, `internal/kickoff/machine.go:252`): desmarcar y volver a marcar una tarea tras aprobar `role-apply` reactiva la aprobación sobre otro `tasks.<rol>.md`, y editar un fichero de tareas ya aprobado no reabre `tasks`. Ligarla al digest es una decisión de producto (RF-GAT-31 lo descarta para `pruebas.md`).
- **Roster sin roles `blocking`.** Con todos los roles `deferred` u `optional`, `LastBlockingRoleClosed` es falso y `integration` solo se abre con `verify-report.md` (`internal/kickoff/machine.go:187`). Caso raro; decidir si debe abrirse cuando todos los roles cierran.
- **Texto de `sdd-archive`.** `internal/assets/skills/sdd-archive/SKILL.md:76` dice que la evidencia de `integration` nunca es «a substitute for or a shortcut past a favorable local `verify-report.md`», que puede leerse como verify obligatorio fuera de ISO; conviene alinearlo con RF-ARC-10.
- **Nota genérica del delta desde la propuesta.** «Falta el delta de contexto» (`internal/sddstatus/workspace_declarations.go:155-186`) aparece en `notes` desde la primera fase con contexto mantenido, antes de que exista `design.md`: ruido que puede ocultar el aviso de la parada `design`.

## Progreso

- 2026-12-08: worktree creado sobre `origin/main` `c6b9b9d69`; exploración hecha; documento creado.
- 2026-12-08: T1. RED: las dos pruebas nuevas fallaban con `error = <nil>` (la aprobación de `role-apply:fullstack` con 2 tareas pendientes se registraba). GREEN tras el arreglo. Al aplicarlo, 23 pruebas existentes aprobaban compuertas sin artefacto (spec, design, tasks, role-apply sin fichero de tareas, integration sin verify): se les abre la compuerta con `openGatesForTest`; la negativa se movió al final de las lecturas para que `gate_artifact_missing` (cesión) y `gate_evidence_refused` sigan saliendo antes. `go test ./internal/cli -run 'Gate|HandOff|CommitReview|RoleApply|Integrations|Lifecycle|LastRole|Tracker|Time|Summary|Gateway|Publish'` → `ok`; `go test ./internal/dashboard ./internal/sddstatus ./internal/kickoff` → `ok`; `go test ./internal/sizeratchet` → `ok` tras bajar la línea base; `go vet` y `gofmt -l` limpios.
- 2026-12-08: T2. RED: `integration` no aparecía con el rol aprobado y sin verify (kickoff), `status` recomendaba `resolve-blockers` sin pregunta de compuerta (H-46) y `gate record integration` con atestación se negaba en un cambio no ISO. GREEN tras el arreglo; el caso ISO se niega con «el cambio ISO exige su informe de verificación». `go test ./internal/kickoff ./internal/sddstatus` → `ok`; `go test ./internal/cli -run 'Gate|HandOff|CommitReview|RoleApply|Integrations|Lifecycle|LastRole|Tracker|Time|Summary|Gateway|Publish|Status|Continue|Archive'` → `ok`; `go test ./internal/dashboard -run 'Gate|Increment|Stop'` → `ok`.
- 2026-12-08: T3. RED: en `status` solo aparecía la causa genérica de archivo («Falta el delta de contexto»), sin aviso de la parada `design`; en `cli`, con la llamada al aviso desactivada, la prueba fallaba con «avisos del delta = []». GREEN tras el arreglo. La ejecución por nombre de las 189 pruebas de `cli` que aprueban compuertas sacó tres fixtures más de T1 (`TestADOCanaryNewVerbsAndEventsNeverLeakThePAT`, `TestActorIdentityMultirepoUsesSpecsRoot`, `TestGovernanceVerbsOperateOnTheSamePlanningHomeFromEveryStart`), corregidas en un `fixup!` de T1 y en verde. `go test ./internal/sddstatus ./internal/sizeratchet` → `ok`; `go test ./cmd/axiom -run Team` → `ok`; `go test ./internal/branch/engine` con las pruebas de `intermediate_test.go` → `ok` (el paquete entero agotó 600 s al correr a la vez que `cli`; no depende del código tocado salvo `kickoff`).
- 2026-12-08: T4. Tras el rebase sobre `origin/main` y la integración: `go test ./internal/sddstatus ./internal/kickoff ./internal/sizeratchet ./internal/components/sdd ./internal/consentenvelope` → `ok`; las 257 pruebas de `internal/cli` de los 26 ficheros que aprueban compuertas, por nombre → `ok` (339 s); `go vet` de los paquetes tocados → limpio.

## Siguiente paso

`scripts/axiom-worktree.ps1 pr compuertas-apertura -Lane odd`, checks obligatorios, merge commit y `done`; después, la verificación en F7.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:GAT:1
    definitive: RF-GAT-35
    capability: sdd-block-review-gates
    requirement: '`gate record` Solo Aprueba una Compuerta Abierta (RF-GAT-35)'
  - provisional: prov:GAT:2
    definitive: RF-GAT-36
    capability: sdd-block-review-gates
    requirement: La Compuerta `design` Avisa de la Falta del Delta de Contexto (RF-GAT-36)
```
