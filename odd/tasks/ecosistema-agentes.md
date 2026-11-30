# ODD: Agentes de Ecosistema sin ruido, VS Code detectado y error real de OpenCode (ecosistema-agentes)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ecosistema-agentes.md`. Espejo Engram: `odd/ecosistema-agentes/tasks`.
> Rama: `feat/ecosistema-agentes` · worktree `C:\repos\axiom-wt\ecosistema-agentes\axiom`.

## Objetivo

Que el bloque «Agentes» de Ecosistema muestre solo los agentes que se pueden usar en el proyecto, que detecte VS Code cuando está instalado, que se pueda volver a detectar sin salir de la pantalla y que un fallo al instalar OpenCode diga la causa real.

## Problema y porqué

- **Ruido en la tabla.** La tabla lista todo el catálogo: Qwen Code (no admitido) y los agentes que solo tienen configuración global (Antigravity, Trae, Pi y Copilot CLI) ocupan filas que nunca tendrán un botón «Instalar». La columna «Admitido» solo distingue a Qwen.
- **VS Code no se detecta.** `vscode.Adapter.Detect` exige `code` en el `PATH` **y** la extensión `github.copilot` en `~/.vscode/extensions`. Copilot ya viene integrado en VS Code, así que esa carpeta puede no existir aunque VS Code y Copilot estén en uso (en el equipo del usuario solo hay `extensions.json`).
- **Sin forma de volver a detectar.** `GET /api/agents` vuelve a escanear en cada petición, pero la pantalla solo la pide al entrar o tras instalar. «Volver a diagnosticar» relanza el Doctor, no los agentes.
- **Error genérico de OpenCode.** `opencode.DetectRuntimeMajor` sustituye cualquier fallo de `opencode --version` (binario ausente, límite de 3 s, salida ilegible) por «OpenCode runtime version unavailable or unsupported…», que es lo que ve el usuario al instalar OpenCode desde el dashboard.

## Decisiones

- **Filtrar en la interfaz, no en la API.** `GET /api/agents` no cambia (RF-WEB-13): ya trae `supported` y `workspace`. La pantalla muestra un agente si está instalado en el proyecto, o si es admitido y tiene modo workspace. Un agente ya instalado se sigue viendo aunque deje de cumplirlo, para no esconder lo que hay en el proyecto.
- **Dos marcas.** Se quita «Admitido»; quedan «Detectado» y «En el proyecto». La regla de filtrado vive en `core/ecosystem.js` (`visibleAgents`), probada en Node.
- **«Detectar de nuevo»** en la cabecera del bloque: vuelve a pedir `GET /api/agents` y repinta solo ese bloque.
- **VS Code instalado = VS Code presente.** `Detect` da `true` si `code` o `code-insiders` están en el `PATH`, o si existe la instalación por defecto (Windows: `%LOCALAPPDATA%\Programs\Microsoft VS Code\Code.exe` y `%ProgramFiles%\Microsoft VS Code\Code.exe`; macOS: `/Applications/Visual Studio Code.app`). Las rutas del sistema solo se miran con el `HOME` real, como ya hace `vscodeUserDir`, para que las pruebas no vean el equipo. `DiscoverInstalled` sigue exigiendo `~/.copilot` (su `GlobalConfigDir`): «Detectado» sigue significando que su configuración global existe.
- **Error con causa.** `DetectRuntimeMajor` conserva la orden (`opencode --version`), la causa (binario no encontrado, límite de 3 s agotado, error de ejecución o versión no reconocida) y un extracto de la salida. El mensaje genérico desaparece; el comportamiento (no seleccionar recursos gestionados) no cambia.
- **Fuera de alcance.** El modo workspace de Copilot CLI (decisión de producto pendiente) y `system.ScanConfigs`, el escaneo de compatibilidad que usa `axiom validate`, que sigue mirando la extensión.

## Alcance autorizado

`internal/dashboard/assets/` (`index.html`, `js/screens/ecosystem.js`, `js/core/ecosystem.js`), `internal/dashboard/` (pruebas), `internal/agents/vscode/` (`adapter.go` y pruebas), `internal/opencode/` (`runtime.go` y pruebas), `docs/usage.md`, `docs/agents.md`, este documento y la spec viva `local-web-dashboard` mediante `axiom archive integrate`.

## Modo TDD

Sin configuración de TDD en el proyecto ni en la sesión: comprobaciones funcionales. Ejecutor: `go test` localizado en los paquetes tocados (`./internal/dashboard/`, `./internal/agents/vscode/`, `./internal/opencode/`) y `node --check` de los JS tocados. La suite entera la pasa la CI.

## Entrega

`single-pr`: una PR con un commit por tarea. Etiqueta `type:feature`. Previsión: unas 300 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Tabla de Agentes: `visibleAgents` en `core/ecosystem.js` (instalado, o admitido con modo workspace), sin columna «Admitido», texto de introducción con dos marcas y botón «Detectar de nuevo» que recarga solo los agentes; pruebas de assets y casos en Node; `docs/usage.md`. Ruta: inline (unidad pequeña, sin decisiones abiertas). Evidencia: `node --check` de `screens/ecosystem.js` y `core/ecosystem.js` (como `.mjs`) ok; `gofmt` limpio; `go vet ./internal/dashboard/` limpio; `go test ./internal/dashboard/` ok (paquete completo, 187 s), con `TestEcosystemLogicRuntime` ejecutado en Node (casos de `visibleAgents`). `TestEcosystemAgentsBlock` actualizada: sin «Admitido», filtro con `visibleAgents`, `redetectAgents` recarga solo los agentes y está enganchado en `initEcosystem`; `agentAction` ya no tiene la rama del motivo (la tabla no lista esos agentes).
  Cubre: RF-WEB-14
- [x] T2 · Detección de VS Code sin la extensión de Copilot: `code`/`code-insiders` en el `PATH` o instalación por defecto por sistema operativo; pruebas con `lookPath`, sistema operativo y entorno inyectados; `docs/agents.md`. Ruta: inline. Evidencia: `gofmt` limpio; `go vet ./internal/agents/vscode/` limpio; `go test ./internal/agents/vscode/` ok (nuevas: lanzador sin extensión, instalación por defecto en Windows y macOS, rutas del sistema ignoradas con un HOME que no es el real; la de configuración obsoleta ahora sin VS Code y con `~/.copilot`); `go test ./internal/agents/ ./internal/update/upgrade/ ./internal/components/communitytool/` ok (los llamadores de `DiscoverInstalled`); `go test ./internal/cli/` con las 101 pruebas de `copilot_cli_agent`, `install`, `run_integration`, `sync_copilot_agents`, `workspace_vscode`, `workspace_agents`, `doctor_project` y `sync` ok (132 s) en un equipo con `code` en el `PATH`. Efecto lateral observado: el doctor de proyecto (`doctor_project.go`) usa `configFound` de `Detect` sobre la raíz del proyecto; para VS Code Copilot antes daba siempre «sin configuración» y ahora sigue a la instalación de VS Code, como en la carpeta de usuario.
- [x] T3 · Causa real del fallo de `opencode --version` en `DetectRuntimeMajor`: orden, causa y extracto de salida; pruebas; integración de la spec viva. Ruta: inline. Evidencia: `gofmt` limpio; `go vet ./internal/opencode/` limpio; `go test ./internal/opencode/` ok (nuevas: `TestDetectRuntimeMajorExplainsTheCause` con ejecutable ausente, límite de tiempo, salida enorme, fallo con stderr y versión no reconocida, y `TestOutputExcerptCutsLongLines`); llamadores `go test ./internal/components/opencodeplugin/` y `go test ./internal/components/sdd/ -run 'OpenCode|Opencode'` ok. El límite de 3 s no cambia; ahora es la variable `runtimeProbeTimeout` para que la prueba no espere. `axiom archive integrate --odd ecosistema-agentes` escribió `openspec/specs/local-web-dashboard/spec.md` (RF-WEB-14) y `openspec/INDEX.md`.
  Cubre: RF-WEB-14

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Instalar un Agente en el Proyecto Activo desde el Dashboard (RF-WEB-14)

El servidor DEBE exponer `POST /api/agents/install` con un cuerpo `{"agent": "<id>"}` que instala ese único agente en el proyecto activo con el mismo núcleo que `axiom install --scope workspace --agent <id>`, sin depender del directorio actual del proceso. La instalación DEBE añadir el agente a `installed_agents` del estado del proyecto sin quitar los ya registrados. Antes de escribir nada, el servidor DEBE rechazar con `400` y el motivo un agente vacío, desconocido, no seleccionable o sin modo workspace, y con `409` una petición cuya raíz activa no es un proyecto de Axiom (sin marcador de workspace en ella). Un fallo de la instalación DEBE responder `500` con `success: false` y el error, que DEBE conservar la causa real (la orden que falló y por qué) en lugar de un mensaje genérico. Las instalaciones concurrentes DEBEN ejecutarse de una en una.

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

#### Scenario: El fallo de OpenCode conserva la causa

- **DADO** un equipo donde `opencode --version` no se puede ejecutar
- **CUANDO** se instala OpenCode en el proyecto desde el dashboard
- **ENTONCES** la respuesta es `500` con `success: false`
- **Y** el error nombra la orden `opencode --version` y la causa del fallo
```

## Progreso

- Worktree creado desde `origin/main` (`3ec8481ac`, merge de la #389). `axiom change start` → `not_applicable` (sin plugin de work item).
- T1 en `535e137a7`, T2 en `fa11579b1` y T3 en el commit que cierra la feature.
- Sin verificar: la prueba manual en el dashboard real (tabla, «Detectar de nuevo», VS Code detectado e instalar OpenCode) y la CI.

## Siguiente paso

Comprobación previa (`scripts/pre-pr-check.sh`) y PR con `type:feature`.
