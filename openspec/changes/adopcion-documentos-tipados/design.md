# Diseño: adopción del legado a documentos de spec tipados (H-95, adopción)

## Enfoque técnico

El cambio une dos piezas que ya están en `main`: los documentos tipados (`internal/openspecdoc`: `ParseEntryDelta`, `ParseEntries`; `internal/workspace`: `SpecDocumentTypes`, `Declarations.SDD.SpecDocuments`) y la adopción por secciones (`internal/adoption`, `internal/adoption/adoptcheck`). No toca `openspecdoc`, `livespec`, `workspace` ni el panel: solo los consume.

1. `adoptcheck` lee, además de `spec.md`, las deltas `<tipo>.md` de la lista cerrada y trata sus entradas ADDED como un segundo tipo de «bloque que adopta»: comparte con los requisitos la procedencia y la cobertura, y no las reglas de identificador ni de escenario.
2. `adoption.ReadClaims` lee los `Origen:` de las entradas tipadas (deltas de cambios y spec viva) y marca cada reclamación con su documento.
3. El escaneo propone `Unit.Kind` con una heurística determinista en un solo punto (`scanner.addSource`).
4. Skills, ayuda de la CLI y documentación explican la adopción a documentos tipados.

## Decisiones de arquitectura

### Decisión 1: las entradas son un tipo propio de bloque, no un `addedRequirement`

`addedRequirement` lleva identificador, provisional y escenarios; las entradas no tienen nada de eso. Se añade `addedEntry{entry openspecdoc.Requirement; file, capability, document string}` (Name = título, Body = bloque) en `check.go`, y el campo `entries []addedEntry` en `checker`. Las reglas `classifyTitle`, `checkIdentifiers`, `checkScenarios` y `checkOriginIDs` siguen recorriendo solo `c.added`, de modo que sin deltas tipadas su informe no cambia.

Para la procedencia se introduce un «titular» de `Origen:` común:

```go
type originHolder struct {
	label string // "del requisito «X»" o "de la entrada «X»"
	name  string // subject de los fallos
	file  string // specs/<capacidad>/<fichero>, relativo al cambio
	line  int
	body  string
}
```

`checkOrigin(h originHolder, o adoption.Origin)` y `outsideInventory(h originHolder, ref, rel)` reciben el titular en lugar de `addedRequirement`. Los mensajes de los requisitos conservan su texto exacto («del requisito «X»»): las pruebas actuales siguen valiendo. Para una entrada, el mensaje dice «de la entrada «X» (`<tipo>`)».

Alternativa descartada: tratar la entrada como `addedRequirement` con `id` vacío. Haría pasar las entradas por `classifyTitle` (fallo de formato por falta de identificador) y obligaría a excepciones en cada regla.

### Decisión 2: qué deltas tipadas se leen y cómo fallan

`loadDeltas` recorre, en cada `specs/<capacidad>/`, `spec.md` y después `<tipo>.md` para cada tipo de `workspace.SpecDocumentTypes()` en su orden (determinista). Para cada fichero tipado presente:

- Tipo no activado en `loc.Declarations.SDD.SpecDocuments` (o sin la clave): fallo `format` con subject `specs/<c>/<tipo>.md` y detalle que nombra `sdd.spec_documents` y pide activarlo o mover el contenido. No se analiza.
- `openspecdoc.ParseEntryDelta`: `Modified`, `Removed` o `Renamed` no vacíos → fallo `format` («`## <OP> Entries`; un cambio de adopción solo admite `## ADDED Entries`»); cada encabezado de `Unknown` → fallo `format`; `Added` vacío → fallo `format` («la delta tipada no tiene ninguna entrada en `## ADDED Entries`»).
- Cualquier fichero presente (de requisitos o tipado, activado o no) cuenta como delta. Sin ninguno, el fallo `format` actual se conserva byte a byte cuando el proyecto no declara `sdd.spec_documents`; con la clave declarada, su detalle añade «ni en un documento tipado (`specs/<capacidad>/<tipo>.md` con `## ADDED Entries`)». El subject sigue siendo `specs/<capacidad>/spec.md`.

Un fichero `<tipo>.md` cuyo tipo no está en la lista cerrada no se lee (como hoy).

### Decisión 3: unicidad de los títulos de entrada

`checkEntryTitles` (nuevo, en `check_entries.go`) agrupa por `(capacidad, tipo)`: un título repetido en la misma delta es un fallo `uniqueness` (subject: el título; detalle: las dos líneas y el fichero). Después lee `openspec/specs/<capacidad>/<tipo>.md` de `loc.PlanningHome` con `openspecdoc.ParseEntries`: un título ADDED que ya existe es un fallo `uniqueness` que nombra el documento de la spec viva. Un documento ausente no es fallo; uno que existe y no se lee es un error de la orden (como el registro). Así el archivo no se encuentra después un `entry_diverged` o `already_integrated` inesperado.

### Decisión 4: cobertura y unidades «solo de entradas»

`checkOrigins` recorre primero los requisitos (como hoy, mismo orden de fallos) y después las entradas. Devuelve `covered` (todas) y guarda en `c.reqCovered` las unidades que cita algún requisito. Una entrada sin `Origen:` es un fallo `origin`: «la entrada «X» (`specs/<c>/<tipo>.md`, línea N) no tiene ninguna línea `Origen: <ruta>#<ancla>`; añade al menos una».

`checkProjectIDs(discards)` excluye, además de las descartadas, las unidades del inventario que están en `covered` y no en `c.reqCovered`: sus identificadores no se conservan como identidad de la spec viva, así que no exigen `sdd.id_pattern` ni dan `foreign_id_conflict` (spec, RF-ADP-03, «Documentos tipados» 5).

### Decisión 5: reclamaciones con documento

`adoption.Claim` gana `Document string` (el tipo; vacío en `spec.md` y en un descarte). `specClaims` lee, en cada carpeta de capacidad, además de `spec.md`, `<tipo>.md` para cada tipo de `workspace.SpecDocumentTypes()` (la lista cerrada, sin mirar `sdd.spec_documents`: una entrada adoptada sigue reclamando aunque el proyecto desactive después el tipo). En una delta usa `ParseEntryDelta` (ADDED y MODIFIED); en la spec viva, `ParseEntries`. `Requirement` lleva el título de la entrada. `sortedClaims` añade `Document` a la clave de deduplicación y al orden, después de `Capability`.

`adoption` pasa a importar `internal/workspace`; `go list -deps ./internal/workspace` no contiene `internal/adoption`, así que no hay ciclo.

`describeClaim` (adoptcheck) redacta «(capacidad `c`, entrada «T» de `glosario`)» cuando `Document != ""`. `UnitAdoption` gana `Document string \`json:"document,omitempty"\``, y `adoptUnitState` (CLI) escribe «capacidad c, entrada «T» de glosario». El esquema `axiom.openspec-adoption-status/v1` no sube de versión: el campo es aditivo.

### Decisión 6: `Unit.Kind` se propone en `scanner.addSource`

`Unit` gana `Kind string \`yaml:"kind,omitempty" json:"kind,omitempty"\`` detrás de `ForeignIDs`. `ProposeKinds(units []Unit, fileName string)` (nuevo, `kind.go`) rellena el campo; `scanner.addSource` lo llama con `path.Base(src.Path)` antes de guardar la fuente, de modo que cubre el recorrido de carpetas, `--source` (con o sin ancla) y los binarios. `Units` no cambia: `check` y `status` siguen resolviendo anclas sin tipo.

Orden de decisión (spec RF-ADP-01): (1) `requisito` si `foreignIDs(u.Title)` no está vacío; (2) tipo por palabras clave del título; (3) tipo por palabras clave del nombre del fichero sin extensión; (4) `requisito` si `u.ForeignIDs` no está vacío; (5) vacío.

Lectura del diseño H-95 §3.4 («`requisito` si lleva un ID ajeno; si no, `glosario`, `modelo-datos`… según el título y el nombre del fichero»): se interpreta «lleva» como el identificador del título, que es la identidad de la unidad (`IdentityIDs`); los identificadores que solo aparecen en el cuerpo pasan detrás del nombre del fichero, para que un término de `00_Glosario.md` que cita `RF-001` siga proponiéndose como `glosario`. Es solo una propuesta y `check` no la impone.

Normalización: minúsculas, sin tildes (á→a, é→e, í→i, ó→o, ú→u, ü→u, ñ→n), y todo lo que no es letra ni dígito pasa a espacio; se compara por palabras completas (` texto ` contiene ` clave `). Tabla de palabras clave, evaluada en este orden de tipos:

| Tipo | Palabras clave |
|---|---|
| `modelo-datos` | `modelo de datos`, `modelo datos`, `data model`, `diccionario de datos`, `entidad`, `entidades`, `esquema de datos`, `base de datos`, `tablas` |
| `integraciones` | `integracion`, `integraciones`, `interfaces externas`, `sistemas externos`, `servicios externos`, `api`, `apis`, `web service`, `web services`, `interoperabilidad` |
| `glosario` | `glosario`, `glossary`, `terminologia`, `terminos`, `definiciones`, `acronimos`, `abreviaturas` |
| `interfaz` | `interfaz`, `interfaces`, `pantalla`, `pantallas`, `ui`, `mockup`, `mockups`, `prototipo`, `prototipos`, `wireframe`, `wireframes` |
| `flujos` | `flujo`, `flujos`, `proceso de negocio`, `procesos de negocio`, `workflow`, `circuito`, `circuitos` |
| `seguridad` | `seguridad`, `security`, `permisos`, `autenticacion`, `autorizacion`, `control de acceso`, `privacidad` |

`integraciones` va antes que `interfaz` para que «Interfaces externas» no se lea como interfaz de usuario. Una prueba fija que cada clave de la tabla es un tipo de `workspace.SpecDocumentTypes()`.

El informe de texto de `scan` añade `  (tipo propuesto: <kind>)` a la línea de la unidad cuando hay propuesta.

### Decisión 7: la documentación sigue la pieza

- `internal/assets/skills/sdd-spec/references/openspec-adoption.md`: paso 1 (el `kind` propuesto), paso 3b nuevo (entradas tipadas: `specs/<capacidad>/<tipo>.md`, solo `## ADDED Entries`, `### <Título>` y `Origen:`, sin identificador ni escenario; requiere el tipo en `sdd.spec_documents`, que la persona declara), paso 4 (descartar solo portada, índice, historial de versiones: el glosario ya no se descarta), paso 5 (reglas nuevas) y paso 7 (`archive-integrate` integra también los documentos tipados).
- `internal/assets/skills/sdd-spec/SKILL.md`: en el paso 4, los documentos tipados cuando `sdd.spec_documents` está declarado (formato de la delta y cuándo usarlos).
- `internal/assets/skills/sdd-archive/SKILL.md`: `archive-integrate` integra los documentos tipados y lista `documents[]` (resultado por documento), que va al informe de archivo; `archive-compose` no los compone (H-123, conocido).
- Ayuda de `axiom archive adopt` (`internal/cli/archive_adopt.go`): `kind` en `scan`; deltas tipadas en `check`.
- `docs/manual-de-inicio.md` (adopción) y `docs/migracion-sdd-propio.md` (§6): adopción con documentos tipados.

Los golden de `testdata/golden/` son las definiciones de agente y de orden (`sdd-claude-agent-sdd-spec.golden`, etc.) y no copian el `SKILL.md`; si la CI detecta una diferencia, se regenera allí con `-update` y se trae el resultado (sin `go test` local).

## Flujo de datos

```
adopt scan ──► scanner.addSource ──► ProposeKinds(units, base) ──► Unit.Kind ──► adoption-inventory.yaml
adopt check ─► loadDeltas: spec.md ─► c.added (requisitos)
                         <tipo>.md ─► c.entries (entradas) / fallos format
             ─► checkEntryTitles (uniqueness)
             ─► checkAlreadyAdopted ◄── ReadClaims (spec.md + <tipo>.md, deltas y spec viva)
             ─► checkOrigins (requisitos, luego entradas) ─► covered, reqCovered
             ─► checkCoverage(covered) / checkProjectIDs(sin unidades solo de entradas)
adopt status ─► ReadClaims ─► UnitAdoption{Document}
```

## Cambios por fichero

| Fichero | Cambio |
|---|---|
| `internal/adoption/inventory.go` | `Unit.Kind` |
| `internal/adoption/kind.go` (nuevo) | `ProposeKinds`, tabla y normalización |
| `internal/adoption/scan.go` | `addSource` llama a `ProposeKinds` |
| `internal/adoption/claims.go` | `Claim.Document`, lectura de `<tipo>.md` |
| `internal/adoption/status.go` | `UnitAdoption.Document` |
| `internal/adoption/adoptcheck/check.go` | `addedEntry`, `originHolder`, `loadDeltas`, `checkOrigins`, `checkOrigin` |
| `internal/adoption/adoptcheck/check_ids.go` | `outsideInventory(originHolder…)`, `checkProjectIDs` sin unidades solo de entradas |
| `internal/adoption/adoptcheck/check_entries.go` (nuevo) | `checkEntryTitles` |
| `internal/adoption/adoptcheck/check_claims.go` | `describeClaim` con entrada |
| `internal/cli/archive_adopt.go` | texto de `scan` con `kind`; ayuda |
| `internal/cli/archive_adopt_status.go` | texto de la entrada |
| Skills y `docs/` | Decisión 7 |

## Estrategia de pruebas

Sin `go test` local (decisión del usuario del 2026-12-10, Cortex XDR): se escriben las pruebas y se observan RED y GREEN en la CI de la PR. En local solo `go vet` de los paquetes tocados, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`.

- `internal/adoption/kind_test.go`: tabla de casos del orden de decisión; claves de la tabla dentro de la lista cerrada; normalización de tildes y separadores; `scan` con `00_Glosario.md` y `requisitos.md` (inventario con `kind`), y unidad sin propuesta sin campo `kind` en el YAML.
- `internal/adoption/claims_test.go`: reclamaciones de entradas de una delta archivada, de un activo y de la spec viva, con `Document`.
- `internal/adoption/status_test.go`: entrada de la spec viva adoptada con `Document`.
- `internal/adoption/adoptcheck/check_entries_test.go`: glosario y sección del modelo de datos sin descartar nada (pasa, sin `spec.md`); MODIFIED Entries; tipo no activado; entrada sin `Origen:`; título repetido y ya integrado; unidad con IDs solo en entradas sin `pattern_undeclared`; `unit_already_adopted` por una entrada de un archivado (el detalle nombra entrada y documento); `Origen:` de entrada fuera del alcance.
- Las pruebas actuales de `adoptcheck` y de `internal/cli` (`TestArchiveAdopt*`) siguen sin tocarse salvo que fijen el texto «ninguna delta en specs/<capacidad>/spec.md»; se ajustan solo si la CI lo pide.
- `internal/cli`: `adopt status` en texto con una entrada; `adopt scan` en texto con `(tipo propuesto: glosario)`.
- Pin de texto de la guía: `openspec-adoption.md` no contiene «a glossary» en la frase de descarte y sí `## ADDED Entries`.

## Migración y despliegue

Aditivo: inventarios antiguos sin `kind` se leen igual; `status --json` añade `document` solo en entradas. Sin deltas tipadas, `adopt check` da el mismo informe.

## Preguntas abiertas

Ninguna. La interpretación de «lleva un ID ajeno» de la Decisión 6 queda anotada para el informe final.

## Estimación por rol

| Rol | Horas |
|---|---|
| fullstack | 6 |
