# Tareas: adopción del legado a documentos de spec tipados (H-95, adopción)

## Previsión de entrega

| Campo | Valor |
|-------|-------|
| Tamaño estimado | M |
| Líneas modificadas estimadas | 900-1.300 (adiciones + eliminaciones, sin ficheros generados; las pruebas son más de la mitad) |

### Unidades de trabajo

Una unidad = un commit de la PR única, con sus pruebas y su documentación junto al comportamiento.

**Sin `go test`, `go build` ni `go run` en local (decisión del usuario del 2026-12-10: Cortex XDR bloquea los binarios de prueba de Go).** RED y GREEN se observan en la CI de la PR. En local solo valen `go vet` de los paquetes tocados, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. La columna «Prueba en CI» nombra lo que la CI debe ver en verde.

| Unidad | Objetivo | Commit | Prueba en CI | Límite de reversión |
|--------|----------|--------|--------------|---------------------|
| 1 | `kind` propuesto por unidad en `adopt scan` | `feat(adoption): proponer un tipo de destino por unidad en adopt scan` | `go test ./internal/adoption -run 'TestProposeKinds\|TestScan_' ` y `go test ./internal/cli -run 'TestArchiveAdoptScan'` | `kind.go`, `Unit.Kind`, `addSource` y el texto de `scan`; campo aditivo |
| 2 | Reclamaciones de entradas tipadas (`ReadClaims`, `adopt status`) | `feat(adoption): contar los Origen de las entradas tipadas como reclamaciones` | `go test ./internal/adoption -run 'TestReadClaims\|TestAdoptionStatus'` y `go test ./internal/cli -run 'TestArchiveAdoptStatus'` | `claims.go`, `status.go`, `archive_adopt_status.go`, `describeClaim` |
| 3 | `adopt check` con deltas `## ADDED Entries` | `feat(adoptcheck): admitir entradas de documentos tipados como destino de adopción` | `go test ./internal/adoption/adoptcheck -run 'TestCheck'` y `go test ./internal/cli -run 'TestArchiveAdoptCheck'` | `check.go`, `check_ids.go`, `check_entries.go`; sin deltas tipadas el informe no cambia |
| 4 | Skills y documentación | `docs(skills): adoptar a documentos tipados en sdd-spec y sdd-archive` | `go test ./internal/assets ./internal/components/... -run 'Adoption\|Skill\|Golden'` | Solo texto |

Superficie prohibida: `internal/openspecdoc/**`, `internal/livespec/**`, `internal/workspace/**` (solo se consumen), `internal/livingdoc/**`, `internal/dashboard/**`, `internal/hub/**` y cualquier fichero de `C:\repos\kvp25-migracion`.

## Fase 1: `kind` por unidad (unidad 1)

- [x] 1.1 RED: crear `internal/adoption/kind_test.go` con `TestProposeKinds_OrdenDeDecision` (tabla: título con `RF-010` en `glosario.md` → `requisito`; `Cita` con `RF-001` en el cuerpo en `00_Glosario.md` → `glosario`; `Modelo de datos` en `requisitos.md` → `modelo-datos`; `Interfaces externas` → `integraciones`; `Interfaces de usuario` → `interfaz`; `Introducción` sin IDs en `requisitos.md` → vacío; `Alta` con `RF-002` en el cuerpo en `requisitos.md` → `requisito`; `Autenticación` → `seguridad`; `Flujos de negocio` → `flujos`), `TestProposeKinds_ClavesDeLaListaCerrada` (cada tipo de la tabla está en `workspace.SpecDocumentTypes()`) y `TestScan_PropuestaDeKindEnElInventario` (árbol sintético con `docs/00_Glosario.md` y `docs/requisitos.md`: `kind` en las unidades y sin la clave `kind:` en el YAML de la unidad sin propuesta).
- [x] 1.2 GREEN: `Unit.Kind` en `internal/adoption/inventory.go`; `internal/adoption/kind.go` con `ProposeKinds(units []Unit, fileName string)`, la normalización y la tabla de la Decisión 6; llamada en `scanner.addSource` de `internal/adoption/scan.go` con `path.Base(src.Path)`.
- [x] 1.3 GREEN: texto de `scan` en `internal/cli/archive_adopt.go`: `  (tipo propuesto: <kind>)` tras la unidad; ayuda de `scan` con una línea sobre `kind`. Prueba de texto en `internal/cli/archive_adopt_test.go` (`TestArchiveAdoptScanShowsProposedKind`).
- [x] 1.4 Verificar en local: `go vet ./internal/adoption/... ./internal/cli/` y `gofmt -l` de los ficheros tocados. Commit de la unidad 1.
  Cubre: RF-ADP-01

## Fase 2: reclamaciones de entradas (unidad 2)

- [x] 2.1 RED: en `internal/adoption/claims_test.go`, `TestReadClaims_EntradasTipadas` (archivado con `specs/proyecto/glosario.md` `## ADDED Entries` / `### Paciente` / `Origen: docs/00_Glosario.md#paciente`; activo con `## MODIFIED Entries`; spec viva `openspec/specs/proyecto/modelo-datos.md` con `### Cliente` y `Origen:`): cada reclamación con `Document`, `Capability` y `Requirement` = título. En `internal/adoption/status_test.go`, `TestAdoptionStatus_EntradaDeLaSpecVivaCuentaComoAdoptada` (`Document: glosario`). En `internal/cli/archive_adopt_status_test.go`, `TestArchiveAdoptStatusNamesTypedEntry` (texto «entrada «Paciente» de glosario»).
- [x] 2.2 GREEN: `Claim.Document` y lectura de `<tipo>.md` en `specClaims` (`internal/adoption/claims.go`), con `Document` en la clave y el orden de `sortedClaims`; `UnitAdoption.Document` (`json:"document,omitempty"`) en `internal/adoption/status.go`; `adoptUnitState` en `internal/cli/archive_adopt_status.go`; `describeClaim` en `internal/adoption/adoptcheck/check_claims.go`.
- [x] 2.3 Documentación en el mismo commit: ayuda de `adopt status` si nombra «requisito».
- [x] 2.4 Verificar en local: `go vet ./internal/adoption/... ./internal/cli/`. Commit de la unidad 2.
  Cubre: RF-ADP-03, RF-ADP-08

## Fase 3: `adopt check` con entradas (unidad 3)

- [x] 3.1 RED: crear `internal/adoption/adoptcheck/check_entries_test.go` con `TestCheck_GlosarioYModeloDeDatosSinDescartarNada` (pasa sin `spec.md` ni `adoption.md`), `TestCheck_DeltaTipadaConModifiedSeRechaza`, `TestCheck_TipoNoActivadoSeRechaza`, `TestCheck_EntradaSinOrigenSeRechaza`, `TestCheck_TituloDeEntradaRepetidoOYaIntegrado`, `TestCheck_UnidadConIDsSoloEnEntradasNoExigePatron`, `TestCheck_UnidadYaAdoptadaPorUnaEntrada` (el detalle nombra la entrada y `glosario`), `TestCheck_OrigenDeEntradaFueraDelAlcance` y `TestCheck_SinDeltasTipadasElMensajeSinDeltaNoCambia`. Reutilizar los ayudantes de `helpers_test.go`.
- [x] 3.2 GREEN: `addedEntry`, `originHolder` y `entries` en `internal/adoption/adoptcheck/check.go`; `loadDeltas` lee `<tipo>.md` (Decisión 2); `checkOrigins` recorre requisitos y entradas y guarda `reqCovered`; `checkOrigin` y `outsideInventory` reciben `originHolder` con los mensajes de requisito sin cambios.
- [x] 3.3 GREEN: `internal/adoption/adoptcheck/check_entries.go` con `checkEntryTitles` (Decisión 3), llamado tras `checkScenarios`; `checkProjectIDs` excluye las unidades solo de entradas (Decisión 4).
- [x] 3.4 Documentación en el mismo commit: ayuda de `adopt check` en `internal/cli/archive_adopt.go` (deltas `<tipo>.md` con `## ADDED Entries`).
- [x] 3.5 Verificar en local: `go vet ./internal/adoption/...`, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. Commit de la unidad 3.
  Cubre: RF-ADP-02, RF-ADP-03

## Fase 4: skills y documentación (unidad 4)

- [x] 4.1 `internal/assets/skills/sdd-spec/references/openspec-adoption.md`: pasos 1, 3b (nuevo), 4, 5 y 7 de la Decisión 7; el paso 4 deja de citar el glosario como descarte.
- [x] 4.2 `internal/assets/skills/sdd-spec/SKILL.md` (paso 4: documentos tipados con `sdd.spec_documents`) y `internal/assets/skills/sdd-archive/SKILL.md` (`documents[]` de `archive-integrate` al informe; `archive-compose` no los compone).
- [x] 4.3 Pin de texto en `internal/assets/` (`TestOpenSpecAdoptionGuideMigratesGlossary`): la guía contiene `## ADDED Entries` y no contiene «a glossary» en la frase de descarte.
- [x] 4.4 `docs/manual-de-inicio.md` (adopción: entradas tipadas, `kind`, reglas de `check`) y `docs/migracion-sdd-propio.md` (§6: glosario y modelo de datos a documentos tipados).
- [x] 4.5 Verificar en local: `gofmt -l`. Golden: si la CI falla en `internal/components`, regenerar allí con `-update` y traer el resultado. Commit de la unidad 4.
  Cubre: RF-ADP-02

## Fase 5: entrega

- [x] 5.1 `gofmt -l` y `bash scripts/deadcode-ratchet.sh`; `git push -u origin inc/adopcion-documentos-tipados` y `gh pr create` a mano.
- [x] 5.2 CI en verde (RED y GREEN observados en la CI); corregir y volver a subir. PR #492: primer pase con un único fallo (`TestRepositoryLegacyIDResidues`), corregido en `e183f380d`; segundo pase con todas las pruebas en verde; fusionada en `ca4d29888`.

## Evidencia

Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): RED y GREEN de las pruebas nuevas quedan para la CI de la PR; las casillas RED/GREEN se marcan con el código escrito y `go vet` limpio.

| Unidad | Commit | Observado en local |
|--------|--------|--------------------|
| 1 | d1646f21c | `go vet ./internal/adoption/... ./internal/cli/` sin salida; `gofmt -l internal` sin salida |
| 2 | c1611e958 | `go vet ./internal/adoption/... ./internal/cli/` sin salida; `gofmt -l internal` sin salida |
| 3 | e01a3ef41 | `go vet ./internal/adoption/... ./internal/cli/` sin salida; `gofmt -l internal` sin salida; `bash scripts/deadcode-ratchet.sh`: «no new unreachable functions» |
| 4 | d4298f0ae | `go vet ./internal/assets/` sin salida; `gofmt -l internal` sin salida |

Pendiente de la CI: `TestProposeKinds`, `TestScan_`, `TestReadClaims`, `TestAdoptionStatus`, `TestCheck`, `TestArchiveAdopt*`, `TestOpenSpecAdoptionGuideMigratesGlossary` y los golden de `internal/components`.
