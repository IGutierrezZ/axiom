# ODD: BOM UTF-8 y orden de fusión de permisos en filemerge (upstream-filemerge-bom-permisos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/upstream-filemerge-bom-permisos.md`. Espejo Engram: `odd/upstream-filemerge-bom-permisos/tasks`, proyecto `axiom`.
> Rama: `fix/upstream-filemerge-bom-permisos` · worktree `C:\repos\axiom-wt\upstream-filemerge-bom-permisos\axiom`.

Tipo: bug

## Objetivo

Traer a Axiom, re-derivados (sin cherry-pick), dos arreglos de gentle-ai sobre `internal/components/filemerge`:

1. Un JSON de configuración con BOM UTF-8 (Bloc de notas, `Set-Content -Encoding UTF8` de PowerShell 5.1) no pierde las claves del usuario al fusionarse y conserva su BOM (upstream `01a0e7c8`, pruebas de `44e935a9`).
2. Las reglas de permiso que añade Axiom no quedan anuladas por un catch-all `"*": "allow"` del usuario que no esté en primera posición (parte de fusión de `4eb0f2d2` y prueba de `e95eeddf`).

## Problema y porqué (verificado en `origin/main` `984f3d901`)

- `internal/components/filemerge/json_merge.go:12-20`: `MergeJSONObjects` cae a base vacía si `unmarshalJSONObject` falla, y `:195-207` no quita el BOM, así que `json.Unmarshal` rechaza el documento: se escriben solo las claves de Axiom y se pierden las del usuario. `normalizeJSON` (`:259`) tampoco lo quita, y `MarshalJSONPreservingPermissions` pierde el orden de la base.
- `MergeJSONObjectsPreserveJSONC` (`:59-94`) y `MergeJSONDefaultsForPath` (`:106-134`) rechazan el fichero con BOM: la instalación falla en `.jsonc`/`.vscode` y en el overlay de permisos de OpenCode.
- `UnmarshalJSONObject` (`:213`) la usan como guarda varios escritores que rechazan el fichero en vez de fusionarlo: `internal/agents/claude/adapter.go:187`, `internal/cli/workspace_instructions.go:64,127`. Con el arreglo del lector común aceptan el BOM sin cambiar su código, y su fusión posterior (`MergeJSONObjects`, `MergeJSONObjectsForPath`) lo conserva.
- `internal/components/uninstall/cleaners.go:246`: `unmarshalJSONObject` propio de la desinstalación, sin BOM: `removeJSONPaths` y `removeOverlayEntries` devuelven error y la desinstalación falla.
- `internal/components/engram/inject.go:877-883`: `existingMergedEngramCommand` hace `json.Unmarshal` de la salida de `MergeJSONObjects`; si la fusión conserva el BOM, esa decodificación fallaría. Se cambia por `filemerge.UnmarshalJSONObject`.
- `internal/components/filemerge/json_merge.go:166-171` (`marshalPermissionOrder`): solo respeta un `"*": "allow"` del usuario en primera posición. Con `{"make deploy":"ask","*":"allow"}` las reglas añadidas quedan antes del catch-all y OpenCode, que resuelve por última coincidencia, las anula (también las `deny` de lectura de credenciales).

## Decisiones

- **El BOM se conserva al reescribir**, como upstream: es metadato de codificación; la salida de un fichero con BOM es BOM + la misma salida que sin él, y nunca se apilan dos. Un fichero sin BOM no lo gana.
- **Rechazos devuelven el original con BOM** en `MergeJSONObjectsPreserveJSONC`.
- **`*` añadido primero**: un catch-all añadido va antes de toda regla añadida (claves con bytes menores que `*`, como comillas, quedarían detrás y anuladas). Con los overlays actuales de Axiom no ocurre (el de OpenCode no declara `*`; el `task` de los overlays SDD declara `"*": "deny"` y nombres de agente que ordenan detrás), pero es la regla correcta y cuesta seis líneas.
- **Catch-all `allow` del usuario en cualquier posición**: las reglas añadidas se insertan justo detrás y las del usuario no se mueven.
- **No se porta**: las partes OpenCode-JSONC (`MergeOpenCodeJSONCObjects`, `rejectDuplicateJSONKeys`), la prueba de `theme` (componente retirado en Axiom), ni el paso de `ask` a `deny` de ssh/scp/sftp/rsync ni su enumeración de formas de escape (`internal/components/permissions/inject.go:112-122` sigue en `ask`, decisión del coordinador).
- **Pi** (`internal/agents/pi/adapter.go:403`, `DecodeStrictJSONObject`): con BOM falla cerrado (error, sin pérdida de datos). Pi no se usa; no se toca.
- **Reescrituras que pierden el BOM** (resultado válido, claves del usuario intactas): `MarshalJSONPreservingPermissions` en `internal/components/sdd/inject.go:2434` y `internal/components/sdd/profiles.go:490,757` solo reescriben cuando hay una limpieza que hacer y no añaden el BOM. Es inocuo (RFC 8259 prohíbe que un emisor añada BOM); no se amplía el alcance.
- **Desinstalación**: además de `unmarshalJSONObject` (`internal/components/uninstall/cleaners.go:246`), `removeSkillRegistryHook` (`internal/components/uninstall/service.go:1494`) decodificaba con `json.Unmarshal` y fallaba igual; se quita el BOM al leer y se conserva al reescribir. `removeJSONPaths` y `removeOverlayEntries` pasan a usar `marshalLike` (misma salida: sangría y fin de línea del original) y `marshalLike` conserva el BOM. Los clasificadores de solo lectura `isManagedContext7ServerJSON` (`service.go:1680`) y el de ficheros por servidor (`workspace.go:298`) siguen sin reconocer un fichero con BOM: lo dejan en su sitio (falla del lado seguro) y son ficheros que escribe Axiom; no se tocan.

## Hallazgos fuera de alcance (para seguimiento)

- `internal/components/opencodedefault/ownership.go:108` (`InstallPlan.Apply`): para `opencode.json` fija `default_agent` con `encode(root)` (`json.MarshalIndent` del mapa), que vuelve a codificar el documento entero: pierde el BOM y **ordena alfabéticamente las reglas de permiso** del usuario. Como OpenCode resuelve por última coincidencia, ordenar mueve un `"*": "allow"` delante y cambia la resolución de las reglas que el usuario tenía antes del catch-all. Antes del arreglo de BOM, un `opencode.json` con BOM hacía fallar la instalación en `readSettings` (`:190`); ahora instala y conserva las claves, pero no el BOM. Arreglo propuesto: usar `filemerge.MergeJSONObjects(raw, {"default_agent": …})` también para `.json`, que conserva orden y BOM.
- `internal/components/sdd/profiles.go:289` y `internal/assets/opencode/sdd-overlay-*.json`: el `permission.task` del orquestador declara `"*": "deny"` y reglas `allow` por agente. En una actualización que añade una fase nueva, `marshalPermissionOrder` deja la regla añadida antes del `"*": "deny"` existente, que la anula. El overlay usa `__replace__`, pero el orden lo decide la base. No verificado con una prueba; queda como posible hallazgo.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe la fusión de ficheros JSON de configuración de agentes, su BOM ni el orden de las reglas de permiso; el fallo es de implementación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/components/filemerge ./internal/components/uninstall ./internal/components/permissions ./internal/agents/opencode ./internal/components/communitytool ./internal/components/engram -run '<pruebas>'` y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas de producción cada una, sin disparadores de delegación).

- [x] **T1.** BOM en `filemerge` (`MergeJSONObjects`, `MergeJSONObjectsPreserveJSONC`, `MergeJSONDefaultsForPath`, `unmarshalJSONObject`, `normalizeJSON`, `RemoveJSONAgentTools`), en `uninstall` (lectura y reescritura) y en `engram/inject.go` (`existingMergedEngramCommand`). Pruebas nuevas en `filemerge/json_merge_bom_test.go`, `uninstall/cleaners_bom_test.go`, `engram/merged_command_bom_test.go` y escritores (`claude/user_config_bom_test.go`, `cli/workspace_instructions_bom_test.go`).
- [x] **T2.** Pruebas BOM de la detección de CodeGraph de OpenCode en ficheros nuevos: `internal/agents/opencode/native_mcp_bom_test.go` y `internal/components/communitytool/codegraph_bom_test.go`. Sin cambio de código en `internal/agents/opencode/adapter.go`: `EffectiveCodeGraphWiring` (`:155-184`) ya lee con `filemerge.UnmarshalJSONObject` (`:167`). Adaptadas a Axiom: no existen `PinnedCodeGraphPath` ni `NativeCodeGraphWiringError`, y `isEffectiveCodeGraphEntry` (`:186-196`) solo acepta la orden exacta de tres elementos, así que no se portan los casos `--no-watch` ni `-p`.
- [x] **T3.** Orden de fusión de permisos en `marshalPermissionOrder` y pruebas (unidad en `filemerge/permission_order_test.go` e integración en `permissions`: semilla `make deploy` en `TestRemoteCommandApprovalDefaults` con la aserción de que la regla del usuario sobrevive, y `TestInjectOpenCodeCredentialDeniesFollowUserCatchAllAllow` para las `deny` de lectura de credenciales). `remoteAction` delega en un `permissionAction` por herramienta.
- [ ] **T4.** Cierre: `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios, merge y `done`.

## Criterios de aceptación

- Fusionar sobre un `settings.json`/`.jsonc` con BOM conserva las claves del usuario y produce exactamente BOM + la salida del mismo documento sin BOM; fusiones repetidas dejan un solo BOM.
- `UnmarshalJSONObject` acepta un documento con BOM.
- La desinstalación limpia un fichero con BOM y lo reescribe con su BOM.
- `EffectiveCodeGraphWiring` de OpenCode detecta el cableado en `.json` y `.jsonc` con BOM; la reconciliación no ejecuta el instalador ni reescribe el fichero.
- Con `{"permission":{"bash":{"make deploy":"ask","*":"allow"}}}`, tras inyectar los permisos de OpenCode las reglas de Axiom resuelven a su valor, `make deploy` sigue resolviendo a `allow` y la regla `"make deploy": "ask"` sigue en el fichero.

## Progreso

- 2026-12-07: documento creado tras explorar los diffs de upstream (`01a0e7c8`, `44e935a9`, `4eb0f2d2`, `e95eeddf`) y los llamantes de `filemerge`.
- 2026-12-07: T1 hecha. `go test ./internal/components/filemerge ./internal/components/uninstall ./internal/components/permissions ./internal/components/opencodedefault -count=1` → ok; `go test ./internal/components/engram -run 'ExistingMergedEngramCommand|ExistingNativeEngramCommand|NativeEngramOverlay|Inject'` → ok; `go test ./internal/agents/claude -run MergeUserConfig` → ok; `go test ./internal/cli -run 'AcceptUTF8BOM|AcceptsUTF8BOM'` → ok. La prueba de OpenCode en workspace instala solo `persona`: con `sdd`, `opencodedefault` quita el BOM (hallazgo anotado). Commit `68dde26b8`.
- 2026-12-07: T2 hecha. `go test ./internal/agents/opencode -run CodeGraphWiring` → ok; `go test ./internal/components/communitytool -run ReconcileOpenCodeCodeGraph` → ok. Commit `8a914a83f`.
- 2026-12-07: T3 hecha. RED observado restaurando temporalmente `json_merge.go` de `HEAD`: fallan `TestPermissionMergeInsertsAddedRulesAfterUserCatchAllAllow`, `TestPermissionMergeKeepsAddedCatchAllAheadOfAddedRules`, el caso `make deploy` de `TestRemoteCommandApprovalDefaults` y `TestInjectOpenCodeCredentialDeniesFollowUserCatchAllAllow`. GREEN: `go test ./internal/components/filemerge ./internal/components/permissions -count=1` → ok; `go test ./internal/components/sdd -run 'Permission|OpenCodeOverlay|Merge'` → ok.

- 2026-12-07: T4. `axiom archive integrate --odd upstream-filemerge-bom-permisos` → sin impacto en la spec, nada que integrar. El primer `pre-pr-check` falló en `TestProductionSizesDoNotGrow`: `json_merge.go` crecía de 972 a 1052 líneas y `uninstall/service.go` y `uninstall/workspace.go` una línea cada uno. Arreglo: la edición de texto JSONC (`topLevelJSONCKeyCount` … `strconvQuote`, sin cambios) pasa tal cual a `internal/components/filemerge/jsonc_text.go` (516 líneas; `json_merge.go` queda en 547); `withoutJSONBOM` en `cleaners.go` evita la importación nueva en `service.go`; línea base rebajada con `AXIOM_SIZE_BASELINE=update` (sale `json_merge.go`, `engram/inject.go` baja a 1190).

## Siguiente paso

T4: repetir `pr`, checks obligatorios, merge y `done`.
