# Diseño: documentos de spec tipados (H-95, modelo y composición; H-76)

Referencia aprobada: diseño H-95 de la coordinadora de la ronda 2 (2026-12-10), §2. Este diseño concreta la ola 1 sin desviarse de él; lo que el diseño de referencia no fija (la sintaxis ODD y los códigos de rechazo) se decide aquí y se marca como tal.

## Punto de partida (`main` en `efbc3f6c9`)

- `Compose` (`internal/openspecdoc/compose.go:414-575`) parte la canónica en segmentos por `### Requirement:` y `## ` fuera de vallas (`:175-219`) y aplica RENAMED, MODIFIED, REMOVED y ADDED con resolución por identificador (`:454-474`). La gramática está fijada en tres expresiones (`:77-79`).
- La integración SDD (`internal/livespec/change.go:75-198`) solo lee `specs/<dominio>/spec.md` (`:103`); la ODD (`internal/livespec/odddoc.go:247-340`) admite exactamente una valla `openspec` por capacidad (`:307-309`).
- El registro (`internal/livespec/registry.go:92`, `:120`), `check-ids` (`internal/cli/archive_check_ids.go:99`) y la traza leen solo `spec.md`: un documento con otro nombre ya queda fuera por construcción.
- El bloque `sdd:` tiene la lista cerrada de claves `iso`, `id_pattern`, `explainer_html` y `legacy_sources` (`internal/workspace/sdd.go:41`).

## Decisiones

### D1. Una gramática de bloque en `openspecdoc`; `Compose` no cambia de firma

`compose.go` pasa de tres expresiones fijas a una gramática `blockGrammar` con: la expresión del encabezado de bloque (`### Requirement: <nombre>` o `### <título>`), la de las secciones de la delta (`## <OP> Requirements` o `## <OP> Entries`), el prefijo con el que se reescribe un encabezado al renombrar, si la canónica debe tener al menos un bloque y si se resuelve por identificador. `Compose(canonical, delta, opts)` usa la gramática de requisitos y produce exactamente los mismos bytes y errores que hoy. `ComposeEntries(canonical, delta)` usa la de entradas: emparejamiento por título exacto, sin superación, sin exigir entradas en la canónica (un ADDED sin entradas previas va al final del documento) y con el mismo rechazo de provisionales.

`ParseEntryDelta` y `ParseEntries` son los análogos de `ParseDelta` y `ParseCanonical` con la gramática de entradas y reutilizan los tipos `Delta` y `Requirement` (nombre, bloque y línea), para no duplicar estructuras. `RenderNewDocument(title, origin, entries)` escribe un documento nuevo: `# <título>`, una línea con el origen y las entradas.

*Alternativa descartada:* un compositor aparte para entradas. Duplicaría la partición por segmentos, las vallas, el separador (RF-ARC-12) y el rechazo de provisionales, y el diseño de referencia pide reutilizar `Compose`.

### D2. La lista cerrada vive en `workspace`

`workspace.SpecDocumentTypes()` devuelve los seis tipos en el orden del diseño, con su título legible (`Glosario`, `Modelo de datos`, `Flujos de negocio`, `Interfaz de usuario`, `Integraciones`, `Seguridad`). `SDDConfig.SpecDocuments` guarda los activados. `decodeSDD` añade la clave a `sddKeys` y la valida con `sddSpecDocuments` (lista no vacía de textos, cada uno de la lista cerrada, sin repetir). El catálogo de ajustes (`internal/settings/catalog.go`) la expone como lista de texto validada por el motor, igual que `sdd.legacy_sources`. `openspecdoc` sigue siendo un paquete hoja: no conoce los tipos.

### D3. Planificación de un documento tipado en `livespec` (`typed.go`)

- `DocumentDelta`: capacidad, tipo, delta (`openspecdoc.Delta` de entradas), texto y líneas de origen.
- `DocumentPlan`: capacidad, tipo, ruta, resultado (`Outcome` existente), contenido, si existía y las entradas omitidas al reanudar.
- `planDocument` lee `openspec/specs/<dominio>/<tipo>.md` y clasifica cada entrada como en `classifyIn`, pero por título exacto: ADDED presente con el mismo cuerpo normalizado → ya integrado; con otro cuerpo → `entry_diverged`; MODIFIED con el mismo cuerpo → ya integrado; REMOVED ausente → ya integrado; RENAMED con el nuevo presente y el antiguo ausente → ya integrado. Sin nada pendiente: `already_integrated`. Si el documento no existe: solo ADDED (o el documento completo) lo crea; cualquier otra operación es `document_missing`. Si existe: `ComposeEntries` con la delta entera y, si se rechaza, con solo lo pendiente (`resumed`).
- Errores tipados: `DocumentError{Code, Capability, Type, Entry, File, Reason}` con los códigos `spec_document_disabled`, `document_missing`, `entry_diverged` y `document_composition_failed`; `projectError` los proyecta al informe con su continuación.

### D4. Integración SDD (`change.go`)

`PlanChange` recorre, en cada carpeta de `specs/`, los ficheros `<tipo>.md` de la lista cerrada **solo si** `sdd.spec_documents` está declarada (sin la clave no se lee nada nuevo: byte a byte). Un tipo no activado es `spec_document_disabled`. Tras el plan de identificadores, cada delta tipada recibe la sustitución del mapa (y se reescribe en el cambio si cambia, como las de requisitos) y se planifica con `planDocument`. Los documentos se añaden a `plan.files` tras los `spec.md`, en el mismo `writeSet`. `ChangeReport` añade `Documents []DocumentReport` con `json:"documents,omitempty"`: sin documentos tipados el JSON es el de hoy. `renderChangeReport` añade el apartado «Documentos tipados».

El documento nuevo creado desde una delta con `## ADDED Entries` se escribe con `RenderNewDocument` (título del tipo y capacidad, origen «el cambio SDD `<c>`»); un fichero sin secciones `Entries` y con entradas es el documento completo y se copia, como hace hoy `spec.md` de una capacidad nueva.

### D5. Integración ODD (`odddoc.go`, `plan.go`) — decisión de este diseño

El diseño de referencia no fija la sintaxis ODD. Se elige la etiqueta de la valla: dentro de `### Capacidad: <dominio>`, la valla `openspec` sigue siendo la delta de requisitos y una valla `openspec <tipo>`, con `<tipo>` de la lista cerrada, es la delta de ese documento. Así no hace falta un encabezado nuevo, el listado de tareas no cambia y una capacidad puede traer solo vallas tipadas.

`ParseFeatureDoc` reconoce las vallas tipadas siempre (no conoce la configuración) y las guarda en `FeatureDoc.Documents`; `Capabilities` sigue teniendo solo las deltas de requisitos, de modo que el plan de identificadores, la traza y `reqtrace` no cambian. Defectos nuevos: `document_duplicate`, `document_unparseable`, `document_unknown_section` y `checkbox_in_delta` (el existente) dentro de una valla tipada. `no_fence` solo salta si la capacidad no trae ninguna valla. `HasDelta` cuenta también los documentos.

`PlanIntegration` rechaza con `spec_document_disabled` una valla de un tipo no activado (también sin la clave: hoy esa valla ya era un `delta_unparseable` o un `multiple_fences`, salvo que alguien hubiera escrito requisitos dentro de una valla `openspec glosario`). Después sustituye el mapa de provisionales y planifica cada documento con `planDocument` (origen «el documento ODD `odd/tasks/<f>.md`»). `Apply` escribe los documentos tras las capacidades y antes del documento ODD; `NothingToIntegrate` y el informe (`documents`, `omitempty`) los tienen en cuenta.

*Alternativa descartada:* un encabezado `### Documento: <dominio>/<tipo>`. Obliga a repetir la capacidad y separa la delta tipada de la capacidad a la que pertenece.

### D6. Registro y `check-ids`

No cambian: solo leen `spec.md`. Se fija con pruebas que una entrada tipada cuyo título tiene la forma de un identificador no es una aparición.

### D7. H-76 — el legado frente a un ADDED definitivo

Decisión del usuario del 2026-12-10 (opción a, registrada en el triaje). El registro guarda las identidades (serie y número) del legado de `sdd.legacy_sources`, además de ocuparlas en el asignador, sin convertirlas en apariciones. `checkDefinitiveAdded` (`internal/livespec/ids.go`) rechaza con `CollisionError{Legacy: true}` (código `id_collision`, siguiente libre incluido) un ADDED con ID definitivo que coincide con uno del legado y no tiene ninguna línea `Origen:` fuera de vallas; con ella es una adopción y pasa. La línea se reconoce con `adoption.ParseOrigins`, la misma regla que el comprobador de adopción, sin modificar `internal/adoption`. El rechazo vive en `checkDefinitiveAdded` y no en `checkDuplicates`, que solo ve la spec viva resultante: así comparte el siguiente libre y el código de la colisión con el registro. RF-RID-18 se modifica con una delta MODIFIED.

## Compatibilidad y riesgos

- Sin `sdd.spec_documents`, SDD no lee ningún fichero nuevo y los informes no cambian (`omitempty`). La única diferencia ODD es la de D5.
- `Compose` se refactoriza: las pruebas existentes de `openspecdoc` (corpus, separador, por identificador, provisionales) son la red; no se tocan.
- Sin cambios en `internal/adoption`, `internal/livingdoc`, `internal/dashboard` ni `internal/assets/skills`.

## Candidatos a hallazgo (fuera de alcance)

- `sddstatus.findSpecFiles` (`internal/sddstatus/status.go:1470-1488`) solo cuenta `spec.md`: un cambio que solo trae documentos tipados tiene `specs: missing`.
- El resumen de la compuerta `spec` (`internal/cli/sdd_gate_digest.go:119`) no incluye las deltas tipadas.
- La orden `archive-compose` no compone documentos tipados.
