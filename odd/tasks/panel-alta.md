# ODD: alta de proyecto desde el panel (S42)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-alta.md`, en la rama `fix/panel-alta` (worktree `C:\repos\axiom-wt\panel-alta\axiom`, creado desde `origin/main` `e30810074` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/panel-alta/tasks`, proyecto `axiom`.
> Sesión hija S42 de la ronda 4 de correcciones tras la prueba de migración. Hallazgos: H-174 (P2) y H-151b (P3).

Tipo: bug

## Objetivo

Que el alta de 1 clic del panel no registre como monorepo una carpeta que no lo es, y que tras cualquier alta por el panel la barra de repositorios muestre el proyecto nuevo sin recargar.

## Problema y porqué

- El botón «Inicializar proyecto con Axiom (1 clic)» envía solo `path`, y el alta sin topología escribe un `monorepo-embedded`. En una carpeta maestra con repositorios git dentro (un multirepo) o fuera de git, registra un proyecto que hay que deshacer a mano (H-174).
- Tras el alta por el panel, la barra de repositorios conserva el estado de antes del alta («La carpeta no es un repositorio git») hasta recargar: ninguno de los dos flujos de alta avisa del cambio de proyecto (H-151b).

## Alcance autorizado

- `internal/hub` (regla compartida del alta de 1 clic), `internal/dashboard/service_adapters.go` (defensa del servidor), `internal/dashboard/assets/index.html`, `assets/js/screens/inicio.js`, `assets/js/projects.js` y sus pruebas.
- RF-HUB-06 de `multi-project-hub` (spec viva, por la integración de cierre).
- Este documento.
- Fuera de alcance: `axiom init` por CLI (orden deliberada con sus banderas) y los ficheros de la carpeta de la migración.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. RED y GREEN se ven en la CI de la PR.
- `internal/dashboard/service.go`, `server.go` y `types.go` están en su tope del trinquete de tamaños (`.size-baseline.txt`): no crecen. `service.go` lo comparte S41.
- Ningún dato real del proyecto migrado. Un commit por tarea, Conventional Commits, sin atribución de IA. Sin identificadores heredados numéricos nuevos.

## Modo de trabajo

- TDD: desactivado en local (fuente: regla del EDR; sin ejecutor local). Las pruebas que reproducen cada hallazgo van en el commit de su tarea y su resultado se lee en la CI. Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: todas las tareas en línea (unidades pequeñas y entendidas; sin disparador de delegación).
- Entrega: `single-pr`. Previsión ~250 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `e30810074`.

- **H-174 sigue.** El clic envía solo `path` (`internal/dashboard/assets/js/screens/inicio.js:301-308`); el botón está siempre en la tarjeta de bienvenida (`assets/index.html:144`) y `renderInicio` la muestra para cualquier carpeta sin `axiom.yaml` (`inicio.js:253-279`). En el servidor, `InitProject` (`internal/dashboard/service.go:906-935`) pasa la topología vacía y `ValidateInit` la rellena con `monorepo-embedded` (`internal/hub/init_validate.go:77-78`). Ninguna comprobación mira si la carpeta tiene repositorios git dentro o está fuera de git; las dos reglas ya existen en `hub`: `childGitRepositories` (`internal/hub/init_repositories.go:18-34`) y `gitcommon.GitRootFromFiles` (`internal/gitcommon/files.go:57`).
- **Cómo distingue el servidor el alta de 1 clic.** El formulario «Añadir proyecto…» envía siempre `topology` (`assets/js/projects.js:802`, `selectTopology.value || 'monorepo-embedded'`); el de 1 clic no. La defensa se aplica solo a un alta sin topología, en `checkRequest` (`internal/dashboard/service_adapters.go:101-112`), que ya reúne violaciones antes de escribir y no está en la línea base de tamaños.
- **Qué sabe el cliente.** El `WorkspaceDTO` de una carpeta sin configurar lleva `detected_tech` (`service.go:206-220`, `hub.TechDetection` en `internal/hub/types.go:64-79`). Añadir el motivo a `TechDetection` evita hacer crecer `service.go` y `types.go` (en su tope) y deja una sola regla para cliente y servidor.
- **¿Dónde más?** Las pruebas que llaman a `/api/projects/init` sin topología sobre carpetas sin git (`projects_adoption_test.go:49`, `:78`; `server_test.go:206`, `:837`, `:863`, `:888`; `dashboard_test.go:556`) representan el formulario o el 1 clic en un repositorio: pasan a enviar `topology` o a crear el repositorio. `axiom init` por CLI usa el mismo valor por defecto, pero es una orden deliberada con `--topology`; no entra en la decisión.
- **H-151b sigue.** Tras el alta, `inicio.js:305-306` solo llama a `reloadAll()` y el envío del formulario (`projects.js:827-829`) a `loadProjects()` y `onSwitched()`; solo «unirse» llama a `resetProjectData()` (`projects.js:770`). `resetProjectData` (`assets/js/core/overview.js:91-95`) avisa a los oyentes de `onProjectReset`, entre ellos la barra (`assets/js/shell.js:158-165`, `:208`), que olvida su estado y lo vuelve a pedir. ¿Dónde más? El cambio de proyecto (`projects.js:70`) ya lo llama; no hay más flujos que cambien de proyecto.
- **Decisión del triaje válida** («Decisiones del usuario (ronda 4)», resto aceptado en bloque): con repositorios hijos o sin git, el botón se oculta y se manda a «Añadir proyecto…»; el servidor lo rechaza como defensa.

## Tareas

- [x] **T1 · H-174.** Regla `hub.QuickInitProblem` (repositorios git hijos o carpeta fuera de git), expuesta en `TechDetection.QuickInitProblem`; `checkRequest` rechaza con 400 un alta sin topología en esa carpeta; la tarjeta de bienvenida oculta el botón de 1 clic, explica el motivo y ofrece «Añadir proyecto…» con la carpeta ya puesta. Delta MODIFIED de RF-HUB-06. Evidencia: commit de T1; pruebas `internal/hub/quick_init_test.go` (regla y detección) e `internal/dashboard/projects_quick_init_test.go` (400 sin escribir nada en la maestra y fuera de git, sin efecto con topología, `GET /api/workspace` con el motivo, tarjeta y cableado del panel). Las pruebas de alta por formulario envían ya `topology` (`projects_adoption_test.go`, `server_test.go`) y la de extremo a extremo crea el repositorio (`dashboard_test.go`). RED y GREEN, en la CI. `service.go`, `server.go` y `types.go` del panel no crecen.
- [x] **T2 · H-151b.** Los dos flujos de alta llaman a `resetProjectData()` antes de recargar. Evidencia: commit de T2; `TestBothInitFlowsResetTheProjectDataBeforeReloading` (`internal/dashboard/assets_init_reset_test.go`). Sin efecto en la spec (RF-HUB-06 ya pide recargar con el proyecto operativo; la frase sobre olvidar los datos del anterior va en la delta de T1). RED y GREEN, en la CI.
- [x] **T3 · Cierre.** `axiom archive integrate --odd panel-alta` y comprobaciones de entrega. Evidencia: commit de cierre; la integración compone RF-HUB-06 en `openspec/specs/multi-project-hub/spec.md` (sin provisionales); `gofmt -l` limpio, `go vet ./internal/hub ./internal/dashboard` limpio, `bash scripts/deadcode-ratchet.sh` sin funciones nuevas inalcanzables; tamaños revisados a mano (`Detect` 144 < 150; `service.go`, `server.go` y `types.go` del panel sin cambios). Commits: T1 `5ca7d1369`, T2 `b56b8d87b`.

## Criterios de aceptación

- En una carpeta con repositorios git dentro, o fuera de git, el panel no ofrece el alta de 1 clic y dice por qué; «Añadir proyecto…» se abre con la carpeta.
- `POST /api/projects/init` sin topología en esa carpeta responde 400 con la violación y no escribe nada; con topología, el alta sigue igual.
- Tras el alta por el panel (1 clic o formulario), la barra de repositorios se vuelve a pedir sin recargar.

## Spec viva

RF-HUB-06: la tarjeta de bienvenida ofrece el alta de 1 clic solo en una carpeta de un repositorio git sin repositorios git dentro; si no, manda a «Añadir proyecto…», y el servidor rechaza el alta sin topología (H-174).

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Componente UI Selector de Proyectos y Pantalla de Bienvenida (RF-HUB-06)

La interfaz web (SPA) DEBE incorporar:
1. **Selector Desplegable en el Navbar:** Muestra el nombre del proyecto activo actual con un icono de switch. Al desplegarlo, lista los proyectos disponibles con acceso rápido para alternar entre ellos y un botón "+ Añadir Proyecto".
2. **Modal de Registro de Proyecto:** Formulario simple para ingresar la ruta de un repositorio y agregarlo al catálogo, con los campos de preferencias personales de worktree: el modo (`worktree` por defecto, `in_place` o `ask`) y la raíz de worktrees, mostrando el valor por defecto que se aplicará si se deja vacía.
3. **Estado "Zero-Config / Welcome":** Si el proyecto seleccionado o la carpeta donde se lanzó la UI no cuenta con `axiom.yaml`, la UI NO muestra un error 500 ni pantalla en blanco; muestra una tarjeta visual informativa:
   - *"Este repositorio no está gobernado con Axiom aún."*
   - *"Tecnología detectada: [X]."*
   - Botón de acción: *"[ Inicializar Proyecto con Axiom ]"*.

El alta de 1 clic de la tarjeta no pregunta la topología y registra un `monorepo-embedded`, así que la tarjeta SOLO DEBE ofrecerla cuando la carpeta está dentro de un repositorio git y no tiene repositorios git en sus subdirectorios directos. Si no se cumple, la tarjeta DEBE ocultar ese botón, decir el motivo y ofrecer «Añadir proyecto…» con la carpeta ya indicada. Como defensa, `POST /api/projects/init` sin topología sobre esa carpeta DEBE rechazarse con 400 y la violación, sin escribir nada; con topología explícita (el formulario de registro) la regla no se aplica. Tras un alta por la UI, la interfaz DEBE olvidar los datos del proyecto anterior (como al cambiar de proyecto) antes de recargar.
(Previously: el botón de 1 clic se ofrecía en cualquier carpeta sin `axiom.yaml` y registraba un `monorepo-embedded` también en una carpeta maestra con repositorios git dentro o fuera de git)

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
```

## Verificación en F7

- El botón de 1 clic en la carpeta maestra multirepo no aparece y «Añadir proyecto…» se abre con la carpeta; no se da de alta un monorepo.
- Tras el alta por la UI, la barra muestra los repositorios sin recargar.

## Candidatos a hallazgo

(ninguno por ahora)

## Progreso

- 2026-12-12: exploración hecha; documento creado con 3 tareas.
- 2026-12-12: T1, T2 y T3 hechas; pendiente la CI de la PR.

## Siguiente paso

Abrir la PR a mano, esperar con `wait`, fusionar y `done`.
