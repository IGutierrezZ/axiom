# Informe de verificación: panel-documentos-tipados (rol fullstack)

Alcance: `git diff de81f4b0c..HEAD` (commits ccbad8858, 3b78b4316, 757e4ef9b, 656aad442, 78c162f04, 02ba71de0).

## Comprobaciones ejecutadas

| Comprobación | Resultado |
|--------------|-----------|
| `gofmt -l internal cmd` | vacío |
| `go vet` de workspace, cli, livingdoc y dashboard | limpio |
| `node --test "internal/dashboard/jstest/*.test.mjs"` | 122/122 |
| `bash scripts/deadcode-ratchet.sh` | «no new unreachable functions» |
| `wc -l internal/dashboard/server.go` | 1190 = `.size-baseline.txt:34`; `service.go` (1697) y `types.go` (1015) intactos |
| `go test` / `go build` | NO ejecutados (regla Cortex XDR): pendiente de CI |

## Tareas

Todas las tareas 1.1-5.3 de `tasks.md` constan marcadas; ninguna diferida.

## Cumplimiento por requisito (estático; pruebas Go pendientes de CI)

| Requisito | Evidencia |
|-----------|-----------|
| prov:LDO:1 | `internal/livingdoc/typed.go:37-70,76-123`; `indexer.go:84` (solo con `len(specDocuments)>0`); `types.go:25` (`omitempty`); `typed_test.go:77-135` |
| prov:LDO:2 | `typed.go:151-164` (`typedOnlyEntry`); `service.go:134-141,149`; `typed_test.go:138-157,230-262` |
| prov:LDO:3 | `typed.go:94-110`; `typed_test.go:178-228` |
| prov:LDO:4 | `workspace/declarations.go:21-39`; `dashboard/service_adoption.go:14-22`; `server_archive.go:41-53`; `server.go:159`; `archive_adoption_test.go:73-139` |
| prov:LDO:5 | `livingdoc.js` (`addEventListener('toggle'`, `loadAdoption`); `knowledge_assets_test.go:65-92`; `archive_adoption_test.go:141-155` |
| prov:LDO:6 | `core/livingspec.js` (tonos `ok/muted/progress`, `ADOPTION_NOTE`); `index.html:266-269` sin botones ni enlaces; `livingspec.test.mjs` |
| RF-LDO-10 | `server_archive.go`; `secrets_canary_test.go:41` (ruta en `coveredRoutes`) |
| RF-LDO-11 | `index.html`, `livingdoc.js`, `style.css:879-895` (solo tokens existentes en `tokens.css`) |

## Comprobaciones específicas

- Salida idéntica sin `sdd.spec_documents`: `attachTypedDocuments` no se invoca; `readTypedDocuments` devuelve `nil, nil` sin tocar disco; `Documents` es `omitempty`; sin avisos nuevos.
- Trinquete de tamaños: cumple (1190).
- Guardas de `pre-pr-guards.txt` afectadas: `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` (ruta clasificada), `TestProductionSizesDoNotGrow` (baja de 1222 a 1190), `TestHome/IncrementStyles...` (CSS nuevo sin colores fijos ni `outline: none`). Se prevé que pasen; pendiente de CI.
- Vocabulario prohibido de `knowledge_assets_test.go` (historial, cambios en curso, modificará, specs afectadas): ausente en `livingspec.js`, `livingdoc.js` y la vista de specs. Colores fijos y clases heredadas: ninguno.
- Código muerto: `technicalContextPaths` borrada; toda función nueva tiene llamante de producción (ratchet limpio).
- Revisión estática de pruebas Go (`typed_test.go`, `archive_adoption_test.go`, `declarations_paths_test.go`): firmas e imports resueltos (`workspacetest.Embedded/WriteFile/MkdirAll`, `NewService(root, nil, nil)` de livingdoc y `NewService(root)` de dashboard, `sampleSpec` y `catalogDomains` existentes, campos de `adoption.Status`); fixtures sintéticos; aserciones coherentes con el código.
- Desviaciones de `design.md` / DISENO-H95 §2: ninguna sustancial.

## Hallazgos

- CRITICAL: ninguno.
- WARNING: ninguno.
- SUGGESTION 1: `typed.go:127-133` (`relativeToWorkspace`) deriva la raíz subiendo dos niveles desde `specsRoot`. En un multirepo (specs en repositorio aparte) `path` sería relativa a ese repositorio, no a la raíz del workspace como dice el diseño. Sin impacto en monorepo-embedded.
- SUGGESTION 2: `service.go:134` descarta el error de `readTypedDocuments`/avisos en `GetSpecDetail` (informativo por diseño, coherente con RF-LDO-03).

## Limitaciones

Las pruebas Go nuevas y las guardas transversales se ejecutan en la CI de la PR: pendiente de CI, no probadas localmente.

**Estado:** limpio
