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

- [ ] T1 — Piloto: `pathsafe.Name` y `pathsafe.LocalPath` con pruebas, paquete de modelos en `.github/codeql/extensions/axiom-pathsafe/`, y `handleIncrementDetail` usando `Name`. Ruta: inline.
- [ ] T2 — Confirmar en la CI de la PR que los 25 resultados de `server.go` (detalle de incremento) desaparecen.
- [ ] T3 — Manejadores de nombres: verificación y migración de incrementos, handoff, skills, dominio de archivo, integraciones del cambio y parada de compuerta. Ruta: inline.
- [ ] T4 — Cuerpos JSON con cambio: marcas, compuertas, handoff, worktree obsoleto, cuerpo de integraciones. Ruta: inline.
- [ ] T5 — Rutas que elige la persona: cambio de proyecto, alta, init, explorador y selector nativo, con `LocalPath`. Ruta: inline.
- [ ] T6 — Nota en `AGENTS.md`, comprobar el recuento final en la CI y cerrar.

## Progreso

- 2026-12-09: documento creado.

## Commits

| Tarea | Commit |
|---|---|
