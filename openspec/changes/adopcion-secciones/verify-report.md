# Informe de verificación: adopcion-secciones (rol `fullstack`)

Fecha: 2026-12-10. Head verificado: `0134bf430`. Alcance: commits propios `efbc3f6c9..HEAD` (12, primer padre, sin fusiones). Cambio de 59 ficheros respecto de `origin/main` (+4660/-182).

## Método y límites

- Regla del usuario (EDR Cortex XDR): no se ejecutó `go test`, `go build`, `go run` ni `go install`. La evidencia de pruebas es la CI de la PR #488 (run `48563946886`, head `0134bf430`).
- Los jobs de CI ejecutan `go test` sin `-v`: los logs solo dan la línea `ok  <paquete>`, no `--- PASS` por prueba. Cada escenario se vincula a su prueba (existe en el árbol, comprobado por nombre) y al paquete que pasó en CI. Es evidencia a nivel de paquete.
- Ejecutado localmente: `gofmt -l`, `go vet`, `axiom sdd archive-integrate --check`, `git`, `gh`.

## Cumplimiento técnico

| Comprobación | Resultado | Evidencia |
|---|---|---|
| Build | OK (vía CI) | `Unit Tests` (obligatorio) success, job 149214588510; `Binary Smoke` success |
| Pruebas | OK (vía CI) | `ok internal/adoption` 1.359s y `ok internal/adoption/adoptcheck` 0.376s (job 149213580251, Go Tests rest); `ok internal/cli` 54.875s (job 149213580419); `ok cmd/axiom` 7.801s, `ok internal/idmigration`, `ok internal/settings`, `ok internal/sizeratchet` (job 149213580251); `ok internal/assets` (job 149213580271); engine-sdd success (149213580062) |
| gofmt | OK | `gofmt -l internal/adoption internal/cli cmd/axiom internal/settings` sin salida; job `Go Format` success |
| vet | OK | `go vet ./internal/adoption/... ./internal/cli/ ./cmd/axiom/ ./internal/settings/` sin salida, código 0 |
| Deadcode | OK | `Deadcode Ratchet` success (149213580184) |
| Trinquete de tamaño | OK | `TestProductionSizesDoNotGrow` existe; `ok internal/sizeratchet` en CI; `.size-baseline.txt` sin cambios por diseño (tarea 5.4) |
| Spec IDs | OK | `Spec IDs` success; `archive-integrate --check` compone las dos capacidades y asigna `prov:ADP:1 → RF-ADP-08` |
| Superficie prohibida | OK | `git diff --name-only origin/main` no toca `internal/workspace/sdd.go`, `internal/livespec/**`, `internal/openspecdoc/**` ni `internal/hub/**` |
| Historial de CI | Aviso | El run previo `48562857547` falló en `TestArchiveAdoptHelpDescribesTheDeclaredPattern` y `TestRepositoryLegacyIDResidues`; corregidos en `bf0806d78` y `c7e140b48`; ahora pasan (paquetes `internal/cli` e `internal/idmigration` en `ok`) |
| CodeQL | Informativo | Falla, no obligatorio; los `Analyze` pasan |
| Windows/Darwin Runtime, Organic E2E | Omitidos | `skipped` en el run; no aplican |

## Tareas

Fases 1 a 9: todas `[x]` (unidades 1-9, un commit cada una más dos correcciones de CI y fusiones). Fase 10: `10.1` y `10.2` siguen sin marcar en `tasks.md`; sus comprobaciones se han observado en esta verificación (gofmt vacío, vet limpio, `archive-integrate --check` correcto, superficie prohibida intacta). Es contabilidad pendiente, no trabajo de implementación. No hay tareas diferidas. No se reescribió ningún checkbox.

## Requisitos y escenarios

Pruebas citadas por nombre (existen en el árbol); paquete en CI entre paréntesis: A = `internal/adoption` ok, C = `internal/adoption/adoptcheck` ok, L = `internal/cli` ok, M = `cmd/axiom` ok.

### RF-ADP-01 (scan, propuesta de patrón)
- Inventario sin escribir, determinista, `--change` solo escribe el inventario, `wrong_branch`, sin orígenes, candidatos `technical_context`: comportamiento previo conservado; cubierto por las pruebas de `scan` existentes (A, L), incluida la actualización de `scan_test.go`.
- `RF-<NNN>` para 1..120, `RF-<m>` en anchos mixtos, lista por prefijos, orden frecuencia/alfabético, conflicto de un esquema, sin identificadores sin `proposed_id_pattern`, lector anterior usa `template`: `TestProposePattern*` (10 pruebas, incluidas `TestProposePatternTemplatesCuandoUnOrigenMezclaSeries`, `TestProposePatternOrdenPorFrecuenciaYAlfabetico`, `TestProposePatternUnSoloEsquemaDaUnaPlantilla`) y `TestUnitConflictsConVariasPlantillas` (A); `TestArchiveAdoptIDs*` y `TestArchiveAdoptScan*` para texto `plantillas:`, JSON `templates` y `template` (L).
- `scan` nunca escribe `axiom.yaml`: la orden no ofrece opción de escritura; cubierto por las pruebas de `scan --change` (L).

### RF-ADP-03 (check)
- Alcance por sección, vigencia y `Origen:` de otra sección: `TestCheck_AlcanceDeSeccionSoloExigeEsaSeccion`, `TestCheck_EditarOtraSeccionNoDesactualizaElInventario`, `TestCheck_EditarLaSeccionDelAlcanceLaDesactualiza`, `TestCheck_OrigenDeOtraSeccionDelMismoDocumentoSeRechaza`, `TestCheck_ContinuacionRepiteLasAnclas` (C).
- `unit_already_adopted` (archivado, activo, descartado, spec viva, inventario ajeno no reclama, disjuntos, excluye a sí mismo): `TestCheck_UnidadYaAdoptadaPorOtroCambio`, `TestCheck_AlcancesDisjuntosPasan`, `TestCheck_InventarioAjenoNoReclama`, `TestCheck_SeExcluyeASiMismo` (C) y `TestReadClaims_*` (7 pruebas, A).
- `pattern_undeclared` (patrón único, lista, declarado que no cubre, inventario anterior, origen sin identificadores): `TestCheck_PatternUndeclared_*` (9 pruebas, incluidas `ConflictoDeEsquema` y `DeclaradoAnadeLasQueFaltan`) (C).
- Resto de escenarios (formato, unicidad por clave, coincidencia de ID original, escenarios, `Origen:`, cobertura, `check` no escribe): comportamiento previo con pruebas existentes (C, L).

### RF-ADP-04 (series de identificadores)
- Conservar identificadores del cliente, continuar la serie, `REQ-40.n` por defecto, `<m>`: pruebas previas de `archive-integrate` y `adoptcheck` (C, L).
- Mezcla de series como lista y rechazo de lo que el patrón no cubre: `TestProposePatternTemplatesCuandoUnOrigenMezclaSeries` (A), `TestCheck_PatternUndeclared_DeclaradoAnadeLasQueFaltan` y `TestArchiveAdoptIDs*` (C, L).

### RF-ADP-07 (adopción por áreas, `--source`, anclas)
- Documento grande, exclusiones por defecto, tope de 2000, `check` con alcance, `Origen:` fuera del inventario: pruebas de `scan` y `check` existentes ampliadas (A, C, L).
- Anclas (sección y subsecciones, nivel igual o superior, varias anclas, documento entero absorbe, anidadas, inexistente lista válidas, binario o carpeta): `TestSectionUnits_*` (3), `TestScan_SourceConAnclaAcotaLaSeccionYSusSubsecciones`, `TestScan_SourceConAnclaInexistente`, `TestScan_SourceConAnclaEnBinarioOCarpeta`, `TestScan_SourceConAnclaVacia`, `TestScan_DocumentoEnteroAbsorbeSusAnclas`, `TestScan_DosAnclasAnidadas` (A); `TestArchiveAdoptScanSourceAnchorWritesScopedInventory` y `...MissingWritesNothing` (L).
- Vigencia por sección: `TestSectionDigest_*` (3), `TestScan_SinAnclaElSHA256EsElDelFichero` (A); `TestCheck_EditarOtraSeccion...` y `TestCheck_EditarLaSeccion...` (C).

### RF-ADP-08 / `prov:ADP:1` (`adopt status`)
- Cuenta adoptadas/descartadas/pendientes, spec viva, activo pendiente, ancla desaparecida como aviso, documento ausente, fuera del workspace: `TestAdoptionStatus_*` (8 pruebas) (A).
- Texto, JSON `axiom.openspec-adoption-status/v1` determinista, solo lectura, código 0 con pendientes, rechazo de `--change`: `TestArchiveAdoptStatus*` (6 pruebas) (L); ayuda `Uso: axiom archive adopt <scan|check|status>` en `TestArchiveHelp` (M).
- Sin documentos del legado: cubierto por `TestAdoptionStatus_*` y `TestArchiveAdoptStatusText` (A, L).
- Numeración: el cambio asigna `RF-ADP-08` (`archive-integrate --check`); título y tabla de la spec viva actualizados a mano (commit `3e25b05f6`).

### RF-RID-18 (legado `sdd.legacy_sources`)
- Lectura sin tope de 2000, sin filtro de nombre, `technical_context` excluido, binarios y ficheros grandes con aviso, error nombra la clave y no `--source`: `TestLegacyIDsSinTopeDeCandidatos`, `TestLegacyIDsExcluyeTechnicalContext`, `TestLegacyIDsLeeTextosSinNombreDeRequisitos`, `TestLegacyIDsErrorNombraLaClave`, `TestLegacyIDsAvisaDeBinariosYFicherosGrandes`, `TestLegacyWalkYScanCompartenExclusiones` (A); `TestArchiveIntegrate*`, `TestSDDArchiveIntegrate*`, `TestLegacyRequirementIDs*` (L).
- Saltar números, prefijo propio `HU-`, ruta inexistente niega la integración, no son repetidos, sin la clave sin cambios: pruebas de integración del legado existentes y ampliadas (L).
- Avisos de `validate` y `doctor`: `TestAuditLegacy_*` (2) (A); `TestLegacySourceWarnings_*` (2) y `TestCheckWorkspaceConfigWarnsLegacySources` (L); `TestWorkspaceValidateWarnsLegacySources` (M, `ok cmd/axiom` en Linux; en Windows local se omite sin `AXIOM_TEST_BUILD_BINARIES`).
- Avisos de `archive-integrate` sin alterar JSON: `TestArchiveIntegrateWarnsLegacyBinariesOnStdout`, `TestArchiveIntegrateJSONWarnsLegacyBinariesOnStderr`, `TestSDDArchiveIntegrateWarnsLegacyBinaries` (L).
- Residuos de identificadores `REQ-40.x` de la propia delta declarados: `TestRepositoryLegacyIDResidues` (`ok internal/idmigration`, tras `c7e140b48`).

## Diseño

La implementación sigue las decisiones de `design.md` comprobadas por estructura: `section.go` (`SectionUnits`, `SectionDigest`, `ScopeAnchors`), `claims.go`, `check_claims.go`, `walkLegacy` y `LegacyIDs` en `legacy.go`, `status.go`, `Templates` en `pattern.go`, `validateDeclarations` en `cmd/axiom/workspace_validate_legacy.go` sin añadir líneas a `main.go`. Sin código muerto detectado (Deadcode Ratchet verde).

## Hallazgos

- CRITICAL: ninguno.
- WARNING: ninguno.
- SUGGESTION (3):
  1. Marcar `10.1` y `10.2` en `tasks.md` (comprobaciones observadas aquí) para que el registro quede coherente al archivar.
  2. La CI no usa `-v`: no hay línea `--- PASS` por prueba, solo `ok` por paquete; la trazabilidad escenario-prueba es por nombre y paquete.
  3. `CodeQL` en fallo, informativo y no obligatorio; conviene revisarlo aparte.

Nota: no se evaluó la advertencia de contexto (`technicalContext.maintained`) por falta de `context-impact.md` en la carpeta del cambio; no aplica.

**Estado:** limpio
