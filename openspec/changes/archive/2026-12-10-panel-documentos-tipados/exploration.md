# Exploración: panel-documentos-tipados (H-95, visualización)

> Cambio SDD `panel-documentos-tipados`, rol único `fullstack`, estilo `continuous`. Solo lectura: no se ha ejecutado `go test`, `go build` ni `go run`. Rutas relativas a la raíz del worktree.

## 1. Punto de partida y prueba de que falla en `main`

El panel solo conoce `spec.md`. Los documentos tipados (`openspec/specs/<capacidad>/<tipo>.md`, S15) no llegan a la API ni a la vista:

- `internal/livingdoc/indexer.go:54-75` (`ScanSpecs`) recorre `<planning home>/specs` y solo indexa ficheros llamados `spec.md` (`d.Name() == "spec.md"`, `:59`). Un `glosario.md` se ignora, y una capacidad que solo tiene documentos tipados (válida según RF-SPD-02) no aparece en el catálogo.
- `internal/livingdoc/service.go:111-132` (`GetSpecDetail`) lee solo `<dominio>/spec.md`; una capacidad sin `spec.md` devuelve 404 (`dominio ... no encontrada`).
- `internal/livingdoc/types.go:7-35`: `LivingSpecEntry` solo lleva `Requirements`/`TotalScenarios`; no existe ningún campo para documentos ni entradas.
- La vista `internal/dashboard/assets/js/screens/livingdoc.js:84-92` solo cuenta y pinta requisitos y escenarios.
- El avance de adopción no tiene ruta HTTP: `grep` de `adoption` en `internal/dashboard` (código de producción) solo encuentra el panel del alta de proyecto (`projects.js`, `core/projectform.js`), que usa el resumen del alta (`hub.initAdoptionReport`), no `adopt status`.

Prueba de fallo (RED) propuesta: una capacidad `proyecto` con solo `glosario.md` (dos entradas `### `) y otra con `spec.md` + `flujos.md`; `GetCatalog` hoy devuelve 0 y 1 dominios y ningún documento. Es una prueba de `internal/livingdoc` que falla en `main` por la ausencia de los campos (error de compilación o catálogo sin documentos).

## 2. Mapa con `ruta:línea`

### 2.1 `internal/livingdoc`
- `Service` (`service.go:21-25`) guarda solo `start`; `resolve()` llama a `workspace.Locate(start)` en cada operación (`:50-52`, RF-PLH-10). `specsRootOf(loc)` = `<PlanningHome>/specs` (`:72-74`).
- `indexerFor(loc)` (`:58-70`) construye el indexador con `loc.Declarations.IDPattern()`; ante un patrón ilegible degrada al patrón por defecto y devuelve un aviso (RF-RID-08). La configuración llega por `loc.Declarations` (ya cargada por `Locate`), no por un parámetro: ahí también está `loc.Declarations.SDD.SpecDocuments` (`internal/livespec/typed.go:85-94` lo lee igual en `specDocumentsEnabled`).
- `GetCatalog` (`:87-108`) compone `Warnings` (escaneo, patrón, `baseline:` retirado, ubicación antigua). Es el sitio natural para el aviso de «documento presente con tipo no activado».
- `Indexer.ScanSpecs` (`indexer.go:43-88`) y `ParseSpecContent` (`:101`). `livingdoc` hoy no importa `openspecdoc`; sí importa `workspace` (`service.go:12`).
- Tipos JSON (`types.go`): `LivingSpecEntry`, `LivingCatalog` con `json:"..."`. Añadir campos es aditivo.
- Consumidores de `livingdoc`: solo `internal/dashboard` (`service.go:59,135,165,895-901,919`). Ningún otro paquete de producción llama a `GetCatalog`/`ScanSpecs`, así que ampliar los tipos no rompe a nadie.

### 2.2 Lectura de documentos tipados de S15 (reutilizable)
- Lista cerrada: `workspace.SpecDocumentTypes()` y `LookupSpecDocumentType` (`internal/workspace/sdd_spec_documents.go:21-40`): `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones`, `seguridad`, con `Title`.
- Clave `sdd.spec_documents`: `sddSpecDocuments` (`:52-75`), expuesta como `loc.Declarations.SDD.SpecDocuments` (`[]string`).
- Parser de entradas: `openspecdoc.ParseEntries(text) []Requirement` (`internal/openspecdoc/parse.go:97-99`): devuelve `Name` (título tras `### `), `Body` y `Line`; ignora encabezados dentro de vallas de código y normaliza CRLF. Es la función a reutilizar; no hay que escribir un parser nuevo.
- Precedente de «leer todos los `<tipo>.md` de la lista cerrada sin mirar la activación»: `adoption.specClaims` (`internal/adoption/claims.go:127-169`), por la regla «una entrada adoptada sigue reclamando aunque el tipo se desactive después». Un `<tipo>.md` con tipo no activado no tiene tratamiento propio en el panel hoy; `livespec` rechaza solo las deltas de tipo no activado (`typed.go:96-105`, `spec_document_disabled`).
- `Origen:` por entrada: `adoption.ParseOrigins` (`claims.go:159`). Opcional para el panel; importar `adoption` en `livingdoc` solo para eso no compensa.

### 2.3 `internal/dashboard`
- Rutas: `server.go:157-158` registra `/api/archive/specs` y `/api/archive/specs/`; handlers `handleArchiveSpecs` (`:848-859`, 500 con `living_specs_unreadable`) y `handleArchiveSpecDetail` (`:861-879`, valida el dominio con `s.panelName`, responde `{entry, content}`).
- Servicio: `service.go:895-902` (`GetLivingSpecs`, `GetLivingSpecDetail`) delega en `s.livingdocService`, creado con `livingdoc.NewService(rootPath, ...)` (`:135,165`) y recreado en `SwitchWorkspace` (`:919`). Al ampliar los tipos de `livingdoc` la API del servicio no cambia.
- Configuración efectiva: `effective_config.go:19-29` (`effectiveConfig()` = `workspace.Locate(s.getRootPath())` + `LoadConfig`); `specsRepoDir` (`:33-44`). `Locate` ya resuelve el puntero `.axiom-workspace` en multirepo (S25).
- DTOs: `types.go` (1015 líneas, en la línea base). `contract_dto.go` no cubre specs vivas (solo barrera, handoffs); el catálogo se serializa como `*livingdoc.LivingCatalog` directamente.
- Vista: `assets/js/screens/livingdoc.js` (248 líneas): `loadLivingDocs` (`:103-118`), `renderList` (`:60-93`), `renderViewer` (`:133-173`, pinta `content` con `renderSpec` de `core/spec.js`, alterna «Vista»/«Markdown»), ruta `#/specs/<dominio>` (`enterSpecs`, `:203`). HTML en `assets/index.html:255-279` (`#view-specs`, `#specs-summary`, `#specs-notice`, `#livingdoc-domains-list`, `#livingdoc-viewer`). `core/overview.js:21` consulta `/api/archive/specs` solo para contar dominios.

### 2.4 `adopt status`
- CLI: `internal/cli/archive_adopt_status.go:16-38` (`runArchiveAdoptStatus`). Resuelve con `workspace.Locate`, arma `StatusOptions{ContextPaths: technicalContextPaths(...), LegacySources: loc.Declarations.SDD.LegacySources}` y llama a `adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)`. En multirepo, `WorkspaceRoot` es el repositorio de especificaciones (RF-ADP-06).
- Dominio: `adoption.AdoptionStatus(root, planningHome string, opts StatusOptions) (Status, error)` (`internal/adoption/status.go:84-178`). Es una función pura de dominio, de solo lectura, sin dependencia de la CLI: el panel puede llamarla directamente.
- Forma JSON (`status.go:26-67`), esquema `axiom.openspec-adoption-status/v1`:
  - `Status{schema, documents[], warnings[]}`;
  - `DocumentStatus{path, exists, adopted, discarded, pending, units[]}`;
  - `UnitStatus{anchor, title, state(adopted|discarded|pending), adoptions[]?, discard?}`;
  - `UnitAdoption{change?, capability, document?, requirement}` (`document` es el tipo de documento tipado de S23, vacío para requisitos); `UnitDiscard{change, reason?}`.
  - Las listas vienen como `[]`, no `null` (`Documents: []DocumentStatus{}`, `Warnings: []string{}`), y ordenadas: salida determinista.
- Coste: `ReadClaims(planningHome, ...)` lee los cambios archivados y la spec viva; `walkLegacy` (`internal/adoption/legacy.go:42-114`) recorre todo `sdd.legacy_sources` sin tope de candidatos (H-96 sigue abierto) y lee cada documento de hasta 32 MiB. Es proporcional al tamaño del legado: no debe colgar de la carga del catálogo ni del sondeo.
- Sin `sdd.legacy_sources`: no hay recorrido del legado, pero los documentos citados por inventarios archivados y `Origen:` siguen apareciendo; sin ninguno, `documents` es `[]` y el texto de la CLI dice «No hay documentos del legado…» (`archive_adopt_status.go:44-46`). Es el caso vacío que la UI debe pintar.
- `technicalContextPaths` es privada de `internal/cli/archive_adopt.go:485-500` (la usan `scan` y `status`). El panel necesita lo mismo: o se duplica (13 líneas) o se promueve a un método de `workspace.TechnicalContextConfig`. `internal/hub/detector.go:448` (`adoptionSummary`) es otro precedente de uso de `adoption` desde `hub`.

### 2.5 Piezas de adopción ya presentes en el panel
- `internal/dashboard/assets_adoption_test.go`, `projects_adoption_test.go`, `jstest/projectform.test.mjs`: cubren `adoptionPanel` (`core/projectform.js`) y el modal `#modal-adoption` del alta, alimentados por `hub.Summary`/`AdoptionArea` (`internal/hub/init.go:450-528`). Es el resumen del alta (plan de áreas de S24), distinto del avance. Se reutiliza el patrón visual «Axiom no ejecuta nada» + copiar instrucción, no el origen de datos.
- Patrón de puerto/adaptador: `gates_port.go`, `marks_port.go`, `integrations_port.go` (interfaz inyectable con pasarela en `Service`). Para el avance no hace falta un puerto: `adoption.AdoptionStatus` es una función pura sin efectos laterales ni red; basta una costura funcional opcional en las pruebas. `internal/dashboard` ya importa `internal/hub`, que importa `internal/adoption`, así que `dashboard -> adoption` no crea ciclo.

### 2.6 Specs vivas afectadas y siguientes IDs
`axiom.yaml:22`: `id_pattern: "RF-<DOM>-<NN>"`. Los IDs de una delta nueva son provisionales (`prov:<DOM>:<n>`; precedente: `archive-report.md` de `spec-documentos-tipados`, `prov:SPD:1` → `RF-SPD-01`); el archivo asigna el número.

| Capacidad | Requisitos relevantes | Siguiente libre |
|---|---|---|
| `living-documentation` (`RF-LDO`) | RF-LDO-10 (rutas `/api/archive/specs`, `/api/archive/specs/{domain}`, solo dos rutas), RF-LDO-11 (SPA «Especificaciones Vivas») | RF-LDO-12 |
| `local-web-dashboard` (`RF-WEB`) | RF-WEB-07 (navegación), RF-WEB-47 (API niega por defecto), RF-WEB-51 (nombres como un componente), RF-WEB-56 (sondeo con caché), RF-WEB-57 (errores en `ui.log`), RF-WEB-62 (puntero de workspace) | RF-WEB-67 |
| `spec-typed-documents` (`RF-SPD`) | RF-SPD-01 (clave y lista cerrada), RF-SPD-02 (documento tipado, capacidad sin `spec.md`) | RF-SPD-06 |
| `openspec-adoption` (`RF-ADP`) | RF-ADP-08 (`adopt status`, campo `document`) | sin cambio previsto |

Delta mínima prevista: MODIFIED de RF-LDO-10 (el catálogo y el detalle incluyen los documentos tipados; una ruta nueva de avance) y de RF-LDO-11 (el visor lista documentos y entradas; el panel de avance), más ADDED en `living-documentation` y/o `local-web-dashboard` para el aviso de «tipo no activado», el avance de solo lectura y su carga bajo demanda. RF-SPD-02 no cambia; `openspec-adoption` solo se cita.

### 2.7 Pruebas y trinquetes
- Go de `livingdoc`: `service_planning_home_test.go` usa `workspacetest.Embedded/Canonical`, `workspacetest.WriteFile` y un `writeLivingSpec` local (`:15-33`); `indexer_pattern_test.go`, `livingdoc_test.go`. Nada de `go test` local: RED/GREEN en CI.
- Go del panel: `knowledge_assets_test.go` fija lo que `livingdoc.js` e `index.html` no pueden contener: `historial`, `cambios en curso`, `modificará`, `modificara`, `specs afectadas` en `#view-specs` + `livingdoc.js` (`:110-129`); clases heredadas y colores fijos `#rrggbb` en `livingdoc.js` (`:131-154`); exige `renderSpec(content)`, `last_sync`, `total_requirements`. Los textos nuevos de la vista deben respetarlo (cuidado con «cambios en curso» al describir cambios activos).
- JS: `jstest/*.test.mjs` con `node --test` (CI `ci.yml:87`); `AGENTS.md:26` manda extraer la lógica nueva de `screens/` a funciones puras de `core/` (precedente: `core/projectform.js` + `projectform.test.mjs`). `livingdoc.js` hoy no tiene prueba JS.
- Canario de secretos: `secrets_canary_test.go:26-103` y `:107-166`. `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` (en `scripts/pre-pr-guards.txt:14`) lee las rutas **solo de `server.go`** (`registeredRoutes` parsea `server.go`); cada ruta nueva debe clasificarse en `coveredRoutes` o `excludedRoutes` con motivo. Una ruta de avance (solo lectura, no lee integraciones) iría a `excludedRoutes` o a `coveredRoutes`.
- Trinquete de tamaño: `internal/sizeratchet/sizeratchet_test.go:41-47` (ficheros > 800 líneas y funciones ≥ 150; ninguna entrada puede crecer ni aparecer, y si algo encoge la línea base debe bajar en el mismo commit). `.size-baseline.txt:34-37`: `internal/dashboard/server.go 1222`, `internal/dashboard/service.go 1697`, `internal/dashboard/types.go 1015`. Hoy `server.go` mide exactamente 1222 (última línea `:1222`): **cualquier línea nueva falla el trinquete**. `service.go` y `types.go` también están al límite. `livingdoc.js` no cuenta (solo `.go` de producción); `internal/livingdoc/*.go` están muy por debajo de 800.
- Otras guardas de `pre-pr-guards.txt` que rozan este cambio: `TestRepositorySpecIDsAreUnique` y `TestRepositoryLegacyIDResidues` (IDs de las deltas y ejemplos `REQ-…`; la delta no debe usar ejemplos con la forma antigua sin declararlos).

## 3. Opciones de enfoque

### Decisión A: dónde se leen los documentos tipados
| Opción | Pros | Contras | Esfuerzo |
|---|---|---|---|
| A1. Ampliar `livingdoc`: catálogo con `documents[]` (tipo, título, ruta, `enabled`, `entries[]` con título y línea) y detalle con el Markdown de cada documento | Un solo lugar; reutiliza `ParseEntries` y `SpecDocumentTypes`; cambio aditivo del JSON; el dashboard no cambia su firma; CLI no afectada | `livingdoc` pasa a importar `openspecdoc`; hay que reorganizar `ScanSpecs` (capacidades sin `spec.md`) | Medio |
| A2. Que el dashboard lea los `<tipo>.md` por su cuenta | `livingdoc` intacto | Duplica la resolución del planning home y la lista cerrada; rompe «livingdoc es la superficie» del diseño (§5 fila 3) | Medio |

### Decisión B: cómo se entrega el avance de adopción
| Opción | Pros | Contras | Esfuerzo |
|---|---|---|---|
| B1. Ruta propia de solo lectura, p. ej. `GET /api/archive/adoption`, que llama a `adoption.AdoptionStatus` con la config de `effectiveConfig()`/`Locate`, cargada bajo demanda desde un panel plegable de «Specs vivas» | No pesa en la carga del catálogo (coste proporcional al legado, H-96/H-119 fuera de alcance); reutiliza el tipo `adoption.Status` como DTO (esquema ya versionado); lo pendiente se muestra como progreso | Ruta nueva: clasificar en el canario y registrar en `server.go` (1 línea) | Medio |
| B2. Incluir el avance en `GET /api/archive/specs` | Una sola petición | Cada recarga del catálogo recorre el legado completo; el listado del panel se vuelve lento con proyectos grandes | Bajo, pero con riesgo de rendimiento |
| B3. Reimplementar el recuento en el dashboard | Ninguna | Duplicación; riesgo de divergir de la CLI | Alto |

### Decisión C: vista del avance
| Opción | Pros | Contras |
|---|---|---|
| C1. Sección plegable (`<details>`) bajo el resumen de `#view-specs`, con documentos, contadores y unidades por estado | Cabe en `view-specs` sin tocar el router; carga al abrir | Hay que cuidar el vocabulario prohibido de `knowledge_assets_test.go` |
| C2. Ruta propia `#/adopcion` | Más espacio | Toca `core/router.js`, `main.js` y la navegación (RF-WEB-07); más superficie |

### Decisión D: tipo presente pero no activado
- D1 (recomendada): listarlo igualmente, marcado `enabled: false`, y añadir un aviso al catálogo (patrón de `Warnings`) que nombre el tipo y la clave `sdd.spec_documents`. Coherente con `specClaims` (no ocultar lo existente) y con «informativo, nunca falla» de `livingdoc` (RF-LDO-03).
- D2: ocultarlo. Esconde datos reales y desorienta cuando la activación se retira después.

## 4. Recomendación

A1 + B1 + C1 + D1:

1. `internal/livingdoc`: nuevo `typed.go` (lectura de `<tipo>.md` de la lista cerrada de `workspace.SpecDocumentTypes()` con `openspecdoc.ParseEntries`; `enabled` según `loc.Declarations.SDD.SpecDocuments`), campos aditivos en `LivingSpecEntry` y `LivingCatalog` (p. ej. `documents`, `total_entries`), `ScanSpecs` que reconozca capacidades con solo documentos tipados, y `GetSpecDetail` que devuelva también los documentos (la capacidad sin `spec.md` ya no es 404 si tiene documentos). Un `<tipo>.md` ilegible es aviso, no fallo.
2. Detalle: ampliar la respuesta de `GET /api/archive/specs/{domain}` (aditivo, mantiene `entry` y `content`) en vez de subrutas, porque `panelName` valida un solo componente de ruta (RF-WEB-51).
3. Avance: servicio nuevo en un fichero nuevo (`service_adoption.go`) que usa `effectiveConfig()`/`workspace.Locate` y `adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)`; handler en fichero nuevo; ruta `GET /api/archive/adoption`; clasificación en el canario. Sin puerto: es una función pura de solo lectura.
4. UI: lógica pura en `core/` (agrupar entradas por documento, contar y etiquetar los estados), probada con `node --test`; `livingdoc.js` solo la pinta. Panel de avance plegable en `#view-specs`, cargado al abrirlo, con vacío explícito («sin documentos del legado»).
5. Trinquete: `server.go` está al límite exacto. Para registrar la ruta, mover `handleArchiveSpecs` y `handleArchiveSpecDetail` (`server.go:848-879`, ~32 líneas) a un fichero nuevo y bajar a mano la entrada de `server.go` en `.size-baseline.txt` a la nueva longitud exacta (sin `go test` local no se puede regenerar con `AXIOM_SIZE_BASELINE=update`). `service.go` y `types.go` no deben tocarse: el estado nuevo del servicio (si lo hubiera) obliga a ampliar `Service`, por lo que se evita (sin caché propia; la carga bajo demanda ya acota el coste).

## 5. Riesgos

- **Trinquete de tamaño** (`server.go` 1222, `service.go` 1697, `types.go` 1015): cualquier línea nueva en ellos falla `TestProductionSizesDoNotGrow` en la CI. Mitigación en la sección 4.5. Es el riesgo más probable de un fallo de CI.
- **Coste de `adopt status`** (H-96 abierto, H-119 fuera de alcance): lee todo `sdd.legacy_sources` y archivados por petición. Mitigación: ruta propia bajo demanda, nunca dentro del catálogo ni del sondeo. Sin caché ni ejecución compartida porque `Service` no admite campos nuevos sin crecer; si el coste molestara, es seguimiento aparte.
- **Capacidad sin `spec.md`**: `ScanSpecs` y `GetSpecDetail` suponen `spec.md`; cambiar el recorrido puede alterar el catálogo de proyectos sin documentos tipados. Hay que fijar con pruebas que, sin la clave y sin ficheros `<tipo>.md`, el catálogo es idéntico (byte a byte) al actual.
- **Caracteres y rutas**: el nombre de dominio y de tipo salen del sistema de ficheros; el detalle debe seguir usando `pathsafe.Join` y no aceptar un tipo arbitrario (solo la lista cerrada).
- **`knowledge_assets_test.go`**: vocabulario prohibido y clases heredadas en la vista de specs; el texto nuevo debe respetarlas.
- **Canario de secretos**: la ruta nueva debe clasificarse y la lectura de `axiom.yaml` del avance no debe devolver el bloque `integrations:` (el DTO es `adoption.Status`, sin config).
- **Guardas de IDs**: la delta de este cambio debe evitar ejemplos con la forma antigua `REQ-n.m` o declararlos como en `e183f380d`.
- Fuera de alcance, solo anotado: H-119 (coste de `sddstatus.Resolve` en la primera carga del listado), H-121 (`sdd status` solo cuenta `spec.md` como delta) y H-123 (`archive-compose` no compone documentos tipados); el panel de avance roza H-96 por el recorrido sin tope.

## 6. Desviaciones del diseño H-95

El diseño (`DISENO-H95.md` §2 «Panel», §4 `adopt status`, §5 fila 3) sigue valiendo. Observaciones, no contradicciones:

1. §5 fila 3 nombra `internal/livingdoc` e `internal/dashboard`; el cambio además consume `internal/adoption` (que ya existe y es de dominio) y, por el trinquete, reorganiza ficheros de `internal/dashboard`.
2. §4 dice que la fuente de `adopt status` son los inventarios archivados y los `Origen:` de la spec viva; en `main` también cuenta el recorrido de `sdd.legacy_sources` (S22/RF-ADP-08), con coste proporcional al legado. El panel debe tratarlo como carga bajo demanda.
3. §2 permite documentos tipados sin `spec.md`, pero el catálogo de `main` los haría invisibles (sección 1): es un requisito implícito del panel, no un cambio de diseño.
4. §4 «la UI lo muestra como avance de la adopción» no concreta si lleva `adoptions[].document`; el JSON de `main` ya lo trae (S23) y el panel debe mostrarlo (entrada de qué tipo de documento).

## 7. Preguntas de producto abiertas

Ninguna que bloquee. Decisiones tomadas por defecto en la recomendación y fáciles de revisar en `spec`: mostrar los documentos de tipo no activado con aviso (D1), y mostrar entradas por título sin cuerpo en el listado (el cuerpo se ve en el detalle del dominio).

## Listo para propuesta

Sí. El orquestador puede pasar a `sdd-propose` con A1 + B1 + C1 + D1, destacando el trinquete de `server.go` y la carga bajo demanda del avance.
