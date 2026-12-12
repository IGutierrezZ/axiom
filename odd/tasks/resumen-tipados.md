# ODD: `summary push` resume los documentos tipados y el dry-run sin escrituras lo dice (S46)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/resumen-tipados.md`, en la rama `inc/resumen-tipados` (worktree `C:\repos\axiom-wt\resumen-tipados\axiom`, creado desde `origin/main` `e30810074` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/resumen-tipados/tasks`, proyecto `axiom`.
> Sesión hija S46 de la ronda 4 de correcciones tras la prueba de migración. Hallazgos: H-162 (mejorar, P2) y H-156 (corregir, P3).

## Objetivo

Que `axiom integrations summary push` resuma también los documentos de spec tipados activados en `sdd.spec_documents` (cada entrada con su título y su tipo) y deje de rechazar con `artifact_missing` un cambio que solo tiene tipados; y que `summary push --dry-run` y `time record --dry-run` digan en su estado que no hay nada que escribir cuando el tracker no necesita ninguna escritura.

## Problema y porqué

- H-143 hizo que un documento tipado activado cuente como artefacto de spec (estado, compuerta `spec` y la guarda de `summary push`), pero el modelo del resumen solo lee `spec.md`: con solo tipados, el verbo pasa la guarda y luego se niega con `artifact_missing` (H-162).
- Con `--dry-run`, si el plugin termina sin anotar ninguna escritura, `summary push` y `time record` salen con `status: done` y `dryRun: true`: el estado no distingue «no he escrito porque es un ensayo» de «no habría nada que escribir» (H-156).

## Alcance autorizado

- `internal/specsummary`, `internal/trackersync` (`SpecModel`), `internal/cli/integrations_summary.go`, `internal/cli/integrations_time.go`, `internal/cli/integrations_dryrun.go` y sus pruebas.
- Spec viva: RF-INT-28, RF-INT-29 y RF-INT-35 de `integration-plugins` (por la integración de cierre).
- `docs/manual-de-inicio.md` (simulación con `--dry-run`).
- Este documento.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. RED y GREEN se ven en la CI de la PR.
- Solo el simulador `adotest`; nunca Azure DevOps real. Fixtures sintéticos.
- `internal/cli/integrations_time.go` está en su tope de `.size-baseline.txt` (874 líneas): no puede crecer.
- Un commit por tarea, Conventional Commits, sin atribución de IA. Ningún identificador heredado nuevo (`TestRepositoryLegacyIDResidues`).

## Modo de trabajo

- TDD: activado en espíritu, con RED y GREEN observados en la CI (fuente: reglas comunes de la ronda; ejecutor: `go test` en la CI de la PR). Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: T1, T2 y T3 en línea (unidades de menos de ~150 líneas cada una, sin investigación pendiente).
- Entrega: `single-pr`. Previsión ~350 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `e30810074`.

- **H-162 sigue.** La guarda de artefacto de `summary push` usa `sddstatus.ChangeArtifactPaths`, que con H-143 admite tipados (`internal/cli/integrations_summary.go:126-129`). Después, `trackersync.SpecModel` solo lee `specs/<capacidad>/spec.md` (`internal/trackersync/specmodel.go:77-105`) y, sin capacidades, el verbo se niega con `artifact_missing` (`internal/cli/integrations_summary.go:240-244`). La spec viva ya lo anticipa a medias: RF-INT-28 dice «un cambio sin ninguna delta de spec» y `spec-typed-documents` exige que el tipado cuente como «el artefacto que exige `summary push`» (`openspec/specs/spec-typed-documents/spec.md:121`), pero RF-INT-29 solo describe requisitos (`openspec/specs/integration-plugins/spec.md:913-915`).
  - Lectura de los tipados: `livespec.changeDocuments` lee `specs/<capacidad>/<tipo>.md` de cada tipo de la lista cerrada (`internal/livespec/change.go:231-256`) y `openspecdoc.ParseEntryDelta` da sus entradas ADDED, MODIFIED, REMOVED y RENAMED con su línea (`internal/openspecdoc/parse.go:58`). El título legible de cada tipo está en `workspace.SpecDocumentTypes` (`internal/workspace/sdd_spec_documents.go:21-30`).
  - Interpretación de «título y tipo»: cada entrada se resume como un requisito (su título en `h3`) y su `p` empieza por el tipo del documento en `strong` (p. ej. `<strong>Glosario.</strong>`), antes del marcador de la operación y del primer párrafo. Así se conserva la lista blanca de etiquetas y el recorte por tamaño, que mantiene los marcadores.
  - Etiquetas: una entrada tipada no tiene ID funcional, así que no aporta etiquetas; un cambio solo con tipados envía su resumen sin etiquetas de ID.
  - ¿Dónde más? El otro lector de deltas para el tracker es el propio resumen del archivo (RF-ARC-16), que pasa por el mismo `pushSummary`: queda cubierto. Los lectores de requisitos (`RequirementDeltaPaths`, ISO, `pruebas.md`) no deben leer tipados por diseño (`internal/sddstatus/spec_artifacts.go:61-71`).
  - Decisión del triaje válida.
- **H-156 sigue, en parte deducido.** `summary push` marca `done` tras un `UpdateSummary` sin error aunque haya dry-run (`internal/cli/integrations_summary.go:262-276`): con el plugin de ADO y nada que cambiar (`planSummary` sin operaciones, `internal/integrations/azuredevops/summary.go:46-48`) el plugin no anota nada y no devuelve `ErrDryRun`, así que el ensayo sale `done`. `time record` hace lo mismo (`internal/cli/integrations_time.go:751-770`); con el plugin de ADO `RecordHours` siempre anota el PATCH (`internal/integrations/azuredevops/tasks.go:603-611`), así que ahí solo se alcanza con un plugin que no escriba. La salida a `done` sin escrituras se cubre con prueba de CLI en `summary push` y con prueba unitaria del estado común en `time record`.
  - Vocabulario: `emit --dry-run` y `sync --dry-run` ya usan `no_writes` para «habría terminado sin escribir» (`internal/integrations/preview.go:21`, RF-INT-35). Se reutiliza como estado.
  - ¿Dónde más? `tasks create --dry-run` y `archive close --dry-run` salen siempre con `dry_run`, también sin ninguna escritura prevista (`internal/cli/integrations_tasks.go:151-153`, `internal/cli/integrations_archive.go:242-243`): fuera de la ficha, candidato C1.

## Tareas

- [x] **T1 · H-162.** El resumen incluye las entradas de los documentos tipados activados (título en `h3`, tipo en `strong`), `SpecModel` las lee con los tipos activados que le pasa el verbo y un cambio solo con tipados ya no se rechaza; `artifact_missing` queda para un cambio sin `spec.md` ni tipados activados. Pruebas: `specsummary` (marcador del tipo, también sin párrafos), `trackersync` (solo tipados, tipo no activado ignorado, orden) y CLI (`summary push --dry-run` de un cambio solo tipado enseña el resumen en el PATCH previsto). Delta de RF-INT-28 y RF-INT-29 en `## Spec viva`; ayuda del verbo. Evidencia: commit `45491051f`; `TestRenderTypedEntryCarriesItsDocumentType`, `TestSpecModelTypedDocumentsOnly`, `TestSpecModelIgnoresTypedDocumentsWithoutEnabledTypes`, `TestSpecModelRequirementsBeforeTypedEntries`, `TestIntegrationsSummaryPushSummarizesTypedDocumentsOnly`; RED y GREEN, en la CI.
- [x] **T2 · H-156.** Estado `no_writes` para `summary push --dry-run` y `time record --dry-run` cuando el tracker no necesita ninguna escritura, con código `0` y el texto «no hay nada que escribir». Pruebas: CLI de `summary push` repetido en dry-run tras un push real; unitarias del estado común y de la salida de `time record`. Delta de RF-INT-35; manual. Evidencia: commit `c98f1a428`; `TestIntegrationsSummaryPushDryRunWithoutWritesSaysNoWrites`, `TestTrackerDryRunOutputStatus`, `TestTimeRecordOutputNoWrites`; RED y GREEN, en la CI.
- [x] **T3 · Cierre.** `axiom archive integrate --odd resumen-tipados`, `gofmt -l`, `go vet`, `deadcode-ratchet` y revisión manual de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Evidencia: commit `docs(odd): cierra resumen-tipados`; la integración compone RF-INT-28, RF-INT-29 y RF-INT-35 en `openspec/specs/integration-plugins/spec.md`; `gofmt -l` y `go vet` limpios, `deadcode-ratchet` sin funciones nuevas inalcanzables; `integrations_time.go` sigue en 874 líneas y ninguna función nueva llega a 150; sin identificadores heredados nuevos.

## Criterios de aceptación

- `summary push --dry-run` de un cambio con solo documentos tipados activados sale sin rechazo y su PATCH previsto lleva el título de cada entrada y su tipo.
- Un tipo de la lista cerrada que el proyecto no activa no entra en el resumen.
- `summary push --dry-run` sin nada que escribir sale con `status: no_writes` y código `0`; con escrituras previstas sigue saliendo `dry_run`.
- `time record --dry-run` usa la misma regla.

## Verificación en F7.4

- `summary push --dry-run` de un cambio con documentos tipados enseña su resumen; si no hay nada que escribir, el estado es `no_writes`.

## Candidatos a hallazgo

- **C1.** `tasks create --dry-run` y `archive close --dry-run` salen con `status: dry_run` aunque no prevean ninguna escritura (`internal/cli/integrations_tasks.go:151-153`, `internal/cli/integrations_archive.go:242-243`); con este cambio, `summary push` y `time record` dicen `no_writes` en ese caso.

## Progreso

- 2026-12-12: worktree creado, exploración hecha, documento creado.
- 2026-12-12: T1 hecha (resumen de tipados); RED y GREEN, en la CI de la PR. `archive integrate --odd resumen-tipados --check` compone `integration-plugins`.
- 2026-12-12: T2 hecha (`no_writes`); `integrations_time.go` sigue en 874 líneas (el estado y el código de salida van en `integrations_dryrun.go`).
- 2026-12-12: T3 hecha (integración de la spec viva y comprobaciones de entrega).

## Siguiente paso

PR, `wait`, merge y `done`.

## Spec viva

RF-INT-28 y RF-INT-29 resumen también los documentos tipados activados y dejan `artifact_missing` para un cambio sin `spec.md` ni tipados activados (H-162); RF-INT-35 da `status: no_writes` a `summary push --dry-run` y `time record --dry-run` cuando el tracker no necesita ninguna escritura (H-156).

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: Verbo `axiom integrations summary push` (RF-INT-28)

`axiom integrations summary push --change <cambio>` DEBE escribir el resumen HTML de la spec del cambio (renderizador del requisito siguiente) en el bloque «Resumen de Axiom» de `System.Description` del WI de origen, conservando el resto de la descripción (RF-ADO-23), y sincronizar las etiquetas de IDs funcionales (etiquetas con el prefijo configurado, una por ID) en una sola escritura, sin tocar `integrations.yaml`. El resumen DEBE incluir los requisitos de las deltas `spec.md` del cambio y las entradas de sus documentos de spec tipados (`specs/<capacidad>/<tipo>.md`) cuyo tipo está activado en `sdd.spec_documents`; un tipo que el proyecto no activa NO DEBE entrar en el resumen. Los IDs funcionales DEBEN extraerse de los títulos `### Requirement:` de las deltas del cambio: con provisionales antes de archivar y definitivos tras archivar; una entrada de un documento tipado no tiene ID funcional y NO DEBE aportar etiquetas. Sobre la carpeta archivada del cambio DEBE leer los IDs definitivos de la propia carpeta (sus deltas reescritas y su `ids.yaml`) y NO DEBE emitir ningún identificador provisional; si queda alguno sin resolver DEBE rechazar con `provisional_ids_unresolved`. Si el bloque y las etiquetas no cambian respecto del tracker, DEBE terminar con código 0 sin ninguna escritura. El bloque se compara por su contenido y no por sus bytes, porque el tracker normaliza el HTML al guardarlo: la comparación NO DEBE distinguir comentarios, atributos, mayúsculas de las etiquetas, envoltorios `div` o `span`, el espacio en blanco entre etiquetas ni la forma de escribir una referencia de carácter (`&#39;` frente a `'`), y SÍ DEBE distinguir cualquier cambio de texto visible o de etiquetas. Un tope de etiquetas superado DEBE terminar con código 0, con la descripción actualizada y el aviso tipado `req_tags_over_limit` en la salida. Unas marcas del bloque dañadas DEBEN terminar con código 0, sin cambiar la descripción y con el aviso tipado `summary_block_damaged`. Un cambio sin ninguna delta `spec.md` ni ningún documento tipado activado DEBE rechazarse con `artifact_missing`; un cambio cuyos únicos artefactos de spec son documentos tipados activados NO DEBE rechazarse. NO DEBE modificar ningún otro campo del WI.
(Previously: el resumen solo leía las deltas `spec.md` y un cambio que solo tenía documentos tipados activados se rechazaba con `artifact_missing`, aunque su artefacto de spec contara como hecho; antes, el bloque se comparaba byte a byte con la descripción guardada)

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
- **DADO** un cambio sin ninguna delta `spec.md` ni ningún documento tipado activado
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** se rechaza con `artifact_missing` y no se escribe nada

#### Scenario: Cambio solo con documentos tipados
- **DADO** un proyecto que activa `glosario` en `sdd.spec_documents` y un cambio cuyo único artefacto de spec es `specs/cobros/glosario.md` con la entrada `Recibo`
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** la descripción lleva la capacidad `cobros` y la entrada `Recibo` con su tipo, «Glosario»
- **Y** no se envía ninguna etiqueta de ID y el código de salida es 0

#### Scenario: Solo la descripción y las etiquetas
- **DADO** un WI con título, estado y asignado
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** el título, el estado y el asignado no cambian

### Requirement: Renderizador Determinista del Resumen de la Spec (RF-INT-29)

El resumen de la spec DEBE generarse con un renderizador en un paquete hoja propio, sin red y sin reutilizar `resumen-spec.html`, a partir de las deltas del cambio. Por cada capacidad, en orden alfabético, DEBE emitir un `h2` con su nombre y, por cada requisito en el orden del fichero, un `h3` con su título (que incluye su ID) y un `p` con su primer párrafo normativo, con el marcado en línea `` `código` `` convertido a `code` y `**texto**` a `strong`. Tras los requisitos de la capacidad DEBE emitir las entradas de sus documentos tipados activados, por documento en el orden de la lista cerrada y en el orden del fichero, cada una con un `h3` con su título y un `p` que empieza por el título legible de su tipo en `strong` (por ejemplo `<strong>Glosario.</strong>`), seguido del marcador de su operación, si lo tiene, y de su primer párrafo; si el resumen se recorta por tamaño, el tipo se conserva aunque se quite el párrafo. El HTML SOLO DEBE emplear las etiquetas `h2`, `h3`, `p`, `ul`, `li`, `code` y `strong`, sin ningún atributo, y todo el texto DEBE ir escapado (`&`, `<`, `>`, `"` y `'`): nunca `style`, SVG ni scripts. A igual entrada DEBE producir la misma salida byte a byte. Una delta cuyo texto contenga marcado HTML DEBE emitirlo escapado como texto.
(Previously: el renderizador solo emitía requisitos de las deltas `spec.md`)

#### Scenario: Estructura del resumen
- **DADO** una capacidad `alfa` con dos requisitos y una capacidad `beta` con uno
- **CUANDO** se renderiza el resumen
- **ENTONCES** el HTML contiene `h2` de `alfa` y de `beta` en ese orden, un `h3` por requisito en el orden del fichero y un `p` con el primer párrafo de cada uno

#### Scenario: Entrada de un documento tipado
- **DADO** una capacidad `cobros` con un requisito y la entrada `Recibo` de su glosario
- **CUANDO** se renderiza el resumen
- **ENTONCES** tras el requisito aparecen `<h3>Recibo</h3>` y un `p` que empieza por `<strong>Glosario.</strong>` seguido del primer párrafo de la entrada

#### Scenario: Solo etiquetas de la lista blanca y sin atributos
- **DADO** una delta cualquiera
- **CUANDO** se renderiza el resumen
- **ENTONCES** todas las etiquetas del HTML pertenecen a `h2`, `h3`, `p`, `ul`, `li`, `code` y `strong`
- **Y** ninguna etiqueta tiene atributos y no aparecen `style`, `svg` ni `script`

#### Scenario: Escape del texto
- **DADO** un requisito cuyo texto contiene `<script>alert(1)</script>` y `a & b`
- **CUANDO** se renderiza el resumen
- **ENTONCES** el HTML contiene `&lt;script&gt;` y `a &amp; b` y ninguna etiqueta `script`

#### Scenario: Determinismo
- **DADO** la misma entrada
- **CUANDO** se renderiza dos veces
- **ENTONCES** las dos salidas son idénticas byte a byte

#### Scenario: Marcado en línea
- **DADO** un párrafo con `` `ensure` `` y `**DEBE**`
- **CUANDO** se renderiza el resumen
- **ENTONCES** el HTML contiene `<code>ensure</code>` y `<strong>DEBE</strong>`

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create`, `axiom integrations time record --hours`, `axiom integrations emit` y `axiom integrations sync` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push`, `time record` y `tasks create` salen con `status: dry_run` cuando no hay ningún rechazo; `summary push` y `time record` DEBEN salir en su lugar con `status: no_writes` cuando el tracker no necesita ninguna escritura (ninguna escritura prevista), y la salida de texto DEBE decir que no hay nada que escribir; `tasks create` marca además `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`, tampoco cuando el tracker no necesita ninguna escritura (una Task que ya existe y se encuentra por su marca sale con su resultado, `found_by_mark`, sin vínculo). `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`). `emit --dry-run` DEBE aplicar las mismas validaciones que `emit` y entregar el evento a cada plugin activo que lo escucha con las escrituras anotadas en vez de enviadas; NO DEBE tomar el cerrojo, encolar en `.integrations-outbox.yaml`, contar intentos ni fusionar vínculos. Su salida DEBE llevar, por plugin, en `preview`, la clave, el plugin y un resultado (`planned` si anotó escrituras, `no_writes` si habría terminado sin escribir, `failed` con el error saneado, o `plugin_not_configured`), y DEBE salir con `1` si alguna entrega fallaría o no tiene plugin, y con `0` en otro caso. `sync --dry-run` DEBE tratar las mismas carpetas y aplicar la misma guarda que `sync`, y entregar en ensayo a su plugin, en orden de encolado, cada operación que el `sync` real reintentaría; NO DEBE tomar el cerrojo, cambiar `.integrations-outbox.yaml` ni `integrations.yaml` ni contar intentos, y con `--discard` y `--retry-abandoned` solo DEBE decir qué operaciones descartaría y reactivaría. Su salida DEBE llevar, por cambio, el resultado de cada operación en `preview` (los mismos valores que `emit --dry-run`), sus escrituras en `plannedWrites` y las abandonadas que no se reactivarían en `abandoned`, y DEBE salir con `1` si el `sync` real dejaría alguna operación en la cola (una entrega que fallaría o no tiene plugin, una abandonada sin reactivar o una carpeta que la guarda salta) y con `0` en otro caso. Las emisiones automáticas de los verbos (`gate record`, `branch ensure --role`, el archivo) no tienen simulación.
(Previously: `summary push --dry-run` y `time record --dry-run` salían con `status: done` cuando el tracker no necesitaba ninguna escritura; antes, `sync` no admitía `--dry-run` y siempre reintentaba de verdad, y `tasks create --dry-run` salía con `status: done`)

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
