# panel-roles-y-publicacion — El panel usa el elenco sellado, ofrece `--include-change` y recoge los cambios hechos por CLI (H-197, H-186, H-199)

Tipo: bug

Ronda 5 de correcciones (S54). Carril ODD, rama `fix/panel-roles-y-publicacion`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`. Decisiones: `TRIAJE.md` › «Decisiones del usuario (ronda 5)» (H-197 y H-186 `corregir` P2, H-186 solo el texto de la continuación; H-199 `corregir` P3).

## Objetivo

- **H-197.** La barrera de roles del panel (`GET /api/roles` y el `barrier_report` de `GET /api/increments/<cambio>`) evalúa el mismo elenco que la CLI: el de `kickoff.yaml` cuando el cambio está sellado.
- **H-186.** Ante `publication.state: foreign_unpublished`, la continuación del panel (servidor y pantalla de la puerta) ofrece también `axiom sdd publish --change <este> --include-change <otro>`. El botón del panel con la bandera queda fuera.
- **H-199.** El panel recoge un cambio de estado hecho por CLI sin recargar la página: con el sondeo, al volver a la pestaña y al volver al detalle o al tablero desde otra vista dentro de la aplicación, sin refrescar las insignias al cambiar de ruta.

## Exploración

- **H-197, causa en `main` (confirmada).** `GetIncrementDetail` (`internal/dashboard/service.go:595-605`) y `GetRoleStatus` (`:643-662`) obtienen los roles con `multirole.DetectRoles(design.md, cfg)`. La CLI (`role list|status|barrier`, `cmd/axiom/main.go:763`, `:815`, `:888`) usa `resolveCLIRoster` (`:963-970`) = `loadSealedRosterRoles` (`kickoff.Load`, `:976-990`) + `multirole.ResolveRoster` (`internal/multirole/roster.go:67-87`), que da precedencia al elenco sellado. Por eso en US-5693 (sellado `frontend`+`qa`) el panel mostró un `backend` fantasma (detalle) o solo `frontend` (`/api/roles`).
- **Dónde poner el cargador.** `internal/kickoff` ya importa `internal/multirole` (`args.go:10`, `handed_off.go`, `machine.go`) y `internal/workspace` (`args.go:11`), y `multirole` no importa `kickoff` (`roster.go:62-64`). El cargador sube a `kickoff.ResolveRoster(changeDir, designFile, cfg)` y la CLI y el panel lo comparten; `resolveCLIRoster` y `loadSealedRosterRoles` desaparecen (regla de código muerto: sin variantes duplicadas).
- **¿Dónde más pasa?** `DetectRoles` tiene otros dos llamantes de producción: `multirole.ResolveRoster` (la capa sin sellar, correcto) y `kickoff/infer.go:48` (inferencia del retro-sellado de un cambio sin `kickoff.yaml`, correcto: no hay elenco sellado). El listado del tablero (`service.go:457-480`) ya lee `kickoff.Load` primero. No hay más lectores de roles desde `design.md` en el panel.
- **H-186, causa en `main` (confirmada).** `foreignContinuation` (`internal/dashboard/service_gates.go:650-663`) y `publicationHtml` (`internal/dashboard/assets/js/screens/detalle-puerta.js:86-95`) solo proponen publicar antes cada cambio ajeno. `axiom sdd publish` ya propone, en su negativa `foreign_docs_unpublished`, repetir la orden con `--include-change` (`internal/sddpublish/publish_foreign.go:155-190`, `includeInvocation`). `ChangePublishRequest` no lleva `IncludeChanges`, así que el panel solo puede dar el texto (decisión del triaje). El estado (`internal/sddstatus/publication.go`) no lleva texto de continuación propio (solo `foreignChanges`): nada que cambiar fuera del panel, y `internal/sddstatus` está fuera de la ficha.
- **H-199, causa en `main` (confirmada).** El servidor no es la causa: la caché del listado (`poll_cache.go:63-121`, RF-WEB-56) se invalida con cualquier cambio de las entradas de primer nivel de la carpeta del cambio, y `gate record` reescribe `gates.yaml` en esa carpeta; el detalle (`GET /api/increments/<cambio>`) no usa caché. La causa está en la interfaz:
  - el sondeo de 60 s y el regreso a la pestaña (`assets/js/shell.js:350-367`) solo refrescan Inicio, las insignias y el tablero (`main.js:108`, `onPoll`), nunca el detalle abierto;
  - `enterDetail` (`assets/js/screens/detalle.js:266-295`) solo pide el detalle si cambia el incremento, así que volver al mismo desde otra vista pinta el detalle guardado;
  - volver al tablero o a Inicio desde otra vista no pide nada: se ve lo del último sondeo (hasta 60 s de retraso).
  - Misma familia que la segunda viñeta de H-147 (el tablero ya se refresca con el sondeo desde #518).
- **La decisión del triaje sigue siendo válida** con lo encontrado.

## Spec viva

RF-WEB-03 evalúa el elenco sellado (H-197); RF-WEB-56 refresca también el detalle abierto y la vista a la que se vuelve (H-199). H-186 solo alinea el texto del panel con la negativa de `publish` (RF-PUB-04), sin cambiar ningún requisito.

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Endpoint REST de Estado Multi-Rol y Barrera (RF-WEB-03)

El servidor DEBE responder a `GET /api/roles?change={name}` analizando el desglose de roles del cambio solicitado mediante `internal/multirole`, retornando la lista de roles, sus políticas de compuerta (`blocking`, `deferred`, `optional`), el avance de sus tareas (`tasks.<rol>.md`), el estado de verificación (`verify-report.<rol>.md`) y el dictamen global de la barrera de sincronización (*Satisfied* o *Blocked*). Los roles DEBEN ser el mismo elenco que usa la CLI (`axiom role status` y `axiom role barrier`): el de `kickoff.yaml` cuando el cambio está sellado y, sin sellar, los roles declarados en `design.md` o el rol único de compatibilidad. El `barrier_report` del detalle `GET /api/increments/{name}` DEBE evaluarse con ese mismo elenco.
(Previously: los roles se deducían siempre de `design.md`, aunque el cambio tuviera un elenco sellado en `kickoff.yaml`)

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

### Requirement: Sondeo del Panel con Caché y Ejecución Compartida (RF-WEB-56)

El servidor DEBE ejecutar una sola vez a la vez cada fuente del panel (`GET /api/increments`, `GET /api/ecosystem/doctor`, `GET /api/workspace/specs/sync-status` y `GET /api/skills/inbox`) por proyecto: las peticiones simultáneas comparten el resultado. El listado de incrementos DEBE reutilizar la evaluación de cada carpeta de cambio mientras no cambien el mtime de la carpeta ni el nombre, el mtime o el tamaño de sus entradas, y la de cada worktree ODD y la de los cambios pendientes de archivar mientras no cambien las referencias de git, el `index` del worktree ni los documentos de `odd/tasks`, leídos como ficheros: sin cambios, una ronda NO DEBE lanzar procesos `git`. El Doctor NO DEBE formar parte del sondeo periódico de 60 s: la interfaz lo pide al cargar, al entrar en Ecosistema y tras una operación, y el servidor DEBE reutilizar su resultado durante 5 minutos por proyecto salvo con `force=1`, que envían «Volver a diagnosticar» y las operaciones que cambian el estado. El sondeo de 60 s y el regreso a la pestaña o a la PWA DEBEN refrescar también el tablero de Incrementos, no solo Inicio y las insignias; si ese refresco falla y el tablero ya tenía datos, los conserva. Al volver a la pestaña o a la PWA, la interfaz DEBE refrescar las fuentes del sondeo sin esperar al siguiente ciclo. El sondeo, el regreso a la pestaña o a la PWA y la vuelta al detalle de un incremento desde otra vista de la aplicación DEBEN refrescar también ese detalle, en silencio: solo se repinta si el servidor devuelve otro detalle, no mientras la persona escribe en un campo del detalle, y un fallo conserva lo que se veía. Volver al tablero desde otra vista DEBE refrescarlo como el sondeo; las insignias de la barra lateral no se refrescan al cambiar de ruta.
(Previously: el sondeo y el regreso a la pestaña no refrescaban el detalle abierto, y volver a una vista dentro de la aplicación pintaba lo que había, de modo que un cambio hecho por CLI no se veía hasta recargar la página)

#### Scenario: La segunda ronda sin cambios no lanza git
- **DADO** un proyecto con un worktree ODD registrado y cambios archivados
- **CUANDO** se pide el listado de incrementos dos veces sin cambios entre medias
- **ENTONCES** la segunda petición no lanza ningún proceso `git`

#### Scenario: Peticiones simultáneas comparten una ejecución
- **DADO** N peticiones simultáneas de la misma fuente y el mismo proyecto
- **CUANDO** el servidor las atiende
- **ENTONCES** el trabajo se ejecuta una sola vez y todas reciben su resultado

#### Scenario: Un cambio en un fichero invalida su entrada
- **DADO** un listado ya calculado
- **CUANDO** cambia un fichero de un cambio activo o un documento ODD de un worktree
- **ENTONCES** la siguiente petición vuelve a evaluar ese cambio o ese worktree

#### Scenario: El Doctor se reutiliza 5 minutos
- **DADO** un diagnóstico hecho hace menos de 5 minutos en el proyecto abierto
- **CUANDO** se pide `GET /api/ecosystem/doctor` sin `force`
- **ENTONCES** se devuelve el mismo informe sin volver a ejecutar las comprobaciones

#### Scenario: El sondeo refresca el tablero
- **DADO** el tablero de Incrementos abierto y una compuerta aprobada desde la CLI
- **CUANDO** llega el siguiente ciclo del sondeo o se vuelve a la pestaña
- **ENTONCES** el tablero muestra el estado nuevo del cambio sin pulsar «Actualizar»

#### Scenario: El detalle abierto recoge un cambio hecho por CLI
- **DADO** el detalle de un cambio abierto y su compuerta `integration` aprobada desde la CLI
- **CUANDO** llega el siguiente ciclo del sondeo, se vuelve a la pestaña o se vuelve a ese detalle desde otra vista de la aplicación
- **ENTONCES** la cabecera y la puerta muestran el estado nuevo sin recargar la página
- **Y** si la persona está escribiendo en un campo del detalle, no se repinta hasta el siguiente refresco
```

## Alcance

- `internal/kickoff` (cargador del elenco sellado), `cmd/axiom/main.go` (la CLI usa el cargador compartido).
- `internal/dashboard`: `service.go`, `service_gates.go`, `assets/js/main.js`, `assets/js/screens/detalle.js`, `assets/js/screens/detalle-puerta.js` y sus pruebas.
- `odd/tasks/panel-roles-y-publicacion.md` y, al cerrar, `openspec/specs/local-web-dashboard` (integración de la delta).
- No toca: `internal/sddstatus`, `internal/sddpublish`, `internal/integrations`.

## TDD

Modo: desactivado (sin configuración ni petición). RED y GREEN en la CI de la PR (§8.1: sin `go test`, `go build`, `go run` ni `go install` en local). En local: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`. Ruta: inline en todas las tareas (unidades acotadas y causa localizada; ningún disparador de delegación).

## Tareas

- [x] **T1 · H-197.** `kickoff.ResolveRoster` (kickoff sellado + `multirole.ResolveRoster`) sustituye a `resolveCLIRoster`/`loadSealedRosterRoles` de la CLI, y el panel lo usa en `GetIncrementDetail` y `GetRoleStatus`.
  - Arreglo: `internal/kickoff/roster.go` (nuevo); `cmd/axiom/main.go` llama a `kickoff.ResolveRoster` en `role list|status|barrier` y pierde los dos ayudantes (la línea base de tamaños de `main.go` baja de 1899 a 1864); `internal/dashboard/service.go` lo usa en el detalle y en `GetRoleStatus` (ninguna función crece).
  - Pruebas: `TestRoleBarrierUsesTheSealedRoster` (`internal/dashboard/increment_roles_test.go`: sellado `core`+`web`, `design.md` sin roles, tareas cerradas e informes `**Estado:** limpio` → `GET /api/roles` y `barrier_report` evalúan `core,web` y la barrera está satisfecha); `TestResolveRosterPrefersTheSealedRoster` (`internal/kickoff/roster_test.go`: sin sellar no sale del kickoff; sellado manda y deja el conflicto con `design.md` a la vista).
  - RED: no observado en local (§8.1); con el código anterior `DetectRoles` daba el único rol de compatibilidad `core`, así que la prueba del panel falla. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/kickoff ./internal/dashboard ./cmd/axiom` y `bash scripts/deadcode-ratchet.sh` limpios.
  - Commit: `5ec76da90`.
- [x] **T2 · H-186.** `foreignContinuation` y `publicationHtml` ofrecen también `axiom sdd publish --change <este> --include-change <otro> …`.
  - Arreglo: `foreignContinuation(publication, change, workspaceRoot)` (`internal/dashboard/service_gates.go`) propone primero publicarlos juntos con `--include-change` (y `--cwd`) y después publicar antes cada cambio ajeno, como `foreignDocsUnpublished` de `axiom sdd publish`; `publicationHtml(pub, change)` (`detalle-puerta.js`) añade la orden para la terminal. El panel sigue sin publicar con la bandera (decisión del triaje).
  - Pruebas: `TestGatePublishPreconditions` amplía su caso `foreign_unpublished` (`server_gates_test.go`: la continuación lleva `axiom sdd publish --change c --include-change otro --cwd` y `axiom sdd publish --change otro --cwd`); `TestGateUnpublishedRebuiltFromPublicationState` (`gates_assets_test.go`) exige la orden en el JS.
  - RED: no observado en local (§8.1); el texto anterior no contenía `--include-change`. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/dashboard` y `node --check` del JS limpios.
  - Commit: `99b038ffb`.
- [x] **T3 · H-199.** El sondeo, el regreso a la pestaña y la vuelta a una vista refrescan el detalle abierto (en silencio, sin repintar si no cambió ni mientras se escribe) y, al volver a Inicio o al tablero, sus fuentes.
  - Arreglo: `pollDetail` y `editingDetail` (`assets/js/screens/detalle.js`): piden el detalle, repintan solo si cambió y nadie escribe en el detalle (foco en un campo o un campo con texto distinto del inicial), y un fallo conserva lo que se veía; `enterDetail(route, { refresh })` lo usa al volver al mismo incremento desde otra vista. `main.js`: `pollViews` (el `onPoll` del sondeo y del regreso a la pestaña) refresca el tablero y el detalle abierto; `showView` refresca el detalle al volver a él y, al volver al tablero, `loadIncrements({ poll: true })`. Cambiar de pestaña dentro del mismo incremento no pide nada.
  - Corrección tras la CI (`Go Tests (rest)`): la primera versión llamaba a `refreshOverview(POLLED_SOURCES)` desde `showView` al volver a Inicio o al tablero, y `TestSidebarBadgesAreAccessibleAndCached` (`home_assets_test.go:166`) protege que las insignias no se refresquen al cambiar de ruta. Por indicación de la coordinadora se mantiene esa decisión: `showView` solo refresca el detalle y el tablero; Inicio y las insignias siguen con el sondeo y el regreso a la pestaña. La delta de RF-WEB-56 se ajusta igual.
  - Pruebas: `TestPanelPicksUpCLIChangesWithoutReload` (nueva) y `TestPollRefreshesTheIncrementsBoard` (adaptada a `onPoll: pollViews`), en `internal/dashboard/board_poll_assets_test.go`.
  - RED: no observado en local (§8.1); el JS anterior no tenía `pollViews` ni `pollDetail`. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/dashboard` y `node --check` de `main.js` y `detalle.js` limpios.
  - Commit: `f3846721c`.
- [x] **Cierre.** `axiom archive integrate --odd panel-roles-y-publicacion` integra RF-WEB-03 y RF-WEB-56 en `openspec/specs/local-web-dashboard/spec.md` («local-web-dashboard: composed»).

## Verificación en F7.5

- La pestaña «Roles y barrera» de US-5693 muestra `frontend` y `qa` y la barrera satisfecha (`GET /api/roles` y el detalle coinciden).
- Con el detalle abierto, tras `gate record` por CLI, el panel lo recoge sin recargar (al siguiente sondeo, al volver a la pestaña o al volver al detalle desde Inicio).
- Con dos cambios mezclados (`foreign_unpublished`), la puerta del panel propone `--include-change`.

## Candidatos a hallazgo

- Ninguno por ahora.
