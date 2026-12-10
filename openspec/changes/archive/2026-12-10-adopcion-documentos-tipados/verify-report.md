# Informe de verificación: adopcion-documentos-tipados

Rol: `fullstack`. Alcance: diff `merge-base origin/main..HEAD` de la rama `inc/adopcion-documentos-tipados`. PR: https://github.com/IGutierrezZ/axiom/pull/492.

## Cumplimiento técnico

| Comprobación | Resultado |
|---|---|
| `go vet ./internal/adoption/... ./internal/cli/ ./internal/assets/` | sin diagnósticos |
| `gofmt -l internal` | sin ficheros |
| `bash scripts/deadcode-ratchet.sh` | «no new unreachable functions» |
| Pruebas | No se ejecutan en local (decisión del usuario, Cortex XDR). CI observada (`gh pr checks 492`): en verde Go Tests (app-assets-update), Go Tests (engine-sdd), Go Format, Deadcode Ratchet, Binary Smoke, Spec IDs, Govulncheck, Analyze (actions), OpenCode V2 SDK Contracts. **Pendientes al verificar:** Go Tests (cli), Go Tests (rest), Toolchain Meta Tests, Analyze (go, javascript-typescript). |

Las pruebas de `internal/adoption`, `adoptcheck`, `internal/cli` y `internal/assets` NO se han visto en verde por completo: `Go Tests (cli)` y `Go Tests (rest)` siguen pendientes.

## Cumplimiento de la delta

### RF-ADP-01 (tipo propuesto por unidad)
- Orden de decisión: `internal/adoption/kind.go:35-52` (título con ID ajeno, palabras clave del título, del fichero, ID en la sección, nada). Cumple los cinco pasos y la comparación por palabra completa sin tildes (`kind.go:67-100`).
- Campo aditivo `Kind` con `omitempty` (`inventory.go`); `scan.go` llama a `ProposeKinds` en `addSource`; texto `(tipo propuesto: …)` en `internal/cli/archive_adopt.go`.
- Pruebas: `kind_test.go:11` (orden, glosario con ID solo en cuerpo, título con ID manda, sin propuesta), `kind_test.go:41` (claves dentro de la lista cerrada), `kind_test.go:58` (inventario con `kind: glosario` y sin `kind:` en la unidad sin propuesta), `archive_adopt_test.go` (texto).
- Escenario «`check` no impone el tipo»: sin prueba directa. Se cumple por construcción (`adoptcheck` no lee `Unit.Kind`), pero no hay un test que lo fije.

### RF-ADP-02 (entradas tipadas)
- Formato admitido y guía: `check.go` (`loadEntryDelta`), guía `openspec-adoption.md` (paso 3b, 4) y pin de texto en `internal/assets/openspec_adoption_guide_test.go`.
- Escenario del término de glosario migrado: `check_entries_test.go:58` (pasa y cubre la unidad) y `claims_test.go`.

### RF-ADP-03 (check)
- Formato: tipo no activado, MODIFIED/REMOVED/RENAMED, encabezado desconocido, delta sin ADDED, cambio sin deltas: `check.go` `loadEntryDelta` / `loadDeltas`. Pruebas `check_entries_test.go:69,78`.
- Unicidad de títulos (repetido y ya integrado): `check_entries.go:19-62`; prueba `check_entries_test.go:97`.
- Procedencia y alcance de entradas: `check.go` `checkHolder`/`checkOrigin`; pruebas `check_entries_test.go:89,137`.
- Sin `pattern_undeclared`/`foreign_id_conflict` por unidades solo de entradas: `check_ids.go` (`covered[key] && !c.reqCovered[key]`); prueba `check_entries_test.go:111`.
- `unit_already_adopted` por entrada de otro cambio (con entrada y documento en el detalle): `claims.go`, `check_claims.go`; prueba `check_entries_test.go:128`.
- Sin deltas tipadas el comportamiento no cambia: los mensajes de requisito conservan su texto exacto (`originHolder.label` = «del requisito «X»», `check.go`, `check_ids.go`); `classifyTitle`, `checkIdentifiers`, `checkScenarios` y `checkOriginIDs` siguen recorriendo solo `c.added`. El mensaje «sin delta» es idéntico byte a byte sin `sdd.spec_documents` (prueba `check_entries_test.go:145`).

### RF-ADP-08 (status)
- `UnitAdoption.Document` aditivo y omitido en requisitos (`status.go`), texto «entrada «T» de glosario» (`archive_adopt_status.go`); prueba `status_test.go` y `archive_adopt_status_test.go`.

## Conformidad con el diseño
Decisiones 1-7 implementadas como se describen: `addedEntry`/`originHolder` (1), `loadDeltas` con tipos activados y fallos `format` (2), `checkEntryTitles` (3), `reqCovered` (4), `Claim.Document` sin mirar `sdd.spec_documents` y `sortedClaims` con `Document` en clave y orden (5), `ProposeKinds` en `addSource` con la interpretación de «lleva ID» en el título (6), skills, ayuda y docs (7). No hay ciclo de importación visible (`vet` correcto).

## Hallazgos

- CRITICAL: ninguno.
- WARNING (W1): la CI no ha terminado: `Go Tests (cli)`, `Go Tests (rest)` y `Toolchain Meta Tests` siguen pendientes. No se puede declarar el cambio verificado hasta verlos en verde.
- SUGGESTION (S1): falta una prueba que fije «`check` no impone el tipo propuesto» (unidad con `kind: glosario` migrada a un requisito pasa `adopt check`).
- SUGGESTION (S2): la CI puede pedir regenerar golden si algún texto de skill entra en ellos (el diseño dice que no); revisar si algún job falla por ello.

Fuera de alcance conocidos (no contados): H-121, H-123 (`archive-compose` no compone documentos tipados, anotado en el skill de archivo), H-127.

## Actualización tras la CI (2026-12-10)

- Primera ejecución: `Go Tests (rest)` falló solo en `TestRepositoryLegacyIDResidues` (`internal/idmigration/repository_test.go:213`): la delta copia escenarios con `REQ-40.1` y `REQ-41.1` como ejemplo del patrón por defecto, sin declarar en `internal/idmigration/residues.yaml`. Corregido en `e183f380d` (entrada `default-pattern-example`, que se retira al archivar, como en `adopcion-secciones`).
- Segunda ejecución sobre `e183f380d`: todos los jobs de pruebas en verde, `Go Tests (cli)`, `Go Tests (rest)`, `Toolchain Meta Tests` y `Unit Tests` incluidos; solo `Analyze (go)` (CodeQL, informativo) seguía pendiente. `mergeStateStatus: UNSTABLE`; PR #492 fusionada en `ca4d29888`.
- W1 queda resuelto. S1 y S2 siguen como sugerencias: ningún golden falló.

**Estado:** limpio
