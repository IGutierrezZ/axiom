# ODD: errores internos del panel saneados, con referencia y detalle en `ui.log`

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-panel-errores.md`, en la rama `inc/f2-panel-errores` (worktree `C:\repos\axiom-wt\f2-panel-errores\axiom`, creado desde `origin/main` `b99d5ae26` el 2026-12-04).
> Espejo de recuperación en Engram: topic `odd/f2-panel-errores/tasks`, proyecto `axiom`.
> **Estado:** PR #428 abierta (https://github.com/IGutierrezZ/axiom/pull/428); T1–T4 hechas. T4 en `5abc27005`.

## Objetivo

Que ninguna respuesta 5xx del panel (`internal/dashboard`) devuelva el texto de un error de Go, que a menudo lleva rutas del disco. Cada error interno se registra completo en `ui.log` con una referencia corta, y la respuesta lleva un código estable y el mensaje «Error interno (ref. …); detalle en ui.log». Una guarda impide reintroducir `err.Error()` en una respuesta 5xx.

## Problema y porqué

- Unas 40 respuestas 5xx del panel devuelven `err.Error()` tal cual. El servidor solo escucha en local, lo que mitiga el riesgo, pero el texto puede acabar en capturas de pantalla o en informes de errores.
- Decisión del usuario (2026-12-03): todos los 5xx en esta PR; los 400 de validación se quedan como están.

## Revalidación contra `main` (`b99d5ae26`, 2026-12-04)

- `internal/dashboard/server.go` tiene hoy 49 `err.Error()` (no 40), de los que 23 van en respuestas 500 (`:362`, `:464`, `:571`, `:584`, `:645`, `:734` con estado variable, `:803`, `:816`, `:835`, `:898`, `:943`, `:957`, `:982`, `:1037`, `:1052`, `:1093`, `:1109`, `:1134`, `:1314`…). El resto son 400, 404 y 409, fuera de alcance.
- Fuera de `server.go`, dentro de `internal/dashboard`, también hay 5xx con texto de error: `settings_api.go:54` y `:207`, `worktree_prefs.go:163`, `integrations_api.go:109`, `service_integrations.go` (`secret_store_failed`, `identity_store_failed`, `integration_failed` 502), `service_workitem.go` (`project_unresolved`, `ensure_failed`, `folder_write_failed`, `integration_failed` 502), `service_gates.go` (`gate_record_failed`, `gate_publish_failed`) y `service_marks.go` (`marks_write_failed`).
- Cuatro 500 llevan un DTO de resultado en lugar de `{"error"}`: instalar agente (`AgentInstallResponse.Error`), pull de repositorio (`RepoPullResultDTO.Message` y `Output`), sincronizar y restaurar respaldo (`EcosystemActionResponse.Error` y `Output`).
- `write_failed` de `PUT /api/settings` viene tipado de `internal/settings`, pero su mensaje incrusta el error de E/S con `%v`.
- L-05 ya está en `main` (#414): `ui.log` se crea con `0o600` y su carpeta con `0o700` (`internal/dashboard/uilog.go:19`, `:33-36`). No se repite.
- El JS del panel muestra `data.error` y, si no hay, `data.message` (`assets/js/core/api.js:48-55`): el mensaje nuevo se ve igual que antes, solo más corto.

## Alcance autorizado

- Función común en `internal/dashboard` que registra el error en `ui.log` con referencia y compone el mensaje saneado, y su uso en todas las respuestas 5xx con texto de error del paquete.
- Los sobres tipados (integraciones, alta desde work item, marcas y puertas) guardan la causa aparte del mensaje y el servidor la sanea al responder un 5xx.
- `internal/settings`: `write_failed` separa la causa (con rutas) del mensaje, que sigue diciendo si el reemplazo llegó a producirse.
- Guarda en prueba Go.
- Delta de la spec viva (`local-web-dashboard`) donde exige el texto del error en un 500.
- **Fuera de alcance:**
  - los 400, 404, 409 y 422 con `err.Error()`;
  - los 5xx con mensaje fijo sin texto de error (pasarela ausente 503, tiempo agotado 504, assets e iconos, resumen demasiado grande);
  - los mensajes de error dentro de respuestas 200 (trabajo de actualización, relanzamiento, salida de `sync` y de `restore`, diagnóstico): no son respuestas 5xx.

## Decisiones

- **Firma.** `respondError(w, status, code, err)` sobre el `respondJSON` existente. Con un estado 5xx responde `{"code", "error"}` con el mensaje saneado; por debajo de 500 conserva el `{"error": err.Error()}` de siempre, para los sitios cuyo estado depende del error (`nameErrorStatus`). Los sobres tipados y los DTO usan `internalErrorMessage(lead, code, err)`, que registra y devuelve el texto; `lead` es una frase fija sin rutas que da contexto («no se pudo registrar la decisión»), y el mensaje queda «<lead>. Error interno (ref. …); detalle en ui.log».
- **Registro.** Se escribe directamente en `ui.log` (`OpenUILog`, modo añadir, una línea por error), no en la salida de error: con `axiom ui` en primer plano la salida de error es la terminal y el mensaje «detalle en ui.log» sería falso. Las pruebas sustituyen el destino por un campo del `Server`. Las causas de integraciones y del alta desde work item se registran ya redactadas: `ui.log` nunca recibe un secreto.
- **Referencia.** 8 caracteres hexadecimales de `crypto/rand`.
- **Guarda: prueba Go con `go/ast` en `internal/dashboard`, no entrada de `scripts/pre-pr-guards.txt`.** Una llamada a `.Error()` y un estado 5xx suelen ir en líneas distintas o en expresiones anidadas (`nameErrorStatus(err, http.StatusInternalServerError)`), que un patrón de texto no ve. La prueba recorre cada llamada, literal compuesto y asignación de los ficheros de producción del paquete y falla si mezcla un estado 5xx (constante `http.Status*` o literal 5xx) con una llamada `.Error()`. No hace falta añadirla a `pre-pr-guards.txt`: solo vigila su propio paquete, así que cualquier cambio que la rompa toca `internal/dashboard` y la ejecuta la regla de pruebas localizadas.
- **Spec viva.** RF-WEB-01 y RF-WEB-14 exigían el motivo o la causa real en el cuerpo del 500, y RF-WEB-19 el error de E/S en `write_failed`. La causa se conserva, pero en `ui.log` bajo la referencia: el delta lo recoge.

## Tareas

| ID | Tarea | Ruta | Comprobación |
|---|---|---|---|
| T1 | [x] Función común (`respondError`, `internalErrorMessage`, registro en `ui.log`) y migración de los 5xx de `server.go`, `settings_api.go`, `worktree_prefs.go` e `integrations_api.go`, incluidos los DTO y `write_failed` de `internal/settings` | inline | `go test ./internal/dashboard ./internal/settings -run` acotado |
| T2 | [x] Sobres tipados: integraciones, alta desde work item, marcas y puertas | inline | `go test ./internal/dashboard -run` acotado |
| T3 | [x] Guarda `go/ast` contra `.Error()` en respuestas 5xx | inline | la guarda pasa sobre el paquete y falla con un ejemplo |
| T4 | [x] Spec viva e integración (`axiom archive integrate --odd f2-panel-errores`) | inline | `axiom archive integrate` sin errores |

TDD: desactivado (sin configuración de proyecto ni de sesión). Comprobaciones funcionales por tarea con `go test` acotado.

## Criterios de aceptación

- Un error de disco con ruta en un 5xx no devuelve la ruta y sí la referencia; `ui.log` recibe el error completo con esa misma referencia.
- La guarda falla con un `err.Error()` en un 500.
- Los 400 de validación no cambian.

## Progreso y evidencias

- **T1** — `e34344e9f`. `respondError` y `internalErrorMessage` en `internal/dashboard/internal_error.go`; 20 sitios `{"error": err.Error()}` con 500 pasan a `respondError` con un código por ruta (`projects_unreadable`, `workspace_unreadable`, `doctor_failed`…). Los DTO de instalar agente, pull, sincronizar y restaurar conservan su informe sin la causa ni la salida. `write_failed` de `internal/settings` lleva la causa en `Error.Cause`. Hallazgo: la migración al acumulativo respondía 500 con el rechazo `wrong_branch` de la guarda A; ahora es 409 con `conflictBody`, como el alta (RF-WEB-09), para no perder el código. Las pruebas del panel escriben `ui.log` en el HOME aislado (`XDG_CACHE_HOME` en `main_test.go`). `go test ./internal/settings` y `go test ./internal/dashboard -run '...'` (nuevas, agentes, migración, ajustes, integraciones): ok.
- **T2** — `f312ccb66`. `integrationsError`, `workItemFailure` y `MarksRefusal` guardan `cause` aparte; `respondIntegrationsError`, `respondWorkItemFailure` y `respondMarksRefusal` la registran y componen el mensaje. Las pruebas de redacción comprueban ahora que el cuerpo no lleva el PAT y que `ui.log` recibe la causa con `[redactado]`. `go test ./internal/dashboard -run 'Integrations|WorkItem|Gate|Marks|Secret|Canary|Settings|RespondError|InternalError'`: ok.
- **T3** — `c3709cac9`. `TestNoErrorTextInServerErrorResponses` (pasa sobre el paquete) y `TestErrorTextGuardFindsEachServerErrorShape` (ocho formas detectadas, cuatro que pasan): ok.
- **T4** — delta de `local-web-dashboard` integrada con `axiom archive integrate --odd f2-panel-errores` (`prov:WEB:1` → `RF-WEB-57`).
- **Pendiente de valorar (fuera de esta PR):** con «todos los 5xx», el 502 `integration_failed` (probar conexión, descubrir, alta desde work item) ya no muestra el motivo que da el tracker; queda en `ui.log`. Si resulta incómodo, se puede exceptuar el texto de `integrations.PortError`, que el plugin ya devuelve saneado.

## Spec viva

Añade el requisito general de los errores internos del panel y modifica los dos que exigían el texto del error en el cuerpo de un 500: el escenario de error de RF-WEB-01 y el fallo de instalación de RF-WEB-14 (la causa se conserva, pero en `ui.log`). RF-WEB-19 no cambia: el mensaje de `write_failed` sigue diciendo si el reemplazo llegó a producirse.

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Los Errores Internos del Panel se Registran en `ui.log` con una Referencia y No Viajan en la Respuesta (RF-WEB-57)

Toda respuesta 5xx del servidor del panel que nace de un error interno NO DEBE contener el texto de ese error, que puede llevar rutas del disco. El servidor DEBE añadir a `ui.log` una entrada con la fecha, una referencia corta de 8 caracteres hexadecimales, un código estable y el error completo, y la respuesta DEBE llevar ese código y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», precedido, cuando la ruta lo da, de una frase fija sin rutas que dice qué falló. Los cuerpos tipados DEBEN conservar sus demás campos (código, continuación, variable de entorno, estado del repositorio). Las causas de las rutas de integraciones y del alta desde un work item DEBEN registrarse con los secretos ya redactados. Los errores 4xx conservan su mensaje. Una prueba del paquete DEBE fallar cuando una respuesta 5xx devuelve el texto de un error.

#### Scenario: Un error de disco no devuelve la ruta y sí la referencia

- **DADO** una ruta del panel cuyo servicio falla con un error de disco que nombra la ruta de un fichero
- **CUANDO** el servidor responde `500`
- **ENTONCES** el cuerpo lleva el código de la ruta y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», sin la ruta
- **Y** `ui.log` tiene una entrada con esa referencia y el error completo, ruta incluida

#### Scenario: El fallo del servicio externo llega redactado a `ui.log`

- **DADO** una conexión de integraciones cuyo servicio externo falla con un texto que contiene el PAT
- **CUANDO** el servidor responde `502` con el código `integration_failed`
- **ENTONCES** el cuerpo no contiene el PAT ni el texto del fallo
- **Y** la entrada de `ui.log` con la referencia del mensaje lleva la causa con el PAT sustituido por `[redactado]`

#### Scenario: Un error de validación conserva su mensaje

- **DADO** una petición con un dato no válido
- **CUANDO** el servidor responde `400`
- **ENTONCES** el cuerpo lleva el mensaje del error de validación
- **Y** no se añade nada a `ui.log`

## MODIFIED Requirements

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

### Requirement: Instalar un Agente en el Proyecto Activo desde el Dashboard (RF-WEB-14)

El servidor DEBE exponer `POST /api/agents/install` con un cuerpo `{"agent": "<id>"}` que instala ese único agente en el proyecto activo con el mismo núcleo que `axiom install --scope workspace --agent <id>`, sin depender del directorio actual del proceso. La instalación DEBE añadir el agente a `installed_agents` del estado del proyecto sin quitar los ya registrados. Antes de escribir nada, el servidor DEBE rechazar con `400` y el motivo un agente vacío, desconocido, no seleccionable o sin modo workspace, y con `409` una petición cuya raíz activa no es un proyecto de Axiom (sin marcador de workspace en ella). Un fallo de la instalación DEBE responder `500` con `success: false`, un `message` que nombra el agente y en `error` el mensaje de error interno con su referencia; la causa real (la orden que falló y por qué) DEBE conservarse en `ui.log` bajo esa referencia. Las instalaciones concurrentes DEBEN ejecutarse de una en una.
(Previously: el `error` del `500` llevaba la causa real en lugar de un mensaje genérico.)

La pantalla Ecosistema DEBE mostrar un bloque «Agentes» con dos marcas por agente, detectado en el equipo e instalado en el proyecto, y un botón «Instalar» en los que no están instalados. La lista DEBE omitir los agentes que Axiom no admite y los que no admiten el ámbito workspace, salvo que ya figuren instalados en el proyecto. El bloque DEBE ofrecer «Detectar de nuevo», que vuelve a consultar `GET /api/agents` y repinta solo ese bloque. Antes de llamar a la API de instalación, la interfaz DEBE pedir confirmación explicando que la instalación escribe en el repositorio y, según el agente, en la carpeta de usuario. Tras instalar, la interfaz DEBE refrescar la lista y el diagnóstico del Doctor.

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
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-57
    capability: local-web-dashboard
    requirement: Los Errores Internos del Panel se Registran en `ui.log` con una Referencia y No Viajan en la Respuesta (RF-WEB-57)
```
