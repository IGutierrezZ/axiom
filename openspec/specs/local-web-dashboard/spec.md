# Especificación Viva: Servidor HTTP Local Embebido y Dashboard Web

## Propósito

Definir de forma rigurosa, ejecutable y verificable los requerimientos funcionales y escenarios BDD para el servidor HTTP local en Go, la API REST JSON, los assets frontend embebidos (`//go:embed`) y el subcomando de la CLI `axiom ui` en el runtime de Axiom.

---

## 1. Capacidad: `axiom-local-dashboard-server`

El paquete `internal/dashboard` implementa el servidor HTTP ligero basado en `net/http` que agrega y expone el estado del espacio de trabajo y del ciclo SDD mediante una API REST en formato JSON.

### Requirement: Endpoint REST de Información del Workspace (RF-WEB-01)

El servidor DEBE responder a la ruta `GET /api/workspace` retornando una estructura JSON con los metadatos del espacio de trabajo declarados en `axiom.yaml`: nombre, topología (`monorepo-embedded`, `multirepo`), repositorio canónico de especificaciones, lista de roles con sus rutas y tecnologías, la política de ramas efectiva (`integration_branch` y `branch_prefix`, con los valores por defecto aplicados cuando `axiom.yaml` no declara `git:`), las entradas de `repositories:` y el estado general de validación de la topología. `/api/workspace` es de solo lectura: ninguna ruta del servidor DEBE modificar `axiom.yaml`, salvo `PUT /api/settings` (RF-WEB-19), que es la única vía de escritura de ese fichero (RF-WEB-10). Un fallo de lectura o validación DEBE responder `500` como error interno del panel: el motivo queda en `ui.log` con la referencia del mensaje.
(Previously: el escenario de error exigía que el cuerpo JSON detallara el motivo del fallo de lectura o validación.)

#### Scenario: Retorno exitoso de topología y roles
- **DADO** un espacio de trabajo con un archivo `axiom.yaml` válido
- **CUANDO** un cliente realiza una petición HTTP `GET /api/workspace`
- **ENTONCES** la respuesta tiene código de estado `200 OK`
- **Y** el cuerpo contiene un JSON con `name`, `topology`, `specs_repository` y la lista de roles declarados

#### Scenario: Reporte de error cuando el archivo de configuración es inválido
- **DADO** un espacio de trabajo donde `axiom.yaml` no existe o contiene sintaxis corrupta
- **CUANDO** se invoca `GET /api/workspace`
- **ENTONCES** la respuesta tiene código `500 Internal Server Error`
- **Y** el cuerpo JSON lleva el código `workspace_unreadable` y el mensaje de error interno con su referencia
- **Y** `ui.log` tiene, bajo esa referencia, el motivo del fallo de lectura o validación

#### Scenario: La respuesta incluye la política de ramas efectiva
- **DADO** un `axiom.yaml` con `git.integration_branch: develop` y sin `git.branch_prefix`
- **CUANDO** se invoca `GET /api/workspace`
- **ENTONCES** el JSON informa de `integration_branch` igual a `develop` y `branch_prefix` igual a `feat`

#### Scenario: La respuesta incluye los ajustes por repositorio
- **DADO** un `axiom.yaml` con `repositories: [{path: repo-backend, integration_branch: release}]`
- **CUANDO** se invoca `GET /api/workspace`
- **ENTONCES** el JSON incluye la entrada de `repo-backend` con su rama de integración `release`

#### Scenario: `/api/workspace` sigue siendo de solo lectura
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía `POST`, `PUT`, `PATCH` o `DELETE` a `/api/workspace`
- **ENTONCES** el servidor responde `405 Method Not Allowed`
- **Y** las escrituras de `axiom.yaml` solo existen mediante `PUT /api/settings` (RF-WEB-19)

### Requirement: Endpoints REST de Consulta de Incrementos (RF-WEB-02)

El servidor DEBE responder a `GET /api/increments` listando todos los incrementos encontrados en el sistema de ficheros tanto en `openspec/changes/` (activos) como en `openspec/changes/archive/` (archivados), indicando su identificador, estado (`active` o `archived`), fase SDD deducida, y conteo de tareas completadas/totales.
Asimismo, DEBE responder a `GET /api/increments/{name}` proveyendo el detalle de los artefactos del incremento especificado (`proposal`, `spec`, `design`, `tasks`, `verifyReport`, `archiveReport`).

#### Scenario: Listado consolidado de incrementos activos y archivados
- **DADO** un repositorio con cambios archivados (ej. `inc-01`, `inc-02`, `inc-03`) y un cambio en curso
- **CUANDO** se realiza una petición HTTP `GET /api/increments`
- **ENTONCES** la respuesta tiene código `200 OK`
- **Y** el JSON contiene una lista con todos los incrementos categorizados por su estado y fase

#### Scenario: Consulta de detalle de un incremento existente
- **DADO** un incremento archivado o activo existente en disco
- **CUANDO** se solicita `GET /api/increments/{name}`
- **ENTONCES** se devuelve código `200 OK` con el resumen de sus artefactos y contenido estructurado

#### Scenario: Petición de incremento no existente
- **DADO** un identificador de cambio que no existe en `openspec/changes/` ni en su histórico
- **CUANDO** se solicita `GET /api/increments/cambio-inexistente`
- **ENTONCES** el servidor responde con código `404 Not Found`

---

### Requirement: Endpoint REST de Estado Multi-Rol y Barrera (RF-WEB-03)

El servidor DEBE responder a `GET /api/roles?change={name}` analizando el desglose de roles del cambio solicitado mediante `internal/multirole`, retornando la lista de roles, sus políticas de compuerta (`blocking`, `deferred`, `optional`), el avance de sus tareas (`tasks.<rol>.md`), el estado de verificación (`verify-report.<rol>.md`) y el dictamen global de la barrera de sincronización (*Satisfied* o *Blocked*). Los roles DEBEN ser el mismo elenco que usa la CLI (`axiom role status` y `axiom role barrier`): el de `kickoff.yaml` cuando el cambio está sellado y, sin sellar, los roles declarados en `design.md` o el rol único de compatibilidad. Cada rol DEBE llevar el nombre y los repositorios que le declara `axiom.yaml` cuando el elenco no los trae, y su avance DEBE contar aparte las tareas con marcador `[diferida: …]`, que no son pendientes. Las tareas diferidas DEBEN incluir, además de las pendientes de los roles `deferred`, las tareas con marcador `[diferida: …]` de los planes del cambio, con su rol, su motivo y su fichero y línea, como las lista `axiom sdd status`. El `barrier_report` del detalle `GET /api/increments/{name}` DEBE evaluarse con ese mismo elenco y los mismos datos.
(Previously: con el elenco sellado los roles salían sin nombre ni repositorios, y las tareas diferidas solo incluían las de los roles `deferred`)

En ambos endpoints, las tareas con marcador DEBEN llevar `state` con el mismo estado que `axiom sdd status`: `closed` solo con `integration` aprobada mediante evidencia `deployment`, y `pending` en los demás casos (RF-ARC-20). El panel DEBE mostrar esa distinción. Las tareas pendientes de roles `deferred` sin marcador no llevan ese campo.

#### Scenario: Consulta de roles y diagnóstico de barrera para un cambio
- **DADO** un cambio sin sellar con roles concurrentes declarados en `design.md`
- **CUANDO** se realiza una petición `GET /api/roles?change={name}`
- **ENTONCES** el servidor retorna código `200 OK`
- **Y** el JSON incluye la evaluación de cada rol y el estado de la barrera de sincronización

#### Scenario: El elenco sellado manda sobre `design.md`
- **DADO** un cambio sellado con los roles `frontend` y `qa` (`blocking`) cuyo `design.md` no declara esos roles
- **Y** los dos con sus tareas cerradas y su informe de verificación `**Estado:** limpio`
- **CUANDO** se pide `GET /api/roles?change={name}` o el detalle `GET /api/increments/{name}`
- **ENTONCES** la barrera evalúa exactamente `frontend` y `qa`, en ese orden, y está satisfecha

#### Scenario: Barrera superada con una tarea diferida
- **DADO** un cambio sellado con los roles `core` y `web` (`blocking`), `axiom.yaml` con los repositorios de `web` y la barrera superada
- **Y** en `tasks.web.md` una tarea cerrada y otra con `[diferida: tras el despliegue]`
- **CUANDO** se pide `GET /api/roles?change={name}` o el detalle `GET /api/increments/{name}`
- **ENTONCES** `web` lleva sus repositorios y su avance cuenta 2 tareas, ninguna pendiente y 1 diferida
- **Y** las tareas diferidas incluyen la de `web` con el motivo «tras el despliegue» y `tasks.web.md:2`
- **Y** la tarea muestra `pending` sin evidencia de despliegue y `closed` tras aprobar `integration` con `deployment`
- **Y** la pantalla no dice que `web` deba completar sus tareas para abrir la barrera

---

### Requirement: Endpoint REST de Consulta de Handoffs (RF-WEB-04)

El servidor DEBE responder a `GET /api/handoffs?change={name}` deserializando el archivo `handoff.md` del cambio solicitado mediante `internal/handoff`, proveyendo los metadatos de la transición (fases origen y destino, roles involucrados, timestamp, status) y el contenido de las cinco secciones canónicas.

#### Scenario: Consulta de handoff existente
- **DADO** un cambio con un documento `handoff.md` generado
- **CUANDO** se ejecuta `GET /api/handoffs?change={name}`
- **ENTONCES** el servidor responde `200 OK` con los metadatos y las cinco secciones parseadas

#### Scenario: Consulta de handoff en cambio sin relevo activo
- **DADO** un cambio donde no existe el archivo `handoff.md`
- **CUANDO** se ejecuta `GET /api/handoffs?change={name}`
- **ENTONCES** el servidor responde con código `404 Not Found` y un mensaje JSON informativo

---

### Requirement: Endpoint REST de Catálogo de Skills (RF-WEB-05)

El servidor DEBE responder a `GET /api/skills` escaneando los directorios locales de skills (`skills/` e `internal/assets/skills/`) y retornando la lista de skills disponibles, sus nombres, rutas relativas y una descripción resumida extraída de sus respectivos encabezados `SKILL.md`.

#### Scenario: Listado exitoso de skills del proyecto
- **DADO** un proyecto con skills definidas en `skills/` o `internal/assets/skills/`
- **CUANDO** se solicita `GET /api/skills`
- **ENTONCES** el servidor devuelve `200 OK` con el array de skills detectadas y sus metadatos

---

## 2. Capacidad: `axiom-web-ui-assets`

El paquete `internal/dashboard` incorpora los ficheros estáticos de la interfaz web embebidos directamente en el binario compilado mediante `//go:embed assets/*`, garantizando portabilidad absoluta y cero dependencias de NodeJS o NPM.

### Requirement: Servido de Assets Estáticos Embebidos (RF-WEB-06)

El servidor HTTP DEBE servir los archivos estáticos HTML, CSS y JavaScript desde el sistema de archivos embebido de Go (`embed.FS`). La ruta raíz `/` DEBE entregar el archivo `index.html` con tipo de contenido `text/html; charset=utf-8`, y las rutas asociadas (`/style.css`, `/app.js`) DEBEN servirse con sus respectivos MIME types correctos.

#### Scenario: Carga de la página principal del dashboard
- **DADO** el servidor HTTP de Axiom en ejecución
- **CUANDO** se realiza una petición HTTP `GET /`
- **ENTONCES** el servidor responde con código `200 OK`
- **Y** entrega el documento HTML de la aplicación

#### Scenario: Carga de recursos estáticos CSS y JS
- **DADO** el servidor HTTP en ejecución
- **CUANDO** el cliente solicita `/style.css` o `/app.js`
- **ENTONCES** el servidor responde `200 OK` con las cabeceras `Content-Type: text/css` y `Content-Type: application/javascript` respectivamente

---

### Requirement: Estructura de Navegación y Vistas en la Web UI (RF-WEB-07)

La interfaz web en `index.html` y `app.js` DEBE estructurarse en una experiencia de usuario fluida y reactiva en español que incluya:
1. Encabezado institucional con identidad de Axiom, nombre del workspace y badge de topología.
2. Navegación por pestañas (*tabs*):
   - **Tablero de Incrementos:** vista Kanban o lista con tarjetas interactivas agrupadas por fase SDD y porcentaje de tareas.
   - **Monitor Multi-Rol:** vista de detalle del cambio seleccionado con el estado de cada rol (`blocking` vs `deferred`), tareas y estado de la barrera.
   - **Visor de Handoffs:** renderizado claro de relevos con sus metadatos y acordeón de secciones.
   - **Topología y Salud:** inspección de repositorios asociados y repositorio de especificaciones, sin mostrar la política de ramas (que se consulta y edita en «Ajustes del proyecto»); la tarjeta de Topología de Ecosistema y el selector de proyecto enlazan a esa pantalla.
   - **Ajustes del proyecto:** pantalla de consulta y edición de las claves de `axiom.yaml` (RF-WEB-18), con entrada propia en la navegación.
   - **Integraciones:** pantalla de activación y configuración de los plugins de integración, generada desde su manifiesto (RF-WEB-33), con entrada propia en la navegación.
   - **Catálogo de Skills:** visor de skills disponibles en el proyecto.
3. El detalle del cambio incluye una pestaña «Integraciones» con el work item enlazado, las Tasks por rol, la outbox y los actores (RF-WEB-34).

(Previously: la navegación no incluía «Integraciones» ni el detalle del cambio tenía pestaña de integraciones.)

#### Scenario: Navegación interactiva entre vistas del dashboard
- **DADO** la interfaz web cargada en el navegador
- **CUANDO** el usuario selecciona una pestaña en la barra de navegación
- **ENTONCES** la vista correspondiente se activa dinámicamente sin recargar la página completa
- **Y** los datos se obtienen de los endpoints REST correspondientes

#### Scenario: «Ajustes del proyecto» tiene entrada de navegación y ruta propia
- **DADO** la interfaz cargada
- **CUANDO** el usuario selecciona «Ajustes del proyecto» o abre la ruta por *hash* de esa pantalla
- **ENTONCES** se muestra la pantalla de ajustes sin recargar la página
- **Y** la entrada de navegación aparece marcada como activa

#### Scenario: «Integraciones» tiene entrada de navegación y ruta propia
- **DADO** la interfaz cargada
- **CUANDO** el usuario selecciona «Integraciones» o abre la ruta por *hash* de esa pantalla
- **ENTONCES** se muestra la pantalla de integraciones sin recargar la página
- **Y** la entrada de navegación aparece marcada como activa

#### Scenario: El detalle del cambio ofrece la pestaña «Integraciones»
- **DADO** el detalle de un cambio abierto
- **CUANDO** se recorren sus pestañas
- **ENTONCES** existe la pestaña «Integraciones»

#### Scenario: Topología no muestra la política de ramas
- **DADO** un proyecto que declara `git.integration_branch: develop`
- **CUANDO** el usuario abre Ecosistema (tarjeta de Topología) o el selector de proyecto
- **ENTONCES** ninguna de esas vistas pinta las filas de política de ramas
- **Y** cada una ofrece un enlace a «Ajustes del proyecto»

## 3. Capacidad: `axiom-cli-ui`

El comando `axiom ui` en la CLI de Axiom permite a los desarrolladores iniciar el servidor local y abrir el panel de control de forma desatendida o personalizada.

### Requirement: Subcomando axiom ui y Control del Servidor (RF-WEB-08)

El comando `axiom ui` DEBE iniciar el servidor HTTP en el puerto indicado por `--port` (por defecto `8080`). Si el puerto especificado o por defecto ya está ocupado, el comando DEBE buscar de forma incremental el siguiente puerto libre disponible e informar en consola. Salvo que se indique `--no-browser`, el comando DEBE lanzar automáticamente el navegador predeterminado del sistema operativo con una sesión válida, sin que el código de un solo uso viaje en los argumentos del navegador. Además, DEBE escuchar señales de interrupción (`SIGINT` / `SIGTERM`) para realizar un cierre ordenado (*graceful shutdown*).

Si ya hay un servidor en el puerto, `axiom ui` NO DEBE reutilizarlo por responder a una sonda de vida: DEBE comprobar su identidad con el reto de la sesión del panel, sin enviarle nunca el secreto, y solo abre la ventana cuando el servidor demuestra que comparte el secreto del usuario. Si lo ocupa otra aplicación, o un dashboard que no acepta la sesión del usuario, DEBE fallar con un error que sugiere `--port` y no abrir el navegador.

#### Scenario: Inicio del servidor en puerto por defecto con apertura de navegador
- **DADO** el comando `axiom ui` ejecutado sin parámetros
- **CUANDO** el puerto 8080 está libre
- **ENTONCES** el servidor se inicia en `http://127.0.0.1:8080`
- **Y** se envía la orden de abrir el navegador, y la URL con el código no figura en los argumentos de ningún proceso
- **Y** se muestra en consola el mensaje de inicio y la instrucción para detener con `Ctrl+C`

#### Scenario: Detección y fallback ante puerto ocupado
- **DADO** que el puerto 8080 está en uso por otro proceso
- **CUANDO** el usuario ejecuta `axiom ui`
- **ENTONCES** el sistema detecta la ocupación y se vincula al siguiente puerto libre (ej. `8081`)
- **Y** notifica en consola el puerto final utilizado

#### Scenario: Ejecución en modo headless con --no-browser
- **DADO** el comando ejecutado con la bandera `axiom ui --no-browser`
- **CUANDO** el servidor arranca
- **ENTONCES** el servidor HTTP queda a la escucha normalmente pero NO se invoca el navegador del sistema

#### Scenario: Un servidor ajeno en el puerto no recibe el secreto
- **DADO** un proceso que no es un dashboard de Axiom y atiende el puerto
- **CUANDO** el usuario ejecuta `axiom ui`
- **ENTONCES** el comando no envía ninguna credencial a ese proceso
- **Y** falla con un error que sugiere `--port` y no abre el navegador

### Requirement: Crear un Cambio desde el Dashboard Invoca `ensure` Antes de Escribir (RF-WEB-09)

La creación de un incremento desde el dashboard y con `axiom change create` DEBE ejecutar `axiom branch ensure` para el cambio, con el mismo motor que la CLI, y después escribir con el escritor guardado (RF-BRA-20 de `change-branch-lifecycle`), antes de crear la carpeta del cambio o escribir `proposal.md`, y DEBE escribir los ficheros en la ruta del planning home que devuelve `ensure` (en modo `worktree`, la del worktree del cambio y no la del checkout principal). El escritor guardado se niega fuera de rama aunque se invoque sin `ensure`. La TUI solo lista cambios (RF-WEB-11): no ejecuta `ensure` ni crea incrementos. Si `ensure` devuelve `decision_required` (modo `ask`), el servidor DEBE devolver ese resultado tipado sin escribir nada; la interfaz DEBE presentar la elección (`worktree` o `in_place`) y repetir la creación con la respuesta, que se registra por cambio (RF-BRA-08). Si `ensure` se rechaza por cualquier causa (`dirty_worktree`, `path_too_long`, `invalid_name`, `specs_repo_not_on_integration`, etc.), el servidor DEBE devolver el código tipado y la continuación, sin crear la carpeta del cambio.

#### Scenario: La creación prepara la rama y escribe en el worktree
- **DADO** un proyecto en modo `worktree` y el checkout principal en `main`
- **CUANDO** el cliente solicita crear el incremento `x`
- **ENTONCES** `ensure` crea la rama `feat/x` y su worktree
- **Y** `proposal.md` se escribe en el `openspec/changes/x/` del worktree
- **Y** el checkout principal no contiene `openspec/changes/x/`

#### Scenario: Modo `ask` devuelve la decisión sin escribir
- **DADO** un proyecto en modo `ask` sin respuesta registrada para `x`
- **CUANDO** el cliente solicita crear el incremento `x`
- **ENTONCES** la respuesta contiene `decision_required`
- **Y** no se crea ninguna rama, worktree ni carpeta

#### Scenario: Repetir con la respuesta completa la creación
- **DADO** la respuesta `decision_required` anterior
- **CUANDO** el cliente repite la creación con la elección `in_place`
- **ENTONCES** `ensure` hace checkout de `feat/x` en el repositorio y `proposal.md` se escribe allí
- **Y** una nueva creación de otro cambio `y` en modo `ask` vuelve a devolver `decision_required`

#### Scenario: Un rechazo de `ensure` no deja carpeta
- **DADO** un proyecto en modo `in_place` con el árbol sucio
- **CUANDO** el cliente solicita crear el incremento `x`
- **ENTONCES** la respuesta contiene el código `dirty_worktree` y su continuación
- **Y** no se crea `openspec/changes/x/`

#### Scenario: Multirepo escribe in situ en el repositorio de specs
- **DADO** un multirepo con el repositorio de specs en su rama de integración
- **CUANDO** el cliente solicita crear el incremento `x`
- **ENTONCES** `proposal.md` se escribe en el planning home del repositorio de specs, sin worktree

---

### Requirement: Las Claves de `axiom.yaml` se Editan Solo por `/api/settings`; `/api/workspace` Sigue de Solo Lectura y Toda Escritura Exige Petición Local (RF-WEB-10)

El dashboard NO DEBE editar `axiom.yaml` por ninguna ruta que no sea `PUT /api/settings` (RF-WEB-19), que aplica el catálogo y el escritor de `workspace-topology` (RF-TOP-21 a RF-TOP-23) con validación del documento completo y revisión esperada. Esto incluye el bloque `integrations.<plugin>`: se edita solo por esa ruta. El PAT se guarda y se elimina por sus endpoints propios (RF-WEB-30) en el almacén de secretos del sistema y NUNCA toca `axiom.yaml`. `GET /api/workspace` DEBE seguir siendo de solo lectura: `POST`, `PUT`, `PATCH` y `DELETE` sobre `/api/workspace` DEBEN responder `405`. Las claves de solo lectura del catálogo (incluidas `workspace.topology` y `workspace.specs_repository`) NO DEBEN poder editarse desde el dashboard.

Las preferencias personales editables desde el dashboard son las del hub: modo de trabajo y raíz de worktrees (RF-HUB-07), mediante `worktree-prefs`, y el autofetch del proyecto (RF-HUB-13), mediante `/api/settings/personal` (RF-WEB-20), siempre sobre el proyecto activo y con la validación de RF-HUB-07. Editar las preferencias personales NO DEBE modificar ningún fichero del proyecto. Toda ruta del servidor que escribe, sea `PUT /api/settings`, `PUT /api/settings/personal`, `PUT /api/projects/active/worktree-prefs`, el guardado o la eliminación del PAT, la conexión o el alta con work item, DEBE exigir una petición local (`isLocalRequest`) con `Host` y `Origin` locales (RF-WEB-28) y rechazar cualquier otra con `403` antes de leer el cuerpo o escribir.

(Previously: `integrations.*` no era editable desde el dashboard, el PAT no tenía endpoint y la exigencia de petición local no incluía `Host` ni las rutas de integraciones.)

#### Scenario: `git:` se edita desde Ajustes, no desde Topología
- **DADO** la SPA con un proyecto que declara `git.integration_branch: develop`
- **CUANDO** el usuario abre «Ajustes del proyecto»
- **ENTONCES** `develop` se muestra en un control editable de `git.integration_branch`
- **Y** la vista de topología no ofrece ningún control de edición de `git:` ni `repositories:`

#### Scenario: `/api/workspace` no escribe `axiom.yaml`
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía `POST`, `PUT`, `PATCH` o `DELETE` a `/api/workspace`
- **ENTONCES** el servidor responde `405 Method Not Allowed`
- **Y** `axiom.yaml` no se modifica

#### Scenario: Edición de las preferencias personales
- **DADO** un proyecto registrado y activo
- **CUANDO** el usuario cambia el modo a `ask` desde el dashboard
- **ENTONCES** la preferencia se persiste en `~/.axiom/workspaces.json`
- **Y** `axiom.yaml` y el resto de ficheros del proyecto no se modifican

#### Scenario: Una preferencia inválida se rechaza
- **DADO** un proyecto registrado
- **CUANDO** el cliente intenta guardar el modo `siempre`
- **ENTONCES** el servidor responde con un error `400` en español que lista los modos válidos
- **Y** el hub no se modifica

#### Scenario: El `PUT` de `worktree-prefs` exige petición local
- **DADO** un cliente cuya petición no es local
- **CUANDO** envía `PUT /api/projects/active/worktree-prefs` con un cuerpo válido
- **ENTONCES** el servidor responde `403`
- **Y** el hub no se modifica
- **Y** el `GET` del mismo endpoint sigue respondiendo con normalidad

#### Scenario: Toda escritura nueva exige petición local
- **DADO** un cliente cuya petición no es local
- **CUANDO** envía `PUT /api/settings` o `PUT /api/settings/personal`
- **ENTONCES** el servidor responde `403` sin escribir ni `axiom.yaml` ni el hub

#### Scenario: `integrations.<plugin>` se edita solo por `/api/settings`
- **DADO** un plugin de integración disponible y una petición local
- **CUANDO** el usuario guarda `integrations[<plugin>].enabled` desde «Integraciones»
- **ENTONCES** el cambio viaja por `PUT /api/settings` y se escribe en `axiom.yaml`
- **Y** ninguna otra ruta modifica `axiom.yaml`

#### Scenario: El PAT nunca toca `axiom.yaml`
- **DADO** un PAT guardado por su endpoint propio
- **CUANDO** se compara `axiom.yaml` antes y después
- **ENTONCES** el fichero no cambia

#### Scenario: Las rutas de integraciones que escriben exigen petición local con `Host` y `Origin` locales
- **DADO** un cliente con `Origin` o `Host` ajeno
- **CUANDO** envía el guardado del PAT, la conexión o el alta con work item
- **ENTONCES** el servidor responde `403` sin escribir ni llamar al servicio externo

### Requirement: Los Listados Agregan los Cambios de los Worktrees Registrados (RF-WEB-11)

Los cambios en curso viven en worktrees. El servidor DEBE agregar, a los cambios activos del checkout principal, los cambios activos de los worktrees registrados en el registro local de `axiom branch` (RF-BRA-15) para el proyecto activo en `GET /api/increments`, y DEBE resolver también esos cambios en `GET /api/increments/{name}`, `GET /api/roles?change={name}` y `GET /api/handoffs?change={name}`. Cada incremento listado desde un worktree DEBE indicar la ruta absoluta de su worktree y su rama. Si un mismo cambio activo figura en el checkout principal (por ejemplo, un sumidero acumulativo) y en un worktree, prevalece el del worktree; si figura en el worktree de la rama del cambio y en el de la rama de archivado, prevalece el de la rama de archivado. El dashboard DEBE mostrar los cambios pendientes de archivar (RF-BRA-21 de `change-branch-lifecycle`), es decir, los cambios activos presentes en la rama de integración que aún no se han archivado, con la continuación para archivarlos. El aviso de cambios pendientes de archivar DEBE viajar en la cabecera `X-Axiom-Notes` de la respuesta de `GET /api/increments`; los avisos de este requisito, incluido el de una entrada del registro cuyo worktree ya no existe en disco (que DEBE omitirse sin error), viajan en esa misma cabecera. Los cambios pendientes NO producen ningún error ni bloqueo. Las escrituras del dashboard sobre un cambio que vive en un worktree DEBEN dirigirse a ese worktree.
(Previously: el requisito se apoyaba en un invariante de la rama de integración, eliminado por D17, y los avisos viajaban en el cuerpo de la respuesta)
(Previously: añadía que la pantalla de ciclo de vida de incrementos de la TUI listaba el mismo conjunto de cambios y solo listaba, con un escenario propio.)

#### Scenario: Un cambio de un worktree figura en el listado
- **DADO** un proyecto cuyo checkout principal tiene solo `archive/` bajo `openspec/changes/` y un cambio activo `x` en un worktree registrado
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** el listado incluye `x` como activo con la ruta absoluta de su worktree y su rama

#### Scenario: El detalle de un cambio en worktree se resuelve
- **DADO** el mismo cambio `x` en un worktree registrado
- **CUANDO** se solicita `GET /api/increments/x`
- **ENTONCES** se devuelve `200 OK` con los artefactos del cambio leídos del worktree

#### Scenario: El worktree prevalece sobre el checkout principal
- **DADO** un cambio activo `e2e-cumulative` presente en el checkout principal y en un worktree registrado
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** el cambio aparece una sola vez, con los datos del worktree

#### Scenario: El worktree de la rama de archivado prevalece sobre el de la rama del cambio
- **DADO** el cambio `x` presente en los worktrees de `feat/x` y de `feat/x-archive`, ambos registrados
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** `x` aparece una sola vez, con los datos y la rama del worktree de `feat/x-archive`

#### Scenario: Un worktree desaparecido se omite con aviso
- **DADO** una entrada del registro local cuyo worktree fue borrado del disco
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** la respuesta es `200 OK` sin ese cambio
- **Y** la cabecera `X-Axiom-Notes` incluye un aviso que nombra la ruta ausente

#### Scenario: Un cambio fusionado y sin archivar se muestra como pendiente
- **DADO** un cambio `y` fusionado y presente en la rama de integración, sin archivar
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** el listado marca `y` como pendiente de archivar con la continuación `axiom branch ensure --change y --archive`
- **Y** la cabecera `X-Axiom-Notes` incluye el aviso de cambios pendientes de archivar con el nombre `y`
- **Y** la respuesta es `200 OK`

#### Scenario: Sin cambios pendientes no hay aviso de pendientes
- **DADO** una rama de integración cuyo `changes/` solo contiene `archive/` y los sumideros exentos
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** la cabecera `X-Axiom-Notes` no incluye ningún aviso de cambios pendientes de archivar

#### Scenario: Una escritura sobre un cambio en worktree se dirige al worktree
- **DADO** un cambio `x` en un worktree registrado
- **CUANDO** el cliente crea un handoff para `x` desde el dashboard
- **ENTONCES** `handoff.md` se escribe en la carpeta del cambio del worktree

### Requirement: El Dashboard No Expone el Modo de Revisión de RDD (RF-WEB-12)

El servidor del Dashboard NO DEBE exponer el endpoint `/api/project/review-mode` ni ningún otro de modo de revisión, y la interfaz web NO DEBE incluir el selector `reviewmode.js`. Una petición a esa ruta DEBE responder como ruta inexistente (404). El resto de endpoints del Dashboard NO cambia.

#### Scenario: El endpoint de modo de revisión no existe

- **DADO** el servidor del Dashboard en marcha
- **CUANDO** se solicita `GET /api/project/review-mode`
- **ENTONCES** la respuesta es 404

#### Scenario: La interfaz no carga el selector

- **DADO** los recursos estáticos del Dashboard
- **CUANDO** se listan
- **ENTONCES** no existe `reviewmode.js` ni ninguna referencia a él en las páginas
### Requirement: Endpoint de Agentes del Proyecto Activo (RF-WEB-13)

El servidor DEBE responder a `GET /api/agents` con la lista de agentes del catálogo de Axiom, en el orden del catálogo, y para cada uno: su identificador y nombre, si Axiom lo admite (`supported`, agente seleccionable), si se detecta en el equipo (`detected`, según RF-TUI-04 de `axiom-tui-branding`), si está instalado en el proyecto activo (`installed`), si admite el ámbito workspace (`workspace`) y, cuando no se puede instalar en el proyecto, el motivo en castellano (`reason`). La respuesta DEBE indicar además la raíz del proyecto activo, si esa raíz es un proyecto de Axiom (`project`, tiene en sí misma un marcador de workspace) y si el estado del proyecto registra su lista de agentes (`recorded`). Un agente solo figura como instalado cuando el proyecto ha registrado su lista (`installed_agents` no nulo en `.axiom/state.json` del proyecto) y lo incluye: la lista del estado global no cuenta. La consulta es de solo lectura y NO DEBE ejecutar subprocesos ni escribir ficheros. Si el estado del proyecto no se puede leer, la respuesta DEBE ser `200` con el motivo en `state_error` y ningún agente marcado como instalado.

#### Scenario: Las tres marcas de cada agente

- **DADO** un proyecto activo cuyo estado registra `installed_agents: ["claude-code"]` y un equipo donde se detectan Claude Code y Cursor
- **CUANDO** se solicita `GET /api/agents`
- **ENTONCES** la respuesta es `200` y `recorded` es verdadero
- **Y** `claude-code` figura como admitido, detectado e instalado
- **Y** `cursor` figura como admitido y detectado, pero no instalado

#### Scenario: Un proyecto sin lista registrada no hereda la global

- **DADO** un proyecto activo sin `.axiom/state.json` propio y un estado global con `installed_agents: ["claude-code"]`
- **CUANDO** se solicita `GET /api/agents`
- **ENTONCES** `recorded` es falso y ningún agente figura como instalado

#### Scenario: Un agente sin modo workspace lleva el motivo

- **DADO** el catálogo de agentes
- **CUANDO** se solicita `GET /api/agents`
- **ENTONCES** `github-copilot-cli` figura con `workspace` falso y un `reason` no vacío

### Requirement: Instalar un Agente en el Proyecto Activo desde el Dashboard (RF-WEB-14)

El servidor DEBE exponer `POST /api/agents/install` con un cuerpo `{"agent": "<id>"}` que instala ese único agente en el proyecto activo con el mismo núcleo que `axiom install --scope workspace --agent <id>`, sin depender del directorio actual del proceso. La instalación DEBE añadir el agente a `installed_agents` del estado del proyecto sin quitar los ya registrados. Antes de escribir nada, el servidor DEBE rechazar con `400` y el motivo un agente vacío, desconocido, no seleccionable, sin modo workspace o no detectado en el equipo, y con `409` una petición cuya raíz activa no es un proyecto de Axiom (sin marcador de workspace en ella). Un fallo de la instalación DEBE responder `500` con `success: false`, un `message` que nombra el agente y en `error` el mensaje de error interno con su referencia; la causa real (la orden que falló y por qué) DEBE conservarse en `ui.log` bajo esa referencia. Las instalaciones concurrentes DEBEN ejecutarse de una en una.
(Previously: el `error` del `500` llevaba la causa real en lugar de un mensaje genérico.)

La pantalla Ecosistema DEBE mostrar un bloque «Agentes» con dos marcas por agente, detectado en el equipo e instalado en el proyecto, y un botón «Instalar» en los detectados que no están instalados; en los no detectados DEBE indicar que hay que instalar antes el agente. La lista DEBE omitir los agentes que Axiom no admite y los que no admiten el ámbito workspace, salvo que ya figuren instalados en el proyecto. El bloque DEBE ofrecer «Detectar de nuevo», que vuelve a consultar `GET /api/agents` y repinta solo ese bloque. Antes de llamar a la API de instalación, la interfaz DEBE pedir confirmación explicando que la instalación escribe en el repositorio y, según el agente, en la carpeta de usuario. Tras instalar, la interfaz DEBE refrescar la lista y el diagnóstico del Doctor.

#### Scenario: Instalar un agente lo registra sin pisar los demás

- **DADO** un proyecto activo cuyo estado registra `installed_agents: ["claude-code"]`
- **CUANDO** se envía `POST /api/agents/install` con `{"agent": "cursor"}` y la instalación termina bien
- **ENTONCES** la respuesta es `200` con `success: true`
- **Y** `installed_agents` del proyecto contiene `claude-code` y `cursor`

#### Scenario: Un agente sin modo workspace se rechaza antes de escribir

- **DADO** un proyecto activo
- **CUANDO** se envía `POST /api/agents/install` con `{"agent": "github-copilot-cli"}`
- **ENTONCES** la respuesta es `400` con el motivo
- **Y** no se ejecuta ninguna instalación

#### Scenario: Un agente no detectado se rechaza antes de escribir

- **DADO** un proyecto activo y un equipo donde no se detecta Cursor
- **CUANDO** se envía `POST /api/agents/install` con `{"agent": "cursor"}`
- **ENTONCES** la respuesta es `400` con el motivo
- **Y** no se ejecuta ninguna instalación

#### Scenario: Sin proyecto activo no se instala

- **DADO** el dashboard con una raíz activa sin marcador de workspace
- **CUANDO** se envía `POST /api/agents/install` con un agente válido
- **ENTONCES** la respuesta es `409` y no se ejecuta ninguna instalación

#### Scenario: La interfaz omite los agentes que no se pueden usar en el proyecto

- **DADO** la pantalla Ecosistema con la lista de agentes cargada, donde `qwen-code` no es admitido y `github-copilot-cli` no tiene modo workspace, y ninguno de los dos está instalado en el proyecto
- **CUANDO** se pinta el bloque «Agentes»
- **ENTONCES** ni `qwen-code` ni `github-copilot-cli` figuran en la tabla
- **Y** la tabla no tiene columna «Admitido»

#### Scenario: Un agente ya instalado se sigue mostrando

- **DADO** un proyecto cuyo estado registra un agente que ya no admite el ámbito workspace
- **CUANDO** se pinta el bloque «Agentes»
- **ENTONCES** ese agente figura en la tabla como instalado

#### Scenario: Detectar de nuevo vuelve a consultar los agentes

- **DADO** la pantalla Ecosistema abierta y un agente instalado en el equipo después de cargarla
- **CUANDO** se pulsa «Detectar de nuevo»
- **ENTONCES** la interfaz vuelve a pedir `GET /api/agents` y repinta el bloque «Agentes» con la detección actual

#### Scenario: El fallo de OpenCode conserva la causa en `ui.log`

- **DADO** un equipo donde `opencode --version` no se puede ejecutar
- **CUANDO** se instala OpenCode en el proyecto desde el dashboard
- **ENTONCES** la respuesta es `500` con `success: false` y el mensaje de error interno con su referencia
- **Y** la entrada de `ui.log` con esa referencia nombra la orden `opencode --version` y la causa del fallo

### Requirement: Endpoint de Solo Lectura que Sirve Únicamente `resumen-spec.html` y `resumen-design.html` (RF-WEB-15)

El dashboard DEBE exponer un endpoint de solo lectura (método GET) que sirva el contenido de `resumen-spec.html` o de `resumen-design.html` de un cambio, y ningún otro fichero. El nombre del fichero DEBE validarse contra una lista blanca de exactamente esos dos nombres. El nombre del cambio DEBE rechazarse (error de cliente) cuando contenga `..`, un separador de ruta (`/` o `\`), su forma codificada (por ejemplo `%2e%2e`, `%2f`, `%5c`) o un byte nulo, sin llegar a leer del disco. Un fichero fuera de la lista blanca DEBE rechazarse sin leer del disco. Si el cambio no existe o el fichero no existe, la respuesta DEBE ser 404. Un método distinto de GET DEBE rechazarse.

La respuesta correcta DEBE llevar, fijadas por el propio endpoint:

- `Content-Type: text/html; charset=utf-8`;
- `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'`, con ese valor exacto, porque el propio panel enmarca el explicador en un `iframe` del mismo origen;
- `X-Content-Type-Options: nosniff`.

El endpoint NO DEBE modificar ningún fichero ni estado, y NO DEBE ampliar la lista de ficheros servibles.

#### Scenario: Sirve `resumen-spec.html` con las cabeceras de seguridad

- **DADO** un cambio con `resumen-spec.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 200 con el contenido del fichero
- **Y** `Content-Security-Policy` vale exactamente `default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'`
- **Y** `X-Content-Type-Options` vale `nosniff`
- **Y** `Content-Type` es `text/html; charset=utf-8`

#### Scenario: Sirve `resumen-design.html`

- **DADO** un cambio con `resumen-design.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 200 con el contenido del fichero y las mismas cabeceras

#### Scenario: Cualquier otro fichero se rechaza

- **DADO** un cambio con `spec.md`, `kickoff.yaml` y `proposal.md`
- **CUANDO** se pide al endpoint `spec.md`, `kickoff.yaml`, `proposal.md` o `resumen-tasks.html`
- **ENTONCES** todas las peticiones se rechazan con un error de cliente
- **Y** ninguna devuelve contenido del fichero

#### Scenario: Nombre de cambio con `..` o separadores

- **DADO** un directorio hermano fuera de `openspec/changes/` con un `resumen-spec.html`
- **CUANDO** se pide con el cambio `..`, `../x`, `x/..`, `%2e%2e`, `a%2fb` o `a\b`
- **ENTONCES** todas se rechazan con un error de cliente
- **Y** no se devuelve el contenido de ningún fichero fuera de la carpeta del cambio

#### Scenario: Fichero ausente

- **DADO** un cambio sin `resumen-design.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 404

#### Scenario: Cambio inexistente

- **DADO** un nombre de cambio válido sin carpeta
- **CUANDO** se pide `resumen-spec.html`
- **ENTONCES** la respuesta es 404

#### Scenario: Método distinto de GET

- **DADO** el endpoint
- **CUANDO** se envía POST, PUT o DELETE
- **ENTONCES** la petición se rechaza
- **Y** no se modifica ningún fichero

### Requirement: Pestaña «Explicación» en el Detalle del Incremento con `iframe` en Sandbox y Aviso de Desactualizado (RF-WEB-16)

El detalle de un incremento SDD DEBE incluir una pestaña «Explicación» que muestre `resumen-spec.html` y `resumen-design.html` del cambio, cada uno en un `iframe` cuyo atributo `sandbox` NO DEBE contener nunca `allow-same-origin` ni `allow-scripts` (puede estar vacío). El `iframe` DEBE cargar el contenido desde el endpoint de RF-WEB-15, nunca incrustarlo en el documento. El detalle DEBE proyectar la frescura de cada HTML con el mismo cálculo que `axiom sdd status` (`fresh`, `stale`, `missing`): con `stale` la pestaña DEBE mostrar un aviso visible de que el resumen está desactualizado respecto del md; con `missing` DEBE indicar que no hay explicación generada, sin mostrar un `iframe` roto. La pestaña NO DEBE ofrecer edición del HTML ni ninguna acción de escritura, y NO DEBE mostrar nada de HTML cuando el cambio no lo tiene sellado (`explainer_html` ausente o `no`) más allá de indicar que la explicación no está activada para el cambio. La frescura nunca bloquea ninguna otra acción del detalle.

#### Scenario: HTML al día se muestra en un `iframe` en sandbox

- **DADO** un incremento con `explainer_html: yes` y un `resumen-spec.html` `fresh`
- **CUANDO** se abre la pestaña «Explicación»
- **ENTONCES** se muestra un `iframe` con `sandbox` que no contiene `allow-same-origin` ni `allow-scripts`
- **Y** su origen apunta al endpoint de RF-WEB-15
- **Y** no se muestra aviso de desactualizado

#### Scenario: HTML desactualizado muestra el aviso

- **DADO** un incremento cuyo `resumen-spec.html` está `stale`
- **CUANDO** se abre la pestaña «Explicación»
- **ENTONCES** se muestra un aviso visible de que el resumen está desactualizado respecto del md
- **Y** el `iframe` sigue mostrando el HTML existente

#### Scenario: HTML ausente

- **DADO** un incremento con `explainer_html: yes` sin `resumen-design.html`
- **CUANDO** se abre la pestaña «Explicación»
- **ENTONCES** la sección de design indica que no hay explicación generada
- **Y** no se muestra un `iframe` para ese fichero

#### Scenario: Cambio sin explicación activada

- **DADO** un incremento con `explainer_html: no` o sin el campo
- **CUANDO** se abre la pestaña «Explicación»
- **ENTONCES** indica que la explicación no está activada para el cambio
- **Y** no se carga ningún `iframe`

#### Scenario: La frescura del dashboard coincide con la del status

- **DADO** un incremento con HTML `stale` según `axiom sdd status`
- **CUANDO** se consulta el detalle del incremento por la API del dashboard
- **ENTONCES** la frescura proyectada es la misma
- **Y** la consulta no modifica ningún fichero

#### Scenario: Sin acciones de escritura

- **DADO** la pestaña «Explicación»
- **CUANDO** se inspeccionan sus controles
- **ENTONCES** no ofrece editar, guardar ni regenerar el HTML
### Requirement: Pestaña «Pruebas» en el Detalle del Incremento, con Marcas por Entorno solo en Multirepo (RF-WEB-17)

`GET /api/increments/<n>` DEBE incluir en el detalle de un incremento SDD un campo de la batería de pruebas con el contenido de `pruebas.md` y su cobertura, calculada con el mismo `acceptancetests.Check` que usan `axiom sdd tests check` y `axiom sdd status` (RF-KOF-20). El campo DEBE incluir los casos de la tabla, las cifras de escenarios M/M, requisitos M/M y número de casos, y los hallazgos. Sin `pruebas.md`, el campo DEBE indicar su ausencia y, si la función está activa, el aviso de RF-KOF-22. La lectura NO DEBE añadir ninguna ruta, y el endpoint de ficheros de RF-WEB-15 NO DEBE ampliar su lista blanca. Las únicas rutas añadidas son las dos rutas POST de marcas (RF-WEB-23 y RF-WEB-24).
(Previously: la pestaña era de solo lectura y el requisito prohibía añadir cualquier ruta)

El detalle DEBE incluir una pestaña «Pruebas»: muestra la tabla de casos con sus columnas, la cobertura y los hallazgos; no ofrece edición de `pruebas.md` ni ejecución. Las marcas por entorno (RF-WEB-22) solo se ofrecen cuando están disponibles (RF-WEB-25); en los demás casos la pestaña sigue siendo de solo lectura. Todo texto proveniente de `pruebas.md` DEBE insertarse como texto, nunca como HTML. Con la función no activa y sin `pruebas.md`, la pestaña DEBE indicar que las pruebas de aceptación no están activadas para el proyecto. Los hallazgos nunca bloquean ninguna otra acción del detalle. Las pruebas de pines de pestañas y de assets, y el canario de secretos, DEBEN seguir en verde.

#### Scenario: El detalle devuelve la batería y su cobertura
- **DADO** un incremento con `pruebas.md` válido y su cobertura completa
- **CUANDO** se consulta `GET /api/increments/<n>`
- **ENTONCES** el detalle incluye los casos, los escenarios M/M, los requisitos M/M, el número de casos y cero hallazgos

#### Scenario: La cobertura coincide con la del verbo
- **DADO** un incremento con `pruebas.md` con hallazgos
- **CUANDO** se consulta el detalle y se ejecuta `axiom sdd tests check --json`
- **ENTONCES** cifras y hallazgos son iguales

#### Scenario: La pestaña es de solo lectura donde las marcas no están disponibles
- **DADO** un incremento con `pruebas.md` en un proyecto `monorepo-embedded`
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** se muestran la tabla, la cobertura y los hallazgos
- **Y** no hay controles de edición, de ejecución ni de marca

#### Scenario: Contenido hostil se muestra como texto
- **DADO** un `pruebas.md` con `<script>` en una celda
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** el texto aparece literal y no se interpreta como HTML

#### Scenario: Función no activada
- **DADO** un proyecto sin el bloque `acceptance_tests` y un incremento sin `pruebas.md`
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** indica que las pruebas de aceptación no están activadas

#### Scenario: Activa y sin fichero
- **DADO** la función activa y un incremento tras tasks sin `pruebas.md`
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** indica la ausencia y muestra el aviso de RF-KOF-22
- **Y** no bloquea ninguna otra pestaña

#### Scenario: La lectura no añade rutas y las de marcas son solo POST
- **DADO** el servidor del dashboard
- **CUANDO** se enumeran sus rutas
- **ENTONCES** la lectura de la batería no añade ninguna ruta GET, la lista blanca de RF-WEB-15 no cambia y las únicas rutas añadidas son las dos POST de marcas
### Requirement: Pantalla «Ajustes del Proyecto» Generada desde el Catálogo, con Reglas por Topología e ISO y sin Controles de RDD (RF-WEB-18)

El dashboard DEBE ofrecer una pantalla «Ajustes del proyecto» con ruta por *hash* y entrada en la navegación. La pantalla DEBE generarse desde el catálogo que devuelve `GET /api/settings` (RF-WEB-19) sin conocer las claves: cada entrada se pinta con su etiqueta, descripción, tipo, valores permitidos y efecto descrito, y un control acorde (selector para vocabularios cerrados, casilla para booleanos, número, texto o lista). Todo texto del catálogo y del `axiom.yaml` DEBE insertarse como texto, nunca como HTML.

La pantalla DEBE mostrar de forma visible el aviso «Editar solo afecta a cambios nuevos» y comunicar que los cambios ya sellados conservan su instantánea de `kickoff.yaml`; ninguna acción de la pantalla DEBE modificar un `kickoff.yaml` existente. Al guardar, DEBE enviar la revisión leída, mostrar el error del validador (castellano) sin perder lo tecleado cuando se rechaza, y pedir recargar cuando la revisión está obsoleta. Retirar un valor DEBE enviarse como `null`. La pantalla DEBE enviar todos los cambios pendientes en una sola petición (lote atómico, RF-WEB-19). Junto a la ruta del fichero DEBE indicar que lo guardado queda sin confirmar en git, en el árbol de trabajo del repositorio que contiene `axiom.yaml` (en `multirepo`, el de specs), y que confirmarlo es decisión de la persona. Cuando el servidor informa `writable: false` (documento con anclas, alias, `<<` o varios documentos YAML), DEBE deshabilitar los controles de edición y mostrar el motivo.

Las claves con `editable: false` (`technical_context`, `workspace.root`, `skill_roots`, `governance.*`, `workspace.topology`, `workspace.specs_repository`) DEBEN mostrarse sin control de edición, con su valor y la acción «Abrir en el editor»: un enlace `vscode://file/<ruta absoluta de axiom.yaml>:<línea>` etiquetado «Abrir en el editor», que abre el fichero en la línea de la clave cuando está declarada (sin `:<línea>` cuando no lo está), más un botón «Copiar ruta» que copia esa ruta absoluta, sin línea. Las claves conocidas de `governance` DEBEN mostrarse con nombre legible (`language`: «Idioma»; `shared_memory`: «Memoria compartida»); una clave desconocida se muestra con su ruta. El servidor NO DEBE lanzar ningún proceso para abrir el editor.

La pantalla DEBE incluir un bloque «Preferencias personales» con el autofetch (RF-WEB-20) y `worktree_mode` y `worktree_root` (estos dos sobre `worktree-prefs`, RF-WEB-10), identificado como personal y no versionado. En `monorepo-embedded` la pantalla NO DEBE mostrar `roles`, `gate_policy`, `repositories` ni `acceptance_tests`; en `multirepo` DEBE mostrar `repositories[]`, `acceptance_tests` y `roles[].gate_policy` con `optional` entre sus opciones. En un proyecto ISO, `workflow.lane` NO DEBE ofrecer `odd`. La pantalla NO DEBE incluir ningún control de RDD (global, por proyecto o por clon), ni `commit_review`, ni `docs_publication`. Tampoco DEBE pintar el bloque `integrations`: DEBE enlazar a «Integraciones» (RF-WEB-33), que es donde se consulta y edita.

(Previously: el enlace «Abrir en el editor» era `vscode://file/<ruta absoluta de axiom.yaml>`, sin línea, y las claves de `governance` se etiquetaban con su ruta.)

#### Scenario: La pantalla se genera desde el catálogo
- **DADO** un catálogo con una entrada de vocabulario cerrado
- **CUANDO** se abre «Ajustes del proyecto»
- **ENTONCES** la entrada se pinta como selector con exactamente los valores que devolvió el servidor
- **Y** se muestran su descripción y su efecto

#### Scenario: Aviso de que solo afecta a cambios nuevos
- **DADO** un proyecto con un cambio ya sellado
- **CUANDO** se abre «Ajustes del proyecto»
- **ENTONCES** se muestra «Editar solo afecta a cambios nuevos»
- **Y** tras guardar `workflow.lane`, el `kickoff.yaml` del cambio sellado no cambia

#### Scenario: Cambiar el carril conserva comentarios y orden
- **DADO** un `axiom.yaml` comentado con `workflow.lane: ask`
- **CUANDO** el usuario elige `sdd` y guarda
- **ENTONCES** el servidor escribe el fichero solo con esa línea cambiada
- **Y** la pantalla muestra la revisión nueva y el valor guardado

#### Scenario: Valor inválido o revisión obsoleta no pierde lo tecleado
- **DADO** un valor rechazado por el validador o una revisión obsoleta
- **CUANDO** el usuario guarda
- **ENTONCES** la pantalla muestra el error en castellano y conserva el valor tecleado
- **Y** en el caso de la revisión obsoleta ofrece recargar

#### Scenario: Claves de solo lectura con «Abrir en el editor» y «Copiar ruta»
- **DADO** la pantalla abierta
- **CUANDO** se inspecciona `workspace.topology`, `technical_context` o `governance.*`
- **ENTONCES** se muestran sin control de edición
- **Y** aparece un enlace «Abrir en el editor» con destino `vscode://file/<ruta absoluta de axiom.yaml>:<línea de la clave>` y un botón «Copiar ruta» que copia la ruta sin línea
- **Y** `governance.language` y `governance.shared_memory` se etiquetan «Idioma» y «Memoria compartida»
- **Y** el servidor no lanza ningún proceso

#### Scenario: Clave de solo lectura sin declarar abre el fichero sin línea
- **DADO** un `axiom.yaml` sin `technical_context`
- **CUANDO** se inspecciona `technical_context`
- **ENTONCES** el enlace «Abrir en el editor» apunta a `vscode://file/<ruta absoluta de axiom.yaml>`, sin `:<línea>`

#### Scenario: Bloque «Preferencias personales»
- **DADO** un proyecto registrado y activo
- **CUANDO** se abre la pantalla
- **ENTONCES** el bloque «Preferencias personales» muestra el autofetch, `worktree_mode` y `worktree_root`
- **Y** indica que no se guardan en `axiom.yaml`

#### Scenario: Monorepo sin claves de multirepo
- **DADO** un proyecto `monorepo-embedded`
- **CUANDO** se abre la pantalla
- **ENTONCES** no aparecen `roles`, `gate_policy`, `repositories` ni `acceptance_tests`

#### Scenario: Multirepo con `gate_policy` incluido `optional`
- **DADO** un proyecto `multirepo`
- **CUANDO** se abre la pantalla
- **ENTONCES** aparecen `repositories[]`, `acceptance_tests` y `roles[].gate_policy`
- **Y** `gate_policy` ofrece `blocking`, `deferred` y `optional`

#### Scenario: ISO no ofrece `odd`
- **DADO** un proyecto con `sdd.iso: true`
- **CUANDO** se abre la pantalla
- **ENTONCES** `workflow.lane` no ofrece `odd`
- **Y** si un cliente envía `odd`, el servidor lo rechaza (RF-WEB-19)

#### Scenario: Ningún control de RDD ni de integraciones, con enlace a «Integraciones»
- **DADO** la pantalla abierta en cualquier topología
- **CUANDO** se recorren todos sus controles
- **ENTONCES** no existe ningún control de RDD, de `commit_review` ni de `docs_publication`
- **Y** no se pinta ningún control de `integrations.*`, sino un enlace a «Integraciones»

#### Scenario: Lo guardado queda sin confirmar en git
- **DADO** la pantalla abierta con la ruta de `axiom.yaml`
- **CUANDO** se inspecciona junto a esa ruta
- **ENTONCES** se indica que los cambios guardados quedan sin confirmar en git y que confirmarlos es decisión de la persona
- **Y** guardar no ejecuta ninguna operación de git

#### Scenario: Documento no editable deshabilita los controles
- **DADO** un `axiom.yaml` con anclas, alias, `<<` o varios documentos YAML
- **CUANDO** se abre la pantalla
- **ENTONCES** los controles de edición están deshabilitados y se muestra el motivo informado por el servidor

#### Scenario: Texto hostil se muestra como texto
- **DADO** un `workspace.name` con `<script>` en su valor
- **CUANDO** se abre la pantalla
- **ENTONCES** el valor aparece literal y no se interpreta como HTML

### Requirement: Endpoint `GET|PUT /api/settings` con Catálogo, Revisión, Escritura Validada y Errores Tipados en Castellano (RF-WEB-19)

`GET /api/settings` DEBE devolver el catálogo (RF-TOP-21) ya filtrado por la topología y el carácter ISO del proyecto activo, con el valor actual de cada clave, la revisión de `axiom.yaml` (RF-TOP-23) y la ruta absoluta del fichero (la de `Locate().ConfigPath`). La respuesta incluye `integrations`: sus entradas (`integrations[<plugin>].<clave>` y `integrations[<plugin>].enabled`) con su valor leído de `axiom.yaml`, derivadas del manifiesto del plugin (RF-TOP-21). La respuesta NO DEBE contener valor alguno de credenciales o secretos: el PAT no es clave del catálogo y los secretos solo se informan por su procedencia en `GET /api/integrations` (RF-WEB-29).

(Previously: la respuesta no contenía `integrations` y `integrations.*` era `unknown_key`.)

`GET /api/settings` DEBE informar además si el documento es escribible (`writable`) y, si no lo es, el motivo (`writeBlockedReason`), y los errores que el documento ya tiene en disco (`documentErrors`); los valores se leen del documento tal como está escrito, de modo que un `axiom.yaml` inválido escrito a mano se muestra con su valor real.

`PUT /api/settings` DEBE recibir un cuerpo `{"revision": "<sha256>", "changes": {"<clave>": <valor>|null, ...}}` con la revisión esperada y un parche de claves del catálogo (con `null` para retirar) y aplicarlo con el escritor (RF-TOP-22). Las claves por elemento se direccionan en el parche como `repositories[<path>].<campo>` y `roles[<id>].<campo>`. Todos los cambios del parche se aplican y validan juntos, como un lote atómico de todo o nada: si cualquiera es rechazado, no se escribe ninguno. DEBE exigir petición local y comprobarla antes de leer el cuerpo (RF-WEB-10). Un fichero con varios documentos YAML, anclas, alias o `<<` DEBE rechazarse, porque reescribirlo perdería o alteraría contenido.

Todo error DEBE llevar un código tipado y mensaje en castellano, con el cuerpo `{"code", "error", "violations"?}`, según esta correspondencia:

| Código | HTTP | Cuándo |
|---|---|---|
| `invalid_request` | `400` | cuerpo mal formado, revisión esperada ausente o `changes` vacío |
| `config_missing` | `404` | no hay proyecto activo o `axiom.yaml` no existe |
| `revision_mismatch` | `409` | revisión esperada obsoleta o cambio externo antes del reemplazo |
| `unsupported_document` | `422` | anclas, alias, `<<`, varios documentos YAML o clave repetida |
| `unknown_key` | `422` | clave que no está en el catálogo (incluida una clave de `integrations` que el manifiesto del plugin no declara, un plugin desconocido o una clave de PAT o de secreto) |
| `key_not_editable` | `422` | clave de solo lectura |
| `key_not_applicable` | `422` | clave de multirepo en monorepo, o rol o repositorio inexistente |
| `invalid_value` | `422` | tipo incorrecto, valor fuera del vocabulario o `null` en una clave obligatoria |
| `validation_failed` | `422` | el documento resultante no supera la validación del motor, incluida la contradicción ISO; incluye `violations` con el error del validador |
| `write_failed` | `500` | fallo de E/S al escribir el fichero |

Además: `200` con el catálogo y la revisión nuevos, `changed` y `warnings` si se escribe (o si el parche no cambia nada); `403` para petición no local; `405` para métodos distintos de `GET` y `PUT`. Los errores que `axiom.yaml` ya tenía en disco antes del parche NO DEBEN impedir guardar: se devuelven como `warnings` (RF-TOP-22). Un rechazo NO DEBE modificar `axiom.yaml`; el mensaje de `write_failed` DEBE indicar si el reemplazo llegó a producirse. Las rutas nuevas DEBEN registrarse en el canario de secretos (`coveredRoutes` o `excludedRoutes`) y este DEBE seguir en verde.

#### Scenario: GET devuelve catálogo, valores, revisión y ruta
- **DADO** un proyecto activo con `axiom.yaml`
- **CUANDO** el cliente consulta `GET /api/settings`
- **ENTONCES** la respuesta incluye las entradas del catálogo con su valor actual, la revisión y la ruta absoluta del fichero
- **Y** incluye las entradas de `integrations[<plugin>].<clave>` con su valor actual

#### Scenario: GET no filtra secretos
- **DADO** un `axiom.yaml` con `integrations` y una credencial centinela en el entorno y en el almacén
- **CUANDO** el cliente consulta `GET /api/settings`
- **ENTONCES** la respuesta no contiene la credencial
- **Y** el canario de secretos pasa con la ruta registrada

#### Scenario: PUT válido escribe y devuelve la revisión nueva
- **DADO** la revisión R leída y una petición local
- **CUANDO** el cliente envía `PUT /api/settings` con `workflow.lane: sdd` y la revisión R
- **ENTONCES** responde `200` con la revisión nueva
- **Y** `axiom.yaml` conserva sus comentarios y orden

#### Scenario: Revisión obsoleta devuelve 409
- **DADO** una edición externa de `axiom.yaml` tras la lectura
- **CUANDO** el cliente envía el `PUT` con la revisión anterior
- **ENTONCES** responde `409` con código tipado y mensaje en castellano
- **Y** el fichero conserva la edición externa

#### Scenario: Valor inválido devuelve 422 con el error del validador
- **DADO** una petición local con `git.promotion: siempre`
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `422` con el error del validador en castellano
- **Y** la revisión del fichero no cambia

#### Scenario: `odd` en ISO se rechaza
- **DADO** un proyecto con `sdd.iso: true`
- **CUANDO** el cliente envía `workflow.lane: odd`
- **ENTONCES** responde `422` con la contradicción ISO
- **Y** el fichero no cambia

#### Scenario: Clave no editable devuelve 422
- **DADO** una petición con `workspace.topology`
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `422` con el código de clave no editable
- **Y** el fichero no cambia

#### Scenario: Una clave de integración del manifiesto se escribe
- **DADO** el plugin `azuredevops` con un campo `organization` declarado en su manifiesto y una petición local
- **CUANDO** el cliente envía `PUT /api/settings` con `integrations[azuredevops].organization`
- **ENTONCES** responde `200` y `axiom.yaml` contiene el valor en `integrations.azuredevops`
- **Y** el documento vuelve a cargarse como `COMPLIANT` con el decodificador estricto

#### Scenario: Una clave de integración no declarada por el manifiesto devuelve 422
- **DADO** una petición con `integrations[azuredevops].no_existe` o con un plugin desconocido
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `422` con `unknown_key` y el fichero no cambia

#### Scenario: Un valor fuera del manifiesto devuelve 422
- **DADO** un campo de enumeración, un número con mínimo y máximo o un formato del manifiesto
- **CUANDO** el cliente envía un valor que el manifiesto no admite
- **ENTONCES** responde `422` con `invalid_value` nombrando la clave y el fichero no cambia

#### Scenario: El PAT no es clave del catálogo
- **DADO** una petición con una clave de PAT o de secreto de integración
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `422` con `unknown_key` y el fichero no cambia

#### Scenario: Cuerpo mal formado o sin revisión devuelve 400
- **DADO** un cuerpo que no es JSON válido o que no incluye la revisión esperada
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `400` con mensaje en castellano
- **Y** el fichero no cambia

#### Scenario: Petición no local devuelve 403
- **DADO** una petición que no es local
- **CUANDO** el cliente envía `PUT /api/settings`
- **ENTONCES** responde `403`
- **Y** el fichero no cambia

#### Scenario: Sin proyecto activo o sin fichero devuelve 404
- **DADO** que no hay proyecto activo o que su `axiom.yaml` no existe
- **CUANDO** el cliente consulta `GET /api/settings` o envía `PUT /api/settings`
- **ENTONCES** responde `404` con código tipado

#### Scenario: Métodos no admitidos devuelven 405
- **DADO** el servidor en ejecución
- **CUANDO** el cliente envía `POST`, `PATCH` o `DELETE` a `/api/settings`
- **ENTONCES** responde `405`

#### Scenario: Multirepo escribe el fichero del repositorio de specs
- **DADO** un `multirepo` activo
- **CUANDO** el cliente envía un `PUT` válido
- **ENTONCES** se escribe el `axiom.yaml` del repositorio de specs y `GET` informa esa ruta

#### Scenario: El lote es atómico, todo o nada
- **DADO** un parche con un cambio válido y otro inválido
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `422` y `axiom.yaml` no cambia, tampoco por el cambio válido

#### Scenario: Un lote puede pasar de `odd` a ISO de una vez
- **DADO** un proyecto con `workflow.lane: odd` y sin ISO
- **CUANDO** el cliente envía en un mismo lote `sdd.iso: true` y `workflow.lane: sdd`
- **ENTONCES** responde `200` y el documento resultante es válido

#### Scenario: Las claves por elemento se direccionan por ruta o por identificador
- **DADO** un `multirepo` con el repositorio `repo-a` y el rol `web`
- **CUANDO** el cliente envía `repositories[repo-a].promotion` y `roles[web].gate_policy`
- **ENTONCES** se escriben en la entrada de `repo-a` y en el rol `web`

#### Scenario: Varios documentos YAML se rechazan
- **DADO** un `axiom.yaml` con dos documentos YAML
- **CUANDO** el cliente envía un `PUT` válido
- **ENTONCES** responde `422` con código `unsupported_document`
- **Y** el fichero conserva ambos documentos

#### Scenario: La petición no local se rechaza antes de leer el cuerpo
- **DADO** una petición no local con un cuerpo mal formado
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `403` y no `400`

#### Scenario: Un error previo del documento no impide guardar
- **DADO** un `axiom.yaml` que ya tiene un error del motor que el parche no toca
- **CUANDO** el cliente envía un `PUT` válido
- **ENTONCES** responde `200` con ese error en `warnings`
- **Y** el parche se escribe

#### Scenario: Fallo de escritura devuelve 500
- **DADO** una petición válida cuyo reemplazo del fichero falla
- **CUANDO** el cliente envía el `PUT`
- **ENTONCES** responde `500` con código `write_failed` y mensaje en castellano que dice si el reemplazo llegó a producirse
- **Y** `axiom.yaml` conserva su contenido anterior y no queda ningún temporal
### Requirement: Endpoint `GET|PUT /api/settings/personal` para el Autofetch del Proyecto Activo (RF-WEB-20)

`GET /api/settings/personal` DEBE devolver el autofetch personal del proyecto activo mediante `hub.LookupAutofetch`, y `PUT /api/settings/personal` DEBE guardarlo mediante `hub.SetAutofetch`, con un valor booleano. El PUT DEBE exigir petición local (RF-WEB-10). El valor DEBE persistirse en `~/.axiom/workspaces.json` y NO DEBE modificar ningún fichero del proyecto. Códigos: `200` en lectura y escritura correctas; `400` para cuerpo mal formado o valor no booleano; `403` para petición no local; `404` si el proyecto activo no está registrado en el hub (`hub.ErrProjectNotRegistered`) o no hay proyecto activo; `405` para otros métodos. Los errores DEBEN llevar mensaje en castellano. Las rutas DEBEN estar registradas en el canario de secretos.

Este requisito (P16) sustituye la línea del plan de la propuesta anterior según la cual «el autofetch… no entra en esta pantalla»: el autofetch del proyecto SÍ se edita desde «Ajustes del proyecto», en el bloque «Preferencias personales» (RF-WEB-18). `multi-project-hub` no cambia: `LookupAutofetch` y `SetAutofetch` (RF-HUB-13) se reutilizan tal cual.

#### Scenario: Lectura del autofetch
- **DADO** un proyecto registrado con el autofetch activado
- **CUANDO** el cliente consulta `GET /api/settings/personal`
- **ENTONCES** responde `200` con el autofetch en `true`

#### Scenario: Escritura del autofetch persiste en el hub
- **DADO** un proyecto registrado y activo y una petición local
- **CUANDO** el cliente envía `PUT /api/settings/personal` con el autofetch en `true`
- **ENTONCES** responde `200`
- **Y** `~/.axiom/workspaces.json` refleja el valor
- **Y** `axiom.yaml` y el resto de ficheros del proyecto no se modifican

#### Scenario: Proyecto no registrado devuelve 404
- **DADO** un proyecto activo que no está registrado en el hub
- **CUANDO** el cliente consulta o escribe `/api/settings/personal`
- **ENTONCES** responde `404` con mensaje en castellano
- **Y** el hub no se modifica

#### Scenario: Valor no booleano devuelve 400
- **DADO** un proyecto registrado
- **CUANDO** el cliente envía `PUT /api/settings/personal` con `"si"`
- **ENTONCES** responde `400` y el hub no se modifica

#### Scenario: Petición no local devuelve 403
- **DADO** una petición que no es local
- **CUANDO** el cliente envía `PUT /api/settings/personal`
- **ENTONCES** responde `403` y el hub no se modifica

---

### Requirement: Ecosistema Deja de Mostrar la Política de Ramas y, Junto con el Selector de Proyecto, Enlaza a «Ajustes del Proyecto» (RF-WEB-21)

La pantalla Ecosistema NO DEBE pintar la política de ramas (`git:` y `repositories[]`) de forma propia: DEBE retirar el uso de las filas de política de ramas (`branchPolicyRows`) y de `repoPolicyHtml`, y su tarjeta de Topología DEBE enlazar a «Ajustes del proyecto», que es el único lugar donde se consulta y edita. El selector de proyecto (`projects.js`, sin política de ramas) DEBE ofrecer un enlace a «Ajustes del proyecto». `GET /api/workspace` NO DEBE perder campos de los que dependan otras pantallas (RF-WEB-01). Las pruebas de cadenas esperadas del JS y de assets DEBEN actualizarse a este comportamiento y seguir en verde. El *service worker* no cambia.

#### Scenario: Ecosistema enlaza a Ajustes
- **DADO** un proyecto con `git.integration_branch: develop`
- **CUANDO** se abre Ecosistema
- **ENTONCES** no se pintan las filas de política de ramas
- **Y** hay un enlace a «Ajustes del proyecto»

#### Scenario: El selector de proyecto enlaza a Ajustes
- **DADO** el selector de proyecto con un proyecto activo
- **CUANDO** se abre
- **ENTONCES** ofrece un enlace a «Ajustes del proyecto»
- **Y** no pinta la política de ramas

#### Scenario: Las pruebas de assets reflejan la retirada
- **DADO** los assets embebidos
- **CUANDO** se ejecutan las pruebas de cadenas del JS
- **ENTONCES** ningún asset de Ecosistema referencia las filas de política de ramas ni `repoPolicyHtml`
- **Y** `GET /api/workspace` sigue exponiendo la política de ramas y `repositories`
### Requirement: Pantalla de Marcas por Caso y Entorno con Caducidad en la Pestaña «Pruebas» (RF-WEB-22)

Cuando las marcas están disponibles (RF-WEB-25), la pestaña «Pruebas» DEBE mostrar una tabla de casos con una columna por entorno de `acceptance_tests.environments`. Cada celda DEBE mostrar la última marca vigente del par caso-entorno (resultado y nota), o su ausencia. Una marca cuyo `plan_digest` difiere del digest actual de `pruebas.md` (RF-KOF-25) DEBE mostrarse como caducada y NO DEBE contar como vigente. La pestaña DEBE ofrecer en cada celda aplicable el control para marcar `ok`, `ko`, `blocked` o `n/a`, con un campo opcional `commit` (vacío por defecto) y un campo opcional `note`. DEBE listar las entradas pendientes de publicar. Todo texto de marcas, notas y `pruebas.md` DEBE insertarse como texto, nunca como HTML. Las celdas de un entorno no aplicable al caso NO DEBEN ofrecer el control de marca.

#### Scenario: Celda con marca vigente
- **DADO** un cambio con `pruebas.md` y una marca `ok` del caso `P-01` en `pre` con el `plan_digest` actual
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** la celda de `P-01` en `pre` muestra `ok` y su nota, sin indicador de caducidad

#### Scenario: Marca caducada tras cambiar `pruebas.md`
- **DADO** una marca de `P-01` en `pre` y un `pruebas.md` modificado después
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** la marca aparece como caducada y no cuenta como vigente

#### Scenario: Entorno no aplicable al caso
- **DADO** un caso cuyos entornos aplicables no incluyen `pro`
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** la celda de ese caso en `pro` no ofrece control de marca

#### Scenario: Contenido hostil en una nota
- **DADO** una marca cuya nota contiene `<script>`
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** la nota aparece literal y no se interpreta como HTML

#### Scenario: Entradas pendientes visibles
- **DADO** dos marcas escritas en local y aún no publicadas
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** se listan ambas como pendientes de publicar

### Requirement: Ruta de Marca con Validación en Servidor y Escritura Local de Solo Añadir (RF-WEB-23)

El dashboard DEBE exponer una ruta POST de marca, protegida con `isLocalRequest` y con cuerpo JSON, que añada una entrada a `pruebas-estado.yaml` del cambio (formato en RF-KOF-25). La ruta DEBE validar en el servidor, sin escribir nada si falla: que el cambio exista, no esté archivado y tenga `pruebas.md`; que `case` exista en `pruebas.md`; que `environment` pertenezca a `acceptance_tests.environments` y a los entornos aplicables del caso; que `result` pertenezca a `ok|ko|blocked|n/a`; y que `note` no supere la longitud máxima. DEBE rellenar `by` con la identidad git (`user.name` y `user.email`) del repositorio de specs, `at` con la fecha y hora, y `plan_digest` con el digest actual de `pruebas.md`; `commit` es el valor opcional que da la persona y queda vacío por defecto, y NUNCA se infiere del repositorio de código. La escritura DEBE ser atómica y con exclusión mutua por cambio, y el fichero DEBE ser de solo añadir: la ruta NO DEBE editar ni borrar entradas existentes y una corrección es una entrada nueva. La ruta NO DEBE ejecutar ninguna operación git de escritura ni de red. Cada rechazo DEBE tener código tipado, mensaje en castellano y continuación.

#### Scenario: Marca válida añade una entrada
- **DADO** un cambio SDD multirepo con `pruebas.md` con el caso `P-01` aplicable a `pre`
- **CUANDO** se envía la marca `P-01`, `pre`, `ok`
- **ENTONCES** `pruebas-estado.yaml` recibe una entrada con `by` (identidad git), `at`, `commit` vacío y el `plan_digest` actual
- **Y** el observador de git no registra ninguna operación

#### Scenario: Caso inexistente
- **DADO** un `pruebas.md` sin el caso `P-99`
- **CUANDO** se envía una marca para `P-99`
- **ENTONCES** se rechaza con un código tipado de caso inexistente y su continuación
- **Y** el fichero no cambia

#### Scenario: Entorno no válido
- **DADO** `acceptance_tests.environments` con `local` y `pre`
- **CUANDO** se envía una marca en `staging`, o en un entorno no aplicable al caso
- **ENTONCES** se rechaza con un código tipado de entorno no válido
- **Y** el fichero no cambia

#### Scenario: Resultado fuera de dominio
- **DADO** una marca con `result` igual a `pass`
- **CUANDO** se envía
- **ENTONCES** se rechaza con un código tipado de resultado fuera de dominio
- **Y** el fichero no cambia

#### Scenario: Nota demasiado larga
- **DADO** una `note` que supera la longitud máxima
- **CUANDO** se envía la marca
- **ENTONCES** se rechaza con un código tipado de nota demasiado larga y el fichero no cambia

#### Scenario: Solo añadir
- **DADO** una marca `ko` ya escrita para `P-01` en `pre`
- **CUANDO** se envía una nueva marca `ok` para el mismo par
- **ENTONCES** el fichero conserva la entrada `ko` y añade la entrada `ok` después
- **Y** la celda muestra `ok` como marca vigente

#### Scenario: Petición no local
- **DADO** una petición con `Host` u `Origin` que no son del propio dashboard
- **CUANDO** se envía a la ruta de marca
- **ENTONCES** se rechaza y no se escribe nada

#### Scenario: Escrituras concurrentes del mismo cambio
- **DADO** dos marcas enviadas a la vez para el mismo cambio
- **CUANDO** el servidor las procesa
- **ENTONCES** `pruebas-estado.yaml` contiene ambas entradas íntegras y bien formadas

### Requirement: Ruta de Publicación de Marcas con Confirmación Explícita y Resultado Tipado (RF-WEB-24)

El dashboard DEBE exponer una ruta POST «Publicar marcas», protegida con `isLocalRequest` y con cuerpo JSON, que exija el campo `confirm` verdadero en el cuerpo. Sin `confirm`, DEBE rechazarse con un código tipado y NO DEBE ejecutar ninguna operación git. Antes del clic, la UI DEBE mostrar el remoto, la rama de integración del repositorio de specs y las entradas pendientes. Con `confirm`, el dashboard DEBE delegar la publicación en un publicador de marcas definido por una interfaz propia del dashboard e inyectado desde fuera; el dashboard NO DEBE importar `sddpublish` ni ejecutar git por su cuenta (RF-PUB-07). La respuesta DEBE mostrar el resultado (commit, rama y remoto) o el rechazo tipado con su etiqueta en castellano y su continuación, y DEBE avisar de los demás documentos sucios del repositorio de specs que no se confirmaron (RF-PUB-13). Sin entradas pendientes, la respuesta DEBE indicar que no hay nada que publicar y no hacer commit. Nunca DEBE haber push sin el clic de confirmación.

#### Scenario: Publicar sin confirm no ejecuta git
- **DADO** entradas pendientes y un observador de git
- **CUANDO** se envía la publicación sin `confirm`
- **ENTONCES** se rechaza con un código tipado de confirmación ausente
- **Y** el observador no registra ninguna operación git

#### Scenario: Publicar con confirm muestra el resultado
- **DADO** entradas pendientes y un repositorio de specs con remoto
- **CUANDO** se envía la publicación con `confirm`
- **ENTONCES** la respuesta incluye el commit creado, la rama y el remoto

#### Scenario: Datos visibles antes del clic
- **DADO** entradas pendientes
- **CUANDO** se abre la pestaña «Pruebas»
- **ENTONCES** se muestran el remoto, la rama de integración y las entradas pendientes antes de ofrecer «Publicar marcas»

#### Scenario: Rechazo tipado visible
- **DADO** una publicación que termina con un rechazo tipado (por ejemplo, `push_non_fast_forward` tras el reintento)
- **CUANDO** el dashboard responde
- **ENTONCES** muestra el código, la etiqueta en castellano y la continuación
- **Y** las entradas siguen en el fichero local

#### Scenario: Sin entradas pendientes
- **DADO** que todas las marcas ya están publicadas
- **CUANDO** se envía la publicación con `confirm`
- **ENTONCES** la respuesta indica que no hay nada que publicar y no se crea ningún commit

#### Scenario: El dashboard no importa el publicador
- **DADO** el código fuente del producto
- **CUANDO** se ejecuta la prueba de aislamiento de RF-PUB-07
- **ENTONCES** el paquete del dashboard no importa `sddpublish` y la prueba sigue en verde

### Requirement: Marcas Solo en Multirepo SDD con Estado «No Disponible» Explícito (RF-WEB-25)

Las marcas y sus dos rutas DEBEN estar disponibles únicamente para un cambio SDD activo con `pruebas.md` en un proyecto `multirepo` con `acceptance_tests` activo. En `monorepo-embedded`, la pestaña y las dos rutas DEBEN responder un estado «no disponible» explícito con código tipado y motivo en castellano, NO un 404 ni un error genérico. Para un cambio ODD, un cambio archivado, un cambio sin `pruebas.md` o un proyecto sin `acceptance_tests` activo, DEBEN responder igualmente «no disponible» con su motivo y NO DEBEN escribir nada. Las marcas NO DEBEN usar ninguna clave nueva de `axiom.yaml`: reutilizan `acceptance_tests.environments`.

#### Scenario: Monorepo responde no disponible
- **DADO** un proyecto `monorepo-embedded` con `pruebas.md`
- **CUANDO** se abre la pestaña «Pruebas» y se envía una marca
- **ENTONCES** ambas responden «no disponible» con motivo de topología
- **Y** no se escribe `pruebas-estado.yaml`

#### Scenario: Cambio archivado
- **DADO** un cambio archivado
- **CUANDO** se envía una marca
- **ENTONCES** se responde «no disponible» por cambio archivado y no se escribe nada

#### Scenario: Sin `pruebas.md`
- **DADO** un cambio multirepo sin `pruebas.md`
- **CUANDO** se envía una marca
- **ENTONCES** se responde «no disponible» por falta de `pruebas.md` y no se escribe nada

#### Scenario: Función `acceptance_tests` no activa
- **DADO** un proyecto multirepo sin `acceptance_tests` activo
- **CUANDO** se envía una marca
- **ENTONCES** se responde «no disponible» por función no activa

### Requirement: Rutas de Marcas Clasificadas en el Canario de Secretos (RF-WEB-26)

Las dos rutas POST nuevas DEBEN clasificarse en el canario de secretos como excluidas con el motivo «mutación (POST)», de modo que la prueba que exige clasificar toda ruta de `server.go` siga en verde. Ningún DTO de marcas DEBE contener secretos, y las pruebas de pines de pestañas y de assets DEBEN seguir en verde.

#### Scenario: Rutas clasificadas
- **DADO** las rutas registradas en `server.go`
- **CUANDO** se ejecuta la prueba de clasificación del canario
- **ENTONCES** las rutas de marca y de publicación figuran como excluidas con el motivo «mutación (POST)» y la prueba pasa

#### Scenario: Una ruta nueva sin clasificar falla
- **DADO** una ruta añadida sin clasificar
- **CUANDO** se ejecuta la prueba de clasificación
- **ENTONCES** la prueba falla

### Requirement: Cabeceras de Seguridad Generales con CSP Fija, sin CORS y sin Respuesta Genérica a `OPTIONS` (RF-WEB-27)

Toda respuesta del servidor del dashboard DEBE llevar una `Content-Security-Policy` general con exactamente estas directivas: `default-src 'self'`, `script-src 'self'`, `img-src 'self' data:`, `font-src 'self'`, `connect-src 'self'`, `object-src 'none'`, `base-uri 'none'`, `form-action 'self'` y `frame-ancestors 'none'`, más una directiva `style-src` (cuyo valor fija el diseño). La política NO DEBE incluir `'unsafe-inline'` ni `'unsafe-eval'` en `script-src`, ni ningún origen externo. El script de tema de `index.html` DEBE cargarse desde un fichero propio embebido, de forma síncrona en `<head>`, y `index.html` NO DEBE contener ningún `<script>` con código en línea.

La ruta `/api/explainer` DEBE conservar su CSP propia (RF-WEB-15), que prevalece sobre la general y NO DEBE duplicarse en la cabecera. Ninguna respuesta DEBE llevar cabeceras `Access-Control-*`. El servidor NO DEBE responder `200` de forma genérica a `OPTIONS`: una petición `OPTIONS` DEBE responderse sin cabeceras `Access-Control-*`.

#### Scenario: Toda respuesta lleva la CSP general
- **DADO** el servidor en ejecución
- **CUANDO** un cliente consulta `GET /`, un asset estático y una ruta `GET /api/...` cualquiera
- **ENTONCES** cada respuesta lleva una `Content-Security-Policy` con las nueve directivas fijas indicadas
- **Y** `script-src` vale exactamente `'self'`

#### Scenario: Ninguna respuesta lleva cabeceras CORS
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía una petición con `Origin` ajeno a una ruta `GET` y a una ruta que muta
- **ENTONCES** ninguna respuesta contiene cabecera alguna que empiece por `Access-Control-`

#### Scenario: `OPTIONS` no responde con CORS ni con un 200 genérico
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía `OPTIONS` a una ruta de la API
- **ENTONCES** la respuesta no contiene cabeceras `Access-Control-*`
- **Y** el servidor no la trata como una petición aceptada para el origen que la envía

#### Scenario: El script de tema ya no está en línea
- **DADO** el `index.html` embebido
- **CUANDO** se inspecciona su contenido
- **ENTONCES** no contiene ningún `<script>` con cuerpo en línea
- **Y** el script de tema se carga con `src` propio, de forma síncrona, antes de la hoja de estilos de tokens

#### Scenario: `/api/explainer` conserva su CSP propia
- **DADO** una petición a `/api/explainer` que sirve un resumen
- **CUANDO** se leen las cabeceras de la respuesta
- **ENTONCES** lleva la CSP propia de RF-WEB-15 una sola vez
- **Y** no se le añade la CSP general

### Requirement: `Host` y `Origin` Locales en las Rutas que Mutan y en Todas las Rutas `/api/integrations*` (RF-WEB-28)

Toda ruta que muta estado (cualquier método distinto de `GET`, `HEAD` y `OPTIONS`) y toda ruta `/api/integrations*`, también con `GET`, DEBEN exigir que la cabecera `Host` designe un destino local (bucle local o el `Host` del propio servidor) y que, si la petición lleva `Origin`, este sea local. Una petición con `Host` u `Origin` ajeno DEBE rechazarse con `403` antes de leer el cuerpo, de resolver secretos o de escribir nada. Esta comprobación se suma a la de petición local de RF-WEB-10.

#### Scenario: `Origin` ajeno a una ruta que muta se rechaza
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía `PUT /api/settings` con `Origin: https://sitio-ajeno.invalid`
- **ENTONCES** el servidor responde `403`
- **Y** `axiom.yaml` no se modifica

#### Scenario: `Host` ajeno a una ruta que muta se rechaza
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía una petición que muta con una cabecera `Host` que no es local
- **ENTONCES** el servidor responde `403` antes de leer el cuerpo

#### Scenario: `Host` ajeno a `GET /api/integrations` se rechaza
- **DADO** un plugin de integraciones activo con un PAT guardado
- **CUANDO** un cliente envía `GET /api/integrations` con `Host` ajeno
- **ENTONCES** el servidor responde `403`
- **Y** la respuesta no contiene datos de integración alguno

#### Scenario: `Origin` ajeno a `GET /api/integrations/...` se rechaza
- **DADO** el servidor en ejecución
- **CUANDO** un cliente envía `GET` a cualquier ruta `/api/integrations*` con `Origin` ajeno
- **ENTONCES** el servidor responde `403`

#### Scenario: Una petición local sin `Origin` se atiende
- **DADO** una petición con `Host` local y sin cabecera `Origin`
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** el servidor la atiende con normalidad

### Requirement: `GET /api/integrations` Devuelve Manifiesto, Valores, Estado del Secreto e Identidad sin Revelar Nunca un Secreto (RF-WEB-29)

`GET /api/integrations` DEBE devolver, para cada plugin de integración disponible, su manifiesto (campos de configuración, tipos de work item, eventos, estados y jornada), los valores actuales de `integrations.<plugin>` leídos de `axiom.yaml`, el estado del secreto y la identidad resuelta persistida. El estado del secreto DEBE limitarse a su procedencia (`source`), con uno de los valores `env`, `keyring`, `missing` o `keyring_unavailable`, y NUNCA incluir el valor del secreto, un fragmento ni su longitud. El descubrimiento de proyectos, tipos y estados DEBE servirse bajo demanda y no en la consulta general.

La respuesta NO DEBE contener el PAT ni ningún valor derivado de él, tampoco en los mensajes de error. Cuando no hay proyecto activo o `axiom.yaml` no existe, DEBE responder `404` con código tipado; para métodos distintos de `GET` DEBE responder `405`.

#### Scenario: El estado del secreto es solo la procedencia
- **DADO** un PAT guardado en el almacén del sistema
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** el plugin informa `source: keyring`
- **Y** el cuerpo no contiene el valor del PAT ni ningún fragmento

#### Scenario: Una variable de entorno que tapa el almacén se indica
- **DADO** la variable de entorno del PAT definida y un PAT guardado en el almacén
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** `source` vale `env`

#### Scenario: Sin PAT disponible
- **DADO** ni variable de entorno ni PAT guardado
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** `source` vale `missing`

#### Scenario: Almacén no disponible
- **DADO** un sistema donde el almacén de secretos no está disponible
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** `source` vale `keyring_unavailable`

#### Scenario: Centinela de secreto no aparece en la respuesta
- **DADO** un PAT centinela guardado y una identidad persistida
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** el cuerpo no contiene el centinela
- **Y** incluye la identidad resuelta persistida

#### Scenario: Sin proyecto activo
- **DADO** que no hay proyecto activo o que su `axiom.yaml` no existe
- **CUANDO** el cliente consulta `GET /api/integrations`
- **ENTONCES** responde `404` con código tipado

#### Scenario: Métodos no admitidos
- **DADO** el servidor en ejecución
- **CUANDO** el cliente envía `POST`, `PUT` o `DELETE` a `/api/integrations`
- **ENTONCES** responde `405`

### Requirement: Guardar y Eliminar el PAT por Endpoints Propios que Responden Solo `source`, con Guía de Variable de Entorno cuando No Hay Almacén (RF-WEB-30)

El dashboard DEBE ofrecer un endpoint propio para guardar el PAT (`POST`, solo JSON, cuerpo acotado, petición local con `Host` y `Origin` locales) y otro para eliminarlo. El PAT DEBE guardarse únicamente en el almacén de secretos del sistema y las dos operaciones DEBEN responder solo con la procedencia (`source`) resultante, nunca con el valor. El PAT NO DEBE escribirse en `axiom.yaml`, en ningún otro fichero versionado, en logs ni en ninguna respuesta HTTP, y NO DEBE ser clave del catálogo de ajustes.

Cuando el sistema no tiene un almacén escribible (por ejemplo, Linux sin servicio de claves), el guardado DEBE fallar con un error tipado que no simule éxito y que guíe a definir la variable de entorno derivada del manifiesto del plugin (para Azure DevOps, `AXIOM_INTEGRATION_AZURE_DEVOPS_PAT`); la interfaz DEBE mostrar esa guía. Si una variable de entorno tapa el valor del almacén, la respuesta DEBE reflejarlo con `source: env`. Un cuerpo que no sea JSON, que supere el límite o que no incluya el valor DEBE rechazarse con `400` en castellano sin tocar el almacén.

#### Scenario: Guardar el PAT responde solo `source`
- **DADO** una petición local con un PAT centinela válido
- **CUANDO** el cliente envía el `POST` de guardado
- **ENTONCES** responde `200` con `source: keyring`
- **Y** el cuerpo no contiene el centinela

#### Scenario: El PAT no llega a `axiom.yaml`
- **DADO** un PAT guardado desde el dashboard
- **CUANDO** se inspeccionan `axiom.yaml` y los ficheros versionados del repositorio
- **ENTONCES** ninguno contiene el PAT
- **Y** `axiom.yaml` solo puede contener la procedencia declarada (`source`), nunca el valor

#### Scenario: Linux sin almacén escribible guía a la variable de entorno
- **DADO** un sistema donde el almacén no admite escritura (`ErrNoWritableStore`)
- **CUANDO** el cliente envía el guardado del PAT
- **ENTONCES** responde con un error tipado en castellano que nombra la variable de entorno derivada del manifiesto
- **Y** no se guarda nada ni se simula un guardado, y la interfaz muestra esa guía

#### Scenario: Eliminar el PAT
- **DADO** un PAT guardado en el almacén
- **CUANDO** el cliente envía la eliminación
- **ENTONCES** responde con la procedencia resultante (`missing` o `env`) sin ningún valor

#### Scenario: Petición con `Origin` ajeno no guarda
- **DADO** una petición de guardado con `Origin` ajeno
- **CUANDO** el servidor la procesa
- **ENTONCES** responde `403` y el almacén no cambia

#### Scenario: Cuerpo inválido o vacío
- **DADO** un cuerpo no JSON, vacío o por encima del límite
- **CUANDO** el cliente envía el guardado
- **ENTONCES** responde `400` en castellano y el almacén no cambia

#### Scenario: El PAT no es clave editable
- **DADO** el catálogo de ajustes
- **CUANDO** se busca cualquier clave de PAT o secreto
- **ENTONCES** no existe, y una escritura por `PUT /api/settings` que la nombre se rechaza como clave desconocida

### Requirement: «Probar Conexión» Resuelve y Persiste la Identidad con la Misma Semántica que `axiom integrations connect` (RF-WEB-31)

El dashboard DEBE ofrecer una ruta para probar la conexión de un plugin con la misma semántica que `axiom integrations connect`: resolver la identidad con el secreto disponible, mostrarla y persistirla en la identidad local no versionada del usuario (`~/.axiom/integration-identities.json`), nunca en `axiom.yaml`. La ruta DEBE exigir petición local con `Host` y `Origin` locales y DEBE acotar su duración con un plazo propio inferior a la espera de escritura del servidor.

Cuando la resolución produce varios candidatos (`IdentitySelectionError`), la respuesta DEBE devolverlos y la interfaz DEBE permitir elegir uno y reenviar la elección, que se persiste. Cuando falla la autenticación, el plazo vence o no hay PAT, la respuesta DEBE ser un error tipado en castellano sin revelar el secreto.

#### Scenario: Conexión correcta muestra y persiste la identidad
- **DADO** un PAT válido y un doble del servicio de work items que resuelve una identidad
- **CUANDO** el cliente prueba la conexión
- **ENTONCES** la respuesta contiene la identidad resuelta
- **Y** la identidad queda persistida en el almacén local de identidades y no en `axiom.yaml`

#### Scenario: Varios candidatos permiten elegir
- **DADO** un doble que devuelve varias identidades candidatas
- **CUANDO** el cliente prueba la conexión
- **ENTONCES** la respuesta lista los candidatos
- **Y** al reenviar la elección de uno, esa identidad queda persistida

#### Scenario: Sin PAT disponible
- **DADO** ningún PAT disponible (`source: missing`)
- **CUANDO** el cliente prueba la conexión
- **ENTONCES** responde con un error tipado en castellano que indica guardar el PAT
- **Y** no se llama al servicio externo

#### Scenario: Plazo agotado
- **DADO** un doble que no responde dentro del plazo de la ruta
- **CUANDO** el cliente prueba la conexión
- **ENTONCES** responde con un error tipado de plazo agotado en castellano antes de que venza la espera de escritura del servidor

#### Scenario: Petición con `Host` ajeno
- **DADO** una petición con `Host` ajeno
- **CUANDO** el cliente prueba la conexión
- **ENTONCES** responde `403` sin resolver ningún secreto

### Requirement: «Descubrir» Rellena los Desplegables con el Descubrimiento del Plugin (RF-WEB-32)

El dashboard DEBE ofrecer una ruta de descubrimiento que, bajo demanda y con el secreto disponible, devuelva las opciones que el plugin descubre (por ejemplo proyectos, tipos de work item y estados) para rellenar los desplegables de la pantalla de integraciones. La ruta DEBE exigir `Host` y `Origin` locales, acotar su duración con un plazo propio y devolver errores tipados en castellano sin revelar el secreto. Descubrir NO DEBE escribir `axiom.yaml`: la configuración solo se escribe con `PUT /api/settings`.

#### Scenario: Descubrimiento correcto
- **DADO** un PAT válido y un doble de descubrimiento con proyectos, tipos y estados
- **CUANDO** el cliente pide descubrir
- **ENTONCES** la respuesta contiene esas opciones
- **Y** `axiom.yaml` no se modifica

#### Scenario: Sin PAT disponible
- **DADO** ningún PAT disponible
- **CUANDO** el cliente pide descubrir
- **ENTONCES** responde con un error tipado en castellano que indica guardar el PAT

#### Scenario: Plazo agotado
- **DADO** un doble que no responde en plazo
- **CUANDO** el cliente pide descubrir
- **ENTONCES** responde con un error tipado de plazo agotado y los desplegables conservan su valor anterior

### Requirement: Pantalla «Integraciones» Generada desde el Manifiesto del Plugin, Genérica por Plugin (RF-WEB-33)

El dashboard DEBE ofrecer una pantalla «Integraciones» con entrada en la navegación y ruta por *hash*, generada desde el manifiesto que devuelve `GET /api/integrations` sin conocer ningún plugin concreto. Por cada plugin DEBE ofrecer: activación (`integrations[<plugin>].enabled`), conexión (guardar y eliminar el PAT, mostrar `source`, «Probar conexión» e identidad), y los campos del manifiesto (tipos, eventos, estados, tags y jornada) con un control acorde a su tipo, obligatoriedad, valores permitidos, formato y límites. Los valores se guardan por `PUT /api/settings` en un lote validado por el decodificador estricto (RF-WEB-19). Todo texto del manifiesto, de la configuración y del servicio externo DEBE insertarse como texto, nunca como HTML.

Cada plugin DEBE presentarse plegado por defecto como una fila con su nombre, su estado (activo, desactivado o sin configurar) y, si está activo, el estado de su conexión y la acción «Probar». El nombre DEBE ser un control accesible que despliega y pliega el resto del bloque e indica si está desplegado. El estado de la conexión DEBE deducirse de lo que devuelve `GET /api/integrations`, sin llamar al servicio externo al cargar la pantalla: credencial obligatoria ausente, error de identidad, identidad guardada o sin probar. El resultado de «Probar» DEBE mostrarse junto a la fila aunque el plugin siga plegado, y DEBE sustituir al estado deducido hasta que se guarde la configuración.

La pantalla NO DEBE duplicar los controles de `branch_template`: DEBE enlazar a «Ajustes del proyecto». Cuando el almacén no es escribible, DEBE mostrar la guía de la variable de entorno y no ofrecer un guardado simulado. Cuando `source` es `env`, DEBE indicar que la variable tapa el almacén.

#### Scenario: La pantalla se genera desde el manifiesto
- **DADO** un manifiesto con un campo de enumeración, uno obligatorio y uno numérico con mínimo y máximo
- **CUANDO** se abre «Integraciones»
- **ENTONCES** el campo de enumeración se pinta como selector con exactamente sus valores, el obligatorio se marca como tal y el numérico respeta su mínimo y máximo
- **Y** la pantalla no contiene literales del plugin que no vengan del manifiesto

#### Scenario: Activar y configurar solo desde la UI
- **DADO** un proyecto sin bloque `integrations`
- **CUANDO** la persona activa el plugin, completa los campos obligatorios y guarda
- **ENTONCES** `axiom.yaml` contiene `integrations.<plugin>` con esos valores y vuelve a cargarse como `COMPLIANT` con el decodificador estricto

#### Scenario: Un valor inválido no pierde lo tecleado
- **DADO** un valor rechazado por el validador
- **CUANDO** la persona guarda
- **ENTONCES** la pantalla muestra el error en castellano y conserva lo tecleado

#### Scenario: Entrada de navegación y ruta propia
- **DADO** la interfaz cargada
- **CUANDO** el usuario selecciona «Integraciones» o abre su ruta por *hash*
- **ENTONCES** se muestra la pantalla sin recargar y la entrada aparece marcada como activa

#### Scenario: Las plantillas de rama no se duplican
- **DADO** la pantalla abierta
- **CUANDO** se recorren sus controles
- **ENTONCES** no existe ningún control de `branch_template`
- **Y** hay un enlace a «Ajustes del proyecto»

#### Scenario: Linux sin almacén muestra la guía y no simula guardado
- **DADO** una respuesta del servidor que indica almacén no escribible
- **CUANDO** la persona intenta guardar el PAT
- **ENTONCES** la pantalla muestra la variable de entorno derivada del manifiesto
- **Y** no muestra el PAT como guardado

#### Scenario: Variable de entorno que tapa el almacén
- **DADO** `source: env`
- **CUANDO** se abre la conexión
- **ENTONCES** la pantalla indica que la variable de entorno tiene prioridad sobre el almacén

#### Scenario: Texto hostil del manifiesto o del servicio externo se muestra como texto
- **DADO** una etiqueta o un nombre descubierto con `<script>` en su valor
- **CUANDO** se abre la pantalla
- **ENTONCES** el valor aparece literal y no se interpreta como HTML

#### Scenario: Un plugin sin configurar ocupa una sola fila
- **DADO** un plugin del catálogo sin bloque en `axiom.yaml`
- **CUANDO** se abre «Integraciones»
- **ENTONCES** el plugin aparece plegado con su nombre y el estado «Sin configurar», sin estado de conexión ni «Probar»
- **Y** al desplegarlo se muestran su configuración, sus credenciales y su identidad

#### Scenario: El estado de la conexión se ve plegado
- **DADO** un plugin activo con una identidad guardada
- **CUANDO** se abre «Integraciones»
- **ENTONCES** la fila plegada muestra la identidad y «Probar» sin llamar al servicio externo
- **CUANDO** la persona pulsa «Probar» y la conexión falla
- **ENTONCES** la fila muestra la conexión fallida y el motivo junto a ella, con el plugin todavía plegado

### Requirement: Pestaña «Integraciones» en el Detalle del Cambio con WI, Tasks por Rol, Outbox y Actores (RF-WEB-34)

El detalle del cambio DEBE incluir una pestaña «Integraciones», también para cambios archivados (`Folder`), que muestre: el work item enlazado (identificador, título si existe y enlace); por cada rol, su Task enlazada con la estimación y las imputaciones de tiempo registradas y el tiempo pendiente de imputar; las operaciones pendientes de la outbox del cambio (de solo lectura); y los actores por fase (quién selló el kickoff, quién decidió cada puerta y quién imputó cada tiempo). La pestaña NO DEBE ejecutar ni reintentar operaciones de la outbox ni modificar vínculos. Sin vínculos ni plugin activo, DEBE mostrar un estado vacío explícito. Los datos NO DEBEN contener secretos y todo texto DEBE insertarse como texto.

#### Scenario: Cambio con WI y Tasks por rol
- **DADO** un cambio enlazado a un work item con dos roles que tienen Task, estimación y dos imputaciones
- **CUANDO** se abre la pestaña «Integraciones»
- **ENTONCES** se muestra el WI enlazado y, por rol, su Task con su estimación y sus imputaciones
- **Y** se muestra el tiempo pendiente de imputar

#### Scenario: Outbox pendiente
- **DADO** un cambio con operaciones pendientes en la outbox
- **CUANDO** se abre la pestaña
- **ENTONCES** se listan esas operaciones sin ofrecer ninguna acción sobre ellas

#### Scenario: Actores por fase
- **DADO** un kickoff sellado por una persona y puertas decididas por otras
- **CUANDO** se abre la pestaña
- **ENTONCES** se muestra quién selló, quién decidió cada puerta y quién imputó cada tiempo

#### Scenario: Cambio archivado
- **DADO** un cambio archivado con vínculos
- **CUANDO** se abre su detalle
- **ENTONCES** la pestaña muestra los mismos datos leídos de su carpeta archivada

#### Scenario: Cambio sin integración
- **DADO** un cambio sin vínculos
- **CUANDO** se abre la pestaña
- **ENTONCES** se muestra un estado vacío que lo explica y no se muestra ningún error

#### Scenario: Ningún secreto en los datos de la pestaña
- **DADO** un PAT centinela guardado
- **CUANDO** se consulta el detalle del cambio
- **ENTONCES** la respuesta no contiene el centinela

### Requirement: Alta de Incremento con Work Item de Origen: Campo ID/URL con Plugin Activo, Mismas Fases que `change start` y Fallos con Salidas Explícitas (RF-WEB-35)

Con un plugin de work items activo, el alta de incremento del dashboard DEBE mostrar un campo de identificador o URL del work item, y el alta DEBE ejecutar las mismas fases que `axiom change start` (fase 1, preparación de la rama con el nombre derivado, creación guardada de la carpeta del cambio y fase 2), sin reimplementar su lógica. Como el alta manual, el alta con work item NO DEBE sellar `kickoff.yaml`: el estilo de ejecución es una decisión de gobierno que el dashboard no pregunta, y el kickoff se sella después al retomar el cambio. Sin plugin activo, el alta DEBE comportarse exactamente como antes y NO DEBE mostrar el campo.

Un rechazo de la fase 1 NO DEBE dejar rama, carpeta del cambio ni `kickoff.yaml`, y DEBE mostrarse con su mensaje y su continuación. Un fallo posterior a la fase 1 DEBE conservar el *staging* y DEBE ofrecer dos acciones: reintentar con el mismo nombre derivado sin repetir la fase 1, o descartar. El descarte NO DEBE ejecutarse nunca de forma automática: solo por una acción explícita de la persona. Una advertencia de la fase 2 con éxito DEBE mostrarse y no detener el flujo.

#### Scenario: Alta con WI crea el cambio con el nombre derivado
- **DADO** un plugin activo y un doble que resuelve el WI
- **CUANDO** la persona da su identificador en el alta
- **ENTONCES** se crea el cambio con el nombre derivado de la fase 1
- **Y** el cambio queda enlazado al WI

#### Scenario: Alta con URL del WI
- **DADO** un plugin activo
- **CUANDO** la persona pega la URL del WI
- **ENTONCES** se obtiene el mismo cambio que con su identificador

#### Scenario: Sin plugin activo el alta no cambia
- **DADO** un proyecto sin plugin de work items activo
- **CUANDO** se abre el alta de incremento
- **ENTONCES** no aparece el campo de work item
- **Y** el alta funciona como antes

#### Scenario: Rechazo de la fase 1 no deja rastro
- **DADO** un WI que la fase 1 rechaza
- **CUANDO** se intenta el alta
- **ENTONCES** se muestra su mensaje y su continuación
- **Y** no existe rama, carpeta del cambio ni `kickoff.yaml`

#### Scenario: Fallo posterior conserva el staging y ofrece reintentar o descartar
- **DADO** un fallo de la preparación de la rama o de la fase 2 tras una fase 1 correcta
- **CUANDO** se muestra el resultado
- **ENTONCES** el *staging* se conserva
- **Y** se ofrecen «Reintentar» (mismo nombre derivado, sin repetir la fase 1) y «Descartar»

#### Scenario: El descarte solo se ejecuta por acción explícita
- **DADO** un fallo posterior a la fase 1
- **CUANDO** la persona no pulsa «Descartar»
- **ENTONCES** el *staging* no se descarta en ningún momento

#### Scenario: Reintentar no repite la fase 1
- **DADO** un fallo posterior a la fase 1
- **CUANDO** la persona pulsa «Reintentar»
- **ENTONCES** se reanuda con el nombre derivado sin volver a ejecutar la fase 1

#### Scenario: Advertencia de la fase 2
- **DADO** una fase 2 que termina con advertencia y éxito
- **CUANDO** se muestra el resultado
- **ENTONCES** el cambio se da por creado, se muestra la advertencia con su reintento y el flujo no se detiene

#### Scenario: Petición con `Origin` ajeno no crea nada
- **DADO** un alta con `Origin` ajeno
- **CUANDO** el servidor la procesa
- **ENTONCES** responde `403` sin ejecutar ninguna fase

### Requirement: Enlace «Abrir en Azure DevOps» con URL Validada (RF-WEB-36)

Cuando un work item enlazado tiene `Link.URL`, el dashboard DEBE mostrar un enlace «Abrir en Azure DevOps» a esa URL. El enlace DEBE mostrarse solo si la URL es absoluta con esquema `http` o `https`, DEBE llevar `target="_blank"` y `rel="noopener noreferrer"`, y NO DEBE mostrarse (ni como texto activo) para cualquier otro esquema (por ejemplo `javascript:` o `data:`) ni para una URL no analizable. La URL se inserta como atributo del DOM, nunca como HTML.

#### Scenario: URL https válida
- **DADO** un WI con `Link.URL` `https` válida
- **CUANDO** se muestra el WI
- **ENTONCES** aparece «Abrir en Azure DevOps» con `target="_blank"` y `rel="noopener noreferrer"`

#### Scenario: Esquema no permitido
- **DADO** un WI cuya `Link.URL` empieza por `javascript:`
- **CUANDO** se muestra el WI
- **ENTONCES** no se pinta ningún enlace activo

#### Scenario: Sin URL
- **DADO** un WI sin `Link.URL`
- **CUANDO** se muestra el WI
- **ENTONCES** no aparece el enlace

### Requirement: Rutas de Integraciones Clasificadas en el Canario de Secretos (RF-WEB-37)

Toda ruta nueva de integraciones y de arranque desde un work item DEBE clasificarse en el canario de secretos, como cubierta (`coveredRoutes`) cuando devuelve datos o como excluida con motivo (`excludedRoutes`) cuando solo muta, de modo que la prueba que exige clasificar toda ruta de `server.go` siga en verde. El canario DEBE ejercitar con un PAT centinela las rutas cubiertas (incluida `GET /api/integrations`) y comprobar que ninguna respuesta lo contiene. Las pruebas de pines de pestañas, de assets y de cadenas del JS DEBEN seguir en verde. Esta exigencia complementa a RF-WEB-26, que no cambia.

#### Scenario: Las rutas nuevas están clasificadas
- **DADO** las rutas registradas en `server.go`
- **CUANDO** se ejecuta la prueba de clasificación del canario
- **ENTONCES** cada ruta de integraciones y de arranque desde WI figura como cubierta o excluida con motivo y la prueba pasa

#### Scenario: Una ruta de integraciones sin clasificar falla
- **DADO** una ruta `/api/integrations...` añadida sin clasificar
- **CUANDO** se ejecuta la prueba de clasificación
- **ENTONCES** la prueba falla

#### Scenario: El canario no encuentra el centinela
- **DADO** un PAT centinela guardado
- **CUANDO** el canario consulta las rutas cubiertas de integraciones
- **ENTONCES** ninguna respuesta contiene el centinela

### Requirement: Consulta de la Parada Actual del Cambio desde el Detalle del Incremento (RF-WEB-38)

El dashboard DEBE ofrecer una ruta de solo lectura que devuelva la parada que proyecta el status nativo (`nextRecommended == await-gate` y su `gateQuestion`) para un cambio `checkpointed`: puerta, criterios, evidencia, las opciones con sus etiquetas, efectos y tokens tal como las proyecta la `GateQuestion` (fuente única, sin recalcular `nextRecommended` ni reordenar), el digest visto y `publication{remote, branch, prTarget, invocation, state}`. Con `publication.state: foreign_unpublished`, `publication` DEBE llevar también los commits ajenos, los cambios ajenos y la configuración que proyecta el status, y las órdenes para la terminal: publicar este cambio junto con los ajenos (`axiom sdd publish --change <este> --include-change <otro> --cwd <raíz>`) y publicar antes cada cambio ajeno (`axiom sdd publish --change <otro> --cwd <raíz>`); la pantalla DEBE mostrarlas para copiarlas y NO DEBE ejecutarlas. Con `pending` o `code_unpublished`, DEBE llevar los commits de la configuración que la publicación subirá con aviso. DEBE presentar una sola parada a la vez, incluidas las `role-apply:<rol>` de cada rol, sin imponer un orden propio. Cuando no hay parada proyectada, DEBE responder «sin parada».
(Previously: `publication` solo llevaba `remote`, `branch`, `prTarget`, `invocation` y `state`, y la pantalla no podía nombrar los cambios ajenos ni dar la orden con `--include-change`)

#### Scenario: Parada `spec` pendiente

- **DADO** un cambio `checkpointed` cuyo status proyecta `await-gate` con la puerta `spec`
- **CUANDO** el detalle del incremento consulta la parada
- **ENTONCES** la respuesta contiene la puerta `spec`, su digest, sus tres opciones en el orden de la `GateQuestion` y `publication.remote` y `publication.branch`

#### Scenario: Una parada a la vez en multirepo

- **DADO** un cambio multirepo con las puertas `role-apply:backend` y `role-apply:frontend` y el status proyectando solo `role-apply:backend`
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta describe únicamente `role-apply:backend`

#### Scenario: Sin parada proyectada

- **DADO** un cambio sin `gateQuestion` en el status
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta indica «sin parada» y no contiene opciones

#### Scenario: Documentos de otro cambio sin subir

- **DADO** un cambio `c` cuya rama tiene commits sin subir con documentos del cambio `otro` y con `axiom.yaml` (`publication.state: foreign_unpublished`)
- **CUANDO** se consulta la parada
- **ENTONCES** `publication` lleva los commits ajenos, el cambio `otro` y `axiom.yaml`
- **Y** las órdenes `axiom sdd publish --change c --include-change otro --cwd <raíz>` y `axiom sdd publish --change otro --cwd <raíz>`, que la pantalla muestra para copiarlas sin ejecutarlas

### Requirement: Ruta POST de Registro de Puerta con las Protecciones de las Rutas Mutantes (RF-WEB-39)

El dashboard DEBE exponer `POST /api/increments/gate` para registrar la decisión de la parada con la misma lógica que `axiom sdd gate record` (RF-GAT-34). La ruta DEBE aplicar el mismo preflight que las rutas de marcas: método distinto de `POST` responde 405; `Host` u `Origin` no locales, 403; `Content-Type` distinto de `application/json`, 415; cuerpo superior a 16 KiB o con campos desconocidos, rechazo sin efecto. DEBE exigir `confirm` verdadero (422 antes de cualquier efecto), serializar con un cerrojo (`busy` si está tomado) y, bajo ese cerrojo, comprobar que la puerta y el digest que la persona vio siguen siendo los pendientes: si la puerta ya se decidió o el digest cambió, DEBE responder 409 tipado sin escribir. Iterar DEBE exigir motivo no vacío y, sin él, rechazar sin escribir.

#### Scenario: Aprobación válida

- **DADO** una parada `design` pendiente con el digest `D` visto en pantalla
- **CUANDO** llega `POST /api/increments/gate` con la puerta `design`, el digest `D`, decisión `approved` y `confirm: true`
- **ENTONCES** se añade un registro `approved` a `gates.yaml` y la respuesta lo describe

#### Scenario: Iterar sin motivo

- **DADO** una parada pendiente
- **CUANDO** llega una petición con decisión `rejected` y motivo vacío
- **ENTONCES** se rechaza y `gates.yaml` no cambia

#### Scenario: Puerta ya decidida por otro canal

- **DADO** una parada vista en pantalla que mientras tanto se aprobó con la CLI
- **CUANDO** llega la petición de registro con la puerta y el digest vistos
- **ENTONCES** la respuesta es 409 tipado y `gates.yaml` no se modifica

#### Scenario: Digest cambiado

- **DADO** una parada cuyo artefacto cambió tras mostrarse
- **CUANDO** llega la petición con el digest antiguo
- **ENTONCES** la respuesta es 409 tipado y no se escribe nada

#### Scenario: Sin confirmación

- **DADO** una petición válida con `confirm` ausente o falso
- **CUANDO** se procesa
- **ENTONCES** la respuesta es 422 y no hay ningún efecto

#### Scenario: Preflight local

- **DADO** peticiones con método `GET`, `Origin` ajeno, `Content-Type: text/plain` o campo desconocido
- **CUANDO** se envían a la ruta
- **ENTONCES** se responde 405, 403, 415 y rechazo respectivamente, sin escribir

#### Scenario: Cerrojo tomado

- **DADO** un registro en curso que mantiene el cerrojo
- **CUANDO** llega una segunda petición
- **ENTONCES** recibe `busy` sin escribir

### Requirement: Ruta POST de Publicación de Documentos del Cambio con Aviso Remoto Confirmado (RF-WEB-40)

El dashboard DEBE exponer `POST /api/increments/gate/publish`, con el mismo preflight, `confirm` obligatorio y cerrojo que RF-WEB-39, que publique con la lógica de `axiom sdd publish` solo los documentos del cambio y solo la rama del cambio a `origin`, con `--branch` atado a la rama que la UI mostró, sin fetch, sin forzar y sin `Only` ni `Replay`. DEBE rechazar con 409 tipado si la rama pedida no es la proyectada. Con almacén `engram` o `none` DEBE respetar `publishUnavailable` y no publicar nada.

#### Scenario: Publicación correcta

- **DADO** una aprobación registrada y `publication.state: pending`
- **CUANDO** llega la petición con la rama mostrada y `confirm: true`
- **ENTONCES** se confirman solo los documentos del cambio y se sube solo esa rama sin forzar, y la respuesta es tipada

#### Scenario: Rama distinta de la mostrada

- **DADO** una petición cuya rama no coincide con la proyectada
- **CUANDO** se procesa
- **ENTONCES** se responde 409 tipado y no se confirma ni sube nada

#### Scenario: Almacén engram

- **DADO** un cambio con almacén `engram` y `publishUnavailable`
- **CUANDO** llega la petición de publicación
- **ENTONCES** no se publica nada y la respuesta nombra el código `publishUnavailable`

### Requirement: Presentación de las Salidas de la Parada: Tres Salidas y Dos en `integration` (RF-WEB-41)

El detalle del incremento DEBE mostrar las salidas que proyecta la `GateQuestion`, en su orden. Para `spec`, `design`, `tasks` y `role-apply:<rol>`: Iterar (rechazo con motivo obligatorio), Aprobar, publicar y parar (aprobación con cesión más publicación) y Aprobar, publicar y continuar (aprobación más publicación). Si la `GateQuestion` no ofrece la salida 2 (almacén `engram` o `none`), la UI NO DEBE ofrecerla ni la publicación. Para `integration` DEBE ofrecer solo dos salidas: aprobar con la evidencia de merge que exige la CLI (validada con las reglas de la CLI) o rechazar con motivo; NO DEBE publicar. Sin `gateQuestion`, o en un cambio `continuous`, la UI NO DEBE ofrecer ninguna decisión.

#### Scenario: Tres salidas

- **DADO** una parada `tasks` con almacén `openspec`
- **CUANDO** se abre el detalle
- **ENTONCES** se muestran las tres salidas con las etiquetas y efectos de la `GateQuestion`

#### Scenario: Almacén engram

- **DADO** una parada con almacén `engram`
- **CUANDO** se abre el detalle
- **ENTONCES** solo se ofrecen Iterar y Aprobar y continuar, sin hand-off

#### Scenario: `integration` con evidencia

- **DADO** la parada `integration`
- **CUANDO** la persona aprueba sin evidencia de merge válida
- **ENTONCES** el registro se rechaza con la misma negativa que la CLI y no se escribe

#### Scenario: `integration` no publica

- **DADO** la parada `integration` aprobada con evidencia válida
- **CUANDO** se registra
- **ENTONCES** no se ofrece ni se ejecuta publicación

#### Scenario: Cambio `continuous`

- **DADO** un cambio `continuous`
- **CUANDO** se abre el detalle
- **ENTONCES** no aparece ningún control de decisión

### Requirement: Modo de Revisión por Commit al Aprobar `tasks` (RF-WEB-42)

Al aprobar la puerta `tasks` en un cambio `checkpointed`, la UI DEBE ofrecer una interacción propia con el modo de revisión por commit (`notify` por defecto, `stop`, `stop-before-commit`) y DEBE registrarlo en la misma llamada de aprobación, como `--commit-review` en la CLI, con su validación. NO DEBE ofrecerlo al iterar ni en otras puertas.

#### Scenario: Valor por defecto

- **DADO** la aprobación de `tasks` sin elegir modo
- **CUANDO** se registra
- **ENTONCES** el registro lleva `notify`

#### Scenario: Modo inválido

- **DADO** una petición con un modo fuera de los tres
- **CUANDO** se procesa
- **ENTONCES** se rechaza como la CLI y no se escribe

#### Scenario: Otras puertas y rechazo

- **DADO** la parada `design` o un rechazo de `tasks`
- **CUANDO** se muestra el formulario
- **ENTONCES** no aparece la elección de modo

### Requirement: Un Único Clic de Confirmación con Aviso de Operación Remota Encadena Registrar y Publicar (RF-WEB-43)

En las salidas 2 y 3, la UI DEBE mostrar un único diálogo de confirmación que avise de que publicar es una operación remota (commit de los documentos del cambio y push de la rama del cambio a `origin`, sin forzar) nombrando el remoto y la rama, y solo tras el clic de la persona DEBE encadenar el registro y la publicación. NO DEBE publicar sin ese clic ni ejecutar `fetch`, push de código, PR ni merge.

#### Scenario: Confirmación

- **DADO** la salida 3 elegida
- **CUANDO** se abre el diálogo
- **ENTONCES** muestra remoto y rama y no se ha enviado ninguna petición

#### Scenario: Cancelar

- **DADO** el diálogo abierto
- **CUANDO** la persona cancela
- **ENTONCES** no se registra ni se publica nada

### Requirement: Fallo de Publicación como «Aprobada sin Publicar» con Reintento (RF-WEB-44)

Un fallo de publicación NO DEBE deshacer la aprobación registrada. La UI DEBE mostrar «aprobada sin publicar» con el fallo tipado y su continuación o `pushCommand` (por ejemplo `code_commits_unpublished`), y DEBE ofrecer un botón de reintento mientras el status proyecte `publication.state: pending`, que repite solo la publicación, sin volver a registrar.

#### Scenario: Fallo tras aprobar

- **DADO** una aprobación registrada cuya publicación falla
- **CUANDO** se muestra el resultado
- **ENTONCES** `gates.yaml` conserva la aprobación y la UI indica «aprobada sin publicar» con el código y la continuación

#### Scenario: Reintento

- **DADO** `publication.state: pending`
- **CUANDO** la persona pulsa reintentar y confirma
- **ENTONCES** solo se publica, sin nuevo registro en `gates.yaml`

#### Scenario: Ya publicada

- **DADO** `publication.state` distinto de `pending`
- **CUANDO** se muestra la puerta
- **ENTONCES** no hay botón de reintento

### Requirement: Rutas de Puertas Clasificadas en el Canario de Secretos y sin Estilos ni Scripts en Línea (RF-WEB-45)

Las rutas nuevas de puertas (consulta, registro y publicación) DEBEN registrarse en el canario de secretos, y sus respuestas NO DEBEN contener secretos. Los assets nuevos NO DEBEN usar estilos ni scripts en línea (CSP `style-src 'self'`). El escritor nuevo DEBE constar en el inventario de escritores.

#### Scenario: Canario

- **DADO** el canario de secretos con un secreto sembrado
- **CUANDO** se ejercitan las rutas de puertas
- **ENTONCES** ninguna respuesta lo contiene y las rutas figuran clasificadas

#### Scenario: CSP

- **DADO** los assets de la pantalla de puertas
- **CUANDO** se ejecuta la prueba de CSP
- **ENTONCES** no hay `style=` ni `<script>` en línea
### Requirement: Sesión del Panel con Secreto por Usuario, Código de Un Solo Uso y Cookie Firmada (RF-WEB-46)

El servidor DEBE exigir una credencial en toda la API, porque el bucle local lo comparten todos los procesos y usuarios de la máquina. La credencial es un secreto por usuario (fichero `panel-secret`, permisos 0600, en el directorio de estado de Axiom) que solo conoce la CLI, y una cookie `axiom_session` firmada con HMAC-SHA256 con ese secreto, `HttpOnly`, `SameSite=Strict` y con vigencia de 30 días. El navegador DEBE recibir la cookie al canjear en `GET /auth` un código de un solo uso, que la CLI genera localmente, queda atado al puerto y caduca a los 60 s; el código se entrega en una página puente `ui-open.html` (permisos 0600) y nunca en los argumentos del proceso del navegador. Un código ya canjeado, caducado o de otro puerto DEBE rechazarse. Si el secreto no se puede cargar, el servidor NO DEBE regenerarlo y DEBE responder `503`. En Unix, DEBE rechazarse un secreto o un directorio de otro usuario o con permisos abiertos. Ningún cliente de Axiom DEBE enviar `Authorization` ni el secreto por la red.

#### Scenario: El código se canjea una sola vez por la cookie
- **DADO** un código vigente generado para el puerto del servidor
- **CUANDO** el navegador pide `/auth` con ese código
- **ENTONCES** la respuesta establece `axiom_session` con `HttpOnly`, `SameSite=Strict` y 30 días de vigencia
- **Y** un segundo canje del mismo código se rechaza

#### Scenario: Un código caducado o de otro puerto se rechaza
- **DADO** un código con más de 60 s, o generado para otro puerto
- **CUANDO** se pide `/auth` con él
- **ENTONCES** la respuesta es un rechazo y no se establece ninguna cookie

#### Scenario: El código no viaja en los argumentos del navegador
- **DADO** el comando `axiom ui` con apertura de navegador
- **CUANDO** se abre la ventana
- **ENTONCES** el navegador recibe la ruta de la página puente `ui-open.html` y no la URL con el código
- **Y** la página puente tiene permisos 0600

#### Scenario: Sin secreto el servidor no lo regenera
- **DADO** un servidor en marcha cuyo fichero `panel-secret` ya no existe
- **CUANDO** llega una petición a la API
- **ENTONCES** la respuesta es `503` y el servidor no crea un secreto nuevo

### Requirement: La API Niega por Defecto Salvo `GET /api/health` y el Reto de Identidad (RF-WEB-47)

Toda ruta bajo `/api` DEBE exigir sesión válida (cookie firmada), con la ruta ya normalizada con `path.Clean`, salvo exactamente dos excepciones públicas por `GET`: `/api/health` y `/api/session/challenge`. Los recursos estáticos y `/auth` son públicos. Una petición sin sesión válida DEBE responder `401` con el código `session_required` y un mensaje en castellano, y la interfaz DEBE mostrar entonces una página superpuesta que indica que hay que abrir el panel con `axiom ui`. Una ruta nueva bajo `/api` NO DEBE quedar pública por omisión.

#### Scenario: Una ruta de la API sin sesión responde 401
- **DADO** una petición a `/api/workspace` sin cookie de sesión
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `401` con el código `session_required`

#### Scenario: Una ruta con segmentos sin normalizar no esquiva la guarda
- **DADO** una petición a `/api/./health/../workspace` sin cookie
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `401`

#### Scenario: Las dos excepciones públicas
- **DADO** una petición `GET` sin cookie a `/api/health` o a `/api/session/challenge`
- **CUANDO** el servidor la atiende
- **ENTONCES** no se exige sesión

#### Scenario: La interfaz avisa de la sesión no válida
- **DADO** el panel abierto con una cookie caducada
- **CUANDO** una llamada a la API responde `401`
- **ENTONCES** la interfaz muestra una página superpuesta que pide abrir el panel con `axiom ui`

### Requirement: Sonda de Identidad por Reto sin Enviar el Secreto y Rotación con `--rotate-secret` (RF-WEB-48)

Para decidir si un servidor ya en marcha es un dashboard propio, `axiom ui` DEBE plantearle `GET /api/session/challenge?nonce=<aleatorio>` y verificar que la respuesta demuestra que el servidor conoce el secreto del usuario, atada al puerto, sin enviar nunca el secreto ni `Authorization` a quien escucha. `axiom ui --rotate-secret` DEBE regenerar el secreto antes de arrancar, invalidar todas las sesiones abiertas y seguir arrancando con una sesión nueva; el servidor ya en marcha DEBE reconocer la rotación sin reiniciarse.

#### Scenario: La sonda no entrega el secreto a un servidor ajeno
- **DADO** un servidor que atiende el puerto y no conoce el secreto
- **CUANDO** `axiom ui` le plantea el reto
- **ENTONCES** la respuesta no demuestra identidad y `axiom ui` no abre la ventana
- **Y** el servidor no ha recibido el secreto

#### Scenario: Un servidor propio demuestra su identidad
- **DADO** un dashboard propio del mismo usuario en el puerto
- **CUANDO** `axiom ui` le plantea el reto
- **ENTONCES** la respuesta lo identifica y `axiom ui` solo abre la ventana con una sesión nueva

#### Scenario: Rotar el secreto invalida las sesiones
- **DADO** un navegador con una cookie válida
- **CUANDO** se ejecuta `axiom ui --rotate-secret`
- **ENTONCES** la cookie anterior deja de ser válida y el panel responde `401` hasta abrir una sesión nueva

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

### Requirement: Límites de Petición y Tiempos de Espera del Servidor (RF-WEB-50)

El servidor DEBE limitar el cuerpo de toda petición a 1 MiB, conservando los límites más estrictos que ya existan en cada ruta: una petición con `Content-Length` mayor DEBE responder `413` sin leerse, y una sin longitud DEBE cortarse al leer más de 1 MiB. El servidor DEBE fijar `ReadHeaderTimeout` de 5 s e `IdleTimeout` de 120 s.

#### Scenario: Un cuerpo declarado mayor de 1 MiB responde 413
- **DADO** una petición `POST` con `Content-Length` mayor de 1 MiB
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `413` y no se lee el cuerpo

#### Scenario: Un cuerpo sin longitud se corta
- **DADO** una petición sin `Content-Length` con más de 1 MiB de cuerpo
- **CUANDO** el servidor lo lee
- **ENTONCES** la lectura falla y la petición se rechaza

#### Scenario: Los tiempos de espera del servidor están fijados
- **DADO** un servidor creado por el panel
- **CUANDO** se inspecciona su configuración
- **ENTONCES** `ReadHeaderTimeout` vale 5 s e `IdleTimeout` 120 s

### Requirement: Nombres de Cambio, Rol y Copia Validados como un Único Componente de Ruta (RF-WEB-51)

Todo nombre recibido del cliente que el servidor use para componer una ruta (cambio, rol, identificador de skill o de copia de seguridad) DEBE validarse como un único componente de ruta: no vacío, sin separadores, sin `..`, sin bytes nulos y sin empezar por guion, y la ruta resultante DEBE comprobarse contenida en su raíz. Un nombre no válido DEBE responder `400` sin leer ni escribir en disco. La búsqueda de un cambio archivado DEBE hacerse por coincidencia exacta, por `AAAA-MM-DD-<nombre>` o por `<nombre>-` y NO DEBE usar coincidencia por subcadena; si varias carpetas coinciden, DEBE devolver un error de ambigüedad en lugar de elegir una.

#### Scenario: Un nombre con separadores o `..` se rechaza
- **DADO** un cambio con nombre `../otro` o `a/b`
- **CUANDO** se pide su detalle o se ejecuta una acción sobre él
- **ENTONCES** la respuesta es `400` y no se accede al disco

#### Scenario: Un identificador que empieza por guion no es una bandera
- **DADO** un identificador de copia `--list`
- **CUANDO** se pide restaurarla
- **ENTONCES** se rechaza como nombre no válido

#### Scenario: Un archivado se localiza sin subcadena
- **DADO** una carpeta archivada `2026-01-01-abc-extra` y una petición del nombre `abc`
- **CUANDO** se busca el cambio archivado
- **ENTONCES** `abc` solo coincide con `abc`, `AAAA-MM-DD-abc` o `abc-…`, no con `abc` como subcadena de otro nombre

#### Scenario: Varias coincidencias son ambiguas
- **DADO** dos carpetas archivadas que coinciden con el mismo nombre
- **CUANDO** se busca el cambio
- **ENTONCES** se devuelve un error de ambigüedad y no se elige ninguna

### Requirement: Acciones de Remedio del Doctor de Lista Cerrada Ejecutables desde el Diagnóstico (RF-WEB-52)

El servidor DEBE exponer `POST /api/ecosystem/doctor/action` con un cuerpo `{"action": "<id>"}` que ejecuta en proceso una acción de remedio del Doctor sobre el proyecto abierto y responde con un `EcosystemActionResponse`. El conjunto de acciones MUST ser una lista cerrada del servidor, sin argumentos libres ni subprocesos: `skill-check` (solo lectura, modo `automatic`: el equivalente de `axiom skill check`), `skill-index-refresh` (reescribe un índice derivado, modo `confirmation`: `axiom skill index refresh`) y `sync` (modo `confirmation`: `axiom sync --scope workspace`). Una acción fuera de la lista MUST responder 400 y no ejecutar nada. La respuesta MUST llevar la salida capturada, acotada a 64 KB con un aviso cuando se recorte. Las acciones MUST serializarse con la sincronización y el trabajo de actualización del proceso: si hay otra operación en curso, la petición MUST responder 409. La ruta MUST tener las mismas protecciones que los demás POST (método, límite de cuerpo, Host y Origin locales y credencial) y figurar en el canario de secretos.

Cada comprobación de `GET /api/ecosystem/doctor` con remedio MUST llevar, de forma aditiva, `remedy_id` y `actions` (`id`, `label`, `mode`, `needs_confirmation`). `project:skills` MUST ofrecer `skill-check` y `skill-index-refresh`; los remedios de sincronización MUST ofrecer `sync`; el resto de remedios MUST seguir siendo manuales y sin acciones.

#### Scenario: Una acción de la lista se ejecuta y devuelve su salida

- **DADO** el panel abierto sobre un proyecto
- **CUANDO** se envía `POST /api/ecosystem/doctor/action` con `{"action": "skill-check"}`
- **ENTONCES** responde 200 con `success`, `action` `skill-check` y la salida del informe

#### Scenario: Una acción desconocida se rechaza

- **CUANDO** se envía una acción que no está en la lista cerrada
- **ENTONCES** responde 400 y no se ejecuta ningún comando

#### Scenario: Otra operación en curso

- **DADO** una sincronización o una actualización en curso
- **CUANDO** se pide una acción de remedio
- **ENTONCES** responde 409 y no se solapan

### Requirement: Botones de Remedio y Caja de Resultado en el Diagnóstico (RF-WEB-53)

La tabla del Doctor MUST mostrar, en la columna Recomendación, un botón por cada acción que ofrece el servidor para esa comprobación. Una acción que escribe (`needs_confirmation`) MUST abrir una confirmación que explique qué cambiará antes de llamar a la API. El resultado MUST mostrarse en una caja «Resultado» justo debajo de la tabla, con el nombre del comando, si terminó bien o con errores, la hora y la salida en monoespaciado con desplazamiento. Al terminar, la interfaz MUST volver a ejecutar el diagnóstico para refrescar la tabla. Las comprobaciones sin acciones MUST mostrar solo el texto de la recomendación.

#### Scenario: Ejecutar skill check desde el diagnóstico

- **DADO** el aviso `project:skills` con su recomendación
- **CUANDO** se pulsa «Ejecutar axiom skill check»
- **ENTONCES** la caja «Resultado» muestra el comando, el resultado, la hora y la salida
- **Y** la tabla se vuelve a diagnosticar

#### Scenario: Una acción que escribe pide confirmación

- **CUANDO** se pulsa «Regenerar índice de skills»
- **ENTONCES** se pide confirmación con lo que cambia antes de ejecutar

### Requirement: Worktrees Desaparecidos con su Acción (RF-WEB-54)

El servidor DEBE responder a `GET /api/branch/stale` con las entradas del registro local de ramas, de los carriles `sdd` y `odd`, cuyo worktree ya no existe, cada una con su cambio, carril, clase (`change` o `archive`), rama, ruta del worktree, si la rama sigue existiendo (`branch_exists`, en local o como rama de seguimiento de `origin`), la acción que la resuelve (`action`) y el aviso de texto que la nombra. La acción es `ensure` si la rama existe y `done` si no: restaurar el worktree de una rama ya inexistente recrearía una rama de un cambio terminado. La consulta es de solo lectura y NO DEBE lanzar procesos de git. El servidor DEBE responder a `POST /api/branch/stale/resolve` con `{change, lane, kind}`: recalcula la lista, localiza la entrada y ejecuta en proceso `done` (rama ausente) o `ensure` en modo `worktree` (rama presente); NUNCA acepta rutas ni órdenes del cliente. Una entrada que ya no es obsoleta DEBE responder `404`, un rechazo de `done` o `ensure` un `409` tipado con su código y su continuación, y un nombre, carril o clase no válidos un `400`.

#### Scenario: Una rama inexistente se limpia del registro

- **DADO** una entrada del registro local de `x` cuyo worktree y cuya rama ya no existen
- **CUANDO** se solicita `GET /api/branch/stale`
- **ENTONCES** la entrada de `x` lleva `branch_exists` falso y la acción `done`
- **Y** `POST /api/branch/stale/resolve` con `{"change":"x","lane":"sdd"}` responde `200`, borra la entrada del registro y no crea ninguna rama

#### Scenario: Una rama existente se restaura

- **DADO** una entrada del registro local de `x` cuyo worktree no existe pero cuya rama sí
- **CUANDO** se solicita `POST /api/branch/stale/resolve` con `{"change":"x","lane":"sdd"}`
- **ENTONCES** la respuesta es `200` con la acción `ensure` y el worktree de la rama vuelve a existir

#### Scenario: Una entrada ya resuelta responde 404

- **DADO** un cambio que ya no figura como worktree desaparecido
- **CUANDO** se solicita `POST /api/branch/stale/resolve` para él
- **ENTONCES** la respuesta es `404`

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

### Requirement: Sondeo del Panel con Caché y Ejecución Compartida (RF-WEB-56)

El servidor DEBE ejecutar una sola vez a la vez cada fuente del panel (`GET /api/increments`, `GET /api/ecosystem/doctor`, `GET /api/workspace/specs/sync-status` y `GET /api/skills/inbox`) por proyecto: las peticiones simultáneas comparten el resultado. El listado de incrementos DEBE reutilizar la evaluación de cada carpeta de cambio mientras no cambien el mtime de la carpeta ni el nombre, el mtime o el tamaño de sus entradas, y la de cada worktree ODD y la de los cambios pendientes de archivar mientras no cambien las referencias de git, el `index` del worktree ni los documentos de `odd/tasks`, leídos como ficheros: sin cambios, una ronda NO DEBE lanzar procesos `git`. El Doctor NO DEBE formar parte del sondeo periódico de 60 s: la interfaz lo pide al cargar, al entrar en Ecosistema y tras una operación, y el servidor DEBE reutilizar su resultado durante 5 minutos por proyecto salvo con `force=1`, que envían «Volver a diagnosticar» y las operaciones que cambian el estado. El sondeo de 60 s y el regreso a la pestaña o a la PWA DEBEN refrescar también el tablero de Incrementos, no solo Inicio y las insignias; si ese refresco falla y el tablero ya tenía datos, los conserva. Al volver a la pestaña o a la PWA, la interfaz DEBE refrescar las fuentes del sondeo sin esperar al siguiente ciclo. El sondeo, el regreso a la pestaña o a la PWA y la vuelta al detalle de un incremento desde otra vista de la aplicación DEBEN refrescar también ese detalle, en silencio: solo se repinta si el servidor devuelve otro detalle, no mientras la persona escribe en un campo del detalle, y un fallo conserva lo que se veía. Volver al tablero desde otra vista DEBE refrescarlo como el sondeo; las insignias de la barra lateral no se refrescan al cambiar de ruta.
(Previously: el sondeo y el regreso a la pestaña no refrescaban el detalle abierto, y volver a una vista dentro de la aplicación pintaba lo que había, de modo que un cambio hecho por CLI no se veía hasta recargar la página)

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

#### Scenario: El detalle abierto recoge un cambio hecho por CLI
- **DADO** el detalle de un cambio abierto y su compuerta `integration` aprobada desde la CLI
- **CUANDO** llega el siguiente ciclo del sondeo, se vuelve a la pestaña o se vuelve a ese detalle desde otra vista de la aplicación
- **ENTONCES** la cabecera y la puerta muestran el estado nuevo sin recargar la página
- **Y** si la persona está escribiendo en un campo del detalle, no se repinta hasta el siguiente refresco

### Requirement: Los Errores Internos del Panel se Registran en `ui.log` con una Referencia y No Viajan en la Respuesta (RF-WEB-57)

Toda respuesta 5xx del servidor del panel que nace de un error interno NO DEBE contener el texto de ese error, que puede llevar rutas del disco. El servidor DEBE añadir a `ui.log` una entrada con la fecha, una referencia corta de 8 caracteres hexadecimales, un código estable y el error completo, y la respuesta DEBE llevar ese código y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», precedido, cuando la ruta lo da, de una frase fija sin rutas que dice qué falló. La única excepción es el `502` `integration_failed` de las rutas de integraciones y del alta desde un work item cuando el fallo viene del puerto del plugin: la frase fija DEBE ir seguida del motivo que dio el servicio externo, con los secretos redactados, y nunca del texto que lo envuelve; el resto del mensaje no cambia. Los cuerpos tipados DEBEN conservar sus demás campos (código, continuación, variable de entorno, estado del repositorio). Las causas de las rutas de integraciones y del alta desde un work item DEBEN registrarse con los secretos ya redactados. Los errores 4xx conservan su mensaje. Una prueba del paquete DEBE fallar cuando una respuesta 5xx devuelve el texto de un error fuera de esa excepción.
(Previously: el cuerpo del `502` `integration_failed` tampoco llevaba el motivo del servicio externo.)

#### Scenario: Un error de disco no devuelve la ruta y sí la referencia

- **DADO** una ruta del panel cuyo servicio falla con un error de disco que nombra la ruta de un fichero
- **CUANDO** el servidor responde `500`
- **ENTONCES** el cuerpo lleva el código de la ruta y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», sin la ruta
- **Y** `ui.log` tiene una entrada con esa referencia y el error completo, ruta incluida

#### Scenario: El fallo del servicio externo muestra su motivo con el PAT redactado

- **DADO** una conexión de integraciones cuyo servicio externo falla con un motivo que contiene el PAT
- **CUANDO** el servidor responde `502` con el código `integration_failed`
- **ENTONCES** el cuerpo lleva «el servicio externo devolvió un error:», el motivo con el PAT sustituido por `[redactado]` y la referencia
- **Y** la entrada de `ui.log` con esa referencia lleva la causa con el PAT sustituido por `[redactado]`

#### Scenario: Un fallo de la pasarela que no viene del plugin no viaja en la respuesta

- **DADO** un alta desde un work item cuya pasarela falla con un error propio que nombra una ruta del disco
- **CUANDO** el servidor responde `502` con el código `integration_failed`
- **ENTONCES** el cuerpo lleva la frase fija y la referencia, sin la ruta
- **Y** `ui.log` tiene, bajo esa referencia, el error completo

#### Scenario: Un error de validación conserva su mensaje

- **DADO** una petición con un dato no válido
- **CUANDO** el servidor responde `400`
- **ENTONCES** el cuerpo lleva el mensaje del error de validación
- **Y** no se añade nada a `ui.log`

### Requirement: Búsqueda por Texto en la Pantalla de Incrementos (RF-WEB-58)

Cada elemento de `GET /api/increments` DEBE incluir el campo `external_ref` cuando el cambio procede de un work item: en un cambio SDD, el valor `external_ref` de su `context/work-item.json`; en una feature ODD, el de la línea `external_ref:` de la cabecera de su documento. Sin work item, el campo NO DEBE aparecer. La pantalla de Incrementos DEBE ofrecer un campo de búsqueda que filtre en el cliente, sin nuevas peticiones, por el nombre, el título y la `external_ref` de cada cambio, sin distinguir mayúsculas ni tildes y exigiendo que aparezcan todas las palabras escritas. La búsqueda DEBE combinarse con los filtros de fase y de rol, los contadores de los filtros DEBEN contar solo los cambios que coinciden y, con una búsqueda escrita, la sección de archivados del tablero DEBE mostrarse desplegada. «Quitar filtros» DEBE borrar también la búsqueda.

#### Scenario: Encontrar un archivado por su work item

- **DADO** un cambio archivado cuyo `context/work-item.json` declara `"external_ref": "ado:1234"`
- **CUANDO** se escribe `ado:1234` en el campo de búsqueda de Incrementos
- **ENTONCES** el cambio aparece en la sección de archivados desplegada y los demás que no coinciden no se muestran

#### Scenario: La búsqueda ignora mayúsculas y tildes

- **DADO** una feature ODD titulada «Búsqueda de incrementos»
- **CUANDO** se escribe `busqueda INCREMENTOS`
- **ENTONCES** la feature coincide

#### Scenario: Sin work item no hay `external_ref`

- **DADO** un cambio sin `context/work-item.json`
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** su elemento no incluye el campo `external_ref`

### Requirement: Actualizar Axiom a una Versión Concreta desde Ecosistema (RF-WEB-59)

La tarjeta «Actualizar herramientas» de Ecosistema DEBE ofrecer, junto al canal, un campo «Versión» opcional. Vacío, la actualización DEBE seguir siendo a la última versión del canal elegido. Con una versión, `POST /api/ecosystem/upgrade` DEBE recibirla en `version` y llevar Axiom a esa release, también cuando es anterior a la instalada, con la misma orden que `axiom upgrade --to` (RF-UPD-15): solo Axiom, en el canal estable, con la misma verificación de firma, comentario de confianza y checksum, en el trabajo de actualización en segundo plano y con la cadena `upgrade` ➔ `sync` de siempre. La versión DEBE ser una etiqueta estable exacta (`vX.Y.Z`); cualquier otro valor DEBE rechazarse con `400` y el código `invalid_version` sin lanzar ningún trabajo, y el navegador DEBE rechazarlo antes de enviarlo. La ruta DEBE seguir exenta de la negativa por `axiom.min_version`. Antes de lanzar, el panel DEBE consultar `GET /api/ecosystem/upgrade/min-version?version=vX.Y.Z` y pedir confirmación con el mismo aviso que `axiom upgrade --to`: cada proyecto registrado cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre, su ruta y la mínima que exige, o que el registro de proyectos no se pudo leer. El aviso NO DEBE impedir seguir.

#### Scenario: Volver a una versión anterior desde el panel
- **DADO** un Axiom `v3.11.0` instalado y la release `v3.10.0` publicada y firmada
- **CUANDO** se escribe `v3.10.0` en «Versión», se pulsa «Actualizar» y se confirma
- **ENTONCES** el panel envía `POST /api/ecosystem/upgrade` con `version: "v3.10.0"`
- **Y** el trabajo en segundo plano ejecuta la orden de `axiom upgrade --to v3.10.0` y después la sincronización

#### Scenario: Sin versión, nada cambia
- **DADO** el campo «Versión» vacío
- **CUANDO** se pulsa «Actualizar» con el canal Estable
- **ENTONCES** la petición no lleva `version` y se actualiza a la última versión del canal, sin pedir confirmación

#### Scenario: Versión que no es estable exacta
- **DADO** `3.10.0` o `v3.10.0-rc.1` como versión
- **CUANDO** llega a `POST /api/ecosystem/upgrade`
- **ENTONCES** la respuesta es `400` con el código `invalid_version` y el formato `vX.Y.Z`
- **Y** no se lanza ningún trabajo

#### Scenario: Proyecto que exige una versión mayor
- **DADO** un proyecto registrado cuyo `axiom.yaml` declara `axiom.min_version: 3.11.0`
- **CUANDO** se pide `v3.10.0` en «Versión»
- **ENTONCES** la confirmación nombra ese proyecto, su ruta y la mínima `3.11.0`
- **Y** al confirmar la vuelta atrás continúa

### Requirement: Ajustes del repositorio de specs en multirepo (RF-WEB-60)

En un proyecto `multirepo`, los ajustes por repositorio DEBEN ofrecer el repositorio de specs declarado en `workspace.specs_repository` junto a los de los roles, con sus mismos campos (`integration_branch`, `branch_prefix`, `promotion`, `branch_template`), y el parche DEBE admitir `repositories[<ruta del repositorio de specs>].<campo>`.

#### Scenario: Fijar la integración del repositorio de specs desde Ajustes
- **DADO** un multirepo con `workspace.specs_repository: specs` y `git.integration_branch: develop`
- **CUANDO** se guarda `repositories[specs].integration_branch: main` desde Ajustes
- **ENTONCES** `axiom.yaml` queda con la entrada `{path: specs, integration_branch: main}`
- **Y** no hace falta editar `axiom.yaml` a mano

### Requirement: La atención del panel sigue el status nativo (RF-WEB-61)

El listado de cambios y el detalle de un cambio DEBEN proyectar el `nextRecommended` del status nativo de cada cambio activo cuando puedan leerlo. Con `await-gate`, el cambio NO DEBE figurar como listo para spec, design, verificación global ni archivo, NI como esperando a roles (sin roles pendientes), DEBE señalarse la compuerta pendiente y el panel NO DEBE proponer ninguna orden de agente. Con otro valor, «Listo para design» DEBE exigir `nextRecommended: design`, «Verificación global pendiente» DEBE exigir `nextRecommended: verify` y «Listo para archivar», `nextRecommended: archive`; la orden de agente que propone el panel DEBE ser la de esa ruta (`/sdd-continue` para las fases de planificación, `/sdd-apply`, `/sdd-verify` o `/sdd-archive`), y con `resolve-blockers` NO DEBE proponer ninguna. Si el status no se puede leer, el panel conserva la inferencia por ficheros. En la inferencia por ficheros de un cambio con paradas, un rol cuya compuerta `role-apply:<rol>` está aprobada y sin tareas pendientes NO DEBE figurar como pendiente aunque no tenga `verify-report.<rol>.md`: la revisión por rol es informativa. La consulta del status nativo de una ronda del listado DEBE tener un límite de tiempo total: agotado, los cambios que faltan conservan la inferencia por ficheros en esa ronda y NO DEBEN guardarse en la caché del listado, de modo que la ronda siguiente los consulte.
(Previously: solo el listado proyectaba `nextRecommended`; la orden de agente salía de las banderas de ficheros, de modo que con `await-gate` se proponía `/sdd-apply`, y con `nextRecommended: archive` sin `verify-report.md` el panel seguía diciendo «Verificación global pendiente» y proponía `/sdd-verify`)

#### Scenario: Compuerta spec pendiente
- **DADO** un cambio activo con spec y sin design cuyo status dice `nextRecommended: await-gate` con la compuerta `spec`
- **CUANDO** se abre Inicio
- **ENTONCES** el cambio aparece con «Compuerta spec pendiente» y no con «Listo para design»

#### Scenario: Una compuerta pendiente no deja el cambio esperando a roles
- **DADO** un cambio activo con dos roles con tareas pendientes cuyo status dice `nextRecommended: await-gate`
- **CUANDO** se lista
- **ENTONCES** el cambio no figura como esperando a roles ni tiene roles pendientes
- **Y** señala la compuerta pendiente

#### Scenario: Con una compuerta pendiente no se propone ninguna orden de agente
- **DADO** un cambio multirol con todos sus `role-apply` aprobados cuyo status dice `nextRecommended: await-gate` con la compuerta `integration`
- **CUANDO** se abre Inicio o su detalle
- **ENTONCES** la fila y la cabecera señalan «Compuerta integration pendiente»
- **Y** ninguna de las dos propone una orden de agente

#### Scenario: Tras la última compuerta se propone archivar
- **DADO** un cambio sin `verify-report.md` cuyo status dice `nextRecommended: archive`
- **CUANDO** se abre Inicio o su detalle
- **ENTONCES** el cambio figura como «Listo para archivar» y no con «Verificación global pendiente»
- **Y** la orden propuesta es `/sdd-archive <cambio>`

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

### Requirement: Proyecto configurado por el puntero de workspace (RF-WEB-62)

El panel DEBE considerar configurado un proyecto cuya carpeta registrada tenga un `axiom.yaml` propio o un puntero `.axiom-workspace` que resuelva a uno, con la misma regla en todos sus usos: el selector de proyectos, Inicio, el alta en el hub al arrancar, los roles y la barrera, el repositorio de specs, el respaldo bajo demanda y la sincronización tras actualizar. El `axiom.yaml` que leen es el efectivo que resuelve `workspace.Locate`; una carpeta sin puntero ni `axiom.yaml` propio no está configurada aunque una subcarpeta tenga uno.
(Previously: solo el selector de proyectos seguía la regla; el alta al arrancar, el respaldo y la sincronización tras actualizar exigían un `axiom.yaml` en la carpeta registrada, e Inicio adivinaba el `axiom.yaml` en subcarpetas)

#### Scenario: Multirepo con puntero
- **DADO** un multirepo cuya carpeta maestra solo tiene `.axiom-workspace` y cuyo `axiom.yaml` vive en el repositorio de specs
- **CUANDO** se listan los proyectos del hub
- **ENTONCES** el proyecto no lleva la etiqueta «Sin configurar»

#### Scenario: El panel arranca en la carpeta maestra
- **DADO** la carpeta maestra de un multirepo con solo `.axiom-workspace`
- **CUANDO** el panel arranca en ella
- **ENTONCES** la da de alta en el hub con topología `multirepo`, Inicio la muestra configurada, el respaldo incluye el `axiom.yaml` del repositorio de specs y la sincronización tras actualizar se ejecuta

### Requirement: Enlace de sesión en texto (RF-WEB-63)

`axiom ui --print-url` DEBE imprimir en la salida estándar un enlace de canje de un solo uso, ligado al puerto y con vigencia de 60 s, en lugar de abrir el navegador, tanto con el servidor ya activo como al arrancarlo. El código lo acuña la CLI en su propio proceso: nadie fuera de él lee `panel-secret`. Cuando `axiom ui`, con o sin `--print-url`, se invoca sin `--path` desde una carpeta que no está configurada (RF-WEB-62) y usa en su lugar el proyecto activo del hub, DEBE avisarlo antes del enlace, nombrando la carpeta actual, el proyecto activo y su ruta, y cómo abrir otro (`axiom ui --path <carpeta>`). Con la carpeta configurada o con `--path` NO DEBE dar ese aviso.
(Previously: el panel del proyecto activo del hub se abría o se imprimía su enlace sin aviso cuando la carpeta actual no estaba configurada)

#### Scenario: Servidor ya activo
- **DADO** un panel propio escuchando en el puerto 47711
- **CUANDO** se ejecuta `axiom ui --port 47711 --print-url`
- **ENTONCES** se imprime `http://127.0.0.1:47711/auth?code=…`
- **Y** no se abre ningún navegador ni se escribe la página puente

#### Scenario: Desde una carpeta sin configurar
- **DADO** el proyecto activo del hub «Activo» y una carpeta actual sin `axiom.yaml` ni puntero que resuelva
- **CUANDO** se ejecuta `axiom ui --print-url` sin `--path`
- **ENTONCES** antes del enlace se imprime un aviso que nombra la carpeta actual y el proyecto «Activo» con su ruta
- **Y** el enlace es el del panel de «Activo»

### Requirement: La barra de repositorios sigue el proyecto abierto (RF-WEB-64)

Al cambiar de proyecto, la lista «Estado de los repositorios del proyecto» de la barra lateral DEBE dejar de mostrar los repositorios del proyecto anterior y volver a pedir el estado del nuevo. Una respuesta de una petición lanzada antes del cambio NO DEBE publicarse.

#### Scenario: Cambio de un multirepo a un embebido
- **DADO** el panel abierto en un multirepo con los repositorios `specs`, `backend` y `frontend`
- **CUANDO** se cambia a un proyecto `monorepo-embedded`
- **ENTONCES** la barra muestra solo el repositorio del proyecto nuevo

### Requirement: El formulario de `integration` pide Commit solo con `pr_merged` (RF-WEB-65)

El formulario de evidencia de la compuerta `integration` del panel DEBE mostrar y enviar los campos Commit y Rama base solo con la clase `pr_merged`, la única cuyo registro los guarda (RF-ARC-19), y el campo Texto solo con `deployment` y `attestation`. Un campo que la clase elegida no guarda NO DEBE verse ni enviarse, aunque se hubiera escrito antes de cambiar de clase.
(Previously: solo el campo Commit dependía de la clase; Rama base y Texto se mostraban y enviaban con cualquier clase)

#### Scenario: Atestación con un commit escrito
- **DADO** el formulario de `integration` con la clase `pr_merged` y un commit escrito
- **CUANDO** se cambia la clase a `attestation` y se aprueba
- **ENTONCES** el campo Commit está oculto
- **Y** la evidencia enviada no lleva `commit`

#### Scenario: Despliegue con una rama base escrita
- **DADO** el formulario de `integration` con la clase `pr_merged`, un commit y una rama base escritos
- **CUANDO** se cambia la clase a `deployment`, se escribe el entorno en Texto y se aprueba
- **ENTONCES** los campos Commit y Rama base están ocultos
- **Y** la evidencia enviada lleva `text` y no lleva `commit` ni `baseRef`

#### Scenario: PR fusionada con un texto escrito
- **DADO** el formulario de `integration` con la clase `attestation` y un texto escrito
- **CUANDO** se cambia la clase a `pr_merged`, se escribe el commit y se aprueba
- **ENTONCES** el campo Texto está oculto
- **Y** la evidencia enviada no lleva `text`

### Requirement: Todo Campo de Ruta del Panel Ofrece el Explorador de Carpetas (RF-WEB-66)

Cada campo editable del panel que pide una ruta de carpeta DEBE ofrecer un botón que abre el explorador de carpetas: la carpeta del proyecto, los repositorios de los roles y la raíz de worktrees del alta, la raíz de worktrees de las preferencias personales y las claves de ruta editables del catálogo de ajustes (hoy, `sdd.legacy_sources`). El catálogo DEBE declarar qué claves son rutas de carpeta y respecto a qué carpeta son relativas (la raíz del workspace), y `GET /api/settings` DEBE publicar esa carpeta base; al elegir una carpeta dentro de la base, el campo DEBE recibir la ruta relativa y, fuera de ella, la absoluta. Una clave de solo lectura no lleva el botón. En una lista de rutas, la carpeta elegida DEBE añadirse como una línea nueva si no estaba.

#### Scenario: Añadir una ruta de legado
- **DADO** un proyecto en `C:\repos\p` con `sdd.legacy_sources` de una línea, abierto en Ajustes
- **CUANDO** el usuario pulsa explorar en esa clave y elige `C:\repos\p\docs\legado`
- **ENTONCES** la lista gana la línea `docs/legado`

#### Scenario: Elegir la raíz de worktrees
- **DADO** el modal de alta o las preferencias personales de Ajustes
- **CUANDO** el usuario pulsa explorar junto a la raíz de worktrees y elige una carpeta
- **ENTONCES** el campo queda con su ruta absoluta

