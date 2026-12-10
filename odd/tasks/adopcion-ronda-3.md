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
- **Plan.** `PlanAreas` antepone el área «Preámbulo» (`<doc>#:preambulo`) a las H2 de un documento que la tiene. El hub deriva `adopcion-preambulo` (o `adopcion-<doc>-preambulo` si se repite) sin cambios.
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

- [ ] **T1 · H-134: el preámbulo es un área** — selector `#:preambulo` en `section.go`, área en `PlanAreas`, texto inicial en `Units`, ADDED en `openspec-adoption`. Ruta: inline (unidad única, sin motivo de delegación). Pruebas: `internal/adoption/section_test.go`, `plan_test.go`, `scan_source_test.go`, `internal/adoption/adoptcheck/check_scope_test.go`.
- [x] **T2 · H-127: `Origen:` sin ancla explicado** — aviso en `AdoptionStatus` (`warnAnchorless`) y causa en el fallo `coverage` de `check` (`anchorlessHint`); ADDED `prov:ADP:1` en `openspec-adoption`. Ruta: inline. Pruebas: `TestAdoptionStatus_ReclamacionSinAnclaDeUnDocumentoConSeccionesAvisa` y `…DeUnFicheroEnteroNoAvisa` (`internal/adoption/status_test.go`), `TestCheck_OrigenSinAnclaExplicaLaCoberturaQueFalta` (`internal/adoption/adoptcheck/check_claims_test.go`); RED y GREEN en la CI.
- [x] **T3 · H-129: una sola lista de prefijos** — `foreignIDPrefixes` alimenta `foreignIDPattern` e `idShape`; la guía (`docs/manual-de-inicio.md`, paso 1 de la adopción) enumera la lista y explica por qué es cerrada. Ruta: inline. Prueba: `TestIDShapeUsaLaListaCerradaDePrefijos` (`internal/adoption/pattern_test.go`; RED con `AB-001`, `ISO-9001`… que hoy acepta `idShape`); RED y GREEN en la CI. Sin impacto en la spec.
- [ ] **T4 · H-149: `project:legacy_sources` informativa** — `AuditLegacy` separa problemas y notas; `doctor` con comprobación propia; MODIFIED RF-RID-18; docs; cierre con `axiom archive integrate --odd adopcion-ronda-3`. Ruta: inline. Pruebas: `internal/adoption/legacy_test.go`, `internal/cli/legacy_ids_test.go`, `internal/cli/doctor_legacy_sources_test.go`.

## Spec viva

H-134 y H-127 añaden requisitos a `openspec-adoption`; H-149 modifica RF-RID-18 de `requirement-identifiers`. H-129 no cambia la spec: ya dice que la lista de prefijos es cerrada.

### Capacidad: openspec-adoption

```openspec
## ADDED Requirements

### Requirement: Una Reclamación sin Ancla de un Documento con Secciones se Explica (prov:ADP:1)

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
```

## Candidatos a hallazgo

_(ninguno todavía)_

## Verificación en F7

- F7.3: `axiom doctor` en la maestra de KVP25 con `legacy_sources: [specs]` no sale `degraded` solo por el legado (la comprobación `project:legacy_sources` pasa con el detalle informativo).
- F7.3: el plan de áreas del alta muestra el preámbulo de `01_Requisitos_Funcionales.md` (`#:preambulo`).

## Progreso

- 2026-12-11: exploración hecha y documento creado.

## Siguiente paso

- T1.
