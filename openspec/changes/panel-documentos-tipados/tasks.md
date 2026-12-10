# Tareas: panel de documentos tipados y avance de la adopción (H-95, visualización)

Restricción local de verificación (regla del usuario 2026-12-10, Cortex XDR): no se ejecuta `go test`, `go build` ni `go run`. En local solo `gofmt -l`, `go vet ./<paquetes tocados>`, `node --test "internal/dashboard/jstest/*.test.mjs"` y, al final, `bash scripts/deadcode-ratchet.sh`. El RED/GREEN de Go se observa en la CI de la PR; las pruebas Go se escriben igualmente antes del código.

## Delivery Forecast

| Campo | Valor |
|-------|-------|
| Tamaño estimado | L |
| Líneas cambiadas estimadas | 1300-1800 (adiciones + borrados, sin generados) |

### Unidades de trabajo

| Unidad | Objetivo | Commit | Comando de prueba focalizado | Arnés de ejecución | Límite de reversión | 
|--------|----------|--------|------------------------------|--------------------|---------------------|
| 1 | Promover `DeclaredPaths` a `workspace` y borrar `technicalContextPaths` de `internal/cli` | `refactor(workspace): promover DeclaredPaths de technical_context` | `gofmt -l internal/workspace internal/cli` y `go vet ./internal/workspace/... ./internal/cli/...`; RED/GREEN en CI | N/A: refactor sin cambio de comportamiento; la CI ejecuta las pruebas existentes de `internal/cli` | `internal/workspace/declarations.go` y los tres ficheros de `internal/cli`; revertible sin afectar al resto |
| 2 | Documentos tipados en `livingdoc` (catálogo, detalle, avisos, capacidad solo tipada) | `feat(livingdoc): listar documentos tipados de las capacidades` | `gofmt -l internal/livingdoc` y `go vet ./internal/livingdoc/...`; RED/GREEN en CI | N/A: lógica de librería sin binario; cubierta por `typed_test.go` en CI | `internal/livingdoc/*`; los campos nuevos son aditivos y `omitempty` |
| 3 | Mover handlers a `server_archive.go`, ruta `GET /api/archive/adoption`, servicio y canario, con la línea base de `server.go` bajada | `feat(dashboard): exponer GET /api/archive/adoption de solo lectura` | `gofmt -l internal/dashboard` y `go vet ./internal/dashboard/...`; `wc -l internal/dashboard/server.go`; RED/GREEN en CI | N/A: ruta HTTP cubierta con `httptest` en CI | `internal/dashboard/server*.go`, `service_adoption.go`, `.size-baseline.txt`, canario y pruebas |
| 4 | Vista: `core/livingspec.js`, `livingdoc.js`, `index.html`, `style.css` y guardas de recursos | `feat(dashboard): pintar documentos tipados y avance de la adopción` | `node --test "internal/dashboard/jstest/*.test.mjs"` | N/A: no hay pruebas de navegador en el repositorio; cubren las guardas de `knowledge_assets_test.go` en CI y `node --test` | Ficheros de `internal/dashboard/assets/` y `jstest/livingspec.test.mjs` |
| 5 | Documentación de usuario y cierre (deadcode, formato) | `docs(dashboard): documentar documentos tipados y avance de la adopción en el panel` | `bash scripts/deadcode-ratchet.sh` | N/A: documentación | Solo los ficheros de docs |

Entrega `single-pr`: las cinco unidades son los commits de una sola PR. Orden de dependencia: 1 antes que 3 (la unidad 3 usa `DeclaredPaths`); 2 es independiente de 1 y 3; 4 depende de 2 y 3 (contratos JSON); 5 al final. 1 y 2 pueden ir en paralelo conceptualmente, pero se aplican en secuencia (un solo escritor).

## Fase 1: Unidad 1, `DeclaredPaths` en `workspace` (Decisión 5)

- [x] 1.1 RED: crear `internal/workspace/declarations_paths_test.go` con una tabla: receptor `nil` da `nil`; solo `maintained`; `maintained` y `reference` juntos en orden, con `entry` tras `paths` en cada modo.
  Cubre: prov:LDO:4 (Decisión 5, exclusiones únicas del legado).
- [x] 1.2 Añadir `func (c *TechnicalContextConfig) DeclaredPaths() []string` en `internal/workspace/declarations.go`, con receptor `nil` admitido y el orden actual (`maintained`, luego `reference`; `paths`, luego `entry`).
- [x] 1.3 Sustituir `technicalContextPaths` por `DeclaredPaths()` en `internal/cli/archive_adopt.go`, `internal/cli/archive_adopt_status.go` y `internal/cli/legacy_ids.go` (dos llamadas), y borrar la función privada de `internal/cli/archive_adopt.go` en el mismo commit.
  Sin cambio de comportamiento de la CLI. No hay cambios de código en `cmd/axiom` (Decisión 11): la CLI hereda el catálogo de `livingdoc` sin modificar `cmd/axiom/main.go`.
  Verificación local: `gofmt -l internal/workspace internal/cli`; `go vet ./internal/workspace/... ./internal/cli/...`. En CI: pruebas existentes de `internal/cli` y la nueva de `workspace`.
- [x] 1.4 Commit `refactor(workspace): promover DeclaredPaths de technical_context`.

## Fase 2: Unidad 2, documentos tipados en `livingdoc` (Decisiones 1-4)

- [x] 2.1 RED: crear `internal/livingdoc/typed_test.go` con fixtures sintéticos en `t.TempDir()` (`workspacetest.Embedded`) que cubran, uno a uno, los escenarios del spec:
  - Sin la clave, con `proyecto/{spec.md, glosario.md}`: catálogo igual al del fixture sin `glosario.md` (salvo `LastSync`), `Warnings` igual y JSON sin `"documents"`; un `glosario.md` que es un directorio no produce aviso (no se mira).
  - `[glosario, flujos]`: orden canónico, `path` relativa `openspec/specs/proyecto/glosario.md`, entradas sin cuerpo; un `### ` dentro de una valla no cuenta.
  - Capacidad `datos` con solo `glosario.md`: aparece con `Requirements` vacío no nulo y 0 escenarios; catálogo ordenado por dominio.
  - Tipo activado sin fichero: sin documento ni aviso; documento sin `### `: `entries` es `[]`.
  - `[glosario]` con `flujos.md` presente: no se lista y el aviso nombra `openspec/specs/proyecto/flujos.md` y `sdd.spec_documents`; `notas.md` ni se lista ni avisa.
  - `glosario.md` activado e ilegible (directorio): aviso que lo nombra y el catálogo no falla.
  - Detalle (`GetSpecDetail`): `datos` solo glosario da `content == ""` y `documents[0].content` íntegro; `proyecto` con ambos conserva `content` de `spec.md` y documentos con contenido; sin la clave, `datos` da el error de hoy; con `[flujos]` y solo `glosario.md` da error (404 en el handler).
  Cubre: prov:LDO:1, prov:LDO:2, prov:LDO:3, RF-LDO-10.
- [x] 2.2 Crear `internal/livingdoc/typed.go`: `SpecDocument`, `EntryMeta`, `(*Indexer).WithSpecDocuments` (clon, gemelo de `WithPattern`), `attachTypedDocuments`, `readTypedDocuments` (`nil, nil` sin tipos antes de tocar el disco; recorrido desde `workspace.SpecDocumentTypes()`; `openspecdoc.ParseEntries`), `typedOnlyEntry` y los textos de los avisos en castellano de la tabla de la Decisión 3.
- [x] 2.3 Modificar `internal/livingdoc/types.go`: `LivingSpecEntry.Documents []SpecDocument` con `json:"documents,omitempty"`.
- [x] 2.4 Modificar `internal/livingdoc/indexer.go`: campo privado `specDocuments []string` y una llamada a `attachTypedDocuments` en `ScanSpecs`, antes de ordenar, solo con `len(idx.specDocuments) > 0`; el `WalkDir` de `spec.md` queda intacto.
- [x] 2.5 Modificar `internal/livingdoc/service.go`: `indexerFor(loc)` aplica siempre `WithSpecDocuments(loc.Declarations.SDD.SpecDocuments)` (o `nil` con `SDD == nil`, también en la rama que degrada el patrón); `GetSpecDetail` cae a los documentos tipados solo con `fs.ErrNotExist` y adjunta los documentos con `content` cuando hay `spec.md`; otros errores y la ausencia de documentos conservan el error actual.
  Verificación local: `gofmt -l internal/livingdoc`; `go vet ./internal/livingdoc/...`. En CI: `typed_test.go` y las pruebas existentes (`livingdoc_test.go`, `indexer_pattern_test.go`, `service_planning_home_test.go`, `spec_detail_path_test.go`) sin cambios.
- [x] 2.6 Commit `feat(livingdoc): listar documentos tipados de las capacidades`.

## Fase 3: Unidad 3, ruta de avance y trinquete (Decisiones 6-8)

- [ ] 3.1 RED: crear `internal/dashboard/archive_adoption_test.go` con `httptest` sobre `NewServer(NewService(root)).Router()`:
  - `GET /api/archive/adoption` sin legado: 200, esquema `axiom.openspec-adoption-status/v1`, `"documents":[]` y `"warnings":[]` en el cuerpo crudo.
  - Con `sdd.legacy_sources: [docs/req.md]` (dos secciones `## `): una unidad pendiente; un requisito vivo con `Origen: docs/req.md#area-a` la deja adoptada; un `glosario.md` vivo con `Origen:` da `adoptions[0].document == "glosario"`; recuentos por documento correctos; unidad descartada con cambio y motivo.
  - `POST /api/archive/adoption` da 405 y un `GET` no cambia el árbol (listado antes y después); el cuerpo no contiene claves de `integrations:`.
  - `GET /api/archive/specs` con la clave incluye `documents`; `GET /api/archive/specs/datos` sin `spec.md` da 200; `GET /api/archive/specs` no calcula el avance (sin recorrer el legado).
  Cubre: prov:LDO:4, prov:LDO:5, RF-LDO-10.
- [ ] 3.2 Crear `internal/dashboard/service_adoption.go` con `(*Service).GetAdoptionStatus() (adoption.Status, error)`: `workspace.Locate(s.getRootPath())`, `adoption.StatusOptions{ContextPaths: loc.Declarations.TechnicalContext.DeclaredPaths(), LegacySources: <sdd.legacy_sources si SDD != nil>}` y `adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)`.
- [ ] 3.3 Crear `internal/dashboard/server_archive.go`: mover sin cambiar su cuerpo `handleArchiveSpecs` y `handleArchiveSpecDetail` desde `internal/dashboard/server.go` y añadir `handleArchiveAdoption` (solo GET; 405 `Método no permitido`; error `s.respondError(w, 500, "adoption_status_unreadable", err)`; 200 con `respondJSON`).
- [ ] 3.4 En `internal/dashboard/server.go`: quitar los dos handlers movidos (33 líneas) y registrar `s.mux.HandleFunc("/api/archive/adoption", s.handleArchiveAdoption)` en `registerRoutes` tras las dos de specs (una línea, visible para el canario). `strings` y `errors` siguen en uso.
- [ ] 3.5 Bajar a mano la línea base de `internal/dashboard/server.go` en `.size-baseline.txt` (de 1222 al valor real que dé `wc -l internal/dashboard/server.go`, esperado 1190; si no es 1190, usar el valor medido). `service.go` y `types.go` no se tocan.
- [ ] 3.6 Añadir `"/api/archive/adoption": "/api/archive/adoption"` a `coveredRoutes` en `internal/dashboard/secrets_canary_test.go`.
  Verificación local: `gofmt -l internal/dashboard`; `go vet ./internal/dashboard/...`; `wc -l internal/dashboard/server.go`. En CI: `archive_adoption_test.go`, `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary`, `TestNoReadOnlyDashboardRouteReturnsAnIntegrationSecret`, `TestProductionSizesDoNotGrow` y las pruebas existentes de 404 y recorrido (`dashboard_test.go`, `pathsafe_names_test.go`).
- [ ] 3.7 Commit `feat(dashboard): exponer GET /api/archive/adoption de solo lectura`.

## Fase 4: Unidad 4, vista (Decisiones 9-10)

- [ ] 4.1 RED: crear `internal/dashboard/jstest/livingspec.test.mjs` con `node --test`:
  - `adoptionView`: `documents: []` da `empty: true`; recuentos 3/1/2 por documento; ninguna etiqueta ni `tone` es de error (`ok`, `muted`, `progress`); `detail` de una adopción con `document` nombra el tipo; «spec viva» sin cambio; descarte con motivo; unidad sin ancla da «fichero entero»; estado desconocido neutro.
  - `specDocuments` sin `documents` da `[]`; `domainMetaParts` sin documentos da las mismas dos piezas de hoy y con documentos añade «K documentos» y «E entradas»; `catalogDocumentTotals`.
  Cubre: prov:LDO:6, RF-LDO-11. Debe fallar primero porque el módulo no existe.
- [ ] 4.2 Crear `internal/dashboard/assets/js/core/livingspec.js` (ESM, sin DOM, importa solo `core/format.js`): `ADOPTION_STATE_LABELS`, `specDocuments`, `catalogDocumentTotals`, `domainMetaParts`, `adoptionView`, con los textos de la sección «Interfaces y contratos» del diseño (sin «historial», «cambios en curso», «modificará», «modificara», «specs afectadas», ni «error», «fallo», «alerta» para lo pendiente).
- [ ] 4.3 Modificar `internal/dashboard/assets/index.html`: `<details id="specs-adoption" class="kn-adoption">` con `<summary>Avance de la adopción</summary>` y `#specs-adoption-body` en `#view-specs`, entre `#specs-notice` y `.kn-layout`; sin botones ni enlaces de acción.
- [ ] 4.4 Modificar `internal/dashboard/assets/js/screens/livingdoc.js`: añadir en la lista las piezas de `domainMetaParts`; en el resumen «K documentos tipados» solo con K > 0; en el visor, tras `spec.md`, una sección por documento (título, ruta, entradas, «Vista» con `renderMarkdown(doc.content)` y «Markdown» con `<pre class="md-raw">`); capacidad sin `spec.md` con documentos sin «Especificación vacía»; sin documentos el HTML del visor es el actual; escuchador `toggle` (sin manejadores en línea) que llama a `loadAdoption()` solo con `open` verdadero, con `stateLoading`, token contra respuestas obsoletas y `stateError` dentro del panel; `loadLivingDocs()` no toca el panel; conservar el marcador `renderSpec(content)`. `core/overview.js` no se toca (no sondea la ruta).
- [ ] 4.5 Modificar `internal/dashboard/assets/style.css`: clases `kn-adoption*` y `kn-typed*` con tokens, sin colores fijos.
- [ ] 4.6 Revisar si el service worker del panel cachea los assets del Dashboard (`internal/dashboard/assets/`): si lista ficheros JS de forma explícita, añadir `js/core/livingspec.js` y subir su versión de caché; si no cachea assets, no tocar nada y anotarlo en el commit.
- [ ] 4.7 Modificar `internal/dashboard/knowledge_assets_test.go`: incluir `js/core/livingspec.js` en las guardas de vocabulario, clases heredadas y colores fijos; comprobar que `livingdoc.js` contiene `'/api/archive/adoption'` y `addEventListener('toggle'`, que `overview.js` no contiene `/api/archive/adoption` y que `#view-specs` contiene `id="specs-adoption"`.
  Verificación local: `node --test "internal/dashboard/jstest/*.test.mjs"`; `gofmt -l internal/dashboard`; `go vet ./internal/dashboard/...`. En CI: `knowledge_assets_test.go`.
- [ ] 4.8 Commit `feat(dashboard): pintar documentos tipados y avance de la adopción`.

## Fase 5: Unidad 5, documentación y cierre

- [ ] 5.1 Localizar con Grep la documentación de usuario que describe la pestaña «Especificaciones Vivas» y `/api/archive/specs` (carpeta `docs/` y la guía del Dashboard) y actualizarla: documentos tipados con `sdd.spec_documents`, capacidades solo tipadas, panel plegable «Avance de la adopción» (carga al abrir, solo lectura, lo pendiente es avance) y nota de que `axiom archive list`/`show` heredan el catálogo (Decisión 11). Si no existe documentación afectada, no crear ficheros y registrarlo.
- [ ] 5.2 Verificación final local: `gofmt -l internal cmd`; `go vet ./internal/workspace/... ./internal/cli/... ./internal/livingdoc/... ./internal/dashboard/...`; `node --test "internal/dashboard/jstest/*.test.mjs"`; `bash scripts/deadcode-ratchet.sh` (toda función de producción nueva tiene llamante de producción; `technicalContextPaths` borrada).
- [ ] 5.3 Commit `docs(dashboard): documentar documentos tipados y avance de la adopción en el panel`. El RED/GREEN de las pruebas Go se confirma en la CI de la PR.

## Cobertura de requisitos

| Requisito | Tareas |
|-----------|--------|
| prov:LDO:1 (activación, sin clave idéntico) | 2.1-2.5, 3.1 |
| prov:LDO:2 (capacidad solo tipada, detalle 200/404) | 2.1-2.5, 3.1 |
| prov:LDO:3 (avisos informativos) | 2.1, 2.2 |
| prov:LDO:4 (ruta de avance de solo lectura) | 1.1-1.3, 3.1-3.6 |
| prov:LDO:5 (solo bajo demanda) | 3.1, 4.4, 4.7 |
| prov:LDO:6 (pendiente como progreso, sin acciones) | 4.1-4.4, 4.7 |
| RF-LDO-10 (endpoints) | 2.1-2.5, 3.1-3.4 |
| RF-LDO-11 (SPA) | 4.1-4.7 |
