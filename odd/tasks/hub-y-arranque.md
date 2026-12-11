# ODD: nombre en el hub, plan de adopción en `init` y arranque del panel (hub-y-arranque)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/hub-y-arranque.md`. Espejo Engram: `odd/hub-y-arranque/tasks`, proyecto `axiom`.
> Rama: `fix/hub-y-arranque` · worktree `C:\repos\axiom-wt\hub-y-arranque\axiom` · base `origin/main` `e26b40863`.
> Sesión S31 de la ronda 3 de correcciones tras la prueba de migración (F7.2).

Tipo: bug

## Objetivo

Cerrar cinco hallazgos ya triados (decisiones en `TRIAJE.md` › «Ronda 3»):

- **H-120 (corregir P2).** La auto-alta del panel no pisa un nombre que la persona dio al proyecto en el hub.
- **H-151c (corregir P3).** `axiom init` sin `--name` registra el proyecto con `workspace.name` del `axiom.yaml` adoptado, no con el nombre de la carpeta.
- **H-151a (mejorar P3).** `axiom init` por CLI muestra el plan de áreas de adopción y la instrucción para el agente, como el modal del panel.
- **H-150a (corregir P3).** `axiom ui` (también con `--print-url`) avisa cuando usa el proyecto activo del hub en lugar de la carpeta actual.
- **H-110 (corregir P3).** `hasWorkspaceConfig` (y el marcador de `skillregistry`) solo cuentan un puntero `.axiom-workspace` que resuelve a un `axiom.yaml` existente.

Fuera de alcance: H-150b (`descartar`), H-151b (sin verificar, se comprueba en F7.3), H-151d (es de S28).

## Exploración (en `e26b40863`)

### H-120 · la auto-alta pisa el nombre

- `internal/dashboard/service.go:143` llama a `autoRegister` al arrancar el panel, y `internal/dashboard/projects_join.go:155` registra con nombre vacío: `hubMgr.Register(rootPath, "", "")`.
- `internal/hub/manager.go:201` (`register`) pasa por `declaredIdentity` (`internal/hub/configured.go:13-25`): sin nombre explícito toma `workspace.name`.
- `internal/hub/manager.go:231-233` (`upsertWorkspace`) cae al nombre de la carpeta si sigue vacío, y en `:243-245` sobrescribe **siempre** el nombre de la entrada existente. Un nombre dado con `axiom project add --name` o en el modal «unirse» (`POST /api/projects/add`, nombre local) se pierde en el siguiente arranque del panel.
- La topología ya no se pisa con un valor inventado: S25 hizo que `declaredIdentity` imponga la declarada. Queda fuera.
- Patrón en el resto del repositorio: `upsertWorkspace` es el único sitio que escribe `Name` en el registro (`grep '\.Name = '` en `internal/hub` e `internal/dashboard`); los demás llamantes de `Register*` (`cmd/axiom/main.go:1894` `project add`, `internal/hub/init.go:313`, `projects_join.go:176`) pasan un nombre explícito si la persona lo dio.
- Decisión del triaje vigente. Regla: sin nombre explícito, una entrada existente conserva su nombre, salvo que esté vacío o sea el nombre de la carpeta (el valor por defecto), en cuyo caso pasa a `workspace.name`. Con nombre explícito, manda el explícito, como hoy.
- RF-HUB-18 dice «sin nombre explícito, el nombre DEBE ser `workspace.name`» sin distinguir el primer alta de las siguientes: se modifica (delta en `## Spec viva`).

### H-151c · `init` fuerza el nombre de la carpeta

- `internal/hub/init.go:178-179` rellena `opts.Name` con `filepath.Base(absPath)` antes de nada, y `:313` registra con ese nombre: `declaredIdentity` lo ve como explícito y no lee `workspace.name`.
- La validación (`internal/hub/init_validate.go:74-75`) también lo rellena, pero solo para generar el `axiom.yaml` nuevo, donde el nombre de la carpeta es el valor correcto.
- Corrección: registrar con el nombre que dio la persona (vacío si no lo dio). Con un `axiom.yaml` recién escrito `workspace.name` es el de la carpeta, así que el resultado no cambia; con uno adoptado gana `workspace.name`. El registro sin gestor (`init.go:320-326`) aplica la misma regla.
- Requisito que restaura: RF-HUB-18 (`axiom init` está en su lista de altas).

### H-151a · `init` por CLI no muestra el plan de áreas

- `internal/hub/init.go:331-343` devuelve `Adoption`, `AdoptionAreas` y `AdoptionInstruction`; el panel los pinta (`internal/dashboard/assets/js/core/projectform.js:235-275`, agrupados por documento).
- `cmd/axiom/init_output.go:13-55` (`printInitSummary`) no imprime ninguno de los tres.
- Mismo patrón: no hay otro verbo de alta por CLI que devuelva el informe (`project add` no lo calcula).
- RF-HUB-11 solo habla del dashboard: se modifica para incluir la CLI.

### H-150a · `ui` usa el activo del hub sin avisar

- `cmd/axiom/main.go:1148-1155`: sin `--path` y con una carpeta sin configuración, `baseDir` pasa a ser `active.Path` en silencio.
- `cmd/axiom/main.go:1184` (`warnIfServingAnotherWorkspace`) compara el panel servido con ese `baseDir` ya sustituido, así que un panel del activo no avisa nunca.
- Corrección: extraer la sustitución a una función que escribe el aviso y probarla en proceso.
- Patrón: `runUI` es el único punto que sustituye la carpeta por el activo del hub (`grep GetActive cmd/axiom`: el otro uso, `activeHubProject`, solo informa en `init`).
- RF-WEB-63 se modifica con el aviso.

### H-110 · el puntero roto cuenta como configuración

- `cmd/axiom/main.go:193-203`: `hasWorkspaceConfig` da por configurada una carpeta con `.axiom-workspace` aunque no resuelva. Con un puntero roto en la carpeta actual el panel no usa el activo del hub y arranca sobre una carpeta sin configuración.
- `internal/skillregistry/guard.go:145`: `hasProjectMarker` aplica la misma lectura.
- `workspace.ResolveConfigFile` (`internal/workspace/loader.go:240`), llamado con la ruta del puntero, solo resuelve ese puntero (`resolveFromPointerFile`, `loader.go:286-316`), sin el respaldo de subcarpetas.
- Patrón: `internal/workspace/locate.go:238` (`markerAt`) también mira solo si el puntero existe, pero a propósito: un puntero roto es un marcador que `Locate` convierte en el error tipado `LocatePointerBroken`. No se toca. `hub.IsConfiguredAt` ya descarta el puntero roto.
- Requisito que restaura: RF-WEB-62 («un puntero `.axiom-workspace` que resuelva a uno»).

## Alcance autorizado

`internal/hub/manager.go`, `internal/hub/init.go`, `cmd/axiom/main.go`, `cmd/axiom/init_output.go`, `cmd/axiom/ui_launch.go`, `internal/skillregistry/guard.go`, sus pruebas, las specs vivas `multi-project-hub` y `local-web-dashboard` y este documento. `cmd/axiom/main.go` se comparte con S32, que fusiona después.

## Verificación

- TDD: desactivado (sin configuración de TDD en el proyecto ni en la sesión).
- Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): RED y GREEN en la CI de la PR. En local, `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Previsión: unas 350 líneas; sin `delivery.split_hint_lines`, entrega `single-pr`.

## Tareas

- [x] **T1 · H-120** — inline. `upsertWorkspace` conserva el nombre de una entrada existente sin nombre explícito (el de la carpeta, comparado sin distinguir mayúsculas, cede ante `workspace.name`); pruebas `TestAutoRegisterKeepsACustomHubName` y `TestAutoRegisterReplacesTheFolderName` en `internal/hub/configured_test.go` (RED y GREEN en la CI). Delta de RF-HUB-18. Commit `85c0635a0`.
- [x] **T2 · H-151c** — inline. `Init` registra con el nombre explícito (vacío sin `--name`) y el registro sin hub aplica `declaredIdentity`; prueba `TestInitWithoutNameRegistersTheDeclaredName` en `internal/hub/configured_test.go` (RED y GREEN en la CI). Cubierto por la delta de RF-HUB-18. Commit `32ddcee03`.
- [x] **T3 · H-151a** — inline. `printAdoptionPlan` (`cmd/axiom/init_output.go`) imprime el informe, las áreas por documento con su cambio, los candidatos, los avisos y la instrucción; pruebas `TestInitPrintsTheAdoptionPlan`, `TestInitWithoutSourcesPrintsNoAdoptionPlan` y `TestPrintAdoptionPlanGroupsAreasByDocument` en `cmd/axiom/init_adoption_output_test.go` (RED y GREEN en la CI). Delta de RF-HUB-11. Commit `69837228c`.
- [x] **T4 · H-150a** — inline. `uiBaseDir` (`cmd/axiom/ui_launch.go`) sustituye la carpeta por el activo del hub y lo avisa; `runUI` la usa. Prueba `TestUIBaseDirWarnsWhenItUsesTheActiveHubProject` en `cmd/axiom/ui_base_dir_test.go` (RED y GREEN en la CI). Delta de RF-WEB-63. Commit `e6d8130b2`.
- [x] **T5 · H-110** — inline. `hasWorkspaceConfig` (`cmd/axiom/main.go`) y `hasProjectMarker` (`internal/skillregistry/guard.go`, con `pointerResolves`) resuelven el puntero con `workspace.ResolveConfigFile`; pruebas `TestHasWorkspaceConfigIgnoresABrokenPointer` (`cmd/axiom/ui_base_dir_test.go`) y `TestHasProjectMarkerRequiresAResolvingPointer` (`internal/skillregistry/guard_test.go`), RED y GREEN en la CI. Restaura RF-WEB-62. Búsqueda del patrón: las demás lecturas del puntero (`workspace/project.go:81`, `locate.go:285`, `loader.go:263`) ya lo resuelven; `locate.go:238` lo trata como marcador a propósito. Commit `d4e485fe8`.
- [x] **T6 · Cierre** — spec viva y `axiom archive integrate --odd hub-y-arranque` (compone `multi-project-hub` y `local-web-dashboard`).

## Progreso

- 2026-12-11: exploración hecha; los cinco hallazgos siguen en `main`.
- 2026-12-11: T1–T5 confirmadas con `gofmt -l` limpio y `go vet` de `internal/hub`, `cmd/axiom` e `internal/skillregistry` sin avisos; las pruebas corren en la CI de la PR. T6 integra la spec viva.
- 2026-12-11: PR #501. La primera CI falló solo en `TestProductionSizesDoNotGrow`: `cmd/axiom/main.go` crecía de 2045 a 2049 líneas. Merge de `origin/main` en la rama (S30, S33, S37 y S38 fusionadas; el push forzado de un rebase no estaba permitido); `fileExists` y `hasWorkspaceConfig` pasan a `cmd/axiom/workspace_config.go`, `main.go` queda en 2028 líneas y la línea base baja con él. Con H-134 (S33) el alta propone también el área de preámbulo: `TestInitPrintsTheAdoptionPlan` espera 3 áreas y el escenario de RF-HUB-11 deja de contar áreas.
- 2026-12-11: la segunda CI falló en el mismo trinquete: `Initializer.Init` crecía de 181 a 189 líneas. El registro del alta pasa a `Initializer.registerProject` (`internal/hub/init.go`), `Init` queda en 172 líneas y la línea base baja con él.

## Verificación en F7

- F7.3: renombrar el proyecto en el hub (`axiom project add --name` o el nombre local del modal) y reabrir el panel conserva el nombre.
- F7.3: `axiom ui --print-url` desde una carpeta sin configurar avisa de que usa el proyecto activo del hub.
- F7.3: `axiom init` sin `--name` sobre un `axiom.yaml` adoptado registra `workspace.name` y lista las áreas de adopción.

## Candidatos a hallazgo

- RF-HUB-11 (`openspec/specs/multi-project-hub/spec.md`) describe las áreas del alta como «una por sección H2 y una por documento entero» y no menciona el área de preámbulo (`#:preambulo`) que H-134 (S33) añadió a `adoption.PlanAreas`; solo `openspec-adoption` la recoge.

## Spec viva

H-120 y H-151c modifican RF-HUB-18 (el nombre del hub sobrevive a las altas sin nombre explícito, y `init` sin `--name` registra sin nombre explícito); H-151a, RF-HUB-11 (la CLI muestra el plan); H-150a, RF-WEB-63 (aviso al usar el activo del hub). H-110 restaura RF-WEB-62, sin delta propia.

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Unirse a un Proyecto ya Configurado sin Reconfigurar lo Compartido (RF-HUB-18)

Registrar una carpeta en el hub (`axiom project add`, `POST /api/projects/add`, `axiom init` o el alta automática del dashboard) DEBE tomar la topología del `axiom.yaml` efectivo de esa carpeta (directo o a través del puntero `.axiom-workspace`) cuando lo hay, y no la que proponga quien registra. Un nombre explícito DEBE guardarse siempre. Sin nombre explícito, una carpeta que no estaba registrada DEBE tomar el nombre de `workspace.name` de ese fichero, y una ya registrada DEBE conservar el nombre que tiene, salvo que esté vacío o sea el nombre de la carpeta (el valor por defecto), en cuyo caso pasa a `workspace.name`: el alta automática del dashboard al arrancar NO DEBE pisar el nombre que la persona dio en el hub. `axiom init` sin `--name` registra sin nombre explícito aunque el `axiom.yaml` que escribe lleve el de la carpeta. El alta automática del dashboard DEBE registrar también una carpeta maestra con puntero. `GET /api/projects/inspect?path=<carpeta>` DEBE describir, sin escribir nada, si la carpeta tiene una configuración efectiva y, si la tiene, su nombre, topología, repositorio de specs, roles, ruta del `axiom.yaml`, si declara integraciones y si ya está registrada. `POST /api/projects/add` DEBE admitir, además de las preferencias de worktree, los adaptadores que se instalan en modo workspace y el interruptor personal de autofetch. El modal de alta del panel DEBE detectar una carpeta configurada y pasar a modo «unirse»: muestra lo compartido en solo lectura, no pide topología, repositorio de specs ni roles, pide solo lo personal (nombre local, modo y raíz de worktrees, autofetch y adaptadores), registra con `POST /api/projects/add` y NO DEBE escribir `axiom.yaml`.
(Previously: sin nombre explícito el nombre era siempre `workspace.name`, también para una carpeta ya registrada, de modo que cada arranque del panel pisaba el nombre dado en el hub; y `axiom init` sin `--name` registraba el nombre de la carpeta)

#### Scenario: Un multirepo clonado se registra con su topología
- **DADO** una carpeta maestra con `.axiom-workspace` que apunta a un `axiom.yaml` multirepo
- **CUANDO** se registra con `axiom project add` sin `--topology`
- **ENTONCES** el hub guarda la topología `multirepo`

#### Scenario: El modal pasa a modo unirse
- **DADO** una carpeta clonada con `axiom.yaml`
- **CUANDO** el usuario la elige en el modal de alta
- **ENTONCES** el modal muestra la topología y los roles declarados en solo lectura
- **Y** al confirmar llama a `POST /api/projects/add` con las preferencias personales, sin tocar `axiom.yaml`

#### Scenario: Inspeccionar una carpeta sin configurar
- **DADO** una carpeta sin `axiom.yaml` ni puntero
- **CUANDO** el cliente envía `GET /api/projects/inspect` con esa ruta
- **ENTONCES** la respuesta dice que no está configurada y el modal sigue ofreciendo inicializarla

#### Scenario: El arranque del panel conserva el nombre del hub
- **DADO** un proyecto registrado con el nombre «Mi proyecto» y `workspace.name: ejemplo`
- **CUANDO** el panel arranca en su carpeta y lo da de alta sin nombre
- **ENTONCES** el hub sigue mostrando «Mi proyecto»

#### Scenario: El nombre de la carpeta cede ante `workspace.name`
- **DADO** un proyecto registrado con el nombre de su carpeta y `workspace.name: ejemplo`
- **CUANDO** se vuelve a registrar sin nombre
- **ENTONCES** el hub guarda el nombre `ejemplo`

#### Scenario: `init` sin `--name` sobre un `axiom.yaml` adoptado
- **DADO** una carpeta `clon` con un `axiom.yaml` cuyo `workspace.name` es `ejemplo`
- **CUANDO** se ejecuta `axiom init` en ella sin `--name`
- **ENTONCES** el hub registra el proyecto con el nombre `ejemplo`, no `clon`

### Requirement: El Alta de Proyecto Muestra el Informe de Adopción y la Instrucción (RF-HUB-11)

Tras el alta de un proyecto (`/api/projects/init` o `axiom init`), el dashboard y la salida de `axiom init` DEBEN mostrar el informe de orígenes de migración y de candidatos a `technical_context` (RF-HUB-10) junto con la instrucción para lanzar la adopción desde el agente. El alta DEBE proponer un área por sección H2 de cada origen Markdown, identificada por `<documento>#<ancla>`, y un área por documento entero cuando el origen no tiene secciones H2 o no es Markdown; cada área lleva su título, su recuento de unidades y el cambio propuesto `adopcion-<sección>` (o `adopcion-<documento>` para un documento entero), con el nombre del documento antepuesto cuando dos áreas darían el mismo cambio. La instrucción DEBE proponer adoptar **por áreas**, un cambio SDD por área y nunca un único cambio para todo el repositorio: DEBE enumerar las áreas, hasta ocho, con el cambio de cada una, y DEBE dar la orden `axiom archive adopt scan --path <maestra> --source <área> --change <cambio>` con un ejemplo concreto, la comprobación por área con `axiom archive adopt check` y que un documento de los avisos se adopta como área propia con `--source`. El dashboard y `axiom init` DEBEN mostrar las áreas agrupadas por documento, cada una con su cambio. Ni el dashboard ni `axiom init` DEBEN ejecutar modelos ni crear ningún cambio de adopción: solo muestran el informe y la instrucción. Con un informe sin orígenes NO DEBEN mostrar la instrucción de adopción.
(Previously: solo el dashboard mostraba el informe, las áreas y la instrucción; `axiom init` no los imprimía)

#### Scenario: Informe e instrucción por áreas tras el alta
- **DADO** un alta de proyecto cuyo directorio contiene el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard muestra el informe con el origen y una instrucción por áreas con `--source 'docs/requisitos.md#rf-001-alta-de-usuario' --change adopcion-rf-001-alta-de-usuario` (el `#` va entrecomillado para la shell)
- **Y** no se crea ningún cambio de adopción ni se ejecuta ningún modelo

#### Scenario: Varias áreas, un cambio por área
- **DADO** un alta con orígenes en `specs/dominio-a/`, `specs/dominio-b/` y `prd.md` en la raíz
- **CUANDO** el alta termina con éxito
- **ENTONCES** la instrucción enumera las áreas de los tres documentos con su cambio propuesto, sin repetir ningún nombre de cambio
- **Y** no propone un único cambio para todo el repositorio

#### Scenario: El modal agrupa por documento
- **DADO** un informe con áreas de dos documentos
- **CUANDO** el dashboard muestra el modal de adopción
- **ENTONCES** cada documento aparece una vez con sus áreas debajo

#### Scenario: Informe vacío
- **DADO** un alta de proyecto sin orígenes candidatos
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard no muestra la instrucción de adopción

#### Scenario: `axiom init` imprime el plan de áreas
- **DADO** una carpeta con el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** se ejecuta `axiom init` en ella
- **ENTONCES** la salida lista `docs/requisitos.md` con sus áreas, entre ellas las de los cambios `adopcion-rf-001-alta-de-usuario` y `adopcion-rf-002-baja-de-usuario`
- **Y** imprime la instrucción para el agente con `axiom archive adopt scan`
```

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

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
```
