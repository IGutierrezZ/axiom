# Diseño: adopción por secciones de un documento compartido y lectura completa del legado

## Enfoque técnico

El cambio aplica las aproximaciones 1 y 3 de la exploración y el diseño H-95 aprobado (§3 y §4), sin desviaciones funcionales:

1. **El alcance se filtra en el escaneo.** `adopt scan --source <documento>#<ancla>` guarda en `Source.Units` solo las unidades de la sección (y de sus subsecciones) y en `Inventory.Scope` la entrada `ruta#ancla`. Como `checkCoverage`, `checkProjectIDs` y `checkOriginIDs` ya parten de `inv.Sources`, quedan acotados sin cambiar su lógica. Para delimitar la sección, `Unit` gana un nivel no exportado (sin YAML ni JSON: el formato `v1` del inventario no cambia), y `internal/adoption/section.go` reúne la delimitación (`SectionUnits`) y la huella por sección (`SectionDigest`), que comparten `scan` y `check`.
2. **Las unidades reclamadas por otros cambios se leen de forma literal.** `internal/adoption/claims.go` (`ReadClaims`) recoge los `Origen:` de las deltas y los `## Descartado` de `adoption.md` de los cambios activos y archivados, y los `Origen:` de la spec viva. Lo usan la regla nueva `unit_already_adopted` de `adopt check` (activos y archivados, excluido el propio cambio) y el verbo nuevo `adopt status` (solo archivados y spec viva).
3. **`adopt status`** (`internal/adoption/status.go` y `internal/cli/archive_adopt_status.go`) cruza los documentos del legado con las unidades reclamadas y cuenta, por documento, las adoptadas, las descartadas y las pendientes. Es de solo lectura y termina con `0`.
4. **El legado tiene un recorrido propio** en `internal/adoption/legacy.go`, sin tope de candidatos ni filtro de origen, con las mismas exclusiones que el escaneo (predicados compartidos). `resolveSources` recibe la etiqueta del origen (`--source` o `sdd.legacy_sources`, H-77). Una auditoría que no lee contenido (`AuditLegacy`) alimenta los avisos de `workspace validate` y `doctor` (carpeta grande, binarios, rutas ausentes), y `archive integrate`/`sdd archive-integrate` avisan de los binarios y de los ficheros omitidos (H-78).
5. **`PatternProposal.Templates`** propone una plantilla por esquema (H-75); `Template` conserva la primera.
6. **Spec viva (H-65):** edición manual del título y de la tabla «Requerimientos de un vistazo» de `openspec/specs/openspec-adoption/spec.md`.

Requisitos que cubre (deltas de la fase `spec`): `openspec-adoption` RF-ADP-01, RF-ADP-03, RF-ADP-04 y RF-ADP-07 (MODIFIED), RF-ADP-08 (ADDED); `requirement-identifiers` RF-RID-18 (MODIFIED).

Superficie prohibida respetada: no se edita `internal/workspace/sdd.go`, `internal/livespec/**`, `internal/openspecdoc/**` ni `internal/hub/**`, ni la línea 20 de `internal/assets/skills/sdd-spec/references/openspec-adoption.md`. De `internal/openspecdoc` solo se consumen `ParseDelta` y `ParseCanonical`.

## Decisiones de arquitectura

### Decisión 1: el alcance por sección se filtra en el escaneo, con un nivel no exportado en `Unit`

**Elección**: `Unit` gana el campo no exportado `level int` (1–3 para H1–H3; 0 para la unidad de fichero entero). `Units` lo rellena. `SectionUnits(units, anchors)` devuelve, en orden de documento y sin repetir, la unidad de cada ancla y las siguientes hasta la primera de nivel igual o menor. Los encabezados H4 o inferiores no son unidades y su texto pertenece a la sección que los contiene. `addNamed` guarda en `Source.Units` solo ese subconjunto.
**Alternativas consideradas**: (a) un inventario completo con una marca «dentro del alcance» por unidad, que cambia el esquema y obliga a filtrar en cada regla de `check`, con el riesgo de olvidar una; (b) un `Level` exportado con `yaml:"-"`, que expone un dato que ningún consumidor externo necesita.
**Motivo**: el inventario pasa a ser exactamente lo que el cambio debe cubrir, `check` casi no cambia y el YAML no varía: `yaml.v3` y `encoding/json` ignoran los campos no exportados. Coste asumido: `TestScan_...` de `scan_test.go:145-152`, que compara `[]Unit` con `reflect.DeepEqual`, añade el nivel a `want` (prueba del mismo paquete; no cambia de semántica).

### Decisión 2: el ancla se separa en `resolveSources`, que recibe el tipo de origen

**Elección**: `resolveSources(absRoot, realRoot string, raw []string, kind sourceKind)`, con `sourceKind{label string; anchors bool}` y dos valores del paquete: `scanSources{label: "--source", anchors: true}` y `legacySources{label: LegacySourcesKey, anchors: false}`. Con `anchors`, si el texto contiene `#` y no existe un fichero con ese nombre literal, se separa con `strings.LastIndex(raw, "#")` (como `splitAnchor`, `discards.go:102-107`). El resto de comprobaciones (fuera del workspace, directorios excluidos, existencia, enlaces y extensión) se aplica a la ruta ya separada. `scanSource` gana `anchors []string` (ordenadas y sin repetir) y `whole bool`: si una entrada nombra el documento sin ancla, `whole` absorbe sus anclas.
Rechazos, todos antes de escribir y con la etiqueta y la entrada originales: ancla vacía (`doc.md#`), ancla sobre una carpeta, ancla sobre un binario (`.docx`, `.xlsx` o `.pdf`) y ancla sobre un documento que ya está dentro de una carpeta del mismo alcance (decisión 3). El ancla inexistente se rechaza en `addNamed`, que es quien lee el documento (decisión 5).
**Alternativas consideradas**: separar el ancla en `Scan` antes de `resolveSources`, que duplica el bucle de validación; aceptar `#` también en `sdd.legacy_sources`, algo que nadie ha pedido y que complica la lectura de IDs.
**Motivo**: un único punto de normalización, el mismo que ya valida cada entrada, y la etiqueta parametrizada que pide H-77 sin duplicar mensajes.

### Decisión 3: un documento con ancla dentro de una carpeta del mismo alcance se rechaza

**Elección**: `--source docs --source docs/req.md#area-a` falla así: «`--source docs/req.md#area-a` está dentro de la carpeta `docs`, que el alcance ya recorre entera; quita una de las dos entradas».
**Alternativas consideradas**: que la carpeta absorba el ancla (si el recorrido de la carpeta descarta el documento por nombre o por exclusión, el ancla pedida se perdería en silencio); que el ancla gane (la carpeta dejaría de significar «todo»).
**Motivo**: es determinista y mantiene una regla simple en la que se apoya la vigencia (decisión 4): un documento está en el inventario entero o por anclas, nunca de las dos formas.

### Decisión 4: la vigencia por sección se calcula con `SectionDigest` y se deriva del alcance

**Elección**:
- `SectionDigest(text string, anchors []string) (string, error)`: normaliza `\r\n` a `\n`, calcula el rango de líneas de cada sección (desde la línea del encabezado hasta la anterior al siguiente encabezado H1–H3 de nivel igual o menor, o hasta el final), fusiona los rangos anidados, los ordena en orden de documento y devuelve el SHA-256 hexadecimal de la concatenación de esas líneas, cada una seguida de `\n`. Con varias anclas del mismo documento el resultado es un único `Source` por ruta, con las unidades de todas sus secciones, y la huella cubre la concatenación sin duplicar una sección anidada en otra (decisión 1 del orquestador).
- `ScopeAnchors(scope []string, rel string) []string` devuelve las anclas de las entradas `rel#<ancla>` del alcance; `nil` significa documento entero.
- `scan` (en `addNamed`) usa `SectionDigest` cuando el origen trae anclas; sin ancla, el SHA-256 del fichero entero, como hoy.
- `check` (vigencia en `checkCoverage`) llama a `ScopeAnchors(inv.Scope, src.Path)`: sin anclas compara el SHA-256 del fichero (sin cambios); con anclas recalcula `SectionDigest` sobre el contenido actual. Un ancla que ya no existe es `inventory_stale` («el ancla `#x` del alcance ya no existe en `<ruta>`») con la continuación que repite los `--source` con su ancla.
**Alternativas consideradas**: el SHA-256 del fichero entero también con ancla (cualquier edición de otra área dejaría desactualizado el inventario: falsos `inventory_stale`); guardar en el inventario un campo nuevo con las anclas o el modo de la huella (cambio de formato innecesario, porque el alcance ya lo dice).
**Motivo**: editar otra sección no invalida el inventario de esta área (decisión 1 del orquestador). La normalización de fin de línea vuelve la huella estable ante `core.autocrlf`. Que scan y check usen la misma función garantiza que coincidan. Sin ancla nada cambia, así que los inventarios existentes siguen vigentes.

### Decisión 5: el error de ancla inexistente lista las anclas válidas con un tope de presentación

**Elección**: `SectionUnits` y `SectionDigest` devuelven `*AnchorError{Missing, Valid []string}`. `addNamed` lo formatea con la etiqueta: «`--source docs/req.md#area-z`: el ancla `#area-z` no existe en `docs/req.md`; anclas válidas: `#doc`, `#area-a`, … (N en total); consulta la lista completa con `axiom archive adopt scan --source docs/req.md`». Se listan las 20 primeras en orden de documento y el total. Si el documento no tiene encabezados H1–H3, el mensaje dice que no admite ancla.
**Alternativas consideradas**: listar todas las anclas (un documento de cientos de encabezados haría ilegible el error).
**Motivo**: cumple el rechazo que nombra la fuente y orienta a la persona; la lista completa sale del mismo `scan` sin ancla. Si la spec exige la lista completa sin tope, basta con quitar el tope (ver «Preguntas abiertas»).

### Decisión 6: un `Origen:` a otra sección del mismo documento es un fallo `origin`

**Elección**: en `checkOrigin` (`check.go:347-395`), después de comprobar que el ancla existe en el documento, si la ruta está en el inventario (`invPaths`) y `unitKey(rel, ancla)` no está en `invUnits`, falla con `origin`: «el `Origen:` del requisito «X» cita `#area-b`, que existe en `docs/req.md` pero está fuera del alcance del inventario (`docs/req.md#area-a`); cita una unidad del alcance o amplía el alcance con `axiom archive adopt scan --change <c> --source docs/req.md#area-a --source docs/req.md#area-b`». La continuación se construye con `SourceFlags`, como en `outsideInventory`. Con un documento inventariado entero todas sus anclas H1–H3 están en `invUnits`, así que la comprobación solo dispara con alcances por sección.
**Alternativas consideradas**: reutilizar `outsideInventory`, que compara solo la ruta y no distingue el ancla.
**Motivo**: es el cambio mínimo, con el mismo patrón de continuación que ya usa `outsideInventory`.

### Decisión 7: «cubre» se lee de forma literal, con un lector común de unidades reclamadas

**Elección**: `ReadClaims(planningHome string, opts ClaimOptions) ([]Claim, error)` en `internal/adoption/claims.go`:
- Activos (solo con `opts.IncludeActive`): `<planningHome>/changes/<c>/`, excepto `archive` y `opts.ExcludeChange`.
- Archivados: `<planningHome>/changes/archive/<AAAA-MM-DD>-<c>/` (expresión `^\d{4}-\d{2}-\d{2}-(.+)$`; el nombre del cambio es el resto).
- De cada cambio: los `Origen:` de los requisitos ADDED y MODIFIED de `specs/<capacidad>/spec.md` (`openspecdoc.ParseDelta` y `ParseOrigins`) y cada viñeta de `## Descartado` de `adoption.md` (`ReadDiscards`), tenga motivo o no.
- Spec viva: los `Origen:` de `<planningHome>/specs/<capacidad>/spec.md` (`openspecdoc.ParseCanonical` y `ParseOrigins`), con `Change` vacío.
- El inventario de otro cambio nunca reclama nada.
- Rutas normalizadas con `filepath.Clean` y `/`. Un fichero ilegible es un error (cierre en falso: ignorarlo dejaría pasar una doble adopción). Una carpeta `changes/` o `specs/` ausente no reclama nada.

`unit_already_adopted` (en `adoptcheck/check_claims.go`, `checkAlreadyAdopted`, llamado desde `Check` tras `loadInventory`) emite un fallo por unidad del inventario reclamada. El sujeto es `<ruta>#<ancla>` y el detalle nombra todos los reclamantes en orden estable: el cambio, si está activo o archivado, si se trata de `Origen:` o de descarte, y la capacidad y el requisito. Una reclamación de la spec viva sin cambio se nombra como «la spec viva (capacidad `x`, requisito «…»)». La continuación es «acota el alcance a las secciones pendientes con `axiom archive adopt scan --change <c> --source <documento>#<ancla>` (consulta `axiom archive adopt status`)». Sin inventario, la regla no se evalúa.
**Alternativas consideradas**: que el inventario de un activo reserve sus unidades (recomendación de la exploración, descartada por la decisión 2 del orquestador: un inventario es un borrador y bloquearía a otras áreas sin haber adoptado nada); un fallo por pareja unidad-reclamante (más ruido sin más información).
**Motivo**: es la misma semántica de «cubrir» que ya usa la cobertura. Excluir el propio cambio por nombre basta, porque `check` solo se ejecuta sobre cambios activos. Límite conocido: entre `sdd archive-integrate` y el movimiento a `archive/`, la spec viva ya contiene los `Origen:` del propio cambio; en esa ventana `check` también falla por `uniqueness` (`check.go:260`), así que no se añade un caso especial.

### Decisión 8: `adopt status` cruza documentos del legado con unidades reclamadas por archivados y spec viva

**Elección**: `AdoptionStatus(root, planningHome string, opts StatusOptions) (Status, error)` en `internal/adoption/status.go`.
- **Documentos**: los ficheros del recorrido del legado (`sdd.legacy_sources`, decisión 9), más las rutas de `Sources` de los inventarios archivados y las rutas de las reclamaciones (`ReadClaims` sin activos).
- **Unidades**: las `Units` del fichero actual, o una unidad de fichero entero para un binario.
- **Estado de cada unidad**: `adopted` si la reclama un `Origen:` archivado o de la spec viva; si no, `discarded` si la descarta un archivado; si no, `pending`. Las adopciones se deduplican por (capacidad, requisito); se prefiere la entrada que conoce el cambio.
- **Avisos, nunca fallos**: un ancla reclamada que ya no existe en el documento; un documento reclamado que ya no existe (se informa con `exists: false` y sus unidades reclamadas); un fichero de más de 32 MiB; un error de `sdd.legacy_sources` (con la etiqueta de la clave), y una ruta reclamada fuera del workspace o que sale de él por un enlace simbólico (`insideWorkspace`/`ResolveInside`): se omite y nunca se lee.
- **Salida**: esquema JSON `axiom.openspec-adoption-status/v1`, documentos ordenados por ruta y unidades en orden de documento.
- **CLI**: `axiom archive adopt status [--path|--cwd <ruta>] [--json]`. No acepta `--change`, `--source` ni `--exclude` (la bandera no se registra para `status`). Termina con `0` aunque haya pendientes y no escribe nada.

**Alternativas consideradas**: una columna informativa «en curso» para los activos (descartada por la decisión 3 del orquestador); que lo pendiente devuelva `1` (contradice «lo pendiente es progreso»).
**Motivo**: es lo que fijan el diseño H-95 §4 y la decisión 3 del orquestador. Las unidades totales salen del fichero actual para medir el avance del documento entero, no del área de un inventario. La comprobación de contención impide leer fuera del workspace a partir de un `Origen:` ajeno.

### Decisión 9: un recorrido propio del legado, con las exclusiones del escaneo compartidas

**Elección**: `walkLegacy(root string, sources, contextPaths []string, visit func(legacyFile) error) error` (no exportada) resuelve con `legacySources` y recorre las carpetas con los predicados que `scanner.walk` también usa tras extraerlos:
- `skipDir(rel, name string, exclude map[string]bool, noDefaults bool) bool`: `excludedDirs`, directorios ocultos, `defaultExcludedDirs` y rutas de `technical_context`; la carpeta de partida nunca se excluye.
- `candidateKind(name string) (textual, binary bool)`: extensiones admitidas y `toolingTextNames`.

El recorrido no tiene contador de candidatos ni filtro de origen (`sourceNamePattern` o `foreignIDPattern`) y resuelve los enlaces con `ResolveInside`. Sobre él:
- `LegacyIDs(root string, sources, contextPaths []string, pattern reqid.Pattern) (LegacyRead, error)`: lee todo fichero de texto de hasta 32 MiB (`maxSourceFileSize`, nombrado o recorrido) y reconoce los IDs con el patrón del proyecto. Un fichero mayor o ilegible se omite con aviso en `LegacyRead.Warnings`. Los binarios se resumen en un aviso (recuento y hasta tres ejemplos). Solo una entrada inválida de `sdd.legacy_sources` es error.
- `AuditLegacy(root string, sources, contextPaths []string) []string`: resuelve cada entrada por separado (una entrada ausente o inválida es un aviso, no un error), cuenta los candidatos de cada entrada sin leer contenido y deja de contar al superar `maxFiles`, aunque sigue recorriendo para listar los binarios. Devuelve los avisos ya redactados.

**Alternativas consideradas**: parametrizar `scanner.walk` con «sin tope y sin filtro» (menos código, pero mezcla dos políticas en un recorrido ya complejo); seguir usando `Scan` desde `LegacyIDs` (es la causa de H-96).
**Motivo**: el archivo nunca se bloquea por el tamaño de la carpeta. El legado con prefijo propio (`KV-001`) ocupa sus números porque se lee todo texto, y `technical_context` queda excluido. El límite de 32 MiB para todo el legado evita omitir con aviso documentos de 2–32 MiB cuyos números quedarían libres, que es el fallo que se corrige. Una prueba común de exclusiones mantiene alineados los dos recorridos.

### Decisión 10: los errores del legado nombran `sdd.legacy_sources` (H-77)

**Elección**: la constante `LegacySourcesKey = "sdd.legacy_sources"`. Todos los mensajes de `resolveSources` y de la lectura del legado usan `kind.label`, y ninguno dice `--source`. `legacyRequirementIDs` conserva su envoltorio («…declarados en sdd.legacy_sources (axiom.yaml) no se pueden leer: …»). Los mensajes de `scan` no cambian, incluidos el aviso de 2 MiB y `LimitError`, que el hub sigue esperando con `--source` (`internal/hub/adoption_summary_test.go:29`).
**Alternativas consideradas**: reescribir el error en `internal/cli` con `strings.Replace` (frágil).
**Motivo**: es la parametrización que pide la aproximación del orquestador para H-77.

### Decisión 11: aviso de carpeta grande con el tope del escaneo; `validate` y `doctor` comparten el ayudante

**Elección**:
- El umbral es el tope existente: una entrada de `sdd.legacy_sources` con más de `maxFiles` (2000) candidatos, la misma condición con la que `adopt scan --source <entrada>` falla con `LimitError`. Aviso: «sdd.legacy_sources: `<entrada>` tiene más de 2000 ficheros candidatos; `archive-integrate` la lee entera, pero `axiom archive adopt scan --source <entrada>` no puede inventariarla de una vez: adóptala por subcarpetas o por secciones (`--source <documento>#<ancla>`)». Solo es un aviso.
- El ayudante exportado `cli.LegacySourceWarnings(loc workspace.Location) []string` envuelve `AuditLegacy` con `loc.WorkspaceRoot`, `loc.Declarations.SDD.LegacySources` y `technicalContextPaths(loc.Declarations.TechnicalContext)`. Sin la clave devuelve `nil`.
  - Llamante 1: `runWorkspaceValidate`, a través del envoltorio `validateDeclarations(cfg, baseDir)` (ver trinquete), que añade los avisos del legado a los de `ValidateDeclarationPaths`. Resuelve `loc` con `workspace.Locate(baseDir)` y, si falla, no añade nada: `validate` ya informa de la configuración.
  - Llamante 2: `checkWorkspaceConfig` (`internal/cli/doctor_workspace.go:67-84`), que los añade a `report.Warnings` antes de decidir el estado.
- **Trinquete de tamaños:** `cmd/axiom/main.go` (2048 líneas) está en `.size-baseline.txt` y no puede crecer. `runWorkspaceValidate` NO se mueve (decisión del orquestador: la sesión paralela S16 corrige `validationTarget` en ese mismo bloque de `main.go`, y moverla provocaría un conflicto de fusión de toda la función). En `main.go` solo cambia una línea, la `:523`: `workspace.ValidateDeclarationPaths(cfg, baseDir)` pasa a `validateDeclarations(cfg, baseDir)`, una función nueva en `cmd/axiom/workspace_validate_legacy.go` que devuelve los errores y avisos de `ValidateDeclarationPaths` más `cli.LegacySourceWarnings(loc)`. `main.go` no crece y `.size-baseline.txt` no cambia.

**Alternativas consideradas**: un umbral propio configurable (sin demanda); añadir el aviso dentro de `main.go` (rompe el trinquete, y AGENTS.md prohíbe compensarlo quitando líneas en blanco o comentarios); llamar a `ValidateDeclarationPaths` desde `doctor` (toca `internal/workspace`, fuera de la aproximación).
**Motivo**: es la decisión 4 del orquestador. Un ayudante y dos llamantes de producción evitan duplicar la redacción y cumplen la regla de código muerto. Mover la función es lo que AGENTS.md pide al tocar un fichero de la línea base («se trocea lo que se toca»).

### Decisión 12: el aviso de binarios de `archive-integrate` sale por stdout en texto y por stderr con `--json`

**Elección**: `legacyRequirementIDs(loc, pattern) (ids, warnings []string, err error)`.
- `RunArchiveIntegrate(args, stdout)` pasa a delegar en `runArchiveIntegrate(args, stdout, stderr io.Writer)` con `os.Stderr`, y `RunSDDArchiveIntegrate` en `runSDDArchiveIntegrate(args, stdout, os.Stderr)` (precedente: `runSDDArchiveComposeWithStderr`, `internal/cli/sdd_archive_compose.go:36,52`). Las firmas públicas y el despacho de `main.go` no cambian.
- Tras leer el legado, cada aviso se escribe como `Aviso: <texto>` en stdout sin `--json`, o en stderr con `--json`, de modo que el JSON de stdout siga siendo válido. El archivo no se bloquea.
- Comandos afectados: `axiom archive integrate --odd <feature>` y `axiom sdd archive-integrate`.

**Alternativas consideradas**: un campo en el informe JSON (el informe pertenece a `livespec`, superficie prohibida); omitir el aviso con `--json` (deja ciego a quien automatiza).
**Motivo**: es la decisión 5 del orquestador, sin tocar `livespec`. La función interna con `stderr` tiene un llamante de producción (la pública) y es la que usan las pruebas.

### Decisión 13: `Templates`, una plantilla por esquema y todo o nada

**Elección**: en `ProposePattern`, los IDs propios se agrupan por esquema: (prefijo, separador, presencia de dominio y separador tras el dominio).
- Cada grupo da su plantilla con `buildTemplate` y `numberMarker`, y se valida con `validateTemplate`. La lista se ordena por número de IDs del grupo (de mayor a menor) y, a igualdad, alfabéticamente; después se valida entera con `reqid.ParseList`, comprobando que todo ID propio es válido con el patrón compuesto.
- Si todos los esquemas son expresables: `Templates` es la lista, `Template = Templates[0]` y no hay conflictos `mixed_*`.
- Si alguno no lo es: no hay plantilla ni lista, y quedan los `mixed_*` de hoy más el `template_invalid` del grupo que falla.
- `unitConflicts` recibe la lista y compara por (serie, número) con el patrón compuesto.
- `PatternProposal` gana `Templates []string` con `yaml:"templates,omitempty" json:"templates,omitempty"` (aditivo; con un solo esquema, una plantilla).

Consumidores:
- `failPatternUndeclared` (`check_ids.go:229-267`): sin declaración propone `id_pattern: "<una>"` o `id_pattern: ["A", "B"]`; con declaración, añade a la lista declarada las plantillas propuestas que falten, sin repetir (`ParseList` rechaza las repetidas).
- `adoptPatternBlock` (`archive_adopt.go:276-325`): imprime `plantillas: A, B` y el bloque que se copia en forma de lista.
- `declaredPatternReport`: `MatchesProposal` es verdadero si todas las plantillas propuestas están en la lista declarada.

**Alternativas consideradas**: una lista parcial con los esquemas expresables (haría declarar un patrón que sigue sin reconocer parte del origen); conservar el patrón único y el rechazo de la mezcla (es H-75).
**Motivo**: es la decisión 6 del orquestador. `sdd.id_pattern` ya admite una lista y la primera es la canónica para los IDs nuevos, así que la más frecuente va primero. Con «todo o nada» se mantienen el invariante `Template == Templates[0]` y la semántica actual de «sin plantilla».

### Decisión 14: la tabla «de un vistazo» se edita a mano

**Elección**: se edita a mano, en el commit de documentación del cambio, el título (`spec.md:1`) y la tabla (`:23-32`) de `openspec/specs/openspec-adoption/spec.md` para añadir RF-ADP-07 y RF-ADP-08. Antes de archivar se comprueba con `axiom sdd archive-integrate --check`.
**Alternativas consideradas**: una delta (no puede: `Compose` conserva literalmente toda sección que no sea `### Requirement:`, `internal/openspecdoc/compose.go:89-99`).
**Motivo**: es la única vía sin tocar `openspecdoc` y ningún código lee esa tabla.

## Flujo de datos

```
adopt scan --source docs/req.md#area-a --change c
  resolveSources(kind=scanSources) ── separa ancla, valida ruta ── scanSource{rel, anchors, whole}
        │
        ▼
  addNamed ── Units(text) (con level) ── SectionUnits(anclas) ── Source.Units (solo el alcance)
        │                               └─ SectionDigest(anclas) ── Source.SHA256
        ▼
  Inventory{Scope: ["docs/req.md#area-a"], Sources, ProposedIDPattern{Template, Templates}}
        │  (escribe adoption-inventory.yaml)
        ▼
adopt check --change c
  loadInventory ── invUnits/invPaths (solo el alcance)
  checkOrigins ── checkOrigin (+ ancla de otra sección → origin)
  checkAlreadyAdopted ── ReadClaims(activos+archivados, excluye c) ── unit_already_adopted
  checkCoverage ── vigencia: ScopeAnchors → SHA del fichero | SectionDigest
  checkProjectIDs ── ProposePattern(Templates) ── pattern_undeclared con lista

adopt status
  walkLegacy(sdd.legacy_sources) ──┐
  inventarios archivados (rutas) ──┼─► documentos ── Units(fichero actual)
  ReadClaims(archivados + spec) ───┘        │
                                            ▼
                          adoptada / descartada / pendiente + avisos ─► texto | JSON (exit 0)

archive integrate / sdd archive-integrate
  legacyRequirementIDs ── LegacyIDs(walkLegacy, sin tope, todo texto ≤ 32 MiB)
        ├─ ids ─► livespec.LoadRegistry(Legacy)
        └─ avisos (binarios, omitidos) ─► stdout (texto) | stderr (--json)

workspace validate / doctor
  cli.LegacySourceWarnings(loc) ── AuditLegacy (cuenta sin leer) ─► report.Warnings
```

## Cambios por fichero

| Fichero | Acción | Descripción |
|---|---|---|
| `internal/adoption/inventory.go` | Modificar | `Unit.level` no exportado; comentarios de `Scope` (`ruta#ancla`) y de `Source.SHA256` (por sección con ancla). |
| `internal/adoption/scan.go` | Modificar | `Units` rellena `level`; `resolveSources` con `sourceKind` y anclas (decisiones 2 y 3); `scanSource.anchors/whole`; el alcance emite `ruta` o `ruta#ancla`; `addNamed` acota unidades y huella; se extraen `skipDir` y `candidateKind` y `walk` los usa. |
| `internal/adoption/section.go` | Crear | `SectionUnits`, `SectionDigest`, `ScopeAnchors` y `AnchorError`. |
| `internal/adoption/claims.go` | Crear | `Claim`, `ClaimOptions`, `ReadClaims` y el listado de cambios archivados. |
| `internal/adoption/status.go` | Crear | `StatusSchema`, `Status`, `DocumentStatus`, `UnitStatus`, `StatusOptions` y `AdoptionStatus`. |
| `internal/adoption/legacy.go` | Modificar | `LegacySourcesKey`, `walkLegacy`, `LegacyIDs` (nueva firma y `LegacyRead`) y `AuditLegacy`. |
| `internal/adoption/pattern.go` | Modificar | `Templates`, agrupación por esquema, orden, validación con `ParseList` y `unitConflicts` con lista. |
| `internal/adoption/adoptcheck/check.go` | Modificar | `RuleUnitAlreadyAdopted = "unit_already_adopted"`; llamada a `checkAlreadyAdopted`; fallo `origin` por ancla fuera del alcance; vigencia con `ScopeAnchors`/`SectionDigest`. |
| `internal/adoption/adoptcheck/check_claims.go` | Crear | `checkAlreadyAdopted`. |
| `internal/adoption/adoptcheck/check_ids.go` | Modificar | `failPatternUndeclared` con `Templates`. |
| `internal/cli/archive_adopt.go` | Modificar | `status` en el `switch`, mensajes y ayuda (`<scan\|check\|status>`, `--source <documento>#<ancla>`, `unit_already_adopted`); banderas por verbo en `parseAdoptArgs`; `adoptCommandLine("status")`; `adoptPatternBlock` y `declaredPatternReport` con lista. |
| `internal/cli/archive_adopt_status.go` | Crear | `runArchiveAdoptStatus` y `adoptStatusText`. |
| `internal/cli/legacy_ids.go` | Modificar | `legacyRequirementIDs` devuelve avisos y pasa `ContextPaths`; `LegacySourceWarnings(loc)`. |
| `internal/cli/archive_integrate.go` | Modificar | `runArchiveIntegrate(args, stdout, stderr)` y escritura de avisos. |
| `internal/cli/sdd_archive_integrate.go` | Modificar | `runSDDArchiveIntegrate(args, stdout, stderr)` y escritura de avisos. |
| `internal/cli/doctor_workspace.go` | Modificar | `checkWorkspaceConfig` añade `LegacySourceWarnings(loc)`. |
| `cmd/axiom/workspace_validate_legacy.go` | Crear | `validateDeclarations(cfg, baseDir)`: `ValidateDeclarationPaths` más los avisos del legado. |
| `cmd/axiom/main.go` | Modificar | Solo la línea `:523` (llamada a `validateDeclarations`) y la línea de ayuda de `archive adopt` (`:138`, nombra `status`), sin añadir líneas. |
| `internal/workspace/sdd_legacy.go` | Modificar (comentario) | Comentario obsoleto de `:13` (sin cambio de código). |
| `internal/settings/catalog.go` | Modificar | Efecto de `sdd.legacy_sources` (`:127`): sin tope, avisos de carpeta grande y de binarios. |
| `axiom.example.yaml` | Modificar | Comentario de `legacy_sources` (`:164-171`). |
| `openspec/specs/openspec-adoption/spec.md` | Modificar a mano | Título y tabla «de un vistazo» con RF-ADP-07 y RF-ADP-08. |
| `docs/manual-de-inicio.md`, `docs/migracion-sdd-propio.md`, `docs/usage.md` | Modificar | Ver «Documentación por pieza». |
| `internal/assets/skills/sdd-spec/references/openspec-adoption.md` (excepto `:20`), `sdd-spec/SKILL.md`, `sdd-propose/SKILL.md`, `sdd-archive/SKILL.md`, `sdd-archive/references/technical-context-integration.md`, `_shared/project-baseline-convention.md` | Modificar | Flujo por áreas, `unit_already_adopted` y `adopt status`. |
| Pruebas (ver «Estrategia de pruebas») | Crear/Modificar | Ver «Estrategia de pruebas». |

## Interfaces y contratos

```go
// internal/adoption/inventory.go
type Unit struct {
	Anchor     string   `yaml:"anchor" json:"anchor"`
	Title      string   `yaml:"title" json:"title"`
	Line       int      `yaml:"line" json:"line"`
	ForeignIDs []string `yaml:"foreign_ids,omitempty" json:"foreign_ids,omitempty"`
	level      int      // 1–3 (H1–H3); 0 para la unidad de fichero entero; no se serializa
}

// internal/adoption/section.go
type AnchorError struct{ Missing, Valid []string }
func (e *AnchorError) Error() string
func SectionUnits(units []Unit, anchors []string) ([]Unit, error)
func SectionDigest(text string, anchors []string) (string, error)
func ScopeAnchors(scope []string, rel string) []string

// internal/adoption/scan.go (no exportado)
type sourceKind struct {
	label   string // "--source" | LegacySourcesKey
	anchors bool
}
func resolveSources(absRoot, realRoot string, raw []string, kind sourceKind) ([]scanSource, error)
func skipDir(rel, name string, exclude map[string]bool, noDefaults bool) bool
func candidateKind(name string) (textual, binary bool)

// internal/adoption/claims.go
const (
	ClaimOrigin  = "origin"
	ClaimDiscard = "discard"
)
type Claim struct {
	Path, Anchor string // normalizados, con `/`
	Kind         string // ClaimOrigin | ClaimDiscard
	Change       string // "" si sale de la spec viva
	Archived     bool
	Capability   string
	Requirement  string // título del requisito; "" en un descarte
	Reason       string // motivo del descarte
}
type ClaimOptions struct {
	IncludeActive bool
	ExcludeChange string
}
func ReadClaims(planningHome string, opts ClaimOptions) ([]Claim, error)

// internal/adoption/status.go
const StatusSchema = "axiom.openspec-adoption-status/v1"
type StatusOptions struct{ LegacySources, ContextPaths []string }
type Status struct {
	Schema    string           `json:"schema"`
	Documents []DocumentStatus `json:"documents"`
	Warnings  []string         `json:"warnings"`
}
type DocumentStatus struct {
	Path      string       `json:"path"`
	Kind      string       `json:"kind"` // markdown|file
	Exists    bool         `json:"exists"`
	Legacy    bool         `json:"legacy"` // alcanzado por sdd.legacy_sources
	Total     int          `json:"total"`
	Adopted   int          `json:"adopted"`
	Discarded int          `json:"discarded"`
	Pending   int          `json:"pending"`
	Units     []UnitStatus `json:"units"`
}
type UnitStatus struct {
	Anchor    string         `json:"anchor"`
	Title     string         `json:"title"`
	Line      int            `json:"line"`
	State     string         `json:"state"` // adopted|discarded|pending
	Adoptions []UnitAdoption `json:"adoptions,omitempty"`
	Discards  []UnitDiscard  `json:"discards,omitempty"`
}
type UnitAdoption struct {
	Change      string `json:"change,omitempty"`
	Capability  string `json:"capability"`
	Requirement string `json:"requirement"`
}
type UnitDiscard struct {
	Change string `json:"change"`
	Reason string `json:"reason"`
}
func AdoptionStatus(root, planningHome string, opts StatusOptions) (Status, error)

// internal/adoption/legacy.go
const LegacySourcesKey = "sdd.legacy_sources"
type LegacyRead struct {
	IDs      []string
	Warnings []string
}
func LegacyIDs(root string, sources, contextPaths []string, pattern reqid.Pattern) (LegacyRead, error)
func AuditLegacy(root string, sources, contextPaths []string) []string

// internal/adoption/pattern.go
type PatternProposal struct {
	Template  string            `yaml:"template,omitempty" json:"template,omitempty"`
	Templates []string          `yaml:"templates,omitempty" json:"templates,omitempty"`
	IDs       int               `yaml:"ids" json:"ids"`
	Evidence  []PatternEvidence `yaml:"evidence" json:"evidence"`
	Conflicts []PatternConflict `yaml:"conflicts,omitempty" json:"conflicts,omitempty"`
}

// internal/adoption/adoptcheck/check.go
const RuleUnitAlreadyAdopted = "unit_already_adopted"

// internal/cli
func LegacySourceWarnings(loc workspace.Location) []string
func legacyRequirementIDs(loc workspace.Location, pattern reqid.Pattern) ([]string, []string, error)
func runArchiveIntegrate(args []string, stdout, stderr io.Writer) error
func runSDDArchiveIntegrate(args []string, stdout, stderr io.Writer) error
func runArchiveAdoptStatus(args []string, stdout io.Writer) error
```

Llamantes de producción de cada función nueva (regla de código muerto):

| Función | Llamante de producción |
|---|---|
| `SectionUnits`, `SectionDigest` | `addNamed`; además, `SectionDigest` en `checkCoverage` |
| `ScopeAnchors` | `checkCoverage` |
| `skipDir`, `candidateKind` | `scanner.walk` y `walkLegacy` |
| `ReadClaims` | `checkAlreadyAdopted` y `AdoptionStatus` |
| `AdoptionStatus` | `runArchiveAdoptStatus` |
| `walkLegacy` | `LegacyIDs`, `AuditLegacy` y `AdoptionStatus` |
| `AuditLegacy` | `LegacySourceWarnings` |
| `LegacySourceWarnings` | `runWorkspaceValidate` y `checkWorkspaceConfig` |
| `runArchiveIntegrate` / `runSDDArchiveIntegrate` | `RunArchiveIntegrate` / `RunSDDArchiveIntegrate` |

Nada queda huérfano: `LegacyIDs` cambia de firma (no hay variante nueva) y `resolveSources` cambia de firma con sus dos llamantes.

## Estrategia de pruebas

Pruebas localizadas con `go test <paquete> -count=1 -run <Patrón>`, nunca `internal/cli` entero; la batería completa la pasa la CI. Cada hallazgo empieza por su prueba RED, marcada con «RED»: falla hoy por la causa confirmada en la exploración.

| Pieza | Paquete y fichero | Pruebas |
|---|---|---|
| 1. Sección y alcance (H-18/H-90) | `internal/adoption` · `section_test.go` (nuevo) | `TestSectionUnits_SeccionConSubseccionesHastaNivelIgualOSuperior`, `TestSectionUnits_DosAnclasAnidadasDanLaUnion`, `TestSectionUnits_AnclaInexistenteDevuelveLasValidas`, `TestSectionDigest_SoloCubreElTextoDeLaSeccion` (editar otra sección no cambia la huella; editar esta o su H4 sí), `TestSectionDigest_VariasSeccionesEnOrdenSinDuplicar`, `TestSectionDigest_IgnoraElFinDeLinea`, `TestScopeAnchors` |
| | `internal/adoption` · `scan_source_test.go` | RED `TestScan_SourceConAnclaAcotaLaSeccionYSusSubsecciones` (`# Doc`, `## Area A`, `### A1`, `#### detalle`, `## Area B`, `### B1` → `[area-a, a1]`, `Scope == ["docs/req.md#area-a"]`); `TestScan_SourceConAnclaInexistente` (lista las válidas y no devuelve inventario); `TestScan_SourceConAnclaEnBinarioOCarpeta`; `TestScan_SourceConAnclaVacia`; `TestScan_DocumentoEnteroAbsorbeSusAnclas`; `TestScan_DosAnclasAnidadas`; `TestScan_AnclaDentroDeCarpetaDelAlcanceSeRechaza`; `TestScan_FicheroConAlmohadillaEnElNombre`; `TestScan_SinAnclaElSHA256EsElDelFichero` (regresión) |
| | `internal/adoption` · `scan_test.go` | Se actualiza el `want` de `:145-152` con `level` |
| | `internal/adoption/adoptcheck` · `check_scope_test.go` | RED `TestCheck_AlcanceDeSeccionSoloExigeEsaSeccion` (control sin ancla: falla `coverage`/`foreign_id_conflict`); `TestCheck_EditarOtraSeccionNoDesactualizaElInventario`; `TestCheck_EditarLaSeccionDelAlcanceLaDesactualiza`; `TestCheck_AnclaDelAlcanceDesaparecidaEsInventoryStale`; RED `TestCheck_OrigenDeOtraSeccionDelMismoDocumentoSeRechaza`; `TestCheck_ContinuacionRepiteLasAnclas` |
| | `internal/cli` · `archive_adopt_source_test.go` | RED `TestArchiveAdoptScanSourceAnchorWritesScopedInventory`; `TestArchiveAdoptScanSourceAnchorMissingWritesNothing` |
| 2. `unit_already_adopted` | `internal/adoption` · `claims_test.go` (nuevo) | `TestReadClaims_LeeOrigenYDescartadoDeActivosYArchivados`, `TestReadClaims_SpecVivaSinCambio`, `TestReadClaims_ExcluyeElCambioYSinActivosSoloArchivados`, `TestReadClaims_InventarioAjenoNoReclama`, `TestReadClaims_FicheroIlegibleEsError` |
| | `internal/adoption/adoptcheck` · `check_claims_test.go` (nuevo) | RED `TestCheck_UnidadYaAdoptadaPorOtroCambio` (archivado `2026-12-01-adopcion-a` con `Origen: docs/req.md#area-a` y activo `adopcion-c` que descarta `#area-b`; el alcance entero falla dos veces nombrando cada cambio); `TestCheck_AlcancesDisjuntosPasan`; `TestCheck_InventarioAjenoNoReclama`; `TestCheck_SeExcluyeASiMismo` |
| 3. `adopt status` | `internal/adoption` · `status_test.go` (nuevo) | `TestAdoptionStatus_CuentaAdoptadasDescartadasYPendientes`, `TestAdoptionStatus_ActivoCuentaComoPendiente`, `TestAdoptionStatus_AnclaReclamadaDesaparecidaEsAviso`, `TestAdoptionStatus_DocumentoAusente`, `TestAdoptionStatus_OrigenFueraDelWorkspaceSeOmite` |
| | `internal/cli` · `archive_adopt_status_test.go` (nuevo) | `TestArchiveAdoptStatusText`, `TestArchiveAdoptStatusJSON` (esquema `axiom.openspec-adoption-status/v1`), `TestArchiveAdoptStatusIsReadOnly` (instantánea del árbol antes y después con el patrón de `snapshotTree`, `internal/adoption/adoptcheck/helpers_test.go:36`; un ayudante propio en el `_test.go` de `internal/cli`, porque no se comparten ayudantes de prueba entre paquetes), `TestArchiveAdoptStatusExitsZeroWithPending`, `TestArchiveAdoptStatusRejectsChangeFlag` |
| | `cmd/axiom` · `archive_help_test.go` | `:111` pasa a esperar `Uso: axiom archive adopt <scan\|check\|status>` |
| 4. Legado (H-96, H-77, H-78) | `internal/adoption` · `legacy_test.go` | RED `TestLegacyIDsSinTopeDeCandidatos` (2001 `.md` mínimos y uno con `RF-TIM-009`); RED `TestLegacyIDsExcluyeTechnicalContext`; RED `TestLegacyIDsLeeTextosSinNombreDeRequisitos` (`notas.md` con `KV-001`, patrón `KV-<NNN>`); RED `TestLegacyIDsErrorNombraLaClave` (amplía `:44`: contiene `sdd.legacy_sources` y no `--source`); RED `TestLegacyIDsAvisaDeBinariosYFicherosGrandes`; `TestLegacyWalkYScanCompartenExclusiones` (tabla común); `TestAuditLegacy_CarpetaGrande`; `TestAuditLegacy_BinariosYAusentes` |
| | `internal/cli` · `archive_integrate_legacy_test.go` | RED: `:50` amplía con `!strings.Contains(err.Error(), "--source")`; `TestArchiveIntegrateWarnsLegacyBinariesOnStdout`; `TestArchiveIntegrateJSONWarnsLegacyBinariesOnStderr` (stdout sigue siendo JSON válido); `TestSDDArchiveIntegrateWarnsLegacyBinaries` |
| | `internal/cli` · `legacy_ids_test.go` (nuevo) y `doctor_workspace_test.go` | `TestLegacySourceWarnings_CarpetaGrandeBinariosYAusentes`, `TestLegacySourceWarnings_SinClaveNoAvisa`; `TestCheckWorkspaceConfigWarnsLegacySources` |
| | `cmd/axiom` · `workspace_validate_test.go` | `TestWorkspaceValidateWarnsLegacySources` (binario compilado: en Windows sin `AXIOM_TEST_BUILD_BINARIES` se omite y la ejecuta la CI) |
| | `internal/sizeratchet` | `TestProductionSizesDoNotGrow` tras bajar la línea base |
| 5. `Templates` (H-75) | `internal/adoption` · `pattern_test.go` | RED `TestProposePatternTemplatesCuandoUnOrigenMezclaSeries` (`RF-001`, `RNF-001` → `["RF-<NNN>", "RNF-<NNN>"]`); `TestProposePatternOrdenPorFrecuenciaYAlfabetico`; `TestProposePatternUnSoloEsquemaDaUnaPlantilla`; `TestUnitConflictsConVariasPlantillas`; se reescribe `TestProposePatternSchemeConflicts` (`:94-124`): las mezclas expresables ya no dan `mixed_*` |
| | `internal/adoption/adoptcheck` · `check_ids_test.go` | Se reescribe `TestCheck_PatternUndeclared_ConflictoDeEsquema` (`:219-233`): propone `id_pattern: ["RF-<NNN>", "RNF-<NNN>"]`; `TestCheck_PatternUndeclared_DeclaradoAnadeLasQueFaltan` |
| | `internal/cli` · `archive_adopt_ids_test.go` | Texto `plantillas:` y bloque en lista; JSON `templates`; `matches_proposal` con lista |
| 6. Documentación y spec | `internal/assets` (pruebas de skills y goldens, si existen), `internal/settings` (`-run Catalog`) | Ejecución localizada; `axiom sdd archive-integrate --check` antes de archivar |

Las pruebas de paquete crean fixtures sintéticos en `t.TempDir()`, sin datos reales de ningún proyecto. `go vet` sobre los paquetes tocados.

## Documentación por pieza

| Pieza | Documentación que acompaña al commit |
|---|---|
| 1 | Ayuda de `archive adopt` (`archive_adopt.go:48-74`: `--source <documento\|carpeta\|documento#ancla>`, sección hasta el encabezado de nivel igual o superior, vigencia por sección); `docs/manual-de-inicio.md:743-758`; `docs/migracion-sdd-propio.md:172-203` y retirada de `:284`; `sdd-spec/references/openspec-adoption.md` (pasos 3-5, sin tocar `:20`) |
| 2 | Ayuda de `check` (`unit_already_adopted`); `openspec-adoption.md` (qué reclama y cómo acotar); `docs/manual-de-inicio.md` (adopción por áreas) |
| 3 | Ayuda de `archive adopt` (`status`) y `cmd/axiom/main.go:138`; `docs/manual-de-inicio.md` y `docs/migracion-sdd-propio.md` (consultar el avance, lista de verificación `:276`); `sdd-propose/SKILL.md`, `sdd-archive/SKILL.md`, `sdd-archive/references/technical-context-integration.md` y `_shared/project-baseline-convention.md` (menciones de `adopt scan\|check` que pasan a incluir `status`); `sdd-spec/SKILL.md` |
| 4 | `internal/settings/catalog.go:127`; `axiom.example.yaml:164-171`; `docs/manual-de-inicio.md:512-532`; `docs/migracion-sdd-propio.md:184-203`; `docs/usage.md:464`; comentario de `internal/workspace/sdd_legacy.go:13` |
| 5 | Ayuda de `scan` (patrón propuesto como lista); `docs/manual-de-inicio.md` (patrón como lista); `docs/migracion-sdd-propio.md:276`; `openspec-adoption.md` (sección del patrón) |
| 6 | `openspec/specs/openspec-adoption/spec.md` (título y tabla, decisión 14) |

## Matriz de amenazas

N/A: no cambia el enrutamiento ni los comandos de shell, y no hay subprocesos, automatización de VCS o PR, clasificación de ficheros ejecutables ni integración de procesos. El único límite relevante es la lectura de ficheros a partir de rutas de terceros (`Origen:` y `## Descartado` de otros cambios, en `adopt status`). Lo cubre la decisión 8: contención en el workspace con `insideWorkspace`/`ResolveInside`, más la prueba `TestAdoptionStatus_OrigenFueraDelWorkspaceSeOmite`. `resolveSources` conserva sus comprobaciones de contención actuales para `--source` y `sdd.legacy_sources`.

## Migración y despliegue

No requiere migración.
- El formato `axiom.openspec-adoption-inventory/v1` no cambia de versión: `templates` es `omitempty` y `level` no se serializa.
- Los inventarios existentes, sin anclas, conservan su huella de fichero entero y siguen vigentes.
- Un inventario escrito con anclas no se puede regenerar con el código anterior (ver el plan de reversión de la propuesta).
- La salida de `adopt status` es nueva y versionada (`/v1`).

## Preguntas abiertas

- [ ] Tope de 20 anclas en el error de ancla inexistente (decisión 5): si la spec en paralelo exige la lista completa, se quita el tope en la tarea de la pieza 1. No bloquea.
- [x] Resuelto por el orquestador: `runWorkspaceValidate` no se mueve; el aviso entra por `validateDeclarations` (una línea cambiada en `main.go:523`) para no chocar con la sesión paralela que corrige `validationTarget`.

## Estimación por rol

Estimación por pieza: alcance por sección 7 h; `unit_already_adopted` 4 h; `adopt status` 6 h; legado, avisos y movimiento de `validate` 7 h; `Templates` 4 h; documentación, skills y tabla de la spec viva 4 h. La pieza de `adopt status` y la del legado concentran la incertidumbre: lectura de archivados y salida doble, y prueba de 2001 ficheros.

- fullstack: 32 h
