# Reporte de Archivado Formal: panel-documentos-tipados

## Resumen de Cierre
- Fecha de Archivado: 2026-12-10
- Estado de Verificación: Verify de la rol `fullstack` en estado limpio (`verify-report.md`, 0 CRITICAL, 0 WARNING, 2 SUGGESTION). Pruebas Go delegadas a CI sobre `a9c9196fe`, en verde según el orquestador (PR #495, merge `c67cd6998`).
- Destino en Archivo: `openspec/changes/archive/2026-12-10-panel-documentos-tipados/`
- Modo de almacenamiento: hybrid (ficheros en `openspec/` y espejo en Engram). El estado de `axiom sdd status` proyecta `artifactStore: engram`; el archivado se ejecutó con el modo declarado por el orquestador (hybrid), porque los artefactos viven en `openspec/changes/`.

## Tareas Diferidas
Ninguna. `tasks.md` contiene 28 casillas, todas marcadas (`[x]`) y ninguna marcada `[diferida: ...]`.

Nota: la observación Engram `sdd/panel-documentos-tipados/tasks` (#3184) menciona 29 tareas. El fichero persistido, que es la fuente de mayor rango, contiene 28. Se reporta el número del fichero.

## Especificaciones Históricas Superadas (ODD-4.2)
Ninguno. Incremento sin requisitos superados: `RF-LDO-10` y `RF-LDO-11` se modifican (MODIFIED), no se superan.

## Identificadores Asignados
| Capacidad | Requisito | Provisional | Definitivo | Estado |
|-----------|-----------|-------------|------------|--------|
| living-documentation | Activación de los documentos tipados en el panel | prov:LDO:1 | RF-LDO-12 | assigned |
| living-documentation | Capacidades que solo tienen documentos tipados | prov:LDO:2 | RF-LDO-13 | assigned |
| living-documentation | Avisos de documentos tipados informativos | prov:LDO:3 | RF-LDO-14 | assigned |
| living-documentation | Avance de la adopción de solo lectura | prov:LDO:4 | RF-LDO-15 | assigned |
| living-documentation | El avance de la adopción se calcula solo bajo demanda | prov:LDO:5 | RF-LDO-16 | assigned |
| living-documentation | Lo pendiente se presenta como progreso | prov:LDO:6 | RF-LDO-17 | assigned |

Los requisitos modificados `RF-LDO-10` (Endpoints REST para Especificaciones Vivas) y `RF-LDO-11` (Interfaz Web SPA con Explorador de Documentación Viva) conservan su identificador.

Los ficheros `proposal.md`, `design.md` y `verify-report.md` conservan los nombres provisionales `prov:LDO:n` como registro histórico, sin reescribir. La trazabilidad provisional→definitivo está en `ids.yaml`.

## Artefactos Consolidados
- `proposal.md`: presente
- `specs/living-documentation/spec.md`: presente (delta)
- `design.md`: presente
- `tasks.md`: presente, 28/28 completadas, 0 pendientes
- `verify-report.md`: presente (snapshot de verificación, rango intermedio)
- `exploration.md`, `kickoff.yaml`, `ids.yaml`: presentes

## Integración de la spec viva
- Comando: `axiom sdd archive-integrate --cwd "C:/repos/axiom-wt/panel-documentos-tipados-archive/axiom" --change panel-documentos-tipados --json` (exit 0). Capacidad `living-documentation`, resultado `composed`. Escritos: `openspec/specs/living-documentation/spec.md`, `specs/living-documentation/spec.md` del cambio, `tasks.md` del cambio, `ids.yaml`.
- Comprobación: `... --check --json` (exit 0), resultado `already_integrated`, `duplicates: []`, `nothingToIntegrate: true`.
- Residuo de provisionales en la spec viva: 0 ocurrencias de `prov:LDO`.

## Verificación de archivado (readback)
Comando: `diff -r "<snapshot pre-movimiento>" "openspec/changes/archive/2026-12-10-panel-documentos-tipados"`
Salida verbatim: vacía (sin diferencias), status 0. Movimiento con `git mv` del origen `openspec/changes/panel-documentos-tipados`; el origen ya no existe.

## Trazabilidad (observaciones Engram)
Espejos de los artefactos del cambio, localizados con `mem_search` (vista previa, no leídos completos con `mem_get_observation`). La fuente de verdad del archivado fue el fichero en `openspec/`:
- #3179 `sdd/panel-documentos-tipados/explore`
- #3180 `sdd/panel-documentos-tipados/proposal`
- #3182 `sdd/panel-documentos-tipados/spec`
- #3183 `sdd/panel-documentos-tipados/design`
- #3184 `sdd/panel-documentos-tipados/tasks`
- #3185 `sdd/panel-documentos-tipados/apply-progress` (snapshot intermedio; U1 a U4 hechas)
- #3186 `sdd/panel-documentos-tipados/verify-report` (snapshot intermedio, en el momento de verificación)

Estado final (por el orden de autoridad del archivado): las cinco unidades (3b78b4316, 757e4ef9b, 656aad442, 78c162f04, 02ba71de0) están hechas; el informe de verify es de `a9c9196fe`. Las dos sugerencias del verify siguen abiertas como observaciones, no como defectos: `relativeToWorkspace` en multirepo da una ruta relativa al repositorio de specs, y `GetSpecDetail` descarta los avisos de lectura por diseño (RF-LDO-03).

## Seguimiento en el tracker
No aplica: sin plugin de tracker activo ni `integrations.yaml` en el cambio.

## Marcas de pruebas
No aplica: monorepo-embedded sin `acceptanceTests`.

## Fuera de alcance anotado
H-119, H-121, H-123 y H-96. `axiom archive list` y `axiom archive show` heredan el catálogo sin cambio de código; `show` de una capacidad solo tipada imprime la cabecera y un cuerpo vacío.
