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
  - Commit: `8a6a613ca`.
- [x] **T3 · Cierre.** Integrar RF-HUB-06 y comprobaciones de entrega. Ruta: inline.
  - `axiom archive integrate --odd panel-proyecto-servido` → RF-HUB-06 compuesto en `openspec/specs/multi-project-hub/spec.md`, sin identificadores provisionales.
  - `go test ./internal/dashboard/ -count=1` → `ok`; `node --test "internal/dashboard/jstest/*.test.mjs"` → 153 de 153; `go vet ./internal/dashboard` y `git diff --check` limpios.
  - `scripts/pre-pr-check.sh`: primera pasada en rojo (`TestProductionSizesDoNotGrow`: `service.go` 1645 → 1646 líneas); se acorta el comentario en `82879fb34`, sin tocar `.size-baseline.txt`, y la segunda pasada queda «todo en verde».
  - Commit: el de cierre.

## Criterios de aceptación

- Con un hub cuyo activo es otro, `GET /api/projects` devuelve el ID del proyecto servido y el fichero del hub no cambia.
- Con la carpeta servida sin registrar, `active_workspace` está vacío.
- Tras `POST /api/projects/switch`, el servido y el activo del hub coinciden, como antes.
- El botón muestra la ruta abreviada solo con nombres repetidos.

## Spec viva

RF-HUB-06: el selector marca el proyecto que el dashboard sirve, no el activo del hub (H-250), y su botón muestra la ruta abreviada con nombres repetidos (H-237).

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Componente UI Selector de Proyectos y Pantalla de Bienvenida (RF-HUB-06)

La interfaz web (SPA) DEBE incorporar:
1. **Selector Desplegable en el Navbar:** Muestra el nombre del proyecto activo actual con un icono de switch. Al desplegarlo, lista los proyectos disponibles con acceso rápido para alternar entre ellos y un botón "+ Añadir Proyecto". El proyecto marcado en la lista DEBE ser el que el dashboard sirve (la carpeta con la que se lanzó o la última elegida en el selector), aunque el hub tenga otro como activo: `active_workspace` de `GET /api/projects` lleva el ID de ese proyecto. Si la carpeta servida no está registrada, `active_workspace` va vacío y no se marca ninguno. Consultar la lista NO DEBE cambiar el proyecto activo del hub. Cuando el nombre mostrado se repite entre los proyectos registrados, el botón del selector DEBE mostrar además la ruta abreviada del proyecto servido, con la misma abreviatura que la lista; con un nombre único NO DEBE mostrarla.
2. **Modal de Registro de Proyecto:** Formulario simple para ingresar la ruta de un repositorio y agregarlo al catálogo, con los campos de preferencias personales de worktree: el modo (`worktree` por defecto, `in_place` o `ask`) y la raíz de worktrees, mostrando el valor por defecto que se aplicará si se deja vacía.
3. **Estado "Zero-Config / Welcome":** Si el proyecto seleccionado o la carpeta donde se lanzó la UI no cuenta con `axiom.yaml`, la UI NO muestra un error 500 ni pantalla en blanco; muestra una tarjeta visual informativa:
   - *"Este repositorio no está gobernado con Axiom aún."*
   - *"Tecnología detectada: [X]."*
   - Botón de acción: *"[ Inicializar Proyecto con Axiom ]"*.

El alta de 1 clic de la tarjeta no pregunta la topología y registra un `monorepo-embedded`, así que la tarjeta SOLO DEBE ofrecerla cuando la carpeta está dentro de un repositorio git y no tiene repositorios git en sus subdirectorios directos. Si no se cumple, la tarjeta DEBE ocultar ese botón, decir el motivo y ofrecer «Añadir proyecto…» con la carpeta ya indicada. Como defensa, `POST /api/projects/init` sin topología sobre esa carpeta DEBE rechazarse con 400 y la violación, sin escribir nada; con topología explícita (el formulario de registro) la regla no se aplica. Tras un alta por la UI, la interfaz DEBE olvidar los datos del proyecto anterior (como al cambiar de proyecto) antes de recargar.
(Previously: la lista marcaba el proyecto activo del hub, que podía no ser el que se veía, y el botón no distinguía proyectos con el mismo nombre)

#### Scenario: Navegación a proyecto no inicializado
- **DADO** que la UI se abre en una carpeta de un repositorio git sin `axiom.yaml` y sin repositorios git dentro
- **CUANDO** carga la página en el navegador
- **ENTONCES** se presenta la pantalla de bienvenida con el botón para inicializar
- **Y** al pulsar el botón, invoca `/api/projects/init` y recarga la UI con el proyecto ya operativo

#### Scenario: Una carpeta con repositorios git dentro no ofrece el alta de 1 clic
- **DADO** que la UI se abre en una carpeta sin `axiom.yaml` con repositorios git en sus subdirectorios, o fuera de cualquier repositorio git
- **CUANDO** carga la página en el navegador
- **ENTONCES** la pantalla de bienvenida no muestra el botón de 1 clic, explica el motivo y ofrece «Añadir proyecto…» con la carpeta indicada
- **Y** `POST /api/projects/init` sin topología sobre esa carpeta responde 400 con la violación y no escribe nada

#### Scenario: El modal de registro pide las preferencias personales
- **DADO** la SPA cargada
- **CUANDO** el usuario abre el modal "+ Añadir Proyecto"
- **ENTONCES** el formulario incluye el selector de modo con `worktree` preseleccionado y el campo de raíz de worktrees con su valor por defecto visible
- **Y** al confirmar, la petición a `/api/projects/add` incluye las preferencias elegidas

#### Scenario: El selector marca el proyecto servido y no el activo del hub
- **DADO** un hub con los proyectos `uno` y `dos`, y `dos` como proyecto activo
- **CUANDO** se abre el dashboard con `axiom ui --path <uno>`
- **ENTONCES** `GET /api/projects` devuelve en `active_workspace` el ID de `uno` y el selector marca `uno`
- **Y** el proyecto activo del hub sigue siendo `dos`

#### Scenario: Una carpeta sin registrar no marca ningún proyecto
- **DADO** un dashboard que sirve una carpeta que no está en el hub, y otro proyecto activo en él
- **CUANDO** el cliente envía `GET /api/projects`
- **ENTONCES** `active_workspace` está vacío y el selector no marca ninguna fila

#### Scenario: El botón distingue dos proyectos con el mismo nombre
- **DADO** dos proyectos registrados con el nombre «Demo App» en carpetas distintas
- **CUANDO** el dashboard sirve uno de ellos
- **ENTONCES** el botón del selector muestra «Demo App» y la ruta abreviada de ese proyecto
- **Y** con un nombre que no se repite, el botón no muestra la ruta
```

## Progreso

- 2026-12-22: exploración hecha; documento creado con 3 tareas.
- 2026-12-22: T1, T2 y T3 hechas. Sin publicar.

## Siguiente paso

Autorización del usuario para publicar: `scripts/axiom-worktree.ps1 pr panel-proyecto-servido -Lane odd`, CI, fusión con merge commit y `done`.
