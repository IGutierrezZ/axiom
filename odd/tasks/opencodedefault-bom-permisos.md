# ODD: default_agent de OpenCode sin perder el BOM ni el orden de permisos (opencodedefault-bom-permisos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/opencodedefault-bom-permisos.md`. Espejo Engram: `odd/opencodedefault-bom-permisos/tasks`, proyecto `axiom`.
> Rama: `fix/opencodedefault-bom-permisos` · worktree `C:\repos\axiom-wt\opencodedefault-bom-permisos\axiom`.

Tipo: bug

## Objetivo

Que fijar y retirar `default_agent` en `opencode.json` (`internal/components/opencodedefault`) conserve el BOM UTF-8 del fichero y el orden de las reglas de `permission` del usuario, igual que las fusiones de `internal/components/filemerge` desde la PR #444.

## Problema y porqué (verificado en `origin/main` `b2dce3f66`)

- `internal/components/opencodedefault/ownership.go:107-108` (`InstallPlan.Apply`): fuera del camino `.jsonc` de proyecto, fija `default_agent` en el mapa y lo vuelve a codificar entero con `encode` (`json.MarshalIndent`, `:252-258`). `UnmarshalJSONObject` quita el BOM al leer y `encode` no lo devuelve; además ordena alfabéticamente las claves de todos los objetos, también las reglas de `permission`.
- OpenCode resuelve los permisos por última coincidencia: `{"bash":{"make deploy":"ask","*":"allow"}}` pasa a `{"*":"allow","make deploy":"ask"}` y la regla del usuario, que antes quedaba anulada por el catch-all, pasa a ganar. Cambia la política del usuario sin que la haya tocado.
- `UninstallPlan.Apply` (`:152-181`) hace lo mismo con el documento ya limpiado (`encode(root)` en `:169`): pierde el BOM y reordena los permisos, también cuando solo cambia `default_agent` o cuando no cambia nada.
- Llamantes: `internal/components/sdd/inject.go:319-327` (instalación global y de proyecto) e `internal/components/uninstall/service.go:1412-1433` (desinstalación).

## Decisiones

- **Instalación**: `default_agent` se fija con `filemerge.MergeJSONObjects(raw, {"default_agent": …})`, que conserva el BOM y el orden de `permission`; el camino `.jsonc` de proyecto sigue con `MergeJSONObjectsPreserveJSONC`. El resto del documento se sigue normalizando como antes (sangría de dos espacios, claves ordinarias ordenadas).
- **Desinstalación**: se edita el documento limpiado en vez de recodificarlo. Devolver el `default_agent` anterior usa `filemerge.MergeJSONObjects`; quitarlo usa `filemerge.RemoveTopLevelJSONCValue`, que solo retira ese miembro (conserva BOM, orden y comentarios), repetido hasta que no quede ninguna aparición (con la clave repetida OpenCode leería la última; antes la recodificación las colapsaba). Sin cambio de `default_agent`, el documento limpiado se escribe tal cual.
- **Prueba existente ajustada**: `TestUninstallWithoutOwnershipHandlesDefaultAgent/user_default_is_preserved` buscaba `"default_agent": "build"` con el formato de `encode`. Como el documento sin cambios ya no se recodifica, la aserción pasa a comparar el valor decodificado, no el formato; lo que prueba (el default del usuario se conserva) no cambia.
- **Fuera de alcance**: `internal/components/uninstall/workspace.go:754` (`marshalLike`), que usa `removeJSONPaths` al retirar los agentes de Axiom antes de `UninstallPlan.Apply`, también recodifica con `json.MarshalIndent` y ordena `permission` (conserva el BOM). Es del paquete `uninstall`; se anota abajo.
- **No se toca** el overlay `ask` de ssh/scp/sftp/rsync (decisión ya tomada).

## Hallazgos fuera de alcance (para seguimiento)

- `internal/components/uninstall/workspace.go:754` (`marshalLike`): al retirar rutas JSON (`removeJSONPaths`, `cleaners.go:117`) recodifica con `json.MarshalIndent` y ordena alfabéticamente las reglas de `permission` del usuario en `opencode.json`. Arreglo propuesto: codificar con `filemerge.MarshalJSONPreservingPermissions` sobre el cuerpo sin BOM.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe cómo se escribe `default_agent` en la configuración de OpenCode, su BOM ni el orden de las reglas de permiso; el fallo es de implementación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/components/opencodedefault/...` y, por los llamantes, `go test ./internal/components/uninstall ./internal/components/sdd -run '<pruebas de OpenCode>'`; `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidad de menos de unas 100 líneas de producción, sin disparadores de delegación).

- [x] **T1.** `InstallPlan.Apply` y `UninstallPlan.Apply` editan `default_agent` con `filemerge` en vez de recodificar el documento. Pruebas nuevas en `internal/components/opencodedefault/ownership_bom_test.go`: tras instalar (global `.json`, proyecto `.json` y `.jsonc`) y desinstalar se conservan el BOM y el orden `{"bash":{"make deploy":"ask","*":"allow"}}`, tanto quitando como devolviendo el `default_agent` anterior; y la desinstalación quita un `default_agent` repetido. Commit `9071fbe27`.
- [ ] **T2.** Cierre: `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios.

## Criterios de aceptación

- Instalar sobre un `opencode.json` con BOM y `{"permission":{"bash":{"make deploy":"ask","*":"allow"}}}` deja exactamente un BOM inicial y las reglas en el mismo orden.
- Desinstalar después (quitando o devolviendo `default_agent`) conserva el BOM y el orden.
- Las pruebas existentes del paquete siguen en verde.

## Progreso

- 2026-12-07: worktree creado sobre `origin/main` `b2dce3f66` (incluye la PR #444); documento creado.
- 2026-12-07: T1. Antes del arreglo, las pruebas nuevas fallaban en global `.json` y proyecto `.json` (sin BOM y con `"*"` delante de `"make deploy"`) y en las dos desinstalaciones; el `.jsonc` de proyecto ya pasaba. Después: `go test ./internal/components/opencodedefault/...` → `ok`; `go vet` y `gofmt -l` limpios; llamantes `go test ./internal/components/sdd ./internal/components/uninstall -run 'OpenCode|MigrateLegacyOrchestrator'` → `ok` en los dos.
- 2026-12-07: T2. `axiom archive integrate --odd opencodedefault-bom-permisos` → «No había nada que integrar: la spec viva no cambia» (sin impacto declarado).

## Siguiente paso

T2: `scripts/axiom-worktree.sh pr opencodedefault-bom-permisos --lane odd` (ejecuta `pre-pr-check`) y checks obligatorios de la PR.
