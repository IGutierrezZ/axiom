# ODD: plugin de Azure DevOps frente al servicio real (ado-servicio-real)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ado-servicio-real.md`. Espejo Engram: `odd/ado-servicio-real/tasks`.
> Rama: `fix/ado-servicio-real` · worktree `C:\repos\axiom-wt\ado-servicio-real\axiom` · base `origin/main` `c6b9b9d69` (v4.1.0).

Tipo: bug

## Objetivo

Que el plugin `azure-devops` se comporte igual contra Azure DevOps real que contra el simulador `adotest`, en los tres puntos que destapó la prueba de migración (F6, unidad U3 del triaje):

- **H-48.** `integrations connect` sin `--user` resuelve la identidad: `connectionData` se pide con la versión preview que exige el servicio.
- **H-53.** `summary push` deja de sustituir la descripción que escribió el PO: escribe y reescribe solo un bloque delimitado «Resumen de Axiom» y conserva el resto.
- **H-56.** `summary push` quita de verdad las etiquetas `req:` que ya no corresponden.

Y que `adotest` rechace o transforme lo mismo que el servicio, para que las pruebas detecten estos fallos.

## Exploración (en `c6b9b9d69`)

### H-48 · `connectionData` y `api-version`

- Causa confirmada: `internal/integrations/azuredevops/client.go:29` fija `APIVersion = "7.1"` y `client.go:263` (`buildURL`) la pone en toda petición, sin excepción por endpoint; `client.go:276` (`withAPIVersion`) hace lo mismo con las URL absolutas. `identity.go:87-93` pide `GET {org}/_apis/connectionData` por ese mismo camino.
- El servicio real respondió HTTP 400 y pide `7.1-preview` (HALLAZGOS.md, H-48, F6 sobre el work item 6780). El simulador no mira `api-version` (`adotest/server.go:184-215`, `find` solo compara método y ruta), por eso `identity_test.go` pasa.
- Documentación oficial (Microsoft Learn, REST 7.1), comprobada página a página:
  - GA en `7.1` (sin preview): Teams `get-team-members-with-extended-properties`, `wit/work-item-types/list`, `wit/work-item-type-states/list`, `work/iterations/list`, `git/repositories/list`, `wit/work-items/update`.
  - `connectionData` no tiene página oficial (no aparece en el índice de Core). La versión preview sale de la respuesta del servicio real, no de la documentación.
  - No comprobados en la documentación (página no encontrada o no leída): `workitemtypes/{tipo}/fields`, `workitems` (lectura y alta), `workitemsbatch`, `wiql` y `attachments`. En F6 funcionaron contra el servicio real con `7.1` (lectura del WI, `summary push`, `tasks create`, `change start` con adjuntos), así que no se tocan.
  - `rest-api-versioning`: «API version must be specified with every request»; las versiones preview se indican con `-preview` o `-preview.N`. El texto literal del error de una petición sin `-preview` a un recurso en preview no está en la documentación: el simulador usa el de `VssInvalidPreviewVersionException` tal como lo devuelve el servicio (reconstruido; se contrasta en F7).
- ¿Dónde más? Todos los endpoints del plugin (`discovery.go:100-199`, `repos.go:35`, `workitems.go:54-323`, `workitem_port.go:193`, `download.go:72`) pasan por `buildURL`/`withAPIVersion`; solo `connectionData` está en preview. Ningún otro paquete construye URL de Azure DevOps (`internal/integrations/azuredevops` es el único cliente).
- Decisión del triaje (corregir en P1): sigue siendo válida. Se añade una versión por petición, `7.1-preview` solo para `connectionData`.

### H-53 · `summary push` sustituye la descripción

- Causa confirmada: `summary.go:67-70` compara la descripción entera con el HTML del resumen y, si difiere, la sustituye con `add /fields/System.Description`. La spec lo manda así: RF-ADO-23 («sustituir `System.Description` completo», `openspec/specs/azure-devops-adapter/spec.md:732-750`) y RF-INT-28 (`openspec/specs/integration-plugins/spec.md:866-871`); la ayuda del verbo también (`internal/cli/integrations_summary.go:27-31`) y el manual (`docs/manual-de-inicio.md:561`).
- ¿Dónde más? `System.Description` solo se escribe en `summary.go`; `tasks.go` la pone al crear una Task nueva (sin texto previo que perder).
- Saneado de HTML de Azure DevOps: no hay documentación oficial; se da por hecho que quita los comentarios HTML (`<!-- -->`) y atributos como `id`, `class` o `data-*`. Por eso el delimitador es texto visible con dos marcas ASCII, `[axiom:resumen:inicio]` y `[axiom:resumen:fin]`, en párrafos propios sin atributos (las etiquetas `p` y `strong` que ya admite RF-INT-29).
- Decisión del triaje (sección delimitada, conservar el resto): válida.

### H-56 · etiquetas `req:` que no se quitan

- Causa confirmada en el código: `summary.go:84-87` envía el conjunto final con `op: add` sobre `/fields/System.Tags`.
- Documentación oficial (`wit/work-items/update`): el ejemplo «Add a tag» envía `add` con `Tag1; Tag2` y la respuesta trae `Tag0; Tag1; Tag2`, es decir, `add` añade a las existentes; el ejemplo «Update a tag» envía `replace` y la respuesta trae solo las enviadas. Con lo observado en F6 (la etiqueta `req:prov:PRB:1` sigue puesta tras `removed`), la hipótesis queda confirmada: `add` fusiona y no retira.
- El simulador sustituye siempre el campo (`adotest/workitems.go:291-311`, `add` y `replace` iguales), por eso la prueba «se retiran las obsoletas» (RF-ADO-24) pasa.
- ¿Dónde más? `linkback.go:56` también usa `add` con el conjunto completo, pero solo añade una etiqueta: con fusión el resultado es el mismo. `tasks.go:380` pone la marca al crear una Task nueva. Ningún otro sitio retira etiquetas.
- Decisión del triaje (corregir en P3, reproducir antes): confirmada por la documentación y F6. Se corrige con `replace` cuando el work item ya tiene etiquetas; sin etiquetas se mantiene `add`, que en ese caso equivale a fijar.

## Decisiones

- **H-48.** `request.apiVersion` opcional; `connectionData` usa `connectionDataAPIVersion = "7.1-preview"`. El resto sigue en `APIVersion = "7.1"`. `adotest` rechaza con HTTP 400 (`VssInvalidPreviewVersionException`) cualquier `api-version` sin `-preview` en las rutas en preview (hoy, `_apis/connectionData`).
- **H-53.** Bloque: `<p>[axiom:resumen:inicio] <strong>Resumen de Axiom</strong>: Axiom reescribe este bloque en cada resumen; escribe fuera de él.</p>` + resumen + `<p>[axiom:resumen:fin]</p>`.
  - Sin marcas: descripción vacía → solo el bloque; descripción con texto → el texto original intacto y el bloque debajo.
  - Con una marca de inicio y una de fin, en orden: se sustituye lo que hay entre ellas, más las etiquetas de apertura que preceden a la de inicio y las de cierre que siguen a la de fin, emparejadas (no se come texto del PO aunque el saneado reordene las etiquetas).
  - Marcas incompletas, repetidas o desordenadas: no se toca la descripción y se avisa con `summary_block_damaged`; las etiquetas se sincronizan igualmente.
  - Idempotencia: si la descripción resultante es idéntica a la actual, no hay escritura.
- **H-56.** `replace /fields/System.Tags` si el work item ya tiene etiquetas; `add` si no tiene ninguna. `adotest` fusiona en `add` (sin duplicados, sin distinguir mayúsculas) y sustituye en `replace`.

## Alcance autorizado

- `internal/integrations/azuredevops` (`client.go`, `identity.go`, `summary.go`) y `internal/integrations/azuredevops/adotest` (`server.go`, `workitems.go`), con sus pruebas.
- `internal/cli/integrations_summary.go` (ayuda) y sus pruebas, `docs/manual-de-inicio.md`.
- Spec viva por `axiom archive integrate --odd ado-servicio-real`: `azure-devops-adapter` (RF-ADO-03, RF-ADO-23, RF-ADO-24) e `integration-plugins` (RF-INT-28).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con la prueba en RED observada antes de cada corrección porque lo pide el plan. Ejecutor: `go test ./internal/integrations/azuredevops/... -run '<pruebas>'` y, en `internal/cli`, `-run` con las pruebas de `summary push`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para las tres (unidades de menos de ~150 líneas cada una, sin escritor delegado).

- [x] **T1 · H-48** `connectionData` con `7.1-preview`; `adotest` rechaza la versión sin preview. RED: `TestResolveIdentityFromConnectionData…` contra el simulador endurecido.
- [x] **T2 · H-56** `replace` de `System.Tags`; `adotest` fusiona en `add`. RED: `TestUpdateSummaryWritesOnceKeepsForeignTagsAndReportsTheDiff` con el simulador que fusiona.
- [x] **T3 · H-53** bloque «Resumen de Axiom»; `adotest` sanea la descripción (quita comentarios y atributos). RED: dos `summary push` sobre una descripción del PO.
- [x] **T4 · Cierre** `axiom archive integrate --odd ado-servicio-real` y registro de commits.

## Criterios de aceptación

- `connect` sin `--user` contra `adotest` resuelve por `connectionData` y la petición lleva `api-version=7.1-preview`; con `7.1` el simulador responde 400.
- Dos `summary push` seguidos sobre un WI con descripción del PO dejan el texto del PO intacto y un solo bloque «Resumen de Axiom» con el último resumen.
- Una etiqueta `req:` retirada desaparece del WI en el simulador que fusiona `add`.

## Spec viva

RF-ADO-03 admite la versión preview de `connectionData` (H-48); RF-ADO-24 fija las etiquetas con `replace` (H-56); RF-ADO-23 y RF-INT-28 escriben el resumen en un bloque delimitado y conservan la descripción del PO (H-53).

### Capacidad: azure-devops-adapter

```openspec
## MODIFIED Requirements

### Requirement: Cliente REST con Autenticación, Versión y Timeout (RF-ADO-03)

El cliente REST DEBE tener un único punto de salida HTTP que concentre autenticación, timeout, espera, reintentos y saneado de errores. Toda petición DEBE llevar `api-version=7.1`, salvo `GET _apis/connectionData`, que Azure DevOps solo sirve en preview y DEBE llevar `api-version=7.1-preview`; además DEBE llevar autenticación `Basic` con `:{PAT}` en base64 y un timeout propio por petición. El cliente DEBE respetar la cancelación del `ctx` en cualquier espera, incluida la de reintentos. La URL base y el `*http.Client` DEBEN poder inyectarse para las pruebas. El doble de pruebas DEBE responder HTTP 400 a una petición a `connectionData` cuya `api-version` no sea preview, como el servicio real.

#### Scenario: Versión y autenticación en toda petición
- **DADO** un servidor `httptest` que registra las peticiones y un PAT conocido
- **CUANDO** el cliente realiza una lectura
- **ENTONCES** la petición lleva el parámetro `api-version=7.1`
- **Y** lleva la cabecera `Authorization: Basic` con el base64 de `:{PAT}`

#### Scenario: `connectionData` en preview
- **DADO** un doble que rechaza con 400 `connectionData` pedido con `api-version=7.1`
- **CUANDO** se resuelve la identidad sin `--user`
- **ENTONCES** la petición lleva `api-version=7.1-preview` y la identidad sale de `connectionData`

#### Scenario: Timeout por petición
- **DADO** un servidor que no responde dentro del timeout configurado
- **CUANDO** el cliente realiza una lectura
- **ENTONCES** la petición termina con un error de red tipado tras vencer el timeout
- **Y** el error no contiene el PAT

#### Scenario: Cancelación durante una espera
- **DADO** un servidor que responde 429 con `Retry-After` de 30 segundos y un reloj sustituible
- **CUANDO** se cancela el `ctx` durante la espera
- **ENTONCES** el cliente devuelve el error de cancelación sin enviar más peticiones

#### Scenario: Organización con caracteres reservados
- **DADO** una organización cuyo nombre contiene `/` o `?`
- **CUANDO** se construye la URL base
- **ENTONCES** el nombre se escapa y la petición no sale de `dev.azure.com/{organization}`

### Requirement: Sustitución Idempotente de `System.Description` (RF-ADO-23)

El adaptador DEBE escribir el HTML recibido en un bloque «Resumen de Axiom» de `System.Description`, mediante `PATCH` bajo RF-ADO-07, y conservar el resto de la descripción. El bloque DEBE empezar por un párrafo que contiene la marca de texto visible `[axiom:resumen:inicio]` y terminar por un párrafo con la marca `[axiom:resumen:fin]`, sin comentarios HTML ni atributos, porque Azure DevOps sanea el HTML al guardarlo. Sin marcas en la descripción, el bloque DEBE ir solo si la descripción está vacía, o detrás del texto existente, sin alterarlo, si no lo está. Con una marca de inicio y una de fin, en ese orden, DEBE sustituir lo que va de una a otra junto con las etiquetas de apertura que preceden inmediatamente a la de inicio y las de cierre que siguen inmediatamente a la de fin, emparejadas, sin tocar el texto que las rodea. Con las marcas incompletas, repetidas o desordenadas NO DEBE modificar la descripción y DEBE devolver el aviso tipado `summary_block_damaged`, que no impide sincronizar las etiquetas. Si la descripción resultante es idéntica byte a byte a la actual, y no hay etiquetas que cambiar, NO DEBE enviar ninguna petición de escritura. El adaptador NO DEBE modificar `System.Title` ni ningún otro campo del WI de origen. El doble de pruebas DEBE guardar la descripción saneada, sin comentarios ni atributos `id`, `class` o `data-*`.

#### Scenario: Primera escritura sobre la descripción del PO
- **DADO** un WI con la descripción `<p>texto del PO</p>` y sin marcas
- **CUANDO** el adaptador escribe el resumen `<p>x</p>`
- **ENTONCES** el `PATCH` empieza por `test /rev` y la descripción pasa a ser `<p>texto del PO</p>` seguido del bloque con `<p>x</p>`

#### Scenario: Reescritura solo del bloque
- **DADO** un WI con el texto del PO y un bloque «Resumen de Axiom» anterior
- **CUANDO** el adaptador escribe un resumen distinto
- **ENTONCES** el texto del PO no cambia y la descripción tiene un solo bloque, con el resumen nuevo

#### Scenario: Bloque reorganizado por el saneado
- **DADO** una descripción cuyo bloque quedó anidado en otros elementos, con texto del PO antes y después
- **CUANDO** el adaptador escribe el resumen
- **ENTONCES** se sustituye el bloque con su envoltorio y el texto del PO de antes y de después se conserva

#### Scenario: Marcas dañadas
- **DADO** una descripción con la marca de inicio y sin la de fin
- **CUANDO** el adaptador escribe el resumen
- **ENTONCES** la descripción no cambia, devuelve el aviso `summary_block_damaged` y las etiquetas se sincronizan

#### Scenario: Sin cambios no hay escritura
- **DADO** un WI cuya descripción ya tiene el bloque con exactamente el HTML recibido
- **CUANDO** el adaptador lo escribe de nuevo
- **ENTONCES** el servidor no recibe ninguna petición de escritura

#### Scenario: Solo se toca la descripción
- **DADO** un WI con título, estado y asignado
- **CUANDO** el adaptador escribe el resumen
- **ENTONCES** el `PATCH` no contiene operaciones sobre `System.Title`, `System.State` ni `System.AssignedTo`

### Requirement: Etiquetas de IDs Funcionales como Conjunto Idempotente (RF-ADO-24)

El adaptador DEBE sincronizar los IDs funcionales de la spec en `System.Tags` con una etiqueta por ID: el prefijo configurado (`req_tag_prefix`, por defecto `req:`) seguido del ID. Sincronizar DEBE: añadir las etiquetas con ese prefijo que falten, retirar las que tengan ese prefijo y ya no correspondan, y conservar sin tocar las demás, incluidas `axiom:<cambio>` y las marcas `axiom-task:*`. Todo DEBE ir en una sola modificación con `test /rev`, y la misma modificación PUEDE llevar la descripción. Como `add` sobre `System.Tags` añade a las etiquetas existentes y no retira ninguna, si el WI ya tiene etiquetas el conjunto final DEBE enviarse con la operación `replace`; si no tiene ninguna, PUEDE enviarse con `add`. El doble de pruebas DEBE fusionar las etiquetas en `add` y fijarlas en `replace`, como el servicio real. Una etiqueta DEBE tener como máximo 400 caracteres y no contener `,` ni `;`. Si el número de IDs supera el tope configurado (`req_tag_max`) o si el total de etiquetas del WI resultante superara 100, el adaptador NO DEBE enviar ninguna etiqueta de ID (ni siquiera parcialmente) y DEBE devolver el aviso tipado `req_tags_over_limit`, que no impide actualizar la descripción. Si el conjunto resultante es idéntico al actual, NO DEBE enviar escritura. La comparación de etiquetas es sensible a mayúsculas.

#### Scenario: Primera sincronización
- **DADO** un WI con la etiqueta `axiom:x` y los IDs funcionales `A` y `B`
- **CUANDO** el adaptador sincroniza con el prefijo por defecto
- **ENTONCES** las etiquetas finales son `axiom:x`, `req:A` y `req:B`

#### Scenario: Se retiran las obsoletas y se conservan las ajenas
- **DADO** un WI con las etiquetas `axiom:x`, `urgente`, `req:A` y `req:OLD`
- **CUANDO** el adaptador sincroniza con los IDs `A` y `B`
- **ENTONCES** las etiquetas finales son `axiom:x`, `urgente`, `req:A` y `req:B`

#### Scenario: Con etiquetas previas el conjunto se fija con `replace`
- **DADO** un doble que fusiona `add` sobre `System.Tags` y un WI con las etiquetas `equipo` y `req:prov:X:1`
- **CUANDO** el adaptador sincroniza con el ID `A`
- **ENTONCES** el `PATCH` lleva `replace` sobre `System.Tags` y las etiquetas finales son `equipo` y `req:A`

#### Scenario: Repetir no escribe
- **DADO** un WI cuyas etiquetas de ID ya coinciden con el conjunto
- **CUANDO** el adaptador sincroniza de nuevo con el mismo conjunto
- **ENTONCES** el servidor no recibe ninguna petición de escritura

#### Scenario: Se supera el tope configurado
- **DADO** `req_tag_max` igual a 2 y tres IDs funcionales
- **CUANDO** el adaptador sincroniza
- **ENTONCES** no se envía ninguna etiqueta de ID y devuelve el aviso `req_tags_over_limit`
- **Y** la descripción se actualiza igualmente

#### Scenario: Se superaría el límite de 100 etiquetas del WI
- **DADO** un WI con 98 etiquetas y 5 IDs nuevos con un tope configurado mayor
- **CUANDO** el adaptador sincroniza
- **ENTONCES** no se envía ninguna etiqueta de ID y devuelve `req_tags_over_limit`

#### Scenario: Prefijo configurado
- **DADO** `req_tag_prefix` igual a `rf-`
- **CUANDO** el adaptador sincroniza el ID `A`
- **ENTONCES** la etiqueta es `rf-A` y no se retiran las etiquetas con el prefijo `req:` ajenas a la configuración

#### Scenario: Conflicto de `rev` al sincronizar
- **DADO** un servidor que rechaza el `test /rev` por una modificación concurrente
- **CUANDO** el adaptador sincroniza
- **ENTONCES** relee el WI y reintenta como máximo 3 veces, igual que el enlace de vuelta de RF-ADO-19
- **Y** si el conflicto persiste devuelve `ErrRevConflict`
```

### Capacidad: integration-plugins

```openspec
## MODIFIED Requirements

### Requirement: Verbo `axiom integrations summary push` (RF-INT-28)

`axiom integrations summary push --change <cambio>` DEBE escribir el resumen HTML de la spec del cambio (renderizador del requisito siguiente) en el bloque «Resumen de Axiom» de `System.Description` del WI de origen, conservando el resto de la descripción (RF-ADO-23), y sincronizar las etiquetas de IDs funcionales (etiquetas con el prefijo configurado, una por ID) en una sola escritura, sin tocar `integrations.yaml`. Los IDs funcionales DEBEN extraerse de los títulos `### Requirement:` de las deltas del cambio: con provisionales antes de archivar y definitivos tras archivar. Sobre la carpeta archivada del cambio DEBE leer los IDs definitivos de la propia carpeta (sus deltas reescritas y su `ids.yaml`) y NO DEBE emitir ningún identificador provisional; si queda alguno sin resolver DEBE rechazar con `provisional_ids_unresolved`. Si el bloque y las etiquetas no cambian respecto del tracker, DEBE terminar con código 0 sin ninguna escritura. Un tope de etiquetas superado DEBE terminar con código 0, con la descripción actualizada y el aviso tipado `req_tags_over_limit` en la salida. Unas marcas del bloque dañadas DEBEN terminar con código 0, sin cambiar la descripción y con el aviso tipado `summary_block_damaged`. Un cambio sin ninguna delta de spec DEBE rechazarse con `artifact_missing`. NO DEBE modificar ningún otro campo del WI.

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
```

## Verificación en F7

Con el usuario, en Azure DevOps real:

1. `axiom integrations connect` sin `--user`: resuelve la identidad por `connectionData` (origen `connection_data`).
2. `summary push` dos veces sobre un work item con descripción del PO: el texto del PO sigue arriba y hay un solo bloque «Resumen de Axiom»; la segunda vez, si nada cambió, `wrote: false` (si el servicio reescribe el HTML del bloque, cada push escribe de nuevo: anotarlo).
3. Un `req:` retirado desaparece de las etiquetas, y retirar la última etiqueta del WI (`replace` con valor vacío) la deja sin etiquetas.
4. Comprobar el texto real del 400 de `connectionData` con `api-version=7.1` y qué quita el saneado de la descripción (comentarios, atributos).

## Candidatos a hallazgo

- **Idempotencia del resumen frente al saneado.** `summary push` compara byte a byte la descripción que calcula con la guardada. Si Azure DevOps reescribe el HTML del bloque al guardarlo (normaliza etiquetas o entidades), cada `summary push` escribirá de nuevo aunque nada cambie: no destruye nada, pero añade revisiones al WI. Se comprueba en F7 (punto 2); si pasa, la comparación debería hacerse sobre el texto del bloque y no sobre los bytes.

## Progreso

- Exploración hecha; worktree creado.
- T1 (H-48): `8c4dda064`. RED: `TestResolveIdentityFromConnectionDataDoesNotQueryMembers` y `TestResolveIdentityFallsBackToTheProviderDisplayName` fallaban con el 400 de preview del doble; GREEN con `7.1-preview`. Nueva: `TestAdotestRejectsConnectionDataWithoutPreviewVersion`. `internal/cli` (pruebas de `integrations_ports_test.go`): ok.
- T2 (H-56): `aaca388e8`. RED: cuatro pruebas de `UpdateSummary` dejaban la etiqueta retirada (`req:RF-A-9`) con el doble que fusiona `add`; GREEN con `replace`. Nuevas: `TestUpdateSummaryReplacesExistingTagsAndAddsWhenThereAreNone`, `TestAdotestTagsAddMergesAndReplaceSets`. `internal/cli` (pruebas de `integrations_summary_test.go`): ok.
- T3 (H-53): `e2082932f`. RED: `TestUpdateSummaryKeepsThePODescriptionAcrossTwoPushes`, `…ReplacesARewrappedBlockOnly` y `…WithDamagedMarkersKeepsTheDescriptionAndWarns` fallaban con la sustitución completa; GREEN con el bloque. Nuevas también: `TestUpdateSummaryOnAnEmptyDescriptionWritesOnlyTheBlock`, `TestAdotestSanitizesTheDescription`; `TestIntegrationsSummaryPushKeepsAHandWrittenDescription` sustituye a la que exigía borrar el texto manual. Ayuda del verbo y manual actualizados.
- T4: `axiom archive integrate --odd ado-servicio-real` compone `azure-devops-adapter` y `integration-plugins` (MODIFIED RF-ADO-03, RF-ADO-23, RF-ADO-24 y RF-INT-28), en el commit de cierre.
- Comprobaciones: `go test ./internal/integrations/azuredevops/...` ok; `go vet` del paquete ok; `gofmt -l` vacío.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr ado-servicio-real -Lane odd`.
