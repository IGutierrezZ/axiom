# textos-panel — Compuerta del panel en castellano y rutas coherentes de la spec viva (H-181, H-163, H-179)

Ronda 4 de correcciones (S43). Carril ODD, rama `fix/textos-panel`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`.

Tipo: bug

## Objetivo

- **H-181 y H-163.** Los botones, los efectos y la nota fija de la pregunta de compuerta, y los motivos «is missing or partial» del estado, salen en castellano, con el mismo mecanismo que H-151d (texto fijo en castellano en `internal/sddstatus`).
- **H-179.** En el visor de la spec viva, la ruta de `spec.md` tiene la misma forma que la de los documentos tipados: relativa a la carpeta maestra, de modo que en un multirepo empieza por el repositorio de specs.

## Problema

En F7.3 el formulario de la compuerta `integration` del detalle del incremento mostraba «Approve this gate» y «Reject this gate» con el resto de la interfaz en castellano. H-151d solo tradujo la cabecera, el motivo y el valor de la pregunta y el motivo de bloqueo. En la spec viva conviven `openspec/specs/balaruc/spec.md` y `Kvp.Spec/openspec/specs/dominio/glosario.md`: H-141 corrigió solo los tipados.

## Decisión del usuario (TRIAJE.md › «Ronda 4», 2026-12-12)

`corregir` P3 los tres (aceptado en bloque). Sin decisiones de producto pendientes.

## Exploración

- **H-151d.** No hay selector de idioma en `internal/sddstatus`: la narrativa se escribió directamente en castellano (`internal/sddstatus/governance_handoff.go:138-160`, `governanceBlockedReason` en `status.go:1575-1584`; prueba `gate_narrative_es_test.go`). Es el mecanismo que se repite.
- **H-181 y H-163, causa en `main`.** `gateQuestionChoices` (`internal/sddstatus/governance_handoff.go:162-213`) escribe en inglés las etiquetas y los efectos de las cinco salidas; `publicationKeepsApprovalNote` (`:89`), `publicationBranchLabel` (`:122-127`) y `publicationDestination` (`:131-136`) también. `artifactBlockedReasonsForRoleTasks` (`internal/sddstatus/status.go:1527-1567`) escribe «is missing or partial» y «has no markdown task checkboxes»; la variante por rol, `missingTasksReason` con `isAre` (`internal/sddstatus/role_tasks.go:108-114`, `:166-169`). El panel pinta `choice.label` y `choice.effect` tal cual (`internal/dashboard/assets/js/screens/detalle-puerta.js:143-144`, `:214`, `:276`).
- **Pruebas que fijan el inglés.** `internal/sddstatus/governance_publication_test.go:79`, `:85`; `status_test.go:254-261`, `:391`, `:416`, `:653`, `:786`, `:818`, `:843-846`, `:977`, `:986`; `role_tasks_test.go:114`, `:128`, `:164`. Ningún código analiza esos textos; ninguna spec, skill ni golden los cita (las salidas «Approve, publish and …» de las instrucciones del orquestador son otra cosa: el orquestador las traduce al idioma de la conversación).
- **Mismo patrón en otros sitios.** Otros motivos del estado en inglés fuera del alcance (véase `## Candidatos a hallazgo`).
- **H-179, causa en `main`.** `ParseSpecContent` guarda en `file_path` la ruta absoluta de `spec.md` (`internal/livingdoc/indexer.go:108-113`) y el visor la recorta a partir de `/openspec/` (`internal/dashboard/assets/js/screens/livingdoc.js:129-133`, `:202`), mientras que la ruta de un tipado es relativa a la carpeta maestra (`internal/livingdoc/typed.go:91`, `:133-146`; `documentsRootOf`, `internal/livingdoc/service.go:74-81`) y se pinta tal cual (`livingdoc.js:152`). El indexador ya conoce la carpeta maestra (`documentsRoot`, `indexer.go:28`) en el catálogo y en el detalle (`service.go:112`, `:144`).
- **Corrección elegida.** Campo aditivo `path` en `LivingSpecEntry`, relativo a la carpeta maestra con la misma función que los tipados (`relativeTo`); `file_path` no cambia. El visor muestra `path` y, sin él, el recorte de siempre. `internal/dashboard/service.go` no se toca.
- **La decisión sigue siendo válida** con lo encontrado.

## Alcance

- `internal/sddstatus` (`governance_handoff.go`, `status.go`, `role_tasks.go`) y sus pruebas. `status.go` no crece (1969 líneas, `.size-baseline.txt:44`).
- `internal/livingdoc` (`types.go`, `indexer.go`) y `internal/dashboard/assets/js` (`core/livingspec.js`, `screens/livingdoc.js`) con sus pruebas.
- Fuera: `internal/dashboard/service.go`, `edit_authority.go`.

## Tareas

TDD: RED y GREEN en la CI de la PR (§8.1: sin `go test` local); las pruebas de JS (`node --test`) sí corren en local. Ruta: inline (unidades de menos de unas 100 líneas, sin disparadores de delegación).

- [x] **T1 · H-181 y H-163.** Etiquetas, efectos, nota `publicationKeepsApprovalNote` y destinos de la pregunta de compuerta, y motivos de artefactos del estado (también los de los planes por rol), en castellano. Pruebas en `internal/sddstatus`. Evidencia: commit `b1cd131a6`; `TestGateQuestionChoicesAreInSpanish` y `TestArtifactBlockedReasonsAreInSpanish` (`gate_narrative_es_test.go`); actualizadas `governance_publication_test.go`, `status_test.go` y `role_tasks_test.go`; `isAre` pasa a `missingOrPartial`; la narrativa usa `publicationDestination` en lugar de repetir su texto; `status.go` sigue en 1969 líneas. Local: `gofmt -l` vacío y `go vet ./internal/sddstatus` limpio; RED y GREEN en la CI.
- [x] **T2 · H-179.** `path` de la entrada de la spec viva relativo a la carpeta maestra y visor que lo usa. Pruebas en `internal/livingdoc` y `internal/dashboard/jstest`. Evidencia: commit `277de6e37`; `LivingSpecEntry.Path` (`json:"path,omitempty"`) con `relativeTo(idx.documentsRoot, …)` en `ParseSpecContent`, `file_path` sin cambios; `specFilePath` en `core/livingspec.js` sustituye a `shortPath` de `screens/livingdoc.js`. Pruebas: `TestSpecPathIsRelativeToTheMasterFolderInAMultirepo`, `TestSpecPathIsRelativeToTheWorkspaceRootInAMonorepo` (`typed_paths_test.go`) y `specFilePath usa path y, sin ella, recorta file_path` (`livingspec.test.mjs`, verde en local con `node --test`). Local: `gofmt -l` vacío y `go vet ./internal/livingdoc` limpio; RED y GREEN de Go en la CI.
- [x] **T3 · Cierre.** `gofmt -l`, `go vet`, `deadcode-ratchet`, revisión de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`; `axiom archive integrate --odd textos-panel`. Evidencia: commit `docs(odd): cierra textos-panel`; `gofmt -l` vacío y `go vet` limpio en `sddstatus`, `livingdoc` y `dashboard`; `deadcode-ratchet`: «no new unreachable functions»; `status.go` sigue en 1969 líneas y ninguna función tocada llega a 150; sin `REQ-` en lo añadido; la integración informa «sin impacto en la spec» y no escribe nada.

## Criterios de aceptación

- La pregunta de compuerta de `axiom sdd status --json` no contiene etiquetas ni efectos en inglés en ninguna compuerta ni almacén; la nota fija está en castellano.
- Los motivos de artefacto ausente o incompleto, y de plan sin casillas, están en castellano, en singular y en plural.
- En un multirepo, la entrada de la spec viva lleva `path` que empieza por el repositorio de specs, en el catálogo y en el detalle, y el visor la muestra con la misma forma que los tipados.

## Verificación en F7.4

- La compuerta del panel sale entera en castellano.
- Las rutas de la spec viva son coherentes (`Kvp.Spec/openspec/specs/<dominio>/spec.md` junto a `Kvp.Spec/openspec/specs/<dominio>/glosario.md`).

## Candidatos a hallazgo

- **C1.** Siguen en inglés otros motivos de `axiom sdd status`: el del marcador de instancia de `sdd continue` (`internal/sddstatus/status.go:735-738`) y `blocked(edit_authority_missing)` (`editAuthorityBlockedReason`, `internal/sddstatus/edit_authority.go:396-406`, superficie de S48). Fuera del alcance de H-163, que nombraba solo los motivos de artefacto y la pregunta de compuerta.

## Progreso

- 2026-12-12: worktree creado, exploración hecha, documento creado.
- 2026-12-12: T1 hecha (textos de la pregunta y motivos en castellano).
- 2026-12-12: T2 hecha (ruta de `spec.md` relativa a la carpeta maestra en el visor).
- 2026-12-12: T3 hecha (comprobaciones de entrega e integración sin impacto).

## Siguiente paso

PR, `wait`, merge y `done`.

## Impacto en la spec

Sin impacto en la spec
Motivo: los textos de la pregunta y de los motivos no están fijados por ningún requisito, y RF-LDO-12 ya fija la forma de la ruta de los tipados; el visor de `spec.md` solo se alinea con ella mediante un campo aditivo.
