# ODD: los documentos tipados conservan su fin de línea (S64)
> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/documentos-tipados-crlf.md`, en la rama `fix/documentos-tipados-crlf` (worktree `C:\repos\axiom-wt\documentos-tipados-crlf\axiom`, creado desde `main` `517161475`).
> Espejo de recuperación en Engram: topic `odd/documentos-tipados-crlf/tasks`, proyecto `axiom`.
> Sesión hija S64 de la ronda 9 de correcciones tras la prueba de migración. Hallazgo: H-226 (F7.8 F4).
Tipo: bug
## Objetivo
Que la integración de los documentos de spec tipados (`glosario.md`, `modelo-datos.md`…) escriba cada documento con un único fin de línea, el de su canónica (o el de la delta si el documento es nuevo), en lugar de mezclar LF y CRLF.
## Problema y porqué
- Con `core.autocrlf=true` en Windows, las deltas y los `spec.md` vivos están en CRLF. Tras `axiom archive integrate`, los documentos tipados quedaban en LF o con los finales mezclados (F7.8 F4). #538 (`ab3ba1e05`) arregló solo la ruta de requisitos (`PromoteNewSpec`, `\r?` en la sección de requisitos).
- La ruta de documentos tipados es otra: `planDocument` (`internal/livespec/typed.go`) → `RenderNewDocument` (escribe `\n` literal) o `ComposeEntries`, cuya gramática de secciones `## <OP> Entries` no admitía `\r`, de modo que una delta CRLF no componía y se caía a `renderDelta` (LF) sobre la canónica CRLF.
## Alcance autorizado
- `internal/openspecdoc` (gramática, composición, `RenderNewDocument`), `internal/livespec` (`planDocument`), una prueba de integración en `internal/cli`.
- Este documento y, si procede, la spec viva por ODD.
- No toca: Azure DevOps, `RenderNewSpec` si no hay evidencia de defecto (ver decisiones).
## Restricciones
- Mensajes y documentos en español. Pruebas locales solo de los paquetes tocados; en `internal/cli` siempre con `-run`. Sin `AXIOM_TEST_BUILD_BINARIES=1`.
- Sin variantes huérfanas: toda función de producción nueva con llamante de producción en el mismo commit.
## Modo de trabajo
- TDD estricto (instrucción de la sesión): RED observado antes de GREEN; ejecutor `go test <paquete> -count=1 -run <pruebas>`.
- Rutas: todas las tareas en línea (unidades de unas decenas de líneas, sin disparador de delegación).
- Entrega: `single-pr`, un commit por tarea.
## Tareas
- [x] **T1 · Composición y renderizado conservan el fin de línea (`internal/openspecdoc`).** `composeBlocks` decide el final de línea una sola vez (`LineEnding(canonical, delta)`: el del primer salto de la canónica, o el de la delta si la canónica no tiene saltos), analiza la delta en LF y convierte cada bloque insertado o sustituido (`blockComposer.fit`); el renombrado y la anotación de superado conservan el `\r` de la línea de encabezado; los encabezados y la sección de `Entries` admiten `\r?`. `RenderNewDocument` escribe con el final de línea de sus entradas. Ruta: inline. RED (`go test ./internal/openspecdoc -run 'CRLF|LineEnding|CarriageReturn|Mixed|EmptyCanonical|TestComposeKeeps|RenderNewDocument'`): fallan `TestComposeEntriesKeepsTheCanonicalLineEnding` (CRLF/CRLF: `delta spec declares no ADDED, MODIFIED, REMOVED, or RENAMED entries`; CRLF/LF: salidas con `### Paciente\n\nPersona…` mezcladas; RENAMED: `### Franja\n\r\n`), `TestComposeEntriesOnAnEmptyCanonicalFollowsTheDelta`, `TestComposeEntriesOnAMixedCanonicalUsesTheFirstLineBreak`, `TestComposeKeepsTheCanonicalLineEnding` (RENAMED/REMOVED CRLF: `missing required "(Reason: ...)" note`; CRLF/LF mezclado) y `TestRenderNewDocumentFollowsTheLineEndingOfItsEntries`; `TestEntryTitlesDoNotCarryTheCarriageReturn` pasa ya en RED. GREEN: `ok internal/openspecdoc`. Regresión: `go test ./internal/livespec ./internal/isoevidence ./internal/adoption/... ./internal/reqtrace ./internal/sddstatus -count=1`: `ok`.
- [x] **T2 · `planDocument` (`internal/livespec`) con documento nuevo y existente en CRLF.** Un documento nuevo se escribe con el final de línea de la delta (`ParseEntryDelta` entrega los cuerpos en LF, así que `planDocument` aplica `WithLineEnding(…, LineEnding(text))` al resultado de `RenderNewDocument`); uno existente compone con `ComposeEntries`, que ya conserva el de la canónica (T1). Ruta: inline. RED con el `openspecdoc` anterior (T1 revertido, `git checkout HEAD~1 -- internal/openspecdoc/compose.go render.go`) y `go test ./internal/livespec -run 'TestPlanChange(CreatesATypedDocumentWithTheLineEndingOfItsDelta|ComposesATypedDocumentKeepingTheCanonicalLineEnding|ResumesATypedDocumentKeepingTheCanonicalLineEnding|KeepsALFTypedDocumentFreeOfCarriageReturns)'`: fallan las cuatro (la de composición con delta CRLF daba `resumed` sin omitidas: el síntoma del camino alternativo). Con T1 y sin el cambio de `planDocument` fallan `…CreatesATypedDocumentWithTheLineEndingOfItsDelta` y `…ResumesATyped…` (esta por mi expectativa: `renderDelta` deja una línea en blanco tras el último bloque, también en LF; corregida la expectativa, no el código). GREEN: `go test ./internal/livespec ./internal/openspecdoc -count=1`: `ok`.
- [x] **T3 · Integración `axiom sdd archive-integrate` en CRLF (`internal/cli`).** Dos pruebas nuevas en `sdd_archive_integrate_crlf_test.go`: `TestSDDArchiveIntegrateTypedDocumentsKeepCRLF` (ficheros CRLF escritos explícitamente: `glosario.md` nuevo y `modelo-datos.md` existente con MODIFIED y ADDED; sin reanudación, uniformes en CRLF y con las entradas de la delta byte a byte; segunda ejecución sin cambios) y `TestSDDArchiveIntegrateTypedDocumentsWithGitAutoCRLF` (con `git config core.autocrlf true`, los ficheros se confirman en LF y se rematerializan con `git checkout`; la prueba comprueba que git los dejó en CRLF antes de integrar). Ruta: inline. RED con el código de producción de `main` (`git checkout HEAD~2 -- compose.go render.go typed.go`): `…KeepCRLF` falla con `resultados = map[glosario:created modelo-datos:resumed]; quiero … composed` y `…WithGitAutoCRLF` con `glosario.md mezcla finales de línea: "# Glosario: pagos\n\nIntegrado desde el cambio SDD `x`.\n…"` y `modelo-datos.md … Entidad con importe y fecha.\r\n### Lote\n\nConjunto de cobros.\n\n` (el síntoma de F4: LF y mezcla en disco con la delta y la canónica en CRLF). GREEN: `go test ./internal/cli -count=1 -run 'TestSDDArchiveIntegrate|TestArchiveIntegrate'`: `ok`.
- [x] **T4 · Lo que se crea desde un documento ODD toma su final de línea (`internal/livespec/plan.go`).** Una sonda con un documento ODD en CRLF mostró que la spec nueva (`RenderNewSpec`) y el documento tipado nuevo salían en LF, porque `scanLines` y `blockText` entregan las vallas en LF. `PlanIntegration` aplica `WithLineEnding(…, LineEnding(doc.text))` a lo que da `OutcomeCreated` (`RenderNewSpec` no se toca: no tiene defecto propio, recibe cuerpos en LF). Ruta: inline. RED: `TestPlanIntegrationCreatesFromAnODDDocumentWithItsLineEnding/documento_ODD_CRLF` falla (`spec.md` y `glosario.md` en LF); GREEN: `go test ./internal/livespec -count=1` y `go test ./internal/cli -run TestArchiveIntegrate`: `ok`.
- [x] **T5 · Spec viva y cierre.** Requisito nuevo en `spec-typed-documents` (`## Spec viva`; `prov:SPD:1` pasa a `RF-SPD-07`, ver `## Identificadores asignados`) con `axiom archive integrate --odd documentos-tipados-crlf` en el commit de cierre; RF-ARC-12 (`sdd-archive-lifecycle`) ya exigía el final de línea del documento para los requisitos y no cambia. Comprobaciones de entrega: `gofmt -l internal cmd`: vacío; `go vet ./internal/openspecdoc ./internal/livespec`: limpio; `go test ./internal/openspecdoc ./internal/livespec -count=1`: `ok`; `go test ./internal/cli -count=1 -run 'TestSDDArchiveIntegrate|TestArchiveIntegrate'`: `ok`; `go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow -count=1`: `ok`; `bash scripts/deadcode-ratchet.sh` (Git Bash): `no new unreachable functions`. Sin función de producción nueva sin llamante.
## Decisiones
- **Regla del final de línea** (`openspecdoc.LineEnding`): el del primer salto de línea del primer texto que lo tenga: `\r\n` si es CRLF, `\n` en otro caso (también sin saltos). Se prefirió a «contiene `\r\n`» (como `SetODDTrace`) y a la mayoría porque no cuenta nada, es determinista y un LF con un solo CRLF suelto en una valla de código no cambia de signo. En una canónica mezclada, la composición solo reescribe los bloques que edita y conserva byte a byte lo demás (RF-ARC-12); la uniformidad total la garantiza, por tanto, solo una canónica que ya era uniforme.
- **Un único punto de conversión**: `composeBlocks` (la delta se analiza en LF y `blockComposer.fit` convierte cada bloque insertado o sustituido) para `Compose` y `ComposeEntries`; `WithLineEnding` para lo que se crea (`RenderNewDocument`, `planDocument`, `PlanIntegration`). El cambio alcanza también a `Compose` de requisitos: RF-ARC-12 ya exigía que los bloques editados usen el final de línea del documento y el código no lo cumplía (RED de `TestComposeKeepsTheCanonicalLineEnding`: rename, REMOVED y superación mezclaban o rechazaban en CRLF).
- **Sospecha del `\r` en el título: descartada.** `openSpecEntryHeadingLine` captura el `\r` en el grupo, pero `parseBlockDocument` y `parseDeltaBlocks` aplican `strings.TrimSpace` al nombre; `TestEntryTitlesDoNotCarryTheCarriageReturn` pasa ya contra el código anterior. El defecto real de esa gramática era otro: `renameBlockHeading` y `annotateRequirementSuperseded` sustituían la línea completa, `\r` incluido, y dejaban `### Franja\n\r\n`. Con `\r?` en los encabezados el `\r` queda fuera del grupo y esas dos funciones lo conservan (`carriageReturnOf`).
- **`(Reason: …)` en CRLF**: `openSpecReasonNote` (`$` con `(?m)`) no casaba con una delta CRLF y rechazaba RENAMED y REMOVED («missing required "(Reason: ...)" note»); al analizar la delta en LF deja de importar.
- `ensureTrailingNewline` desaparece del paquete `openspecdoc` (sustituida por `ensureTrailingEOL`); `isoevidence` mantiene su propia copia.
## Spec viva

### Capacidad: spec-typed-documents

```openspec
## ADDED Requirements

### Requirement: Final de Línea de los Documentos Tipados (RF-SPD-07)

Un documento de spec tipado DEBE quedar, tras integrarlo (RF-SPD-04, RF-SPD-05), con un único final de línea: el de su canónica si ya existe y el de su delta si es nuevo (un documento ODD aporta el suyo a lo que crea). El final de línea de un texto es el de su primer salto de línea, CRLF si es `\r\n` y LF en otro caso; una canónica sin ningún salto toma el de la delta. Las entradas insertadas o sustituidas, la cabecera de un documento nuevo y el encabezado de una entrada renombrada DEBEN emitirse con ese final de línea, de modo que, partiendo de un documento uniforme, uno CRLF no tenga ningún `\n` sin `\r` y uno LF no tenga ningún `\r`. Lo que la delta no toca se conserva byte a byte (RF-SPD-03), aunque el documento mezcle finales de línea. Una delta CRLF DEBE componer igual que la misma delta en LF, sin recurrir a la reanudación.

#### Scenario: Una delta CRLF compone sobre una canónica CRLF

- **DADO** un `glosario.md` en CRLF con la entrada `### Recibo` y una delta CRLF con `## MODIFIED Entries` de `Recibo` y `## ADDED Entries` de `Remesa`
- **CUANDO** se integra el cambio
- **ENTONCES** el resultado es `composed`, no `resumed`
- **Y** el documento no contiene ningún `\n` sin `\r`

#### Scenario: Una delta LF sobre una canónica CRLF no mezcla finales de línea

- **DADO** un `modelo-datos.md` en CRLF y una delta en LF con una entrada ADDED
- **CUANDO** se integra el cambio
- **ENTONCES** la entrada entra con CRLF y el documento no contiene ningún `\n` sin `\r`

#### Scenario: Un documento nuevo toma el final de línea de su delta

- **DADO** un cambio con `specs/pagos/glosario.md` en CRLF y sin `openspec/specs/pagos/glosario.md`
- **CUANDO** se integra el cambio
- **ENTONCES** el documento creado está en CRLF de principio a fin, cabecera incluida

#### Scenario: Una canónica LF no gana ningún CR

- **DADO** un `glosario.md` en LF y una delta CRLF con una entrada ADDED
- **CUANDO** se integra el cambio
- **ENTONCES** el documento resultante no contiene ningún `\r`
```

## Criterios de aceptación
- Ningún `\n` sin `\r` en un documento tipado CRLF tras integrar; ningún `\r` en uno LF.
- El comportamiento LF existente no cambia (pruebas actuales en verde).
- La CI de la PR pasa los checks obligatorios.
## Candidatos a hallazgo
- **H-239.** `isoevidence.tolerated` (`internal/isoevidence/reqid.go`) compara byte a byte el ADDED de la delta con el bloque de la baseline (excepción del archivado interrumpido, RF-ISO-03). Desde T1 el compositor convierte el bloque insertado al final de línea de la canónica, así que una delta CRLF sobre una canónica LF (o al revés) ya no coincide con lo que compuso y el reintento de un archivado interrumpido se bloquea por identificador repetido. Deducido leyendo el código; no reproducido. Arreglarlo exige comparar tras convertir al final de línea de la baseline y enmendar la frase «no se normaliza nada más (… finales de línea …)» de RF-ISO-03 (un requisito de unas 280 líneas en `sdd-iso-evidence`). P3.
- **H-240.** Con `core.autocrlf=true`, `axiom archive integrate --odd` reescribe el documento ODD y las specs ya compuestas conservan su final de línea, pero las deltas de las vallas se leen siempre en LF (`scanLines`, `blockText`); cualquier lector que compare esas deltas con ficheros CRLF depende de que normalice (hoy `NormalizeBody` lo hace). Sin defecto observado; solo deja constancia de la asimetría.
## Verificación en F7
- No verificado aquí: el comportamiento con el flujo completo de la prueba KVP25 (repositorio con `core.autocrlf=true` de Git para Windows y `axiom sdd archive-integrate` real sobre `glosario.md` y `modelo-datos.md`). Sí reproducido: `TestSDDArchiveIntegrateTypedDocumentsWithGitAutoCRLF` usa `git config core.autocrlf true` y `git checkout` para dejar las deltas y el documento vivo en CRLF en disco; contra el código de `main` falla con el síntoma de F4.
## Progreso
- 2026-12-18: T1 a T4 hechas; T5 en curso; pendiente la CI de la PR.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:SPD:1
    definitive: RF-SPD-07
    capability: spec-typed-documents
    requirement: Final de Línea de los Documentos Tipados (RF-SPD-07)
```
