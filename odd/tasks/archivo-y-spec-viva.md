# ODD: documentos tipados en `archive list|show`, avisos del detalle y promoción de capacidades nuevas (archivo-y-spec-viva)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/archivo-y-spec-viva.md`. Espejo Engram: `odd/archivo-y-spec-viva/tasks`, proyecto `axiom`.
> Rama: `fix/archivo-y-spec-viva` · worktree `C:\repos\axiom-wt\archivo-y-spec-viva\axiom` · base `origin/main` `38def9153`.
> Sesión S32 de la ronda 3 de correcciones tras la prueba de migración (F7.2).

Tipo: bug

## Objetivo

Cerrar cinco hallazgos ya triados (decisiones en `TRIAJE.md` › «Ronda 3»):

- **H-140 (corregir P2).** `axiom archive list` y `axiom archive show` muestran los documentos tipados.
- **H-141 (corregir P3).** La ruta de un documento tipado es relativa a la carpeta maestra del workspace, no al repositorio de specs.
- **H-142 (corregir P3).** El detalle de una capacidad (`GetSpecDetail`) propaga sus avisos de lectura.
- **H-148 (corregir P3).** Una capacidad nueva escrita como delta solo ADDED (adopción) se promueve como spec completa: sin el título «Delta para» y con `## Requirements`.
- **H-123 (mejorar P3).** `axiom sdd archive-compose` rechaza la delta de un documento tipado y remite a `axiom sdd archive-integrate --check`.

## Exploración (en `38def9153`)

### H-140 · `archive list` y `show` no pintan los documentos tipados

- `cmd/axiom/main.go:1566-1601` (`runArchiveList`) imprime DOMINIO, REQUISITOS, ESCENARIOS y TÍTULO; ignora `LivingSpecEntry.Documents`. Una capacidad solo tipada sale con `0 0` y su nombre como título.
- `cmd/axiom/main.go:1605-1638` (`runArchiveShow`) imprime la cabecera y `content`, que es `""` para una capacidad solo tipada (`internal/livingdoc/service.go:136-140`): el cuerpo sale vacío aunque `entry.Documents` trae el Markdown de cada documento.
- Las dos órdenes escriben con `fmt.Printf` y terminan con `os.Exit`, así que no tienen prueba en proceso. `cmd/axiom/main.go` está en el límite del trinquete (2028 líneas): las dos funciones pasan a `cmd/axiom/archive_living.go` con la salida inyectada y la línea base de `main.go` baja.
- Patrón: los otros lectores del catálogo son el panel (`internal/dashboard/service.go:896,901`), que ya pinta los documentos (`internal/dashboard/assets/js/screens/livingdoc.js:141-153`), y `axiom archive coldstart`, que escribe y no lista. No hay otro.
- Requisitos: RF-LDO-07 y RF-LDO-08 no mencionan los documentos tipados: se modifican.

### H-141 · la ruta del documento tipado es relativa al repositorio de specs

- `internal/livingdoc/typed.go:132-140` (`relativeToWorkspace`) sube dos niveles desde `<planning home>/specs`, es decir, a `loc.WorkspaceRoot` (`internal/workspace/locate.go:459-468`, `Roots`). En un multirepo `WorkspaceRoot` es el repositorio de specs y la ruta sale `openspec/specs/x/glosario.md` en vez de `repo-specs/openspec/specs/x/glosario.md`.
- Corrección: `indexerFor` pasa `loc.Master` al indexador con los tipos (`WithSpecDocuments`) y la ruta se calcula contra él. En un embebido `Master == WorkspaceRoot` y nada cambia.
- Patrón: `grep 'filepath.Dir(filepath.Dir('` da `internal/changestart/links.go:128` (raíz de un cambio, no de specs: `<home>/changes/<c>` → `<home>`, uso interno), `internal/dashboard/increment_next.go:47` y `internal/sddstatus/spec_artifacts.go:58` (comparaciones de rutas absolutas, no rutas mostradas). Ninguno muestra una ruta relativa a la persona.
- Requisito: RF-LDO-12 dice «su ruta relativa» sin la raíz: se modifica.

### H-142 · el detalle descarta los avisos

- `internal/livingdoc/service.go:133` descarta el aviso del patrón (`indexer, _ := s.indexerFor(loc)`) y `:137` y `:149` descartan los avisos de `readTypedDocuments`. El catálogo sí los reúne (`service.go:98-119`).
- `internal/dashboard/service.go:901` solo reenvía `GetSpecDetail`; `internal/dashboard/server_archive.go:30-38` responde `entry` y `content`. Con un campo `warnings` en `LivingSpecEntry` (vacío y omitido en el catálogo) no cambia la firma ni `dashboard/service.go`, que también toca S36.
- El visor del panel (`livingdoc.js:156-198`) pinta los avisos del catálogo pero no los del detalle: se añaden.
- Requisito: RF-LDO-14 dice que los avisos no hacen fallar «el catálogo ni el detalle», pero solo el catálogo los emite: se modifica.

### H-148 · la capacidad nueva hereda la forma de delta

- `internal/assets/skills/sdd-spec/references/openspec-adoption.md:15` (paso 3) obliga a escribir una delta **solo** `## ADDED Requirements` «incluso para una capacidad nueva», con prioridad sobre la spec completa del paso 2 de `sdd-spec/SKILL.md:192-196`, que es lo que repite `internal/sddstatus/status.go:1598` («las nuevas, como spec completa»). Las dos reglas se contradicen.
- `internal/livespec/change.go:331-333` (`composeChangeCapability`) copia tal cual una capacidad sin spec viva: la delta de adopción llega a `openspec/specs/<cap>/spec.md` con `# Delta para …` y `## ADDED Requirements`, que luego muestran `archive list` y el panel.
- La regla de adopción tiene motivo: `axiom archive adopt check` valida que la delta sea solo ADDED. Se resuelve en la promoción: `openspecdoc.PromoteNewSpec` convierte una delta solo ADDED en spec completa (título sin el prefijo `Delta para|for|de|del` o `Delta:`, `# Delta` a secas pasa a `# <capacidad>`, y `## ADDED Requirements` a `## Requirements`); una spec completa se copia byte a byte como hoy. Las skills y el motivo de `status.go` pasan a decir que se aceptan las dos formas.
- Patrón: la integración ODD (`internal/livespec/plan.go:419-421`) ya renderiza con `RenderNewSpec` y los documentos tipados nuevos (`internal/livespec/typed.go:155-163`) con `RenderNewDocument`. Solo la copia de `change.go` tenía el problema.
- Requisito: RF-ARC-15 no dice la forma de la capacidad promovida: requisito nuevo.

### H-123 · `archive-compose` y los documentos tipados

- `internal/cli/sdd_archive_compose.go:136-149` compone siempre con la gramática de requisitos. Con la delta de un documento tipado (`## ADDED Entries`) falla con un mensaje de la gramática («canonical spec has no "### Requirement:" headings» o «delta spec declares no ADDED…») que no dice qué hacer.
- Ya está documentado que no los compone (`internal/assets/skills/sdd-archive/SKILL.md:177`, `openspec-adoption.md:24`, `docs/manual-de-inicio.md:774`). Decisión del triaje: aviso. La orden se niega sin escribir, con un error tipado que nombra la delta y remite a `axiom sdd archive-integrate --cwd <dir> --change <cambio> --check`.
- Requisito nuevo en `sdd-archive-lifecycle`.

## Alcance autorizado

`cmd/axiom/main.go`, `cmd/axiom/archive_living.go` (nuevo), `internal/livingdoc/`, `internal/dashboard/assets/js/screens/livingdoc.js`, `internal/openspecdoc/`, `internal/livespec/change.go`, `internal/cli/sdd_archive_compose.go`, `internal/sddstatus/status.go` (solo el texto del motivo), las skills `sdd-spec` y `sdd-archive`, `docs/manual-de-inicio.md`, `.size-baseline.txt`, sus pruebas, las specs vivas `living-documentation` y `sdd-archive-lifecycle` y este documento. No se toca `internal/dashboard/service.go` (S36).

## Verificación

- TDD: desactivado (sin configuración de TDD en el proyecto ni en la sesión).
- Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): RED y GREEN en la CI de la PR. En local, `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Previsión: unas 450 líneas; sin `delivery.split_hint_lines`, entrega `single-pr`.

## Tareas

- [x] **T1 · H-141** — inline. `WithSpecDocuments(types, root)` y ruta relativa a `loc.Master` (`documentsRootOf`); prueba `TestTypedDocumentPathIsRelativeToTheMasterFolderInAMultirepo` en `internal/livingdoc/typed_paths_test.go` (RED y GREEN en la CI). Delta de RF-LDO-12. Commit `4852c1a85`.
- [x] **T2 · H-142** — inline. `LivingSpecEntry.Warnings` en el detalle (avisos de `spec.md`, de los documentos y del patrón); el visor del panel los pinta. Pruebas `TestTypedDetailCarriesTheReadingWarnings` y `TestTypedDetailWithoutWarningsOmitsTheField` (`internal/livingdoc/typed_paths_test.go`) y los marcadores de `TestSpecsDomainRouteIsWired` (`internal/dashboard/knowledge_assets_test.go`), RED y GREEN en la CI. Delta de RF-LDO-14. Commit `a6d4b8fa4`.
- [x] **T3 · H-140** — inline. `cmd/axiom/archive_living.go` con `archiveListCommand` y `archiveShowCommand` (salida inyectada); columna DOCUMENTOS solo con documentos tipados y documentos tras `spec.md`. Pruebas en `cmd/axiom/archive_living_test.go` (RED y GREEN en la CI); `main.go` baja de 2028 a 1955 líneas y la línea base con él. Manual actualizado. Delta de RF-LDO-07 y RF-LDO-08.
- [x] **T4 · H-148** — inline. `openspecdoc.PromoteNewSpec` (`internal/openspecdoc/promote.go`) y su uso en `livespec.composeChangeCapability`; las skills `sdd-spec` (y su guía de adopción) y `sdd-archive` y el motivo de `status.go` dicen que se aceptan las dos formas. Pruebas `TestPromoteNewSpec` (`internal/openspecdoc/promote_test.go`), `TestPlanChangePromotesANewCapabilityWrittenAsAnAddedOnlyDelta` (`internal/livespec/change_promote_test.go`) y `TestSkillsAgreeOnTheNewCapabilityPromotion` (`internal/assets/new_capability_promotion_test.go`), RED y GREEN en la CI. Requisito nuevo en `sdd-archive-lifecycle`.
- [x] **T5 · H-123** — inline. `TypedDeltaComposeError` y `refuseTypedDelta` en `archive-compose` (antes de las guardas de escritura), ayuda, skill `sdd-archive` y manual. Pruebas `TestRunSDDArchiveComposeRefusesATypedDocumentDelta` y `TestSDDArchiveComposeHelpNamesTheTypedDocumentRefusal` (`internal/cli/sdd_archive_compose_typed_test.go`), RED y GREEN en la CI. Requisito nuevo en `sdd-archive-lifecycle`.
- [x] **T6 · Cierre** — `axiom archive integrate --odd archivo-y-spec-viva` (compone `living-documentation` y `sdd-archive-lifecycle`; `prov:ARC:1` → `RF-ARC-21`, `prov:ARC:2` → `RF-ARC-22`, también en los comentarios y pruebas del código).

## Progreso

- 2026-12-11: exploración hecha; los cinco hallazgos siguen en `main` (`38def9153`).
- 2026-12-11: T1–T5 con `gofmt -l` limpio y `go vet` de `internal/livingdoc`, `internal/dashboard`, `cmd/axiom`, `internal/openspecdoc`, `internal/livespec`, `internal/assets`, `internal/sddstatus` e `internal/cli` sin avisos; `node --check` del visor. Commits `4852c1a85` (T1), `a6d4b8fa4` (T2), `3ce28e46a` (T3), `ae2bb262f` (T4), `af42cd2d3` (T5). Las pruebas corren en la CI de la PR. T6 integra la spec viva.

## Verificación en F7

- F7.3: `axiom archive show <capacidad>` de una capacidad solo tipada lista sus documentos con su contenido; `axiom archive list` muestra la columna DOCUMENTOS.
- F7.3: la capacidad nueva adoptada (`organizations`) se archiva con su título real y `## Requirements`, sin «Delta para» ni `## ADDED Requirements`.
- F7.3: en el panel de un multirepo, la ruta de un documento tipado empieza por el repositorio de specs.

## Candidatos a hallazgo

- (ninguno por ahora)

## Spec viva

H-140 modifica RF-LDO-07 y RF-LDO-08; H-141, RF-LDO-12; H-142, RF-LDO-14. H-148 y H-123 añaden dos requisitos a `sdd-archive-lifecycle`.

### Capacidad: living-documentation

```openspec
## MODIFIED Requirements

### Requirement: Comando `axiom archive list` (RF-LDO-07)

El comando `axiom archive list [--path <dir>]` DEBE presentar una tabla formateada con las especificaciones vivas activas, sus títulos, cantidad de requerimientos y escenarios BDD. Cuando alguna capacidad lista documentos tipados (RF-LDO-12), la tabla DEBE añadir la columna DOCUMENTOS con los tipos de cada capacidad (un guion si no tiene ninguno); sin documentos tipados la tabla es la de siempre. Los avisos del catálogo DEBEN imprimirse antes de la tabla.
(Previously: la tabla no mostraba los documentos tipados y una capacidad solo tipada aparecía con cero requisitos y escenarios sin más)

#### Scenario: Listado de especificaciones en consola
- **DADO** un workspace con especificaciones vivas
- **CUANDO** el usuario ejecuta `axiom archive list`
- **ENTONCES** se imprime una tabla con las columnas DOMINIO, REQUISITOS, ESCENARIOS y TÍTULO

#### Scenario: El listado muestra los documentos tipados
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md`
- **CUANDO** el usuario ejecuta `axiom archive list`
- **ENTONCES** la tabla tiene la columna DOCUMENTOS
- **Y** la fila de `datos` lista `glosario`

---

### Requirement: Comando `axiom archive show` (RF-LDO-08)

El comando `axiom archive show <dominio> [--path <dir>]` DEBE mostrar en consola el detalle completo de la especificación viva para el dominio solicitado, incluyendo su propósito, lista de requerimientos y escenarios. Tras el contenido de `spec.md` DEBE mostrar cada documento tipado de la capacidad (RF-LDO-12) con su título, su ruta, su número de entradas y su Markdown íntegro; una capacidad que solo tiene documentos tipados (RF-LDO-13) muestra solo sus documentos. Los avisos del detalle (RF-LDO-14) DEBEN imprimirse antes de la cabecera.
(Previously: `show` imprimía solo `spec.md`, y el de una capacidad solo tipada salía con el cuerpo vacío)

#### Scenario: Consulta de una especificación viva por dominio
- **DADO** una especificación viva existente para `workspace-topology`
- **CUANDO** el usuario ejecuta `axiom archive show workspace-topology`
- **ENTONCES** la CLI imprime el detalle estructurado de la especificación y sus requerimientos

#### Scenario: Consulta de una capacidad que solo tiene documentos tipados
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md` (entradas `### Cliente` y `### Pedido`)
- **CUANDO** el usuario ejecuta `axiom archive show datos`
- **ENTONCES** la CLI imprime el título del documento `glosario`, su ruta y sus dos entradas
- **Y** el Markdown íntegro de `glosario.md`

---

### Requirement: Activación de los documentos tipados en el panel (RF-LDO-12)

El catálogo y el detalle de las especificaciones vivas DEBEN regirse por la clave `sdd.spec_documents` de `axiom.yaml`:

- Sin la clave, el catálogo y el detalle DEBEN ser idénticos a los previos a este cambio: el servidor NO DEBE leer ningún `<tipo>.md` ni emitir ningún aviso nuevo.
- Con la clave, el servidor DEBE listar solo los documentos de los tipos activados, tomados de la lista cerrada de tipos de RF-SPD-01.
- Cada documento listado en el catálogo DEBE llevar su tipo, el título del tipo, su ruta relativa a la carpeta maestra del workspace (en un multirepo empieza por el repositorio de specs) y sus entradas por título (los encabezados `### ` del documento), sin el cuerpo de las entradas.
(Previously: la ruta era relativa al padre del planning home, que en un multirepo es el repositorio de specs y no la carpeta maestra)

#### Scenario: Sin la clave el catálogo no cambia

- **DADO** un proyecto sin `sdd.spec_documents` en `axiom.yaml`, con la capacidad `proyecto` que contiene `spec.md` y un `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la respuesta es idéntica a la que produce el catálogo sin documentos tipados
- **Y** no incluye `glosario.md` entre los documentos de la capacidad
- **Y** `warnings` no contiene ningún aviso nuevo

#### Scenario: Sin la clave el detalle no cambia

- **DADO** el mismo proyecto sin `sdd.spec_documents`
- **CUANDO** se efectúa `GET /api/archive/specs/proyecto`
- **ENTONCES** la respuesta conserva `entry` y `content` y no incluye ningún documento tipado

#### Scenario: Con la clave se listan los tipos activados con sus entradas

- **DADO** `sdd.spec_documents: [glosario, flujos]` y la capacidad `proyecto` con `spec.md`, `glosario.md` (entradas `### Cliente` y `### Pedido`) y `flujos.md` (entrada `### Alta`)
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la capacidad `proyecto` lista dos documentos: `glosario` con las entradas `Cliente` y `Pedido`, y `flujos` con la entrada `Alta`
- **Y** cada documento lleva su tipo, el título del tipo y su ruta
- **Y** ninguna entrada incluye el cuerpo

#### Scenario: Un tipo activado cuyo fichero no existe no se lista

- **DADO** `sdd.spec_documents: [glosario, flujos]` y la capacidad `proyecto` con solo `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la capacidad lista únicamente el documento `glosario`
- **Y** no se emite ningún aviso por la ausencia de `flujos.md`

#### Scenario: Un documento sin entradas se lista vacío

- **DADO** `sdd.spec_documents: [glosario]` y un `glosario.md` sin ningún encabezado `### `
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** el documento `glosario` se lista con una lista de entradas vacía

#### Scenario: En un multirepo la ruta parte de la carpeta maestra

- **DADO** un multirepo con el repositorio de specs `repo-specs`, `sdd.spec_documents: [glosario]` y la capacidad `datos` con `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la ruta del documento es `repo-specs/openspec/specs/datos/glosario.md`

---

### Requirement: Avisos de documentos tipados informativos (RF-LDO-14)

Con `sdd.spec_documents` declarada, un fichero `<tipo>.md` cuyo nombre pertenece a la lista cerrada de RF-SPD-01 pero cuyo tipo no está activado NO DEBE listarse, y el catálogo DEBE añadir a `warnings` un aviso que nombre el fichero y la clave `sdd.spec_documents`. Un `<tipo>.md` de un tipo activado que no se pueda leer DEBE producir un aviso que nombre el fichero. Ninguno de estos casos DEBE hacer fallar el catálogo ni el detalle (RF-LDO-03: la comprobación es informativa). El detalle de una capacidad (`GET /api/archive/specs/<dominio>`) DEBE llevar en `entry.warnings` los avisos de lectura de su `spec.md` (RF-LDO-03), los de sus documentos tipados y el del patrón de identificadores inaccesible, y el visor del panel y `axiom archive show` DEBEN mostrarlos; sin avisos el campo se omite. Un fichero `.md` cuyo nombre no pertenece a la lista cerrada NO DEBE listarse ni producir aviso.
(Previously: el detalle descartaba los avisos; solo el catálogo los emitía)

#### Scenario: Tipo presente pero no activado

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `flujos.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** `flujos.md` no figura entre los documentos de `proyecto`
- **Y** `warnings` contiene un aviso que nombra `flujos.md` y `sdd.spec_documents`
- **Y** la respuesta es HTTP 200

#### Scenario: El detalle lleva los avisos de la capacidad

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `flujos.md`
- **CUANDO** se efectúa `GET /api/archive/specs/proyecto`
- **ENTONCES** responde HTTP 200
- **Y** `entry.warnings` contiene un aviso que nombra `flujos.md` y `sdd.spec_documents`

#### Scenario: Documento ilegible

- **DADO** `sdd.spec_documents: [glosario]` y un `glosario.md` que no se puede leer
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** responde HTTP 200 con el resto del catálogo
- **Y** `warnings` contiene un aviso que nombra `glosario.md`

#### Scenario: Un `.md` fuera de la lista cerrada se ignora

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `notas.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** `notas.md` no se lista
- **Y** no se emite ningún aviso sobre `notas.md`
```

### Capacidad: sdd-archive-lifecycle

```openspec
## ADDED Requirements

### Requirement: Una Capacidad Nueva se Promueve como Spec Completa (RF-ARC-21)

El paso de archivado del cambio (RF-ARC-15) DEBE escribir una capacidad nueva (sin spec viva) como spec completa. Si su fichero del cambio ya es una spec completa (sin secciones `## ADDED|MODIFIED|REMOVED|RENAMED Requirements`), DEBE copiarse byte a byte, como hasta ahora. Si es una delta con solo `## ADDED Requirements`, que es la forma que exige la adopción (RF-ADP-02 de `openspec-adoption`), DEBE promoverse: el título `# Delta para <X>` (también `Delta for`, `Delta de`, `Delta del` o `Delta: <X>`) pasa a `# <X>`, un título `# Delta` a secas pasa a `# <capacidad>`, y cada encabezado `## ADDED Requirements` pasa a `## Requirements`; el resto del fichero, requisitos y líneas `Origen:` incluidos, se conserva byte a byte. Los encabezados dentro de un bloque de código no cambian. La delta del cambio archivado NO cambia.

#### Scenario: La capacidad nueva de una adopción lleva su título real
- **DADO** un cambio cuya capacidad nueva `documentos` tiene la delta `# Delta para Documentos` con solo `## ADDED Requirements`
- **CUANDO** se ejecuta `axiom sdd archive-integrate`
- **ENTONCES** `openspec/specs/documentos/spec.md` empieza por `# Documentos`
- **Y** tiene `## Requirements` y no `## ADDED Requirements`
- **Y** la delta del cambio conserva su título y su cabecera

#### Scenario: Una spec completa nueva se copia sin cambios
- **DADO** un cambio cuya capacidad nueva `nuevo` es una spec completa con `## Requirements`
- **CUANDO** se ejecuta el paso de archivado
- **ENTONCES** la spec viva de `nuevo` es idéntica, byte a byte, al fichero del cambio

### Requirement: `archive-compose` Rechaza la Delta de un Documento Tipado (RF-ARC-22)

`axiom sdd archive-compose --canonical --delta` compone solo requisitos de `spec.md`. Cuando la delta tiene secciones `## ADDED|MODIFIED|REMOVED|RENAMED Entries` (la delta de un documento tipado, RF-SPD-03 de `spec-typed-documents`), la orden NO DEBE componer ni escribir nada y DEBE fallar con un error tipado que nombre la delta y remita a `axiom sdd archive-integrate --cwd <dir> --change <cambio> --check`, que integra también los documentos tipados.

#### Scenario: La delta de un glosario se rechaza con la continuación
- **DADO** una delta `glosario.md` con `## ADDED Entries`
- **CUANDO** se ejecuta `axiom sdd archive-compose --canonical <glosario vivo> --delta <glosario.md> --output <destino>`
- **ENTONCES** la orden falla con un error que nombra la delta y `axiom sdd archive-integrate`
- **Y** el destino no se escribe
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ARC:1
    definitive: RF-ARC-21
    capability: sdd-archive-lifecycle
    requirement: Una Capacidad Nueva se Promueve como Spec Completa (RF-ARC-21)
  - provisional: prov:ARC:2
    definitive: RF-ARC-22
    capability: sdd-archive-lifecycle
    requirement: '`archive-compose` Rechaza la Delta de un Documento Tipado (RF-ARC-22)'
```
