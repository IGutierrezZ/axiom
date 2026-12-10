# ODD: integraciones de Azure DevOps, ronda 3 (integraciones-ado-3)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/integraciones-ado-3.md`. Espejo Engram: `odd/integraciones-ado-3/tasks`.
> Rama: `fix/integraciones-ado-3` · worktree `C:\repos\axiom-wt\integraciones-ado-3\axiom` · base `origin/main` `6834b8e59`.
> Sesión S37 de la ronda 3 de correcciones tras F7.2 (hallazgos H-66, H-108, H-153a y H-109).

Tipo: bug

## Objetivo

1. **H-66 (corregir P3).** `summary push` deja de reescribir la descripción cuando el bloque «Resumen de Axiom» guardado solo difiere del calculado por la normalización de HTML de Azure DevOps: compara el contenido normalizado, no los bytes. Antes se amplía `adotest` para que el doble reproduzca esa normalización (RED en la CI).
2. **H-108 (mejorar P3).** `axiom integrations sync --dry-run` ensaya el reintento de la cola con la misma entrega en ensayo que `emit --dry-run` (`Dispatcher.Preview`), sin escribir nada.
3. **H-153a (corregir P3).** `tasks create --dry-run` sale con `status: dry_run`, como `summary push`, `time record` y `archive close`.
4. **H-109 (documentar P3).** El paquete `adotest` documenta qué parte del servicio real simula y cuál no.

## Exploración (en `6834b8e59`)

### H-66

- La causa sigue en `main`: `planSummary` (`internal/integrations/azuredevops/summary.go:70-78`) compara `description != currentDescription` byte a byte tras `mergeSummaryBlock` (`summary.go:200-219`).
- El HTML del bloque sale de `specsummary.Render` (`internal/specsummary/render.go:91-117`): un `\n` tras cada `</h2>`, `</h3>` y `</p>`, y texto escapado con `html.EscapeString`, que escribe `'` y `"` como `&#39;` y `&#34;`.
- El doble solo quita comentarios y los atributos `id`, `class` y `data-*` (`adotest/sanitize.go:7-19`, aplicado en `adotest/workitems.go:311-313`). Por eso la prueba de repetición de la CLI (`internal/cli/integrations_summary_test.go:115-137`, `TestIntegrationsSummaryPushSecondRunIsIdenticalAndWritesNothing`) pasa con el doble y F7.2 falló contra el servicio real (rev 12 → 14, `F72-VERIFICACION.md:47`).
- La salida de F7.2 no guarda el HTML real tras el saneado, así que la normalización exacta de ADO no está observada. El doble se amplía con lo que hace un serializador de DOM, que es lo plausible y lo que H-109 ya nombraba: quita el espacio en blanco entre etiquetas y reescribe las referencias de carácter del texto (solo escapa `&`, `<`, `>` y el espacio duro). La comparación normalizada cubre además mayúsculas de etiquetas, atributos, `<br/>` y envoltorios `div`/`span` (los añade el editor web), para no depender de un detalle no observado. Lo confirma F7.3.
- **RED previsto:** con el doble ampliado, `TestIntegrationsSummaryPushSecondRunIsIdenticalAndWritesNothing` falla (la segunda ejecución escribe), y la prueba nueva del plugin con entidades y saltos de línea también.
- **¿Dónde más?** `System.Description` solo se escribe en `summary.go:78`; `workitem_port.go:67` solo la lee. Ningún otro campo HTML se compara con lo guardado. Las etiquetas ya se comparan como conjunto (`sameStringSet`).
- **Decisión del triaje:** sigue siendo válida (`corregir` P3, normalizar el bloque y ampliar `adotest`).

### H-108

- `Dispatcher.Sync` (`internal/integrations/sync.go:49-62`) y `syncFolder` (`sync.go:114-199`) toman el cerrojo, reintentan y reescriben la cola siempre. `runIntegrationsSync` (`internal/cli/integrations.go:244-311`) no tiene `--dry-run`.
- `Dispatcher.Preview` (`internal/integrations/preview.go:56-117`) entrega en ensayo un evento a todos los plugins que lo escuchan; la cola es por plugin y clave, así que se extrae la entrega en ensayo de un plugin y la usan los dos.
- **¿Dónde más?** Con escrituras al tracker y sin ensayo solo queda `sync`; `emit`, `summary push`, `tasks create`, `time record --hours` y `archive close` ya lo tienen.
- **Decisión del triaje:** válida (`mejorar` P3, `sync --dry-run` vía `Preview`).

### H-153a

- `tasksJSON.finalizeStatus` (`internal/cli/integrations_tasks.go:135-153`) no mira `DryRun` y devuelve `done`; `printTasksOutput` (`integrations_tasks.go:247`) sale con 0 solo con `done` o `not_applicable`.
- `archive close` fija `dry_run` con la bandera (`integrations_archive.go:242-243`); `summary push` y `time record` solo cuando el plugin anota una escritura (`integrations_summary.go:261-262`, `integrations_time.go:752-753`).
- La prueba actual (`internal/cli/integrations_dryrun_test.go:60-75`) no comprueba el estado.
- **Decisión del triaje:** válida (`corregir` P3).

### H-109

- `adotest/sanitize.go:10-12` solo describe el saneado de H-53; el paquete no dice en ningún sitio qué simula del servicio real.

## Alcance autorizado

- `internal/integrations/azuredevops/adotest/` (saneado y documentación del paquete) y sus pruebas.
- `internal/integrations/azuredevops/summary.go` (o un fichero nuevo del paquete) y `summary_test.go`.
- `internal/integrations/preview.go`, `internal/integrations/sync.go` y sus pruebas; `internal/cli/integrations.go` (`sync`) y `internal/cli/integrations_tasks.go` (estado), con sus pruebas.
- Ayuda de `sync` y manual de integraciones si nombra los verbos con `--dry-run`.
- Spec viva por `axiom archive integrate --odd integraciones-ado-3`: `integration-plugins` (RF-INT-28 y RF-INT-35).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión. Por la regla del 2026-12-10 (Cortex XDR) no se ejecuta `go test`, `go build` ni `go run` en local: el RED y el GREEN se ven en la CI de la PR. En local, `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas; sin escritor delegado). Previsión: ~350 líneas.

- [x] **T1 · H-66** `adotest.sanitizeHTML` quita los saltos de línea entre etiquetas y reescribe las referencias de carácter del texto (`TestAdotestNormalizesTheDescriptionLikeTheService`); `planSummary` compara con `sameHTMLContent` (`internal/integrations/azuredevops/html_content.go`, `TestSameHTMLContent`); pruebas del plugin `TestUpdateSummaryRepeatedOverTheNormalizedBlockDoesNotWrite` y `TestUpdateSummaryBlockWrappedByTheEditorDoesNotWrite`. RED: con el doble ampliado y sin la comparación, la segunda ejecución escribe (`TestIntegrationsSummaryPushSecondRunIsIdenticalAndWritesNothing` y las dos del plugin); va en el mismo commit que el arreglo, así que se razona y no se observa por separado en la CI. Local: `gofmt` y `go vet ./internal/integrations/azuredevops/...` limpios. Delta de RF-INT-28. Commit: ver Progreso.
- [x] **T2 · H-108** `Dispatcher.previewDelivery` extraída de `Preview` (`internal/integrations/preview.go`); `SyncOptions.DryRun` lleva `syncFolder` a `previewFolder` (`internal/integrations/sync.go`), sin cerrojo ni escritura de la cola; `sync --dry-run` en la CLI (`internal/cli/integrations.go`), con ayuda, JSON (`dryRun`, y `preview` y `plannedWrites` por cambio) y manual («Simulación»). Pruebas: `TestSyncDryRunPreviewsTheRetryWithoutWritingAnything`, `TestSyncDryRunFailureIsReportedAndCountsNoAttempt` y `TestIntegrationsSyncDryRunPlansTheRetryWithoutTouchingTheQueue`; las de `Preview` siguen cubriendo la extracción. RED: sin `SyncOptions.DryRun` ni `--dry-run` las pruebas nuevas no compilan. Local: `gofmt` y `go vet ./internal/integrations/ ./internal/cli/` limpios. Delta de RF-INT-35. Commit: ver Progreso.
- [x] **T3 · H-153a** `tasksJSON.finalizeStatus` da `dry_run` en dry-run sin rechazos y `printTasksOutput` sale con 0 (`internal/cli/integrations_tasks.go`); ayuda de `tasks create` y manual. Pruebas: `TestIntegrationsTasksCreateDryRunShowsTheTaskWithoutCreatingOrLinking` y `TestIntegrationsTasksCreateDryRunFindsTheTaskByMarkWithoutLinking` comprueban el estado. RED: sin el arreglo, `status: done`. Local: `gofmt` y `go vet ./internal/cli/` limpios. Delta de RF-INT-35. Commit: ver Progreso.
- [x] **T4 · H-109** El comentario del paquete pasa de `server.go` a `internal/integrations/azuredevops/adotest/doc.go` y añade «Alcance de la simulación»: qué simula (work items, api-version, saneado de `System.Description`), qué no, que la normalización es una aproximación no observada byte a byte y que una diferencia nueva se reproduce primero en el doble. Solo documentación: `gofmt` y `go vet` del paquete limpios. Commit: ver Progreso.
- [x] **T5 · Cierre** `axiom archive integrate --odd integraciones-ado-3 --path .` compuso RF-INT-28 y RF-INT-35 en `integration-plugins` (25 líneas añadidas, 4 quitadas); `--check` dice que no queda nada que integrar. Documento cerrado.

## Criterios de aceptación

- Con el doble ampliado, un segundo `summary push` con la misma spec no escribe (`wrote: false`, 0 `PATCH` nuevos).
- `sync --dry-run` no crea, borra ni cambia `.integrations-outbox.yaml` ni `integrations.yaml`, no cuenta intentos y lista por operación el resultado del ensayo y las escrituras previstas.
- `tasks create --dry-run` sale con `status: dry_run` y código 0.

## Spec viva

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: Verbo `axiom integrations summary push` (RF-INT-28)

`axiom integrations summary push --change <cambio>` DEBE escribir el resumen HTML de la spec del cambio (renderizador del requisito siguiente) en el bloque «Resumen de Axiom» de `System.Description` del WI de origen, conservando el resto de la descripción (RF-ADO-23), y sincronizar las etiquetas de IDs funcionales (etiquetas con el prefijo configurado, una por ID) en una sola escritura, sin tocar `integrations.yaml`. Los IDs funcionales DEBEN extraerse de los títulos `### Requirement:` de las deltas del cambio: con provisionales antes de archivar y definitivos tras archivar. Sobre la carpeta archivada del cambio DEBE leer los IDs definitivos de la propia carpeta (sus deltas reescritas y su `ids.yaml`) y NO DEBE emitir ningún identificador provisional; si queda alguno sin resolver DEBE rechazar con `provisional_ids_unresolved`. Si el bloque y las etiquetas no cambian respecto del tracker, DEBE terminar con código 0 sin ninguna escritura. El bloque se compara por su contenido y no por sus bytes, porque el tracker normaliza el HTML al guardarlo: la comparación NO DEBE distinguir comentarios, atributos, mayúsculas de las etiquetas, envoltorios `div` o `span`, el espacio en blanco entre etiquetas ni la forma de escribir una referencia de carácter (`&#39;` frente a `'`), y SÍ DEBE distinguir cualquier cambio de texto visible o de etiquetas. Un tope de etiquetas superado DEBE terminar con código 0, con la descripción actualizada y el aviso tipado `req_tags_over_limit` en la salida. Unas marcas del bloque dañadas DEBEN terminar con código 0, sin cambiar la descripción y con el aviso tipado `summary_block_damaged`. Un cambio sin ninguna delta de spec DEBE rechazarse con `artifact_missing`. NO DEBE modificar ningún otro campo del WI.
(Previously: el bloque se comparaba byte a byte con la descripción guardada, y la normalización de HTML del tracker hacía que cada repetición volviera a escribir)

#### Scenario: Resumen antes de archivar
- **DADO** un cambio con una delta que añade un requisito con el ID provisional `P1` y un WI 100 con descripción original
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** la descripción del WI conserva el texto original y lleva debajo el bloque con el HTML del resumen, y las etiquetas incluyen `req:P1`
- **Y** `integrations.yaml` no cambia

#### Scenario: Resumen sobre la carpeta archivada
- **DADO** el cambio archivado con `ids.yaml` que asigna el definitivo `D1` al provisional `P1`
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** la descripción contiene `D1` y ningún provisional
- **Y** las etiquetas pasan de `req:P1` a `req:D1`, con las ajenas conservadas

#### Scenario: Repetición sin cambios
- **DADO** una ejecución anterior de `summary push` con la misma spec
- **CUANDO** se repite
- **ENTONCES** el doble no recibe ninguna escritura y el verbo termina con código 0

#### Scenario: Repetición sobre el bloque normalizado por el tracker
- **DADO** una ejecución anterior de `summary push` cuyo bloque el tracker guardó sin los saltos de línea entre etiquetas, con las referencias de carácter reescritas y envuelto en `div`
- **CUANDO** se repite con la misma spec
- **ENTONCES** no se envía ninguna escritura y la salida lleva `wrote: false`
- **Y** si la spec cambia el texto del resumen, sí se escribe

#### Scenario: Tope de etiquetas superado
- **DADO** más IDs funcionales que el tope configurado
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** la descripción se actualiza, no se envía ninguna etiqueta de ID
- **Y** la salida incluye el aviso `req_tags_over_limit` y el código de salida es 0

#### Scenario: Provisional sin resolver en la carpeta archivada
- **DADO** una carpeta archivada cuyas deltas aún contienen un provisional sin entrada en `ids.yaml`
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** se rechaza con `provisional_ids_unresolved` y no se escribe nada

#### Scenario: Sin spec
- **DADO** un cambio sin ninguna delta de spec
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** se rechaza con `artifact_missing` y no se escribe nada

#### Scenario: Solo la descripción y las etiquetas
- **DADO** un WI con título, estado y asignado
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** el título, el estado y el asignado no cambian

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create`, `axiom integrations time record --hours`, `axiom integrations emit` y `axiom integrations sync` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push`, `time record` y `tasks create` salen con `status: dry_run` cuando no hay ningún rechazo, y `tasks create` marca además `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`, tampoco cuando el tracker no necesita ninguna escritura (una Task que ya existe y se encuentra por su marca sale con su resultado, `found_by_mark`, sin vínculo). `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`). `emit --dry-run` DEBE aplicar las mismas validaciones que `emit` y entregar el evento a cada plugin activo que lo escucha con las escrituras anotadas en vez de enviadas; NO DEBE tomar el cerrojo, encolar en `.integrations-outbox.yaml`, contar intentos ni fusionar vínculos. Su salida DEBE llevar, por plugin, en `preview`, la clave, el plugin y un resultado (`planned` si anotó escrituras, `no_writes` si habría terminado sin escribir, `failed` con el error saneado, o `plugin_not_configured`), y DEBE salir con `1` si alguna entrega fallaría o no tiene plugin, y con `0` en otro caso. `sync --dry-run` DEBE tratar las mismas carpetas y aplicar la misma guarda que `sync`, y entregar en ensayo a su plugin, en orden de encolado, cada operación que el `sync` real reintentaría; NO DEBE tomar el cerrojo, cambiar `.integrations-outbox.yaml` ni `integrations.yaml` ni contar intentos, y con `--discard` y `--retry-abandoned` solo DEBE decir qué operaciones descartaría y reactivaría. Su salida DEBE llevar, por cambio, el resultado de cada operación en `preview` (los mismos valores que `emit --dry-run`), sus escrituras en `plannedWrites` y las abandonadas que no se reactivarían en `abandoned`, y DEBE salir con `1` si el `sync` real dejaría alguna operación en la cola (una entrega que fallaría o no tiene plugin, una abandonada sin reactivar o una carpeta que la guarda salta) y con `0` en otro caso. Las emisiones automáticas de los verbos (`gate record`, `branch ensure --role`, el archivo) no tienen simulación.
(Previously: `sync` no admitía `--dry-run` y siempre reintentaba de verdad, y `tasks create --dry-run` salía con `status: done`)

#### Scenario: `summary push --dry-run`

- **DADO** un cambio con deltas de spec y su work item vinculado
- **CUANDO** se ejecuta `axiom integrations summary push --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: dry_run` y un `PATCH` previsto sobre el work item con la descripción
- **Y** el servidor no recibe ningún `PATCH` y no se escribe `.tracker-notes.yaml`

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

## Verificación en F7

- F7.3 (H-66): dos `summary push` seguidos sobre el work item de prueba; el segundo debe dar `wrote: false` y la revisión no cambia. Si escribe, guardar la descripción que devuelve el servicio tras el primero para ver qué normalización no cubre la comparación.
- F7.3 (H-108): `sync --dry-run --change <c>` con una operación encolada lista su escritura prevista y no cambia la cola.
- F7.3 (H-153a): `tasks create --dry-run --json` sale con `status: dry_run`.

## Candidatos a hallazgo

- **`summary push --dry-run` y `time record --dry-run` sin escrituras previstas salen con `status: done`.** Solo fijan `dry_run` cuando el plugin anota una escritura (`internal/cli/integrations_summary.go:261-262`, `internal/cli/integrations_time.go:752-753`); `archive close` y, tras H-153a, `tasks create` lo fijan con la bandera. Con `dryRun: true` en la salida no engaña, pero el estado no es uniforme. Baja; no se toca.

## Progreso

- 2026-12-11: worktree creado y exploración hecha.
- 2026-12-11: T1 `5bdb97e13` (H-66), T2 `977bbae83` (H-108), T3 `74fca6fb0` (H-153a), T4 `a8a8344e8` (H-109) y T5 cierre con la spec integrada. Siguiente: PR a mano, `wait`, merge y `done`.
