# Tareas: documentos de spec tipados (H-95, modelo y composición; H-76)

## Previsión de entrega

| Campo | Valor |
|-------|-------|
| Tamaño estimado | L |
| Líneas modificadas estimadas | 1.300-1.800 (altas + bajas, sin ficheros generados; cerca de la mitad son pruebas) |

### Unidades de trabajo

Una PR (`single-pr`), un commit por tarea, en este orden. Pruebas localizadas (`go test <paquete> -run`), nunca la batería completa. Sin binarios sueltos.

| Unidad | Objetivo | Commit | Comando de prueba focalizada |
|--------|----------|--------|------------------------------|
| 1.1 | Clave `sdd.spec_documents` | `feat(workspace): clave sdd.spec_documents con la lista cerrada de tipos` | `go test ./internal/workspace ./internal/settings` |
| 2.1 | Gramática de bloque y `ComposeEntries` | `feat(openspecdoc): componer documentos tipados por título` | `go test ./internal/openspecdoc` |
| 3.1 | Planificación tipada e integración SDD | `feat(livespec): integrar documentos tipados en el archivo SDD` | `go test ./internal/livespec` y `go test ./internal/cli -run 'TestSDDArchiveIntegrate'` |
| 3.2 | Integración ODD | `feat(livespec): integrar documentos tipados desde el documento ODD` | `go test ./internal/livespec` y `go test ./internal/cli -run 'TestArchiveIntegrate'` |
| 4.1 | H-76: el legado frente a un ADDED definitivo | `fix(livespec): un ADDED definitivo que coincide con el legado sin Origen es colisión` | `go test ./internal/livespec` y `go test ./internal/cli -run 'Legacy'` |

Barandillas: trinquete de código muerto (toda función nueva con llamante de producción), `TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign` en `internal/cli`, pruebas y documentación en el mismo commit que el comportamiento.

## Fase 1: Configuración

- [x] 1.1 `sdd.spec_documents` (prov:SPD:1, D2). RED: pruebas en `internal/workspace/sdd_spec_documents_test.go` (lista válida, tipo desconocido, repetido, vacía, no lista). GREEN: `SpecDocumentTypes()`, `SDDConfig.SpecDocuments`, `sddSpecDocuments`, clave en `sddKeys` y en el mensaje del bloque; entrada del catálogo de ajustes; `axiom.example.yaml` y `docs/usage.md`.

## Fase 2: Composición

- [x] 2.1 Gramática de bloque (prov:SPD:3, D1). RED: `internal/openspecdoc/compose_entries_test.go` (las cuatro operaciones, rechazos, canónica sin entradas, vallas, separador, provisional) y `RenderNewDocument`. GREEN: `blockGrammar`, `ComposeEntries`, `ParseEntryDelta`, `ParseEntries`, `RenderNewDocument`; `Compose` sin cambios observables (las pruebas existentes en verde; solo `compose_corpus_test.go` cambia el nombre de la función interna que llama).

## Fase 3: Integración

- [x] 3.1 SDD (prov:SPD:2, prov:SPD:4, D3, D4, D6). RED: `internal/livespec/typed_test.go` (crear, componer, ya integrado, reanudar, `document_missing`, `entry_diverged`, `spec_document_disabled`, sin la clave no se lee, capacidad sin `spec.md`, registro que ignora entradas) y una prueba de la orden con `--json`. GREEN: `typed.go`, `PlanChange`, `ChangeReport.Documents`, `projectError`, `renderChangeReport`; documentación en `docs/manual-de-inicio.md` (sección «La Spec Viva es OpenSpec»).
- [x] 3.2 ODD (prov:SPD:5, D5). RED: pruebas de `ParseFeatureDoc` (valla tipada, duplicada, ilegible, casilla, capacidad solo tipada) y de `PlanIntegration` (crear, ya integrado, tipo no activado) y de la orden. GREEN: `FeatureDoc.Documents`, `parseCapabilities`, `PlanIntegration`, `Apply`, `NothingToIntegrate`, `Report.Documents`, texto de la orden y su ayuda; documentación.

## Fase 4: H-76

- [x] 4.1 Legado frente a un ADDED definitivo (D7, delta de RF-RID-18): sin `Origen:` es `id_collision`; con `Origen:` es adopción.
