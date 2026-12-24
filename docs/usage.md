# Usage

← [Back to README](../README.md)

---

## Interfaz de Axiom

Ejecuta `axiom` sin argumentos en una terminal interactiva para abrir la interfaz web local, igual que `axiom ui`. Sin terminal interactiva, `axiom` devuelve un error. La instalación de agentes se hace con `axiom install`; hoy la interfaz web no instala agentes. `install`, `setup`, `sync`, `upgrade`, `update`, `uninstall`, `restore`, `backup` y `doctor` siguen en la CLI.

La barra lateral del panel enlaza el **Manual** (`/manual/`, en pestaña nueva): el manual de usuario interactivo, embebido en el binario. Sus vídeos no viajan con Axiom: cada hueco ofrece «Descargar de GitHub» y guarda el MP4, verificado con SHA-256, en `~/.axiom/manual/videos/`. Véase [vídeos del manual](manual/videos.md#descarga-desde-el-panel).

```bash
axiom
```

Antes de modificar cualquier fichero gestionado, Axiom crea una copia de seguridad que permite restaurar la configuración si es necesario.

> La versión que retiró la TUI, las personas `gentleman` y `neutral`, los presets, los temas y el agent builder no limpia lo que dejaron las versiones anteriores. La lista de limpieza manual está en [Notas de retirada](releases/notas-retirada-arranque.md).

---

## CLI Commands

### install

Configuración inicial: detecta tus herramientas y configura los agentes y componentes seleccionados. Al instalar un único agente con `--agent X`, Axiom **añade** el nuevo agente a la lista `installed_agents` existente en el estado del ámbito (`~/.axiom/state.json` en global; `.axiom/state.json` en la raíz del proyecto en workspace; si el proyecto aún no tiene el suyo, las preferencias parten del estado global como semilla de solo lectura, sin los agentes, véase [Estado de instalación por proyecto](#cli-flags-install)) y **conserva** los valores de `model_assignments`; no sobrescribe todo el estado. Axiom migra una vez el estado antiguo de `~/.gentle-ai/` a `~/.axiom/`.

**Ámbito predeterminado: el proyecto.** `install`, `setup`, `sync` y `uninstall` trabajan por defecto con `--scope workspace`: escriben en la raíz del proyecto y no en tu carpeta de usuario. El ámbito global sigue disponible, pero solo se elige con `--scope global` explícito en la orden y `install` lo avisa antes de escribir. `AXIOM_INSTALL_SCOPE=global` se rechaza con un error, y el panel no ofrece el ámbito global. Con el ámbito workspace:

- Axiom no escribe en tu HOME salvo lo declarado: el binario `axiom`, el binario de Engram y el registro del hub (`~/.axiom/workspaces.json`). `~/.axiom` (o `AXIOM_STATE_DIR`) solo guarda el hub, las copias de seguridad, `bin` y la caché; el estado de cada proyecto vive en `<raíz>/.axiom/state.json`, sin versionar.
- Lo opcional es opt-in. CodeGraph no entra en el conjunto por defecto y hay que pedirlo expresamente; si lo eliges, conserva su huella en HOME y Axiom la avisa.
- El componente de permisos solo añade reglas de denegación (`deny`) y nunca fija modos de autoaprobación. Detalle en [Componentes](components.md).
- Un directorio cuenta como proyecto de Axiom solo si tiene un `axiom.yaml` propio, o el que se alcanza mediante el puntero `.axiom-workspace` de un multirepo, en él o en un ancestro. Un `openspec/` suelto no basta. Los hooks que Axiom instala (registro de skills, guarda de rama y preflight SDD) no hacen nada fuera de un proyecto así.
- Cada agente recibe su configuración en las rutas de proyecto que lee (véase [Agentes](agents.md#modo-workspace-por-agente)). Trae y Antigravity no tienen modo workspace y se omiten con un aviso; Qwen Code ya no se puede elegir ([agentes no disponibles](agents.md#agentes-no-disponibles-de-momento)).

Axiom no instala agentes: solo configura los que detecta en el equipo ([qué pasa con los demás](agents.md#axiom-no-instala-agentes)).

```bash
# Conjunto por defecto (Engram, SDD, skills, Context7, permisos y persona) para varios agentes
axiom install \
  --agent claude-code,opencode,gemini-cli

# Solo Engram y SDD para Cursor
axiom install \
  --agent cursor \
  --component engram,sdd

# Selección de componentes y skills concretos
axiom install \
  --agent claude-code \
  --component engram,sdd,skills,context7,persona,permissions \
  --skill go-testing,skill-creator,work-unit-commits,issue-creation

# Previsualiza primero el plan sin aplicar cambios
axiom install --dry-run \
  --agent claude-code,opencode
```

### skill-registry refresh

Refresh the project-local skill registry used by orchestrators before they delegate work:

```bash
axiom skill-registry refresh
axiom skill-registry refresh --force
axiom skill-registry refresh --cwd /path/to/project --quiet
```

The command scans project skills first (`skills/`, `.opencode/skills/`, `.claude/skills/`, `.github/skills/`, and other supported workspace skill roots), then global agent skill directories. Project-local skills win over same-name global skills.

The command writes `.atl/skill-registry.md` and `.atl/.skill-registry.cache.json`. The cache fingerprint includes schema version plus each discovered `SKILL.md` file path, mtime, and size, so normal startup is a cheap cache-hit when skills have not changed.

Codex, Claude Code, and OpenCode installs wire this command into startup/plugin hooks. Keep those hook/plugin scan roots in sync when changing these discovery rules.

El registro es inerte fuera de los proyectos de Axiom, es decir, donde ni el directorio ni ninguno de sus ancestros tiene un `axiom.yaml` (propio o alcanzado por un puntero `.axiom-workspace`). Allí el comando, tanto lanzado a mano como por un hook, termina con código 0 sin crear `.atl/`, sin tocar el `AGENTS.md` del repositorio y sin guardar nada en Engram; con `--quiet` no imprime nada. Así los hooks instalados en tu equipo no ensucian repositorios ajenos. Dentro de un proyecto, la sección `## Skills` de `AGENTS.md` apunta cada skill a una sola carpeta: si una skill existe en `.agents/skills` y en la carpeta propia de un agente, el índice usa la compartida `.agents/skills`; una copia en `skills/` o en una raíz declarada en `axiom.yaml` sigue ganando a ambas.

See [Skill Registry](skill-registry.md) for the full index-first flow and diagrams.

### sync

Actualiza los recursos gestionados a la versión vigente. Ejecútalo después de sustituir o actualizar el binario `axiom`, por ejemplo con `axiom upgrade` o `go install`. No reinstala otros binarios (Engram); solo actualiza el contenido de prompts, las skills, las configuraciones MCP y los orquestadores SDD.

> **Importante:** `axiom sync` actualiza los agentes registrados como instalados por Axiom, no todos los directorios de configuración de agentes de tu equipo.
>
> Axiom guarda los destinos seleccionados en `~/.axiom/state.json` con `--scope global` y en `<raíz del workspace>/.axiom/state.json` con `--scope workspace` (el ámbito predeterminado de `setup`). Las siguientes ejecuciones de `sync` utilizan esa selección para no escribir accidentalmente en herramientas que no hayas elegido gestionar. Axiom migra una vez el estado antiguo de `~/.gentle-ai/state.json` a `~/.axiom/`. Si repites la instalación y seleccionas un único agente, esa selección pasa a ser el ámbito predeterminado de sincronización.
>
> Antes de sincronizar, puedes previsualizar el ámbito activo con `axiom sync --dry-run`. Para sincronizar agentes que no figuran en la selección guardada, indícalos explícitamente con `--agent`.

```bash
# Previsualiza qué agentes actualizará la sincronización
axiom sync --dry-run

# Sincroniza los agentes registrados en el estado del ámbito (~/.axiom/state.json en global, .axiom/state.json del proyecto en workspace)
axiom sync

# Sincroniza solo agentes concretos
axiom sync --agent claude-code --agent opencode
```

Sync is safe and idempotent — running it twice produces no changes the second time. When files change, the summary reports the changed file count and lists the changed file paths. Every report (changes, no-op and `--dry-run`) also names the effective scope and its root right after the header, for example `Scope: workspace (C:\repos\axiom)` or `Scope: global (C:\Users\me)`. The default scope is `workspace`, so use `axiom sync --scope global` to refresh the user-wide installation.

`sync` actualiza el conjunto de componentes gestionados para los agentes seleccionados. No admite `--component`; usa `--include-permissions` para incluir voluntariamente el componente de permisos (solo añade reglas de denegación y sigue el ámbito). El `axiom sync` diferido que Axiom lanza tras una autoactualización, añaden `--include-permissions` por su cuenta cuando descubren Codex; es inocuo, porque Codex no tiene overlay de permisos en ningún ámbito y no se escribe nada para él. La opción heredada `--include-theme` aún se interpreta por compatibilidad, pero no instala ni sincroniza temas.

CodeGraph es opcional: el conjunto por defecto no lo instala y `sync` no lo añade por su cuenta. Si ya lo tenías, `sync` lo mantiene por la selección guardada o por la guía gestionada que Axiom ya escribió.

Tras actualizar el binario, `axiom sync --dry-run` previsualiza los destinos seleccionados y `axiom sync` actualiza sus instrucciones principales de autorización remota. Para elegir un cliente gestionado concreto, por ejemplo, usa `axiom sync --agent opencode`. Estas instrucciones de comportamiento se incorporan siempre, sin necesidad de seleccionar persona, SDD o `--include-permissions`. Exigen autorización explícita del destino, la operación y las credenciales o sesión antes de realizar trabajo remoto o descubrir y reutilizar accesos existentes.

This update covers the primary instruction carriers only. Executor roles, and named profiles require separate behavioral coverage. Existing automation modes and remembered approvals may suppress runtime prompts. The guidance is not a sandbox or a fresh-human-per-execution guarantee. Shared settings merging and profile cleanup preserve existing permission-rule order.

Para activar por separado las solicitudes nativas de autorización de comandos remotos en OpenCode, usa `axiom sync --agent opencode --include-permissions`. De forma predeterminada se solicita autorización para `ssh`, `scp`, `sftp` y `rsync` directos, con o sin argumentos; también se solicita de forma conservadora para `rsync` local. Las restricciones existentes y las autorizaciones personalizadas explícitas siguen teniendo prioridad, por lo que una configuración propia puede permitir comandos remotos. Los valores predeterminados no reescriben esas autorizaciones. Las excepciones por agente y las autorizaciones recordadas también pueden omitir la solicitud.

Matcher fixtures follow OpenCode [v1.2.27 wildcard matching](https://github.com/anomalyco/opencode/blob/v1.2.27/packages/opencode/src/util/wildcard.ts) and its last-matching permission evaluation. They do not prove interception of absolute executable paths, env wrappers, interpreters, or arbitrary compound shell syntax; the runtime extracts command nodes separately. Issue #4324 remains open for all-client/all-role completion.

### uninstall

Elimina únicamente la configuración de Axiom de uno o más agentes. No desinstala paquetes ni binarios externos: retira secciones gestionadas de prompts, entradas MCP, skills, fragmentos de configuración y otros ficheros gestionados; después actualiza el estado de instalación del ámbito.

Antes de aplicar cualquier cambio, Axiom crea una copia de seguridad de los ficheros afectados.

`uninstall` tiene el mismo ámbito que `install` y `sync`: `--scope workspace` (el valor por defecto) o `--scope global`, o la variable `AXIOM_INSTALL_SCOPE`, que solo admite `workspace`: el global exige `--scope global`. Cada ámbito revierte lo suyo y no toca el otro.

```bash
# Desinstalación parcial para agentes concretos (ámbito workspace, el predeterminado)
axiom uninstall \
  --agent claude-code \
  --agent opencode

# Desinstalación parcial solo de componentes concretos
axiom uninstall \
  --agent claude-code \
  --component sdd,persona,context7

# Desinstalación completa del proyecto: todo lo que Axiom gestiona en este workspace
axiom uninstall --all

# Desinstalación completa de lo que Axiom tiene en tu carpeta de usuario
axiom uninstall --all --scope global

# Además, borra la raíz de estado de Axiom (~/.axiom o AXIOM_STATE_DIR)
axiom uninstall --all --scope global --purge-state

# Omite la solicitud de confirmación
axiom uninstall --agent cursor --component skills --yes
```

En una desinstalación parcial sin `--component`, Axiom retira todos los componentes desinstalables que gestiona para los agentes seleccionados.

Los plugins comunitarios de OpenCode que registraron versiones anteriores se quitan con `axiom uninstall opencode-plugin sub-agent-statusline` y `axiom uninstall opencode-plugin sdd-engram-plugin`. Axiom ya no los instala ni los actualiza: véase la [nota de retirada](releases/notas-retirada-plugins-opencode.md).

#### Ámbito workspace

La raíz del proyecto es la misma que usa `install` (el `axiom.yaml` más cercano o, si no hay, la raíz git), así que lanzar el comando desde una subcarpeta revierte el proyecto entero y avisa de ello. `HOME` no se toca. Por agente, `uninstall` retira lo que `install` y `sync` escriben en el proyecto:

| Agente | Se retira del proyecto | Se conserva |
| --- | --- | --- |
| Claude Code | `.claude/` gestionado (agentes, comandos, skills, `output-styles/axiom.md`), las secciones de `.claude/CLAUDE.md`, los hooks de Axiom y las reglas `permissions.deny` de Axiom en `.claude/settings.json`, y las entradas `engram` y `context7` de `.mcp.json` (solo si VS Code Copilot no sigue instalado en el proyecto, porque comparten el fichero) | Tu `deny`, tu `defaultMode`, tus servidores MCP y tus agentes y skills propios |
| OpenCode | Las claves gestionadas de `opencode.json(c)` (agentes con la marca de Axiom, `mcp.engram`, `mcp.context7`, reglas `permission` de Axiom, `default_agent` solo si lo puso Axiom), la entrada de `instructions` que apunta a `.opencode/axiom.md`, ese fichero y `.opencode/{commands,plugins,prompts/sdd}` | El resto de `opencode.json`, tus `instructions` y tus servidores MCP |
| Gemini CLI | `.gemini/AXIOM.md`, su nombre en `context.fileName` (la clave entera si solo quedan los nombres por defecto) y `mcpServers.engram` y `mcpServers.context7` de `.gemini/settings.json` | Los demás nombres de `context.fileName`, `GEMINI.md` y tu configuración |
| Codex | El bloque `<!-- axiom:workspace-instructions -->` de `developer_instructions` en `.codex/config.toml`, `.codex/axiom-instructions.md`, `.codex/engram-compact-prompt.md`, `.codex/hooks.json` (solo los hooks de Axiom), `[mcp_servers.engram]`, `[mcp_servers.context7]` y las claves que Axiom escribe con su valor (`experimental_compact_prompt_file`, `features.multi_agent = true`, `agents.max_threads = 4`, `agents.max_depth = 2`) | El texto tuyo de `developer_instructions`, tus servidores y cualquier otra clave o valor |
| VS Code Copilot | `.github/instructions/axiom.instructions.md`, `.github/hooks/axiom-branch-guard.json` (si no lo editaste), los servidores `engram` y `context7` de `.mcp.json` (solo si Claude Code no sigue instalado en el proyecto, porque comparten el fichero) y los que dejaron en `.vscode/mcp.json` las instalaciones anteriores | `.github/copilot-instructions.md`, tus hooks de `.github/hooks`, tus servidores y tus `inputs` |
| Cursor | Su carpeta de proyecto gestionada (`.cursor/`) con el mismo criterio | Lo del equipo |
| Kiro | `.kiro/steering/axiom.md`, los 14 agentes de `.kiro/agents`, las skills de `.kiro/skills`, `.kiro/hooks/axiom-skill-registry.json` (solo si no lo editaste; si lo editaste se conserva con aviso) y las entradas `engram` y `context7` de `.kiro/settings/mcp.json` | Tus agentes, steering, hooks y servidores MCP; el `AGENTS.md` del equipo |
| Skills compartidas | Las skills de Axiom de `.agents/skills` y `.claude/skills` (solo mientras ningún otro agente instalado en el proyecto use esa carpeta) | Tus skills |
| Estado del proyecto | `.axiom/state.json` y su cerrojo cuando ya no queda ningún agente instalado, y las líneas que Axiom añadió a `.git/info/exclude` para el proyecto (estado y contexto importado de work items), con sus cabeceras si ya nadie las usa; `.gates.lock`, común a todo el repositorio, solo si no queda ninguna línea de otro proyecto | El resto de `.axiom/` |

Reglas generales:

- Solo se retira lo que Axiom escribió. Una entrada MCP con el nombre `engram` o `context7` pero otra definición, una clave con otro valor o un fichero de instrucciones que editaste se conservan y se avisa.
- Los ficheros que Axiom escribe enteros (`axiom.md`, `AXIOM.md`, `axiom-instructions.md`, `axiom.instructions.md`) se borran solo si, tras quitar las secciones de Axiom, no queda nada tuyo. Si lo editaste, se conserva sin las secciones de Axiom y con un aviso.
- Las carpetas que quedan vacías se quitan; las que tienen contenido del equipo, nunca.
- Los JSON que se reescriben pierden los comentarios y se reindentan, igual que cuando `install` los fusiona.
- El `AGENTS.md` del equipo no se toca, salvo el bloque `axiom:skills-index` que mantiene el registro de skills. De `.atl/` solo salen los ficheros que genera ese registro (`skill-registry.md` y su caché); `.atl/skills` es tuyo.
- Repetir la desinstalación no falla ni cambia nada más.

#### Ámbito global

Revierte lo que Axiom escribió en tu carpeta de usuario con la misma regla de «solo lo de Axiom» (por ejemplo, de `~/.claude/settings.json` solo salen las reglas `deny` de Axiom: tu `deny` y tu `defaultMode` se quedan). Con `--all` retira además:

- **Entradas de PATH gestionadas**, con las funciones que ya usa `install`: el directorio del binario de Engram (solo donde Axiom lo registra en el PATH, es decir, `%LOCALAPPDATA%\engram\bin` en Windows; en Linux y macOS el binario está en carpetas compartidas como `/usr/local/bin` y no se toca) y la carpeta de lanzadores `<estado>/bin`. Las demás entradas del PATH se quedan como estaban y en su orden.
- **La copia de skills de compatibilidad** de `~/.agents/skills` (solo las skills de Axiom).
- Con **`--purge-state`**, la raíz de estado de Axiom (`~/.axiom` o `AXIOM_STATE_DIR`): estado, caché, lanzadores y copias de seguridad, incluida la de esta desinstalación. Nunca se purga por defecto y solo se admite con `--all` y el ámbito global. Si el registro del hub (`workspaces.json`) lista proyectos, el hub se conserva y se borra todo lo demás; para borrarlo también hay que añadir **`--purge-hub`**. Una raíz de estado que contiene `HOME` o el proyecto, o la raíz del disco, no se purga nunca.

`~/.gentle-ai`, el estado de versiones anteriores, no se borra aunque quede algo en él (comparte nombre con la herramienta original): el informe te avisa para que lo quites a mano.

#### Migrar de una instalación global a una por proyecto

Si tu equipo instaló Axiom en global y quiere pasar a instalar por proyecto:

1. `axiom doctor` lista en «Huella de máquina» lo que Axiom tiene a nivel de usuario y marca como `[resto global]` lo que sobra si solo vas a trabajar con workspaces.
2. `axiom uninstall --all --scope global` retira esa configuración global (también los restos de Codex que solo tienen la forma de Axiom: lo que hayas editado se conserva con aviso, y un `mcp.json` solo se borra si no tenía nada más que servidores de Axiom) y las entradas de PATH gestionadas (añade `--purge-state` si además quieres borrar `~/.axiom`).
3. En cada proyecto, `axiom setup` (o `axiom install`) con el ámbito workspace, que es el predeterminado.
4. Cuando quieras volver a dejar un proyecto como estaba, `axiom uninstall --all` desde él.

Una skill personal con el mismo nombre que una skill de proyecto prevalece sobre esta en Claude Code: si usabas una copia global de las skills de Axiom, retírala en el paso 2 antes de instalar en el proyecto.

### update / upgrade

Busca e instala nuevas versiones de Axiom. La copia de seguridad previa a la actualización incluye únicamente los agentes registrados en `state.InstalledAgents` (`~/.axiom/state.json`), no todos los directorios de configuración de agentes que existan en el equipo.

```bash
# Comprueba si hay una versión nueva
axiom update

# Actualiza a la última versión publicada y sustituye el binario actual
axiom upgrade

# Instala una versión concreta, también anterior a la instalada
axiom upgrade --to v3.10.0
```

`axiom upgrade` nunca baja de versión; `--to vX.Y.Z` sí, con la misma verificación de firma y checksum. Antes de sustituir el binario avisa de los proyectos registrados cuyo `axiom.min_version` queda por encima. Si Axiom no arranca, reinstala la versión anterior con el instalador (`AXIOM_VERSION` en `install.sh`, `-Version` en `install.ps1`): véase [Volver a la versión anterior](versionado.md#volver-a-la-versión-anterior).

`update`, `upgrade`, `version`, `doctor` y `help` funcionan aunque el proyecto exija una versión mínima de Axiom más nueva que la instalada (`axiom.min_version` en `axiom.yaml`). En ese caso, las órdenes que escriben fallan con «este proyecto exige Axiom ≥ X; tienes Y; ejecuta `axiom upgrade`». La lista completa de órdenes exentas está en el [manual de inicio](manual-de-inicio.md#versión-mínima-de-axiom-axiommin_version).

Después de una actualización o de sustituir manualmente el binario, ejecuta `axiom sync` para actualizar todos los recursos gestionados al contenido de la nueva versión.

Si GitHub limita las comprobaciones de actualización, define `GITHUB_TOKEN` o `GH_TOKEN` antes de ejecutar `axiom update` o `axiom upgrade`.

#### Actualizar desde el dashboard

Al abrirse, `axiom ui` comprueba si hay una versión publicada más nueva. Solo compara con releases, también cuando el binario instalado se compiló desde `main` (una pseudo-versión como `v3.9.1-0.<fecha>-<sha>`, que va por detrás de la release `v3.9.1`); los commits de `main` no generan aviso. Guarda el resultado unas 6 horas y ofrece un botón para volver a comprobar. Si la hay, muestra un aviso con la versión actual, la nueva y el botón **Actualizar**, que hace lo siguiente:

1. Actualiza Axiom. Muestra en el aviso cada fase (comprobación, actualización, reinicio, sincronización).
2. Relanza el dashboard con el binario nuevo, sin consola y en el mismo puerto (el fijo `47700`, o el que hayas pasado con `--port`), de modo que la URL y la aplicación instalada (PWA) siguen siendo las mismas. La página se recarga sola cuando responde la versión nueva. Lo que escriba el proceso relanzado queda en `ui.log` (`%LOCALAPPDATA%\axiom\ui.log` en Windows; el directorio de caché del usuario en otros sistemas).
3. El binario nuevo sincroniza el workspace abierto (`axiom sync --scope workspace`). El proceso viejo nunca sincroniza, porque lo haría con los recursos de la versión anterior. Si la carpeta abierta no tiene `axiom.yaml`, no se sincroniza.

Si falla alguna fase, o si el proceso nuevo muere nada más arrancar, el dashboard viejo sigue funcionando y el aviso muestra el comando para hacerlo a mano (`axiom ui --path "<carpeta>"`) y, en el segundo caso, la ruta de `ui.log`. En Windows descarga el `zip` publicado y sustituye el `axiom.exe` del `PATH` aunque esté en uso.

En **Ecosistema**, la tarjeta «Actualizar herramientas» actualiza Axiom y las demás herramientas a la última versión publicada y después sincroniza el workspace. Con el campo «Versión» (`vX.Y.Z`) lleva solo Axiom a esa release, también a una anterior, como `axiom upgrade --to`: antes de empezar pide confirmación y avisa de los proyectos registrados cuyo `axiom.min_version` es mayor (`GET /api/ecosystem/upgrade/min-version`); véase [Volver a la versión anterior](versionado.md#volver-a-la-versión-anterior). Corre en el mismo trabajo en segundo plano que el aviso, así que no depende de que la petición termine a tiempo: la tarjeta muestra el resultado por fases al acabar y, si Axiom se ha sustituido, el dashboard se relanza y la página se recarga sola. Si ya hay una actualización en curso, no se lanza otra.

La barra lateral tiene siempre un botón de reinicio forzado (`POST /api/system/restart`). Instala la versión publicada más reciente si la hay y relanza el dashboard, aunque ya esté al día. Solo se destaca, con el texto «Reiniciar con la última versión», cuando hay una versión nueva o un reinicio pendiente. El resto del tiempo se ve discreto, con el texto «Reiniciar», como salida de emergencia.

El acceso directo del menú Inicio y la tarea programada `Axiom` (`axiom ui --detach`) apuntan al ejecutable que instaló `install.ps1`. La actualización en Windows exige que ese sea el `axiom` del `PATH` donde se escribe la versión nueva, así que siguen funcionando tras actualizar.

La acción solo se acepta desde el propio dashboard (`127.0.0.1` o `localhost` en su puerto); una página web externa no puede lanzarla.

Para instalar o actualizar Axiom, sigue el [Inicio rápido](quickstart.md), que documenta la instalación. El método habitual son los dos comandos de una línea (`install.sh` en Linux/macOS, `install.ps1` en Windows); Axiom no se distribuye por Homebrew.

**Comportamiento del aviso de autoactualización:**

| Situation | Behavior |
|-----------|----------|
| Interactive terminal (TTY) | Always prompts `Apply now? [Y/n]`. Empty Enter accepts. |
| Non-TTY (CI, pipe, script) | Auto-declines — never hangs. |
| `AXIOM_YES=1` | Variable que acepta sin preguntar (para actualizaciones mediante scripts). Se hereda en los subprocesos; si es necesario, limítala a una invocación (por ejemplo, `AXIOM_YES=1 axiom upgrade …`). |
| `AXIOM_NO_SELF_UPDATE=1` | Variable que omite por completo la comprobación de actualización automática. |

`AXIOM_SELF_UPDATE_DONE` es un control interno del bucle de actualización y no debe definirse manualmente.

### model assignment

The dashboard (**Ecosistema → Modelos**) can assign different models to SDD phases, `sdd-onboard`, and Judgment Day agents (`jd-judge-a`, `jd-judge-b`, `jd-fix-agent`) when the selected agent supports those slots. This lets you keep review or apply phases on stronger models while routing cheaper phases to faster models.

For Claude Code, the Custom picker offers `default`, `low`, `medium`, `high`, `xhigh`, and `max` for Sonnet, Opus, and Fable. An explicit effort is passed to the in-process reviewer with `--effort` and written to generated agent frontmatter; `default` inherits the runtime default. Haiku offers only `default`.

### doctor

Diagnóstico de solo lectura del estado del ecosistema; no modifica la configuración:

```bash
axiom doctor
axiom doctor --json
axiom doctor --bundle diagnostico.zip
```

- `--json` imprime el informe en JSON: el mismo documento que el panel recibe de `GET /api/ecosystem/doctor` (`timestamp`, `project`, `healthy` y `checks`, cada una con `name`, `category`, `status` —`ok`, `warning` o `error`—, `details` y, si hay remedio, `recommendation`, `remedy_id` y `actions`). La huella de máquina solo sale en el texto.
- `--bundle <fichero.zip>` guarda además, solo legible por ti, un **paquete de diagnóstico** para pedir soporte: `doctor.json` (el informe), `environment.json` (versión de Axiom, sistema, arquitectura y fecha), el `axiom.yaml` del proyecto y las últimas 200 líneas de `ui.log`, si existen. Va anonimizado: tu carpeta de usuario aparece como `~`; los valores de las claves de `axiom.yaml` que nombran un secreto, un token, una contraseña, un PAT o una clave de API, y los tokens que aparezcan en `ui.log` (`Bearer …`, `token=…`, tokens de GitHub), se sustituyen por `[redactado]`. Un `axiom.yaml` que no se puede analizar no se incluye. Revisa el zip antes de compartirlo: la redacción reconoce los formatos habituales, no cualquier secreto. El panel ofrece el mismo paquete (véase más abajo).
- `axiom doctor` termina con **código 1 si alguna comprobación falla** (`healthy: false`), con o sin `--json`, después de imprimir el informe; los avisos no cambian el código. Hasta la v3.12.0 terminaba siempre con 0: un script que lo ejecute con `set -e` se detiene ahora ante un fallo.
- Solo acepta las opciones de esta sección y `--help`: una opción desconocida o un argumento suelto es un error y no se ejecuta el diagnóstico.

Checks performed:

| Check | What it verifies |
|-------|-----------------|
| Tool binaries | Required tools (`axiom` and Engram, plus the binaries of the selected agents) present on `PATH`; shadow detection (wrong binary resolves first) |
| Validez de `state.json` | Analiza el estado del proyecto actual (`.axiom/state.json`) si existe y, si no, `~/.axiom/state.json`, e informa de errores de esquema o corrupción |
| Engram MCP reachability | Confirms the Engram MCP server responds |
| Huella de máquina | Apartado informativo que lista lo que Axiom tiene a nivel de usuario: los binarios de `axiom` y Engram y el registro del hub (declarados) y, si existen, `~/.agents/skills`, los plugins de OpenCode en HOME, los restos de Codex (`context7`, `features.multi_agent` y `agents.max_*` de `config.toml`), cada uno con su agente, CodeGraph global, las entradas de PATH gestionadas y `~/.gentle-ai`. Marca como `resto global` lo que solo deja una instalación global. Con raíz de proyecto añade el tipo `duplicado` (véase [Contexto duplicado entre usuario y workspace](#contexto-duplicado-entre-usuario-y-workspace)). No cuenta como aviso ni como fallo |
| Disk space | Warns when available space is critically low |
| Assets del proyecto (`project:assets`) | Solo si existe `.axiom/state.json` en el proyecto. Compara el digest de los assets gestionados del binario con el que registró la última instalación o sincronización del proyecto. Si difieren, avisa y propone `axiom sync --scope workspace` |
| Adaptadores del proyecto (`project:adapters`) | Solo si existe `.axiom/state.json`. Comprueba que los agentes registrados en el proyecto siguen presentes en el workspace |
| Workspace y topología (`project:workspace`, `project:topology`) | Solo si existe `axiom.yaml`. Valida la configuración e informa de la topología (`monorepo-embedded` o `multirepo`, con su ruta global) |
| Repos de rol (`project:role_repos`) | Cada repositorio de rol declarado existe (si falta, es un fallo) y es un repositorio git (si no lo es, es un aviso). No se comprueba la rama |
| Repo de specs (`project:specs_repo`) | El repositorio de specs declarado existe y es un repositorio git |
| Aprobación de MCP (`project:mcp_approval`) | Solo con Claude Code instalado en el proyecto. Lista los servidores de `.mcp.json` que Claude Code aún no arranca porque nadie los aprobó (`enabledMcpjsonServers` o `enableAllProjectMcpServers`) o porque están en `disabledMcpjsonServers`. Es un aviso: la aprobación la das tú en Claude Code (`/mcp`). No comprueba la [confianza de la carpeta en Copilot CLI](agents.md#github-copilot-cli) |
| Identidad git (`project:git_identity`) | Solo si existe `axiom.yaml`. Lee `user.name` y `user.email` (configuración efectiva: local, global o de sistema) en cada repositorio git del proyecto: la carpeta maestra si lo es, el de specs y los de rol. Avisa de los que no la tienen completa, porque las compuertas y el kickoff registrarían el actor `cli`. `setup` da el mismo aviso al terminar |
| Legado sin adoptar (`project:legacy_sources`) | Solo si `axiom.yaml` declara `sdd.legacy_sources`. Avisa, con el remedio de corregirla o retirarla, de una entrada que no existe, sale del workspace o no se puede recorrer. Una carpeta de más de 2000 ficheros candidatos y los binarios del legado (no se leen) son informativos: aparecen en el detalle y la comprobación pasa, así que un legado bien declarado no deja `doctor` degradado durante la migración. `project:workspace` ya no los suma |
| Espacio de VS Code (`project:code_workspace`) | Solo con VS Code Copilot instalado y `axiom.yaml`. Avisa de cada `.code-workspace` de la carpeta maestra o de su carpeta padre que no incluye la maestra entre sus raíces: Copilot no cargaría `.github/instructions`, `.github/agents` ni `.mcp.json` de Axiom |
| Skills del proyecto (`project:skills`) | Solo con raíz de proyecto. Pasa `skillcheck` (perfil portable) por las skills de proyecto y de usuario que escanea el registro e informa de frontmatter roto, referencias rotas, colisiones de nombre entre carpetas (aviso si el contenido difiere, informativo si es copia idéntica), nombres reservados que el registro descarta y registro desactualizado. Es un aviso si hay errores o avisos y nunca un fallo; el alcance por carpeta es informativo. Detalle con `axiom skill check` |
| Lista de skills y stack (`project:skill_stack`) | Solo con estado de proyecto que guarda una lista `--skills` explícita y algún `roles.*.tech` en `axiom.yaml`. La lista explícita no se filtra por stack (el conjunto por defecto sí): avisa de las skills de stack de esa lista que ninguna tecnología declarada pide, por ejemplo `go-testing` sin `go` ni `golang`. Es un aviso informativo: no cambia la instalación. Si no hacen falta, repite `axiom setup --scope workspace --skills <lista>` sin ellas |

Each check reports **pass**, **warn**, or **fail** with an optional remedy hint. Run `doctor` first when troubleshooting an unexpected install or sync result.

Las comprobaciones de proyecto se hacen sobre la raíz del proyecto: en la CLI, la que contiene la carpeta actual; en el dashboard, el proyecto abierto. Ninguna usa la red.

En el dashboard (`axiom ui`), el doctor se ejecuta al abrirlo y cada vez que cambias de proyecto. El informe del proyecto anterior desaparece en cuanto cambias. La pestaña **Ecosistema → Diagnóstico** muestra dos secciones, **Global** y **Proyecto**, y el estado general es correcto solo si ninguna comprobación falla. La franja de salud, sobre las pestañas, resume ese estado en todas ellas, y la pestaña Diagnóstico lleva la cuenta de avisos y errores. Su botón **Descargar paquete de diagnóstico** descarga el mismo paquete que `axiom doctor --bundle`, con el diagnóstico que muestra la pestaña y el proyecto abierto; el panel lo genera en memoria, sin escribir nada en disco (`GET /api/ecosystem/doctor/bundle`, con la sesión del panel).

### Contexto duplicado entre usuario y workspace

En Claude Code, la configuración de usuario y la del proyecto se suman: una instalación de workspace no sustituye a la global, y el agente carga las dos. Con raíz de proyecto, la huella de `axiom doctor` marca como `duplicado`, para cada agente, el contexto de Axiom presente a la vez a nivel de usuario y en el workspace: los bloques gestionados del fichero de instrucciones, las skills, los subagentes, los comandos y el output style.

- Lista las dos rutas y avisa de divergencia cuando las copias no coinciden.
- Es informativo: no cambia el estado del doctor. Sin duplicados, no añade nada.
- Un fichero sin marcas de Axiom nunca se informa.

Conserva una de las dos copias (normalmente la del proyecto) y retira la otra.

### init

Crea el `axiom.yaml` de un proyecto, sus carpetas canónicas (`openspec/` y `.axiom/inbox/skills/`) y lo registra en el hub:

```bash
# El directorio actual, monorepo-embedded
axiom init

# Otra carpeta, con nombre
axiom init --path ../mi-proyecto --name "Mi proyecto"

# Multirepo, con la carpeta maestra indicada
axiom init --topology multirepo --path ../maestra
```

Antes de escribir nada, `axiom init` valida la configuración que va a generar con las mismas reglas que `axiom workspace validate` y rechaza, con la lista completa de errores y sin tocar el disco, estos casos:

- claves de rol repetidas (también si solo se distinguen por las mayúsculas) o roles sin clave ni nombre;
- repositorios de rol con ruta absoluta o que salen de la carpeta del proyecto (`..`); los repositorios de rol deben ser relativos, pero no tienen que existir todavía;
- un `gate_policy` fuera de `blocking`, `deferred` y `optional`.

Las claves de rol se escriben entre comillas cuando hace falta (con `:`, espacios o palabras como `yes`). Un rol no bloqueante se escribe con `gate_policy: "deferred"` (antes se escribía `advisory`, que el detector de roles no admite; los `axiom.yaml` que ya lo tengan no se migran solos). El dashboard muestra el `gate_policy` real de cada rol.

Si ya existe un `axiom.yaml` y no se pasa `--force`, se conserva y no se valida nada generado.

### version

```bash
axiom version
axiom --version
axiom -v
```

#### Qué `axiom` usa un cliente de escritorio

Los clientes de escritorio (Claude Code de escritorio, la ventana de agentes de Copilot en VS Code) no heredan el `PATH` de tu consola: usan el `axiom` instalado, por ejemplo `%LOCALAPPDATA%\Programs\Axiom\bin\axiom.exe`, y no el que hayas antepuesto al `PATH` de una consola para probar una versión.

- Para ver cuál usa el cliente, pídele al agente que ejecute `(Get-Command axiom).Source` y `axiom --version`.
- Para probar una versión concreta, lanza el cliente desde esa misma consola (`code .` o `claude`) o instala ese binario. Si el cliente ya estaba abierto, ciérralo antes.
- Un `PATH` modificado solo en la consola vale para esa consola y sus procesos hijos. No hace falta tocar el `PATH` persistente para probar.

#### Compilar Axiom sin autoskills

Una organización que no admita skills de fuentes no revisadas puede compilar Axiom con autoskills apagado. Es una decisión de compilación: ninguna opción, variable de entorno ni fichero del usuario lo vuelve a encender. La versión pública lo lleva encendido.

```bash
go build -trimpath -ldflags "-s -w -X github.com/IGutierrezZ/axiom/v4/internal/autoskill.RegistryMode=disabled" -o axiom ./cmd/axiom
```

En una pipeline, añade a sus `ldflags` este valor exacto:

```text
-X github.com/IGutierrezZ/axiom/v4/internal/autoskill.RegistryMode=disabled
```

Solo el valor `enabled`, que es el de por defecto, usa el registro; cualquier otro lo apaga. En cambio, si la ruta de la variable está mal escrita, el enlazador no avisa y autoskills queda encendido. Por eso la pipeline debe comprobar el binario: `axiom skill scan --offline` tiene que terminar con código 1 y el mensaje «autoskills está desactivado en esta versión de Axiom».

Con autoskills apagado:

| Qué | Comportamiento |
| :--- | :--- |
| `axiom skill scan`, también con `--offline` | Falla con código 1 y explica el motivo. No consulta el registro ni su caché |
| `POST /api/skills/scan` | Responde 403 con `code: autoskills_disabled` |
| Pantalla **Skills** del panel | No muestra «Analizar stack» y un aviso explica por qué (`GET /api/skills/status`) |
| Propuestas que ya estaban en el buzón | Se conservan. `axiom skill approve` instala la copia local, sin descargar nada, y `axiom skill reject` la descarta |
| Skills instaladas, `skill list`, `skill index` y `skill check` | Funcionan igual |

El interruptor vale para ese binario. Si se sustituye por la release pública, por ejemplo con `axiom upgrade`, autoskills vuelve a estar encendido: una distribución corporativa tiene que servir también sus actualizaciones, como explica el apartado siguiente.

#### Compilar Axiom con las actualizaciones en GitLab

La versión pública toma sus versiones de GitHub. Una organización puede compilar un Axiom que las tome de un proyecto suyo de GitLab. Es una decisión de compilación: ninguna opción, variable de entorno ni fichero del usuario la cambia. En la pipeline, añade a sus `ldflags` este valor, con el host y la ruta de tu proyecto:

```text
-X github.com/IGutierrezZ/axiom/v4/internal/releaseorigin.GitLabProject=gitlab.example.com/grupo/axiom
```

Un valor mal formado (con `https://`, puerto o sin grupo) desactiva las actualizaciones; nunca vuelve a GitHub. En cambio, si la ruta de la variable está mal escrita, el enlazador no avisa y el binario queda con GitHub. Por eso la pipeline debe comprobarlo: la última línea de `axiom help` tiene que mostrar la dirección del proyecto de GitLab.

**Acceso de cada usuario.** Si el proyecto es privado o interno, Axiom necesita un token con permiso `read_api`:

1. La variable `GITLAB_TOKEN`, si está definida.
2. Si no, el token que guarda `glab` para ese host (`glab auth login --hostname gitlab.example.com`).

El token solo se envía por HTTPS y a ese host. Axiom no lo guarda. El panel lee `GITLAB_TOKEN` al arrancar: si la defines después, reinícialo.

**Qué tiene que publicar la pipeline** en cada release `vX.Y.Z` (hay un borrador en [Pipeline en GitLab](pipeline-gitlab.md)):

| Requisito | Detalle |
| :--- | :--- |
| Ficheros | Los mismos que en GitHub: los archivos por plataforma, `checksums.txt` y `checksums.txt.minisig` |
| Enlace de cada fichero | Con `direct_asset_path` igual a `/<nombre del fichero>`. GoReleaser lo hace así |
| Firma minisign de `checksums.txt` | Con el comentario de confianza `repo=gitlab.example.com/grupo/axiom;tag=vX.Y.Z`. Una release firmada para otro origen se rechaza |
| Clave pública | En `releaseMinisignPublicKeys`, como en la [release pública](release-signing.md) |
| Releases del proyecto | Solo versiones estables: si la última por fecha no es `vX.Y.Z`, la comprobación falla |

**Qué cambia en ese binario:** `axiom update`, `axiom upgrade`, `axiom upgrade --to`, el aviso del panel, los vídeos del manual y los enlaces usan el proyecto de GitLab, y el panel propone `axiom upgrade` como orden manual en lugar de `go install`.

**Qué no cambia:** Engram y CodeGraph se siguen descargando de su origen. Los instaladores `install.sh` e `install.ps1` descargan siempre de GitHub: no sirven para esta distribución.

### ui

Inicia el panel web local en `http://127.0.0.1:47700` (puerto fijo). Si el directorio actual no tiene `axiom.yaml`, usa el workspace activo del hub.

```bash
axiom ui                 # abre el panel en el navegador por defecto
axiom ui --detach        # servidor en segundo plano, sin consola, y abre el navegador
axiom ui --port 47800    # otro puerto (la PWA instalada queda ligada al puerto original)
axiom ui --no-browser    # solo el servidor, sin abrir ventana
axiom ui --print-url     # imprime el enlace de sesión (un solo uso, 60 s) en lugar de abrir el navegador; también con el panel ya activo
axiom ui --rotate-secret # regenera el secreto del panel (invalida todas las sesiones) y arranca con una sesión nueva
```

Es idempotente: si ya hay un Axiom propio escuchando en el puerto, solo abre la ventana con una sesión nueva; si ese panel sirve otro espacio de trabajo (`GET /api/health` publica su ruta en `workspace`), avisa antes, nombrando ambos, y sugiere cambiar de proyecto en el panel o abrir uno propio con `--port`, también con `--print-url`. Si lo ocupa otra aplicación, falla con un error que sugiere `--port`. Si lo atiende un dashboard de Axiom que no acepta tu sesión (de otro usuario de la máquina o de una versión anterior), tampoco lo abre y sugiere `--port`.

#### Sesión del panel

El panel escucha en el bucle local, que comparten todos los procesos y todos los usuarios de la máquina (un VDI o un Terminal Server, por ejemplo). Por eso toda la API exige una sesión; solo `GET /api/health` (comprobación de vida) y los recursos estáticos son públicos.

- **Secreto por usuario.** La primera vez, Axiom genera 32 bytes aleatorios y los guarda en `panel-secret`, dentro de tu directorio de estado (`~/.axiom`, o `AXIOM_STATE_DIR`), con permisos `0600`. Dura entre reinicios y actualizaciones. Nunca se escribe en registros, ni en una URL, ni lo devuelve ningún endpoint.
- **Identidad sin enviar el secreto.** La CLI nunca manda el secreto, ni cabecera `Authorization`, a lo que escuche en el puerto. Para saber si el panel es el tuyo le plantea un reto (`GET /api/session/challenge?nonce=<aleatorio>`): solo quien conoce el secreto firma el reto, ligado al puerto, y la CLI comprueba la firma en local. Si no coincide, el panel es ajeno y no se abre. El servidor sigue aceptando `Authorization: Bearer <secreto>` para automatización y pruebas, pero ningún cliente de Axiom lo envía.
- **Enlace de un solo uso.** `axiom ui` acuña el código en local (firmado con el secreto y ligado al puerto, sin ninguna petición HTTP) y lo deja en una página puente, `ui-open.html`, en tu directorio de estado (modo `0600`, escritura atómica, misma comprobación de propietario y permisos que el secreto). El navegador se abre con la ruta de esa página, no con la URL: la ruta puede verse en los argumentos del proceso, el código no. La página redirige a `http://127.0.0.1:47700/auth?code=<código>`, que el navegador canjea por una cookie antes de volver a `/`. El código vale 60 segundos y una sola vez; el servidor en primer plano borra la página pasado ese plazo y los comandos que salen enseguida la dejan, porque caduca sola. Un enlace caducado, reutilizado o de otro puerto muestra una página que pide abrir el panel de nuevo con `axiom ui`. Con `--no-browser` no se emite ningún enlace: ejecuta `axiom ui` para entrar. Con `--print-url`, la CLI acuña el código igual, pero imprime la URL de canje en la terminal en lugar de abrir el navegador predeterminado, sin página puente: sirve para entrar desde otro navegador, el integrado de un agente o uno remoto, también con el panel ya en marcha. Trata ese enlace como una credencial de un minuto. Solo la CLI crea o regenera el secreto (con aviso si estaba corrupto); el servidor solo lo lee y, si no puede, responde 503 y rechaza toda credencial.
- **Cookie de sesión.** `axiom_session` va firmada con el secreto (HMAC-SHA256), es `HttpOnly` y `SameSite=Strict`, y vale 30 días. Sobrevive a reinicios y actualizaciones del servidor; la PWA instalada comparte la cookie del perfil del navegador y mantiene `/` como página de inicio. Si caduca, el panel avisa de que hay que abrirlo con `axiom ui`.
- **Rotación.** `axiom ui --rotate-secret` regenera el secreto de forma atómica, invalida todas las cookies y todos los códigos pendientes y continúa como un `axiom ui` normal, con un enlace nuevo.
- **Límites.** Un programa que ya se ejecute con tu usuario puede leer `panel-secret` y usar el panel: la sesión protege frente a otros usuarios, no frente a software malicioso con tu cuenta. **La cookie se envía a cualquier puerto de `127.0.0.1`:** si visitas un servidor de otro usuario en otro puerto (por ejemplo, la PWA abriendo `47700` mientras tu panel corre en otro), lo recibe y puede usarla contra tu panel hasta 30 días o hasta que ejecutes `axiom ui --rotate-secret`; si lo sospechas, rota el secreto. En Unix, Axiom rechaza un secreto o un directorio de otro usuario o con permisos abiertos. **En Windows no se comprueban la ACL ni el propietario:** se confía en la ACL heredada de tu perfil, así que con `AXIOM_STATE_DIR` en una ruta compartida el secreto queda expuesto; usa siempre una carpeta de tu perfil.

#### Alta de proyecto desde el dashboard

El botón de añadir proyecto abre un modal que da de alta un proyecto con su configuración completa. Pide:

- **Ruta y nombre** del proyecto.
- **Topología**, `monorepo-embedded` o `multirepo`. Con multirepo aparece el **repositorio de especificaciones**, una ruta relativa a la carpeta del proyecto (obligatoria, distinta de la propia carpeta y dentro de ella). Si no existe, el alta lo crea (sin `git init`), escribe en él `axiom.yaml` y `openspec/` y deja en la carpeta del proyecto el puntero `.axiom-workspace` (`config: <repo>/axiom.yaml`). Después comprueba el resultado con el mismo localizador que usan los demás comandos.
- **Roles**, opcionales: identificador, nombre, repositorios (rutas relativas separadas por comas), tecnologías y si es no bloqueante, que se escribe como `deferred`. Sin roles se crea uno `fullstack`.
- **Adaptadores**, opcionales, que se instalan en el proyecto en modo workspace. Los que solo tienen configuración global (Antigravity y Trae) y los que no se detectan en este equipo aparecen deshabilitados con el motivo. No elegir ninguno es válido: el proyecto queda sin adaptadores y se pueden instalar después con `axiom install --scope workspace`.
- **Preferencias personales**: modo de trabajo y raíz de worktrees. Se guardan en tu hub, no en `axiom.yaml`.

Todo se valida antes de escribir nada. Los errores de formulario (ruta vacía, claves repetidas, repositorios absolutos o fuera del proyecto, repositorio de specs inválido) se avisan en el propio modal, y el servidor repite la validación y responde con `400` y la lista completa de violaciones, que el modal muestra una por línea; no se crea ni registra nada. Un adaptador que no existe, no admite workspace o no se detecta en el equipo también se rechaza antes de escribir.

Los adaptadores se instalan después de escribir el proyecto, en su carpeta y con el mismo código que `axiom install --scope workspace`, sin depender del directorio desde el que se lanzó el dashboard. Si la instalación falla, el proyecto queda creado y registrado, y el modal se cierra con un aviso que explica el fallo; no se deshace nada.

`POST /api/projects/init` solo acepta peticiones del propio dashboard (`127.0.0.1` o `localhost` en su puerto): con un `Origin` o `Host` ajenos responde `403` sin hacer nada.

#### Unirse a un proyecto que ya está configurado

La lista de proyectos es personal (`~/.axiom/workspaces.json`): clonar un repositorio que ya tiene `axiom.yaml` no lo añade. Al elegir su carpeta en el modal de alta, el panel consulta `GET /api/projects/inspect` y, si encuentra una configuración efectiva (un `axiom.yaml` propio o el puntero `.axiom-workspace` de un multirepo), pasa a modo **unirse**:

- Muestra lo que comparte el repositorio (topología, repositorio de especificaciones, roles e integraciones) sin dejar editarlo.
- Pide solo lo tuyo: el nombre local, el modo y la raíz de worktrees, el autofetch y los adaptadores que se instalan en tu máquina.
- Registra la carpeta con `POST /api/projects/add`, la deja activa y no escribe `axiom.yaml`. Si el proyecto declara integraciones, te recuerda que configures tus credenciales en la pantalla Integraciones.

El registro siempre toma la topología del `axiom.yaml` de la carpeta y, sin nombre, su `workspace.name`, también con `axiom project add` y al arrancar el panel desde la carpeta, que la añade sola si está configurada. `POST /api/projects/add` también solo acepta peticiones del propio dashboard.

#### Pantalla Ecosistema

Ecosistema tiene una franja fija con la salud de Axiom y cinco pestañas, cada una con su ruta, así que atrás y adelante cambian de pestaña:

| Pestaña | Ruta | Qué contiene |
|---------|------|--------------|
| Estado | `#/ecosistema` | Sincronizar, Actualizar herramientas, su «Última operación» y la topología |
| Agentes | `#/ecosistema/agentes` | Los agentes del proyecto |
| Modelos | `#/ecosistema/modelos` | El modelo por fase de cada adaptador |
| Respaldos | `#/ecosistema/respaldos` | Los respaldos, «Crear respaldo» y su resultado |
| Diagnóstico | `#/ecosistema/diagnostico` | Axiom Doctor |

El resultado de cada acción aparece donde se lanzó: sincronizar y actualizar, en «Última operación» de Estado; las acciones sobre respaldos, en la tarjeta Respaldos; un fallo al instalar un agente, en una fila bajo ese agente, con la causa a la vista y el resto en «Ver detalle».

#### Respaldos desde el dashboard

Se conservan los 5 respaldos sin fijar más recientes: cuando `install`, `sync` o `upgrade` crean uno nuevo, se borran los más antiguos. Un respaldo fijado no cuenta y no se borra nunca de forma automática.

- **Crear respaldo** guarda la configuración de Axiom (`~/.axiom`, la de OpenCode y el `axiom.yaml` del proyecto) en un respaldo con origen `manual`, ya fijado.
- **Fijar** saca cualquier respaldo de la rotación y **Soltar** lo devuelve a ella. Soltar es la forma de deshacerte de un respaldo manual: lo borrará la siguiente rotación cuando haya 5 respaldos sin fijar más recientes.
- **Restaurar** pide confirmación antes de sustituir los archivos.

`POST /api/ecosystem/backups/pin` con `{"name": "<id>", "pinned": true|false}` fija o suelta un respaldo y solo reescribe su manifiesto. Responde así:

- `400` si faltan `name` o `pinned`;
- `404` si no existe ningún respaldo con ese identificador;
- `403` sin hacer nada a una petición con un `Origin` o `Host` ajenos.

`GET /api/ecosystem/backups` incluye el origen de cada respaldo (`source`).

#### Agentes del proyecto desde el dashboard

En **Ecosistema → Agentes** aparecen los agentes que se pueden instalar en el proyecto, con dos marcas:

- **Detectado**: el agente está instalado en este equipo o existe su carpeta de configuración de usuario. Uno no detectado no se puede instalar en el proyecto: la fila pide instalar antes el agente.
- **En el proyecto**: figura en `installed_agents` del `.axiom/state.json` del proyecto abierto. La lista del estado global no cuenta.

No se listan los agentes que Axiom no admite (Qwen Code) ni los que solo tienen configuración global (Trae, Antigravity y Copilot CLI), salvo que ya figuren instalados en el proyecto. `GET /api/agents` sigue devolviendo el catálogo completo, con `supported`, `workspace` y el motivo (`reason`).

**Detectar de nuevo**, en la cabecera del bloque, vuelve a buscar los agentes en el equipo (por ejemplo, tras instalar uno) sin recargar el resto de la pantalla. Si falla la instalación de un agente, la causa queda en una fila bajo él hasta que se instale bien o recargues la página.

Mientras el proyecto no registra su lista (solo la escribe `axiom install`), `axiom sync` trabaja con los agentes que detecta en la carpeta de usuario sin guardarlos, y `axiom doctor` avisa en `state:json`. La pantalla lo dice.

El botón **Instalar** aparece en los agentes detectados que aún no están en el proyecto. Antes de instalar, la pantalla pide confirmación: la instalación escribe en el repositorio y, según el agente, en la carpeta de usuario.

La instalación equivale a `axiom install --scope workspace --agent <id>` en la carpeta del proyecto, con el conjunto de componentes por defecto. Añade el agente a `installed_agents` sin quitar los ya registrados. Desinstalar y la instalación global no se hacen desde la UI.

`GET /api/agents` devuelve la lista con las tres marcas (`supported`, `detected` e `installed`), `workspace`, `reason`, `project` y `recorded`. `POST /api/agents/install` con `{"agent": "<id>"}` instala un agente, y las instalaciones se ejecutan de una en una. Responde así:

- `400` si el agente falta, no existe, no está disponible o no admite el modo workspace;
- `409` si la carpeta activa no es un proyecto de Axiom;
- `500` con `success: false` si la instalación falla;
- `403` sin hacer nada a una petición con un `Origin` o `Host` ajenos.

#### Modelo por fase desde el dashboard

En **Ecosistema → Modelos** hay una tabla editable por cada adaptador instalado en el proyecto abierto, con una fila por fase SDD (y por agente de Judgment Day) y dos columnas: modelo y esfuerzo. Las filas se agrupan por etapa, en el orden de siempre dentro de cada grupo:

- **Planificación**: de `sdd-init` a `sdd-tasks`.
- **Implementación**: `sdd-apply`, `sdd-verify` y `sdd-archive`.
- **Revisión**: los agentes de Judgment Day.
- **Delegación ODD** (solo Claude Code): `odd-explorer`, `odd-worker` y `odd-verify`, las clases de trabajador de la delegación orgánica (explorador o mapeador de solo lectura, writer acotado y verificador independiente). No son agentes instalados: el orquestador pasa su modelo y su esfuerzo a la herramienta Agent desde la tabla «Model Assignments» del `CLAUDE.md`. Una clase sin asignación propia toma los valores de `default`.
- **Otros**: `sdd-onboard` y `default`.

Admiten asignación por fase:

- **OpenCode**: proveedor y modelo, elegidos del catálogo de OpenCode (texto libre si el catálogo no está disponible).
- **Claude Code**: alias de modelo y esfuerzo, restringido a los valores válidos de ese modelo.
- **Copilot** (VS Code Copilot y Copilot CLI): nombre del modelo en texto libre con el formato `<Nombre> (copilot)` y esfuerzo opcional. Véase [Agentes por fase de Copilot](agents.md#agentes-por-fase-de-copilot).

El botón **Guardar** de cada adaptador envía solo las fases cambiadas. Si hay violaciones, se listan en línea y no se guarda nada. Si todo es válido, Axiom guarda las asignaciones en el `.axiom/state.json` del proyecto abierto (`model_assignments` para OpenCode, `claude_phase_assignments` para Claude Code y `copilot_phase_assignments` para Copilot) y regenera los ficheros del adaptador sin cambiar de directorio. Si la regeneración falla, el estado vuelve a su valor anterior.

Para quitar una fase, vacía su modelo y guarda: la fase vuelve a heredar el modelo de la conversación (Claude Code y Copilot) o al valor por defecto.

Salvedades:

- **OpenCode**: el modelo por fase solo tiene efecto en el modo SDD multi. Quitar una fase solo la olvida en el estado: el modelo ya escrito en `opencode.json` se conserva, porque la sincronización respeta lo que existe. La pantalla avisa de ambas cosas.
- **Copilot** (VS Code Copilot y Copilot CLI): los agentes por fase viven solo en `.github/agents` del proyecto, que leen los dos. El guardado persiste la asignación en el estado del proyecto y regenera esa carpeta tanto si el proyecto tiene VS Code Copilot como si solo tiene Copilot CLI. No se escribe nada en `~/.copilot/agents`: Copilot CLI da prioridad al agente personal frente al del proyecto cuando coinciden los identificadores, y taparía el modelo elegido. Si una versión anterior dejó agentes de Axiom ahí, un `axiom sync`, `axiom install` o `axiom upgrade` global los retira y conserva los tuyos.
- El adaptador debe estar instalado en el proyecto; si no, el guardado se rechaza con `400`.

`GET /api/ecosystem/models` devuelve las asignaciones y las opciones de cada adaptador instalado, y `POST /api/ecosystem/models` guarda un parche por adaptador. Solo el `POST` modifica algo, y, como los demás de este panel, solo acepta peticiones locales (`127.0.0.1` o `localhost` en su puerto): con un `Origin` o `Host` ajenos responde `403` sin hacer nada. Sin proyecto abierto responde `409`.

#### Ajustes del proyecto desde el dashboard

La pantalla **Ajustes** (`#/ajustes`, también desde el selector de proyecto) edita las claves de `axiom.yaml` que el catálogo declara editables. Se genera del catálogo que devuelve el servidor: tipo, valores permitidos, efecto de editar la clave y valor por defecto. Escribe el `axiom.yaml` efectivo del proyecto (en `multirepo`, el del repositorio de specs al que apunta el puntero, nunca uno nuevo en el código) y **solo afecta a cambios nuevos**: lo que ya está en curso no se reescribe. El cambio queda sin confirmar en el árbol de trabajo; confirmarlo con git es decisión tuya.

**Claves editables**

- Siempre: `workspace.name`, `git.integration_branch`, `git.branch_prefix`, `git.main_branch`, `git.promotion`, `git.branch_template`, `workflow.lane`, `delivery.split_hint_lines`, `sdd.iso`, `sdd.id_pattern`, `sdd.legacy_sources`, `sdd.spec_documents` y `sdd.explainer_html`.
- `sdd.legacy_sources` se lee entero: todo fichero de texto de hasta 32 MiB aporta sus identificadores (sin el tope de 2000 ficheros ni el filtro de nombre de `adopt scan`, y sin las rutas de `technical_context`); sus rutas no admiten ancla `#`. `workspace validate` avisa, sin fallar, de una entrada con más de 2000 ficheros candidatos, de los binarios del legado (no se leen) y de una ruta ausente; `doctor` lo informa en `project:legacy_sources`, donde solo la ruta ausente es un aviso. `axiom archive adopt scan --source documento#ancla` acota el inventario a una sección y `axiom archive adopt status` informa el avance por documento.
- Solo en `multirepo`: `repositories[<ruta>].integration_branch`, `.branch_prefix`, `.promotion` y `.branch_template`, `roles[<id>].branch_template`, `acceptance_tests.enabled`, `acceptance_tests.environments` y `roles[<id>].gate_policy` (`blocking`, `deferred` u `optional`).
- Los vocabularios cerrados (`promotion`, `lane`, `explainer_html`, `gate_policy`) salen de las constantes del esquema: una opción nueva aparece sin tocar la pantalla. En un proyecto ISO (`sdd.iso: true`), `workflow.lane` no ofrece `odd`.
- `sdd.iso` hace que todo el trabajo pase por SDD y que `verify` sea obligatorio antes de archivar. `sdd.id_pattern` se edita como lista, una plantilla por línea: se reconocen todas y la primera es la canónica, la que siguen los requisitos nuevos (los existentes no se renombran). Con una sola plantilla se guarda como texto.
- `sdd.legacy_sources` tiene un botón que abre el explorador de carpetas: la carpeta elegida se añade como una línea nueva, relativa a la raíz del workspace si está dentro de ella. La raíz de worktrees de las preferencias personales y la del alta también tienen explorador.

**Claves de solo lectura**, con el enlace «Abrir en el editor» (VS Code, en la línea de la clave si está declarada) y el botón «Copiar ruta»: `workspace.topology`, `workspace.specs_repository`, `workspace.root`, `workspace.skill_roots`, `axiom.min_version`, `engram.capture_prompts`, `technical_context` y las claves de `governance`. `artifact_store` y los controles de RDD no se ofrecen. El bloque `integrations` no aparece en esta pantalla: se edita en [Integraciones](#integraciones-desde-el-dashboard), donde las claves `integrations[<plugin>].<clave>` se derivan del manifiesto de cada plugin (los secretos nunca son claves editables).

**Cómo se guarda.** La pantalla envía un lote con solo lo que cambió y la revisión (SHA-256) que leyó. Un valor vacío retira la clave (el motor vuelve a su valor por defecto) y un bloque que queda vacío se borra. El escritor conserva comentarios, orden de claves, líneas en blanco, finales de línea CRLF y BOM, valida el documento resultante entero (`ParseConfig`, `Validate`, `ValidateDeclarationPaths` y `ValidateRepositoryPolicies`) y reemplaza el fichero de forma atómica. De las comprobaciones contra el disco solo bloquean los errores que introduce el cambio: los que el proyecto ya tenía vuelven como avisos. Un `axiom.yaml` con anclas, alias, claves `<<`, más de un documento o claves repetidas no se edita desde la pantalla: se informa el motivo y se edita a mano.

**Endpoints**

- `GET /api/settings`: el catálogo con los valores tal como están escritos, la `revision`, la `configPath`, `writable` y los `documentErrors`. `404` con `config_missing` si el proyecto no tiene `axiom.yaml`.
- `PUT /api/settings` con `{"revision": "…", "changes": {"<clave>": <valor>|null}}`: `200` con `{settings, changed, warnings}`; `400` (`invalid_request`), `403`, `404` (`config_missing`), `409` (`revision_mismatch`, por una edición externa), `422` (`unsupported_document`, `unknown_key`, `key_not_editable`, `key_not_applicable`, `invalid_value` y `validation_failed` con sus `violations`) y `500` (`write_failed`). `POST`, `PATCH` y `DELETE` responden `405`.
- `GET /api/settings/personal` y `PUT /api/settings/personal` con `{"autofetch": true|false}`: la preferencia personal de autofetch del proyecto abierto, guardada en tu hub (`workspaces.json`) y no en `axiom.yaml`. Un cuerpo inválido, sin la clave o no booleano responde `400`; un proyecto sin registrar, `404`.
- Los modos y la raíz de worktree se editan en el mismo bloque «Preferencias personales», con `GET|PUT /api/projects/active/worktree-prefs`.

Todo `/api/*` y toda escritura solo aceptan peticiones del propio dashboard (`127.0.0.1`, `localhost` o `::1` en su puerto): con un `Origin` o `Host` ajenos responde `403` (`forbidden_origin`) sin leer el cuerpo ni escribir. Eso incluye a clientes de otra máquina y a proxies inversos. La API no emite cabeceras CORS y `OPTIONS` responde `405`. Queda una ventana de milisegundos entre la última comprobación de revisión y el reemplazo atómico en la que una edición externa podría perderse; no hay `rename` condicional en ningún sistema operativo.

#### Integraciones desde el dashboard

La pantalla **Integraciones** (`#/integraciones`) se genera del manifiesto de cada plugin del catálogo (hoy `azure-devops`) y sustituye a editar `axiom.yaml` y ejecutar `axiom integrations` a mano:

- **Una fila por plugin.** Cada plugin empieza plegado y su fila muestra:
  - el nombre, que despliega el resto;
  - el estado: activo, desactivado o sin configurar;
  - si está activo, cómo está la conexión y el botón «Probar».

  El estado de la conexión sale de lo guardado, sin llamar al tracker al abrir la pantalla: «Falta la credencial», «Revisa la identidad», «Identidad: \<nombre\>» o «Sin probar». Tras pulsar «Probar» pasa a «Conexión correcta» o «Conexión fallida», con el motivo bajo la fila aunque siga plegada, hasta que guardes otra configuración.
- **Configuración.** Edita las claves del bloque `integrations` con el mismo escritor, la misma revisión y las mismas validaciones que la pantalla Ajustes (un único `PUT /api/settings`).
- **PAT.** Se guarda en el almacén del sistema desde un campo de contraseña que se vacía siempre al guardar. El PAT nunca sale del servidor: la pantalla solo muestra su origen (`keyring`, `env` o `missing`), nunca el valor. Máximo 2048 bytes, sin caracteres de control. Si la variable de entorno `AXIOM_INTEGRATION_<PLUGIN>_<SECRETO>` está definida, tapa al almacén y la pantalla lo avisa. En Linux no hay almacén del sistema: solo se admite la variable de entorno, y guardar desde la pantalla se rechaza con una explicación. Borrar el PAT pide confirmación.
- **Probar y Descubrir.** Equivalen a `axiom integrations connect` y `discover` (si hay varios candidatos de identidad, la pantalla los ofrece para elegir). Son de solo lectura salvo la identidad que guarda `connect`, y nunca llaman al tracker sin PAT.
- **Pestaña «Integraciones» del cambio.** En el detalle de un cambio muestra el estado local (sin red): el work item de origen y su enlace, las Tasks vinculadas, las operaciones pendientes del outbox (sin claves ni errores) y las decisiones de puerta. Un error parcial no oculta el resto.
- **Alta desde un work item.** En la pantalla de incrementos, un campo opcional acepta el identificador o la URL del work item cuando hay un plugin con work items activo. Ejecuta las fases 1 y 2 de `axiom change start` y deja rama y carpeta preparadas; el contenido del work item nunca se copia a `proposal.md`. **El dashboard no sella `kickoff.yaml`**: se sella al retomar el cambio con el orquestador. Si algo falla, la pantalla ofrece **Reintentar** con el mismo work item o **Descartar** (con confirmación) lo que quedó a medias. Sin plugin activo, el alta manual no cambia.

Seguridad local: además de la guarda de Host y Origin descrita arriba, el servidor envía una CSP sin estilos ni scripts en línea (`style-src 'self'`), no emite CORS y todas las rutas `/api/integrations*` responden con `Cache-Control: no-store`.

#### Decidir las puertas desde el dashboard

El detalle de un incremento (`#/incrementos/<cambio>`) muestra la parada que espera tu decisión y permite registrarla sin pasar por `axiom sdd gate record`. El panel no recalcula nada: consulta la misma proyección que `axiom sdd status` y registra con el mismo núcleo que `axiom sdd gate record` y `axiom sdd publish`.

- **Solo con paradas de revisión.** Un cambio sellado como `continuous` no tiene decisiones: el detalle lo indica y no ofrece botones. Un cambio sin sellar, bloqueado, archivado o una feature ODD tampoco tienen parada.
- **Tres salidas.** En `spec`, `design`, `tasks` y `role-apply:<rol>` se ofrecen iterar (rechazar con motivo obligatorio), aprobar, publicar y parar, y aprobar, publicar y continuar. La puerta `integration` conserva solo dos: aprobar con la evidencia que exige (`pr_merged`, `deployment` o `attestation`) o rechazar. El formulario siempre pide el tipo de evidencia y el núcleo valida el resto igual que la CLI.
- **Modo de revisión por commit.** Al aprobar `tasks` el formulario ofrece `notify` (por defecto), `stop` o `stop-before-commit`.
- **Aviso de operación remota.** Aprobar, publicar y parar, y aprobar, publicar y continuar implican un commit y un `push` solo de los documentos del cambio a su rama. Antes de enviar nada, el diálogo nombra el remoto y la rama y exige confirmar; cancelarlo no envía nada. El panel nunca ejecuta `pushCommand`: si hay commits de código sin subir, te lo muestra para que lo ejecutes tú.
- **«Aprobada sin publicar» y reintento.** La aprobación se registra primero y la publicación va después. Si la publicación se rechaza (sin remoto, rama distinta, commits de código sin subir…), la aprobación sigue vigente y el detalle muestra «aprobada sin publicar» con el motivo y un botón para reintentar la publicación. El estado se reconstruye de la proyección `publication`, así que sobrevive a recargar la página.
- **Qué no hace.** Las decisiones de puerta son la única escritura de este panel sobre `gates.yaml`. No sella `kickoff.yaml`, no lanza los verbos del tracker (`axiom integrations tasks`, `summary` o `time`) y no empuja código ni abre PR. Los agentes siguen usando solo `axiom sdd gate record`; su doctrina no cambia.

**Endpoints**

- `GET /api/increments/gate/stop?change=<cambio>`: la parada vigente (o su ausencia con el motivo), con el estilo de ejecución, la publicación y el último registro.
- `POST /api/increments/gate`: registra la decisión. Exige `application/json`, el `digest` del artefacto que viste y `confirm: true`; el actor nunca viaja, lo resuelve el núcleo con la identidad git. Responde `201`.
- `POST /api/increments/gate/publish`: publica los documentos en la rama que mostró la pantalla (`branch`), con `confirm: true`. Responde `200` (`published`, `up_to_date` o `nothing_to_publish`).
- Las negativas son `409` o `422` con `code`, mensaje y continuación, y no escriben nada. Entre ellas: `gate_busy` (otra decisión o publicación en curso sobre el mismo cambio), `gate_not_pending` (la puerta que viste ya no es la vigente), `gate_digest_changed` (el artefacto cambió tras mostrarse), `gate_confirm_missing`, `gate_not_checkpointed` y `publication_branch_mismatch`. Sin pasarela de puertas responde `503`.

Como el resto de rutas de escritura, solo aceptan peticiones locales (`403` con un `Origin` o `Host` ajenos).

#### Usar `axiom ui` como aplicación de escritorio

El flujo recomendado es instalar el panel como aplicación (PWA) desde el navegador y anclar ese icono; el servidor arranca solo con Windows.

1. **Abre el panel.** El instalador (`scripts/install.ps1`) crea el acceso directo `Axiom` en el menú Inicio (`axiom ui --detach`, minimizado). Con `-NoShortcut` no se crea. Entrar directamente en `http://127.0.0.1:47700` sin sesión no funciona: abre el panel con el acceso directo o con `axiom ui` (véase [Sesión del panel](#sesión-del-panel)).
2. **Instálalo como aplicación.** En Chrome o Edge, usa el icono de instalar de la barra de direcciones o el botón **Instalar aplicación** del panel.
3. **Ancla el icono.** Ancla a la barra de tareas el icono de la aplicación instalada (no el del navegador).
4. **Servidor con Windows.** El instalador registra la tarea programada de usuario `Axiom` (al iniciar sesión, con 30 s de retraso, sin elevación) que ejecuta `axiom ui --detach --no-browser`, y la arranca una vez al instalar. Con `-NoAutostart` no se registra; entonces, arranca el servidor con `axiom ui --detach` o con el acceso directo. Para quitarla: `Unregister-ScheduledTask -TaskName Axiom -Confirm:$false`. No hay desinstalador del acceso directo: bórralo a mano del menú Inicio.
5. **Origen exacto.** La instalación queda ligada a `http://127.0.0.1:47700`: `localhost` u otro puerto serían otra aplicación distinta, con su propia instalación.
6. **Registro y parada.** `--detach` escribe el registro en `%LOCALAPPDATA%\axiom\ui.log`. No hay comando de apagado, por seguridad: el servidor vive hasta cerrar sesión; para pararlo antes, termina el proceso `axiom.exe` desde el Administrador de tareas (la tarea `Axiom` no lo relanza hasta el próximo inicio de sesión, salvo que falle).
7. **Si el servidor no está en marcha.** La aplicación instalada no puede arrancarlo: muestra una página que explica cómo hacerlo (el acceso directo `Axiom`, `axiom ui --detach` o `Start-ScheduledTask -TaskName Axiom`) y se recarga sola cuando el servidor responde. La aplicación guarda esa página la primera vez que la abres con un servidor que ya la incluye.

---

## Plantillas de nombre de rama (`branch_template`)

El bloque `git:` de `axiom.yaml` fija la política de ramas del proyecto. Sin más, la rama de un cambio se llama `<branch_prefix>/<cambio>`. La clave opcional `branch_template` la sustituye por una plantilla, de modo que la rama pueda seguir la convención del equipo (`feature/TASK-1235`, `fix/2525-alta-de-usuarios`). Sin plantilla, nada cambia: ni los nombres, ni el registro, ni la instantánea del kickoff.

```yaml
git:
  branch_template: "{prefix}/{change}"
repositories:
  - path: backend-api
    branch_template: "feature/TASK-{task_ref}"
roles:
  backend:
    branch_template: "feature/{role}-{task_ref}"   # solo multirepo
```

**Variables.** Son exactamente siete. Una llave sin cerrar, una llave suelta, unas llaves anidadas o una variable desconocida son un error de carga, y no hay escape para llaves literales.

| Variable | Valor |
|----------|-------|
| `{prefix}` | El prefijo efectivo: el de la entrada de `repositories` o, si no la hay, `git.branch_prefix` (o el de `--prefix`). |
| `{kind}` | `feature` o `fix`; `fix` si el work item de origen se arrancó con el perfil `bug`. Sin work item vale `feature`, salvo que el primer `axiom branch ensure` lleve `--kind fix` (o `--kind feature`): se registra con el cambio, el kickoff la congela, y un `--kind` que contradice el tipo del work item es `plan_conflict`. |
| `{change}` | El nombre del cambio. |
| `{slug}` | El nombre del cambio sin el prefijo `<tipo>-<ref>-` (`us-2525-login` con `ref` `2525` da `login`); si no casa, el propio nombre. |
| `{role}` | El rol que entra; solo en la plantilla de un rol. |
| `{ref}` | El identificador del work item de origen (por ejemplo `2525`). |
| `{task_ref}` | El identificador de la Task del rol. |

**Variable distintiva.** Toda plantilla debe usar al menos una de `{change}`, `{slug}`, `{ref}` o `{task_ref}`: si no, todos los cambios compartirían un nombre constante y `axiom workspace validate` y la carga fallan con `config_invalid`. El nombre resultante y cada valor sustituido deben ser nombres de referencia git válidos y **no se sanean**: un valor no seguro (por ejemplo, un `{task_ref}` que empiece por `-`) se rechaza con `invalid_name` antes de crear nada.

**Precedencia.** Para la rama del cambio de un repositorio de código tocado por un solo rol rige: la plantilla del rol, si la declara, sobre la de la entrada de `repositories`, sobre la de `git:`. `roles.<id>.branch_template` solo se aplica en `multirepo`; en `monorepo-embedded` `workspace validate` avisa de que no tiene efecto. Cada clave se edita también desde **Ajustes** del dashboard.

**Rama que aloja `openspec/`.** Su plantilla efectiva es la de la entrada de `repositories` de ese repositorio si existe y declara `branch_template`, y si no la de `git:`. No puede usar `{role}` ni `{task_ref}`, porque esa rama la comparten todos los roles; la carga lo rechaza nombrando la clave. En `multirepo` la regla se aplica también si el repositorio de specs trabaja en su propia carpeta: un `git.branch_template` con `{task_ref}` solo es válido si el repositorio de specs declara su propia plantilla. Con un `specs_repository` absoluto se aplica la de `git:`.

**Diferido por rol (`{task_ref}`).** Una rama cuya plantilla usa `{task_ref}` no se crea al arrancar el cambio: queda pendiente hasta que el rol entra con `axiom branch ensure --role <rol>`, que exige la Task vinculada (`axiom integrations tasks create|bind`) y crea solo las ramas pendientes de ese rol (la entrada de un rol no toca a otro), con su base, destino y modo de promoción resueltos en ese momento (si es `ask`, la pregunta se hace ahí). `axiom branch ensure` sin `--role` no las crea y `axiom branch ensure --branch <rama>` crea ya la rama del cambio pendiente con ese nombre. `axiom branch status` y `ensure` listan las pendientes en `pendingBranches` (JSON, aditivo) y como líneas «Rama pendiente» (plantilla, rol, nombre si ya se conoce y la orden que la crea); con `integrations.yaml` ilegible, `status` informa su código en esa entrada sin fallar. `axiom branch scope` declara un repositorio solo pendiente como `unverifiable` con `branch_missing`.

**Limitaciones.**
- Con el registro de ramas borrado, si la plantilla o la Task cambiaron después de crear la rama, el nombre renderizado puede no coincidir con el de la rama existente; la salida es fijar el nombre con `--branch` o restaurar el vínculo de la Task.
- La colisión con la rama de otro cambio activo no se detecta; sí la de dos ramas del mismo repositorio, la de la rama de integración y la de `main_branch`.
- El autofetch reconoce un cambio cedido por su prefijo literal: una plantilla que empieza por `{ref}`, `{change}` o `{slug}` no lo permite y deja un aviso.
- Un binario anterior rechaza `branch_template` como clave desconocida en `git:` y en `repositories:`. Quien use `{task_ref}` debe actualizar todos los binarios del equipo antes de sellar un cambio con esa plantilla.

---

## CLI Flags (install)

| Flag                          | Description                                                                                                       |
| ----------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `--agent`, `--agents`         | Agents to configure (comma-separated)                                                                             |
| `--component`, `--components` | Components to install (comma-separated); without it, the default set: Engram, SDD, skills, Context7, permissions and persona |
| `--skill`, `--skills`         | Skills to install (comma-separated)                                                                               |
| `--sdd-mode`                  | SDD orchestrator mode: `single` or `multi`                                                                        |
| `--scope`                     | Ámbito de instalación: `workspace` (predeterminado, escribe en la raíz del proyecto actual) o `global` (escribe en la configuración global de cada agente seleccionado y afecta a todos los proyectos de la máquina; hay que pedirlo y se avisa). También admite `AXIOM_INSTALL_SCOPE`, útil en CI y usos no interactivos, pero solo con `workspace`: `AXIOM_INSTALL_SCOPE=global` se rechaza y el global se pide con `--scope global`. |
| `--dry-run`                   | Preview the install plan without applying changes                                                                 |

**Raíz del workspace.** Con `--scope workspace` (y con `axiom setup` y `axiom sync` en ese ámbito), la raíz no es la carpeta desde la que lanzas el comando, sino la del proyecto: la carpeta del `axiom.yaml` (o del puntero `.axiom-workspace`) más cercano hacia arriba; si no hay ninguno, la raíz del repositorio git que contiene la carpeta actual, o la del worktree enlazado, nunca la del checkout principal; y si tampoco hay repositorio, la propia carpeta actual. La raíz de un repositorio git que sea tu directorio personal no cuenta. Cuando la raíz difiere de la carpeta actual, Axiom lo avisa por la salida de errores. Así, lanzar `axiom sync` desde `internal/pkg` no crea `internal/pkg/.claude` ni `internal/pkg/.mcp.json`.

**Huella de máquina.** Con `--scope workspace`, `install`, `setup` y `sync` no escriben en tu carpeta de usuario salvo lo declarado: el binario `axiom`, el binario de Engram y el registro del hub (`~/.axiom/workspaces.json`). Estos pasos, que en el ámbito global sí se ejecutan, se omiten en workspace:

| Paso | Ámbito global | Ámbito workspace |
| ---- | ------------- | ---------------- |
| `engram setup <agente>` | Se lanza | Se omite y se avisa con el comando manual; el MCP de Engram ya queda en el proyecto |
| Copia de skills de compatibilidad (`~/.agents/skills`) | Se refresca si ya existe | No se toca |
| Limpieza de skills retiradas | Proyecto y HOME | Solo el proyecto |
| Refresco de plugins de OpenCode en HOME | Se refresca | No se toca; SDD escribe los plugins en el proyecto |

Lo que eliges de forma explícita (CodeGraph) conserva su huella en HOME, porque es consentimiento expreso, pero Axiom la declara con un aviso al terminar: lista las rutas de HOME y, en Windows, la modificación del PATH de usuario. CodeGraph no tiene ubicación de proyecto en Axiom, así que también se declara.

**Raíz de estado de máquina.** Todo lo que Axiom guarda a nivel de máquina cuelga de una única raíz, `~/.axiom` por defecto, que `AXIOM_STATE_DIR` mueve entera:

| Qué | Dónde (`<raíz>` = `~/.axiom` o `AXIOM_STATE_DIR`) |
| --- | --- |
| Registro del hub y preferencias personales | `<raíz>/workspaces.json` |
| Estado de usuario (`--scope global`) | `<raíz>/state.json` |
| Copias de respaldo | `<raíz>/backups/` |
| Caché | `<raíz>/cache/` |
| Lanzadores gestionados de OpenCode | `<raíz>/bin/` |

Con la variable definida, `install`, `setup` y `sync` no crean nada bajo `~/.axiom`. Sin ella las rutas son las de siempre, así que nada cambia en un equipo existente. Efectos a tener en cuenta al estrenar la variable en un equipo que ya instaló:

- **PATH.** El PATH de usuario ya registrado sigue apuntando a `~/.axiom/bin`; `<raíz>/bin` se añade al activar de nuevo OpenCode en segundo plano. Los lanzadores de `~/.axiom/bin` nunca se toman como el OpenCode real.
- **Respaldos.** Las copias hechas antes en `~/.axiom/backups/` dejan de listarse (siguen en disco).
- **Raíz antigua `~/.gentle-ai`.** Axiom migra una vez su contenido, si existe; no se escribe nada nuevo en ella.
- **Fuera de alcance.** La caché que escribe el plugin de OpenCode `model-variants` la gestiona el propio plugin y sigue en `~/.axiom/cache` (v1) o `~/.axiom/cache/opencode-v2` (v2).

**Estado de instalación por proyecto.** Lo que Axiom recuerda de una instalación (agentes instalados, selección de componentes y skills, persona, asignación de modelos de Claude, Codex y OpenCode, herramientas de comunidad e intenciones de segundo plano) vive donde vive la instalación:

| Ámbito | Fichero de estado |
| ------ | ----------------- |
| `--scope workspace` (`install`, `setup` y `sync`) | `<raíz del workspace>/.axiom/state.json`, sin versionar |
| `--scope global` | `~/.axiom/state.json` (o `<AXIOM_STATE_DIR>/state.json`) |

Así, instalar o sincronizar el proyecto A no pisa la selección ni los modelos del proyecto B. El estado global conserva lo que es de la máquina: la comprobación de actualizaciones (`last_update_check`) y la sincronización pendiente tras una autoactualización (`pending_sync`); el estado del proyecto nunca los guarda.

- **Compatibilidad.** Mientras un proyecto no tiene `.axiom/state.json`, la primera lectura en workspace toma el estado global como semilla de solo lectura, sin los campos de máquina ni la lista de agentes instalados, y no lo modifica. La semilla aporta preferencias (persona, modelos, componentes, skills, preset, intenciones de segundo plano), pero no los agentes: el estado global es la unión de todos los proyectos y de las instalaciones globales, y heredarlo haría que un `sync` del proyecto escribiera en tu carpeta de usuario la configuración de agentes sin modo workspace. Un proyecto que no ha instalado nada propio descubre los agentes por ficheros, como un equipo sin estado, y su `install --agent X` registra solo `X`. La primera escritura en workspace crea el fichero del proyecto y desde entonces manda el del proyecto: un cambio posterior en el estado global ya no le afecta.
- **Sin versionar.** Al crear el estado del proyecto, Axiom añade `/.axiom/state.json` y su cerrojo `/.axiom/state.json.lock` a `.git/info/exclude` (en un worktree enlazado, al del repositorio común). Es una exclusión local: no toca tu `.gitignore` ni deja un cambio que commitear en proyectos ajenos. Solo se excluyen esos dos ficheros, porque el resto de `.axiom/` (`inbox/skills/`, la caché y el buzón de autoskills) tiene otros usos. Si el proyecto no es un repositorio git no hay nada que excluir.
- **Lo que Axiom regenera en la raíz.** `install`/`setup` y `sync` con `--scope workspace` añaden también a ese `info/exclude`, en un bloque propio del proyecto (entre `# Axiom: ficheros que regenera sync en /…` y su línea de cierre), lo que escriben en la raíz: `.agents/`, `.claude/`, `.opencode/`, `opencode.json`, `.axiom-default-agent.json`, `.mcp.json`… Lo que el repositorio ya versiona no se excluye: un `opencode.json` del equipo sigue saliendo como modificado. Una carpeta en la que git sigue algo se excluye fichero a fichero, y `.github/` y `.vscode/` siempre fichero a fichero, para que un fichero nuevo del equipo no quede oculto. El bloque conserva lo que tenía (un `sync` con menos agentes no lo encoge), salvo lo que git pase a seguir, y `axiom uninstall` del último agente del proyecto lo retira entero.
- **Cerrojo de compuertas.** Al registrar una compuerta (`axiom sdd gate record`), Axiom añade también el patrón `.gates.lock` a ese `info/exclude`, de modo que el cerrojo de `gates.yaml` de cualquier cambio, activo o archivado, no aparece en `git status`. Si no puede escribirlo, la decisión se registra igual.
- **Un solo `info/exclude` para todos los checkouts.** Git lee el `info/exclude` del repositorio común desde el checkout principal y desde cada worktree enlazado, y un proyecto en la raíz del repositorio escribe en él las mismas líneas desde todos (empiezan por `/`). Por eso `axiom uninstall` en un worktree enlazado retira también las líneas del estado, del bloque de lo que Axiom regenera en la raíz, del contexto importado de work items y `.gates.lock` que siguen usando el checkout principal y los demás worktrees: hasta que vuelvan, esos ficheros pueden aparecer en `git status` de los otros checkouts. Axiom las vuelve a escribir en el siguiente uso que las necesita (al guardar el estado del proyecto, al sincronizar, al importar el contexto de un work item o al registrar una compuerta). Si solo quieres retirar Axiom de un worktree, no lances `uninstall` en él: borra el worktree con `git worktree remove` (o `axiom branch done`), que no toca `info/exclude`.
- **Lectores sin ámbito.** `axiom doctor` y las comprobaciones de la revisión leen el estado del proyecto de la carpeta actual si ya existe y, si no, el global.

## CLI Flags (sync)

| Flag                     | Description                                                                                          |
| ------------------------ | ---------------------------------------------------------------------------------------------------- |
| `--agent`, `--agents`    | Agents to sync (defaults to all installed agents)                                                    |
| `--skill`, `--skills`    | Skills to sync (comma-separated; defaults to the selected skills)                                  |
| `--sdd-mode`             | SDD orchestrator mode: `single` or `multi`                                                           |
| `--strict-tdd`           | Enable Strict TDD Mode for SDD agents                                                                |
| `--profile`              | Create or update an SDD profile: `name:provider/model` (sets the default model for all phases)       |
| `--profile-phase`        | Override a specific phase in a profile: `name:phase:provider/model`                                  |
| `--sdd-profile-strategy` | OpenCode profile sync strategy: `generated-multi` or `external-single-active`                        |
| `--include-permissions`  | Include permissions sync (opt-in)                                                                    |
| `--dry-run`              | Preview the sync plan without applying changes                                                       |

**Profile examples:**

```bash
# Crea un perfil «cheap» con un modelo gratuito para todas las fases
axiom sync --profile cheap:openrouter/qwen/qwen3-30b-a3b:free

# Asigna un modelo más potente a la fase de diseño
axiom sync --profile-phase cheap:sdd-design:anthropic/claude-sonnet-4-20250514

# Crea varios perfiles en un único comando
axiom sync \
  --profile cheap:openrouter/qwen/qwen3-30b-a3b:free \
  --profile premium:anthropic/claude-sonnet-4-20250514

# Usa el modo de compatibilidad con un gestor externo de perfiles de OpenCode
axiom sync --agent opencode --sdd-profile-strategy external-single-active
```

See [OpenCode SDD Profiles](opencode-profiles.md) for the full guide.

## CLI Flags (uninstall)

| Flag                          | Description                                                             |
| ----------------------------- | ----------------------------------------------------------------------- |
| `--agent`, `--agents`         | Agents to uninstall managed config from (required unless using `--all`) |
| `--component`, `--components` | Managed components to remove only from the selected agents              |
| `--all`                       | Remove managed configuration from all supported agents                  |
| `--scope`                     | `workspace` (default, reverts the project) or `global` (reverts the user configuration and managed PATH entries); also `AXIOM_INSTALL_SCOPE`, which only accepts `workspace`: global needs an explicit `--scope global` |
| `--purge-state`               | With `--all --scope global`: also delete the Axiom state directory (`~/.axiom` or `AXIOM_STATE_DIR`); what it does and does not delete is in [privacidad.md](privacidad.md#cómo-borrar-cada-dato) |
| `--purge-hub`                 | With `--purge-state`: also delete the hub registry when it lists other projects |
| `--yes`, `-y`                 | Skip the confirmation prompt                                            |

---

## Typical Workflow

```bash
# Primera instalación: clona el repositorio e instala Axiom desde el código fuente
git clone https://github.com/IGutierrezZ/axiom.git
cd axiom
go install ./cmd/axiom
axiom install --agent claude-code,cursor

# Tras una nueva versión: actualiza Axiom y sincroniza sus recursos gestionados
axiom upgrade
axiom sync

# Retira solo la configuración SDD y de persona gestionada para un agente
axiom uninstall --agent claude-code --component sdd,persona

# Añade otro agente más adelante (en el ámbito workspace, que es el predeterminado)
axiom install --agent gemini-cli
```

### Install and update troubleshooting

La ruta vigente de instalación de Axiom (un comando por plataforma; en Windows, el `zip` publicado) figura en el [Inicio rápido](quickstart.md). Si falla una configuración o sincronización, ejecuta `axiom doctor` y revisa el informe de verificación antes de volver a intentarlo.


---

## Dependency Management

`axiom` detecta los requisitos previos antes de instalar y ofrece indicaciones específicas para cada plataforma:

- **Detected tools**: git, curl, node, npm, brew, go
- **Version checks**: validates minimum versions where applicable
- **Platform-aware hints**: suggests `brew install`, `apt install`, `pacman -S`, `dnf install`, or `winget install` depending on your OS
- **Node LTS alignment**: on apt/dnf systems, Node.js hints use NodeSource LTS bootstrap before package install
- **Dependency-first approach**: detects what's installed, calculates what's needed, shows the full dependency tree before installing anything, then verifies each dependency after installation

### Optional SDD verification and honest archive

SDD normally continues from completed implementation directly to archive. Request
`/sdd-verify` when practical diagnostics are useful; it can inspect partial work,
run applicable checks, and report real results and limitations. Configured Strict
TDD still applies to implementation and to assessment of available TDD evidence.

A missing, stale, malformed, or failed verification report is not an archive gate.
An explicit archive may close unfinished work, preserving task/report history and
reporting unresolved findings without inventing PASS or completing checkboxes.
Edit permissions, mechanical copy/move and collision checks, and native delta-spec
composition still apply. Ordinary delivery policy remains.

A task that needs a deployed environment (an E2E run against pre-production) is
deferred, not removed: keep its checkbox unchecked and add `[diferida: <motivo>]`
(or `[deferred: <motivo>]`) to the line. It stays in the plan's total but not in
the pending count, so `role-apply`, verify and archive are not held back by it.
`axiom sdd status` lists it in `taskProgress.deferredTasks` as `pending` until the
`integration` gate is approved with `--evidence-kind deployment --evidence "<environment or URL>"`
(the reference is mandatory), and as `closed`
afterwards; verify and the archive report list it with its state. Removing the
checkbox is never the way to defer a task: the line becomes loose text that no
count, report or archive remembers.

```mermaid
flowchart LR
  A[Implement with configured TDD] --> B{Tasks complete?}
  B -->|No| A
  B -->|Yes| C[Archive actual state]
  A -. Optional diagnostics .-> V[Run practical checks and report findings]
  V --> B
  A -. Explicit partial archive .-> C
  C --> D[Preserve history and safe spec composition]
```

The retired `sdd-verify-validate` command is no longer required or available;
reports are diagnostics, not certificates.

### Optional SDD research

After exploration, request or accept research when external evidence would clarify a real question. It remains optional even after selection: partial findings, unavailable tools or missing/divergent research metadata do not create a proposal-admission gate. The orchestrator asks focused product questions one at a time and waits; only dependent decisions pause when user input or safety-critical evidence is missing.

Collectors use only available, authorized tools and return source-attributed findings, assumptions, contradictions, freshness limits, tradeoffs and implementation implications. They do not persist state or choose for the user. Existing tool restrictions remain in force, including managed OpenCode web denial; no new access is granted by this guidance. Historical research and preproposal artifacts remain intact, without revision or cross-store equality certificates.
