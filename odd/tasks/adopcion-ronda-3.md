# ODD: adopción, ronda 3 (S33)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/adopcion-ronda-3.md`.
> Espejo de recuperación en Engram: topic `odd/adopcion-ronda-3/tasks`, proyecto `axiom`.

Tipo: bug

Ronda 3 de correcciones tras la prueba de migración KVP25 (F7.2). Hallazgos: **H-134** (`corregir` P2), **H-127**, **H-129** y **H-149** (`mejorar` P3). Decisiones vinculantes en `TRIAJE.md` › «Ronda 3» del coordinador; H-128 quedó descartado.

## Objetivo

- **H-134.** El preámbulo de un documento (las unidades que no caen en ninguna sección H2: el título H1, su introducción y los H3 sueltos) es un área del plan de adopción y se puede adoptar con `--source`.
- **H-127.** `adopt status` y `adopt check` explican por qué un `Origen:` (o un descarte) sin ancla deja pendientes las secciones de un documento que las tiene.
- **H-129.** La lista de prefijos del escáner y `idShape` dejan de ser incoherentes.
- **H-149.** Los avisos de `sdd.legacy_sources` salen de `project:workspace` a una comprobación propia de `doctor`, informativa, que no degrada el estado por el tamaño ni por los binarios del legado.

## Exploración

Base: `main` en `6834b8e59`.

- **H-134 (confirmado).** `PlanAreas` (`internal/adoption/plan.go:233-249`) solo crea un área por unidad `level == 2` y un área de documento entero cuando no hay ninguna H2: las unidades H1 y las H3 anteriores a la primera H2 de su H1 no caen en ningún área. `--source doc#<ancla-h1>` tampoco sirve: `SectionUnits`/`sectionEnd` (`internal/adoption/section.go:72-106`) incluyen en la H1 todas sus H2, así que el área sería el documento entero. `AdoptionStatus` (`internal/adoption/status.go:142-160`) cuenta cada unidad H1–H3, de modo que la H1 queda `pending` para siempre aunque se adopten todas las áreas. Además, `Units` (`internal/adoption/scan.go:567-602`) no asigna a ninguna unidad el texto anterior al primer encabezado: sus identificadores ajenos desaparecen del inventario.
  - ¿Dónde más? El alcance se aplica en dos sitios que comparten `section.go`: `scopeToAnchors` de `scan` (`scan.go:607-620`) y `checkSourceFresh` de `check` (`internal/adoption/adoptcheck/check.go:580-602`, vía `ScopeAnchors` + `SectionDigest`). El hub (`internal/hub/init.go:500-525`, fuera de alcance) trata la fuente del área como texto y deriva `adopcion-<tramo>` con `adoptionAreaSlug`, que quita la puntuación: no hace falta tocarlo.
- **H-127 (confirmado).** Un `Origen: doc.md` sin ancla reclama la clave `doc.md#` (`status.go:116-122`), que solo existe para un fichero sin encabezados; el aviso de ancla reclamada inexistente exige `c.Anchor != ""` (`status.go:147-151`), así que no se avisa. En `check`, `checkOrigin` acepta el `Origen:` sin ancla (`check.go:487-489`) y la cobertura falla en cada sección con un texto genérico (`check.go:546-553`) que no dice por qué. `check_claims.go` (`unit_already_adopted`) usa la misma clave y no necesita cambios. Lo mismo pasa con un descarte `- doc.md: motivo` sin ancla (`ClaimDiscard`).
- **H-129 (confirmado, decisión con evidencia).** `foreignIDPattern` (`scan.go:48`) reconoce una lista cerrada (`RF`, `RNF`, `RN`, `REQ`, `US`, `HU`, `UC`, `CU`, `FR`, `NFR`); `idShape` (`internal/adoption/pattern.go:86`) acepta cualquier `[A-Z]+` y su comentario dice que «cubre todo lo que produce foreignIDPattern». `splitID` solo recibe lo que sale de `foreignIDs` (`pattern.go:139`), así que hoy no hay fallo, pero la incoherencia induce a error. **Decisión: no ampliar.** `foreignIDs` también decide qué ficheros son orígenes (`plan.go:199`, y el recorrido de `scan`): con un prefijo abierto entrarían `UTF-8`, `ISO-9001`, `SHA-256`, `COVID-19` o `CVE-2024`, aparecerían orígenes falsos y conflictos `mixed_prefixes` que bloquean la propuesta de plantilla. Ampliar la lista ya se excluyó en dos cambios archivados (`openspec/changes/archive/2026-11-26-adopcion-ids/proposal.md:46`, `2026-12-10-adopcion-secciones/proposal.md:62`) y la spec ya dice «lista cerrada» (`openspec/specs/openspec-adoption/spec.md:70`). Se unifica: una sola lista alimenta las dos expresiones, y se documenta en `docs/usage.md` (la referencia de la skill `sdd-spec` ya la enumera).
- **H-149 (confirmado).** `checkWorkspaceConfig` (`internal/cli/doctor_workspace.go:79-83`) suma `LegacySourceWarnings` (`internal/cli/legacy_ids.go:45-50` → `adoption.AuditLegacy`, `internal/adoption/legacy.go:182-207`) a los avisos de la topología: `project:workspace` pasa a `warn` con el remedio genérico y `doctor` queda `degraded` (`internal/cli/doctor.go:788-793`) durante toda la migración. RF-RID-18 (`openspec/specs/requirement-identifiers/spec.md:1066`) pide que `validate` y `doctor` «avisen, sin fallar». `axiom workspace validate` (`cmd/axiom/workspace_validate_legacy.go:15`) los muestra como avisos y no cambia.
  - Decisión de detalle: la nueva comprobación `project:legacy_sources` distingue lo que es un error de configuración (una entrada ausente, fuera del workspace o que no se puede recorrer: `warn`, con su remedio) de lo informativo (más de 2000 ficheros candidatos y binarios: `pass` con el detalle). Así `doctor` no sale `degraded` solo por el legado, que es lo que pide la verificación de F7.3.
- **Decisiones del triaje:** siguen valiendo con lo encontrado.
- **Specs que tocan otras sesiones:** S31 modifica RF-HUB-11 (`multi-project-hub`); por eso H-134 no la modifica y añade un requisito propio en `openspec-adoption`. Ninguna sesión activa toca `openspec-adoption` ni `requirement-identifiers`.

## Decisiones

- **Selector del preámbulo.** `--source <documento>#:preambulo`. Un ancla generada nunca empieza por `:` (`Slug` descarta la puntuación, `internal/adoption/slug.go:12-23`), así que no choca con ningún encabezado. Selecciona las unidades que no están dentro de ninguna sección H2 (las H1 y las H3 que cuelgan directamente de una H1 o del principio), y su huella cubre todas las líneas fuera de las secciones H2, también el texto anterior al primer encabezado. Solo existe en un documento con alguna H2 y alguna unidad fuera de ellas; si no, es un ancla inexistente y el error la omite de la lista de anclas válidas.
- **Plan.** `PlanAreas` añade el área «Preámbulo» (`<doc>#:preambulo`) **detrás** de las H2 de un documento que la tiene: así la primera área, la del ejemplo de la instrucción del alta, no cambia. El hub deriva `adopcion-preambulo` (o `adopcion-<doc>-preambulo` si se repite) sin cambios de código.
- **Pruebas ajenas.** El área nueva cambia el recuento de áreas que afirman `internal/hub/init_test.go:100,108` (fuera de la ficha) y la prueba nueva de S31 `cmd/axiom/init_adoption_output_test.go:35`. Consultado a la coordinadora de la ronda 3 el 2026-12-11, que autorizó la opción (a): **excepción de superficie**, se ajustan solo las expectativas de recuento de `internal/hub/init_test.go:100,108` (6 → 9 áreas) y, si S31 fusiona antes, las de su `cmd/axiom/init_adoption_output_test.go` al rebasar sobre `origin/main`; ningún código de `internal/hub` ni de `cmd/axiom/main.go`.
- **Texto anterior al primer encabezado.** Sus identificadores ajenos pasan a la primera unidad del documento, para que no desaparezcan del inventario. La huella por ancla de esa unidad no cambia (empieza en su encabezado), para no desactualizar los inventarios con alcance ya escritos; la huella del preámbulo sí cubre ese texto.
- **Sin ancla.** `status` avisa una vez por documento y forma (`Origen:` o descarte) y `check` añade la causa al fallo `coverage` de cada sección afectada; no hay regla nueva ni cambio de código de salida.

## Alcance autorizado

- `internal/adoption` (`plan.go`, `section.go`, `scan.go`, `status.go`, `pattern.go`, `legacy.go` y sus pruebas), `internal/adoption/adoptcheck` (`check.go` y pruebas), `internal/cli/doctor_workspace.go`, `internal/cli/legacy_ids.go` y sus pruebas, `internal/doctor/doctor.go`, `cmd/axiom/workspace_validate_legacy.go`, `docs/usage.md`, `docs/manual-de-inicio.md`, este documento y la spec viva (`openspec-adoption`, `requirement-identifiers`) vía `axiom archive integrate --odd adopcion-ronda-3`.
- **No toca:** `internal/hub`, `internal/livingdoc`, `cmd/axiom/main.go`.

## Modo TDD

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, Cortex XDR). El RED y el GREEN de Go se ven en la CI de la PR. Localmente: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.

## Entrega

- `single-pr`, un commit por tarea. PR a mano (`git push -u origin fix/adopcion-ronda-3` y `gh pr create`), `wait`, merge con merge commit y `done -Lane odd`.

## Tareas

- [x] **T1 · H-134: el preámbulo es un área** — `PreambleAnchor` (`#:preambulo`) en `section.go` (`preambleMask`, `preambleSpans`, `anchorError` la lista la primera), área «Preámbulo» detrás de las H2 en `PlanAreas`, texto anterior al primer encabezado en la primera unidad de `Units`; ADDED `prov:ADP:2`; guía (`docs/manual-de-inicio.md`) y referencia de la skill `sdd-spec`; cierre con `axiom archive integrate --odd adopcion-ronda-3`. Ruta: inline (unidad única, sin motivo de delegación). Pruebas: `TestSectionUnits_PreambuloSeleccionaLasUnidadesFueraDeLasH2`, `…_PreambuloSoloExisteConH2YAlgoFueraDeEllas`, `TestSectionDigest_PreambuloCubreSoloElTextoFueraDeLasH2`, `TestUnits_ElTextoAnteriorAlPrimerEncabezadoVaALaPrimeraUnidad` (`section_test.go`), `TestScan_SourceDelPreambulo` (`scan_source_test.go`), `TestPlanAreasProposesOneAreaPerH2Section` (`plan_test.go`); expectativas ajustadas: anclas válidas (`section_test.go`, `scan_source_test.go`) y recuento de áreas (`internal/hub/init_test.go`, excepción autorizada). RED y GREEN en la CI.
- [x] **T2 · H-127: `Origen:` sin ancla explicado** — aviso en `AdoptionStatus` (`warnAnchorless`) y causa en el fallo `coverage` de `check` (`anchorlessHint`); ADDED `prov:ADP:1` en `openspec-adoption`. Ruta: inline. Pruebas: `TestAdoptionStatus_ReclamacionSinAnclaDeUnDocumentoConSeccionesAvisa` y `…DeUnFicheroEnteroNoAvisa` (`internal/adoption/status_test.go`), `TestCheck_OrigenSinAnclaExplicaLaCoberturaQueFalta` (`internal/adoption/adoptcheck/check_claims_test.go`); RED y GREEN en la CI.
- [x] **T3 · H-129: una sola lista de prefijos** — `foreignIDPrefixes` alimenta `foreignIDPattern` e `idShape`; la guía (`docs/manual-de-inicio.md`, paso 1 de la adopción) enumera la lista y explica por qué es cerrada. Ruta: inline. Prueba: `TestIDShapeUsaLaListaCerradaDePrefijos` (`internal/adoption/pattern_test.go`; RED con `AB-001`, `ISO-9001`… que hoy acepta `idShape`); RED y GREEN en la CI. Sin impacto en la spec.
- [x] **T4 · H-149: `project:legacy_sources` informativa** — `AuditLegacy` devuelve `LegacyAudit` (problemas y notas); `LegacySourceAudit` en `cli`; `doctor` añade `project:legacy_sources` (solo con la clave) y `project:workspace` deja de sumar el legado; `validate` no cambia; MODIFIED RF-RID-18; `docs/usage.md`, `docs/manual-de-inicio.md`, `docs/migracion-sdd-propio.md`. Ruta: inline. Pruebas: `TestAuditLegacy_CarpetaGrande` y `…_BinariosYAusentes` (`internal/adoption/legacy_test.go`), `TestLegacySourcesAreInformativeAndDoNotDegradeTheWorkspace` y `TestLegacySourcesWarnsAMissingEntry` (`internal/cli/doctor_workspace_test.go`, sustituyen a `TestCheckWorkspaceConfigWarnsLegacySources`); RED y GREEN en la CI.

## Spec viva

H-134 y H-127 añaden requisitos a `openspec-adoption`; H-149 modifica RF-RID-18 de `requirement-identifiers`. H-129 no cambia la spec: ya dice que la lista de prefijos es cerrada.

### Capacidad: openspec-adoption

```openspec
## ADDED Requirements

### Requirement: Una Reclamación sin Ancla de un Documento con Secciones se Explica (RF-ADP-09)

Un `Origen:` o un descarte de `## Descartado` sin ancla (`<documento>` en lugar de `<documento>#<ancla>`) solo reclama la unidad de fichero entero, que solo existe en un documento sin encabezados H1–H3 o en un binario. Cuando reclama así un documento con secciones, `axiom archive adopt status` DEBE seguir contando sus secciones como pendientes y DEBE añadir un aviso por cada reclamación sin ancla que nombre el documento, la forma (`Origen:` o descarte), quién reclama (el cambio archivado o la spec viva), el número de secciones y que cada una se cita como `<documento>#<ancla>`. `axiom archive adopt check` DEBE añadir la misma causa al fallo `coverage` de cada sección del alcance que queda sin cubrir cuando el documento se cita sin ancla en un `Origen:` o en `## Descartado` del cambio, con el `<documento>#<ancla>` que la cubriría. Ninguno de los dos cambia el estado de una unidad, las reglas ni el código de salida. Un `Origen:` sin ancla de un fichero sin encabezados es la forma correcta y no avisa.

#### Scenario: `status` explica un Origen sin ancla
- **DADO** un documento del legado con cuatro secciones H2 y un cambio archivado cuyo requisito cita `Origen: docs/req.md (RF-001)`
- **CUANDO** se ejecuta `axiom archive adopt status`
- **ENTONCES** las cuatro secciones siguen pendientes
- **Y** un aviso dice que `docs/req.md` se cita sin ancla en un `Origen:` del cambio archivado, que sin ancla solo se reclama un fichero entero y que cada sección se cita como `docs/req.md#<ancla>`

#### Scenario: `check` explica la cobertura que falta
- **DADO** un cambio de adopción acotado a una sección cuyo requisito cita `Origen: docs/areas.md (RF-001)`
- **CUANDO** se ejecuta `axiom archive adopt check`
- **ENTONCES** el fallo `coverage` de la sección dice que el documento se cita sin ancla y propone `docs/areas.md#<ancla de la sección>`

#### Scenario: Un fichero sin encabezados no avisa
- **DADO** un documento del legado sin encabezados citado con `Origen: docs/notas.md (RF-001)`
- **CUANDO** se ejecuta `axiom archive adopt status`
- **ENTONCES** su unidad de fichero entero está adoptada y no hay aviso

### Requirement: El Preámbulo de un Documento es un Área de Adopción (RF-ADP-10)

El **preámbulo** de un documento Markdown son sus unidades que no caen en ninguna sección H2: cada H1 y las H3 que cuelgan de una H1 antes de su primera H2. Solo existe en un documento que tiene alguna sección H2 y alguna unidad fuera de ellas. `axiom archive adopt scan` DEBE admitir el ancla reservada `--source <documento>#:preambulo`, que ningún encabezado genera (las anclas no llevan `:`), para inventariar solo esas unidades; su huella DEBE cubrir todas las líneas fuera de las secciones H2, también las anteriores al primer encabezado, de modo que editar una sección H2 no desactualiza un inventario del preámbulo ni editar el preámbulo desactualiza el de una sección. El alcance la guarda como `<documento>#:preambulo` y `axiom archive adopt check` la vuelve a calcular igual. En un documento sin preámbulo, `#:preambulo` DEBE ser un ancla inexistente; en uno con preámbulo, el error de un ancla inexistente DEBE listarla la primera entre las válidas. El plan de áreas del alta (RF-HUB-11) DEBE proponer, detrás de las áreas H2 de cada documento que tiene preámbulo, el área `<documento>#:preambulo` con el título «Preámbulo» y su recuento de unidades, de modo que adoptar todas las áreas de un documento cubra todas sus unidades. Los identificadores ajenos del texto anterior al primer encabezado DEBEN contar como de la primera unidad del documento, para que no desaparezcan del inventario; la huella por ancla de esa unidad no cambia.

#### Scenario: El plan propone el preámbulo
- **DADO** un origen con el H1 «Requisitos», una introducción y las secciones H2 «Gestión de usuarios» e «Informes»
- **CUANDO** se calcula el plan de áreas
- **ENTONCES** propone las dos áreas H2 y, detrás, `<documento>#:preambulo` con el título «Preámbulo» y una unidad

#### Scenario: Inventariar el preámbulo
- **DADO** un documento con H1, introducción y dos secciones H2
- **CUANDO** se ejecuta `axiom archive adopt scan --source '<documento>#:preambulo' --change <cambio>`
- **ENTONCES** el inventario lleva solo la unidad H1 y el alcance `<documento>#:preambulo`
- **Y** editar una sección H2 no desactualiza ese inventario, y editar la introducción sí

#### Scenario: Sin preámbulo no hay ancla
- **DADO** un documento sin secciones H2, o que empieza por una H2 y no tiene nada fuera de ellas
- **CUANDO** se pide `--source <documento>#:preambulo`
- **ENTONCES** la orden falla como con un ancla inexistente, sin escribir nada, y `#:preambulo` no figura entre las anclas válidas

#### Scenario: El texto anterior al primer encabezado no se pierde
- **DADO** un documento que cita `RF-009` antes de su primer encabezado
- **CUANDO** se inventaría
- **ENTONCES** `RF-009` figura entre los identificadores ajenos de su primera unidad
```

### Capacidad: requirement-identifiers

```openspec
## MODIFIED Requirements

### Requirement: Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar (`sdd.legacy_sources`) (RF-RID-18)

El bloque `sdd:` de `axiom.yaml` PUEDE declarar la clave `legacy_sources`: una lista no vacía de rutas sin repetir, cada una un documento o una carpeta relativos al workspaceRoot con requisitos del sistema anterior aún no adoptados. Un valor que no sea una lista no vacía de textos no vacíos, o una ruta repetida, DEBE ser un error de `axiom workspace validate` que nombre `sdd.legacy_sources` y la línea.

Con la clave declarada, `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN leer esos orígenes con un recorrido propio, distinto del de `axiom archive adopt scan`, que solo lee identificadores: recorre todos los ficheros de texto del origen sin tope de ficheros candidatos y sin el filtro de nombre de requisitos del escaneo (un documento cuyo nombre no casa con el patrón de requisitos también se lee), con las mismas exclusiones que el escaneo (directorios por defecto, ocultos, de dependencias y las rutas declaradas en `technical_context`). Reconocen en esos orígenes los identificadores válidos para el patrón del proyecto (todas las plantillas de `sdd.id_pattern`) y los dan por ocupados en la numeración: el siguiente número libre de una serie y la numeración de los provisionales DEBEN saltarlos. Esos identificadores NO DEBEN contar como apariciones de la spec viva: ni rechazan un ADDED que reutiliza el mismo identificador (adoptar un requisito del legado con su identificador es legítimo) ni son repetidos. Un fichero de texto por encima del límite de tamaño del escaneo se omite con aviso, nunca con error. Los orígenes `.docx`, `.xlsx` y `.pdf` no aportan identificadores. El archivo NUNCA DEBE bloquearse por el tamaño de una carpeta del legado. Una ruta que no existe o sale del workspace DEBE hacer que la integración se niegue sin escribir nada, nombrando la clave `sdd.legacy_sources` de `axiom.yaml` y la ruta (y nunca la bandera `--source`), con la continuación de corregirla o retirarla si esa área ya se adoptó.

**Avisos, sin fallo.** `axiom workspace validate` DEBE avisar, sin fallar, cuando una ruta declarada en `sdd.legacy_sources` no existe, sale del workspace o no se puede recorrer, cuando alcanza el tope de 2000 ficheros candidatos del escaneo (el recuento no lee el contenido) y cuando incluye binarios (`.docx`, `.xlsx`, `.pdf`) cuyos identificadores no se leen. `axiom doctor` DEBE informar de lo mismo en una comprobación propia, `project:legacy_sources`, que solo aparece con la clave declarada, y NO DEBE sumarlo a `project:workspace`: una ruta que no existe, sale del workspace o no se puede recorrer es un aviso de esa comprobación, con un remedio que pide corregirla o retirarla; el tope de 2000 ficheros y los binarios son información que la comprobación muestra en su detalle sin dejar de pasar, de modo que un legado bien declarado, que la guía de adopción pide declarar entero mientras dura la migración, no degrada el estado de `doctor`. `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN avisar también de los binarios: como línea de texto, y con `--json` por la salida de errores (stderr), de modo que la salida JSON no cambie. Estos avisos NO DEBEN cambiar el código de salida ni impedir el archivo. Sin la clave, la integración no cambia.
(Previously: `axiom doctor` sumaba estos avisos a `project:workspace`, que pasaba a aviso con el remedio genérico de la topología, y `doctor` quedaba degradado durante toda la migración por un legado bien declarado.)

#### Scenario: Un provisional salta los números del legado

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/legado.md]}`, el patrón `RF-<DOM>-<NNN>`, un `docs/legado.md` que usa `RF-TIM-002` y `RF-TIM-003` y una spec viva con `RF-TIM-001`
- **CUANDO** se integra un documento ODD con el provisional `prov:TIM:1`
- **ENTONCES** el provisional se numera `RF-TIM-004`

#### Scenario: El carril SDD también salta los números del legado

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/legado.md]}`, el patrón `RF-<DOM>-<NNN>` y un `docs/legado.md` que usa `RF-PAG-001` a `RF-PAG-004`
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sobre un cambio con el provisional `prov:PAG:1`
- **ENTONCES** el provisional se numera `RF-PAG-005`

#### Scenario: Un origen del legado que no existe niega la integración

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/no-existe.md]}`
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** la orden termina con error que nombra `sdd.legacy_sources` y `docs/no-existe.md`
- **Y** no se escribe nada

#### Scenario: Los identificadores del legado no son repetidos

- **DADO** un legado declarado que usa `RF-TIM-001`
- **CUANDO** se integra la adopción de ese requisito con su mismo identificador
- **ENTONCES** no se rechaza por repetido ni por colisión con el legado

#### Scenario: Una carpeta de más de 2000 ficheros no bloquea el archivo

- **DADO** un proyecto con `sdd: {legacy_sources: [legado]}`, una carpeta `legado/` con más de 2000 ficheros de texto y `RF-PAG-009` en uno de ellos
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sobre un cambio con el provisional `prov:PAG:1`
- **ENTONCES** la integración se completa y el provisional se numera tras `RF-PAG-009`
- **Y** ningún error menciona el tope de ficheros

#### Scenario: Se leen los identificadores de un documento sin nombre de requisitos

- **DADO** un `legado/notas-de-cliente.md` cuyo nombre no casa con el patrón de requisitos del escaneo y que usa `RF-PAG-007`
- **CUANDO** se integra un cambio con el provisional `prov:PAG:1`
- **ENTONCES** el provisional se numera tras `RF-PAG-007`

#### Scenario: Se leen los identificadores de un prefijo propio

- **DADO** `sdd.id_pattern: HU-<NNN>`, un legado declarado que usa `HU-004` y un provisional de la serie `HU`
- **CUANDO** se integra el cambio
- **ENTONCES** el provisional se numera `HU-005`

#### Scenario: Las rutas de `technical_context` quedan excluidas del legado

- **DADO** `legacy_sources: [docs]` y `technical_context` que declara `docs/tecnico` con un documento que usa `RF-PAG-050`
- **CUANDO** se integra un cambio con el provisional `prov:PAG:1`
- **ENTONCES** `RF-PAG-050` NO ocupa número y el provisional se numera sin saltarlo por esa causa

#### Scenario: Un fichero demasiado grande se omite con aviso

- **DADO** un origen del legado con un fichero de texto por encima del límite de tamaño
- **CUANDO** se integra un cambio
- **ENTONCES** el fichero se omite con un aviso, sin error
- **Y** la integración se completa

#### Scenario: El error de un origen nombra la clave y no `--source`

- **DADO** `sdd: {legacy_sources: [../fuera]}` con una ruta que sale del workspace
- **CUANDO** se ejecuta `axiom sdd archive-integrate`
- **ENTONCES** la orden termina con error que nombra `sdd.legacy_sources` y la ruta
- **Y** el texto del error NO contiene `--source`
- **Y** no se escribe nada

#### Scenario: `validate` avisa y `doctor` informa de una carpeta grande

- **DADO** `sdd: {legacy_sources: [legado]}` y una carpeta `legado/` que alcanza 2000 ficheros candidatos
- **CUANDO** se ejecutan `axiom workspace validate` y `axiom doctor`
- **ENTONCES** `validate` emite un aviso que nombra `sdd.legacy_sources` y la ruta `legado`
- **Y** `doctor` lo muestra en el detalle de `project:legacy_sources`, que pasa, y `project:workspace` no cambia
- **Y** ninguna falla ni queda degradada por ese motivo

#### Scenario: `validate` avisa y `doctor` informa de los binarios del legado

- **DADO** `sdd: {legacy_sources: [legado]}` y un `legado/requisitos.docx`
- **CUANDO** se ejecutan `axiom workspace validate` y `axiom doctor`
- **ENTONCES** `validate` emite un aviso que indica que los identificadores de `legado/requisitos.docx` no se leen, y `doctor` lo muestra en el detalle de `project:legacy_sources`, que pasa
- **Y** el código de salida no cambia por el aviso

#### Scenario: `doctor` avisa de una ruta del legado que no existe

- **DADO** `sdd: {legacy_sources: [docs/no-existe.md]}`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:legacy_sources` es un aviso que nombra `docs/no-existe.md`, con el remedio de corregir o retirar la entrada
- **Y** `project:workspace` no cambia

#### Scenario: Sin la clave, `doctor` no tiene la comprobación del legado

- **DADO** un proyecto sin `sdd.legacy_sources`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** no aparece `project:legacy_sources`

#### Scenario: `archive-integrate` avisa de los binarios sin alterar la salida JSON

- **DADO** el mismo legado con un `.docx` y un cambio con un provisional
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sin `--json`
- **ENTONCES** la salida incluye una línea de aviso sobre el binario y la integración se completa
- **Y** con `--json`, el aviso sale por stderr y la salida JSON por stdout es idéntica a la de un legado sin binarios

#### Scenario: Sin la clave, la integración no cambia

- **DADO** un proyecto sin `sdd.legacy_sources`
- **CUANDO** se integra un cambio con un provisional
- **ENTONCES** la numeración y la salida son las de siempre y no se emite ningún aviso del legado
```

## Candidatos a hallazgo

_(ninguno todavía)_

## Verificación en F7

- F7.3: `axiom doctor` en la maestra de KVP25 con `legacy_sources: [specs]` no sale `degraded` solo por el legado (la comprobación `project:legacy_sources` pasa con el detalle informativo).
- F7.3: el plan de áreas del alta muestra el preámbulo de `01_Requisitos_Funcionales.md` (`#:preambulo`).

## Progreso

- 2026-12-11: exploración hecha y documento creado.
- 2026-12-11: T2 (`24a59f80c`), T3 (`b8569bcfd`) y T4 (`b87945a2b`) hechas; local: `gofmt -l` y `go vet` de `internal/adoption/...`, `internal/cli`, `internal/doctor` y `cmd/axiom` limpios. T1 implementada sin commit, a la espera de la decisión de la coordinadora sobre las pruebas de `internal/hub` y de S31.
- 2026-12-11: la coordinadora autoriza ajustar solo los recuentos de `internal/hub/init_test.go`. T1 cerrada en el commit de cierre con `axiom archive integrate --odd adopcion-ronda-3` (RF-ADP-09 y RF-ADP-10; RF-RID-18 modificado). RED y GREEN, en la CI de la PR (sin `go test` local).

## Siguiente paso

- PR a mano, CI (`wait`), merge con merge commit y `done`; después, las dos comprobaciones de F7.3.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ADP:1
    definitive: RF-ADP-09
    capability: openspec-adoption
    requirement: Una Reclamación sin Ancla de un Documento con Secciones se Explica (RF-ADP-09)
  - provisional: prov:ADP:2
    definitive: RF-ADP-10
    capability: openspec-adoption
    requirement: El Preámbulo de un Documento es un Área de Adopción (RF-ADP-10)
```
