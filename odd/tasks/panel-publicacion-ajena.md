# panel-publicacion-ajena — La puerta del panel recibe y muestra lo ajeno sin publicar, y «Roles y barrera» usa los datos de la CLI (H-207, H-206)

Tipo: bug

Ronda 6 de correcciones (S58). Carril ODD, rama `fix/panel-publicacion-ajena`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`. Decisiones: `TRIAJE.md` › «Decisiones del usuario (ronda 6)» (H-207 `corregir` P2, cierra H-186; H-206 `corregir` P3; la parte «estado» de H-186 queda fuera: `sdd status` solo proyecta datos).

## Objetivo

- **H-207.** `GET /api/increments/gate/stop` proyecta, con `publication.state: foreign_unpublished`, los cambios ajenos, los commits ajenos y la configuración, y la puerta del panel pinta la lista de cambios ajenos, «publica antes el cambio …», la nota de los commits de configuración y la orden `axiom sdd publish --change <este> --include-change <otro> --cwd <raíz>` para copiarla. El botón del panel no publica con la bandera.
- **H-206.** Con la barrera superada, «Roles y barrera» no dice que el rol debe completarla, muestra los repositorios del rol y lista las tareas diferidas, con los mismos datos que la CLI.

## Exploración

- **H-207, causa en `main` (confirmada).** `GatePublicationDTO` (`internal/dashboard/service_gates.go:181-191`) no declara `ForeignCommits`, `ForeignChanges`, `ForeignConfig` ni `ConfigCommits` de `sddstatus.PublicationProjection` (`internal/sddstatus/publication.go:49-69`), y `gatePublicationDTO` (`:409-415`) no los copia. `publicationHtml` (`assets/js/screens/detalle-puerta.js:86-100`) lee `pub.foreignChanges` y `pub.foreignConfig`, así que recibe `others = []`. Solo la negativa del `POST` de publicar (`service_gates.go:603-609`, `foreignContinuation` `:656`) lleva la orden, y el panel nunca llega a ella porque no ofrece publicar en ese estado.
- **La orden del JS no lleva `--cwd`.** `publicationHtml` compone `axiom sdd publish --change <este> --include-change <otro>` sin raíz: el navegador no la conoce. La raíz está en el servidor (`sddgate.GateStop.WorkspaceRoot`, `internal/sddgate/…:106`), que ya la usa en `foreignContinuation`. Las órdenes se componen en el servidor con los mismos ayudantes que `foreignContinuation` (una sola fuente) y viajan en el DTO.
- **¿Dónde más pasa?** El mismo DTO descarta `ConfigCommits` (H-152): el aviso previo de `pending` (`detalle-puerta.js:101-105`, `pub.configCommits`) nunca se pinta. Se corrige en la misma tarea (mismo DTO, mismo defecto). `Archive` también se descarta, pero ninguna pantalla lo usa: se deja. No hay otro DTO del panel que proyecte `PublicationProjection` (`gatePublicationDTO` es el único llamante de producción).
- **H-206, causa en `main` (confirmada; mapa de un explorador de solo lectura).**
  - *Nombre y repositorios.* `kickoff.ResolveRoster` (`internal/kickoff/roster.go:14-35`) construye el elenco sellado con `RoleAssignment{Role, GatePolicy}`: `kickoff.yaml` no guarda nombre ni repositorios, y `multirole.ResolveRoster` (`internal/multirole/roster.go:67-76`) devuelve el sellado tal cual. Los repositorios de cada rol están en `axiom.yaml` (`workspace.WorkspaceConfig.Roles map[string]RoleConfig`, `internal/workspace/types.go:36-44` y `:86`), que nadie consulta para el elenco. Por eso `GET /api/roles` da `name: ""` y `repositories: []` y la tarjeta pinta «Todo el repositorio» (`detalle-roles.js:66-68`).
  - *Texto de barrera superada.* `POLICIES.blocking.hint` (`detalle-roles.js:11`) se pinta según la política (`:90`), sin mirar si el rol ya cumple (`role.compliant`).
  - *Tareas diferidas.* `multirole.EvaluateBarrier` (`internal/multirole/barrier.go:153-163`) solo lista las pendientes de los roles con política `deferred` (las que `role barrier` y el botón «Migrar» llevan al acumulativo); las tareas con marcador `[diferida: …]` (H-42/H-45) no se extraen (`ExtractPendingTasks`, `barrier.go:69-81`). `axiom sdd status` las lista en `deferredTasks` (`internal/sddstatus/deferred_tasks.go:58-83`, no exportado). Además `TaskProgressDTO` (`internal/dashboard/types.go:285-290`) no proyecta `RoleTaskProgress.Deferred` (`internal/multirole/types.go:72-78`), de ahí «6/7 tareas» sin decir que la que falta está diferida.
  - *Dónde corregir sin tocar `internal/sddstatus` ni `internal/cli`.* Nombre y repositorios se completan en `kickoff.ResolveRoster`, el punto que ya comparten la CLI (`role list|status|barrier`, `cmd/axiom/main.go:763`, `:815`, `:888`) y el panel (`service.go:598`, `:656`): así `role list` también los muestra. Las diferidas por marcador se añaden en el panel (`roleBarrier`), con el analizador único `multirole.ScanTaskLines` y los planes de `sddstatus.ChangeArtifactPaths` (la regla de `sdd status`); no se tocan `EvaluateBarrier` ni la migración, para no llevar al acumulativo tareas que esperan un despliegue (RF-ARC-20). El estado `pending/closed` de `sdd status` depende de la puerta `integration` y no se proyecta: el panel lista el motivo y la línea.
  - *¿Dónde más pasa?* `governanceRoleAssignments` (`internal/sddstatus/governance_handoff.go:211-221`) y `rosterFromKickoff` (`internal/cli/sdd_gate.go:186-194`) también construyen el elenco sin repositorios, pero no los muestran (fuera de la ficha). `runRoleStatus` y `runRoleBarrier` no imprimen repositorios.
- **La decisión del triaje sigue siendo válida** con lo encontrado.

## Spec viva

RF-WEB-38 proyecta también lo ajeno sin publicar y las órdenes para la terminal (H-207). RF-WEB-03 da el nombre y los repositorios de `axiom.yaml`, las tareas diferidas por marcador y su recuento (H-206).

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Consulta de la Parada Actual del Cambio desde el Detalle del Incremento (RF-WEB-38)

El dashboard DEBE ofrecer una ruta de solo lectura que devuelva la parada que proyecta el status nativo (`nextRecommended == await-gate` y su `gateQuestion`) para un cambio `checkpointed`: puerta, criterios, evidencia, las opciones con sus etiquetas, efectos y tokens tal como las proyecta la `GateQuestion` (fuente única, sin recalcular `nextRecommended` ni reordenar), el digest visto y `publication{remote, branch, prTarget, invocation, state}`. Con `publication.state: foreign_unpublished`, `publication` DEBE llevar también los commits ajenos, los cambios ajenos y la configuración que proyecta el status, y las órdenes para la terminal: publicar este cambio junto con los ajenos (`axiom sdd publish --change <este> --include-change <otro> --cwd <raíz>`) y publicar antes cada cambio ajeno (`axiom sdd publish --change <otro> --cwd <raíz>`); la pantalla DEBE mostrarlas para copiarlas y NO DEBE ejecutarlas. Con `pending` o `code_unpublished`, DEBE llevar los commits de la configuración que la publicación subirá con aviso. DEBE presentar una sola parada a la vez, incluidas las `role-apply:<rol>` de cada rol, sin imponer un orden propio. Cuando no hay parada proyectada, DEBE responder «sin parada».
(Previously: `publication` solo llevaba `remote`, `branch`, `prTarget`, `invocation` y `state`, y la pantalla no podía nombrar los cambios ajenos ni dar la orden con `--include-change`)

#### Scenario: Parada `spec` pendiente

- **DADO** un cambio `checkpointed` cuyo status proyecta `await-gate` con la puerta `spec`
- **CUANDO** el detalle del incremento consulta la parada
- **ENTONCES** la respuesta contiene la puerta `spec`, su digest, sus tres opciones en el orden de la `GateQuestion` y `publication.remote` y `publication.branch`

#### Scenario: Una parada a la vez en multirepo

- **DADO** un cambio multirepo con las puertas `role-apply:backend` y `role-apply:frontend` y el status proyectando solo `role-apply:backend`
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta describe únicamente `role-apply:backend`

#### Scenario: Sin parada proyectada

- **DADO** un cambio sin `gateQuestion` en el status
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta indica «sin parada» y no contiene opciones

#### Scenario: Documentos de otro cambio sin subir

- **DADO** un cambio `c` cuya rama tiene commits sin subir con documentos del cambio `otro` y con `axiom.yaml` (`publication.state: foreign_unpublished`)
- **CUANDO** se consulta la parada
- **ENTONCES** `publication` lleva los commits ajenos, el cambio `otro` y `axiom.yaml`
- **Y** las órdenes `axiom sdd publish --change c --include-change otro --cwd <raíz>` y `axiom sdd publish --change otro --cwd <raíz>`, que la pantalla muestra para copiarlas sin ejecutarlas

### Requirement: Endpoint REST de Estado Multi-Rol y Barrera (RF-WEB-03)

El servidor DEBE responder a `GET /api/roles?change={name}` analizando el desglose de roles del cambio solicitado mediante `internal/multirole`, retornando la lista de roles, sus políticas de compuerta (`blocking`, `deferred`, `optional`), el avance de sus tareas (`tasks.<rol>.md`), el estado de verificación (`verify-report.<rol>.md`) y el dictamen global de la barrera de sincronización (*Satisfied* o *Blocked*). Los roles DEBEN ser el mismo elenco que usa la CLI (`axiom role status` y `axiom role barrier`): el de `kickoff.yaml` cuando el cambio está sellado y, sin sellar, los roles declarados en `design.md` o el rol único de compatibilidad. Cada rol DEBE llevar el nombre y los repositorios que le declara `axiom.yaml` cuando el elenco no los trae, y su avance DEBE contar aparte las tareas con marcador `[diferida: …]`, que no son pendientes. Las tareas diferidas DEBEN incluir, además de las pendientes de los roles `deferred`, las tareas con marcador `[diferida: …]` de los planes del cambio, con su rol, su motivo y su fichero y línea, como las lista `axiom sdd status`. El `barrier_report` del detalle `GET /api/increments/{name}` DEBE evaluarse con ese mismo elenco y los mismos datos.
(Previously: con el elenco sellado los roles salían sin nombre ni repositorios, y las tareas diferidas solo incluían las de los roles `deferred`)

#### Scenario: Consulta de roles y diagnóstico de barrera para un cambio
- **DADO** un cambio sin sellar con roles concurrentes declarados en `design.md`
- **CUANDO** se realiza una petición `GET /api/roles?change={name}`
- **ENTONCES** el servidor retorna código `200 OK`
- **Y** el JSON incluye la evaluación de cada rol y el estado de la barrera de sincronización

#### Scenario: El elenco sellado manda sobre `design.md`
- **DADO** un cambio sellado con los roles `frontend` y `qa` (`blocking`) cuyo `design.md` no declara esos roles
- **Y** los dos con sus tareas cerradas y su informe de verificación `**Estado:** limpio`
- **CUANDO** se pide `GET /api/roles?change={name}` o el detalle `GET /api/increments/{name}`
- **ENTONCES** la barrera evalúa exactamente `frontend` y `qa`, en ese orden, y está satisfecha

#### Scenario: Barrera superada con una tarea diferida
- **DADO** un cambio sellado con los roles `core` y `web` (`blocking`), `axiom.yaml` con los repositorios de `web` y la barrera superada
- **Y** en `tasks.web.md` una tarea cerrada y otra con `[diferida: tras el despliegue]`
- **CUANDO** se pide `GET /api/roles?change={name}`
- **ENTONCES** `web` lleva sus repositorios y su avance cuenta 2 tareas, ninguna pendiente y 1 diferida
- **Y** las tareas diferidas incluyen la de `web` con el motivo «tras el despliegue» y `tasks.web.md:2`
- **Y** la pantalla no dice que `web` deba completar sus tareas para abrir la barrera
```

## Alcance

- `internal/dashboard`: `service_gates.go`, `assets/js/screens/detalle-puerta.js` y sus pruebas (H-207); `role_barrier.go` (nuevo), `service.go`, `contract_dto.go`, `types.go`, `assets/js/screens/detalle-roles.js` y sus pruebas (H-206).
- `internal/kickoff/roster.go` y `internal/multirole/types.go` (H-206), con sus pruebas; `.size-baseline.txt` (baja `types.go`).
- `odd/tasks/panel-publicacion-ajena.md` y, al cerrar, `openspec/specs/local-web-dashboard` (integración de la delta).
- No toca: `internal/sddstatus`, `internal/cli`, `openspec/specs/` salvo `local-web-dashboard`.

## TDD

Modo: desactivado (sin configuración ni petición). RED y GREEN en la CI de la PR (§8.1: sin `go test`, `go build`, `go run` ni `go install` en local). En local: `gofmt -l`, `go vet` de los paquetes tocados, `node --check` de los JS y `bash scripts/deadcode-ratchet.sh`. Revisión a mano de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues` antes de la PR.

Ruta: H-207 inline (causa localizada, unidad acotada); H-206 con un explorador de solo lectura para el mapa (supera el presupuesto de evidencia en línea) y escritura inline.

## Tareas

- [x] **T1 · H-207.** `GatePublicationDTO` lleva `foreignCommits`, `foreignChanges`, `foreignConfig`, `configCommits` y las órdenes compuestas en el servidor; `publicationHtml` las pinta.
  - Arreglo: `gatePublicationDTO(p, change, workspaceRoot)` (`internal/dashboard/service_gates.go`) copia la proyección entera y, ante cambios ajenos, añade `includeInvocation` (`axiom sdd publish --change <este> --include-change <otro> … --cwd "<raíz>"`) y `foreignInvocations` (una orden por cambio ajeno). `includeChangeInvocation` y `changePublishInvocation` son la única fuente de esas órdenes: también las usa `foreignContinuation` (negativa del `POST`). La raíz va con `pathquote.Quote`, como en `service_branch.go`, porque puede llevar espacios. `publicationHtml(pub)` (`detalle-puerta.js`) pinta esas órdenes y ya no compone ninguna sin raíz.
  - Pruebas: `TestGateStopProjectsForeignPublication` (nueva, `server_gates_test.go`: `foreign_unpublished` con dos cambios ajenos y raíz con espacio → lleva commits, cambios, `axiom.yaml` y las dos clases de orden con `--cwd "<raíz>"`, sin push; `pending` lleva `configCommits`); `TestGateUnpublishedRebuiltFromPublicationState` (`gates_assets_test.go`) exige `pub.includeInvocation` y `pub.foreignInvocations` y prohíbe componer `axiom sdd publish --change ${…}` en el navegador; `TestGatePublishPreconditions` sigue valiendo (prefijo `--include-change otro --cwd `).
  - RED: no observado en local (§8.1); con el DTO anterior `publication` no tenía `foreignChanges` ni las órdenes, así que la prueba nueva falla. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/dashboard` y `node --check detalle-puerta.js` limpios.
  - Commit: `2cc9b803f`.
- [x] **T2 · H-206.** «Roles y barrera» con los datos de la CLI (repositorios, texto de barrera superada, tareas diferidas).
  - Arreglo: `kickoff.ResolveRoster` completa, con `withDeclaredRoles`, el nombre y los repositorios de cada rol desde `axiom.yaml` (clave sin distinguir mayúsculas; lo que trae `design.md` se respeta). `roleBarrier` (`internal/dashboard/role_barrier.go`, nuevo) evalúa la barrera como la CLI y añade las tareas con marcador `[diferida: …]` de los planes del cambio con rol, motivo (`multirole.DeferredTask.Reason`, campo nuevo) y `tasks.<rol>.md:<línea>`; lo usan `GetRoleStatus` y `GetIncrementDetail`. El DTO proyecta `tasks.deferred` y `reason` (omitido en las diferidas por política). Los DTO de la barrera pasan de `types.go` a `contract_dto.go` para que `types.go` no crezca (su línea base baja de 1015 a 972). `detalle-roles.js`: un rol bloqueante que cumple dice «Ha completado sus tareas y su verificación: no frena la barrera.», el avance dice «· N diferida(s)» y la lista se titula «Tareas diferidas» con el motivo y la línea.
  - Pruebas: `TestResolveRosterTakesNameAndRepositoriesFromTheConfig` (nueva, `internal/kickoff/roster_test.go`); `TestRoleBarrierListsMarkedDeferredTasks` y `TestTaskFileRole` (nuevas, `increment_roles_test.go`); `TestBarrierDTOContract` (`contract_dto_test.go`: `tasks.deferred` y `reason`); marcadores nuevos en `TestIncrementDetailTabsAndRoutes` (`workflow_assets_test.go`).
  - RED: no observado en local (§8.1); antes el elenco sellado no tenía repositorios, la lista de diferidas salía vacía y el DTO no tenía `deferred` ni `reason`. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/dashboard ./internal/kickoff ./internal/multirole`, `node --check detalle-roles.js` y `bash scripts/deadcode-ratchet.sh` limpios.
  - Commit: `a429ff115`.
- [x] **Cierre.** `axiom archive integrate --odd panel-publicacion-ajena` integra RF-WEB-03 y RF-WEB-38 en `openspec/specs/local-web-dashboard/spec.md` («local-web-dashboard: composed»).

## Verificación en F7.6

- Con dos cambios mezclados, la puerta del panel lista el ajeno, la nota de `axiom.yaml` y propone `--include-change` con `--cwd`.
- «Roles y barrera» de US-5693 muestra los repositorios, el texto de barrera superada y la tarea diferida de qa.

## Candidatos a hallazgo

- Las demás continuaciones del panel que citan `--cwd <raíz>` sin comillas (`service_gates.go`: «publica con `axiom sdd publish --change … --cwd …`» de `codeGateNotCheckpointed` y `codeGatePublishFailed`, y «corrige el motivo con `axiom sdd status …`») no se pueden copiar tal cual con una raíz con espacios, como la de KVP25. Fuera de la ficha (solo se corrigieron las órdenes de lo ajeno).
- La lista de diferidas del panel no proyecta el estado `pending/closed` que da `axiom sdd status` (depende de la puerta `integration` con evidencia `deployment`); el panel lista motivo y línea.
