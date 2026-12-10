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
- [x] **T2 · H-151c** — inline. `Init` registra con el nombre explícito (vacío sin `--name`) y el registro sin hub aplica `declaredIdentity`; prueba `TestInitWithoutNameRegistersTheDeclaredName` en `internal/hub/configured_test.go` (RED y GREEN en la CI). Cubierto por la delta de RF-HUB-18.
- [ ] **T3 · H-151a** — inline. `printInitSummary` imprime el informe, las áreas por documento y la instrucción; prueba en `cmd/axiom`.
- [ ] **T4 · H-150a** — inline. Función de resolución de la carpeta del panel con aviso; prueba en `cmd/axiom`.
- [ ] **T5 · H-110** — inline. `hasWorkspaceConfig` y `hasProjectMarker` resuelven el puntero; pruebas en `cmd/axiom` y `internal/skillregistry`.
- [ ] **T6 · Cierre** — spec viva y `axiom archive integrate --odd hub-y-arranque`.

## Progreso

- 2026-12-11: exploración hecha; los cinco hallazgos siguen en `main`.

## Verificación en F7

- F7.3: renombrar el proyecto en el hub (`axiom project add --name` o el nombre local del modal) y reabrir el panel conserva el nombre.
- F7.3: `axiom ui --print-url` desde una carpeta sin configurar avisa de que usa el proyecto activo del hub.
- F7.3: `axiom init` sin `--name` sobre un `axiom.yaml` adoptado registra `workspace.name` y lista las áreas de adopción.

## Candidatos a hallazgo

(ninguno por ahora)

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
```
