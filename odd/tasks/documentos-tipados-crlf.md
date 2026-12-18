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
- [ ] **T3 · Integración `archive integrate` en CRLF (`internal/cli`), spec viva y cierre.**
## Criterios de aceptación
- Ningún `\n` sin `\r` en un documento tipado CRLF tras integrar; ningún `\r` en uno LF.
- El comportamiento LF existente no cambia (pruebas actuales en verde).
- La CI de la PR pasa los checks obligatorios.
## Progreso
- 2026-12-18: RED de T1 observado (ver evidencia al cerrar T1).
