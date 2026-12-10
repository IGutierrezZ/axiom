# ODD: dry-run de las integraciones (integraciones-dry-run)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/integraciones-dry-run.md`. Espejo Engram: `odd/integraciones-dry-run/tasks`.
> Rama: `fix/integraciones-dry-run` · worktree `C:\repos\axiom-wt\integraciones-dry-run\axiom` · base `origin/main` `efbc3f6c9`.
> Sesión S19 de la ronda 2 de correcciones tras F7 (hallazgos H-107, H-82 y H-66).

Tipo: bug

## Objetivo

1. **H-107.** `axiom integrations tasks create --dry-run` no debe escribir el vínculo de la Task en `integrations.yaml` cuando la Task ya existe en el tracker y se encuentra por su marca.
2. **H-82.** `axiom integrations emit` admite `--dry-run`: entrega el evento con el dry-run de las integraciones (`integrations.WithDryRun`) y muestra las escrituras previstas sin enviarlas ni tocar ficheros locales.
3. **H-66.** Solo si se reproduce con el simulador de saneado de `adotest`: que `summary push` compare el bloque normalizado.

## Exploración (en `efbc3f6c9`)

### H-107 · vínculo escrito en dry-run

- Causa confirmada: `createRole` (`internal/cli/integrations_tasks.go:433`) llama a `EnsureChildTask`; con la Task ya creada, el plugin la encuentra por su marca sin ninguna escritura, así que no hay `ErrDryRun` (`:459-463`) y el flujo sigue hasta `trackerBindTask` (`:477`), que escribe el vínculo `kind: task` aunque `ctx.DryRun` no sea nil.
- La ayuda (`integrations_tasks.go:54`) y RF-INT-35 (`openspec/specs/integration-plugins/spec.md:1191`) dicen que el dry-run no escribe nada local, ni vínculos. La única prueba (`internal/cli/integrations_dryrun_test.go:56`) cubre la Task nueva.
- ¿Dónde más? Revisados los otros verbos con `--dry-run`:
  - `reuseLink` (`integrations_tasks.go:487`): con la estimación igual no escribe nada; con otra, `SetEstimate` devuelve `ErrDryRun` antes de `trackerBindTask` (`:512`). Correcto.
  - `time record --hours` (`integrations_time.go:740`): no guarda la intención en dry-run y el `PATCH` de horas siempre devuelve `ErrDryRun`; la recuperación sin escritura (`Recovered`) exige una intención pendiente, que el dry-run rechaza como error de uso (`:544`). Correcto.
  - `summary push` (`integrations_summary.go:261`) y `archive close` no escriben ficheros locales; el diario de `continuous` ya se salta en dry-run (`integrations_lifecycle.go:111`). Correcto.
- Triaje vigente: condición `ctx.DryRun` antes de vincular y prueba «Task existente por marca + dry-run».

### H-82 · eventos del ciclo de vida sin dry-run

- Causa confirmada: `runIntegrationsEmit` (`internal/cli/integrations.go:324`) no tiene `--dry-run` y llama a `Dispatcher.Dispatch` (`internal/integrations/dispatcher.go:152`), que toma el cerrojo de la carpeta, encola la operación en `.integrations-outbox.yaml` antes de entregar (`:187-204`), fusiona los vínculos en `integrations.yaml` (`:322`) y cuenta los intentos fallidos (`:309`). Poner `WithDryRun` en el contexto de `Dispatch` no basta: el `ErrDryRun` del plugin contaría como fallo y dejaría la operación pendiente en la cola.
- El plugin de Azure DevOps ya respeta el dry-run en sus entregas: `role.start` y `role.apply.approved` pasan por `TransitionTask` → `patchHours` → `UpdateWorkItem`, que cruza `holdIfDryRun` (`internal/integrations/azuredevops/workitems.go:18`, `:188`) y devuelve `ErrDryRun`; `deliveryError` (`deliver.go:189`) lo propaga sin hacerlo permanente. `archive` no usa la red (`deliver.go:31`).
- Decisión (triaje: «`emit --dry-run`»): `Dispatcher.Preview` entrega a cada plugin que escucha el evento con `WithDryRun`, sin cerrojo, sin cola y sin fusionar vínculos, y clasifica cada entrega: `planned` (el plugin anotó escrituras), `no_writes` (habría terminado sin escribir), `failed` (habría fallado; error saneado) o `plugin_not_configured`. `emit --dry-run` sale con `dryRun: true`, `plannedWrites` y `preview`, con código 0 salvo que alguna entrega fallase (1, como `emit`). Solo `emit` gana `--dry-run`; `gate record`, `branch ensure --role` y el archivo siguen entregando de verdad (el triaje no pide más).
- ¿Dónde más? `sync` también entrega sin dry-run, pero solo reintenta lo ya encolado; queda fuera del alcance.

### H-66 · idempotencia de `summary push` frente al saneado

- `planSummary` compara la descripción calculada con la guardada byte a byte (`internal/integrations/azuredevops/summary.go:70`, `:77`).
- El simulador de saneado de `adotest` (`internal/integrations/azuredevops/adotest/sanitize.go:13`) quita comentarios y atributos `id`, `class` y `data-*`. El bloque (`summary.go:188`) y el HTML del renderizador (`internal/specsummary/render.go`, sin `class=`, `id=`, `data-` ni comentarios) no llevan nada de eso, así que el saneado no los cambia.
- **No se reproduce:** `TestUpdateSummaryKeepsThePODescriptionAcrossTwoPushes` (`summary_test.go:252`) ya hace tres pushes contra `adotest` con un comentario del PO que el saneado quita, y el tercero no escribe (`AppliedPatches == 2`). `go test ./internal/integrations/azuredevops/ -run 'TestUpdateSummaryKeepsThePODescriptionAcrossTwoPushes|TestUpdateSummaryWithoutDifferencesDoesNotWrite'` en verde. Según el triaje, no se toca; lo que `adotest` no simula (entidades, espacios, envoltorios) queda para F7.

## Alcance autorizado

- `internal/cli/integrations_tasks.go`, `internal/cli/integrations.go` y sus pruebas (`integrations_dryrun_test.go`).
- `internal/integrations/dispatcher.go` (o un fichero nuevo del paquete) y sus pruebas; `internal/integrations/integrationstest/fake.go` para que el doble respete el dry-run.
- Prueba de `Deliver` en dry-run en `internal/integrations/azuredevops/deliver_test.go`.
- Documentación de la ayuda de `emit` y manual de integraciones si nombra el dry-run.
- Spec viva por `axiom archive integrate --odd integraciones-dry-run`: `integration-plugins` (RF-INT-35).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/integrations/... -run '<pruebas>'` y `go test ./internal/cli/ -run '<pruebas>'`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas; sin escritor delegado). Previsión: ~300 líneas.

- [x] **T1 · H-107** `createRole` no vincula en dry-run; prueba «Task existente por marca + dry-run» (resultado `found_by_mark`, `integrations.yaml` sin cambios). RED observado: `TestIntegrationsTasksCreateDryRunFindsTheTaskByMarkWithoutLinking` falló con el vínculo `kind: task` 101 añadido. GREEN: `go test ./internal/cli/ -run TestIntegrationsTasksCreate` en verde. Commit: ver Progreso.
- [x] **T2 · H-82** `Dispatcher.Preview` (`internal/integrations/preview.go`; `validate` y `newDelivery` compartidos con `Dispatch`) y `emit --dry-run` (`printEmitPreview`), con el doble `integrationstest.Fake` respetando el dry-run; ayuda de `emit`, manual (`docs/manual-de-inicio.md`, «Simulación») y delta de RF-INT-35. RED observado: `TestIntegrationsEmitDryRun*` no compilaba (sin `dryRun` ni `preview` en `emit`). Las pruebas del paquete (`TestPreview*`) y la de `Deliver` en dry-run (`TestDeliverRoleEventDryRunPlansThePatchWithoutMovingTheTask`, que caracteriza el comportamiento ya existente del adaptador) se escribieron junto a `Preview` y pasaron a la primera. GREEN: `go test ./internal/integrations/...` y `./internal/cli/ -run 'TestIntegrationsEmit|DryRun|TestIntegrationsE2E|Help'` en verde. Commit: ver Progreso.
- [x] **T3 · H-66** No se reproduce con `adotest` (ver Exploración); sin cambios de código.
- [x] **T4 · Cierre** `axiom archive integrate --odd integraciones-dry-run --path .` compuso RF-INT-35 en `integration-plugins` (23 líneas añadidas, 1 cambiada); `--check` da `already_integrated`. Documento cerrado.

## Criterios de aceptación

- `tasks create --dry-run` con la Task existente por marca y sin vínculo deja `integrations.yaml` intacto y el rol en `found_by_mark`.
- `emit --event role.start --dry-run` no crea `.integrations-outbox.yaml` ni `integrations.yaml`, no entrega nada al doble y lista las escrituras previstas; con un plugin que falla sale con 1 sin encolar.

## Spec viva

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create`, `axiom integrations time record --hours` y `axiom integrations emit` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push` y `time record` salen con `status: dry_run` y `tasks create` marca `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`, tampoco cuando el tracker no necesita ninguna escritura (una Task que ya existe y se encuentra por su marca sale con su resultado, `found_by_mark`, sin vínculo). `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`). `emit --dry-run` DEBE aplicar las mismas validaciones que `emit` y entregar el evento a cada plugin activo que lo escucha con las escrituras anotadas en vez de enviadas; NO DEBE tomar el cerrojo, encolar en `.integrations-outbox.yaml`, contar intentos ni fusionar vínculos. Su salida DEBE llevar, por plugin, en `preview`, la clave, el plugin y un resultado (`planned` si anotó escrituras, `no_writes` si habría terminado sin escribir, `failed` con el error saneado, o `plugin_not_configured`), y DEBE salir con `1` si alguna entrega fallaría o no tiene plugin, y con `0` en otro caso. Las emisiones automáticas de los verbos (`gate record`, `branch ensure --role`, el archivo) no tienen simulación.
(Previously: `emit` no admitía `--dry-run`, y `tasks create --dry-run` registraba el vínculo de una Task encontrada por su marca)

#### Scenario: `summary push --dry-run`

- **DADO** un cambio con deltas de spec y su work item vinculado
- **CUANDO** se ejecuta `axiom integrations summary push --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: dry_run` y un `PATCH` previsto sobre el work item con la descripción
- **Y** el servidor no recibe ningún `PATCH` y no se escribe `.tracker-notes.yaml`

#### Scenario: `tasks create --dry-run`

- **DADO** un cambio con estimación en `design.md` y sin Task vinculada
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** el rol sale `dry_run` con un `POST` previsto de una Task
- **Y** no se crea la Task ni el vínculo

#### Scenario: `tasks create --dry-run` con la Task ya creada

- **DADO** la Task del rol ya creada en el tracker, con su marca, y sin vínculo en `integrations.yaml`
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** el rol sale `found_by_mark` con código `0`
- **Y** `integrations.yaml` no cambia y no se crea otra Task

#### Scenario: `time record --dry-run`

- **DADO** el rol con su Task vinculada e iniciada
- **CUANDO** se ejecuta `axiom integrations time record --change x --role fullstack --hours 2 --dry-run --json`
- **ENTONCES** sale con `status: dry_run` y un `PATCH` previsto de la Task
- **Y** no se escriben horas, imputación ni intención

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
```

## Verificación en F7

- F7.2: `tasks create --dry-run` con la Task existente no cambia `integrations.yaml`.
- F7.2: `emit --event role.start --role <rol> --dry-run --json` contra Azure DevOps real lista el `PATCH` de la Task y no la mueve.
- H-66: dos `summary push` seguidos contra Azure DevOps real; el segundo no debe escribir (`wrote: false`). Si escribe, el saneado real cambia algo que `adotest` no simula (entidades, espacios, envoltorios) y se reabre H-66.

## Candidatos a hallazgo

- **H-108 (propuesto).** `integrations sync` reintenta lo encolado sin modo de ensayo; si se quiere ensayar un reintento, haría falta `sync --dry-run` sobre `Dispatcher.Preview`. Decisión de producto; no se toca.
- **H-109 (propuesto).** `adotest` solo simula la retirada de comentarios y de los atributos `id`, `class` y `data-*`; no normaliza entidades, espacios ni envoltorios. Si F7 reabre H-66, conviene ampliar el simulador antes de tocar `planSummary`.

## Progreso

- 2026-12-10: worktree creado y exploración hecha; H-66 descartado por no reproducirse.
- 2026-12-10: T1 `ae111108a` (H-107), T2 `c11ad47aa` (H-82), T4 cierre con la spec integrada. Siguiente: PR, `wait`, merge y `done`.
