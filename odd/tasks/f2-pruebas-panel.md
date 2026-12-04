# ODD: Pruebas del JavaScript del panel (f2-pruebas-panel)

## Objetivo

Ejecutar en Node, con `node --test` y sin dependencias npm ni lockfile, la lógica pura de `internal/dashboard/assets/js/core/`, y añadir esa ejecución como un paso más del job de Node que ya existe en la CI de Linux.

## Problema y porqué

- El panel tiene unas 9000 líneas de JavaScript en módulos ES y ninguna prueba que lo ejecute: un error de lógica en un filtro, en el formulario de proyecto o en la presentación del doctor solo se ve a mano.
- Las únicas pruebas son de Go y buscan cadenas en los assets (`assets_*_test.go`); no detectan un fallo de lógica.
- El `package.json` raíz es un esqueleto sin uso que declara `"type": "commonjs"`; con él, Node carga los `.js` del panel como CommonJS y no puede importarlos.

## Revalidación contra `main` (`b99d5ae26`, 2026-12-04)

- `internal/dashboard/assets/` tiene 42 ficheros `.js` (40 en `js/` más `offline.js` y `sw.js`) y 8970 líneas; el diseño hablaba de 39 ficheros y 8422 líneas.
- `core/` tiene 20 módulos. No tocan `document`, `window`, `fetch` ni `localStorage`: `branches`, `ecosystem`, `format`, `increment`, `markdown`, `overview`, `phasemodels`, `projectform`, `settings`, `spec` y `state` (11). `components` sí toca el DOM en `copyText`, `toast` y los diálogos, pero solo dentro de funciones: el módulo se importa sin DOM y sus generadores de HTML son puros, así que también se prueba (12).
- Los módulos importan `api.js` e `icons.js`, que tampoco tocan el DOM al cargarse.
- Node 24 ya está en la CI (`.github/workflows/ci.yml`, job `opencode-v2-contracts`).
- `internal/dashboard/assets.go` embebe `assets/*`, todo lo que cuelga de `assets/`: las pruebas no pueden vivir ahí.
- Matiz al problema: algunas pruebas Go (`assets_branch_test.go`, `platform_assets_test.go`, `knowledge_assets_test.go`, `home_assets_test.go`, `doctor_project_assets_test.go`) ya ejecutan con Node partes de `core/`, copiando los módulos a un directorio temporal como `.mjs`, y se omiten si no hay Node. Siguen como están; las nuevas pruebas cubren los 12 módulos de forma nativa y no dependen de Go. Migrarlas a `node --test` queda fuera de esta PR.
- `node --test` no admite un directorio como argumento: la orden usa el patrón entre comillas, que Node expande igual en bash y en PowerShell.

## Decisiones

- **Carril.** ODD (decisión del usuario en el diseño de la fase 2).
- **Ubicación.** `internal/dashboard/jstest/*.test.mjs`, fuera de `assets/`, de modo que `//go:embed assets/*` no las incluye. Sin ficheros `.go`, el paquete no existe para `go test`.
- **Tipo de módulo.** El `package.json` raíz pasa a `"type": "module"` y su script `test` ejecuta las pruebas del panel; no hay otros `.js` en el repositorio a los que afecte.
- **CI.** Un paso más, «Panel JavaScript tests», en el job `opencode-v2-contracts`, detrás del `setup-node` existente; no un job nuevo.
- **`screens/`.** Fuera de alcance: su lógica se extraerá a funciones puras cuando se toque.

## Alcance autorizado

- Nuevas pruebas `internal/dashboard/jstest/*.test.mjs` de los 12 módulos de `core/`.
- `package.json` raíz: `"type": "module"` y script `test`.
- `.github/workflows/ci.yml`: el paso de las pruebas.
- `AGENTS.md`: la orden para ejecutarlas en local.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `node --test "internal/dashboard/jstest/*.test.mjs"` en verde, una prueba rota a propósito que lo pone en rojo (y se revierte), y `go test ./internal/dashboard -run Asset` para confirmar que el embebido no cambia.

## Entrega

`single-pr`: una PR con un commit por tarea.

## Tareas

- [x] T1 · `package.json` en módulo ES y pruebas de `core/` en `internal/dashboard/jstest/`. Commit `ebe48e78e`.
- [x] T2 · Paso de la CI y orden local en `AGENTS.md`. Commit `55b4ec88e`.

Ruta: T1 y T2, en línea (sin disparador de delegación: lectura acotada a `core/` y escritura de un solo hilo).

## Progreso y evidencia

- `node --test "internal/dashboard/jstest/*.test.mjs"` (y `npm test`) con Node 24.20: 99 pruebas en 12 ficheros, todas en verde, en unos 0,3 s.
- Prueba negativa 1: `shortHash` con `>=` en lugar de `>` no la detectaba ninguna prueba; se añadió el caso de longitud exacta y la mutación pasa a fallar (salida 1). Revertida.
- Prueba negativa 2: `safeHref` admitiendo cualquier esquema hace fallar dos pruebas (salida 1). Revertida.
- `go test ./internal/dashboard -run 'AreServed|Runtime' -count=1`: ok (el embebido y las pruebas Go que ejecutan Node no cambian).
- CI: pendiente de la PR.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr f2-pruebas-panel -Lane odd`.
