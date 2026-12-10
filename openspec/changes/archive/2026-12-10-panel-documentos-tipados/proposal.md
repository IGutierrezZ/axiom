# Propuesta: panel de documentos tipados y avance de la adopción (H-95, visualización)

## Intención

La ola 1 del diseño H-95 (S15) añadió a la spec viva los **documentos de spec tipados** (`openspec/specs/<capacidad>/<tipo>.md`, activados con `sdd.spec_documents`), y la ola 2 dejó `axiom archive adopt status`, que cuenta por documento del legado lo adoptado, lo descartado y lo pendiente. El panel web no ve ninguna de las dos cosas:

- `internal/livingdoc` solo indexa `spec.md` (`indexer.go:59`): un `glosario.md` se ignora y una capacidad que solo tiene documentos tipados (válida según RF-SPD-02) no aparece en el catálogo; su detalle responde 404 (`service.go:111-132`).
- El avance de la adopción no tiene ruta HTTP: solo se consulta por la CLI.

El diseño aprobado (`DISENO-H95.md` §2 «Panel», §4 `adopt status`, §5 fila 3) pide que el panel liste los documentos tipados de cada capacidad y sus entradas, además de los requisitos, y que muestre el avance de la adopción, donde lo pendiente es progreso y no fallo. Este cambio es esa ola 3.

## Alcance

### Dentro del alcance

1. **Catálogo con documentos tipados** (`GET /api/archive/specs`): cada capacidad añade, de forma aditiva, `documents[]` con tipo, título del tipo, ruta y entradas por título (sin cuerpo). El recorrido reconoce capacidades que solo tienen documentos tipados, sin `spec.md`.
2. **Detalle con documentos tipados** (`GET /api/archive/specs/{domain}`): la respuesta conserva `entry` y `content` y añade el Markdown de cada documento tipado. Una capacidad sin `spec.md` pero con documentos tipados deja de ser 404.
3. **Activación** coherente con RF-SPD-01 y RF-SPD-04:
   - sin `sdd.spec_documents`, el catálogo y el detalle son idénticos a los de hoy: no se lee ningún `<tipo>.md` ni aparecen avisos nuevos;
   - con la clave, se listan solo los tipos activados; un `<tipo>.md` de la lista cerrada cuyo tipo no está activado no se lista y produce un aviso en `Warnings` que nombra el fichero y la clave `sdd.spec_documents`;
   - un `<tipo>.md` ilegible es un aviso, nunca un fallo del catálogo (RF-LDO-03, informativo).
4. **Avance de la adopción** en una ruta nueva de solo lectura, `GET /api/archive/adoption`, que llama a `adoption.AdoptionStatus` (sin pasar por la CLI) y devuelve su forma versionada (`axiom.openspec-adoption-status/v1`): por documento del legado, unidades adoptadas (con cambio y requisito o entrada, incluido el campo `document` de S23), descartadas y pendientes.
5. **Vista «Especificaciones Vivas»**:
   - el visor lista, además de requisitos y escenarios, los documentos tipados de la capacidad y sus entradas;
   - un panel plegable de avance de la adopción, cargado bajo demanda al abrirlo (nunca con el catálogo ni con el sondeo), presenta lo pendiente como progreso (nunca como fallo ni error) y pinta un estado vacío explícito cuando no hay `legacy_sources` ni archivados;
   - solo lectura: ninguna escritura ni acción.
6. **Lógica de presentación pura** en `internal/dashboard/assets/js/core/` (agrupar entradas por documento, contar y etiquetar estados de adopción), probada con `node --test`; `screens/livingdoc.js` solo la pinta.
7. **Trinquete de tamaño**: `internal/dashboard/server.go`, `service.go` y `types.go` no crecen.

### Fuera del alcance

- **H-119**: coste de `sddstatus.Resolve` en la primera carga del listado.
- **H-121**: `sdd status` solo cuenta `spec.md` como delta.
- **H-123**: `archive-compose` no compone documentos tipados.
- **H-96**: coste y tope del recorrido de `sdd.legacy_sources` en `adopt status`. Este cambio no lo acota; solo evita que pese en la carga del catálogo.
- Caché, ejecución compartida o sondeo del avance de la adopción.
- Cualquier acción de adopción desde el panel (escanear, adoptar, descartar): el panel solo muestra.
- Cambios en la CLI (`axiom archive adopt status`), en el formato de los documentos tipados o en `openspec-adoption`.
- Una ruta propia de la SPA para la adopción (`#/adopcion`) ni cambios en la navegación (RF-WEB-07).

## Capacidades

### Capacidades nuevas

Ninguna.

### Capacidades modificadas

- `living-documentation`:
  - MODIFIED RF-LDO-10: el catálogo y el detalle incluyen los documentos tipados activados y sus entradas, las capacidades sin `spec.md` con documentos tipados, y la ruta de solo lectura `GET /api/archive/adoption`.
  - MODIFIED RF-LDO-11: el visor lista documentos tipados y entradas, y la pestaña ofrece el panel plegable de avance de la adopción.
  - ADDED (IDs provisionales `prov:LDO:<n>`): activación por `sdd.spec_documents` (sin la clave, catálogo y detalle idénticos a los de hoy; tipo no activado no listado y con aviso), y avance de adopción de solo lectura, bajo demanda, con lo pendiente como progreso y estado vacío explícito.
- `local-web-dashboard`: ADDED (ID provisional `prov:WEB:<n>`) solo si `sdd-spec` necesita fijar la carga bajo demanda del panel de avance fuera del sondeo con caché (RF-WEB-56) o la clasificación de la ruta nueva en la API que niega por defecto (RF-WEB-47). Si RF-LDO lo cubre, esta capacidad no lleva delta.
- `spec-typed-documents` y `openspec-adoption`: sin delta. Se citan RF-SPD-01, RF-SPD-02, RF-SPD-04 y RF-ADP-08 como contrato de entrada.

## Enfoque

Recomendación de la exploración A1 + B1 + C1, con la activación ajustada por el orquestador (en lugar de la D1 de la exploración):

- **`internal/livingdoc`** es la única superficie de lectura de la spec viva (diseño §5 fila 3). Un fichero nuevo lee los `<tipo>.md` de la lista cerrada (`workspace.SpecDocumentTypes()`) con `openspecdoc.ParseEntries`, filtrados por `loc.Declarations.SDD.SpecDocuments`. `LivingSpecEntry` y `LivingCatalog` ganan campos aditivos. `ScanSpecs` y `GetSpecDetail` aceptan capacidades sin `spec.md` que tengan documentos tipados. El detalle sigue usando `pathsafe.Join` y solo acepta tipos de la lista cerrada. No se escribe un parser nuevo.
- **Detalle**: se amplía la respuesta de `GET /api/archive/specs/{domain}` en lugar de crear subrutas, porque `panelName` valida un solo componente de ruta (RF-WEB-51).
- **Avance**: handler y servicio en ficheros nuevos de `internal/dashboard`. Resuelven la configuración con `workspace.Locate` (incluido el puntero de multirepo, RF-WEB-62) y llaman a `adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)`. Sin puerto ni estado nuevo en `Service`: es una función pura de solo lectura. El DTO es `adoption.Status`, sin configuración, así que no expone el bloque `integrations:`. Cómo se obtienen las rutas de contexto técnico (hoy privadas de `internal/cli`) lo decide `sdd-design`, respetando la regla de código muerto.
- **Ruta y trinquete**: la ruta nueva se registra en `server.go`, porque el canario de secretos lee las rutas solo de ese fichero, y se clasifica en `coveredRoutes` o `excludedRoutes`. Para que `server.go` no crezca, los handlers de specs (`handleArchiveSpecs` y `handleArchiveSpecDetail`) pasan a un fichero nuevo y la entrada de `server.go` en `.size-baseline.txt` se baja a mano a su longitud exacta, porque no se puede regenerar sin `go test` local. `service.go` y `types.go` no se tocan.
- **Vista**: sección `<details>` en `#view-specs`, que hace la petición al abrirse. Respeta el vocabulario prohibido y las clases heredadas de `knowledge_assets_test.go`.
- **Pruebas**: RED/GREEN en la CI (sin `go test` local). Prueba RED de `internal/livingdoc` con una capacidad que solo tiene `glosario.md` y otra con `spec.md` + `flujos.md`. Prueba de igualdad con el catálogo actual sin la clave. Pruebas de la ruta de avance (vacío, pendiente, adoptado con `document`). Prueba `node --test` de la lógica de `core/`.

## Áreas afectadas

| Área | Impacto | Descripción |
|------|---------|-------------|
| `internal/livingdoc/` (fichero nuevo de documentos tipados, `indexer.go`, `service.go`, `types.go`) | Nuevo / Modificado | Lectura de `<tipo>.md`, campos aditivos, capacidades sin `spec.md`, aviso de tipo no activado |
| `internal/dashboard/` (ficheros nuevos de handlers de specs y de avance) | Nuevo | Handlers movidos desde `server.go`; ruta y servicio de avance |
| `internal/dashboard/server.go` | Modificado | Registro de la ruta nueva; pierde los handlers de specs; no crece |
| `internal/dashboard/secrets_canary_test.go` | Modificado | Clasificación de `GET /api/archive/adoption` |
| `.size-baseline.txt` | Modificado | Baja a mano la línea base de `server.go` |
| `internal/dashboard/assets/js/screens/livingdoc.js`, `assets/index.html` | Modificado | Documentos tipados en el visor; panel plegable de avance |
| `internal/dashboard/assets/js/core/` (módulo nuevo) y `jstest/` | Nuevo | Lógica pura de presentación y su prueba `node --test` |
| `internal/adoption/` | Sin cambios (consumido) | `AdoptionStatus` se llama desde el panel |
| `openspec/changes/panel-documentos-tipados/specs/living-documentation/spec.md` (y `local-web-dashboard` si aplica) | Nuevo | Deltas del cambio |

## Riesgos

| Riesgo | Probabilidad | Mitigación |
|--------|--------------|------------|
| Trinquete de tamaño: `server.go` (1222), `service.go` (1697) y `types.go` (1015) están en su línea base exacta; cualquier línea nueva falla la CI | Alta | Mover los handlers de specs a un fichero nuevo, bajar a mano la línea base de `server.go` en el mismo commit y no tocar `service.go` ni `types.go` |
| Regresión del catálogo en proyectos sin documentos tipados al reorganizar `ScanSpecs` | Media | Prueba de igualdad: sin la clave, el catálogo y el detalle son idénticos a los de hoy |
| Coste de `adopt status` proporcional al legado (H-96 abierto) | Media | Ruta propia, cargada solo al abrir el panel; nunca dentro del catálogo ni del sondeo |
| Canario de secretos: ruta nueva sin clasificar | Media | Clasificarla en el mismo commit que la registra; el DTO no lleva configuración |
| Vocabulario prohibido o clases heredadas en `#view-specs` (`knowledge_assets_test.go`) | Media | Revisar los textos nuevos contra la prueba antes del commit |
| Guardas de IDs (`TestRepositorySpecIDsAreUnique`, `TestRepositoryLegacyIDResidues`) | Baja | IDs provisionales en las deltas y sin ejemplos con la forma antigua `REQ-n.m` |
| Ruta de documentos tipados manipulada desde la URL | Baja | `pathsafe.Join` y solo tipos de la lista cerrada |

## Plan de reversión

El cambio es aditivo y de solo lectura. Para revertirlo, se revierte la PR única (un `git revert` del merge commit). Eso devuelve `livingdoc` al indexado solo de `spec.md`, quita la ruta `GET /api/archive/adoption` y su clasificación en el canario, devuelve los handlers de specs a `server.go` y restaura su entrada en `.size-baseline.txt`. No hay migraciones de datos, ficheros generados ni cambios de formato en disco que deshacer. Si solo falla el panel de avance, basta con quitar la ruta y la sección plegable: el catálogo con documentos tipados es independiente.

## Dependencias

- S15 (`spec-documentos-tipados`, archivado): `workspace.SpecDocumentTypes`, `sdd.spec_documents` y `openspecdoc.ParseEntries`.
- S22/S23 (`adopt status` con el campo `document`): `adoption.AdoptionStatus` y su esquema `axiom.openspec-adoption-status/v1`.
- Ninguna dependencia externa nueva.

## Criterios de éxito

- [ ] Con `sdd.spec_documents` activado, `GET /api/archive/specs` lista cada documento tipado activado con su tipo, título, ruta y entradas por título, e incluye las capacidades que solo tienen documentos tipados.
- [ ] `GET /api/archive/specs/{domain}` devuelve el Markdown de los documentos tipados y no responde 404 para una capacidad sin `spec.md` que tenga documentos tipados.
- [ ] Sin `sdd.spec_documents`, el catálogo y el detalle son idénticos a los de hoy y no aparece ningún aviso nuevo.
- [ ] Con la clave, un `<tipo>.md` cuyo tipo no está activado no se lista y produce un aviso que nombra el fichero y `sdd.spec_documents`.
- [ ] `GET /api/archive/adoption` devuelve, por documento del legado, lo adoptado (con cambio, capacidad, requisito o entrada y `document`), lo descartado y lo pendiente, y `documents: []` cuando no hay legado ni archivados.
- [ ] La vista «Especificaciones Vivas» muestra los documentos tipados y sus entradas, y el panel de avance se carga solo al abrirse, presenta lo pendiente como progreso y pinta el estado vacío explícito.
- [ ] `server.go`, `service.go` y `types.go` no superan su línea base; la ruta nueva está clasificada en el canario de secretos; la CI pasa, incluidas las pruebas `node --test`.
