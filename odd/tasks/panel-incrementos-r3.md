# ODD: El panel muestra el paso siguiente real de un cambio multirol (panel-incrementos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-incrementos.md`. Espejo Engram: `odd/panel-incrementos/tasks`.
> Rama: `fix/panel-incrementos` · worktree `C:\repos\axiom-wt\panel-incrementos\axiom`.

Tipo: bug

## Objetivo

Sesión S36 de la ronda 3 de correcciones tras la prueba de migración KVP25. Cierra dos hallazgos ya triados:

- **H-147 (P2, `corregir`).** Con todos los `role-apply` aprobados, el panel sigue diciendo «Esperando a: <roles>» en lugar del paso siguiente real. Parte 2 (P3, `mejorar`): el tablero de Incrementos no se refresca con el sondeo.
- **H-119 (P3, `mejorar`).** Medir primero el coste del listado; actuar sobre la caché o el coste por cambio solo si se nota.

## Problema y porqué

- `inspectIncrement` marca un rol como pendiente si le falta `verify-report.<rol>.md` con `verdict: pass`, aunque su compuerta `role-apply:<rol>` esté aprobada. La verificación por rol es informativa (`sdd-independent-review`) y la spec habilita la verificación global con las `role-apply` aprobadas, sin informe por rol (`openspec/specs/sdd-role-closure-handoff/spec.md:97`). Resultado: `waiting_roles` sigue encendido y `ready_for_global_verify` apagado.
- Con `nextRecommended: await-gate`, `withNextRecommended` apaga las banderas que proponen avanzar, pero no `waiting_roles` ni `pending_roles`: el cambio sale en el filtro «Esperando roles» y en el filtro por rol mientras lo que espera es una decisión de compuerta.
- El sondeo de 60 s refresca la caché de Inicio (`state.overview.increments`), pero el tablero lee `state.increments`, que solo se carga al arrancar, con «Actualizar» y tras una acción: el tablero se queda con datos viejos.

## Decisiones (triaje, ronda 3)

- H-147: `corregir` P2 (apagar `WaitingRoles` y `PendingRoles` con `await-gate`; no exigir `verify-report.<rol>.md` con la compuerta del rol aprobada). Parte 2 (refresco del tablero): `mejorar` P3.
- H-119: `mejorar` P3, medir primero; el tope de 2 s ya existe (`increment_next.go:12`).

## Alcance autorizado

- `internal/dashboard/increment_next.go`, `internal/dashboard/service.go` (y un fichero nuevo para la evaluación de roles), sus pruebas y `.size-baseline.txt` (solo para bajar entradas).
- Panel: `internal/dashboard/assets/js/shell.js`, `internal/dashboard/assets/js/main.js`, `internal/dashboard/assets/js/screens/incrementos.js` y su prueba de activos.
- Spec viva: RF-WEB-61 y RF-WEB-56 de `local-web-dashboard`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales. Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): el RED y el GREEN se ven en la CI de la PR. En local, `gofmt -l`, `go vet` de los paquetes tocados, `bash scripts/deadcode-ratchet.sh` y `node --test` de las pruebas del panel.

## Entrega

`single-pr`, un commit por tarea, PR abierta a mano. Previsión: unas 250 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` en `38def9153` (incluye S28, PR #503).

### H-147 · `await-gate` y roles en espera

- Causa confirmada: `withNextRecommended` (`internal/dashboard/increment_next.go:58-63`) apaga `PendingSpec`, `ReadyForGlobalVerify` y `ReadyForArchive`, pero no `WaitingRoles` ni `PendingRoles`.
- Consumidores: `statusFlag` ya da prioridad a la compuerta (`assets/js/core/increment.js:72-80`), pero el filtro «Esperando roles» (`screens/incrementos.js:29`) y el filtro por rol (`screens/incrementos.js:109`) leen `waiting_roles` y `pending_roles` sin mirar `nextRecommended`, y `nextCommand` propone `apply` (`core/increment.js:150`).
- Reproducción: prueba nueva en `increment_next_test.go` con dos roles con tareas pendientes y status `await-gate`.

### H-147 · `verify-report.<rol>.md` con `role-apply` aprobada

- Causa confirmada: `inspectIncrement` exige `verify-report.<rol>.md` con `verdict: pass` en todo cambio con más de un rol (`internal/dashboard/service.go:504-514`), antes y con independencia de la compuerta `role-apply:<rol>` (`:517-532`).
- La spec dice lo contrario: con paradas, la verificación global se habilita con las `role-apply` de los roles `blocking` aprobadas (`openspec/specs/sdd-role-closure-handoff/spec.md:97`); la revisión por rol es informativa y su informe usa `**Estado:** limpio`, no `verdict:` (`openspec/specs/sdd-independent-review/spec.md:13`).
- Reproducción: prueba nueva con un kickoff `checkpointed` de dos roles, tareas completas y las dos `role-apply` aprobadas, sin informes por rol: hoy da `waiting_roles` y no `ready_for_global_verify`.
- ¿Dónde más? `internal/multirole/barrier.go:101-136` (barrera de archivo y `GET /api/roles`) también exige `verify-report.<rol>.md` con `verdict: pass` a los roles `blocking`, sin mirar la compuerta: fuera de alcance, va a candidatos.
- Trinquete de tamaños: `service.go` (1697) y `Service.inspectIncrement` (196) están en `.size-baseline.txt`; la evaluación de roles sale a un fichero propio y la línea base baja con ellos.

### H-147 parte 2 · el tablero y el sondeo

- Causa confirmada: el sondeo (`assets/js/shell.js:348-353`) y el regreso a la pestaña (`:358-361`) llaman a `refreshOverview(POLLED_SOURCES)`, que publica en `state.overview.increments` (`core/overview.js:97-115`). El tablero pinta `state.increments` (`screens/incrementos.js:102`), que solo escribe `loadIncrements` (`:415-430`), llamado al arrancar y con «Actualizar» (`main.js:53-69`) y tras una acción. El enlace va en un solo sentido (`core/overview.js:125`).
- Efecto añadido: con el tope de 2 s de H-62, los cambios que no se consultaron en la primera ronda se completan en las siguientes del sondeo, pero el tablero no las veía.
- `GET /api/increments` se comparte entre peticiones simultáneas en el cliente (`core/api.js:62-75`) y en el servidor (`service.go:280-287`): refrescar el tablero en el mismo ciclo no añade una consulta.
- ¿Dónde más? `inbox` (la otra fuente del sondeo) alimenta las insignias y la pantalla de Skills; esta no se revisa aquí.

### H-119 · coste del listado

- El listado ya reutiliza la evaluación de cada carpeta sin cambios (`poll_cache.go`, RF-WEB-56) y limita la consulta del status a 2 s por ronda (`increment_next.go:12-16`, RF-WEB-61).
- Medición (2026-12-11, binario instalado, proyecto sintético en el scratchpad con 20 cambios activos copiados de un cambio archivado de este repositorio): `axiom sdd status --change cNN --json` tarda 303-312 ms por cambio en dos rondas (6,1-6,3 s los 20), y `axiom --version` tarda 368 ms. El coste por proceso lo domina el arranque; la resolución del status (`sddstatus.Resolve`, que el panel ejecuta en proceso, `internal/cli/gates_gateway.go:26-30`) no se distingue de ese ruido.
- Conclusión: con la caché por carpeta, solo los cambios que cambiaron vuelven a resolverse en cada ronda, y el tope de 2 s acota la primera. No se nota un coste que justifique tocar la caché ni el coste por cambio: no se actúa. Lo que sí faltaba es que el tablero recibiera las rondas siguientes, que cubre la parte 2 de H-147.

## Tareas

- [x] T1 · H-147: con `await-gate`, `withNextRecommended` apaga también `WaitingRoles` y `PendingRoles`. Prueba nueva en `increment_next_test.go`. Delta de RF-WEB-61.
  **Ruta:** inline (cambio acotado a un fichero).
  **Commit:** `fe4ddddac`.
  **Evidencia:** `gofmt -l` y `go vet ./internal/dashboard` limpios. Prueba `TestIncrementsAwaitingAGateAreNotWaitingForRoles`: RED y GREEN en la CI de la PR.
- [x] T2 · H-147: un rol con su `role-apply` aprobada no necesita `verify-report.<rol>.md`. La evaluación de roles pendientes sale de `inspectIncrement` a `increment_roles.go`; la línea base de tamaños baja. Prueba nueva con kickoff `checkpointed`.
  **Ruta:** inline.
  **Commit:** `9ff518321`.
  **Evidencia:** `gofmt -l`, `go vet ./internal/dashboard` y `bash scripts/deadcode-ratchet.sh` limpios. `.size-baseline.txt`: `service.go` baja de 1697 a 1645 y sale `Service.inspectIncrement` (144 líneas, bajo el umbral de 150). Pruebas `TestApprovedRoleApplyGatesNeedNoRoleVerifyReport` (RED en `main`) y `TestRoleWithoutApprovedRoleApplyStaysPending` (control): RED y GREEN en la CI.
- [x] T3 · H-147 parte 2: el sondeo y el regreso a la pestaña refrescan también el tablero (`loadIncrements` sin repetir los worktrees desaparecidos, y sin pasar a error si ya había datos). Prueba de activos. Delta de RF-WEB-56.
  **Ruta:** inline.
  **Commit:** `dde11f16c`.
  **Evidencia:** `node --check` de `shell.js`, `main.js` y `screens/incrementos.js`; `node --test internal/dashboard/jstest/*.test.mjs`: 130 de 130 en verde. Prueba `TestPollRefreshesTheIncrementsBoard`: RED y GREEN en la CI. `renderIncrements` conserva el foco al repintar (`screens/incrementos.js:265-269`).
- [x] T4 · H-119: medición registrada en la exploración; sin cambio de código. Cierre con `axiom archive integrate --odd panel-incrementos`.
  **Ruta:** inline.
  **Evidencia:** medición en `## Exploración` › H-119; integración de la spec viva en el commit de cierre.

## Verificación en F7.3

- Con todos los `role-apply` aprobados de un cambio multirol `checkpointed`, sin informes por rol, el panel muestra el paso siguiente real («Verificación global pendiente» o la compuerta que toque), no «Esperando a: <roles>».
- Con una compuerta pendiente, el cambio no aparece en el filtro «Esperando roles».
- Tras aprobar una compuerta desde la CLI, el tablero de Incrementos cambia solo en el siguiente ciclo del sondeo (60 s) o al volver a la pestaña.
- Medir en el workspace real el tiempo de `GET /api/increments` en frío y en caliente; si la primera ronda supera los 2 s, comprobar que el tablero se completa en las siguientes.

## Candidatos a hallazgo

- `internal/multirole/barrier.go:101-136`: la barrera (archivo y `GET /api/roles`) exige a los roles `blocking` un `verify-report.<rol>.md` con `verdict: pass`, sin mirar su `role-apply`; la revisión por rol es informativa y su informe escribe `**Estado:** limpio`, no `verdict:`.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: La atención del panel sigue el status nativo (RF-WEB-61)

El listado de cambios DEBE proyectar el `nextRecommended` del status nativo de cada cambio activo cuando pueda leerlo. Con `await-gate`, el cambio NO DEBE figurar como listo para spec, design, verificación global ni archivo, NI como esperando a roles (sin roles pendientes), y DEBE señalarse la compuerta pendiente. Con otro valor, «Listo para design» DEBE exigir `nextRecommended: design`. Si el status no se puede leer, el listado conserva la inferencia por ficheros. En la inferencia por ficheros de un cambio con paradas, un rol cuya compuerta `role-apply:<rol>` está aprobada y sin tareas pendientes NO DEBE figurar como pendiente aunque no tenga `verify-report.<rol>.md`: la revisión por rol es informativa. La consulta del status nativo de una ronda del listado DEBE tener un límite de tiempo total: agotado, los cambios que faltan conservan la inferencia por ficheros en esa ronda y NO DEBEN guardarse en la caché del listado, de modo que la ronda siguiente los consulte.
(Previously: con `await-gate` el cambio seguía figurando como esperando a roles, y un rol con su `role-apply` aprobada seguía pendiente mientras le faltara `verify-report.<rol>.md` con `verdict: pass`)

#### Scenario: Compuerta spec pendiente
- **DADO** un cambio activo con spec y sin design cuyo status dice `nextRecommended: await-gate` con la compuerta `spec`
- **CUANDO** se abre Inicio
- **ENTONCES** el cambio aparece con «Compuerta spec pendiente» y no con «Listo para design»

#### Scenario: Una compuerta pendiente no deja el cambio esperando a roles
- **DADO** un cambio activo con dos roles con tareas pendientes cuyo status dice `nextRecommended: await-gate`
- **CUANDO** se lista
- **ENTONCES** el cambio no figura como esperando a roles ni tiene roles pendientes
- **Y** señala la compuerta pendiente

#### Scenario: Las `role-apply` aprobadas bastan para la verificación global
- **DADO** un cambio `checkpointed` con dos roles, sus tareas completas y sus dos `role-apply` aprobadas, sin `verify-report.<rol>.md`
- **CUANDO** se lista sin status legible
- **ENTONCES** el cambio no figura como esperando a roles
- **Y** figura como listo para la verificación global

#### Scenario: Límite de tiempo agotado
- **DADO** un proyecto con muchos cambios activos cuyo status tarda más que el límite de la ronda
- **CUANDO** se lista
- **ENTONCES** el listado responde sin esperar al resto, con la inferencia por ficheros en los cambios no consultados
- **Y** la ronda siguiente consulta esos cambios

### Requirement: Sondeo del Panel con Caché y Ejecución Compartida (RF-WEB-56)

El servidor DEBE ejecutar una sola vez a la vez cada fuente del panel (`GET /api/increments`, `GET /api/ecosystem/doctor`, `GET /api/workspace/specs/sync-status` y `GET /api/skills/inbox`) por proyecto: las peticiones simultáneas comparten el resultado. El listado de incrementos DEBE reutilizar la evaluación de cada carpeta de cambio mientras no cambien el mtime de la carpeta ni el nombre, el mtime o el tamaño de sus entradas, y la de cada worktree ODD y la de los cambios pendientes de archivar mientras no cambien las referencias de git, el `index` del worktree ni los documentos de `odd/tasks`, leídos como ficheros: sin cambios, una ronda NO DEBE lanzar procesos `git`. El Doctor NO DEBE formar parte del sondeo periódico de 60 s: la interfaz lo pide al cargar, al entrar en Ecosistema y tras una operación, y el servidor DEBE reutilizar su resultado durante 5 minutos por proyecto salvo con `force=1`, que envían «Volver a diagnosticar» y las operaciones que cambian el estado. El sondeo de 60 s y el regreso a la pestaña o a la PWA DEBEN refrescar también el tablero de Incrementos, no solo Inicio y las insignias; si ese refresco falla y el tablero ya tenía datos, los conserva. Al volver a la pestaña o a la PWA, la interfaz DEBE refrescar las fuentes del sondeo sin esperar al siguiente ciclo.
(Previously: el sondeo refrescaba Inicio y las insignias, pero el tablero de Incrementos solo se recargaba al cargar la página, con «Actualizar» o tras una acción)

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
```
