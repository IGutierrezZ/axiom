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
- [ ] T3 · Frontend: una fila por repositorio con Pull solo si `can_pull`, «Comprobar ahora»/Auto globales; Inicio reutiliza el pull; pruebas de assets. **Ruta:** inline.

## Spec viva

Pendiente: se redacta al cerrar T3 (modifica RF-WEB-49 de `local-web-dashboard`).

## Progreso y evidencia

- T1: commit `f43b10ef5`. `go test ./internal/dashboard -run TestRemoteCheck|HomeAssets|Assets` correcto.
- T2: `workspace.ProjectRepositories` (doctor lo reutiliza), `internal/dashboard/repos_sync.go` (estado, fetch paralelo con sello y singleflight por git common dir, pull `--ff-only` con cerrojo y política releída), rutas `repos/*`; retiradas `specs/fetch` y `specs/pull`. Pruebas con remoto bare real: pull limpio, sucio, divergido, sin upstream, id desconocido (404), sin duplicados. `shell.js` mínimo adaptado a las rutas nuevas hasta T3.

## Siguiente paso

T3: frontend (una fila por repositorio, Pull solo con can_pull) y spec viva.
