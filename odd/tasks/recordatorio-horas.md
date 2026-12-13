# ODD: `time record` recuerda imputar en vez de escribir horas, y los dry-run sin escrituras lo dicen (S53)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/recordatorio-horas.md`, en la rama `inc/recordatorio-horas` (worktree `C:\repos\axiom-wt\recordatorio-horas\axiom`, creado desde `origin/main` `791010a3b` el 2026-12-13).
> Espejo de recuperación en Engram: topic `odd/recordatorio-horas/tasks`, proyecto `axiom`.
> Sesión hija S53 de la ronda 5 de correcciones tras la prueba de migración. Hallazgos: H-198 (mejorar, P2) y H-184 (corregir, P3).

## Objetivo

Que `axiom integrations time record` deje de escribir horas en la Task del rol y, en su lugar, registre la imputación en local y dé el recordatorio «Imputa <h> h en la Task <id>: <URL>» para que la persona impute en Azure DevOps; y que `tasks create --dry-run` y `archive close --dry-run` salgan con `no_writes` cuando no prevén ninguna escritura.

## Problema y porqué

- `time record` envía `CompletedWork` y `RemainingWork` en un `PATCH`. Un proceso que exige `Remaining Work` vacío en una Task cerrada lo rechaza (`TF401320 … InvalidNotEmpty`) y la continuación repite la misma orden (H-198). Además, cada equipo imputa a su manera (`Remaining Work`, extensiones como Time Log): Axiom no debe elegir por él.
- Decisión del usuario (2026-12-13, `TRIAJE.md` › «Decisiones del usuario (ronda 5)»): Axiom deja de escribir horas, siempre; da las horas estimadas (las de `time propose`) y el enlace a la Task; la transición de cierre del rol se mantiene y una Task cerrada no se reabre; el recordatorio sale en la parada `role-apply` y, en `continuous`, en el resumen final; se reescriben RF-ADO-22, RF-INT-32, las instrucciones del orquestador y la skill `sdd-apply`.
- `tasks create --dry-run` y `archive close --dry-run` salen siempre con `dry_run`, aunque no prevean ninguna escritura; H-156 (#518) ya lo distinguió con `no_writes` en `summary push` y `time record` (H-184).

## Alcance autorizado

- `internal/cli/integrations_time.go`, `integrations_time_help.go`, `integrations_tasks.go`, `integrations_archive.go`, `integrations_dryrun.go` y sus pruebas.
- `internal/integrations` (puerto `TaskTracker`, `pending.go`), `internal/integrations/azuredevops` (`RecordHours`) e `internal/integrations/integrationstest` (doble), con sus pruebas.
- Doctrina: `internal/assets/skills/_shared/sdd-orchestrator-sections.md` («Tracker writes»), `internal/assets/skills/sdd-apply/SKILL.md` (paso 4c), `internal/components/sdd/tracker_doctrine_test.go` y los `testdata/golden/*` que la copian.
- Spec viva: RF-ADO-22 (`azure-devops-adapter`), RF-INT-32, RF-INT-35 y RF-INT-37 (`integration-plugins`) y el requisito de la doctrina de tracker de `sdd-orchestrator-assets`.
- `docs/manual-de-inicio.md` (imputación de horas y simulación).
- Este documento.
- **No toca:** `internal/dashboard`, `internal/sddstatus`, `internal/branch`.

## Restricciones

- Sin `go test`, `go build`, `go run` ni `go install` en local (regla del usuario del 2026-12-10, por el EDR). Valen `gofmt -l`, `go vet` y `bash scripts/deadcode-ratchet.sh`. RED y GREEN se ven en la CI de la PR; los golden se actualizan a mano.
- Solo el simulador `adotest`; nunca Azure DevOps real. Fixtures sintéticos.
- `internal/cli/integrations_time.go` está en su tope de `.size-baseline.txt` (874 líneas): no puede crecer; si encoge, se baja la línea base.
- Un commit por tarea, Conventional Commits, sin atribución de IA. Ningún identificador heredado nuevo (`TestRepositoryLegacyIDResidues`).

## Modo de trabajo

- TDD: activado en espíritu, con RED y GREEN observados en la CI (fuente: reglas comunes de la ronda; ejecutor: `go test` en la CI de la PR). Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: todas en línea (sin disparador de delegación: cada tarea es una unidad comprensible y no hay paralelismo útil, porque T2 y T3 comparten el contrato de la salida).
- Entrega: `single-pr`. Previsión ~700 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `791010a3b` (posterior a `704ad3453`).

- **H-198 sigue.** `recordHours` (`internal/cli/integrations_time.go:698-766`) escribe la intención en `.time-pending.yaml`, llama a `RecordHours` del puerto y solo registra la imputación tras un `PATCH` con éxito; `RecordHours` del adaptador (`internal/integrations/azuredevops/tasks.go:582-619`) envía `CompletedWork = C + h` y `RemainingWork = max(0, R − h)`. Un 4xx sale `tracker_rejected` con la continuación `time record --hours <h>` (`internal/cli/integrations_lifecycle.go:384`, vía `writeFailed`, `integrations_time.go:777-807`), que repite el fallo. `closeAfter` (`:671-679`) aplica la transición de cierre en `continuous` con `AdvanceUnlessClosed`; `closeOnly` (`:682-695`) la aplica sin horas.
  - El enlace del recordatorio es el `url` del vínculo de la Task en `integrations.yaml`, que el adaptador forma con `workItemURL` (`…/<org>/<proyecto>/_workitems/edit/<id>`, `internal/integrations/azuredevops/workitem_port.go:145-148`).
  - ¿Dónde más se escriben horas? `SetEstimate` de `tasks create` fija `OriginalEstimate` y `RemainingWork` al crear la Task (RF-ADO-21): es la estimación, no la imputación, y la decisión no lo cubre. Ningún otro verbo ni evento llama a `RecordHours` (único llamante: `integrations_time.go:749`).
  - El diario `.time-pending.yaml` solo existe para que un `PATCH` aplicado sin registro local no se pierda ni se duplique. Sin escritura de horas, `time record` no necesita escribir intenciones; las que dejó una versión anterior pueden seguir en disco y su reconciliación (`reconcile`, `resolvePending`, `:565-641`) solo lee la Task y registra en local: se conserva tal cual, con `--resolve-pending`, para no perder ni duplicar una imputación ya hecha por esa versión.
  - Nombre del verbo: se conserva `time record`, que sigue registrando la imputación (`role.close/<rol>/<n>` en `integrations.yaml`, de la que cuenta el reloj de `time propose`); no hay ruptura de compatibilidad.
  - Doctrina: «Tracker writes» (`internal/assets/skills/_shared/sdd-orchestrator-sections.md:70`), copiada en 11 golden de `testdata/golden/`, y el paso 4c de `sdd-apply` (`internal/assets/skills/sdd-apply/SKILL.md:188-196`); `tracker_doctrine_test.go:44-78` fija sus frases. El requisito de la doctrina en `openspec/specs/sdd-orchestrator-assets/spec.md:824` también nombra `time record`.
  - Decisión del triaje válida.
- **H-184 sigue.** `tasks create` fija `dry_run` con `o.DryRun` sin mirar las escrituras previstas (`internal/cli/integrations_tasks.go:151-153`) y `archive close` igual (`internal/cli/integrations_archive.go:242-243`); `dryRunOutput` (`internal/cli/integrations_dryrun.go:29-35`) ya hace la conversión a `no_writes` para `summary push` y `time record`. Las salidas a código `0` comparan a mano con `dry_run` (`integrations_tasks.go:251`, `integrations_archive.go:276-278`); `trackerStatusOK` ya admite `no_writes`.
  - ¿Dónde más? `emit --dry-run` y `sync --dry-run` dan `no_writes` por plugin en `preview` (RF-INT-35); no hay más verbos con `--dry-run` en `internal/cli/integrations_*`.
  - Decisión del triaje válida.

## Tareas

- [x] **T1 · H-184.** `tasks create --dry-run` y `archive close --dry-run` salen con `status: no_writes` (código `0`) cuando no prevén ninguna escritura; con escrituras previstas siguen en `dry_run`. Pruebas de CLI con el simulador; delta de RF-INT-35 y RF-INT-37; manual y ayudas. Evidencia: commit `b384deace`; `TestIntegrationsTasksCreateDryRunWithoutWritesSaysNoWrites`, `TestIntegrationsArchiveCloseDryRunWithoutWritesSaysNoWrites` (y `TestIntegrationsTasksCreateDryRunFindsTheTaskByMarkWithoutLinking` ajustada); RED y GREEN, en la CI.
- [x] **T2 · H-198 (verbo).** `time record --hours` no escribe horas: valida la Task, registra la imputación en `integrations.yaml`, devuelve `reminder` (horas, Task, URL y el texto «Imputa <h> h en la Task <id>: <URL>») y, en `continuous`, aplica la transición de cierre con `AdvanceUnlessClosed`. No escribe intenciones; las heredadas se siguen reconciliando. Se retira `RecordHours` del puerto, del adaptador y del doble. Pruebas de CLI y del adaptador; delta de RF-ADO-22, RF-INT-32 y RF-INT-35; ayuda y manual. Evidencia: commit `3934d4cee`; `TestIntegrationsTimeRecordRegistersTheEntryAndRemindsWithoutWritingHours`, `TestIntegrationsTimeRecordOnAClosedTaskRemindsWithoutWriting` (reproduce F7.4: Task `Closed` y un proceso que rechaza cualquier `PATCH`), `TestIntegrationsTimeRecordLocalFailureWritesNothing`, `TestIntegrationsTimeRecordLegacyIntentAlreadyAppliedIsRecovered`, `TestIntegrationsTimeRecordDryRunRemindsWithoutWritingOrRegistering`, `TestIntegrationsTimeRecordDryRunPlansOnlyTheCloseTransition`; las pruebas de `patchHours` del adaptador pasan a la sustitución de la estimación (`TestHoursPatch*`); RED y GREEN, en la CI. `integrations_time.go` baja de 874 a 847 líneas (línea base ajustada).
- [x] **T3 · H-198 (doctrina).** «Tracker writes» del orquestador y el paso 4c de `sdd-apply`: `time record` ya no imputa en el tracker; su recordatorio se presenta tal cual en la parada `role-apply` (`checkpointed`) y en el resumen final (`continuous`). Golden, prueba de la doctrina y delta del requisito de `sdd-orchestrator-assets`. Evidencia: commits `74ffb3a8f` (doctrina, `sdd-apply`, 11 golden y `tracker_doctrine_test.go`) y `295463c07` (corrige el golden de OpenCode, cuyo JSON escapa `<` y `>`: la CI de la PR falló en `TestGoldenSDD_OpenCode_Multi`); delta de RF-ORQ-32.
- [x] **T4 · Cierre.** `axiom archive integrate --odd recordatorio-horas`, `gofmt -l`, `go vet`, `deadcode-ratchet` y revisión manual de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Evidencia: commit `docs(odd): cierra recordatorio-horas`; la integración compone RF-INT-32, RF-INT-35 y RF-INT-37 (`integration-plugins`), RF-ADO-22 (`azure-devops-adapter`) y RF-ORQ-32 (`sdd-orchestrator-assets`); `gofmt -l` y `go vet` limpios, `deadcode-ratchet` sin funciones nuevas inalcanzables; `integrations_time.go` baja a 847 líneas con la línea base ajustada y ninguna función llega a 150; ningún identificador heredado nuevo frente a la base.

## Spec viva

RF-INT-35 y RF-INT-37 dan `status: no_writes` a `tasks create --dry-run` y `archive close --dry-run` cuando no prevén ninguna escritura (H-184). RF-INT-32 y RF-ADO-22 dejan de imputar horas en la Task: `time record` registra y recuerda imputar (H-198); RF-INT-35 recoge su dry-run, y RF-ORQ-32 manda presentar el recordatorio en vez de reintentar un `rev_conflict` que ya no existe.

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create`, `axiom integrations time record --hours`, `axiom integrations emit` y `axiom integrations sync` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push`, `time record` y `tasks create` salen con `status: dry_run` cuando no hay ningún rechazo; `summary push`, `time record` y `tasks create` DEBEN salir en su lugar con `status: no_writes` cuando el tracker no necesita ninguna escritura (ninguna escritura prevista), y la salida de texto DEBE decir que no hay nada que escribir; `tasks create` marca además `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. `time record --hours --dry-run` DEBE dar el recordatorio de RF-INT-32 y solo prevé la transición de cierre de `continuous`, nunca horas. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`, tampoco cuando el tracker no necesita ninguna escritura (una Task que ya existe y se encuentra por su marca sale con su resultado, `found_by_mark`, sin vínculo). `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`). `emit --dry-run` DEBE aplicar las mismas validaciones que `emit` y entregar el evento a cada plugin activo que lo escucha con las escrituras anotadas en vez de enviadas; NO DEBE tomar el cerrojo, encolar en `.integrations-outbox.yaml`, contar intentos ni fusionar vínculos. Su salida DEBE llevar, por plugin, en `preview`, la clave, el plugin y un resultado (`planned` si anotó escrituras, `no_writes` si habría terminado sin escribir, `failed` con el error saneado, o `plugin_not_configured`), y DEBE salir con `1` si alguna entrega fallaría o no tiene plugin, y con `0` en otro caso. `sync --dry-run` DEBE tratar las mismas carpetas y aplicar la misma guarda que `sync`, y entregar en ensayo a su plugin, en orden de encolado, cada operación que el `sync` real reintentaría; NO DEBE tomar el cerrojo, cambiar `.integrations-outbox.yaml` ni `integrations.yaml` ni contar intentos, y con `--discard` y `--retry-abandoned` solo DEBE decir qué operaciones descartaría y reactivaría. Su salida DEBE llevar, por cambio, el resultado de cada operación en `preview` (los mismos valores que `emit --dry-run`), sus escrituras en `plannedWrites` y las abandonadas que no se reactivarían en `abandoned`, y DEBE salir con `1` si el `sync` real dejaría alguna operación en la cola (una entrega que fallaría o no tiene plugin, una abandonada sin reactivar o una carpeta que la guarda salta) y con `0` en otro caso. Las emisiones automáticas de los verbos (`gate record`, `branch ensure --role`, el archivo) no tienen simulación.
(Previously: `tasks create --dry-run` salía con `status: dry_run` aunque no previera ninguna escritura, y `time record --dry-run` preveía el `PATCH` de horas; antes, `summary push --dry-run` y `time record --dry-run` salían con `status: done` cuando el tracker no necesitaba ninguna escritura; antes, `sync` no admitía `--dry-run` y siempre reintentaba de verdad, y `tasks create --dry-run` salía con `status: done`)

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

### Requirement: Verbo `axiom integrations time record` (RF-INT-32)

`axiom integrations time record --change <cambio> --role <rol> (--hours <horas> | --resolve-pending applied|discarded | --close-only)` NO DEBE escribir horas en la Task del rol: no envía `CompletedWork` ni `RemainingWork`, en ningún caso. Con `--hours` DEBE validar la Task vinculada del rol (RF-ADO-21), registrar en `integrations.yaml` una imputación con `actor` (la identidad git de la persona, la de `change-actor-identity`), `minutes` (las horas por 60 redondeadas al minuto), `date` (la fecha de la imputación), `role`, `item_id` y un `source` único por cierre con la forma `role.close/<rol>/<n>`, con `<n>` correlativo desde 1 entre las imputaciones del rol, y DEBE dar el recordatorio de imputarlas en el tracker: en la salida de texto, la línea «Imputa <h> h en la Task <id>: <URL>», y en `--json`, el campo `reminder` con `hours`, `task_id`, `url` (la del vínculo de la Task) y `text`. Así la persona imputa como acostumbre su equipo (con `Remaining Work` o con una extensión de imputación). Las horas son las de la propuesta de `time propose`: en `checkpointed` la persona la corrige antes de confirmarla y en `continuous` se registra sin preguntar. Las horas DEBEN ser un número positivo; cero, negativo o no numérico es un error de uso sin ninguna petición. Si el registro local falla, DEBE terminar con código distinto de cero y `write_failed`, sin tocar el tracker, y la resolución repite el verbo con las mismas `--hours`. En `checkpointed`, `time record` NO DEBE tocar el estado de la Task (lo aplica el evento `role.apply.approved`); en `continuous` DEBE, tras el registro, pasar la Task al estado `task_state_close` con la regla `AdvanceUnlessClosed` del adaptador, que no reabre una Task cerrada (RF-ADO-29), y un fallo de esa transición NO DEBE deshacer el registro y se informa como aviso tipado. En `continuous`, la misma transición de cierre DEBE aplicarse también:
- tras registrar una imputación recuperada (`time_record_recovered`);
- tras `--resolve-pending applied`;
- con `--close-only`, que pasa la Task a `task_state_close` sin registrar horas, para un cierre sin horas que imputar.

`--close-only` es incompatible con `--hours` y con `--resolve-pending`, y en `checkpointed` es un error de uso. Un rol rechazado y aprobado de nuevo PUEDE registrar otra vez: cada cierre usa su propio `source`.

`time record` NO DEBE escribir intenciones en el diario local `.time-pending.yaml`. Ese diario lo escribían, antes de su `PATCH` de horas, las versiones que imputaban en el tracker, para no perder ni duplicar una imputación cuyo `PATCH` se aplicó pero cuyo registro local falló. Es estado local que nunca se publica ni se versiona. Cada intención lleva el rol, el `item_id`, las horas, los minutos, el actor, la fecha, el `source`, la revisión leída y los valores esperados de `CompletedWork` y `RemainingWork`.

`time propose` es de solo lectura también con una intención pendiente: no la reconcilia ni la borra, y avisa `time_pending` con la resolución `axiom integrations time record --change <cambio> --role <rol>`. Al empezar `time record` de un rol con una intención pendiente, el verbo DEBE releer la Task de la intención (su `item_id`, aunque el vínculo del rol haya cambiado) y reconciliarla antes de nada:

- Con la revisión igual a la leída, la intención se borra y el verbo sigue.
- Con una revisión posterior y los dos valores iguales a los esperados, registra la imputación de la intención, la borra y avisa `time_record_recovered`, sin recordatorio, porque esas horas ya están en el tracker. En esa ejecución, `time record` NO DEBE registrar sus `--hours`.
- En cualquier otro caso, DEBE rechazar con `time_pending_ambiguous`, mostrando los valores releídos y sin escribir nada. Su resolución nombra `axiom integrations time record --change <cambio> --role <rol> --resolve-pending applied|discarded`.

`--resolve-pending applied` registra la imputación de la intención sin tocar el tracker y la borra; `--resolve-pending discarded` la borra sin registrar nada. `--resolve-pending` es incompatible con `--hours` (error de uso) y, sin intención pendiente del rol, es un error de uso.
(Previously: `time record` imputaba las horas en la Task con `test /rev`, sumándolas a `CompletedWork` y restándolas de `RemainingWork`, escribía antes una intención en `.time-pending.yaml` y solo registraba la imputación tras una escritura con éxito; un proceso que exige `RemainingWork` vacío en una Task cerrada lo rechazaba con `tracker_rejected`)

#### Scenario: Registro y recordatorio sin escribir horas
- **DADO** una Task 205 en la revisión 4 con `CompletedWork` 3 y `RemainingWork` 5 y la persona `Ana <ana@x.test>` como actor git
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 2`
- **ENTONCES** el doble no recibe ningún `PATCH` y la Task sigue en la revisión 4 con `CompletedWork` 3 y `RemainingWork` 5
- **Y** `integrations.yaml` contiene una imputación con actor `Ana <ana@x.test>`, 120 minutos, la fecha de hoy, `role: fullstack`, el `item_id` de la Task y `source: role.close/fullstack/1`
- **Y** la salida da el recordatorio «Imputa 2 h en la Task 205: <URL de la Task>» y no se escribe `.time-pending.yaml`

#### Scenario: Task cerrada
- **DADO** un cambio `continuous` cuya Task del rol está en `Closed` y un proceso que rechaza cualquier escritura en ella
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 0.5`
- **ENTONCES** sale con `0`, registra la imputación y da el recordatorio
- **Y** el doble no recibe ningún `PATCH` y la Task sigue en `Closed`

#### Scenario: Segundo cierre del mismo rol
- **DADO** una imputación `role.close/fullstack/1` ya registrada y el rol rechazado y aprobado de nuevo
- **CUANDO** se ejecuta otro `time record` del rol
- **ENTONCES** se registra una imputación con `source: role.close/fullstack/2` y no choca con la anterior

#### Scenario: Horas inválidas
- **DADO** `--hours 0`, `--hours -1` o `--hours mucho`
- **CUANDO** se ejecuta `time record`
- **ENTONCES** termina con error de uso, sin ninguna petición y sin tocar `integrations.yaml`

#### Scenario: Registro local fallido
- **DADO** un `integrations.yaml` que no se puede escribir
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 2`
- **ENTONCES** termina con código distinto de cero y `write_failed`, con la resolución `axiom integrations time record --change x --role fullstack --hours 2`
- **Y** el doble no recibe ningún `PATCH` y no se escribe `.time-pending.yaml`

#### Scenario: `checkpointed` no toca el estado
- **DADO** un cambio sellado `checkpointed` con la compuerta `role-apply:fullstack` aprobada
- **CUANDO** se ejecuta `time record`
- **ENTONCES** el doble no recibe ningún cambio de estado de la Task

#### Scenario: `continuous` aplica el estado de cierre
- **DADO** un cambio sellado `continuous` y `task_state_close` igual a `Tech Review`
- **CUANDO** se ejecuta `time record` con éxito
- **ENTONCES** la Task queda en `Tech Review`

#### Scenario: Fallo de la transición en `continuous`
- **DADO** un cambio `continuous` y un estado de cierre inexistente en el proceso
- **CUANDO** se ejecuta `time record`
- **ENTONCES** la imputación queda registrada
- **Y** la salida incluye un aviso tipado con los estados válidos y el código de salida es 0

#### Scenario: Intención heredada ya aplicada
- **DADO** una intención pendiente de una versión anterior: 2 h sobre la Task leída en la revisión 4, con `CompletedWork` 3 y `RemainingWork` 5, que esperaba 5 y 3
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 2` y la Task está en la revisión 5 con `CompletedWork` 5 y `RemainingWork` 3
- **ENTONCES** se registra la imputación de la intención con su `source` y se avisa `time_record_recovered`, sin recordatorio
- **Y** el doble no recibe ningún `PATCH` de horas y `.time-pending.yaml` ya no tiene la intención del rol

#### Scenario: Intención no aplicada
- **DADO** una intención pendiente con la revisión leída 4 y la Task todavía en la revisión 4
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 2`
- **ENTONCES** la intención se borra y las horas se registran por el flujo normal, con su recordatorio y sin escribirlas en la Task

#### Scenario: Intención ambigua
- **DADO** una intención pendiente con la revisión leída 4 y valores esperados `CompletedWork` 5 y `RemainingWork` 3, y la Task en la revisión 6 con `CompletedWork` 7
- **CUANDO** se ejecuta `time record` del rol
- **ENTONCES** se rechaza con `time_pending_ambiguous`, con los valores releídos y la resolución `axiom integrations time record --change x --role fullstack --resolve-pending applied|discarded`
- **Y** no se escribe nada ni en el tracker ni en `integrations.yaml`

#### Scenario: Resolver la intención a mano
- **DADO** una intención pendiente ambigua del rol `fullstack`
- **CUANDO** se ejecuta `time record --change x --role fullstack --resolve-pending applied`
- **ENTONCES** se registra la imputación de la intención sin ninguna petición al tracker y la intención se borra
- **Y** con `--resolve-pending discarded` la intención se borra sin registrar ninguna imputación

#### Scenario: La intención es estado local
- **DADO** un `.time-pending.yaml` en la carpeta del cambio
- **CUANDO** se publican los documentos del cambio con `axiom sdd publish`
- **ENTONCES** el fichero no se confirma ni se publica

#### Scenario: `time propose` no reconcilia
- **DADO** una intención pendiente del rol `fullstack`
- **CUANDO** se ejecuta `time propose --change x --role fullstack`
- **ENTONCES** la salida incluye el aviso `time_pending` con la resolución `axiom integrations time record --change x --role fullstack`
- **Y** `.time-pending.yaml` e `integrations.yaml` no cambian

#### Scenario: La reconciliación usa la Task de la intención
- **DADO** una intención pendiente sobre el `item_id` 205 y el vínculo del rol ya sustituido por la Task 206
- **CUANDO** se ejecuta `time record --change x --role fullstack --hours 2`
- **ENTONCES** la reconciliación relee la Task 205, no la 206
- **Y** el recordatorio de las horas nuevas nombra la Task 206

#### Scenario: Cierre sin horas en `continuous`
- **DADO** un cambio `continuous` y `task_state_close` igual a `Tech Review`
- **CUANDO** se ejecuta `time record --change x --role fullstack --close-only`
- **ENTONCES** la Task queda en `Tech Review` y no se registra ninguna imputación
- **Y** en un cambio `checkpointed` la misma invocación es un error de uso sin ninguna petición

### Requirement: Verbo `axiom integrations archive close` (RF-INT-37)

`axiom integrations archive close --change <cambio> [--cwd <ruta>] [--dry-run] [--json]` DEBE llevar el work item de origen al estado `work_item_state_archive` y cada Task de rol vinculada en `integrations.yaml` al estado `task_state_archive` (por defecto `Closed`), con el puerto `TransitionItem` (RF-ADO-29). Solo DEBE actuar sobre la carpeta archivada del cambio: si solo existe la ordinaria, DEBE rechazar con `change_not_archived`. DEBE aplicar las precondiciones comunes de los verbos de tracker (RF-INT-33) salvo las de compuerta y estilo: sin plugin activo con el puerto de Tasks responde `not_applicable` con código `0` sin red, el carril ODD se rechaza con `odd_lane_not_supported` y sin vínculo del work item se rechaza con `work_item_not_linked`. Sin `work_item_state_archive` el work item no cambia y su resultado es `skipped`. Un cambio sin Tasks vinculadas trata solo el work item. Cada elemento de la salida DEBE llevar su tipo (`work_item` o `task`), su rol si es una Task, su identificador, el estado destino y un resultado: `changed`, `unchanged` (ya estaba en el destino), `kept` (cerrado, no se reabre), `planned` (con `--dry-run`) o `skipped`. Con `--dry-run` DEBE hacer las mismas lecturas, NO DEBE enviar ninguna escritura y DEBE listar las escrituras previstas en `plannedWrites` con `status: dry_run` y código `0`; si no prevé ninguna escritura (todos los elementos `unchanged`, `kept` o `skipped`), DEBE salir con `status: no_writes`, código `0`, y la salida de texto DEBE decir que no hay nada que escribir. Sin `--dry-run` DEBE escribir solo los elementos que no están ya en el destino. Un error de un elemento DEBE detener el verbo con un rechazo tipado y código `1` (un estado inexistente es `state_unknown` y lista los estados válidos), conservando en la salida el resultado de los elementos ya tratados. El verbo NO DEBE escribir ningún fichero local. La salida JSON DEBE ser `axiom.integrations-archive/v1`, sin secretos (RF-INT-34).
(Previously: `archive close --dry-run` salía siempre con `status: dry_run`, también sin ninguna escritura prevista)

#### Scenario: Vista previa sin escrituras
- **DADO** un cambio archivado con el WI 100 en `Active`, `work_item_state_archive: Resolved` y la Task 200 del rol `fullstack` en `Tech Review`
- **CUANDO** se ejecuta `axiom integrations archive close --change x --dry-run --json`
- **ENTONCES** el WI 100 (destino `Resolved`) y la Task 200 (destino `Closed`) salen como `planned`, `plannedWrites` lista los dos PATCH y el servidor no recibe ninguna escritura
- **Y** el código de salida es `0` con `status: dry_run`

#### Scenario: Vista previa sin nada que cambiar
- **DADO** el WI 100 ya en `Resolved` y la Task 200 ya en `Closed`
- **CUANDO** se ejecuta `axiom integrations archive close --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: no_writes`, `dryRun: true` y `plannedWrites` vacío
- **Y** la salida de texto dice que no hay nada que escribir y el servidor no recibe ninguna escritura

#### Scenario: Aprobado
- **DADO** el mismo cambio archivado
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** el WI 100 queda en `Resolved` y la Task 200 en `Closed`, los dos con resultado `changed`

#### Scenario: Ya en el estado destino
- **DADO** el WI 100 ya en `Resolved` y la Task 200 ya en `Closed`
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** los dos salen como `unchanged` y el servidor no recibe ninguna escritura

#### Scenario: Sin Tasks
- **DADO** un cambio archivado con el WI 100 en `Active` y sin ninguna Task vinculada
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** solo el WI 100 cambia a `Resolved` y la salida no lista ninguna Task

#### Scenario: Estado inexistente
- **DADO** `task_state_archive: Cerrada` en un proceso sin ese estado para el tipo `Task`
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** el verbo termina con código `1` y el rechazo `state_unknown` lista los estados válidos

#### Scenario: Sin plugin activo
- **DADO** un workspace sin plugin de work items activo
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** responde `not_applicable` con código `0` sin ninguna petición

#### Scenario: Cambio sin archivar
- **DADO** un cambio que solo tiene la carpeta ordinaria
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** se rechaza con `change_not_archived` y no hay ninguna petición
```

### Capacidad: azure-devops-adapter

```openspec
## MODIFIED Requirements

### Requirement: Lectura y Escritura de Horas con `test /rev` (RF-ADO-22)

El adaptador DEBE leer `OriginalEstimate`, `RemainingWork` y `CompletedWork` de una Task; un campo ausente en la Task se lee como cero. El adaptador NO DEBE imputar horas: su puerto de Tasks no ofrece ninguna operación que sume a `CompletedWork` o reste de `RemainingWork`, y la imputación la hace la persona en Azure DevOps a partir del recordatorio de `time record` (RF-INT-32). Las únicas escrituras de horas son las de la estimación de la Task: al crearla (RF-ADO-20) y al sustituirla, que fija `OriginalEstimate` y `RemainingWork` en el máximo entre cero y la estimación menos `CompletedWork`. La sustitución DEBE hacerse con `PATCH` bajo RF-ADO-07 (primera operación `test /rev`), y un rechazo de `test /rev` DEBE devolverse como `ErrRevConflict` junto con los valores releídos del servidor, sin reaplicar ni reintentar. Si el proceso no tiene alguno de los campos, DEBE devolver un error tipado que lo nombra, sin escritura parcial.
(Previously: el adaptador también imputaba `h` horas en una sola modificación con `test /rev` que fijaba `CompletedWork` en el valor leído más `h` y `RemainingWork` en el máximo entre cero y el valor leído menos `h`)

#### Scenario: Lectura con un campo ausente
- **DADO** una Task con `OriginalEstimate` 4 y sin `CompletedWork` en su lectura
- **CUANDO** el adaptador la lee
- **ENTONCES** `CompletedWork` se lee como 0

#### Scenario: Sustitución de la estimación con `rev` vigente
- **DADO** una Task en la revisión 4 con `OriginalEstimate` 4, `RemainingWork` 1 y `CompletedWork` 3
- **CUANDO** el adaptador sustituye la estimación por 10 con `rev` 4
- **ENTONCES** el `PATCH` empieza por `test /rev` con valor 4 y deja `OriginalEstimate` en 10 y `RemainingWork` en 7

#### Scenario: Horas cambiadas a mano en Azure DevOps entre la lectura y la escritura
- **DADO** una Task leída en la revisión 4 y que el servidor ya tiene en la revisión 5 por un cambio manual
- **CUANDO** el adaptador sustituye la estimación con `rev` 4
- **ENTONCES** devuelve `ErrRevConflict` con los valores releídos
- **Y** el servidor no registra ninguna modificación y el adaptador no reintenta ni reaplica

#### Scenario: Ninguna imputación
- **DADO** cualquier verbo de tracker o evento del ciclo de vida que llega al adaptador
- **CUANDO** el adaptador escribe en una Task
- **ENTONCES** ningún `PATCH` suma a `CompletedWork` ni resta horas imputadas de `RemainingWork`
```

### Capacidad: sdd-orchestrator-assets

```openspec
## MODIFIED Requirements

### Requirement: `sdd-apply` Propone e Imputa las Horas al Cerrar el Rol (RF-ORQ-32)

Con tracker activo, al cerrar el apply de un rol la doctrina DEBE ordenar `axiom integrations time propose --change <cambio> --role <rol>` y después `time record` con las horas definitivas. En `checkpointed` DEBE presentar la propuesta a la persona, aceptar sus horas (que PUEDEN diferir de la propuesta) y llamar a `time record` solo tras esa confirmación, y solo con la compuerta `role-apply:<rol>` aprobada. En `continuous` DEBE llamar a `time record` con las horas de la propuesta, sin parada y sin pedir confirmación. `time record` no escribe horas en el tracker (RF-INT-32): la doctrina DEBE ordenar presentar tal cual su recordatorio («Imputa <h> h en la Task <id>: <URL>») junto a la parada `role-apply` en `checkpointed` y en el resumen final en `continuous`, para que la persona impute las horas en el tracker. Un `time_pending_ambiguous`, que solo procede de una intención que dejó una versión anterior, NO DEBE reintentarse: se presenta con los valores releídos y la decisión es de la persona (en `continuous` queda en el resumen final). La skill NO DEBE registrar horas en el carril ODD ni sin tracker activo.
(Previously: `time record` imputaba las horas en el tracker y la doctrina ordenaba no reintentar un `rev_conflict` de esa escritura; no había recordatorio que presentar)

#### Scenario: `checkpointed` con confirmación
- **DADO** un rol cerrado con `role-apply:fullstack` aprobada y una propuesta de 11 horas
- **CUANDO** la persona confirma 9 horas
- **ENTONCES** el orquestador ejecuta `time record --hours 9` y no 11
- **Y** presenta junto a la parada el recordatorio «Imputa 9 h en la Task <id>: <URL>»

#### Scenario: `continuous` sin parada
- **DADO** un rol cerrado en `continuous` con una propuesta de 11 horas
- **CUANDO** el orquestador sigue la doctrina
- **ENTONCES** ejecuta `time record --hours 11` sin presentar ninguna parada
- **Y** el resumen final incluye el recordatorio «Imputa 11 h en la Task <id>: <URL>»

#### Scenario: Intención heredada ambigua
- **DADO** un `time record` que termina con `time_pending_ambiguous`
- **CUANDO** el orquestador lo recibe
- **ENTONCES** no lo reintenta, presenta los valores releídos y deja la decisión a la persona

#### Scenario: Sin tracker o en ODD
- **DADO** un cambio sin tracker activo, o una característica ODD
- **CUANDO** se cierra el rol o la característica
- **ENTONCES** no se propone ni se registra ninguna hora
```

## Criterios de aceptación

- `time record --hours <h>` no envía ningún `PATCH` de horas; registra `role.close/<rol>/<n>` y la salida (texto y JSON) lleva el recordatorio con las horas, el identificador y la URL de la Task.
- En `continuous`, la Task pasa al estado de cierre salvo que esté cerrada; en `checkpointed`, no se toca su estado.
- `time record --hours --dry-run` sin transición prevista sale con `no_writes` y no registra nada.
- `tasks create --dry-run` y `archive close --dry-run` sin escrituras previstas salen con `no_writes` y código `0`.
- La doctrina del orquestador y `sdd-apply` mandan presentar el recordatorio y no hablan de imputar en el tracker.

## Comprobaciones aplicables

- CI de la PR: `internal/cli` (`-run 'IntegrationsTime|IntegrationsTasks|IntegrationsArchive|DryRun'`), `internal/integrations/...`, `internal/components/sdd`, golden.
- Local: `gofmt -l`, `go vet ./internal/cli/ ./internal/integrations/... ./internal/components/sdd/`, `bash scripts/deadcode-ratchet.sh`.

## Verificación en F7.5

- En F6, `time record` no escribe en la Task y da el recordatorio con la URL; `archive close --dry-run` sin nada que cambiar dice `no_writes`.

## Progreso

- 2026-12-13: exploración hecha; documento creado con 4 tareas.
- 2026-12-13: T1 hecha (H-184).
- 2026-12-13: T4 hecha: spec viva integrada; se fusiona `origin/main` en la rama (publicada, sin reescribir historia).
- 2026-12-13: T3 hecha (doctrina). Primera CI de la PR: solo falló `TestGoldenSDD_OpenCode_Multi` por el escapado JSON del golden editado a mano; corregido.
- 2026-12-13: T2 hecha (H-198, verbo). Se conservan la reconciliación de intenciones heredadas y `--resolve-pending`: quitarlas rompería la compatibilidad con un diario que dejara la versión anterior; `time record` ya no escribe intenciones nuevas y `PutPendingTime` pasa a las pruebas.

## Candidatos a hallazgo

- **C1.** El Propósito de `openspec/specs/azure-devops-adapter/spec.md` (línea 7) aún dice «la estimación y la imputación de horas, con `test /rev`»; tras H-198 el adaptador no imputa. El Propósito no se cambia con una delta ODD: queda para una corrección de la spec.
