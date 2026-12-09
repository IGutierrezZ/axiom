# ODD: Barrera de rutas del panel reconocida por CodeQL (codeql-barrera-panel)

Rama: `refactor/codeql-barrera-panel` · Worktree: `C:\repos\axiom-wt\codeql-barrera-panel\axiom`
Origen: petición directa tras la PR #462 (alertas `go/path-injection` recurrentes).

## Objetivo

Que CodeQL deje de abrir alertas `go/path-injection` por las entradas del panel local cada vez que se refactoriza, sin desactivar la regla: las entradas del panel pasan por funciones de validación de `internal/pathsafe` y esas funciones se declaran como barrera en un paquete de modelos de `.github/codeql/extensions/`.

## Problema y porqué

- El repositorio usa la configuración por defecto de CodeQL. Hay 173 alertas `go/path-injection` descartadas (falso positivo o «won't fix») y ninguna real; al mover código de sitio se cierran unas y se abren otras en la nueva ubicación (199–201 tras la PR #462).
- SARIF del análisis de `main` 2350616960: los ~154 resultados de la regla nacen en 18 lecturas de `r.URL` o `r.Body` de los manejadores de `internal/dashboard` (panel en `127.0.0.1`), que CodeQL trata como fuente remota.
- Dos clases de entrada: nombres (incremento, cambio, rol, skill, dominio), que ya se validan con `pathsafe.Component` pero como guarda que devuelve `error`, que CodeQL no reconoce; y rutas absolutas que elige la persona (proyecto, carpeta del explorador, raíz de worktree).
- Los cuerpos JSON contaminan la estructura entera: la barrera tiene que producir un valor local que sea el que se use después, no reescribir un campo de la estructura.

## Decisiones

- Modelo por valor devuelto (`barrierModel`, salida `ReturnValue[0]`, tipo `path-injection`), documentado y soportado en Go; se descarta `barrierGuardModel` sobre `Component` porque Go solo admite valores de aceptación booleanos fiables.
- `pathsafe.Name(name) (string, error)` devuelve el nombre validado con `Component`. `pathsafe.Join` también se declara barrera (su resultado queda dentro de la base).
- `pathsafe.LocalPath(p) (string, error)` para rutas que elige la persona: absoluta, sin caracteres nulos y normalizada con `filepath.Clean`. No restringe carpetas: elegir cualquier carpeta propia es la función del panel; la defensa frente a páginas ajenas es la comprobación de `Host`/`Origin` del servidor.
- Piloto primero (un manejador) para confirmar en la CI que el análisis por defecto carga el modelo; después se extiende al resto en la misma PR.

## Alcance autorizado

`internal/pathsafe`, `internal/dashboard` (manejadores y servicios que reciben esas entradas), `.github/codeql/extensions/`, `AGENTS.md` (nota de mantenimiento) y este documento.

## Modo TDD

Inactivo: `axiom.yaml` no lo configura y no se pidió. Comprobaciones funcionales: `go test ./internal/pathsafe` y `go test ./internal/dashboard -run <Test>`; la prueba real del modelo es el análisis CodeQL de la PR.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 400 líneas.

## Tareas

- [x] T1 — Piloto: `pathsafe.Name` con prueba, paquete de modelos en `.github/codeql/extensions/axiom-pathsafe/` (`Name` y `Join`), `Server.panelName` y `handleIncrementDetail` usándolo. Ruta: inline. (`LocalPath` pasó a T5 para entrar con su llamante, por la regla de código muerto.)
- [x] T2 — Comprobar el piloto en la CI de la PR: el análisis Go de la PR cargó el paquete (`generated/extension-pack`, `isCodeQLModelPack: true`, ausente en el de `main`) y no dio resultados. El análisis de PR es incremental (solo las líneas cambiadas), así que no mide la bajada; la medición real es el análisis completo de `main` tras la fusión.
- [x] T3 — Manejadores de nombres con `panelName`: verificación y migración de incrementos, handoff (GET), skills (aprobar y descartar, movidos a `server_skills.go` por el trinquete de tamaños) y dominio de archivo; `pathsafe.Name` en servicio para la parada de compuerta y las integraciones del cambio, que responden con rechazos tipados. Ruta: inline.
- [x] T4 — Cuerpos JSON con cambio: marcas, registro y publicación de compuertas, worktree obsoleto, alta y descarte desde work item (`validWorkItemChange` devuelve el nombre) y handoff (POST). Ruta: inline.
- [x] T5 — Carpetas que elige la persona: `pathsafe.LocalPath` (con prueba y en el modelo) y `panelDir` en el cambio de proyecto, el alta, el init, el explorador y el selector nativo. `ensureHubManager` sustituye el arranque del hub duplicado en `GetProjects` y `AddProject`. Ruta: inline.
- [x] T6 — Nota en `AGENTS.md`, PR verde (#464), fusión (66437bdcf), `done` y recuento en el análisis completo de `main`: resultados Go 153 → 35, `go/path-injection` unos 154 → 30; alertas 199 y 201 cerradas como corregidas, la 200 (`internal/hub/init_repositories.go`) sigue abierta.
- [x] T7 — Residuo trivial que dejó T3: `handleRoles` recoge el cambio con `panelName` y el explicador con `pathsafe.Name` (antes `Component(...) != nil`, guarda que CodeQL no reconoce). Prueba `TestPanelRoutesRejectUnsafeNames`. Ruta: inline.

## Fuera de alcance (residuo previsto)

Entradas que siguen sin barrera y pueden mantener alguna alerta (unos 20 resultados esperados en `main` tras T7, uno de ellos en el cambio de proyecto): `SpecsRepository`, las rutas de `Roles` y `WorktreeRoot` del alta y del init (relativas a la carpeta maestra o vacías por defecto; las valida `hub.ValidateWorktreePrefs` y la validación del plan de `hub.Init`), y los campos de `ResolveStaleWorktree` distintos del cambio.

## Progreso

- 2026-12-09: documento creado.
- 2026-12-09: T1–T5 hechos. Pruebas focalizadas de `internal/pathsafe` e `internal/dashboard` en verde; trinquete de tamaños: `server.go` 1292 → 1246 y `service.go` 1742 → 1736.
- 2026-12-09: T6 cerrado con la medición en `main`. T7 abierto y hecho en una PR de seguimiento (los 10 resultados de `handleRoles` y del explicador).

## Commits

| Tarea | Commit |
|---|---|
| T1 | 3cac0e2aa |
| T3 | 5c3c0d7f2 |
| T4 | 5094fdc55, 28557536d |
| T5 | 9b9ab56de |
| T6 | 21b946431 |
| T7 | 57784fdaf |
