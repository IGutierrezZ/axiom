# ODD: Ecosistema por pestañas, respaldos manuales fijados, modelos por etapa y reinicio discreto (ecosistema-pestanas)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ecosistema-pestanas.md`. Espejo Engram: `odd/ecosistema-pestanas/tasks`.
> Rama: `feat/ecosistema-pestanas` · worktree `C:\repos\axiom-wt\ecosistema-pestanas\axiom`.

## Objetivo

Que la pantalla Ecosistema se lea por partes: una franja de salud fija y cinco pestañas (Estado, Agentes, Modelos, Respaldos y Diagnóstico). El resultado de cada acción debe aparecer donde se lanzó, los modelos deben agruparse por etapa y los respaldos manuales no deben perderse en la rotación. Además, el botón de reinicio de la barra lateral solo debe destacar cuando haga falta.

## Problema y porqué

- **Todo en una página.** Ecosistema apila salud, operaciones, Doctor, topología, respaldos, agentes y modelos. Para llegar a los modelos hay que bajar más allá del Doctor.
- **Resultados lejos de su acción.** «Última operación» vive en la tarjeta Operaciones, arriba. Si falla «Instalar» en la tabla de Agentes o «Restaurar» en Respaldos, el error aparece en otra parte de la página.
- **Respaldos manuales podados.** Se conservan los 5 respaldos no fijados más recientes (`backup.DefaultRetentionCount`). Un respaldo creado a mano desde el dashboard no se fija, así que la siguiente instalación, sincronización o actualización puede borrarlo. La interfaz enseña «Fijado», pero no permite fijar ni soltar.
- **Modelos en una lista larga.** Cada adaptador muestra 13 o 14 fases seguidas, sin separar planificación, implementación y revisión.
- **Reinicio siempre destacado.** «Reiniciar con la última versión» se ve igual tanto si hay una versión nueva o un reinicio pendiente como si no hay nada que hacer.

## Decisiones

- **Pestañas como rutas.** `#/ecosistema` abre Estado y `#/ecosistema/<pestaña>` abre las demás (`agentes`, `modelos`, `respaldos`, `diagnostico`), con el mismo patrón visual que el detalle de incremento (`.tabs`, `.tab-link`, `aria-current`). Atrás y adelante funcionan y los enlaces existentes a `#/ecosistema` siguen valiendo. Cambiar de pestaña no recarga datos: los cinco bloques se cargan como hoy.
- **Qué va en cada pestaña.** La franja fija es el banner de salud actual, con «Volver a diagnosticar».
  - Estado: Operaciones (Sincronizar y Actualizar herramientas, con «Buscar en main»), su «Última operación» y Topología.
  - Agentes: el bloque de agentes.
  - Modelos: el bloque de modelos.
  - Respaldos: la lista, con «Crear respaldo» en su cabecera y su propio resultado.
  - Diagnóstico: Axiom Doctor, con una marca en la pestaña cuando hay avisos o errores.
- **Resultados en su sitio.** `runOperation` recibe el sitio donde informar:
  - sincronizar y actualizar, en «Última operación» de Estado;
  - crear, restaurar, fijar y soltar respaldos, en el resultado de la tarjeta Respaldos;
  - instalar un agente, en una fila bajo ese agente, con la primera línea visible y el resto en «Ver detalle».
  Un fallo de instalación se limpia al instalar con éxito o al recargar la página.
- **Fijar es la protección.** No se crea un mecanismo nuevo: `Prune` ya ignora los respaldos fijados.
  - El respaldo manual del dashboard se crea fijado y con origen `manual` (`backup.BackupSourceManual`).
  - Cada respaldo ofrece «Fijar» o «Soltar» con `POST /api/ecosystem/backups/pin` (`{name, pinned}`). Soltar un manual lo devuelve a la rotación, que es la forma de deshacerse de él sin borrar a mano.
  - `backup.SetPinned` busca el respaldo por identificador entre las carpetas de la raíz de respaldos y reescribe el manifiesto en la ruta de la que lo leyó. Nunca compone una ruta con el nombre recibido ni usa el `root_dir` del manifiesto.
  - `BackupItem` añade `source` para que la lista distinga los manuales de los automáticos.
- **Modelos por etapa.** `phaseGroups` (en `core/phasemodels.js`, sin DOM) reparte las fases de cada adaptador sin cambiar su orden:
  - Planificación: `sdd-init` a `sdd-tasks`;
  - Implementación: `sdd-apply`, `sdd-verify`, `sdd-archive`;
  - Revisión: los agentes de Judgment Day;
  - Otros: `sdd-onboard`, `default` y cualquier fase desconocida.
  Cada grupo es un `<tbody>` con su fila de cabecera. El guardado no cambia.
- **Reinicio según el estado.** `restartButtonView` (en `core/ecosystem.js`) decide el aspecto del botón:
  - con `update_available` o `restart_required`, el botón es principal y dice «Reiniciar con la última versión»;
  - en cualquier otro caso, incluido cuando aún no se sabe la versión, es discreto y dice «Reiniciar».
  La acción es la misma en los dos casos (RF-UPD-10).
- **Fuera de alcance.** No entran:
  - el preset de modelos (Equilibrado, Calidad, Económico) del boceto;
  - borrar respaldos desde el dashboard;
  - el respaldo vacío que deja una instalación fallida;
  - Integraciones plegadas (PR 4);
  - el modo workspace de Copilot CLI.

## Alcance autorizado

- `internal/backup/` (`manifest.go`, `retention.go` o un fichero nuevo, y sus pruebas).
- En `internal/dashboard/`: `service.go`, `server.go`, `types.go` y sus pruebas.
- En `internal/dashboard/assets/`: `index.html`, `style.css`, `js/main.js`, `js/core/router.js`, `js/core/ecosystem.js`, `js/core/phasemodels.js`, `js/screens/ecosystem.js`, `js/screens/ecosystem-models.js` y `js/update.js`.
- `docs/usage.md` y este documento.
- Las specs vivas `tui-ui-parity` y `axiom-updater-resilience`, mediante `axiom archive integrate`.

## Modo TDD

No hay configuración de TDD en el proyecto ni en la sesión, así que se hacen comprobaciones funcionales:

- `go test` localizado en los paquetes tocados (`./internal/backup/` y `./internal/dashboard/` con `-run`);
- `node --check` de los JS tocados;
- el arnés de Node de `TestEcosystemLogicRuntime` y el de modelos.

La suite entera la pasa la CI.

## Entrega

`single-pr`: una PR con un commit por tarea y la etiqueta `type:feature`. Se prevén unas 700 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Respaldos manuales fijados. Incluye:
  - `backup.BackupSourceManual`, con la etiqueta «manual»;
  - `backup.SetPinned(backupDir, id, pinned)`;
  - `CreateBackup` del dashboard, que crea el respaldo con origen `manual` y fijado;
  - `Service.SetBackupPinned` y `POST /api/ecosystem/backups/pin`, que responde 400 sin nombre y 404 si no existe;
  - `BackupItem.Source`;
  - pruebas de `internal/backup` y del handler.
  Ruta: inline, sin decisiones abiertas. `Cubre: RF-UIP-03`.
  Evidencia:
  - `gofmt` limpio y `go vet ./internal/backup/ ./internal/dashboard/` limpio.
  - `go test ./internal/backup/ ./internal/app/` ok. Pruebas nuevas en `pin_test.go`: fijar y soltar por el identificador del manifiesto, rechazo de identificadores desconocidos o con `..` sin reescribir nada, y respaldo manual fijado que sobrevive a `Prune`.
  - `go test ./internal/dashboard/ -run 'Security|Origin|Route|Canary|Guard|Mutating|Backup|EcosystemEndpoints|Local'` ok. Pruebas nuevas: `TestCreateBackupIsManualAndPinned` y `TestEcosystemBackupPinEndpoint` (400, 404, 405, fijar y soltar).
  - La ruta nueva queda clasificada en el canario de secretos como mutación.
- [x] T2 · Ecosistema por pestañas, con resultados en su sitio. Incluye:
  - las pestañas en el router (`ECOSYSTEM_TABS`, `#/ecosistema/<pestaña>`) y en `main.js` (`enterEcosystem`);
  - en el HTML, la franja de salud, las pestañas y cinco paneles, con «Crear respaldo» en la tarjeta Respaldos;
  - el sitio de informe en `runOperation`;
  - la fila de error bajo el agente que falla al instalar;
  - el resultado propio de Respaldos, «Fijar» y «Soltar», el origen de cada respaldo y la nota de rotación;
  - la marca de avisos en la pestaña Diagnóstico;
  - las pruebas de assets y `docs/usage.md`.
  Ruta: inline. La unidad es grande, pero no hay paralelismo y el contexto lo permite. `Cubre: RF-UIP-05`, `RF-UIP-03`.
  Evidencia:
  - `node --check` ok en `screens/ecosystem.js`, `core/ecosystem.js`, `core/router.js` y `main.js` (como `.mjs`).
  - `gofmt` limpio y `go vet ./internal/dashboard/` limpio.
  - `go test ./internal/dashboard/ -run 'Ecosystem|Restore|Platform|Settings|Branch|Knowledge|Update|MainCheck|Agents|PhaseModels|Integrations'` ok.
  - Prueba nueva `TestEcosystemTabsAndResultsInPlace`. Comprueba cinco pestañas con su ruta y su panel, la franja de salud fuera de los paneles, `enterEcosystem` sin llamadas a la API, cada resultado en su caja o fila, y Fijar/Soltar con origen. Ejecuta el router en Node: normaliza `#/ecosistema/estado`, una pestaña desconocida y una ruta con un tramo de más.
  - `TestEcosystemLogicRuntime` amplía sus casos con `failureParts`, `backupSourceLabel` y las etiquetas de fijar y soltar.
  - Sin probar en el navegador: arrancar `axiom ui` exige compilar un binario, y Cortex lo borra.
- [x] T3 · Modelos por etapa. Incluye:
  - `phaseGroups` en `core/phasemodels.js`;
  - un `<tbody>` por grupo en `ecosystem-models.js`;
  - casos en el arnés de Node y `docs/usage.md`.
  Ruta: inline. `Cubre: RF-UIP-05`.
  Evidencia:
  - `node --check` ok en `core/phasemodels.js` y `screens/ecosystem-models.js`.
  - `go test ./internal/dashboard/ -run 'PhaseModels|Ecosystem'` ok.
  - Prueba nueva `TestPhaseModelsGroupsByStageRuntime`, ejecutada en Node: comprueba las cuatro etapas, el orden dentro de cada grupo, que no aparecen los grupos vacíos y que una fase desconocida cae en Otros.
  - `TestPhaseModelsUIWiring` exige un `<tbody>` por etapa con su cabecera `colgroup`, y que solo se lean las filas `tr[data-phase]`.
- [x] T4 · Reinicio destacado solo cuando hace falta. Incluye:
  - `restartButtonView` en `core/ecosystem.js` y su aplicación en `update.js` cuando cambia la versión;
  - el HTML inicial discreto;
  - las pruebas de assets y de Node y `docs/usage.md`;
  - `axiom archive integrate --odd ecosistema-pestanas`.
  Ruta: inline. `Cubre: RF-UPD-10`.
  Evidencia:
  - `node --check` ok en `core/ecosystem.js` y `update.js`.
  - `gofmt` limpio y `go vet ./internal/dashboard/` limpio.
  - `go test ./internal/dashboard/ -run 'Restart|Update|Ecosystem|Platform|Version|MainCheck'` ok.
  - `TestEcosystemLogicRuntime` ejecuta `restartButtonView` en Node con siete estados: solo se destaca con versión nueva o reinicio pendiente.
  - `TestRestartLatestButtonIsWired` exige el HTML inicial discreto y `on('version', renderRestartButton)`.
  - `axiom archive integrate --odd ecosistema-pestanas` ok: compone `tui-ui-parity` y `axiom-updater-resilience`, asigna `prov:UIP:1 → RF-UIP-05` y actualiza `openspec/INDEX.md`. Las líneas `Cubre:` y los comentarios de las pruebas pasan a `RF-UIP-05` a mano, porque la integración solo reescribe la delta.

## Progreso

- 2026-11-30: documento creado tras explorar `internal/backup`, `internal/dashboard` (servicio, servidor y assets) y las specs `tui-ui-parity` y `axiom-updater-resilience`.
- 2026-11-30: commits de las tareas.
  - T1: `87590bb8e`, respaldos manuales fijados y `POST /api/ecosystem/backups/pin`.
  - T2: `3e03a3fa0`, pestañas y resultados en su sitio.
  - T3: `e07b19002`, modelos por etapa.
  - T4: el commit de cierre, con el reinicio discreto y la integración de la spec.
- Sin verificar:
  - la prueba manual en el dashboard real (pestañas, atrás y adelante, fila de error de un agente, Fijar y Soltar, grupos de modelos y aspecto del botón de reinicio);
  - la CI.

## Próximo paso

Comprobación previa (`scripts/pre-pr-check.sh`) y PR con la etiqueta `type:feature` cuando lo pida el usuario.

## Spec viva

### Capacidad: tui-ui-parity

```openspec
## MODIFIED Requirements

### Requirement: Gestión Visual de Respaldos en Web UI (RF-UIP-03)
El servidor HTTP local DEBE exponer los endpoints `GET /api/ecosystem/backups`, `POST /api/ecosystem/backups/create`, `POST /api/ecosystem/backups/restore` y `POST /api/ecosystem/backups/pin`, integrados con el paquete `internal/backup`. Un respaldo creado bajo demanda desde el dashboard DEBE guardarse con origen `manual` y fijado, de modo que la rotación de respaldos (que conserva los más recientes no fijados) no lo borre. `POST /api/ecosystem/backups/pin` con `{ "name": "<id>", "pinned": true|false }` DEBE fijar o soltar el respaldo con ese identificador reescribiendo solo su manifiesto, DEBE responder `400 Bad Request` sin identificador y `404 Not Found` si no existe. La lista DEBE incluir el origen de cada respaldo. El frontend web DEBE presentar la lista cronológica de snapshots en `~/.axiom/backups/`, permitir crear un respaldo con una descripción opcional, restaurar uno con confirmación previa y fijar o soltar cada uno, y DEBE mostrar el resultado de esas acciones en la propia tarjeta de respaldos.

#### Scenario: Listado y creación de un respaldo desde el navegador
- **DADO** el servidor activo con respaldos existentes en `~/.axiom/backups/`
- **CUANDO** se realiza una petición `GET /api/ecosystem/backups`
- **ENTONCES** el servidor retorna la lista de respaldos con fecha, identificador, origen y lista de archivos
- **CUANDO** se envía `POST /api/ecosystem/backups/create` con `{ "description": "pre-migracion" }`
- **ENTONCES** el servidor crea el nuevo snapshot con origen `manual` y fijado, y responde con `201 Created`

#### Scenario: Un respaldo manual sobrevive a la rotación
- **DADO** un respaldo creado desde el dashboard y cinco respaldos automáticos más recientes
- **CUANDO** una instalación, sincronización o actualización poda los respaldos
- **ENTONCES** el respaldo manual se conserva

#### Scenario: Soltar un respaldo lo devuelve a la rotación
- **DADO** un respaldo fijado
- **CUANDO** se envía `POST /api/ecosystem/backups/pin` con `{ "name": "<id>", "pinned": false }`
- **ENTONCES** su manifiesto queda sin fijar y la siguiente poda lo trata como uno más

#### Scenario: Fijar un respaldo inexistente
- **CUANDO** se envía `POST /api/ecosystem/backups/pin` con un identificador que no existe
- **ENTONCES** el servidor responde `404 Not Found` y no escribe nada

## ADDED Requirements

### Requirement: Ecosistema por pestañas con los resultados junto a su acción (RF-UIP-05)
La pantalla Ecosistema del dashboard DEBE mostrar una franja fija con la salud de Axiom y cinco pestañas: Estado (operaciones de sincronizar y actualizar, y topología), Agentes, Modelos, Respaldos y Diagnóstico (Axiom Doctor). Cada pestaña DEBE tener su ruta (`#/ecosistema` para Estado y `#/ecosistema/<pestaña>` para las demás), de modo que atrás y adelante cambien de pestaña. El resultado o el error de una acción DEBE aparecer en la tarjeta o en la fila desde la que se lanzó. La pestaña Diagnóstico DEBE indicar cuántos avisos y errores hay. Los modelos por fase de cada adaptador DEBEN agruparse por etapa: Planificación, Implementación, Revisión y Otros.

#### Scenario: Pestaña por ruta
- **DADO** el dashboard en `#/ecosistema/respaldos`
- **CUANDO** el usuario pulsa la pestaña Agentes y después atrás
- **ENTONCES** se muestra la pestaña Agentes y después de nuevo Respaldos, con la franja de salud visible en ambas

#### Scenario: Error de instalación en la fila del agente
- **DADO** la pestaña Agentes
- **CUANDO** falla la instalación de un agente
- **ENTONCES** bajo la fila de ese agente aparece la causa, con el detalle completo desplegable

#### Scenario: Modelos agrupados por etapa
- **DADO** un adaptador con modelo por fase
- **CUANDO** se abre la pestaña Modelos
- **ENTONCES** sus fases aparecen bajo Planificación, Implementación, Revisión y Otros, en el orden de siempre dentro de cada grupo
```

### Capacidad: axiom-updater-resilience

```openspec
## MODIFIED Requirements

### Requirement: Reinicio forzado con la última versión (RF-UPD-10)

El dashboard DEBE ofrecer en todo momento, en la barra lateral, el reinicio forzado (`POST /api/system/restart`, solo desde el propio dashboard). El botón DEBE destacarse con el texto «Reiniciar con la última versión» solo cuando la comprobación de versión indique una versión nueva (`update_available`) o un reinicio pendiente (`restart_required`). En cualquier otro caso DEBE mostrarse discreto con el texto «Reiniciar», y su acción DEBE ser la misma. Esa acción DEBE instalar la última versión publicada cuando el binario instalado esté por detrás y DEBE relanzar siempre el dashboard con el binario instalado, también cuando ya está al día. Si la instalación falla, el dashboard en ejecución DEBE seguir sirviendo y mostrar el motivo con la orden manual del canal en uso: `@main` en el canal beta y `@latest` en el estable.

#### Scenario: Reinicio forzado sin versión nueva
- **DADO** un dashboard al día
- **ENTONCES** el botón de la barra lateral se muestra discreto con el texto «Reiniciar»
- **CUANDO** el usuario lo pulsa
- **ENTONCES** no se instala nada
- **Y** el dashboard se relanza en el mismo puerto y la página se recarga cuando responde el proceso nuevo, aunque la versión sea la misma

#### Scenario: Reinicio forzado con versión nueva
- **DADO** un binario instalado por detrás de la última versión
- **ENTONCES** el botón de la barra lateral se destaca con el texto «Reiniciar con la última versión»
- **CUANDO** el usuario lo pulsa
- **ENTONCES** se instala la última versión y el dashboard se relanza con ella

#### Scenario: Reinicio pendiente
- **DADO** un binario instalado distinto del que sirve el dashboard y sin versión más reciente
- **ENTONCES** el botón de la barra lateral se destaca con el texto «Reiniciar con la última versión»
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UIP:1
    definitive: RF-UIP-05
    capability: tui-ui-parity
    requirement: Ecosistema por pestañas con los resultados junto a su acción (RF-UIP-05)
```
