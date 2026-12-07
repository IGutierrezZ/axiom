# ODD: la desinstalación conserva el BOM y el orden de permisos de OpenCode (uninstall-bom-permisos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/uninstall-bom-permisos.md`. Espejo Engram: `odd/uninstall-bom-permisos/tasks`, proyecto `axiom`.
> Rama: `fix/uninstall-bom-permisos` · worktree `C:\repos\axiom-wt\uninstall-bom-permisos\axiom`.

Tipo: bug

## Objetivo

Que las limpiezas JSON de la desinstalación (`internal/components/uninstall`) conserven el orden de las reglas de `permission` del usuario en `opencode.json`, además del BOM UTF-8 que ya conservan, igual que `filemerge` (PR #444) y `opencodedefault` (PR #448).

## Problema y porqué (verificado en `origin/main` `c397a30b5`)

- `internal/components/uninstall/workspace.go:754` (`marshalLike`) recodifica el documento limpiado con `json.MarshalIndent`, que ordena alfabéticamente las claves de todos los objetos, también las reglas de `permission`. Conserva el BOM (`withJSONBOMOf`) y el fin de línea; la sangría es siempre de dos espacios.
- OpenCode resuelve los permisos por última coincidencia: `{"bash":{"make deploy":"ask","*":"allow"}}` pasa a `{"*":"allow","make deploy":"ask"}` y la regla del usuario, antes anulada por el catch-all, pasa a ganar. Desinstalar cambia la política del usuario.
- Llamantes de `marshalLike` (los seis en el paquete): `removeJSONPaths` (`cleaners.go:117`), `removeOverlayEntries` (`cleaners.go:467`, retira las reglas de permisos de Axiom), `instructionsEntryRemoval` (`workspace.go:627`), `contextFileNameRemoval` (`workspace.go:660`), `removeManagedAgentEntries` (`workspace.go:707`) y `removeDefaultOpenCodeShare` (`workspace.go:741`). Al desinstalar el SDD de OpenCode, `removeManagedAgentEntries` y `removeJSONPaths` reordenan `permission` antes de que `opencodedefault.UninstallPlan.Apply` reciba el documento.
- La otra codificación del paquete, `removeSkillRegistryHook` (`service.go:1544`), limpia hooks de Claude/Codex, que no llevan `permission` con orden significativo: fuera de alcance.

## Decisiones

- `marshalLike` codifica con `filemerge.MarshalJSONPreservingPermissions` sobre el cuerpo sin BOM: los objetos bajo `permission` conservan el orden del original y los demás siguen ordenados como antes, con la misma sangría de dos espacios, el fin de línea y el BOM del original. Un solo punto de cambio cubre los seis llamantes.
- Pruebas que dependen del formato actual: las de BOM (`cleaners_bom_test.go`) comparan la salida con y sin BOM, no un formato fijo; ninguna fija el orden alfabético de `permission`.
- **No se toca** el overlay `ask` de ssh/scp/sftp/rsync (decisión ya tomada).

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe cómo reescribe la desinstalación la configuración de OpenCode, su BOM ni el orden de las reglas de permiso; el fallo es de implementación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con la prueba nueva vista en rojo antes del arreglo. Ejecutor: `go test ./internal/components/uninstall -run '<pruebas de JSON, BOM, permisos y OpenCode>'`; `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidad de menos de unas 100 líneas de producción, sin disparadores de delegación). Previsión: unas 10 líneas de producción y unas 150 de pruebas; una PR.

- [x] **T1.** `marshalLike` codifica con `filemerge.MarshalJSONPreservingPermissions`. Pruebas nuevas en `internal/components/uninstall/permission_order_test.go`: `TestOpenCodeUninstallKeepsBOMAndPermissionOrder` (tras desinstalar el SDD de OpenCode —agentes de Axiom, `share`— y sus permisos de un `opencode.json` con BOM y `{"permission":{"webfetch":"ask","bash":{"make deploy":"ask","*":"allow","git push *":"ask"}}}`, quedan un solo BOM, las reglas del usuario en su orden y solo el agente del usuario) y `TestUninstallJSONRewritesKeepPermissionOrder` (cada uno de los seis llamantes de `marshalLike` conserva el BOM y el orden de `permission`). Commit `42289efa7`.
- [ ] **T2.** Cierre: `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios, merge commit y `done`. `archive integrate` hecho.

## Criterios de aceptación

- Desinstalar los agentes de Axiom de un `opencode.json` con BOM y `{"permission":{"bash":{"make deploy":"ask","*":"allow"}}}` deja exactamente un BOM inicial y las reglas del usuario en el mismo orden.
- Retirar las reglas de permisos de Axiom conserva el orden de las del usuario.
- Las pruebas existentes del paquete afectadas siguen en verde.

## Progreso

- 2026-12-07: worktree creado sobre `origin/main` `c397a30b5` (incluye las PR #444 y #448); documento creado.
- 2026-12-07: T1. Antes del arreglo, las siete pruebas nuevas fallaban: `permission` salía como `["bash","webfetch"]` y `permission.bash` como `["*","make deploy"]` (el BOM ya se conservaba). Después: `go test ./internal/components/uninstall -run 'PermissionOrder|BOM|Permission|OpenCode|JSON|Overlay|Managed|Share|Instructions|ContextFile|Gemini|ComponentOperations'` → `ok`; `-run 'Workspace|Project|Global|Context|Instruction|Remove'` → `ok`; `go vet` y `gofmt -l` limpios.
- 2026-12-07: T2. `axiom archive integrate --odd uninstall-bom-permisos` → «No había nada que integrar: la spec viva no cambia» (sin impacto declarado).
- 2026-12-07: T2. El primer `pr` paró en la guarda de tamaños (`TestProductionSizesDoNotGrow`: `workspace.go` 986 → 989 líneas por el comentario de `marshalLike`); el comentario queda en una línea (986, sin crecer) con un fixup. Rama rebasada sobre `main` `3ad9d7f94` (tras las PR #450 y #451, que cambia `filemerge/json_merge.go` pero deja igual `MarshalJSONPreservingPermissions`), sin conflictos, con el fixup absorbido: T1 pasa a `42289efa7`. Pruebas repetidas: `go test ./internal/components/uninstall -run 'PermissionOrder|BOM|Permission|OpenCode|JSON|Overlay|Managed|Share|Instructions|ContextFile|Gemini|ComponentOperations|Workspace|Project|Global|Context|Instruction|Remove'` → `ok`; `go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow` → `ok`; `go vet` limpio.

## Siguiente paso

T2: `scripts/axiom-worktree.sh pr uninstall-bom-permisos --lane odd`, checks obligatorios, merge commit y `scripts/axiom-worktree.sh done uninstall-bom-permisos --lane odd`.
