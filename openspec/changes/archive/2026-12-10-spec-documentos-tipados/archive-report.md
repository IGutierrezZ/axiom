# Reporte de Archivado Formal: spec-documentos-tipados

## Resumen de Cierre
- Fecha de Archivado: 2026-12-10
- Estado de Verificación: Limpio (`verify-report.md`, rol `fullstack`, estado en el momento de la verificación). El verify se ejecutó en línea porque el hook de despacho rechazó el subagente `sdd-verify` por falta del pre-flight confirmado en la sesión.
- Destino en Archivo: `openspec/changes/archive/2026-12-10-spec-documentos-tipados/`
- Modo de almacenamiento: `openspec` (artefactos en ficheros).
- Cambio de origen: H-95 y H-76 de la ronda 2 de correcciones, con `kickoff.yaml` sellado (`continuous`, rol único `fullstack`).
- Commit de código del cambio: fusionado en `main` (merge `b9514124a`, PR #483). Puerta `integration` registrada con evidencia `pr_merged` y ese commit.

## Especificaciones Históricas Superadas (ODD-4.2)
| Dominio | Requisito Previo | Estado | Razón de la Poda / Superación | Nueva Referencia |
|---------|------------------|--------|-------------------------------|------------------|
| — | Ninguno. | — | La delta no contiene secciones `REMOVED` y no se usó `--supersede` ni `--superseded-requirements`. | — |

Requisitos modificados (sección `MODIFIED`, sustituyen la versión vigente por la de la delta; no son deprecaciones):
| Dominio | Requisito | Estado | Referencia |
|---------|-----------|--------|------------|
| requirement-identifiers | RF-RID-18 (Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar) | MODIFIED | `openspec/specs/requirement-identifiers/spec.md` |

## Identificadores Asignados
Fuente: `assignments[]` del JSON de `axiom sdd archive-integrate` (exit 0, `written[]` con 4 entradas). Los identificadores se asignaron con la herramienta, no a mano.

| Capacidad | Requisito | Provisional | Definitivo | Estado |
|-----------|-----------|-------------|------------|--------|
| spec-typed-documents | Clave `sdd.spec_documents` con la Lista Cerrada de Seis Tipos | prov:SPD:1 | RF-SPD-01 | assigned |
| spec-typed-documents | Documento de Spec Tipado con Entradas `### <Título>` | prov:SPD:2 | RF-SPD-02 | assigned |
| spec-typed-documents | Deltas `## ADDED\|MODIFIED\|REMOVED\|RENAMED Entries` Compuestas por Título | prov:SPD:3 | RF-SPD-03 | assigned |
| spec-typed-documents | Integración de los Documentos Tipados en el Archivo SDD | prov:SPD:4 | RF-SPD-04 | assigned |
| spec-typed-documents | Integración de los Documentos Tipados desde el Documento ODD | prov:SPD:5 | RF-SPD-05 | assigned |

## Integración de la Spec Viva
- `openspec/specs/spec-typed-documents/spec.md`: `created`.
- `openspec/specs/requirement-identifiers/spec.md`: `composed` (RF-RID-18).
- Duplicados: ninguno.
- Las menciones `prov:SPD:<n>` de `tasks.md` y `verify-report.md` no son líneas `Cubre:` ni filas de matriz: se conservan tal cual como texto histórico; la traza está en `ids.yaml`.

## Tareas
Completadas: 1.1, 2.1, 3.1, 3.2 y 4.1 (`tasks.md`). Abiertas: ninguna. Diferidas: ninguna.

## Traslado
`git mv` de `openspec/changes/spec-documentos-tipados` al destino; `diff -r` entre la instantánea previa y el destino: sin salida (estado 0). Este informe es aditivo y no forma parte de la comparación.

## Pendiente fuera del cambio
- Verificación en F7.2: archivar e integrar en la spec viva de un proyecto real un cambio con entradas de glosario y de modelo de datos.
- Candidatos a hallazgo (fuera de alcance): `axiom sdd status` solo cuenta `spec.md` como delta (`internal/sddstatus/status.go:1470`); el resumen de la compuerta `spec` no incluye las deltas tipadas (`internal/cli/sdd_gate_digest.go:119`); `archive-compose` no compone documentos tipados.
