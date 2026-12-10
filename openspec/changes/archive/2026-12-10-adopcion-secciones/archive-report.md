# Reporte de Archivado Formal: adopcion-secciones

## Resumen de Cierre
- Fecha de Archivado: 2026-12-10
- Estado de Verificación: verify `fullstack` limpio en su snapshot (0 CRITICAL, 0 WARNING, 3 SUGGESTION; observación Engram #3169, escrita antes de las correcciones de CI). Las correcciones posteriores se registran en la sección «Estado final».
- Destino en Archivo: `openspec/changes/archive/2026-12-10-adopcion-secciones/`
- Pull request del cambio: #488, fusionada con merge commit `8b558b6af`. CI del head `d7287d8a4`: `Unit Tests` (obligatorio) en success; `CodeQL` (informativo) en fallo.

## Estado final
Fuente de mayor rango: la orden de lanzamiento del orquestador (prevalece sobre `apply-progress` y `verify-report`).
- Las 10 fases y las 47 tareas de `tasks.md` están marcadas `[x]`; 0 pendientes.
- Correcciones de CI tras el primer pase, posteriores al verify: `bf0806d78` (prueba de la ayuda de `adopt`) y `c7e140b48` (residuo de IDs en `c7e140b48`).
- Las pruebas de las unidades 8 y 9 no se ejecutaron en local (regla de la persona: Cortex XDR). Su evidencia es la CI de la PR #488.
- Residuo retirado en el mismo commit del archivo: la entrada de `internal/idmigration/residues.yaml` para `openspec/changes/adopcion-secciones/specs/openspec-adoption/spec.md` (tokens REQ-40.1, REQ-40.2, REQ-41.1), que decía «Se retira al archivar el cambio».

## Tareas Diferidas
Ninguna.

## Especificaciones Históricas Superadas (ODD-4.2)
Ninguno con `--supersede`: el cambio no contiene `REMOVED` ni requisitos superados. Los requisitos existentes se reemplazan con `MODIFIED` (RF-ADP-01, RF-ADP-03, RF-ADP-04, RF-ADP-07 de `openspec-adoption`, y RF-RID-18 de `requirement-identifiers`); el requisito nuevo es ADDED.

## Identificadores Asignados
| Capacidad | Requisito | Provisional | Definitivo | Estado |
|-----------|-----------|-------------|------------|--------|
| openspec-adoption | `axiom archive adopt status` Informa el Avance de la Adopción por Documento | prov:ADP:1 | RF-ADP-08 | assigned |

Las líneas `Cubre:` de `tasks.md` (fases 7 y 9 y cierre) se reescribieron con el verbo nativo: `prov:ADP:1` pasa a `RF-ADP-08`. Traza en `ids.yaml`.

## Integración de la Spec Viva
Invocación: `axiom sdd archive-integrate --cwd <worktree de archivo> --change adopcion-secciones --json` (exit 0, sin `--check`).
- `openspec/specs/openspec-adoption/spec.md`: `composed`. Título y tabla «Requerimientos de un vistazo» conservados, con RF-ADP-07 y RF-ADP-08 editados a mano en la tarea 9.1.
- `openspec/specs/requirement-identifiers/spec.md`: `composed` (RF-RID-18 MODIFIED).
- `duplicates[]`: vacío.

## Artefactos Consolidados
- `proposal.md`, `design.md`, `exploration.md`, `kickoff.yaml`, `tasks.md`, `verify-report.md`
- `specs/openspec-adoption/spec.md`, `specs/requirement-identifiers/spec.md`
- `ids.yaml` (traza de identificadores, generada por el verbo de integración)

## Trazabilidad Engram (observaciones espejo)
Los artefactos se leyeron desde `openspec/changes/adopcion-secciones/`. Los IDs son los espejos del proyecto `axiom`: proposal #3158, spec #3159, design #3160, tasks #3161, explore #3157, apply-progress #3164 (snapshot intermedio), verify-report #3169 (snapshot intermedio).

## Marcas de pruebas
No aplica (monorepo-embedded, sin `acceptanceTests`).

## Seguimiento en el tracker
No aplica (kickoff `continuous` sin tracker activo; sin `integrations.yaml`).

## Verificación mecánica
- Garantía de archivo: `archive-check` exit 0, sin hallazgos.
- Readback: `diff -r` entre la copia previa al movimiento y `openspec/changes/archive/2026-12-10-adopcion-secciones/` sin diferencias.
- No se ejecutó ningún comando `go`. No se hizo push.
