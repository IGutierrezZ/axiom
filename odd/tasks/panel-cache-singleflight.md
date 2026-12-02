# ODD: Panel: sondeo con caché y una sola ejecución compartida (panel-cache-singleflight)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-cache-singleflight.md`. Espejo Engram: `odd/panel-cache-singleflight/tasks`.
> Rama: `inc/panel-cache-singleflight` · worktree `C:\repos\axiom-wt\panel-cache-singleflight\axiom`.

## Objetivo

Que el sondeo del panel (`axiom ui`) escale con el número de pestañas y de cambios: acción F1-2 de la auditoría de producción (hallazgo A-01, parte restante), diseño aprobado con la opción (b) (Engram `auditoria-produccion/fase1-diseno`).

## Problema y porqué

- Cada pestaña visible pide `increments`, `doctor` e `inbox` cada 60 s (`assets/js/shell.js`, `core/overview.js`); `sync` ya no se sondea desde F0-5. El servidor no tiene caché ni agrupa peticiones simultáneas.
- `GetIncrements` reevalúa todas las carpetas archivadas en cada ronda y lanza entre 6 y 7 procesos `git` por worktree ODD (`internal/branch/engine/odd_worktrees.go`) y entre 3 y 4 para los pendientes de archivar (`pending.go`).
- El doctor arranca el MCP de Engram en cada llamada (`internal/cli/doctor.go`, `checkEngramReachable`): una vez por minuto y pestaña.

## Decisiones

- **Ejecución compartida:** tipo genérico mínimo propio en `internal/dashboard` (sin dependencia nueva). Clave: fuente + raíz del proyecto. Aplica a `increments`, `doctor`, `sync` e `inbox`. Un pánico de la ejecución no deja a los que esperan con un resultado vacío: reciben un error.
- **Carpetas de cambios (activos y archivados):** caché de `inspectIncrement` por ruta con clave nombre + tipo + huella de la carpeta (mtime de la carpeta y nombre, tipo, mtime y tamaño de cada entrada de primer nivel). `inspectIncrement` solo lee ficheros de primer nivel y la existencia de `specs/`, cuyo mtime entra en la huella. En régimen estable solo se hacen `stat` y `ReadDir`.
- **Worktrees ODD:** caché en el motor (`engine.ListingCache`, inyectada con `WithListingCache`; la CLI y la TUI no la usan). Clave leída de ficheros, sin procesos: contenido de `HEAD` del worktree y de la rama a la que apunta, referencias sueltas de las bases candidatas, sello de `packed-refs`, sello del `index` del worktree y huella de `odd/tasks`. Con reftable (`<common dir>/reftable`) no hay caché. Solo se guardan las evaluaciones correctas.
- **Pendientes de archivar:** la misma caché, con clave en la raíz, el planning home, la rama de integración y las referencias de las bases. El árbol de un commit no cambia, así que la base resuelta basta. Solo se guarda un resultado evaluado y sin avisos.
- **Límite conocido:** un cambio sin preparar en un fichero ajeno a `odd/tasks` que no toque el `index` no invalida la marca «integrado» de un worktree ODD hasta que cambie la clave. Es un aviso informativo; lo acepta el diseño aprobado, que fija la clave.
- **Doctor:** sale del sondeo de 60 s. Se pide al cargar, al entrar en Ecosistema y tras las operaciones; el resultado se reutiliza 5 minutos por proyecto. `GET /api/ecosystem/doctor?force=1` (botón «Volver a diagnosticar», tras un remedio o un sync) se salta la caché. La sonda de Engram corre dentro del doctor, así que sin forzar corre como mucho una vez cada 5 minutos. Los remedios y la sincronización vacían la caché en el servidor.
- **Cliente:** el sondeo de 60 s queda en `increments` e `inbox`; al volver a la pestaña se refrescan sin esperar al siguiente ciclo (mismo disparador `visibilitychange` que la comprobación del remoto de F0-5).

## Alcance autorizado

`internal/dashboard/` (servicio, servidor, assets y pruebas), `internal/branch/engine/` (caché del listado y pruebas), la spec viva `local-web-dashboard` y este documento.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados, `node --check` en los JS tocados y `scripts/pre-pr-check.sh`. Suite entera en CI. Sin binarios sueltos (Cortex). El `git` falso que cuenta procesos es `gitcommon.Observe`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 700 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Ejecución compartida (`flight`) para `increments`, `sync`, `inbox` y `doctor`, y caché de carpetas de cambios por huella. Pruebas: N peticiones simultáneas ejecutan el trabajo una vez; cambiar un fichero de un cambio invalida su entrada. **Ruta:** inline.
- [x] T2 · Caché del motor para worktrees ODD y pendientes de archivar con claves leídas de ficheros. Pruebas con `gitcommon.Observe`: la segunda ronda sin cambios lanza 0 procesos; un documento ODD cambiado invalida su worktree. **Ruta:** inline.
- [x] T3 · Doctor con caché de 5 minutos por proyecto, `?force=1` y vaciado tras remedios y sync. Prueba: no se repite antes de 5 minutos salvo que se fuerce. **Ruta:** inline.
- [x] T4 · Cliente: doctor fuera del sondeo, refresco al volver a la pestaña, forzar al diagnosticar y tras operaciones; pruebas de assets; spec viva integrada. **Ruta:** inline.

## Criterios de aceptación

- La segunda ronda de `GET /api/increments` sin cambios no lanza ningún proceso `git`.
- N peticiones simultáneas de una misma fuente y proyecto ejecutan el trabajo una sola vez.
- Cambiar un fichero de un cambio activo invalida su entrada.
- El doctor no se repite antes de 5 minutos salvo con `force`.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Sondeo del Panel con Caché y Ejecución Compartida (RF-WEB-56)

El servidor DEBE ejecutar una sola vez a la vez cada fuente del panel (`GET /api/increments`, `GET /api/ecosystem/doctor`, `GET /api/workspace/specs/sync-status` y `GET /api/skills/inbox`) por proyecto: las peticiones simultáneas comparten el resultado. El listado de incrementos DEBE reutilizar la evaluación de cada carpeta de cambio mientras no cambien el mtime de la carpeta ni el nombre, el mtime o el tamaño de sus entradas, y la de cada worktree ODD y la de los cambios pendientes de archivar mientras no cambien las referencias de git, el `index` del worktree ni los documentos de `odd/tasks`, leídos como ficheros: sin cambios, una ronda NO DEBE lanzar procesos `git`. El Doctor NO DEBE formar parte del sondeo periódico de 60 s: la interfaz lo pide al cargar, al entrar en Ecosistema y tras una operación, y el servidor DEBE reutilizar su resultado durante 5 minutos por proyecto salvo con `force=1`, que envían «Volver a diagnosticar» y las operaciones que cambian el estado. Al volver a la pestaña o a la PWA, la interfaz DEBE refrescar las fuentes del sondeo sin esperar al siguiente ciclo.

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
```

## Progreso y evidencia

- T1 (commit `29c9923c1`): `flight[T]` y `inspectionCache` en `internal/dashboard/poll_cache.go`; `GetIncrements`, `GetSpecsSyncStatus` (sin cancelar la ejecución compartida) y `GetSkillsInbox` compartidos por raíz. Pruebas `TestFlightRunsTheWorkOnceForSimultaneousCalls`, `TestFlightReportsAnInterruptedRunToTheWaiters`, `TestInspectionCacheReusesAFolderUntilAFileChanges` y `TestIncrementsListingSeesAChangedTasksFile`: ok.
- T2 (commit `1de722d4f`): `engine.ListingCache` (`internal/branch/engine/listing_cache.go`), `WithListingCache`, `cachedODDWorktreeState` y `PendingArchive` con caché; el panel la usa con `listingEngine()`. `TestIncrementsSecondRoundWithoutChangesLaunchesNoGit` (git falso `gitcommon.Observe`): la segunda ronda lanza 0 procesos, cambiar el documento ODD reevalúa, un commit en la integración renueva los pendientes. `TestBaseRefsStampFollowsTheRefFiles` y `TestHeadStampIncludesTheBranchTip`: ok. Pruebas `Pending|ODD|Status` del motor: ok.
- T3 (commit `a3b4d9d7d`): `doctorCache` (`doctor_cache.go`) con generación, `GetDoctorDiagnostics(force)`, `?force=1` en la ruta, vaciado en `RunSync` y `RunDoctorAction`. `TestDoctorIsReusedForFiveMinutesUnlessForced`, `TestDoctorRunOverlappingAClearIsNotKept` y `TestDoctorRouteHonoursForce`: ok.
- T4 (commit `ab4e5dcec`): `POLLED_SOURCES = ['increments', 'inbox']`, `refreshOverview(keys, { force })`, `visibilitychange` en el bloque del sondeo de `shell.js`, Doctor al entrar en Ecosistema y forzado al diagnosticar y tras operaciones. `node --check` de los tres módulos y `TestDoctorLeavesThePollingAndTheTabRefreshes` más las pruebas de assets: ok. Spec viva integrada con `axiom archive integrate --odd panel-cache-singleflight`.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr panel-cache-singleflight -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-56
    capability: local-web-dashboard
    requirement: Sondeo del Panel con Caché y Ejecución Compartida (RF-WEB-56)
```
