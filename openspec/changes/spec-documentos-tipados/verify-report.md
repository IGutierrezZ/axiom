# Informe de verificación — spec-documentos-tipados (H-95, H-76), rol fullstack

## Resumen
Diagnóstico sobre `git diff efbc3f6c9..HEAD` (38 ficheros). Tareas: 1.1, 2.1, 3.1, 3.2 y 4.1 completadas; ninguna abierta (`tasks.md`). Verify ejecutado en línea por el orquestador: el hook de despacho de subagentes SDD rechazó lanzar `sdd-verify` porque la sesión no conservaba el pre-flight confirmado tras la compactación; las respuestas del pre-flight ya estaban decididas y no se repitió la pregunta.

## Comandos ejecutados (localizados)
| Comando | Resultado |
|---|---|
| `go vet ./internal/workspace ./internal/settings ./internal/openspecdoc ./internal/livespec ./internal/cli` | exit 0, sin salida |
| `go test ./internal/workspace` | ok (104 s) |
| `go test ./internal/settings` | ok |
| `go test ./internal/openspecdoc` | ok |
| `go test ./internal/livespec` | ok (23 s) |
| `go test ./internal/reqtrace` | ok |
| `go test ./internal/cli -run 'TestArchiveIntegrate\|TestSDDArchiveIntegrate\|TestEveryProductionRefusal'` | ok (44 s) |
| `bash scripts/pre-pr-check.sh` (gofmt, guardas de `scripts/pre-pr-guards.txt`, deadcode ratchet) | todo en verde |

## Cumplimiento técnico
- Compilación y estilo: `go vet` limpio; `gofmt` limpio; sin funciones inalcanzables nuevas; `TestProductionSizesDoNotGrow` en verde (el troceo de `composeBlocks` en `blockComposer` y el traslado de `checkDefinitiveAdded` a `ids_definitive.go` dejan `Compose` e `ids.go` por debajo de sus umbrales; la línea base pierde esas dos entradas).
- Pruebas existentes de `openspecdoc` (corpus, separador, por identificador, provisionales) intactas salvo el renombre mecánico de `compose_corpus_test.go`.

## Correspondencia requisito → prueba
| Requisito | Pruebas |
|---|---|
| prov:SPD:1 clave `sdd.spec_documents` | `TestDecodeSDDSpecDocuments`, `TestSpecDocumentTypes`, `TestSpecDocumentsIsAnEditableList`, `TestPlanChangeWithoutTheKeyIgnoresTypedFiles`, `TestPlanIntegrationReportWithoutTypedDocumentsIsUnchanged` |
| prov:SPD:2 documento tipado | `TestPlanChangeCreatesTypedDocumentsAndIsIdempotent`, `TestRenderNewDocument`, `TestRegistryIgnoresTypedEntries` |
| prov:SPD:3 deltas `Entries` por título | `TestComposeEntriesAppliesTheFourOperations`, `TestComposeEntriesOnACanonicalWithoutEntries`, `TestComposeEntriesRejects`, `TestComposeEntriesRejectsAProvisional`, `TestComposeEntriesKeepsFencesAndSeparators`, `TestParseEntryDelta` |
| prov:SPD:4 integración SDD | `TestPlanChangeComposesAndResumesATypedDocument`, `TestPlanChangeRejectsTypedDocuments`, `TestPlanChangeDisabledTypeNamesTheFileAndTheKey`, `TestPlanChangeTypedDocumentsShareTheAtomicSetAndTheMap`, `TestSDDArchiveIntegrateTypedDocumentsReachTheLivingSpec`, `TestSDDArchiveIntegrateDisabledTypedDocumentIsRejectedInTheReport` |
| prov:SPD:5 integración ODD | `TestParseFeatureDocReadsTypedFences`, `TestParseFeatureDocRejectsInvalidTypedFences`, `TestParseFeatureDocKeepsOtherFenceInfoAsRequirements`, `TestPlanIntegrationCreatesATypedDocumentAndIsIdempotent`, `TestPlanIntegrationRejectsADisabledTypedFence`, `TestPlanIntegrationSubstitutesTheMapInTypedFences`, `TestArchiveIntegrateTypedFenceReachesTheLivingSpec`, `TestArchiveIntegrateTypedFenceWithoutTheKeyIsRejected` |
| RF-RID-18 (MODIFIED, H-76) | `TestPlanIDsLegacyIDNeedsAnOriginToBeAdopted`, `TestSDDArchiveIntegrateLegacyIDNeedsAnOrigin`, `TestRegistryLegacyIDsOccupyNumbersWithoutBeingReferences` |

## Hallazgos
- CRITICAL: ninguno.
- WARNING: ninguno dentro del alcance.
- SUGGESTION (fuera de alcance, candidatos a hallazgo): `axiom sdd status` solo cuenta `spec.md` como delta (`internal/sddstatus/status.go:1470`), así que un cambio con solo documentos tipados aparece con `specs: missing`; el resumen de la compuerta `spec` no incluye las deltas tipadas (`internal/cli/sdd_gate_digest.go:119`); `archive-compose` no compone documentos tipados.

## No verificado
- F7.2: archivar e integrar en la spec viva de un proyecto real un cambio con entradas de glosario y de modelo de datos.

**Estado:** limpio
