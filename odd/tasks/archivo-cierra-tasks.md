# ODD: el archivo cierra el work item y las Tasks con aprobación previa (archivo-cierra-tasks)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/archivo-cierra-tasks.md`. Espejo Engram: `odd/archivo-cierra-tasks/tasks`.
> Rama: `inc/archivo-cierra-tasks` · worktree `C:\repos\axiom-wt\archivo-cierra-tasks\axiom` · base `origin/main` `7dc46c5e1`.

## Objetivo

Decisión pendiente H-57 de S11 (PR #459), resuelta por la persona: «cuando se archiva un incremento y se resuelve su user story, primero preguntaría para hacer el cambio, pero sería pasar a resolve la user story y a closed las tasks. Pero previa aprobación del usuario de que quiero que el archive realice esos cambios en azure.»

Al archivar un cambio con un work item de origen, el work item pasa a su estado de archivo (`Resolved` en KVP25) y todas las Tasks de rol pasan a `Closed`, **solo** si la persona lo aprueba antes. Sin aprobación, o sin respuesta, no se escribe nada en Azure DevOps y el archivado sigue adelante.

## Problema

- Hoy (RF-ADO-26) `Deliver` del evento `archive` transiciona en silencio el work item de origen a `work_item_state_archive` al ejecutar `axiom sdd publish --archive`, sin preguntar (`internal/integrations/azuredevops/deliver.go:139`, `deliverArchive`; emisión en `internal/cli/sdd_publish.go:105` → `emitArchiveEvent`, `internal/cli/integrations_events.go:233`).
- Las Tasks de rol se quedan en `task_state_apply_approved` (en F6, la Task 6781 se quedó en Tech Review): nadie las cierra.
- `task_state_close` no sirve como destino: por defecto vale lo mismo que `task_state_apply_approved` (`lifecycle.go:50`) y es el cierre del rol en `continuous` (`internal/cli/integrations_time.go:322`).
- Los eventos del ciclo de vida no tienen dry-run (H-82, candidato C2 de S11): un evento no puede pedir aprobación antes de escribir.

## Exploración (en `7dc46c5e1`)

- El evento `archive` se despacha desde `sdd publish --archive` tras publicar, de forma duradera, y nunca cambia la salida ni el código del verbo (`sdd_publish.go:103-110`). Un despacho de la outbox no puede esperar una respuesta de la persona.
- Los verbos de tracker (`summary push`, `tasks create`, `time record`) comparten `trackerTarget` (`internal/cli/integrations_lifecycle.go`): carpeta (ordinaria o, con `AllowArchived`, archivada), plugin activo con el puerto de Tasks (sin él, `not_applicable` con código 0 y sin red), vínculo del work item y estilo. `summary push` ya admite la carpeta archivada.
- `--dry-run` de S11 (RF-INT-35): `integrations.WithDryRun` en el contexto; `Client.UpdateWorkItem` anota el PATCH y devuelve `integrations.ErrDryRun` sin enviarlo (`internal/integrations/azuredevops/workitems.go:188`).
- `TransitionTask` (puerto de Tasks) solo conoce el tipo `Task`; el work item de origen es de otro tipo (User Story, Bug), con sus propios estados. La lógica de `deliverArchive` (leer el elemento, los estados de su tipo, no escribir si ya está, no reabrir uno cerrado, `StateUnknownError` con los estados válidos) sirve para los dos.
- Los vínculos de Task por rol están en `integrations.yaml` de la carpeta del cambio (`integrations.TaskLinks`), que viaja a la carpeta archivada.
- La doctrina del orquestador está en `internal/assets/skills/_shared/sdd-orchestrator-sections.md` («Tracker writes») y en `internal/assets/skills/sdd-archive/SKILL.md:338`; los goldens de `testdata/golden/` la reflejan.

## Decisiones

- **El evento `archive` deja de escribir.** El plugin sigue escuchándolo (no cambia el catálogo de eventos ni la cola archivada de RF-INT-19), pero `Deliver` responde sin red, con éxito y con el aviso `archive_close_manual`, que nombra el verbo nuevo. Una operación `archive` encolada por una versión anterior se drena igual, sin escribir.
- **Verbo nuevo `axiom integrations archive close --change <c> [--dry-run] [--json]`**, de la familia de los verbos de tracker y con su precondición común. Solo actúa sobre la carpeta archivada. Con `--dry-run` es la vista previa: hace las lecturas, no escribe nada y lista qué elementos cambiarían (`planned`) y a qué estado, con `plannedWrites`. Sin `--dry-run` aplica solo lo que no está ya en el destino. Salida `axiom.integrations-archive/v1`.
- **Puerto `TransitionItem`** en `integrations.TaskTracker`: lleva un elemento cualquiera (work item de origen o Task) a un estado de su tipo, sin retroceder ni reabrir; en dry-run devuelve `Planned` sin error. Reutiliza la lógica de `deliverArchive`, que desaparece.
- **Clave nueva `task_state_archive`**, por defecto `Closed`, distinta de `task_state_close`. El work item sigue usando `work_item_state_archive`; sin ella, el work item no cambia (resultado `skipped`).
- **La pregunta la hace el orquestador**, una vez por archivo y en los dos estilos: al terminar `archive`, tras `summary push`, ejecuta la vista previa; si hay algo `planned`, presenta los elementos con su estado actual y el de destino y pregunta. Solo con un sí explícito ejecuta el verbo sin `--dry-run`, una vez. Con un no o sin respuesta no ejecuta nada. Sin plugin (`not_applicable`) o sin nada `planned`, no pregunta. La aprobación nunca se infiere, tampoco en `continuous`.
- El verbo se detiene en el primer error (rechazo tipado, código 1): los elementos ya tratados conservan su resultado en la salida. Un estado inexistente es `state_unknown` con los estados válidos, como hoy.

## Alcance autorizado

- `internal/integrations` (`tasks.go`, `integrationstest/tasks.go`, `tasks_test.go`), `internal/integrations/azuredevops` (`deliver.go`, `lifecycle.go` o fichero nuevo del puerto, con sus pruebas), `internal/integrations/manifest/azuredevops.go` y sus pruebas.
- `internal/cli`: verbo nuevo (`integrations_archive.go`), enrutado en `integrations.go`, ayuda de `summary push`, con pruebas.
- Doctrina: `internal/assets/skills/_shared/sdd-orchestrator-sections.md`, `internal/assets/skills/sdd-archive/SKILL.md` y los goldens afectados.
- Documentación: `docs/manual-de-inicio.md`, `axiom.example.yaml`.
- Spec viva por `axiom archive integrate --odd archivo-cierra-tasks`: `azure-devops-adapter` (RF-ADO-02, RF-ADO-26, nuevo), `integration-plugins` (nuevo), `sdd-orchestrator-assets` (RF-ORQ-29), `sdd-archive-lifecycle` (RF-ARC-16).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: TDD desactivado; se ejecutan las comprobaciones funcionales de cada tarea. Ejecutor: `go test ./internal/<paquete>/ -run '<pruebas>'`, solo paquetes tocados. La suite completa la pasa la CI. No se compilan binarios (Cortex). Ninguna prueba toca Azure DevOps real: servidor `adotest` y fakes.

## Tareas

Ruta: directa en línea para todas (unidades entendidas, sin escritor delegado ni explorador: la exploración cupo en el presupuesto). Previsión: ~700 líneas.

- [x] **T1 · Puerto y adaptador** `TransitionItem` en el puerto de Tasks (ADO y fakes), clave `task_state_archive` en el manifiesto, `Deliver` de `archive` sin red con el aviso `archive_close_manual`. `go test ./internal/integrations/azuredevops/ -run 'TestDeliver|TestTransitionItem|TestLifecycleConfig'`, `./internal/integrations/manifest/`, `./internal/integrations/`, `./internal/workspace/` (con `-run`) y `./internal/sizeratchet/`: ok. Commit `a11359ee5`.
- [x] **T2 · Verbo** `axiom integrations archive close` con `--dry-run`, salida JSON y texto, rechazos y `not_applicable`. `go test ./internal/cli/ -run 'TestIntegrations|TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign|TestRepositorySpecIDsAreUnique'`: ok (la prueba de la lista de subcomandos de `integrations` incluye ahora `archive`). Commit `b755c8ba1`.
- [x] **T3 · Doctrina y documentación** pregunta del orquestador al terminar `archive`, `sdd-archive`, goldens, manual, ejemplo y ayuda de `summary push`. `go test ./internal/components/ -run Golden -update` (11 goldens, una línea cada uno), `./internal/assets/`, `./internal/components/`, `./internal/workspace/ -run Doc` y `./internal/cli/ -run TestIntegrationsSummary`: ok. Commit `ff20bd810`.
- [x] **T4 · Cierre** `axiom archive integrate --odd archivo-cierra-tasks`: compuestas `azure-devops-adapter` (RF-ADO-02, RF-ADO-26, RF-ADO-29 nuevo), `integration-plugins` (RF-INT-37 nuevo), `sdd-orchestrator-assets` (RF-ORQ-29) y `sdd-archive-lifecycle` (RF-ARC-16). `go test ./internal/cli/ -run TestRepositorySpecIDsAreUnique` y `./internal/idmigration/ -run TestRepositoryLegacyIDResidues`: ok. Commit de cierre en esta misma rama.

## Criterios de aceptación

- `sdd publish --archive` con el plugin activo no envía ninguna petición a Azure DevOps y avisa del verbo nuevo.
- `archive close --dry-run` no escribe nada y lista el work item (`Active` → `Resolved`) y cada Task (`Tech Review` → `Closed`) como `planned`.
- `archive close` lleva el work item a `work_item_state_archive` y las Tasks a `task_state_archive`; lo que ya está en el destino no recibe escritura; sin Tasks, solo el work item.
- Un estado inexistente termina en `state_unknown` con los estados válidos.
- Sin plugin activo, `not_applicable` con código 0 y sin red.
- La doctrina pregunta una vez, también en `continuous`, y solo ejecuta con un sí explícito.

## Spec viva

### Capacidad: azure-devops-adapter

```openspec
## MODIFIED Requirements

### Requirement: Configuración `integrations.azure-devops` y Secreto `pat` (RF-ADO-02)

El bloque `integrations.azure-devops` de `axiom.yaml` DEBE aceptar las claves `organization`, `project`, `team`, `item_keys`, `task_state_start`, `task_state_apply_approved`, `task_state_close`, `task_state_archive`, `work_item_state_archive`, `req_tag_prefix`, `req_tag_max`, `workday_hours` y `workdays` (y la reservada `enabled`) y NO DEBE contener secretos ni datos personales. `item_keys` DEBE ser una lista de cadenas `Tipo=Prefijo`, donde `Tipo` es el nombre del tipo de work item tal y como lo devuelve el tracker y `Prefijo` es un token ASCII alfanumérico no vacío y corto, apto como inicio de un nombre de rama; un elemento malformado, un `Tipo` o un `Prefijo` duplicado o un `Prefijo` no válido DEBE ser un error de carga que nombra la clave y el elemento. Sin `item_keys`, DEBE aplicarse el valor por defecto documentado en el diseño y en `axiom.example.yaml`. Las claves nuevas DEBEN tener estos tipos y valores por defecto, todos documentados en `axiom.example.yaml`: `task_state_start` (cadena no vacía, por defecto `Active`), `task_state_apply_approved` (cadena no vacía, por defecto `Tech Review`), `task_state_close` (cadena no vacía, estado de la Task al cerrar el rol en `continuous`, por defecto el mismo valor que `task_state_apply_approved`), `task_state_archive` (cadena no vacía, estado al que pasan las Tasks de rol cuando la persona aprueba cerrar el archivo con `axiom integrations archive close`, por defecto `Closed`; es independiente de `task_state_close`), `work_item_state_archive` (cadena no vacía, sin valor por defecto: sin él el work item no cambia de estado al cerrar el archivo), `req_tag_prefix` (cadena no vacía de hasta 100 caracteres sin `,` ni `;`, por defecto `req:`, y que NO DEBE empezar por `axiom:` ni por `axiom-task:`), `req_tag_max` (entero entre 1 y 100, con el valor por defecto que fija el diseño y documenta el ejemplo), `workday_hours` (entero entre 1 y 24, por defecto 8) y `workdays` (lista de cadenas no vacía sin duplicados tomadas de `mon`, `tue`, `wed`, `thu`, `fri`, `sat` y `sun`, por defecto de `mon` a `fri`). Un valor fuera de dominio DEBE ser un error de carga que nombra la clave y el valor. La existencia de un estado en el proceso del proyecto NO se valida al cargar, sino al entregar (RF-ADO-14). Una clave desconocida DEBE ser un error de carga. El PAT DEBE obtenerse únicamente del almacén de secretos del marco de integraciones (keyring en Windows y macOS, solo entorno en Linux) en el momento de cada llamada, nunca de `axiom.yaml`. La URL base DEBE construirse como `https://dev.azure.com/{organization}` desde `organization` y NO DEBE ser configurable.

(Previously: el bloque solo aceptaba `organization`, `project`, `team`, `item_keys` y `enabled`)

#### Scenario: Bloque válido
- **DADO** un `axiom.yaml` con `integrations.azure-devops` que declara `organization`, `project` y `team`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga termina sin error

#### Scenario: Clave desconocida
- **DADO** un `axiom.yaml` con `integrations.azure-devops.base_url`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave `base_url`

#### Scenario: Clave que parece un secreto
- **DADO** un `axiom.yaml` con `integrations.azure-devops.pat`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error tipado

#### Scenario: El PAT se resuelve en cada llamada
- **DADO** una fuente de secretos sustituible que cuenta las consultas y el cliente configurado con ella
- **CUANDO** el cliente realiza dos peticiones
- **ENTONCES** la fuente se consulta en cada una de ellas

#### Scenario: Secreto ausente
- **DADO** una fuente de secretos que no contiene `pat`
- **CUANDO** el cliente intenta realizar una petición
- **ENTONCES** devuelve un error tipado que nombra el secreto `pat` y la variable `AXIOM_INTEGRATION_AZURE_DEVOPS_PAT`
- **Y** no se envía ninguna petición HTTP

#### Scenario: `item_keys` válido
- **DADO** un `axiom.yaml` con `item_keys: ["User Story=US", "Bug=BUG"]`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga termina sin error y el tipo `User Story` tiene el prefijo `US`

#### Scenario: `item_keys` malformado
- **DADO** un `axiom.yaml` con `item_keys: ["User Story"]`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra `item_keys` y el elemento `User Story`

#### Scenario: Prefijo o tipo duplicado
- **DADO** un `axiom.yaml` con `item_keys: ["User Story=US", "Bug=US"]` o con dos entradas del mismo tipo
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave y el elemento duplicado

#### Scenario: Prefijo no apto para una rama
- **DADO** un `axiom.yaml` con `item_keys: ["Bug=B/U..G"]`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra el prefijo

#### Scenario: Valores por defecto de las claves nuevas
- **DADO** un bloque sin ninguna de las claves nuevas
- **CUANDO** se carga el workspace
- **ENTONCES** el estado de inicio es `Active`, el de apply aprobado y el de cierre son `Tech Review`, el de las Tasks al cerrar el archivo es `Closed`, el prefijo de etiquetas es `req:`, la jornada es de 8 horas y los días laborables son de lunes a viernes
- **Y** no hay estado de archivado configurado

#### Scenario: Claves nuevas válidas
- **DADO** un bloque con `task_state_start: Doing`, `work_item_state_archive: Closed`, `workday_hours: 6` y `workdays: [mon, tue, wed, thu]`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga termina sin error y los valores quedan disponibles para el plugin

#### Scenario: Jornada fuera de dominio
- **DADO** un bloque con `workday_hours: 0` o con `workday_hours: 25`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave `workday_hours` y el valor

#### Scenario: Día laborable desconocido o repetido
- **DADO** un bloque con `workdays: [mon, funday]` o con `workdays: [mon, mon]`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave `workdays` y el elemento

#### Scenario: Prefijo de etiquetas en conflicto con las marcas de Axiom
- **DADO** un bloque con `req_tag_prefix: "axiom:"`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave `req_tag_prefix`

#### Scenario: Tope de etiquetas fuera de dominio
- **DADO** un bloque con `req_tag_max: 101`
- **CUANDO** se carga el workspace
- **ENTONCES** la carga falla con un error que nombra la clave `req_tag_max` y el valor

### Requirement: Transición del Work Item al Archivar (RF-ADO-26)

`Deliver` NO DEBE escribir en el tracker en el evento `archive` ni hacer ninguna petición: el work item de origen y las Tasks de rol solo cambian de estado con `axiom integrations archive close` (RF-INT-37), que el orquestador ejecuta tras la aprobación explícita de la persona (RF-ORQ-29). La entrega DEBE terminar con éxito y devolver el aviso tipado `archive_close_manual`, que nombra `axiom integrations archive close --change <cambio> --dry-run` para ver qué cambiaría y la misma orden sin `--dry-run` para aplicarlo. Una operación `archive` ya encolada por una versión anterior DEBE drenarse igual, sin escribir. La entrega NO DEBE devolver vínculos ni imputaciones (RF-INT-21).

#### Scenario: Archivar no escribe en el tracker
- **DADO** `work_item_state_archive` igual a `Resolved`, el WI 100 en `Active` y su Task 200 en `Tech Review`
- **CUANDO** se entrega el evento `archive`
- **ENTONCES** el servidor no recibe ninguna petición y la entrega termina con éxito
- **Y** el aviso `archive_close_manual` nombra `axiom integrations archive close`

#### Scenario: La entrega no devuelve vínculos
- **DADO** una entrega `archive` con éxito
- **CUANDO** termina
- **ENTONCES** no devuelve vínculos ni imputaciones

## ADDED Requirements

### Requirement: Transición de un Elemento al Cerrar el Archivo (RF-ADO-29)

El adaptador DEBE implementar `TransitionItem` del puerto de Tasks: lleva el elemento pedido (el work item de origen o una Task) al estado pedido de su propio tipo. DEBE leer el elemento, su tipo y los estados de ese tipo antes de escribir. Un estado que no existe en el tipo DEBE terminar en el error tipado `StateUnknownError`, que lista los estados válidos, sin escribir. Si el elemento ya está en el estado destino NO DEBE escribir (resultado sin cambio). Si está en otro estado de la categoría `Completed` o `Removed` NO DEBE reabrirlo: no escribe y devuelve el aviso `work_item_state_kept` o `task_state_kept`. En otro caso DEBE escribir el estado con un único PATCH con test `/rev` por el cliente único (RF-ADO-27). En dry-run (RF-INT-35) el PATCH DEBE anotarse sin enviarse y el resultado DEBE marcar el elemento como previsto, sin error.

#### Scenario: Transición de una Task
- **DADO** la Task 200 en `Tech Review` y el estado `Closed` en los estados del tipo `Task`
- **CUANDO** se pide `TransitionItem` de la Task 200 a `Closed`
- **ENTONCES** la Task queda en `Closed` con una sola escritura

#### Scenario: Elemento ya en el estado destino
- **DADO** el WI 100 ya en `Resolved`
- **CUANDO** se pide `TransitionItem` del WI 100 a `Resolved`
- **ENTONCES** el servidor no recibe ninguna escritura

#### Scenario: Elemento cerrado no se reabre
- **DADO** el WI 100 en `Closed`, de la categoría `Completed`
- **CUANDO** se pide `TransitionItem` del WI 100 a `Resolved`
- **ENTONCES** no se escribe y se devuelve el aviso `work_item_state_kept`

#### Scenario: Estado inexistente
- **DADO** un tipo `User Story` sin el estado `Resuelto`
- **CUANDO** se pide `TransitionItem` del WI 100 a `Resuelto`
- **ENTONCES** termina con `StateUnknownError`, que lista los estados válidos, y no se escribe

#### Scenario: Dry-run
- **DADO** la Task 200 en `Tech Review` y un contexto en dry-run
- **CUANDO** se pide `TransitionItem` de la Task 200 a `Closed`
- **ENTONCES** el PATCH se anota como escritura prevista, el servidor no lo recibe y el resultado marca la Task como prevista
```

### Capacidad: integration-plugins

```openspec
## ADDED Requirements

### Requirement: Verbo `axiom integrations archive close` (RF-INT-37)

`axiom integrations archive close --change <cambio> [--cwd <ruta>] [--dry-run] [--json]` DEBE llevar el work item de origen al estado `work_item_state_archive` y cada Task de rol vinculada en `integrations.yaml` al estado `task_state_archive` (por defecto `Closed`), con el puerto `TransitionItem` (RF-ADO-29). Solo DEBE actuar sobre la carpeta archivada del cambio: si solo existe la ordinaria, DEBE rechazar con `change_not_archived`. DEBE aplicar las precondiciones comunes de los verbos de tracker (RF-INT-33) salvo las de compuerta y estilo: sin plugin activo con el puerto de Tasks responde `not_applicable` con código `0` sin red, el carril ODD se rechaza con `odd_lane_not_supported` y sin vínculo del work item se rechaza con `work_item_not_linked`. Sin `work_item_state_archive` el work item no cambia y su resultado es `skipped`. Un cambio sin Tasks vinculadas trata solo el work item. Cada elemento de la salida DEBE llevar su tipo (`work_item` o `task`), su rol si es una Task, su identificador, el estado destino y un resultado: `changed`, `unchanged` (ya estaba en el destino), `kept` (cerrado, no se reabre), `planned` (con `--dry-run`) o `skipped`. Con `--dry-run` DEBE hacer las mismas lecturas, NO DEBE enviar ninguna escritura y DEBE listar las escrituras previstas en `plannedWrites` con `status: dry_run` y código `0`. Sin `--dry-run` DEBE escribir solo los elementos que no están ya en el destino. Un error de un elemento DEBE detener el verbo con un rechazo tipado y código `1` (un estado inexistente es `state_unknown` y lista los estados válidos), conservando en la salida el resultado de los elementos ya tratados. El verbo NO DEBE escribir ningún fichero local. La salida JSON DEBE ser `axiom.integrations-archive/v1`, sin secretos (RF-INT-34).

#### Scenario: Vista previa sin escrituras
- **DADO** un cambio archivado con el WI 100 en `Active`, `work_item_state_archive: Resolved` y la Task 200 del rol `fullstack` en `Tech Review`
- **CUANDO** se ejecuta `axiom integrations archive close --change x --dry-run --json`
- **ENTONCES** el WI 100 (destino `Resolved`) y la Task 200 (destino `Closed`) salen como `planned`, `plannedWrites` lista los dos PATCH y el servidor no recibe ninguna escritura
- **Y** el código de salida es `0` con `status: dry_run`

#### Scenario: Aprobado
- **DADO** el mismo cambio archivado
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** el WI 100 queda en `Resolved` y la Task 200 en `Closed`, los dos con resultado `changed`

#### Scenario: Ya en el estado destino
- **DADO** el WI 100 ya en `Resolved` y la Task 200 ya en `Closed`
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** los dos salen como `unchanged` y el servidor no recibe ninguna escritura

#### Scenario: Sin Tasks
- **DADO** un cambio archivado con el WI 100 en `Active` y sin ninguna Task vinculada
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** solo el WI 100 cambia a `Resolved` y la salida no lista ninguna Task

#### Scenario: Estado inexistente
- **DADO** `task_state_archive: Cerrada` en un proceso sin ese estado para el tipo `Task`
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** el verbo termina con código `1` y el rechazo `state_unknown` lista los estados válidos

#### Scenario: Sin plugin activo
- **DADO** un workspace sin plugin de work items activo
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** responde `not_applicable` con código `0` sin ninguna petición

#### Scenario: Cambio sin archivar
- **DADO** un cambio que solo tiene la carpeta ordinaria
- **CUANDO** se ejecuta `axiom integrations archive close --change x`
- **ENTONCES** se rechaza con `change_not_archived` y no hay ninguna petición
```

### Capacidad: sdd-orchestrator-assets

```openspec
## MODIFIED Requirements

### Requirement: El Orquestador Invoca los Verbos de Tasks y de Resumen con Tracker Activo (RF-ORQ-29)

Cuando el cambio tiene un vínculo `kind: work_item` y `axiom change start --json` no responde `not_applicable` (hay un plugin de work items activo), la doctrina DEBE ordenar al orquestador invocar los verbos de `axiom integrations` en estos momentos, con el mismo contenido en `checkpointed` y en `continuous` y sin añadir ninguna pregunta de gobierno salvo la del cierre del archivo: al terminar `spec`, `summary push`; al terminar `design`, `tasks create` (con la estimación de la sección `## Estimación por rol` de `design.md`, sin `--estimate` salvo que la persona pida cambiarla); al cerrar cada rol, `time propose` y `time record`; y al terminar `archive`, `summary push` sobre la carpeta archivada y, después, la vista previa `archive close --dry-run`. En `checkpointed` DEBE invocarlos tras registrar la compuerta correspondiente (`gate record`), nunca antes ni sustituyéndola; en `continuous` DEBE invocarlos al terminar la fase, sin parada. Sin vínculo de WI o sin plugin activo la doctrina NO DEBE invocar ninguno ni anunciarlo. La doctrina NO DEBE ordenar ninguno de estos verbos en el carril ODD. Un fallo de un verbo NO DEBE deshacer ni repetir la aprobación de la compuerta: en `checkpointed` el orquestador presenta el rechazo tipado con sus resoluciones y la parada ofrece sus tres salidas habituales; en `continuous` no se detiene por el fallo de `summary push`, de `time record` ni de la transición de estado, y los recoge para el resumen final.

Cierre del archivo: si la vista previa `axiom integrations archive close --change <cambio> --dry-run --json` lista algún elemento `planned`, la doctrina DEBE ordenar presentar a la persona cada elemento con su estado actual y su estado destino y hacerle una sola pregunta: si quiere que el archivo haga esos cambios en el tracker. La pregunta DEBE hacerse una vez por archivo y también en `continuous`. Solo con un sí explícito de la persona el orquestador DEBE ejecutar la misma orden sin `--dry-run`, una vez. Con un no, o sin respuesta, NO DEBE ejecutarla ni escribir nada en el tracker, y el archivado sigue válido. La aprobación NUNCA DEBE inferirse: ni del estilo, ni de una aprobación anterior, ni de una respuesta a otra pregunta. Con `not_applicable` o sin ningún elemento `planned`, NO DEBE preguntar. Ninguna otra ruta DEBE cambiar el estado del work item ni de las Tasks al archivar.

#### Scenario: `checkpointed` tras la compuerta
- **DADO** un cambio `checkpointed` con tracker activo y la compuerta `design` recién aprobada
- **CUANDO** el orquestador sigue la doctrina
- **ENTONCES** invoca `axiom integrations tasks create --change <cambio>` después de `gate record`

#### Scenario: `continuous` sin parada
- **DADO** un cambio `continuous` con tracker activo y `design` terminado
- **CUANDO** el orquestador sigue la doctrina
- **ENTONCES** invoca `tasks create` al terminar la fase y encadena la siguiente sin presentar ninguna parada ni pregunta

#### Scenario: Sin tracker activo no se invoca nada
- **DADO** un cambio sin plugin de work items activo
- **CUANDO** el orquestador sigue la doctrina
- **ENTONCES** no invoca ningún verbo `tasks`, `summary`, `time` ni `archive` y no lo menciona
- **Y** al terminar `archive` no hace ninguna pregunta sobre el tracker

#### Scenario: Fallo de `tasks create` en `checkpointed`
- **DADO** un `tasks create` que falla con la compuerta `design` aprobada
- **CUANDO** el orquestador presenta la parada
- **ENTONCES** muestra el rechazo con su resolución y la parada ofrece sus tres salidas
- **Y** la aprobación de `design` no se repite ni se deshace

#### Scenario: Fallo de `summary push` en `continuous`
- **DADO** un cambio `continuous` y un `summary push` que falla
- **CUANDO** el orquestador sigue la doctrina
- **ENTONCES** no se detiene y registra el fallo para el resumen final

#### Scenario: Carril ODD
- **DADO** una característica ODD con tracker activo
- **CUANDO** el orquestador sigue la doctrina de ODD
- **ENTONCES** no invoca ninguno de los verbos nuevos

#### Scenario: Cierre del archivo aprobado
- **DADO** un cambio archivado cuya vista previa lista el WI 100 (`Active` → `Resolved`) y la Task 200 (`Tech Review` → `Closed`) como `planned`
- **CUANDO** el orquestador presenta los cambios y la persona responde que sí
- **ENTONCES** ejecuta `axiom integrations archive close --change <cambio>` sin `--dry-run` una sola vez

#### Scenario: Cierre del archivo rechazado o sin respuesta
- **DADO** la misma vista previa
- **CUANDO** la persona responde que no, o no responde
- **ENTONCES** el orquestador no ejecuta `archive close` sin `--dry-run` y el archivado sigue válido

#### Scenario: `continuous` también pregunta
- **DADO** un cambio `continuous` cuya vista previa lista elementos `planned`
- **CUANDO** termina `archive`
- **ENTONCES** el orquestador hace la pregunta y no infiere la aprobación del estilo

#### Scenario: Nada que cerrar
- **DADO** una vista previa en la que todos los elementos están `unchanged`, `kept` o `skipped`
- **CUANDO** termina `archive`
- **ENTONCES** el orquestador no hace ninguna pregunta
```

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Con Tracker Activo el Archivado Reenvía el Resumen con los IDs Definitivos (RF-ARC-16)

Con un vínculo `kind: work_item` y un plugin de work items activo, cuando la fase `archive` termina, la doctrina DEBE ordenar `axiom integrations summary push --change <cambio>` sobre la carpeta archivada, para que la descripción y las etiquetas de IDs funcionales del WI pasen de los identificadores provisionales a los definitivos asignados al archivar (RF-ARC-15). El verbo DEBE leer los definitivos de la carpeta archivada y NO DEBE dejar ningún provisional en el WI. Ni este paso ni el evento `archive` cambian el estado del WI ni de las Tasks de rol: solo lo hace `axiom integrations archive close`, tras la aprobación explícita de la persona (RF-ORQ-29). Un fallo del reenvío NO DEBE deshacer el archivado ni impedir su `done`: se informa en el informe de archivado con el comando de reintento. El paso NO DEBE modificar ningún fichero de la carpeta archivada ni escribir `integrations.yaml`. Sin tracker activo, el archivado NO DEBE invocar el verbo ni mencionarlo.

#### Scenario: IDs definitivos tras archivar
- **DADO** un cambio archivado cuyo WI llevaba la etiqueta `req:P1` y cuyo `ids.yaml` asigna `D1` a `P1`
- **CUANDO** termina `archive` y se ejecuta `summary push --change x`
- **ENTONCES** el WI lleva la etiqueta `req:D1`, no `req:P1`, y su descripción contiene `D1`

#### Scenario: La carpeta archivada no cambia
- **DADO** una carpeta archivada con sus bytes registrados
- **CUANDO** se ejecuta `summary push --change x`
- **ENTONCES** ningún fichero de la carpeta archivada cambia y `integrations.yaml` no se escribe

#### Scenario: Fallo del reenvío
- **DADO** un `summary push` que falla con el cambio ya archivado
- **CUANDO** termina `archive`
- **ENTONCES** el archivado sigue válido y el informe de archivado nombra `axiom integrations summary push --change x` como reintento

#### Scenario: Sin tracker
- **DADO** un cambio sin plugin de work items activo
- **CUANDO** termina `archive`
- **ENTONCES** no se invoca `summary push`
```

## Candidatos a hallazgo

- C1: `TransitionTask` solo conoce el tipo `Task` y el work item de origen usaba un camino propio en `deliverArchive`; con `TransitionItem` los dos comparten la regla, pero `role.start` y `role.apply.approved` siguen sin dry-run (H-82).

## Progreso

- T1 a T4 hechas. Siguiente: PR con `scripts/axiom-worktree.ps1 pr archivo-cierra-tasks -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ADO:1
    definitive: RF-ADO-29
    capability: azure-devops-adapter
    requirement: Transición de un Elemento al Cerrar el Archivo (RF-ADO-29)
  - provisional: prov:INT:1
    definitive: RF-INT-37
    capability: integration-plugins
    requirement: Verbo `axiom integrations archive close` (RF-INT-37)
```
