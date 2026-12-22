# ODD: retirar Pi y configurar solo los agentes detectados (retirar-pi-agentes-detectados)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/retirar-pi-agentes-detectados.md`. Espejo Engram: `odd/retirar-pi-agentes-detectados/tasks`, proyecto `axiom`.
> Rama: `inc/retirar-pi-agentes-detectados` · worktree `C:\repos\axiom-wt\retirar-pi-agentes-detectados\axiom`, desde `main` `8c14aa07b`.

## Objetivo

Que Axiom no instale ni proporcione ningún agente: se retira Pi y `axiom install` y `axiom sync` solo configuran los agentes que detectan en el equipo.

## Problema y porqué

- Pi es el único agente para el que Axiom ejecuta instalaciones: `pi install` de seis paquetes npm de terceros y `npm exec --yes --package gentle-engram@latest`. Para distribuir Axiom en la empresa, los componentes no pueden salir de fuentes no revisadas. El usuario decidió retirarlo (2026-12-22).
- Los demás agentes reciben configuración aunque no estén en el equipo: `--agent <id>` no comprueba nada y, sin `--agent` y sin ningún agente detectado, `defaultAgentsFromDetection` los elige todos.

## Decisiones

- **Pi, sin lápidas**, como en `retirar-agentes`: `install`, `sync`, `uninstall` y `doctor` dejan de conocer sus rutas, y la limpieza de lo que dejaron versiones anteriores es manual (notas de migración). Un estado guardado con `pi` sigue cargando: el lector tolerante (`model.IsKnownAgentID`) lo ignora con un aviso. Los campos de estado propios de Pi se ignoran y desaparecen en la siguiente escritura.
- **Detectado** es lo que diga el adaptador (`Adapter.Detect`): el ejecutable o la aplicación están instalados, o existe su carpeta de configuración de usuario. No se cambia la detección de cada agente.
- **`install --agent X`** con algún agente no detectado falla antes de escribir y nombra los que faltan; no se recorta la lista en silencio (mismo criterio que los no seleccionables).
- **`install` sin `--agent`** configura los seleccionables detectados. Sin ninguno, falla antes de escribir y dice que hay que instalar antes un agente; ya no los elige todos.
- **`sync --agent X`** no detectado falla igual. **`sync` con la lista del estado** omite los no detectados con un aviso, sincroniza el resto y no los quita del estado: un proyecto compartido puede registrar agentes que otra persona sí tiene.
- **Dashboard**: instalar en el proyecto un agente no detectado se rechaza con `400` y el motivo antes de escribir.
- **Históricos** sin tocar: `docs/archive`, `docs/audits`, `docs/plan`, `docs/releases` ya publicados, `docs/redesign`, `openspec/changes/archive` y los `odd/tasks/` cerrados.

## Alcance autorizado

Código, pruebas, assets, documentación y specs vivas que mencionan Pi; selección de agentes de `install`, `sync` y dashboard. Fuera de alcance: cómo detecta cada adaptador su agente, el resto de la fase A de la distribución corporativa y cualquier push a GitLab.

## Modo TDD

Desactivado (`openspec/config.yaml`: `strict_tdd: false`). En este equipo no se ejecuta `go test`, `go build` ni `go run` (Cortex): en local, `go vet`, `gofmt` y `scripts/deadcode-ratchet.sh`; las pruebas, en la CI de la PR.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 5.500 líneas borradas y unas 500 nuevas.

## Tareas

- [x] **T1.** Retirar Pi del código, las pruebas y los assets. Ruta: escritor delegado, para proteger el contexto de la sesión principal (unos 55 ficheros).
- [x] **T2.** Configurar solo agentes detectados en `install`, `sync` y dashboard, con pruebas. Ruta: en línea, después de T1 (comparten `run.go`, `sync.go` y `validate.go`).
- [x] **T3.** Documentación, notas de migración y specs vivas (`axiom archive integrate --odd retirar-pi-agentes-detectados`). Ruta: en línea.
- [x] **T4.** Comprobaciones locales, PR y CI en verde.

## Criterios de aceptación

- El catálogo y `internal/model` no conocen `pi`; `--agent pi` falla como cualquier agente desconocido y un estado que lo incluya carga y sincroniza el resto con un aviso.
- Ningún camino de `install` ni `sync` ejecuta comandos para instalar un agente o sus paquetes.
- `install` y `sync` no escriben la configuración de un agente no detectado.
- `go vet ./...`, `gofmt -l` y el ratchet de código muerto limpios en local; checks obligatorios de la PR en verde.

## Spec viva

### Capacidad: axiom-tui-branding

```openspec
## ADDED Requirements

### Requirement: Axiom Solo Configura Agentes Detectados y No Instala Ninguno (RF-TUI-04)

Axiom NO DEBE instalar ni proporcionar ningún agente, ni ejecutar órdenes que instalen paquetes de un agente. Un agente se da por detectado cuando su programa está instalado o existe su carpeta de configuración de usuario, según su adaptador.

- `axiom install --agent` y `axiom sync --agent` DEBEN fallar antes de escribir nada si alguno de los agentes pedidos no se detecta, nombrando solo los que faltan. NO DEBEN recortar la lista en silencio.
- `axiom install` sin `--agent` DEBE configurar solo agentes detectados; sin ninguno, DEBE fallar antes de escribir y decirlo.
- `axiom sync` sin `--agent` DEBE omitir con un aviso los agentes registrados que no se detectan, sincronizar el resto y conservarlos en el estado del proyecto.

#### Scenario: Pedir un agente que no está en el equipo no escribe nada

- **DADO** un equipo donde se detecta Trae y no se detecta Cursor
- **CUANDO** se ejecuta `axiom install --agent trae-ide,cursor`
- **ENTONCES** la orden falla y nombra `cursor`
- **Y** no se escribe ningún fichero ni se lanza ninguna orden

#### Scenario: Sin agentes detectados no se elige todo el catálogo

- **DADO** un equipo sin ningún agente detectado
- **CUANDO** se ejecuta `axiom install` sin `--agent`
- **ENTONCES** la orden falla, dice que no se detecta ningún agente y no escribe nada

#### Scenario: Sincronizar omite y conserva los registrados que faltan

- **DADO** un proyecto que registra `claude-code` y `cursor` en un equipo donde solo se detecta Claude Code
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** se sincroniza Claude Code y se avisa de que `cursor` se omite
- **Y** el estado del proyecto sigue registrando los dos
```

### Capacidad: axiom-user-state-and-env

```openspec
## MODIFIED Requirements

### Requirement: Migración defensiva desde ~/.gentle-ai (RF-UST-02)
Al arrancar, el sistema DEBE mover una sola vez el estado heredado de `~/.gentle-ai/` a `~/.axiom/`: `state.json` y `backups/` (cada respaldo por su id, sin pisar los existentes). Solo mueve lo que no existe ya en el destino, es idempotente, descarta la caché heredada, no toca `bin/` y retira `~/.gentle-ai` únicamente si queda vacío. Tras migrar, ninguna ruta de lectura DEBE consultar `~/.gentle-ai/`.

#### Scenario: Migración automática en el primer arranque
- **DADO** un equipo con `~/.gentle-ai/state.json` configurado y sin `~/.axiom/state.json`
- **CUANDO** se invoca cualquier comando de Axiom
- **ENTONCES** el archivo se mueve a `~/.axiom/state.json`
- **Y** la ejecución continúa normalmente utilizando el nuevo archivo

#### Scenario: La migración no pisa el destino y es idempotente
- **DADO** un `~/.axiom/state.json` existente y un `~/.gentle-ai/state.json`
- **CUANDO** se repite el arranque
- **ENTONCES** `~/.axiom/state.json` conserva su contenido
- **Y** la segunda ejecución no cambia nada
(Previously: la migración copiaba solo `state.json` al resolver el estado y las lecturas conservaban `~/.gentle-ai/state.json` como alternativa.)
```

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Instalación del Hook por `axiom sync` y Prohibición de Hooks de Git (RF-BRA-23)

`axiom sync` DEBE instalar `axiom branch guard` como hook en los runtimes donde existan hooks demostrados (Claude Code, Codex, OpenCode y VS Code Copilot) de forma idempotente y determinista (misma entrada, mismo resultado), sin duplicar entradas en ejecuciones repetidas y sin alterar las entradas de hooks ajenas. Una ejecución posterior de `axiom sync` que ya no deba instalarlo DEBE retirarlo. NO DEBE instalar hooks de git (`pre-commit`, `pre-push`, ni otros) en ningún repositorio, propio o de terceros. NO DEBE instalarse en los runtimes sin canal demostrado. Con el ámbito de instalación `workspace` (el predeterminado) el hook queda en la configuración del proyecto; con `--scope global` queda en la de usuario, que corre en todo repositorio. En ambos casos la inercia de RF-BRA-22 fuera de proyectos Axiom y fuera de repositorios con un cambio activo registrado es condición de esta instalación: el hook no hace nada, no lanza procesos y no escribe en ellos. Un proyecto Axiom es el que tiene un `axiom.yaml` propio o el que se alcanza mediante un puntero `.axiom-workspace`, en el directorio o en un ancestro; un `openspec/` suelto no basta. El formato del hook de Codex se verifica en su documentación oficial al implementar (A-2). En VS Code Copilot el hook se instala solo con el ámbito `workspace`, en un fichero propio de Axiom (`.github/hooks/axiom-branch-guard.json`, con el formato del arnés de Copilot) que no altera los demás ficheros de `.github/hooks`. Como en `preToolUse` de ese arnés cualquier código de salida distinto de 0 deniega la escritura, la orden instalada DEBE terminar con código 0 aunque `axiom` falte o falle, y la decisión DEBE ir solo por la salida estándar.
(Previously: los runtimes con hook eran Claude Code, Codex y OpenCode)
(Previously: la inercia exigida era solo fuera de proyectos Axiom)
(Previously: la inercia se justificaba solo por la configuración global de Claude Code y un `openspec/` suelto valía como marcador de proyecto Axiom)

#### Scenario: Instalación en los runtimes con hooks
- **DADO** un proyecto con Claude Code, Codex, OpenCode y VS Code Copilot configurados
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** cada uno incluye una entrada de hook que invoca `axiom branch guard`

#### Scenario: Sincronizar dos veces no duplica
- **DADO** la instalación anterior
- **CUANDO** se ejecuta `axiom sync` por segunda vez
- **ENTONCES** la configuración de cada runtime es byte a byte idéntica a la anterior

#### Scenario: No se instalan hooks de git
- **DADO** un proyecto con repositorios
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** ningún repositorio contiene hooks de git nuevos

#### Scenario: Las entradas ajenas se conservan
- **DADO** un runtime con hooks propios del usuario
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** los hooks del usuario permanecen sin alterar

#### Scenario: En un repositorio ajeno la instalación global es inerte
- **DADO** el hook instalado en la configuración global de Claude Code y un repositorio de terceros sin `axiom.yaml` ni puntero `.axiom-workspace` resoluble (aunque tenga un `openspec/`)
- **CUANDO** el runtime invoca el hook para escribir en ese repositorio
- **ENTONCES** el hook no bloquea, no avisa, no lanza procesos y no escribe nada

#### Scenario: VS Code Copilot recibe un fichero de hooks propio que nunca deniega por fallo
- **DADO** un proyecto con VS Code Copilot y un fichero de hooks del equipo en `.github/hooks/`
- **CUANDO** se ejecuta `axiom sync` con el ámbito `workspace`
- **ENTONCES** `.github/hooks/axiom-branch-guard.json` declara `axiom branch guard --agent vscode-copilot` en `preToolUse` y en `postToolUse` para las herramientas de escritura
- **Y** la orden termina con código 0 aunque `axiom` no esté en el `PATH`
- **Y** el fichero de hooks del equipo queda byte a byte igual

#### Scenario: Con el ámbito global VS Code Copilot no recibe hooks
- **DADO** VS Code Copilot configurado
- **CUANDO** se ejecuta `axiom sync --scope global`
- **ENTONCES** no se escribe ningún fichero de hooks de VS Code Copilot

### Requirement: Disparo del Autofetch por Hook de Sesión y por la Doctrina (RF-BRA-40)

Con el interruptor encendido, el autofetch MUST dispararse en tres momentos: (1) al iniciar la sesión, mediante un hook propio de inicio de sesión que `axiom sync` instala en Claude Code y en Codex y que ejecuta `axiom autofetch run --agent <runtime>`; (2) antes de `axiom branch ensure` (RF-BRA-10); (3) antes de presentar cada parada de una puerta de revisión, por doctrina del orquestador, que MUST ejecutar `axiom autofetch run` (sujeto al intervalo mínimo de RF-BRA-39) y relayar sus avisos. En los runtimes sin canal de hook demostrado (Gemini, Cursor, Antigravity, Kiro y OpenCode por esta vía) el disparo de inicio de sesión MUST ser solo doctrinal.

La orden instalada del hook MUST ser fail-open: MUST terminar siempre con código 0, aunque `axiom` falte o falle; MUST NOT bloquear el arranque de la sesión; y MUST ser inerte fuera de un proyecto Axiom (un `axiom.yaml` propio o un puntero `.axiom-workspace`, en el directorio o en un ancestro, RF-BRA-23) y con el interruptor apagado: no lanza procesos de git, no hace red y no escribe. Los avisos de `run` MUST emitirse por el canal de contexto adicional del runtime, y solo cuando hay algo relevante. La instalación MUST ser idempotente y determinista, conservar las entradas de hooks ajenas y no alterar el hook de `axiom branch guard`; una ejecución posterior de `axiom sync` que ya no deba instalarlo, y la desinstalación, MUST retirarlo. La instalación del hook MUST NOT depender del estado del interruptor (el hook es inerte cuando está apagado) y MUST NOT instalar hooks de git.

La regla de doctrina de los textos del orquestador (y de las guías `AGENTS.md`, `GEMINI.md` y del manual de inicio) MUST pasar a decir que el `--fetch` exige la autorización explícita de la persona, salvo que la persona haya encendido el autofetch.

#### Scenario: `axiom sync` instala el hook de sesión en Claude Code y Codex

- **DADO** un proyecto con Claude Code y Codex configurados
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** la configuración de cada uno incluye una entrada de inicio de sesión que ejecuta `axiom autofetch run --agent <runtime>`

#### Scenario: Sincronizar dos veces no duplica y conserva lo ajeno

- **DADO** la instalación anterior y un hook de inicio de sesión propio del usuario
- **CUANDO** se ejecuta `axiom sync` por segunda vez
- **ENTONCES** la configuración de cada runtime es byte a byte idéntica a la anterior
- **Y** el hook del usuario y la entrada de `axiom branch guard` permanecen sin alterar

#### Scenario: La desinstalación retira el hook

- **DADO** el hook de inicio de sesión instalado
- **CUANDO** se desinstala Axiom, o `axiom sync` ya no debe instalarlo
- **ENTONCES** la entrada de `axiom autofetch run` desaparece de la configuración del runtime
- **Y** las entradas ajenas permanecen

#### Scenario: El hook termina siempre en 0 y no bloquea

- **DADO** el hook instalado, un remoto inalcanzable o `axiom` ausente del `PATH`
- **CUANDO** el runtime inicia la sesión
- **ENTONCES** la orden del hook termina con código 0
- **Y** el `run` completo termina en unos 10 segundos como máximo (fetch acotado a unos 8 segundos más lecturas locales y avance) y el arranque de la sesión no espera más que esa cota

#### Scenario: El hook es inerte fuera de proyectos Axiom

- **DADO** el hook instalado en la configuración global y un repositorio sin `axiom.yaml` ni puntero `.axiom-workspace` resoluble
- **CUANDO** se inicia la sesión en ese repositorio
- **ENTONCES** el hook no lanza procesos, no hace red, no avisa y no escribe nada

#### Scenario: El hook es inerte con el interruptor apagado

- **DADO** el hook instalado en un proyecto Axiom con el interruptor apagado
- **CUANDO** se inicia la sesión
- **ENTONCES** no se ejecuta ninguna operación de red ni se emite ningún aviso

#### Scenario: Los avisos llegan por el contexto adicional solo si hay algo relevante

- **DADO** el interruptor encendido y un commit entrante relevante para el cambio actual
- **CUANDO** el hook ejecuta `axiom autofetch run --agent claude-code`
- **ENTONCES** el aviso se emite por el canal de contexto adicional del runtime
- **Y** sin nada relevante no se emite ninguna salida de contexto

#### Scenario: Los runtimes sin hook demostrado quedan solo con la doctrina

- **DADO** Gemini, Cursor, Antigravity, Kiro u OpenCode configurados
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** no se instala ningún hook de inicio de sesión de autofetch en ellos
- **Y** la ejecución termina con normalidad

#### Scenario: La doctrina condiciona la regla de `--fetch` al autofetch

- **DADO** los textos generados para el orquestador, `AGENTS.md`, `GEMINI.md` y el manual de inicio
- **CUANDO** se inspecciona la regla sobre `--fetch`
- **ENTONCES** exige la autorización explícita de la persona salvo que haya encendido el autofetch
- **Y** la doctrina indica ejecutar `axiom autofetch run` antes de presentar cada parada
```

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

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
```

### Capacidad: sdd-orchestrator-assets

```openspec
## MODIFIED Requirements

### Requirement: Optional Research Lifecycle Parity Across Catalog Agents (RF-ORQ-15)

All source orchestrator templates MUST render equivalent optional research lifecycle guidance; mappings MAY be shared. Every AgentID returned by `catalog.AllAgents()` MUST render that guidance, including VS Code Copilot/Trae/Kiro using the generic runtime family.
(Previously: the generic runtime family also listed Pi, retired from the catalog.)

#### Scenario: Catalog-derived parity test renders all agents

- GIVEN the current catalog's supported AgentIDs
- WHEN each ID is passed through the real orchestrator asset renderer
- THEN every rendered variant contains the optional research lifecycle guidance
- AND no rendered variant contains a `Review Execution Contract` section, its marker, `review/start(target)` or a refuter batch
- AND optional research guidance is rendered identically across the equivalent runtime families
```

### Capacidad: tui-ui-parity

```openspec
## MODIFIED Requirements

### Requirement: Diagnóstico de Salud del Sistema (Axiom Doctor) en Web UI (RF-UIP-01)
El servidor HTTP local DEBE exponer el endpoint `GET /api/ecosystem/doctor` que recopila y retorna el estado de salud de los agentes compatibles (Claude Code, OpenCode, Codex), herramientas del sistema (Git, Go, Node.js), permisos del directorio de usuario (`~/.axiom/`) y configuración general. El frontend web DEBE renderizar estos diagnósticos en tarjetas con indicadores visuales claros (verde: saludable, amarillo: advertencia, rojo: error).
(Previously: la lista de agentes incluía Pi, retirado del catálogo.)

#### Scenario: Consulta de diagnóstico de salud del sistema
- **DADO** el servidor del Dashboard Web activo
- **CUANDO** se realiza una petición `GET /api/ecosystem/doctor`
- **ENTONCES** el servidor responde con código `200 OK`
- **Y** el cuerpo JSON contiene la lista de diagnósticos con campos `name`, `status` (`ok`, `warning`, `error`), `details` y `recommendation`
```

### Capacidad: visual-decoupling

```openspec
## MODIFIED Requirements

### Requirement: Rutas de instrucciones con nomenclatura Axiom (RF-VIS-01)
Los adaptadores de agentes DEBEN utilizar rutas y nombres de archivos que contengan el prefijo o identificador `axiom` en lugar de `gentle-ai`.
(Previously: no fijaba la ruta del steering de Kiro, que vuelve al catálogo como `kiro`.)

#### Scenario: Archivo de instrucciones en VS Code Copilot
- **DADO** el adaptador de VS Code Copilot
- **CUANDO** se consulta la ruta del archivo de system prompt mediante `SystemPromptFile()`
- **ENTONCES** el nombre del archivo retornado es `axiom.instructions.md` (ubicado en la carpeta de prompts del usuario)

#### Scenario: Archivo de steering en Kiro
- **DADO** el adaptador de Kiro
- **CUANDO** se consulta la ruta del archivo de system prompt mediante `SystemPromptFile()`
- **ENTONCES** la ruta retornada es `~/.kiro/steering/axiom.md`
- **Y** el steering heredado `~/.kiro/steering/gentle-ai.md` figura en `LegacySystemPromptFiles()`
```

## Progreso

- 2026-12-22: worktree y documento creados.
- **T1**, `b6256051b` (escritor delegado): Pi fuera del código, las pruebas y los assets, junto con los comandos de instalación que quedaban sin llamantes. `go vet ./...` (Windows, Linux, macOS y `real_agent_e2e`), `gofmt -l` y ratchet limpios. Efectos: la migración desde `~/.gentle-ai` ya no mueve `pi-codegraph.json` y `.pi/skills` sale de las raíces del registro de skills.
- **T2**, `9ba89911d` (en línea): `agents.IsDetected` decide en `install`, `sync` y dashboard. `go vet` de los paquetes tocados, `gofmt -l` y ratchet limpios. Pruebas nuevas sin ejecutar en local: las valida la CI.
- **T3** (en línea): documentación sin Pi, notas en `docs/releases/notas-retirada-pi.md` y spec viva integrada. En `change-branch-lifecycle` se corrigen además a mano dos líneas de prosa (principios y fuera de alcance) que nombraban Pi: no pertenecen a ningún requisito y la delta no las alcanza.
- **T4**: PR https://github.com/IGutierrezZ/axiom/pull/551. La primera CI falló en nueve pruebas y ninguna señalaba un error de la detección: cifras de agentes que contaban a Pi (README y tres pruebas), líneas base de tamaños y de rechazos sin bajar, el rechazo de agente no detectado sin una orden de salida reconocible, dos pruebas de `doctor` con Cursor, que no tiene ejecutable que comprobar, y una de `sync` que leía el `XDG_CONFIG_HOME` de la máquina. Corregidas en `8b6e04059`, con todos los checks de la PR en verde.

## Siguiente paso

Ninguno: cambio cerrado. El usuario autorizó la fusión con la CI en verde.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:TUI:1
    definitive: RF-TUI-04
    capability: axiom-tui-branding
    requirement: Axiom Solo Configura Agentes Detectados y No Instala Ninguno (RF-TUI-04)
```
