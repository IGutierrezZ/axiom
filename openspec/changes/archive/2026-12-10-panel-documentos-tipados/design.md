# Diseño: panel de documentos tipados y avance de la adopción (H-95, visualización)

## Enfoque técnico

El cambio es aditivo y de solo lectura, y sigue el diseño aprobado `DISENO-H95.md` (§2 «Panel», §4 `adopt status`, §5 fila 3): `internal/livingdoc` sigue siendo la única superficie de lectura de la spec viva e `internal/dashboard` solo la expone y la pinta.

1. **Documentos tipados en `internal/livingdoc`.** Un fichero nuevo, `internal/livingdoc/typed.go`, lee los `<tipo>.md` de la lista cerrada (`workspace.SpecDocumentTypes()`) con `openspecdoc.ParseEntries`. El indexador recibe los tipos activados igual que hoy recibe el patrón de identificadores: `Service.indexerFor(loc)` los toma de `loc.Declarations.SDD.SpecDocuments` (la `Location` que ya resuelve `workspace.Locate`, `service.go:50`) y los fija con un clon del indexador (`WithSpecDocuments`, gemelo de `WithPattern`). Ni `ScanSpecs` ni `GetSpecDetail` cambian de firma, ni lo hacen sus consumidores (`internal/dashboard/service.go:895-902` y `cmd/axiom/main.go:1583-1654`). Sin tipos activados, el código nuevo no se ejecuta: no hay ninguna lectura ni ningún `os.Stat` de un `<tipo>.md`, ni avisos nuevos, y el JSON no cambia, porque los campos nuevos llevan `omitempty` (prov:LDO:1).
2. **Capacidades sin `spec.md`.** Tras el recorrido actual de `spec.md`, que no se toca, `ScanSpecs` recorre los subdirectorios de primer nivel de `<planning home>/specs` y añade los documentos tipados activados: a la entrada de su `spec.md` si existe, o a una entrada nueva sin requisitos si no existe (prov:LDO:2). `GetSpecDetail` deja de responder con error cuando falta `spec.md` y hay documentos tipados activados (prov:LDO:2, RF-LDO-10).
3. **Avance de la adopción.** Es una ruta nueva de solo lectura, `GET /api/archive/adoption`. Su handler, en un fichero nuevo, llama a un método nuevo, también en un fichero nuevo, que resuelve con `workspace.Locate` y llama a `adoption.AdoptionStatus` sin pasar por la CLI. El DTO es `adoption.Status` tal cual (esquema `axiom.openspec-adoption-status/v1`), sin configuración (prov:LDO:4). Las rutas de `technical_context` que el recorrido del legado excluye se obtienen con un método nuevo de `workspace.TechnicalContextConfig`, que sustituye a la función privada `internal/cli/archive_adopt.go:485` en sus cuatro llamantes.
4. **Trinquete de tamaño.** Los handlers de specs salen de `server.go` a `internal/dashboard/server_archive.go` (patrón `server_skills.go`, `server_marks.go`). `server.go` gana una sola línea, la del registro de la ruta, y pierde 33, así que encoge y su línea base se baja a mano en el mismo commit. `service.go` y `types.go` no se tocan.
5. **Vista.** La lógica de presentación pura va en un módulo nuevo, `assets/js/core/livingspec.js`, probado con `node --test`. `screens/livingdoc.js` solo la pinta: documentos y entradas en la lista y en el visor, y un `<details>` plegado en `#view-specs` que pide el avance solo al abrirse (prov:LDO:5, prov:LDO:6, RF-LDO-11).

## Decisiones de arquitectura

### Decisión 1: los tipos activados llegan al indexador por un clon, como el patrón

**Elección**: añadir a `Indexer` el campo privado `specDocuments []string` y el método `(*Indexer).WithSpecDocuments(types []string) *Indexer`, que devuelve una copia (mismo patrón que `WithPattern`, `indexer.go:36-40`). `Service.indexerFor(loc)` lo aplica siempre, también en la rama que degrada el patrón, con `loc.Declarations.SDD.SpecDocuments` o `nil` si `loc.Declarations.SDD == nil`. Un bloque `sdd:` inválido deja `SDD` a `nil` y, por tanto, sin documentos tipados; el aviso del patrón ya nombra ese bloque (RF-RID-08).
**Alternativas consideradas**: (a) un parámetro nuevo en `ScanSpecs(specsRoot, types)`, que rompe la firma y obliga a tocar las pruebas existentes y el benchmark (`catalog_bench_test.go`); (b) variantes `ScanSpecsWithDocuments`/`GetCatalogTyped`, prohibidas por la regla de código muerto (`XForY` deja sin llamantes a la original); (c) leer `axiom.yaml` dentro de `ScanSpecs`, que duplica la resolución que ya hace `workspace.Locate`.
**Motivo**: es el mecanismo que el paquete ya usa para la configuración por workspace, no cambia ninguna firma pública y concentra la decisión de activación en `indexerFor`, el único sitio que ya lee `loc.Declarations`.

### Decisión 2: un modelo aditivo dentro de `LivingSpecEntry`

**Elección**: `LivingSpecEntry` gana `Documents []SpecDocument` con `json:"documents,omitempty"`. Cada `SpecDocument` lleva `type`, `title` (el `Title` de la lista cerrada), `path` (relativa a la raíz del workspace y con `/`, como `openspec/specs/<capacidad>/<tipo>.md`), `entries` (título y línea, sin cuerpo), `last_modified` y `content` (`omitempty`, que solo se rellena en el detalle). `LivingCatalog` no cambia: los totales de documentos y entradas los calcula la vista.
**Alternativas consideradas**: (a) devolver los documentos del detalle como tercer valor de `GetSpecDetail` o como clave nueva junto a `entry` y `content`, lo que cambiaría la firma usada por `cmd/axiom/main.go` e `internal/dashboard`, y además `server.go`/`service.go`; (b) subrutas `/api/archive/specs/{domain}/{tipo}`, que chocan con `panelName`, el cual valida un solo componente (RF-WEB-51); (c) un campo `enabled` para listar también los tipos no activados (la D1 de la exploración), descartado por la propuesta y por la spec (prov:LDO:3).
**Motivo**: con `omitempty`, el JSON sin la clave es idéntico byte a byte salvo `last_sync`, que ya cambia en cada lectura. La respuesta del detalle (`{entry, content}`) se conserva y el Markdown de cada documento llega en `entry.documents[].content`, como pide RF-LDO-10. La ruta relativa en `path` cumple prov:LDO:1 («su ruta relativa») sin cambiar `file_path` de `spec.md`, que sigue absoluta.

### Decisión 3: recorrido de documentos tipados separado y solo de primer nivel

**Elección**: el `filepath.WalkDir` actual de `spec.md` (`indexer.go:54-77`) queda intacto. Solo con tipos activados, `ScanSpecs` llama a `idx.attachTypedDocuments(specsRoot, catalog)` antes de ordenar. Esa función recorre con `os.ReadDir(specsRoot)` los subdirectorios de primer nivel (`openspec/specs/<capacidad>/`, la forma de RF-SPD-02). Para cada uno, `readTypedDocuments` recorre la lista cerrada en su orden canónico:

| Situación de `<capacidad>/<tipo>.md` | Resultado |
|---|---|
| No existe | Nada: ni documento ni aviso |
| Existe y el tipo no está activado | No se lee (solo se mira si existe) ni se lista; aviso que nombra `openspec/specs/<capacidad>/<tipo>.md` y `sdd.spec_documents` |
| Existe, está activado y no se puede leer, o es un directorio | No se lista; aviso que nombra el fichero (RF-LDO-03) |
| Existe, está activado y se lee | Se lista con sus entradas (`openspecdoc.ParseEntries`), aunque no tenga ninguna |
| Un `.md` fuera de la lista cerrada | Nunca se mira: el recorrido parte de la lista cerrada, no del directorio |

Los documentos se adjuntan a la entrada cuyo `FilePath` es `<specsRoot>/<capacidad>/spec.md`. Si no hay ninguna, se crea una entrada nueva: `Domain` y `Title` iguales al nombre del directorio, `Description` y `FilePath` vacíos, `Requirements` vacío pero no nulo, `TotalScenarios` 0 y `LastModified` igual a la modificación más reciente de sus documentos. Una capacidad sin documentos listables no crea entrada. Los avisos salen en orden determinista (capacidad y tipo canónico) y se suman a los del escaneo, que `GetCatalog` ya vuelca en `Warnings` (`service.go:97`).
**Alternativas consideradas**: (a) ampliar el `WalkDir` recursivo para reconocer `<tipo>.md` a cualquier profundidad, lo que crea capacidades fantasma con nombres de subdirectorio y mezcla dos reglas en un solo callback; (b) reconstruir `ScanSpecs` alrededor de un recorrido por capacidad, que pone en riesgo la igualdad del catálogo actual (RF-LDO-03, prov:LDO:1).
**Motivo**: aislar la novedad detrás de `len(idx.specDocuments) > 0` garantiza por construcción que, sin la clave, el catálogo es el de hoy, y limita lo que hay que probar al recorrido nuevo.

### Decisión 4: el detalle sin `spec.md` cae a los documentos tipados solo con `ErrNotExist`

**Elección**: `GetSpecDetail` sigue validando el dominio con `pathsafe.Join` (`service.go:116`). Calcula `indexerFor(loc)` antes de leer y lee `spec.md`:
- si `spec.md` se lee, la entrada sale de `ParseSpecContent`, como hoy;
- si el error no es `fs.ErrNotExist`, devuelve el mismo error de hoy;
- si es `fs.ErrNotExist`, llama a `readTypedDocuments(domainDir, domain, true)`: con documentos, construye la entrada de una capacidad sin `spec.md` y `content` vacío; sin ellos, devuelve exactamente el error de hoy (`especificación viva para dominio '%s' no encontrada: %w`), que el handler convierte en 404 (`nameErrorStatus`).

Con `spec.md` presente, se adjuntan los documentos con su `content`. Los avisos de lectura del detalle se descartan, igual que hoy se descartan los de `ParseSpecContent` (`service.go:130`). Solo se abren rutas `<domainDir>/<tipo>.md` con `<tipo>` tomado de la lista cerrada, nunca de la petición.
**Alternativas consideradas**: caer a los documentos ante cualquier error de lectura de `spec.md`, lo que ocultaría un fallo real (permisos) tras un detalle parcial.
**Motivo**: cumple prov:LDO:2 y el escenario «Nombre de capacidad con más de un componente» de RF-LDO-10 sin cambiar el contrato de error existente.

### Decisión 5: un único cálculo de las rutas de contexto técnico, promovido a `workspace`

**Elección**: método nuevo `func (c *TechnicalContextConfig) DeclaredPaths() []string` en `internal/workspace/declarations.go`, junto al tipo. Admite receptor `nil` y conserva el orden actual: `maintained` y luego `reference`; en cada modo, `paths` y luego `entry`. Sustituye a `technicalContextPaths` en sus cuatro llamantes de producción (`internal/cli/archive_adopt.go:236`, `internal/cli/archive_adopt_status.go:25`, `internal/cli/legacy_ids.go:22` y `:49`), y la función privada se borra en el mismo commit. El quinto llamante es el servicio de avance del panel.
**Alternativas consideradas**: (a) duplicar las 13 líneas en `internal/dashboard`, con lo que las exclusiones de `scan`/`status` de la CLI y las del panel podrían divergir y el panel daría un avance distinto de `axiom archive adopt status`; (b) exportar la función desde `internal/cli`, cuando el panel no debe importar la capa de órdenes.
**Motivo**: un solo lugar para la regla, sin código muerto (la función antigua desaparece y la nueva tiene cinco llamantes de producción) y sin cambio de comportamiento en la CLI.

### Decisión 6: avance de adopción sin puerto, sin caché y sin estado en `Service`

**Elección**: método `func (s *Service) GetAdoptionStatus() (adoption.Status, error)` en el fichero nuevo `internal/dashboard/service_adoption.go`. Hace `workspace.Locate(s.getRootPath())`, que sigue el puntero `.axiom-workspace` en multirepo (RF-WEB-62). Arma `adoption.StatusOptions{ContextPaths: loc.Declarations.TechnicalContext.DeclaredPaths(), LegacySources: <sdd.legacy_sources si SDD != nil>}` y devuelve `adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)`, la misma llamada que `runArchiveAdoptStatus`. Como en la CLI, no exige un `axiom.yaml` efectivo: sin él, el resultado es el estado vacío.
**Alternativas consideradas**: (a) un puerto inyectable como `gates_port.go`, que añade un campo a `Service` (`service.go` está en su línea base) para envolver una función pura sin efectos ni red; (b) incluir el avance en `GET /api/archive/specs` (B2 de la exploración), que recorrería el legado con cada carga y cada sondeo, en contra de prov:LDO:5 y de H-96; (c) una caché con TTL, fuera de alcance según la propuesta.
**Motivo**: la función de dominio ya es de solo lectura y determinista, y las pruebas la ejercitan con workspaces reales en `t.TempDir()`. El coste lo acota la carga bajo demanda.

### Decisión 7: los handlers de `/api/archive/*` en `server_archive.go`, y la ruta registrada en `server.go`

**Elección**: se mueven `handleArchiveSpecs` y `handleArchiveSpecDetail` (`server.go:847-879`, la línea en blanco que los precede y 32 líneas de código) sin cambiar su cuerpo a `internal/dashboard/server_archive.go`, junto al nuevo `handleArchiveAdoption`:
- solo admite `GET`; con otro método responde 405 `Método no permitido`;
- si `GetAdoptionStatus` falla, responde `s.respondError(w, 500, "adoption_status_unreadable", err)`: mensaje fijo y causa en `ui.log` (RF-WEB-57);
- si no, responde 200 con `respondJSON` del `adoption.Status`, cuyas listas vienen como `[]` y nunca `null`.

La línea `s.mux.HandleFunc("/api/archive/adoption", s.handleArchiveAdoption)` va en `registerRoutes` tras las dos de specs, porque el canario lee las rutas solo de `server.go` (`secrets_canary_test.go:107-129`). `server.go` pasa de 1222 a 1190 líneas (1222 − 33 + 1). La entrada `internal/dashboard/server.go	1222` de `.size-baseline.txt` se baja a mano en el mismo commit al valor que dé `wc -l internal/dashboard/server.go`, que debe ser 1190 si el movimiento es exacto. `strings` y `errors` siguen en uso en `server.go` (`nameErrorStatus` se queda). No se toca ninguna función de la línea base (`Service.inspectIncrement` está en `service.go`, que no cambia).
**Alternativas consideradas**: (a) registrar la ruta en otro fichero, lo que el canario no vería y la guarda `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` no podría clasificar; (b) subir la línea base de `server.go`, que contradice el trinquete y la propuesta; (c) regenerar la línea base con `AXIOM_SIZE_BASELINE=update`, que no es posible sin `go test` local.
**Motivo**: sigue el patrón existente de `server_<área>.go`, deja la ruta visible para el canario y encoge `server.go`.

### Decisión 8: clasificación de seguridad de la ruta nueva

**Elección**: `"/api/archive/adoption": "/api/archive/adoption"` en `coveredRoutes` (`secrets_canary_test.go:26-42`). Es un `GET` de solo lectura que pasa por `workspace.Locate` (lee `axiom.yaml`) y devuelve un DTO sin configuración, así que el canario debe recorrerlo de verdad y comprobar que su cuerpo no contiene ningún secreto, no limitarse a excluirlo con un motivo. En la cadena de seguridad no cambia nada: la ruta cae en `/api/`, así que `needsSession` (`session.go:337-348`) exige sesión por defecto (RF-WEB-47), y le aplican `withHeaders` (CSP, Host y Origin) y `withMinVersion` como a cualquier otra.
**Alternativas consideradas**: `excludedRoutes` con un motivo, más débil, porque la ruta sí lee la configuración del proyecto.
**Motivo**: prov:LDO:4 («NO DEBE incluir… el bloque `integrations:`») queda cubierto por el canario existente sin escribir una prueba nueva para ello.

### Decisión 9: la vista pide el avance cada vez que se abre el panel

**Elección**: en `index.html`, dentro de `#view-specs`, entre `#specs-notice` y `.kn-layout`, se añade `<details id="specs-adoption" class="kn-adoption">` con `<summary>Avance de la adopción</summary>` y un cuerpo `#specs-adoption-body`. Se pinta plegado y no ejecuta ninguna petición al montarse. `initLivingDocs` registra un escuchador `toggle` (sin manejadores en línea: CSP `script-src 'self'`) que, solo cuando `open` es verdadero, llama a `loadAdoption()`:
- pinta `stateLoading` y hace `api('/api/archive/adoption')`;
- descarta las respuestas obsoletas con un token, como `loadDetail`;
- pinta el resultado de `adoptionView(...)` o, si la petición falla, `stateError` dentro del panel.

`loadLivingDocs()` (llamada por `loadAllData` y «Actualizar») no toca el panel. `core/overview.js` (`POLLED_SOURCES`) no incluye la ruta.
**Alternativas consideradas**: (a) cargar el avance solo la primera vez que se abre y ofrecer un botón para volver a leerlo, que añade un control, estado guardado y datos obsoletos tras cambiar de proyecto; (b) una ruta propia de la SPA `#/adopcion`, fuera de alcance según la propuesta (RF-WEB-07).
**Motivo**: una petición por apertura cumple prov:LDO:5 («una única petición» al abrir y ninguna antes), evita datos obsoletos tras `SwitchWorkspace` y no necesita caché. El coste solo se paga cuando la persona lo pide.

### Decisión 10: lógica de presentación pura en `core/livingspec.js`

**Elección**: un módulo nuevo sin DOM, que importa solo `core/format.js` (`plural`, `formatNumber`):
- `specDocuments(entry)` normaliza `entry.documents` a `[{type, title, path, entries:[{title, line}], content}]`, con `[]` si falta;
- `catalogDocumentTotals(catalog)` da `{documents, entries}` para el resumen;
- `domainMetaParts(spec)` da las piezas de la línea de cada capacidad («N requisitos», «M escenarios» y, solo con documentos, «K documentos», «E entradas»);
- `ADOPTION_STATE_LABELS = {adopted: 'Adoptada', discarded: 'Descartada', pending: 'Pendiente'}`;
- `adoptionView(status)` da `{empty, totals:{adopted, discarded, pending}, documents:[{path, exists, adopted, discarded, pending, units:[{ref, title, state, label, tone, detail}]}], warnings}`.

En `adoptionView`, el `ref` de una unidad es `#<ancla>`, o «fichero entero» si no tiene ancla. El `detail` depende del estado:
- adoptada: el cambio (o «spec viva» si no hay cambio), la capacidad y el requisito o la entrada; con `document`, el tipo de documento (`glosario`…);
- descartada: el cambio y el motivo;
- pendiente: vacío.

El `tone` es `ok`, `muted` o `progress` y nunca `error`, `warn` ni `danger`. Un estado desconocido se presenta neutro con su propio texto.

`screens/livingdoc.js` usa estas funciones:
- en la lista, añade las piezas de `domainMetaParts` a `.kn-domain-meta`;
- en el resumen, añade «K documentos tipados» solo si K > 0;
- en el visor, tras el cuerpo de `spec.md`, añade una sección por documento con título, ruta, lista de entradas y cuerpo (`renderMarkdown(doc.content)` en «Vista», `<pre class="md-raw">` en «Markdown»);
- en una capacidad sin `spec.md` (`content` vacío y con documentos), no muestra «Especificación vacía» y pinta solo los documentos.

Sin documentos, el visor genera el mismo HTML que hoy (RF-LDO-11, «Sin la clave el visor no muestra documentos tipados»). El marcador `renderSpec(content)` se conserva (`knowledge_assets_test.go:125-129`).
**Alternativas consideradas**: la lógica en `screens/livingdoc.js`, que `AGENTS.md:26` prohíbe y que no se puede probar con `node --test`.
**Motivo**: hace verificables, sin navegador, el estado vacío, los recuentos y el requisito de que lo pendiente nunca se presente como fallo (prov:LDO:6).

### Decisión 11: la CLI hereda el catálogo sin cambios de código

**Elección**: `axiom archive list` y `axiom archive show` (`cmd/axiom/main.go:1583-1654`) consumen `GetCatalog`/`GetSpecDetail` y no se modifican. Solo con `sdd.spec_documents` declarada:
- `list` muestra también las capacidades que solo tienen documentos tipados (0 requisitos y 0 escenarios) e imprime los avisos nuevos con `[AVISO]`;
- `show` de una capacidad sin `spec.md` imprime la cabecera con 0 requisitos y un cuerpo vacío, en lugar del error actual.

Sin la clave, nada cambia.
**Alternativas consideradas**: (a) filtrar las capacidades sin `spec.md` en la CLI, que obliga a tocar `cmd/axiom/main.go` (en la línea base: 2045 líneas y `main` con 186); (b) imprimir los documentos en `archive show`, que es un cambio de la CLI fuera de alcance.
**Motivo**: es una consecuencia coherente de que `livingdoc` sea la única superficie y no rompe nada sin la clave. Mostrar los documentos tipados en `archive show` queda como seguimiento (ver «Preguntas abiertas»).

## Flujo de datos

```
GET /api/archive/specs ───→ handleArchiveSpecs (server_archive.go)
                              └→ Service.GetLivingSpecs ─→ livingdoc.Service.GetCatalog
                                   ├→ workspace.Locate(start) ──→ loc.Declarations.SDD.SpecDocuments
                                   ├→ indexerFor(loc) ─→ Indexer.WithPattern(...).WithSpecDocuments(...)
                                   └→ Indexer.ScanSpecs(<planning home>/specs)
                                        ├→ WalkDir: spec.md → ParseSpecFile          (sin cambios)
                                        └→ [solo con tipos] attachTypedDocuments
                                             └→ readTypedDocuments(capacidad) ─→ openspecdoc.ParseEntries
                                                  → Documents[] / avisos → catalog.Warnings

GET /api/archive/specs/{d} → handleArchiveSpecDetail → panelName (1 componente)
                              └→ GetSpecDetail(d): pathsafe.Join → spec.md | ErrNotExist
                                   └→ readTypedDocuments(d, conContenido) → entry.documents[].content
                              ← {entry, content}

GET /api/archive/adoption ─→ handleArchiveAdoption (server_archive.go, solo GET)
                              └→ Service.GetAdoptionStatus (service_adoption.go)
                                   ├→ workspace.Locate(rootPath)   (puntero multirepo, RF-WEB-62)
                                   ├→ TechnicalContextConfig.DeclaredPaths()
                                   └→ adoption.AdoptionStatus(WorkspaceRoot, PlanningHome, opts)
                              ← adoption.Status (axiom.openspec-adoption-status/v1)

SPA #view-specs: loadLivingDocs() ──→ /api/archive/specs        (carga, «Actualizar»)
                 loadDetail(d)    ──→ /api/archive/specs/{d}    (ruta #/specs/<d>)
                 <details toggle open> ─→ /api/archive/adoption (solo al abrir)
                        └→ core/livingspec.js (adoptionView, specDocuments, ...) → HTML
```

## Cambios de ficheros

| Fichero | Acción | Descripción |
|---|---|---|
| `internal/livingdoc/typed.go` | Crear | `SpecDocument`, `EntryMeta`, `(*Indexer).WithSpecDocuments`, `attachTypedDocuments`, `readTypedDocuments`, `typedOnlyEntry` y el texto de los avisos |
| `internal/livingdoc/types.go` | Modificar | `LivingSpecEntry.Documents []SpecDocument` con `json:"documents,omitempty"` |
| `internal/livingdoc/indexer.go` | Modificar | Campo `specDocuments` en `Indexer`; una llamada a `attachTypedDocuments` en `ScanSpecs`, antes de ordenar, solo con tipos |
| `internal/livingdoc/service.go` | Modificar | `indexerFor` aplica `WithSpecDocuments`; `GetSpecDetail` cae a los documentos tipados con `ErrNotExist` y los adjunta con contenido |
| `internal/livingdoc/typed_test.go` | Crear | Pruebas de catálogo y detalle (ver «Estrategia de pruebas») |
| `internal/workspace/declarations.go` | Modificar | `(*TechnicalContextConfig).DeclaredPaths()` |
| `internal/workspace/declarations_paths_test.go` | Crear | Receptor `nil`, orden de modos y de `paths`/`entry` |
| `internal/cli/archive_adopt.go` | Modificar | Usa `DeclaredPaths()`; borra `technicalContextPaths` |
| `internal/cli/archive_adopt_status.go` | Modificar | Usa `DeclaredPaths()` |
| `internal/cli/legacy_ids.go` | Modificar | Usa `DeclaredPaths()` en sus dos llamadas |
| `internal/dashboard/server_archive.go` | Crear | `handleArchiveSpecs` y `handleArchiveSpecDetail` (movidos sin cambios) y `handleArchiveAdoption` |
| `internal/dashboard/service_adoption.go` | Crear | `(*Service).GetAdoptionStatus()` |
| `internal/dashboard/server.go` | Modificar | Pierde los dos handlers (33 líneas) y registra `/api/archive/adoption` (1 línea): 1190 líneas |
| `.size-baseline.txt` | Modificar | `internal/dashboard/server.go` baja de 1222 al valor medido (1190) |
| `internal/dashboard/secrets_canary_test.go` | Modificar | `/api/archive/adoption` en `coveredRoutes` |
| `internal/dashboard/archive_adoption_test.go` | Crear | Pruebas de la ruta de avance y de las rutas de specs con documentos tipados |
| `internal/dashboard/knowledge_assets_test.go` | Modificar | Incluye `js/core/livingspec.js` en las comprobaciones de vocabulario y de clases y colores; añade las comprobaciones de la carga bajo demanda |
| `internal/dashboard/assets/js/core/livingspec.js` | Crear | Lógica pura de documentos y de avance |
| `internal/dashboard/assets/js/screens/livingdoc.js` | Modificar | Pinta documentos y entradas; panel `<details>` con carga al abrir |
| `internal/dashboard/assets/index.html` | Modificar | `<details id="specs-adoption">` en `#view-specs` |
| `internal/dashboard/assets/style.css` | Modificar | Clases `kn-adoption*` y `kn-typed*` con tokens, sin colores fijos |
| `internal/dashboard/jstest/livingspec.test.mjs` | Crear | Pruebas `node --test` de `core/livingspec.js` |
| `internal/dashboard/service.go`, `internal/dashboard/types.go`, `cmd/axiom/main.go`, `internal/adoption/*` | Sin cambios | En su línea base, o fuera de alcance |

## Interfaces y contratos

```go
// internal/livingdoc/typed.go

// SpecDocument es un documento de spec tipado de una capacidad (H-95, RF-SPD-02).
type SpecDocument struct {
	Type         string      `json:"type"`              // nombre de la lista cerrada: glosario, flujos…
	Title        string      `json:"title"`             // workspace.SpecDocumentType.Title
	Path         string      `json:"path"`              // relativa a la raíz del workspace, con '/'
	Entries      []EntryMeta `json:"entries"`           // nunca nil: [] sin entradas
	LastModified time.Time   `json:"last_modified"`
	Content      string      `json:"content,omitempty"` // solo en GetSpecDetail
}

// EntryMeta es una entrada `### <Título>` de un documento tipado, sin su cuerpo.
type EntryMeta struct {
	Title      string `json:"title"`
	LineNumber int    `json:"line_number"`
}

func (idx *Indexer) WithSpecDocuments(types []string) *Indexer

// Privadas:
func (idx *Indexer) attachTypedDocuments(specsRoot string, catalog *LivingCatalog) []string
func (idx *Indexer) readTypedDocuments(specsRoot, domain string, withContent bool) ([]SpecDocument, []string)
```

`readTypedDocuments` devuelve `nil, nil` sin tipos activados, antes de mirar el disco. `Path` se calcula como `filepath.ToSlash(filepath.Rel(filepath.Dir(filepath.Dir(specsRoot)), file))`, es decir, `openspec/specs/<capacidad>/<tipo>.md`, porque `specsRoot = <WorkspaceRoot>/openspec/specs`.

Textos de los avisos, en castellano y con la ruta relativa:
- tipo no activado: ``"`openspec/specs/<c>/<t>.md` es un documento tipado de un tipo que el proyecto no activa en sdd.spec_documents (axiom.yaml): no se lista; añade <t> a sdd.spec_documents o retira el fichero"``;
- ilegible: ``"`openspec/specs/<c>/<t>.md` no se puede leer (<causa>): no se lista"``.

```go
// internal/workspace/declarations.go
// DeclaredPaths devuelve las rutas declaradas en technical_context (paths y entry de
// maintained y de reference, en ese orden); nil con receptor nil.
func (c *TechnicalContextConfig) DeclaredPaths() []string

// internal/dashboard/service_adoption.go
func (s *Service) GetAdoptionStatus() (adoption.Status, error)

// internal/dashboard/server_archive.go
func (s *Server) handleArchiveAdoption(w http.ResponseWriter, r *http.Request)
```

Contratos HTTP:

| Ruta | Método | Éxito | Errores |
|---|---|---|---|
| `/api/archive/specs` | GET | 200 `LivingCatalog`; cada capacidad lleva `documents` solo con tipos activados y documentos presentes | 405; 500 `living_specs_unreadable` (sin cambios) |
| `/api/archive/specs/{d}` | GET | 200 `{entry, content}`; `entry.documents[].content` con el Markdown íntegro | 400 nombre inválido (`panelName`); 404 sin `spec.md` ni documentos activados (sin cambios) |
| `/api/archive/adoption` | GET | 200 `adoption.Status`: `{schema, documents: [], warnings: []}` sin legado | 405 con otro método; 500 `adoption_status_unreadable` (mensaje fijo, causa en `ui.log`) |

```js
// internal/dashboard/assets/js/core/livingspec.js (ESM, sin DOM)
export const ADOPTION_STATE_LABELS;            // { adopted, discarded, pending }
export function specDocuments(entry);          // → [{ type, title, path, entries:[{title,line}], content }]
export function catalogDocumentTotals(catalog);// → { documents, entries }
export function domainMetaParts(spec);         // → ['2 requisitos', '3 escenarios', ('1 documento', '2 entradas')]
export function adoptionView(status);          // → { empty, totals, documents:[{..., units:[{ref,title,state,label,tone,detail}]}], warnings }
```

Textos de la vista. Ninguno puede contener «historial», «cambios en curso», «modificará», «modificara» ni «specs afectadas»; tampoco «error», «fallo» ni «alerta» para lo pendiente:
- resumen del panel: «Avance de la adopción»;
- estado vacío: «No hay documentos del legado: ni `sdd.legacy_sources` los declara, ni los cambios archivados citan ninguno.»;
- nota del panel: «Lo pendiente es avance por hacer, no un fallo. Este panel solo muestra; la adopción se hace con `axiom archive adopt`.»

El panel no incluye ningún botón ni enlace de acción (prov:LDO:6).

## Estrategia de pruebas

Las pruebas Go se ejecutan solo en la CI: en local están prohibidos `go test`, `go build` y `go run`. En local se permiten `gofmt -l`, `go vet` sobre los paquetes tocados y `node --test "internal/dashboard/jstest/*.test.mjs"`. Todos los fixtures son sintéticos, en `t.TempDir()` o `workspacetest.Embedded/Canonical`, sin datos de proyectos reales.

| Capa | Qué se prueba | Cómo |
|---|---|---|
| Unidad, `livingdoc` | Sin la clave y con `proyecto/{spec.md, glosario.md}`, el catálogo es igual (salvo `LastSync`) al de un fixture idéntico sin `glosario.md`; `Warnings` igual; el JSON de la entrada no contiene `"documents"` | `GetCatalog` sobre los dos fixtures y `reflect.DeepEqual` tras igualar `LastSync`; `json.Marshal` |
| Unidad, `livingdoc` | Sin la clave, un `glosario.md` que es un directorio no produce aviso (prueba de que no se mira) | Fixture con `proyecto/glosario.md/` como directorio |
| Unidad, `livingdoc` | `[glosario, flujos]`: `proyecto` con `spec.md`, `glosario.md` (`Cliente`, `Pedido`) y `flujos.md` (`Alta`), con orden canónico, `path` relativa y entradas sin cuerpo | `GetCatalog`; aserciones sobre `Documents` |
| Unidad, `livingdoc` | Capacidad `datos` con solo `glosario.md`: aparece con `Requirements` vacío no nulo y 0 escenarios; el catálogo sigue ordenado por dominio | `GetCatalog` |
| Unidad, `livingdoc` | Tipo activado sin fichero: no hay documento ni aviso; documento sin `### `: `entries` es `[]`; un `### ` dentro de una valla no cuenta | `GetCatalog` |
| Unidad, `livingdoc` | `[glosario]` con `flujos.md` presente: no se lista y hay un aviso con `openspec/specs/proyecto/flujos.md` y `sdd.spec_documents`; `notas.md` no se lista ni avisa | `GetCatalog` |
| Unidad, `livingdoc` | `glosario.md` activado e ilegible (directorio): aviso que lo nombra; el catálogo no falla | `GetCatalog` |
| Unidad, `livingdoc` | Detalle: `datos` con solo glosario da `content == ""` y `documents[0].content` íntegro; `proyecto` con ambos da `content` de `spec.md` y documentos con contenido; sin la clave, `datos` da el error de hoy; `[flujos]` con solo `glosario.md` da error | `GetSpecDetail` |
| Unidad, `livingdoc` | Las pruebas existentes (`livingdoc_test.go`, `indexer_pattern_test.go`, `service_planning_home_test.go`, `spec_detail_path_test.go`) siguen pasando sin cambios | CI |
| Unidad, `workspace` | `DeclaredPaths`: receptor `nil` da `nil`; solo `maintained`; ambos modos en orden y con `entry` tras `paths` | Tabla |
| Unidad, `cli` | La refactorización no cambia el comportamiento de `scan`, `status` ni de los identificadores del legado | Pruebas existentes de `internal/cli` en la CI |
| Integración, `dashboard` | `GET /api/archive/adoption` sin legado: 200, `schema` v1, `"documents":[]` y `"warnings":[]` en el cuerpo crudo | `httptest` sobre `NewServer(NewService(root)).Router()` |
| Integración, `dashboard` | Con `sdd.legacy_sources: [docs/req.md]` (dos secciones `## `): una unidad pendiente; un requisito vivo con `Origen: docs/req.md#area-a` la deja adoptada; un `glosario.md` vivo con `Origen:` da `adoptions[0].document == "glosario"`; los recuentos por documento son correctos | Fixtures como los de `internal/adoption/status_test.go` |
| Integración, `dashboard` | `POST /api/archive/adoption` da 405; un `GET` no cambia el árbol (listado de ficheros antes y después) | `httptest` |
| Integración, `dashboard` | `GET /api/archive/specs` con la clave incluye `documents`; `GET /api/archive/specs/datos` de una capacidad sin `spec.md` da 200; las pruebas existentes de 404 y de recorrido (`dashboard_test.go:420-466`, `pathsafe_names_test.go`) siguen pasando con los handlers movidos | `httptest` |
| Guarda, `dashboard` | Canario: la ruta nueva está clasificada y su cuerpo no contiene el secreto centinela | `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` y `TestNoReadOnlyDashboardRouteReturnsAnIntegrationSecret` con la entrada nueva en `coveredRoutes` |
| Guarda, recursos | `livingdoc.js` contiene `'/api/archive/adoption'` y `addEventListener('toggle'`; `overview.js` no contiene `/api/archive/adoption`; `#view-specs` contiene `id="specs-adoption"`; vocabulario, clases heredadas y colores fijos se comprueban también en `core/livingspec.js` | `knowledge_assets_test.go` |
| Guarda, tamaño | `server.go` en su nueva línea base exacta; `service.go` y `types.go` sin cambios | `TestProductionSizesDoNotGrow` (CI) y `wc -l` local antes del commit |
| JS | `adoptionView`: vacío (`documents: []` da `empty: true`); recuentos 3/1/2; ninguna etiqueta ni `tone` es de error; `detail` de una adopción con `document` nombra el tipo; «spec viva» sin cambio; descarte con motivo; unidad sin ancla. `specDocuments` con entrada sin `documents` da `[]`. `domainMetaParts` sin documentos da las mismas dos piezas de hoy. `catalogDocumentTotals` | `node --test internal/dashboard/jstest/livingspec.test.mjs` (local y CI) |
| E2E | No aplica: no hay pruebas de navegador en el repositorio; las guardas de recursos y `node --test` cubren la vista | — |

Orden TDD (RED primero, en la CI): la prueba de `livingdoc` con la capacidad que solo tiene `glosario.md` falla en `main` por falta de campos; la de `/api/archive/adoption` falla con 404; la de `node --test` falla porque el módulo no existe.

## Matriz de amenazas

No aplica: el cambio no toca encaminamiento de agentes, órdenes de shell, subprocesos, automatización de VCS o PR, clasificación de ficheros ejecutables ni integración de procesos. La ruta HTTP nueva es de solo lectura y hereda la cadena de seguridad existente (sesión, CSP, Host/Origin).

| Frontera | Casos adversarios mínimos | Aplicabilidad | Respuesta de diseño | Pruebas RED previstas |
|---|---|---|---|---|
| Rutas con aspecto de documentación | `requirements.txt`, `CMakeLists.txt`, Markdown ejecutable | N/A: solo se leen `<tipo>.md` de una lista cerrada como texto; nada se ejecuta | — | — |
| Selección del repositorio git | `git -C`, rutas relativas y absolutas | N/A: no se invoca git | — | — |
| Estado del commit | staged, `commit -a`, índice vacío | N/A: no hay commits automáticos | — | — |
| Estado del push | rama de seguimiento, primer push, refspec | N/A: no hay push | — | — |
| Órdenes de PR | `--head`, prefijo de entorno, órdenes compuestas | N/A: no hay PR automática | — | — |

La manipulación de rutas desde la URL sigue cubierta por `panelName` y `pathsafe.Join`, y el tipo nunca sale de la petición; las pruebas de recorrido existentes (`pathsafe_names_test.go`, `spec_detail_path_test.go`) se conservan.

## Migración y despliegue

No requiere migración. Los campos JSON nuevos son aditivos y se omiten sin la clave, y los proyectos sin `sdd.spec_documents` no ven ningún cambio. La reversión es un `git revert` del merge commit, que también restaura la línea base de `server.go`.

## Preguntas abiertas

- [ ] (No bloquea) ¿Debe `axiom archive show` imprimir los documentos tipados de una capacidad? Hoy, con la clave, muestra la cabecera y un cuerpo vacío para una capacidad sin `spec.md` (Decisión 11). Se propone como seguimiento, fuera de alcance.
- [ ] (No bloquea) H-96: el coste de `adopt status` crece con el tamaño del legado; el panel solo lo acota con la carga bajo demanda.
