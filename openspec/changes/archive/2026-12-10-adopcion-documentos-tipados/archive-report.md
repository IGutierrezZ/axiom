# Reporte de Archivado Formal: adopcion-documentos-tipados

## Resumen de Cierre
- Fecha de Archivado: 2026-12-10
- Estado de Verificación: verify `fullstack` limpio tras la actualización de CI (0 CRITICAL; W1 resuelto; 2 SUGGESTION). El snapshot inicial era «no limpio» solo porque la CI no había terminado.
- Destino en Archivo: `openspec/changes/archive/2026-12-10-adopcion-documentos-tipados/`
- Pull request del cambio: #492, fusionada con merge commit `ca4d29888`. CI del head `e183f380d`: todas las pruebas en verde (`Unit Tests` obligatorio incluido); `Analyze (go)` (CodeQL, informativo) pendiente al fusionar (`mergeStateStatus: UNSTABLE`).

## Estado final
- Las 5 fases y las 20 tareas de `tasks.md` están marcadas `[x]`; 0 pendientes.
- Las pruebas no se ejecutaron en local (regla de la persona del 2026-12-10: Cortex XDR). Se escribieron junto a la producción, así que la CI solo observó GREEN: el RED previo a la implementación no se observó.
- Corrección de CI posterior al verify: `e183f380d` (residuo de IDs de ejemplo en la delta).
- Residuo retirado en el commit del archivo: la entrada de `internal/idmigration/residues.yaml` para `openspec/changes/adopcion-documentos-tipados/specs/openspec-adoption/spec.md` (tokens REQ-40.1, REQ-41.1), que decía «Se retira al archivar el cambio».

## Tareas Diferidas
Ninguna.

## Especificaciones Históricas Superadas (ODD-4.2)
Ninguna con `--supersede`: el cambio no contiene `REMOVED`. Los requisitos RF-ADP-01, RF-ADP-02, RF-ADP-03 y RF-ADP-08 de `openspec-adoption` se reemplazan con `MODIFIED`.

## Identificadores Asignados
Ninguno. Sin identificadores provisionales (`assignments[]` vacío; no se generó `ids.yaml`).

## Integración de la Spec Viva
Invocación: `axiom sdd archive-integrate --cwd <worktree de archivo> --change adopcion-documentos-tipados --json` (exit 0, sin `--check`).
- `openspec/specs/openspec-adoption/spec.md`: `composed`. Título y tabla «Requerimientos de un vistazo» sin cambios (no hay requisitos nuevos).
- `written[]`: solo ese fichero. `duplicates[]`: vacío. Sin `documents[]`: el cambio no trae documentos tipados propios.

## Artefactos Consolidados
- `proposal.md`, `design.md`, `kickoff.yaml`, `tasks.md`, `verify-report.md`
- `specs/openspec-adoption/spec.md`

## Trazabilidad Engram (observaciones espejo)
Diseño y decisiones en `sdd/adopcion-documentos-tipados/design`; avance de apply en `sdd/adopcion-documentos-tipados/apply-progress` (proyecto `axiom`).

## Marcas de pruebas
No aplica (monorepo-embedded, sin `acceptanceTests`).

## Seguimiento en el tracker
No aplica (kickoff `continuous` sin tracker activo; sin `integrations.yaml`).

## Verificación mecánica
- Garantía de archivo: `archive-check` exit 0 («no es ISO: el archivado no tiene comprobaciones adicionales»).
- Movimiento con `git mv` de `openspec/changes/adopcion-documentos-tipados/` a esta carpeta.

## Hallazgos conocidos rozados (sin corregir)
- H-123: `archive-compose` no compone documentos tipados; documentado en `sdd-archive`, la guía de adopción y el manual.
- H-127: `ReadClaims` sigue sin reclamar secciones con un `Origen:` sin ancla, también en las entradas tipadas.
- H-121: no tocado.
