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
- [x] **T4 · Docs, spec viva y cierre.** Manual (`docs/manual-de-inicio.md`), `## Spec viva` (RF-INT-12, RF-INT-35), `axiom archive integrate --odd ado-vista-previa-tech-review`. No había goldens ni documentación incrustada con la ayuda de `emit` (`git grep "integrations emit"`: solo el manual, `branch.go` y la propia ayuda). Ruta: inline.

## Spec viva

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: `axiom integrations emit` Dispara un Evento del Catálogo (RF-INT-12)

`axiom integrations emit --change <nombre> --event <evento>` (con `--cwd`; `--role <id>` para los eventos de rol) DEBE despachar un evento del catálogo con las reglas de RF-INT-05 a RF-INT-08, como respaldo explícito de los verbos deterministas. DEBE rechazar con error tipado y código distinto de cero: `change.start` (lo dispara C-07-d), un evento fuera del catálogo, un evento de rol sin `--role` o con un rol ausente del kickoff sellado, y un cambio inexistente. `emit` NO DEBE fabricar aprobaciones: los eventos de compuerta (`gate.spec.approved`, `gate.design.approved`, `role.apply.approved`) exigen que la última decisión de esa compuerta en `gates.yaml` sea `approved`, y toman de ese registro el digest, la huella y, si no se da `--actor`, el actor. Solo `emit --dry-run --assume-approved` PUEDE ensayar un evento de compuerta cuya última decisión no es `approved` o que no tiene ninguna: construye un registro sintético `approved` con el digest vigente de los artefactos de la compuerta (el mismo que calcularía `gate record`), el actor de `--actor` o el actor por defecto y, para la huella y la clave de idempotencia, el ordinal hipotético de la próxima aprobación (las aprobaciones de esa compuerta en `gates.yaml` más una), y NO DEBE escribir `gates.yaml`, ni encolar en `.integrations-outbox.yaml`, ni escribir `integrations.yaml`. Si la última decisión ya es `approved`, ensaya con ese registro real y no supone nada. `--assume-approved` sin `--dry-run` DEBE ser un error de uso (código `2`, con la ayuda en la salida estándar) y con un evento que no es de compuerta DEBE ser un error (código `1`); ninguno toca el tracker ni ningún fichero. La salida de texto DEBE decir «Ensayo con aprobación supuesta: la compuerta <compuerta> no está aprobada; no se ha registrado nada.» (o, con la compuerta ya aprobada, que se ensaya con su aprobación real) y la salida JSON DEBE llevar `assumedApproval: true` solo cuando la aprobación es supuesta. `role.apply.approved` y `role.start` exigen `--role` del roster sellado. `emit` termina con código 0 si se entregó todo o si ningún plugin activo escucha el evento (con un mensaje que lo dice), y con código 1 si algo queda pendiente o abandonado; un bloque `integrations` inválido es un error (código 1). La salida JSON es `axiom.integrations-emit/v1` con la clave, las operaciones entregadas, pendientes y abandonadas y un indicador de que no había nada que hacer. `emit --event archive` DEBE exigir que exista la carpeta archivada del cambio y operar sobre ella (RF-INT-20). A diferencia de RF-INT-10, un fallo de entrega en `emit` deja la operación pendiente y el verbo termina con código distinto de cero (la persona lo invoca expresamente).
(Previously: `emit` no tenía ninguna forma de ensayar un evento de compuerta sin una aprobación real en `gates.yaml`, ni siquiera con `--dry-run`)

#### Scenario: Emisión manual con éxito
- **DADO** el doble configurado
- **CUANDO** se ejecuta `axiom integrations emit --change x --event gate.spec.approved`
- **ENTONCES** el doble recibe el evento y el código de salida es 0

#### Scenario: `change.start` rechazado
- **CUANDO** se ejecuta `axiom integrations emit --change x --event change.start`
- **ENTONCES** termina con código distinto de cero y un error tipado que indica que lo emite C-07-d
- **Y** no se crea ningún fichero

#### Scenario: `emit` no fabrica aprobaciones
- **DADO** que la última decisión de `spec` en `gates.yaml` es `rejected`, o que no hay ninguna
- **CUANDO** se ejecuta `emit --change x --event gate.spec.approved`, con o sin `--dry-run` pero sin `--assume-approved`
- **ENTONCES** se rechaza con error tipado y código distinto de cero
- **Y** el doble no recibe nada y no se crea ningún fichero

#### Scenario: `emit` toma digest, huella y actor del ledger
- **DADO** `spec` aprobada en `gates.yaml` con un digest D y actor A
- **CUANDO** se ejecuta `emit --event gate.spec.approved` sin `--actor`
- **ENTONCES** el evento entregado lleva el digest D, su huella y el actor A, y la misma clave que la emisión de `gate record`

#### Scenario: Ningún plugin escucha el evento
- **DADO** un plugin cuyo manifiesto escucha solo `archive`
- **CUANDO** se ejecuta `emit --event gate.spec.approved`
- **ENTONCES** termina con código 0 y un mensaje que indica que no había nada que hacer

#### Scenario: Evento de rol sin rol
- **CUANDO** se ejecuta `axiom integrations emit --change x --event role.start` sin `--role`
- **ENTONCES** termina con código distinto de cero y un error tipado, sin crear ningún fichero

#### Scenario: Rol ausente del kickoff
- **DADO** un kickoff sellado con el rol `backend`
- **CUANDO** se ejecuta `emit --event role.start --role frontend`
- **ENTONCES** se rechaza con error tipado y no se crea ningún fichero

#### Scenario: Fallo de entrega en `emit`
- **DADO** el doble configurado para fallar
- **CUANDO** se ejecuta `emit --event archive`
- **ENTONCES** la operación queda pendiente en la outbox
- **Y** el verbo termina con código distinto de cero

#### Scenario: Ensayo con aprobación supuesta
- **DADO** el rol `fullstack` sellado, su Task vinculada en `Active` y ninguna decisión de `role-apply:fullstack` en `gates.yaml`
- **CUANDO** se ejecuta `emit --change x --event role.apply.approved --role fullstack --dry-run --assume-approved --json`
- **ENTONCES** sale con `0`, `dryRun: true` y `assumedApproval: true`, y el plugin sale en `preview` con `planned` y el `PATCH` a `Tech Review` con la prueba `/rev` en `plannedWrites`
- **Y** la clave es la del digest vigente con el ordinal 1, `gates.yaml` y `.integrations-outbox.yaml` no se escriben y el servidor no recibe ningún `PATCH`
- **Y** la salida de texto empieza por «Ensayo con aprobación supuesta: la compuerta role-apply:fullstack no está aprobada; no se ha registrado nada.»

#### Scenario: Ensayo con la compuerta ya aprobada
- **DADO** `role-apply:fullstack` aprobada en `gates.yaml` y entregada con la clave K
- **CUANDO** se ejecuta `emit --change x --event role.apply.approved --role fullstack --dry-run --assume-approved --json`
- **ENTONCES** la clave es K y la salida no lleva `assumedApproval`
- **Y** la salida de texto dice que la compuerta ya está aprobada y que no se ha supuesto nada

#### Scenario: El ordinal hipotético cuenta las aprobaciones previas
- **DADO** una aprobación y un rechazo posterior de `role-apply:fullstack` en `gates.yaml`
- **CUANDO** se ejecuta `emit --change x --event role.apply.approved --role fullstack --dry-run --assume-approved --json`
- **ENTONCES** la huella usa el ordinal 2 y la salida lleva `assumedApproval: true`

#### Scenario: `--assume-approved` sin `--dry-run`
- **CUANDO** se ejecuta `emit --change x --event role.apply.approved --role fullstack --assume-approved`
- **ENTONCES** sale con `2`, el error nombra `--assume-approved` y `--dry-run` y la salida estándar lleva la ayuda
- **Y** no se toca el tracker ni ningún fichero

#### Scenario: `--assume-approved` con un evento que no es de compuerta
- **CUANDO** se ejecuta `emit --change x --event role.start --role fullstack --dry-run --assume-approved`
- **ENTONCES** sale con `1` y el error dice que `--assume-approved` solo vale para los eventos de compuerta
- **Y** no se toca el tracker

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create`, `axiom integrations time record --hours`, `axiom integrations emit` y `axiom integrations sync` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push`, `time record` y `tasks create` salen con `status: dry_run` cuando no hay ningún rechazo; `summary push`, `time record` y `tasks create` DEBEN salir en su lugar con `status: no_writes` cuando el tracker no necesita ninguna escritura (ninguna escritura prevista), y la salida de texto DEBE decir que no hay nada que escribir; `tasks create` marca además `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. `time record --hours --dry-run` DEBE dar el recordatorio de RF-INT-32 y solo prevé la transición de cierre de `continuous`, nunca horas. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`, tampoco cuando el tracker no necesita ninguna escritura (una Task que ya existe y se encuentra por su marca sale con su resultado, `found_by_mark`, sin vínculo). `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`). `emit --dry-run` DEBE aplicar las mismas validaciones que `emit` (con `--assume-approved`, salvo la aprobación real de la compuerta, RF-INT-12) y entregar el evento a cada plugin activo que lo escucha con las escrituras anotadas en vez de enviadas; NO DEBE tomar el cerrojo, encolar en `.integrations-outbox.yaml`, contar intentos ni fusionar vínculos. Su salida DEBE llevar, por plugin, en `preview`, la clave, el plugin y un resultado (`planned` si anotó escrituras, `no_writes` si habría terminado sin escribir, `failed` con el error saneado, o `plugin_not_configured`), y DEBE salir con `1` si alguna entrega fallaría o no tiene plugin, y con `0` en otro caso. Con `--assume-approved` (RF-INT-12) la salida DEBE llevar además `assumedApproval: true` cuando la aprobación es supuesta. `sync --dry-run` DEBE tratar las mismas carpetas y aplicar la misma guarda que `sync`, y entregar en ensayo a su plugin, en orden de encolado, cada operación que el `sync` real reintentaría; NO DEBE tomar el cerrojo, cambiar `.integrations-outbox.yaml` ni `integrations.yaml` ni contar intentos, y con `--discard` y `--retry-abandoned` solo DEBE decir qué operaciones descartaría y reactivaría. Su salida DEBE llevar, por cambio, el resultado de cada operación en `preview` (los mismos valores que `emit --dry-run`), sus escrituras en `plannedWrites` y las abandonadas que no se reactivarían en `abandoned`, y DEBE salir con `1` si el `sync` real dejaría alguna operación en la cola (una entrega que fallaría o no tiene plugin, una abandonada sin reactivar o una carpeta que la guarda salta) y con `0` en otro caso. Las emisiones automáticas de los verbos (`gate record`, `branch ensure --role`, el archivo) no tienen simulación: `--assume-approved` solo existe en `emit` y `gate record` no ensaya nada.
(Previously: `emit --dry-run` exigía siempre una aprobación real en `gates.yaml`, así que no se podía ensayar un evento de compuerta antes de aprobarla; antes, `tasks create --dry-run` salía con `status: dry_run` aunque no previera ninguna escritura, y `time record --dry-run` preveía el `PATCH` de horas; antes, `summary push --dry-run` y `time record --dry-run` salían con `status: done` cuando el tracker no necesitaba ninguna escritura; antes, `sync` no admitía `--dry-run` y siempre reintentaba de verdad, y `tasks create --dry-run` salía con `status: done`)

#### Scenario: `summary push --dry-run`

- **DADO** un cambio con deltas de spec y su work item vinculado
- **CUANDO** se ejecuta `axiom integrations summary push --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: dry_run` y un `PATCH` previsto sobre el work item con la descripción
- **Y** el servidor no recibe ningún `PATCH` y no se escribe `.tracker-notes.yaml`

#### Scenario: `summary push --dry-run` sin nada que escribir

- **DADO** un cambio cuyo resumen y etiquetas ya están en el work item tras un `summary push`
- **CUANDO** se ejecuta `axiom integrations summary push --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: no_writes`, `dryRun: true` y `plannedWrites` vacío
- **Y** la salida de texto dice que no hay nada que escribir y el servidor no recibe ningún `PATCH`

#### Scenario: `tasks create --dry-run`

- **DADO** un cambio con estimación en `design.md` y sin Task vinculada
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** sale con `0` y `status: dry_run`, y el rol sale `dry_run` con un `POST` previsto de una Task
- **Y** no se crea la Task ni el vínculo

#### Scenario: `tasks create --dry-run` con la Task ya creada

- **DADO** la Task del rol ya creada en el tracker, con su marca, y sin vínculo en `integrations.yaml`
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** el rol sale `found_by_mark` con código `0`
- **Y** `integrations.yaml` no cambia y no se crea otra Task

#### Scenario: `tasks create --dry-run` sin nada que escribir

- **DADO** un cambio cuyas Tasks de rol ya están creadas, vinculadas y con su estimación tras un `tasks create`
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: no_writes`, `dryRun: true` y `plannedWrites` vacío
- **Y** la salida de texto dice que no hay nada que escribir y el servidor no recibe ninguna escritura

#### Scenario: `time record --dry-run`

- **DADO** el rol con su Task vinculada e iniciada en un cambio `checkpointed`
- **CUANDO** se ejecuta `axiom integrations time record --change x --role fullstack --hours 2 --dry-run --json`
- **ENTONCES** sale con `0`, `status: no_writes`, `plannedWrites` vacío y el recordatorio en `reminder`
- **Y** no se escriben horas, imputación ni intención

#### Scenario: `time record --dry-run` en `continuous`

- **DADO** el rol con su Task vinculada e iniciada en un cambio `continuous`, con `task_state_close` igual a `Done` y la Task en `To Do`
- **CUANDO** se ejecuta `axiom integrations time record --change x --role fullstack --hours 2 --dry-run --json`
- **ENTONCES** sale con `status: dry_run` y un solo `PATCH` previsto, el del estado `Done`, sin horas
- **Y** no se registra ninguna imputación

#### Scenario: `emit --dry-run`

- **DADO** un plugin activo que escucha `role.start` y el rol `fullstack` en el roster sellado
- **CUANDO** se ejecuta `axiom integrations emit --change x --event role.start --role fullstack --dry-run --json`
- **ENTONCES** sale con `0`, `dryRun: true`, el plugin en `preview` con `planned` y su escritura en `plannedWrites`
- **Y** el plugin no registra ninguna entrega y no se escriben `.integrations-outbox.yaml` ni `integrations.yaml`

#### Scenario: `emit --dry-run` con una entrega que fallaría

- **DADO** el mismo plugin fallando
- **CUANDO** se ejecuta `axiom integrations emit --change x --event role.start --role fullstack --dry-run --json`
- **ENTONCES** sale con `1` y el plugin en `preview` con `failed` y el error saneado
- **Y** no se encola nada

#### Scenario: `emit --dry-run --assume-approved`

- **DADO** el rol `fullstack` sellado, su Task en `Active` y `role-apply:fullstack` sin ninguna decisión en `gates.yaml`
- **CUANDO** se ejecuta `axiom integrations emit --change x --event role.apply.approved --role fullstack --dry-run --assume-approved --json`
- **ENTONCES** sale con `0`, `dryRun: true` y `assumedApproval: true`, con el `PATCH` previsto a `Tech Review` en `plannedWrites`
- **Y** el plugin no registra ninguna entrega y no se escriben `gates.yaml`, `.integrations-outbox.yaml` ni `integrations.yaml`

#### Scenario: `sync --dry-run`

- **DADO** una operación pendiente de `gate.spec.approved` en la cola del cambio
- **CUANDO** se ejecuta `axiom integrations sync --dry-run --json`
- **ENTONCES** sale con `0`, `dryRun: true`, la operación en `preview` con `planned` y su escritura en `plannedWrites`
- **Y** el plugin no registra ninguna entrega, `.integrations-outbox.yaml` no cambia y no se escribe `integrations.yaml`

#### Scenario: `sync --dry-run` con una entrega que fallaría

- **DADO** la misma operación y el plugin fallando
- **CUANDO** se ejecuta `axiom integrations sync --dry-run`
- **ENTONCES** sale con `1` y explica por stderr que la entrega fallaría, con el error saneado
- **Y** la operación sigue en la cola con los mismos intentos
```

## Evidencia
**T1.**
- RED (`go test ./internal/cli -count=1 -run "TestIntegrationsEmitAssumeApproved|TestIntegrationsEmitDryRunStillDoesNotFabricateApprovals"`, con solo el campo JSON añadido para que compilara): fallaron los 7 tests de comportamiento (`TestIntegrationsEmitAssumeApprovedPreviewsTechReviewWithoutApproval`, `…TextSaysItIsAssumed`, `…RequiresDryRun`, `…RejectsNonGateEvents`, `…UsesTheRealApprovalWhenThereIsOne`, `…UsesTheNextApprovalOrdinal`, `…CoversSpecAndDesign`) con `Error: flag provided but not defined: -assume-approved`. `TestIntegrationsEmitDryRunStillDoesNotFabricateApprovals` pasó, como guarda de regresión.
- GREEN: los 8 tests y los subtests pasan; también `TestAssumeApprovedIsDocumentedInTheHelp` (escrito junto con la ayuda, sin RED previo porque el texto de ayuda se redactó en el mismo paso). Regresión: `-run "Emit|ApprovalOrdinal|AssumeApproved|GateRecordADO|GateIntegration|IntegrationsHelp|SDDGateHelp|GateHelp"` en `internal/cli`: ok. `go test ./internal/sizeratchet`: ok (`integrations.go` queda en 778 líneas).
- (T1) Ficheros: `internal/cli/integrations.go` (bandera, error de uso, `buildManualEvent`, ayuda), `integrations_assume.go` (nuevo: `manualGateEvent`, `lastDecisionOf`, `assumeApprovedNotice`), `integrations_events.go` (`gateIntegrationEventAt`), `sdd_gate.go` (ayuda), `integrations_assume_approved_test.go` (nuevo).

**T2.**
- RED (`go test ./internal/cli -count=1 -run "TestTimeProposeTextPrintsTheTaskState|TestTimeRecordTextPrintsTheTaskState|TestTimeJSONKeepsTheStateOnlyInTrackerState|TestTimeTextWithoutTrackerReadHasNoStateLine"`): fallaron `TestTimeProposeTextPrintsTheTaskState` y `TestTimeRecordTextPrintsTheTaskState` (subtests `registro` y `simulación`) por falta de la línea «  Estado de la Task: To Do». `…KeepsTheStateOnlyInTrackerState` y `…WithoutTrackerReadHasNoStateLine` pasaron: son guardas de que el JSON y la salida sin lectura del tracker no cambian.
- GREEN: los cuatro pasan. Regresión `-run "Time|Tracker|Lifecycle"` en `internal/cli`: ok.
- `printTimeText` se mueve de `integrations_time.go` (847 líneas, en la línea base del trinquete) a `integrations_time_text.go`; `integrations_time.go` queda en 805 y `.size-baseline.txt` baja a 805 en el mismo commit.

**T4.**
- `axiom archive integrate --odd ado-vista-previa-tech-review --check` dio `impact: delta` con `modifies` RF-INT-12 y RF-INT-35 y sin `creates`; la ejecución real escribió solo `openspec/specs/integration-plugins/spec.md` y repetirla da `nothingToIntegrate: true`. No hay identificadores provisionales: no se añade ningún requisito, se modifican dos.
- El ratchet de rechazos (`TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign`) cazó el error nuevo de `--assume-approved` con un evento que no es de compuerta por no nombrar una continuación ejecutable. Se corrigió con `axiom integrations emit --help` en el mensaje y entra en el commit de T1 por `fixup` + autosquash.

## Comprobaciones
- `gofmt -l .`: vacío. `go vet ./internal/cli ./internal/workspace`: sin avisos.
- `go test ./internal/cli -count=1 -run "AssumeApproved|DryRun|Emit"`: ok. `-run "Time|Tracker|Lifecycle"`: ok. `-run "Emit|ApprovalOrdinal|AssumeApproved|GateRecordADO|GateIntegration|IntegrationsHelp|SDDGateHelp|GateHelp"`: ok. `-run "^(TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign|TestRepositorySpecIDsAreUnique)$"`: ok.
- `go test ./internal/integrations -run "^TestImportsDirection$"`, `./internal/workspace -run "Docs|Contract"` y `./internal/sizeratchet`: ok.
- Deadcode ratchet (`bash scripts/deadcode-ratchet.sh` con Git Bash; el `bash` del PATH es el de WSL y no ve `go`): «no new unreachable functions».
- No ejecutado en local por la regla del repositorio: la suite completa, `internal/cli` entero, `cmd/axiom` y los goldens de `internal/components` (la CI de la PR los pasa; `pre-pr-check.sh` ejecuta la lista de guardas transversales).

## Candidatos a hallazgo
- **H-223.** Canal de «observaciones» en `DryRun`/`PreviewOperation` para que `emit --dry-run` diga el estado actual de la Task («Task 77: Active → Tech Review») sin cambiar el texto de `Operation` (D4).
- **H-224.** En Windows, `bash` del `PATH` es el de WSL (`C:\WINDOWS\system32\bash.exe`) y no ve `go`: `bash scripts/deadcode-ratchet.sh`, tal como lo cita `AGENTS.md`, falla con «go: command not found» hasta que se invoca con Git Bash (`C:\Program Files\Git\bin\bash.exe`). Conviene nombrarlo en `AGENTS.md` o que el script lo detecte.

## Commits con cambios pedidos
(ninguno)
