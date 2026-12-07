# ODD: orden de los objetos de permisos sustituidos con `__replace__` (permisos-replace-orden)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/permisos-replace-orden.md`. Espejo Engram: `odd/permisos-replace-orden/tasks`, proyecto `axiom`.
> Rama: `fix/permisos-replace-orden` · worktree `C:\repos\axiom-wt\permisos-replace-orden\axiom`.

Tipo: bug

## Objetivo

Que una actualización de Axiom que añade una fase SDD nueva deje al orquestador de OpenCode delegar en ella: la regla `allow` de la fase nueva tiene que quedar detrás del `"*": "deny"` de `permission.task`, como en una instalación limpia.

## Problema y porqué (verificado en `main` `c397a30b5`)

- `internal/assets/opencode/sdd-overlay-single.json` y `sdd-overlay-multi.json` sustituyen entero `agent.axiom-orchestrator.permission.task` con `__replace__`: `"*": "deny"` y una regla `allow` por agente. `internal/components/sdd/profiles.go:288-305` hace lo mismo para los orquestadores de perfil.
- `mergeObjects` (`internal/components/filemerge/json_merge.go:488-547`) sustituye el valor, pero `marshalPermissionOrder` (`:196-271`) decide el orden con la base: las claves que ya estaban conservan su posición y las nuevas van delante. Prueba en memoria (`go test -overlay`, sin escribir en el repo) con una base sin `sdd-research`: tras `MergeJSONObjects` y `MergeJSONObjectsPreserveJSONC`, `task` queda `[sdd-research=allow, *=deny, general=allow, explore=allow, sdd-init=allow, sdd-apply=allow]`; en instalación limpia, `[*=deny, explore=allow, …, sdd-research=allow]`.
- OpenCode resuelve por última coincidencia, sin especificidad (documentación de OpenCode, permisos y políticas): el `"*": "deny"` posterior anula la fase nueva y el orquestador no puede delegar en ella hasta que alguien borre el bloque a mano.
- Es anterior a #444, que solo trató el `"*": "allow"` del usuario. Las demás reescrituras de `sdd` (`inject.go:2434`, `profiles.go:490,757`) solo borran o renombran agentes; no añaden reglas.

## Decisiones

- **Un objeto que el overlay sustituye con `__replace__` es entero de Axiom**: sus claves se escriben en el orden canónico de una instalación limpia (el `"*"` delante y las demás ordenadas), sin mirar el orden previo del fichero. Lo que el usuario hubiera añadido dentro ya lo descarta `__replace__` hoy.
- **Solo el nodo sustituido**: sus descendientes siguen con el orden de la base. `sdd/inject.go:2593` sustituye el mapa `agent` entero con agentes leídos del propio fichero (los del usuario incluidos), y sus objetos de permisos no deben reordenarse.
- **Sin cambio para objetos fusionados sin `__replace__`**: un `"*": "deny"` del usuario sigue al final y las reglas añadidas delante (`TestPermissionMergeLeavesUserCatchAllDenyLast`), porque ahí la política es del usuario.
- La marca se calcula recorriendo el overlay (los sentinelas que `mergeObjects` aplica) y viaja a `marshalPermissionOrder` como un árbol de rutas; `MarshalJSONPreservingPermissions` y `MergeJSONDefaultsForPath` no usan overlay y pasan `nil`.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe la fusión de ficheros JSON de configuración de agentes ni el orden de las reglas de permiso; el fallo es de implementación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/components/filemerge ./internal/components/sdd -run '<pruebas>'` y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea (unidad de menos de unas 100 líneas de producción, sin disparadores de delegación).

- [x] **T1.** `marshalPermissionOrder` escribe en orden canónico los objetos que el overlay sustituye con `__replace__`. Pruebas: unidad en `filemerge/permission_order_test.go` (actualización con fase nueva en `MergeJSONObjects`, `MergeJSONObjectsPreserveJSONC` y `.jsonc`; un mapa `agent` sustituido conserva el orden de los permisos del usuario) e integración en `sdd` con los overlays reales.
- [ ] **T2.** Cierre: goldens, `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios, merge y `done`.

## Criterios de aceptación

- Al fusionar el overlay SDD real sobre un `opencode.json` antiguo sin una fase, `permission.task` del orquestador empieza por `"*": "deny"` y todas las reglas `allow` van detrás.
- Una instalación limpia produce el mismo orden que antes.
- Los objetos de permisos fusionados sin `__replace__` y los descendientes de un nodo sustituido conservan su orden.
- Pruebas de `filemerge` y `sdd` y `pre-pr-check` en verde; checks obligatorios de la PR en verde.

## Progreso

- 2026-12-07: documento creado; worktree desde `origin/main` `c397a30b5` (ya incluye #448 y #449).
- 2026-12-07: T1. Rojo observado antes del arreglo: `TestReplacedTaskPermissionKeepsCatchAllFirstOnUpgrade` falla en `objects`, `preserve jsonc` y `jsonc path` (`[sdd-research * general explore sdd-init sdd-apply]`) y pasa en `fresh install`; `TestSDDOverlayUpgradeKeepsNewPhaseAfterTaskDeny` falla con los dos overlays reales (`[sdd-research allow] [* deny] …`); `TestReplacedAgentMapKeepsUserRuleOrder` pasa (guarda del alcance). Arreglo: `replacedRulesOf` recorre el overlay y marca los sentinelas; `marshalPermissionOrder` recibe el árbol y escribe el nodo sustituido en orden canónico. Verde: `go test ./internal/components/filemerge` (paquete entero), `go test ./internal/components/sdd -run 'Profile|OpenCode|Overlay|Upgrade|Task'` y `go test ./internal/components -run Golden` (sin cambios en los goldens). Commit `bc220d37f`.
- 2026-12-07: T2. `axiom archive integrate --odd permisos-replace-orden` → sin impacto en la spec, nada que integrar. Sigue `pre-pr-check`, PR, checks obligatorios, merge y `done`.

## Siguiente paso

T2: PR y merge.
