# panel-proyecto-servido

Tipo: bug

## Objetivo

Que el selector de proyectos del panel marque el proyecto que el panel sirve (H-250) y que su botón aclare cuál es cuando hay nombres repetidos (H-237).

## Problema y porqué

- **H-250.** Con `axiom ui --path <uno>` y `<dos>` activo en el hub, el panel muestra los datos de `<uno>`, pero el selector pone el check en `<dos>`. `GetProjects` (`internal/dashboard/service.go`) rellena `active_workspace` con `hubManager.GetActive()`; el resto del panel usa la raíz del servicio, y las preferencias de worktree ya la buscan en el hub con `activeProjectRecord` (`internal/dashboard/worktree_prefs.go`).
- **H-237.** El botón del selector (`renderProjectBlock`, `internal/dashboard/assets/js/shell.js`) solo pinta nombre, topología y roles. Con dos proyectos homónimos no se sabe cuál está abierto sin desplegar la lista.

## Alcance

- `internal/dashboard/**` y RF-HUB-06 de `openspec/specs/multi-project-hub/spec.md` (por la integración de cierre).

Fuera de alcance: el proyecto activo guardado en el hub, `internal/hub`, el cambio de proyecto desde el selector (`POST /api/projects/switch`), las filas de la lista (H-224) e `incrementExplainer` (S73).

## Decisiones

- `active_workspace` de `GET /api/projects` pasa a ser el ID del registro cuya carpeta es la raíz servida. Consultar la lista no escribe el hub.
- Si la carpeta servida no está en el hub, `active_workspace` queda vacío y no se marca ninguna fila: marcar el activo del hub sería el mismo error.
- La ruta del botón solo aparece con nombres repetidos, en una tercera línea, con la abreviatura `shortPath`; la ruta completa va en `title` y la abreviada también en el nombre accesible.
- Hay nombre repetido si el registro servido comparte nombre con otro, o si otro registro se llama como el nombre que muestra el botón (el de `axiom.yaml`, que puede diferir del guardado en el hub).

## TDD

Modo: activado para este cambio por instrucción del encargo (RED observado antes de GREEN). Ejecutores: `go test ./internal/dashboard/ -count=1 -run <patrón>` y `node --test`.

## Tareas

- [x] **T1 · H-250.** `GetProjects` marca el proyecto servido; confirmar o descartar el rechazo del diagnóstico en `core/overview.js`. Ruta: inline.
  - RED observado: `go test ./internal/dashboard/ -count=1 -run 'TestProjectsMark|TestDoctorReportBelongs'` → 3 fallos: `active_workspace = "demo-app-2", quiero el proyecto servido "demo-app"`; `active_workspace = "demo-app", quiero vacío`; `el panel compara el diagnóstico de …\uno con el proyecto marcado …\dos y lo rechaza`.
  - GREEN observado: `go test ./internal/dashboard/ -count=1 -run 'Project|Prefs|Doctor|Switch|Hub'` → `ok`; `go vet ./internal/dashboard` limpio.
  - Sospecha de `core/overview.js:55-60`: **confirmada**. `isReportForProject` compara la raíz del diagnóstico (la servida) con la ruta del proyecto marcado (la del activo del hub) y publica «El diagnóstico recibido no corresponde al proyecto abierto.». En la primera carga no se ve, porque el diagnóstico se pide antes de tener la lista de proyectos y sin ella se acepta; falla con «Actualizar», al entrar en Ecosistema y tras una operación. Se arregla con el mismo cambio, sin tocar el JS.
  - Commit: `12a4daac1`.
- [x] **T2 · H-237.** Ruta abreviada en el botón con nombres repetidos. Ruta: inline.
  - RED observado: `node --test internal/dashboard/jstest/project-trigger.test.mjs` → `SyntaxError: The requested module '../assets/js/core/projects.js' does not provide an export named 'projectTrigger'`.
  - GREEN observado: `node --test "internal/dashboard/jstest/*.test.mjs"` → 153 pruebas, 153 pasan (5 nuevas; una pinta el botón real con `renderProjectBlock`); `go test ./internal/dashboard/ -count=1 -run 'Asset|Project|Shell|Home|Session|Settings|PWA|Static|Index|Platform'` → `ok`.
  - Comprobación visual en el navegador con los assets del worktree y una API simulada (puerto 47931, dos «Demo App»): el botón muestra `…/uno/Demo App` y el check está en ese proyecto. No se ha compilado ni abierto `axiom ui` real: el banco en vivo con dos proyectos homónimos queda para F7.
- [ ] **T3 · Cierre.** Integrar RF-HUB-06 y comprobaciones de entrega. Ruta: inline.

## Criterios de aceptación

- Con un hub cuyo activo es otro, `GET /api/projects` devuelve el ID del proyecto servido y el fichero del hub no cambia.
- Con la carpeta servida sin registrar, `active_workspace` está vacío.
- Tras `POST /api/projects/switch`, el servido y el activo del hub coinciden, como antes.
- El botón muestra la ruta abreviada solo con nombres repetidos.

## Progreso

- 2026-12-22: exploración hecha; documento creado con 3 tareas.
- 2026-12-22: T1 y T2 hechas.

## Siguiente paso

T3.
