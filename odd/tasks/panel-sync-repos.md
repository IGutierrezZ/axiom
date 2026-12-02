# ODD: Panel: sincronizar con el remoto todos los repositorios del proyecto (panel-sync-repos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-sync-repos.md`. Espejo Engram: `odd/panel-sync-repos/tasks`.
> Rama: `inc/panel-sync-repos` · worktree `C:\repos\axiom-wt\panel-sync-repos\axiom`.

## Objetivo

Que el widget de la barra lateral del panel (`axiom ui`) se lea bien y cubra todos los repositorios git del proyecto seleccionado (specs y repositorios de cada rol): comprobar el remoto, mostrar lo pendiente y ofrecer Pull cuando hay cambios entrantes y no hay conflicto, para actualizar los repositorios desde la interfaz sin una herramienta git.

## Problema y porqué

- A 248 px de barra lateral, los controles «Auto» y «Comprobar ahora» conservan su ancho y el texto de estado queda aplastado a ~30-40 px: es ilegible (`.sync-box` sin `flex-wrap`).
- Solo se comprueba el repositorio de specs. En multirepo, los repositorios de código quedan fuera y el usuario necesita git aparte.
- Una rama sin upstream se mostraba como 0/0 («al día»), y el pull no comprobaba cambios locales.

## Decisiones

- Lista única de repositorios del proyecto en `internal/workspace`, reutilizada por el panel y por `axiom doctor`; sin duplicados por raíz git (en `monorepo-embedded` sale un solo repositorio).
- Los identificadores de repositorio los genera el servidor; el cliente nunca envía rutas.
- Política de pull: `can_pull = behind>0 && ahead==0 && has_upstream && !detached && !dirty`; el servidor la vuelve a comprobar justo antes de hacer `git pull --ff-only`.
- Endpoints nuevos `GET /api/workspace/repos/sync-status`, `POST /api/workspace/repos/fetch` y `POST /api/workspace/repos/pull`. Se retiran `POST /api/workspace/specs/fetch` y `POST /api/workspace/specs/pull`. Se conserva `GET /api/workspace/specs/sync-status`, que alimenta la caché de Inicio y el aviso de la barra.

## Alcance autorizado

`internal/dashboard/` (servicio, servidor, tipos, assets y pruebas), `internal/workspace/` (lista de repositorios), `internal/cli/doctor_workspace.go` (reutilización), `docs/manual-de-inicio.md`, la spec viva `local-web-dashboard` y este documento.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh`. Suite entera en CI. Sin binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Maqueta del widget: texto en su propia línea y controles en una fila debajo (`.sync-box-stack`, `.sync-actions`), con `white-space: nowrap`. **Ruta:** inline.
- [x] T2 · Backend: lista de repositorios del proyecto, estado por repositorio, fetch paralelo acotado, pull seguro y endpoints `repos/*`; retirada de los de `specs/fetch` y `specs/pull`. **Ruta:** inline.
- [x] T3 · Frontend: una fila por repositorio con Pull solo si `can_pull`, «Comprobar ahora»/Auto globales; Inicio reutiliza el pull; pruebas de assets. **Ruta:** inline.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Comprobación del Remoto al Activar el Panel, con Intervalo, Una Sola Ejecución y Sin Interacción (RF-WEB-49)

El estado de sincronización de los repositorios del proyecto (el de specs y los de cada rol; `GET /api/workspace/repos/sync-status`) NO DEBE ejecutar `git fetch`. El `fetch` DEBE hacerse solo con `POST /api/workspace/repos/fetch` (cuerpo `{"force": bool}`), que lo ejecuta en todos los repositorios, como mucho cada 5 minutos por repositorio y compartiendo el sello del autofetch, salvo con `force`; una sola vez a la vez por repositorio (peticiones concurrentes comparten el resultado), en paralelo con un límite, con un tiempo propio por repositorio y un total por debajo de los 15 s del servidor, y sin interacción (`GIT_TERMINAL_PROMPT=0` y `GCM_INTERACTIVE=never`). Los repositorios se reducen por su git common dir: en `monorepo-embedded` sale uno solo. El fallo de un repositorio NO DEBE ser un error HTTP: viaja en su `fetch_error`. La interfaz DEBE disparar la comprobación al cargar la página y al volver a la pestaña o a la PWA, ofrecer el botón «Comprobar ahora», que se salta el intervalo, y una preferencia «Auto» que desactiva la comprobación automática; el sondeo periódico de 60 s NO DEBE incluir `sync`. En la barra lateral el texto de estado ocupa su propia línea y los controles van debajo, de modo que se lee con el ancho de 248 px.

#### Scenario: Leer el estado no hace fetch
- **DADO** un repositorio con remoto
- **CUANDO** se pide el estado de sincronización de los repositorios
- **ENTONCES** no se ejecuta ningún `git fetch`

#### Scenario: El intervalo de 5 minutos se comparte
- **DADO** una comprobación hecha hace menos de 5 minutos
- **CUANDO** se envía `POST /api/workspace/repos/fetch` sin `force`
- **ENTONCES** no se ejecuta otro `fetch` y la respuesta indica la fecha de la última comprobación de cada repositorio

#### Scenario: «Comprobar ahora» se salta el intervalo
- **DADO** una comprobación hecha hace menos de 5 minutos
- **CUANDO** se envía el `POST` con `{"force": true}`
- **ENTONCES** se ejecuta el `fetch` de cada repositorio

#### Scenario: Peticiones concurrentes hacen un solo fetch
- **DADO** dos peticiones simultáneas al mismo repositorio
- **CUANDO** el servidor las atiende
- **ENTONCES** se ejecuta un único `fetch` y ambas reciben su resultado

#### Scenario: El fetch no pide credenciales
- **DADO** un remoto que exigiría credenciales interactivas
- **CUANDO** se ejecuta la comprobación
- **ENTONCES** el `fetch` falla sin bloquearse y el error se devuelve en el `fetch_error` de ese repositorio

## ADDED Requirements

### Requirement: Pull Seguro de los Repositorios del Proyecto desde el Panel (RF-WEB-55)

El panel DEBE listar un repositorio por fila (specs y cada rol) con su rama, sus commits por detrás y por delante («↓N ↑M» o «al día») y, en texto, el motivo cuando no se puede comparar o actualizar. Una rama sin rama remota asociada NO DEBE presentarse como «al día». El servidor DEBE calcular `can_pull = behind>0 && ahead==0 && has_upstream && !detached && !dirty` y la interfaz DEBE ofrecer Pull por fila solo cuando es cierto. `POST /api/workspace/repos/pull` (cuerpo `{"id": string}`) DEBE resolver el identificador entre los repositorios que el servidor publicó, sin aceptar nunca una ruta del cliente; DEBE volver a comprobar la política con el repositorio bloqueado, de modo que el `fetch` y el `pull` no se solapen, y DEBE ejecutar `git pull --ff-only` sin interacción y con tiempo límite. Un identificador desconocido DEBE responder `404`; un repositorio que no admite el pull, `409` con el motivo.

#### Scenario: Con cambios entrantes y sin conflicto se ofrece y se hace el pull
- **DADO** un repositorio limpio y por detrás de su remoto
- **CUANDO** se pide el estado y después `POST /api/workspace/repos/pull` con su `id`
- **ENTONCES** el estado marca `can_pull` y el pull avanza el repositorio hasta el remoto

#### Scenario: Con cambios locales o divergido no se ofrece ni se acepta el pull
- **DADO** un repositorio por detrás pero con cambios locales sin confirmar, o con commits propios y remotos
- **CUANDO** se pide el estado o se envía el `POST` de pull
- **ENTONCES** `can_pull` es falso con su `blocked_reason` y el `POST` responde `409` sin modificar el repositorio

#### Scenario: Una rama sin rama remota no parece al día
- **DADO** una rama sin upstream
- **CUANDO** se pide el estado
- **ENTONCES** `has_upstream` es falso y `blocked_reason` lo explica

#### Scenario: Un identificador desconocido se rechaza
- **DADO** un `id` que el servidor no publicó, incluida una ruta
- **CUANDO** se envía el `POST` de pull
- **ENTONCES** la respuesta es `404`
```

## Progreso y evidencia

- T1: commit `1f6dfbdfd`. `go test ./internal/dashboard -run TestRemoteCheck|HomeAssets|Assets` correcto.
- T2 (commit `c81c45677`): `workspace.ProjectRepositories` (doctor lo reutiliza), `internal/dashboard/repos_sync.go` (estado, fetch paralelo con sello y singleflight por git common dir, pull `--ff-only` con cerrojo y política releída), rutas `repos/*`; retiradas `specs/fetch` y `specs/pull`. Pruebas con remoto bare real: pull limpio, sucio, divergido, sin upstream, id desconocido (404), sin duplicados. `shell.js` mínimo adaptado a las rutas nuevas hasta T3.
- T3 (commit `a15c0a4f9`): lista `#repo-sync-list` (una fila por repositorio, Pull solo con `can_pull`, motivo en texto), `pullRepo`/`pullSpecs` en `shell.js` (Inicio y aviso reutilizan `pullSpecs`), `describeRepo`/`oldestLastFetch` en `remotecheck.js`. Pruebas de assets y de lógica con Node. Spec viva integrada: RF-WEB-49 modificado y RF-WEB-55 nuevo (`axiom archive integrate --odd panel-sync-repos`).
- `scripts/pre-pr-check.sh`: verde (gofmt, guardas, deadcode). Se ajustó `.deadcode-baseline.txt` (una entrada ajena ya alcanzable).

### Correcciones de la revisión

- Backend (fixup de T2): `WaitDelay` en todas las órdenes git del panel; plazo único de 13 s por petición (fetch total 9 s, pull con 2 s de reserva para refrescar el estado); `TryLock` en pull y fetch, con respuesta 409 «ocupado» en vez de esperar; un fallo al leer `git status` bloquea el pull (fail-closed); aviso de `index.lock` sobrante si un pull se mata por tiempo. Pruebas: ocupado y estado ilegible.
- UI y documentación (fixup de T3): filas de repos sin git o ausentes con su motivo, refresco tras error de red, mensaje y salida del servidor en el fallo del pull, indentación de `index.html`, referencias viejas en `docs/redesign/README.md` y `service.go`.
- `.deadcode-baseline.txt`: se revierte el cambio ajeno (el ratchet pasa sin `--update`).

## Siguiente paso

PR pendiente de abrir; fusionar cuando pasen los checks obligatorios y ejecutar `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-55
    capability: local-web-dashboard
    requirement: Pull Seguro de los Repositorios del Proyecto desde el Panel (RF-WEB-55)
```
