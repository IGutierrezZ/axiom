# Manual de Arranque y Operación de Axiom

> **Axiom** — Plataforma Determinista de Ingeniería de Software, Orquestación Multi-Agente y Spec-Driven Development (SDD).  
> **Destinatarios:** Equipos de ingeniería, arquitectos de software y desarrolladores que se incorporan al ecosistema.

---

## Índice

1. [Filosofía y Arquitectura](#1-filosofía-y-arquitectura)
2. [Prerrequisitos del Sistema](#2-prerrequisitos-del-sistema)
3. [Instalación en un Equipo Nuevo](#3-instalación-en-un-equipo-nuevo)
4. [Diagnóstico Inicial de Salud (`doctor`)](#4-diagnóstico-inicial-de-salud-doctor)
5. [Inicialización y Configuración de Proyectos](#5-inicialización-y-configuración-de-proyectos)
   - [Topologías Soportadas](#topologías-soportadas)
   - [Opción A: Línea de Comandos (CLI)](#opción-a-línea-de-comandos-cli)
   - [Opción B: Panel Web Interactivo (`axiom ui`)](#opción-b-panel-web-interactivo-axiom-ui)
   - [Aprovisionamiento Aislado de Agentes (`setup`)](#aprovisionamiento-aislado-de-agentes-setup)
   - [Ramas y Worktrees (`axiom branch`)](#ramas-y-worktrees-axiom-branch)
   - [Sincronización Continua de Especificaciones](#sincronización-continua-de-especificaciones)
6. [El Archivo de Configuración Maestro (`axiom.yaml`)](#6-el-archivo-de-configuración-maestro-axiomyaml)
   - [Versión Mínima de Axiom (`axiom.min_version`)](#versión-mínima-de-axiom-axiommin_version)
   - [Captura de Prompts en Engram (`engram.capture_prompts`)](#captura-de-prompts-en-engram-engramcapture_prompts)
   - [Política de Ramas (`git:`)](#política-de-ramas-git)
   - [Ajustes por Repositorio (`repositories:`)](#ajustes-por-repositorio-repositories)
   - [Carril de Trabajo (`workflow:`)](#carril-de-trabajo-workflow)
   - [Aviso de Cambio Grande (`delivery:`)](#aviso-de-cambio-grande-delivery)
   - [Modo ISO y Perfil de Bug (`sdd:`)](#modo-iso-y-perfil-de-bug-sdd)
   - [Integraciones con Trackers (`integrations:`)](#integraciones-con-trackers-integrations)
   - [Batería de Pruebas de Aceptación (`acceptance_tests:`)](#batería-de-pruebas-de-aceptación-acceptance_tests)
7. [Gobernanza de Skills y Autoskills](#7-gobernanza-de-skills-y-autoskills)
   - [Flujo Human-in-the-Loop](#flujo-human-in-the-loop)
   - [Uso por CLI y por Web UI](#uso-por-cli-y-por-web-ui)
8. [Gestión de Especificaciones Vivas (OpenSpec)](#8-gestión-de-especificaciones-vivas-openspec)
   - [Podado Progresivo y Superación de Especificaciones](#podado-progresivo-y-superación-de-especificaciones-supersede)
   - [La Spec Viva es OpenSpec](#la-spec-viva-es-openspec)
   - [Adopción de Requisitos Previos](#adopción-de-requisitos-previos-axiom-archive-adopt)
   - [Contexto Técnico](#contexto-técnico-technical_context)
   - [Baseline Retirada y Migración](#baseline-retirada-y-migración)
9. [Flujo Dual de Desarrollo: ODD Cotidiano vs. SDD Formal](#9-flujo-dual-de-desarrollo-odd-cotidiano-vs-sdd-formal)
   - [Compuertas de Bloque e Integración Pre-Archive](#b-carril-formal-sdd-spec-driven-development)
10. [Relevos Estructurados entre Roles y Fases (Handoffs)](#10-relevos-estructurados-entre-roles-y-fases-handoffs)
11. [Mantenimiento, Actualizaciones y Sincronización](#11-mantenimiento-actualizaciones-y-sincronización)
   - [CodeGraph en Uso Directo](#codegraph-en-uso-directo)
   - [Automatización Post-Archivado y Scripts de Soporte](#automatización-post-archivado-y-scripts-de-soporte)

---

## 1. Filosofía y Arquitectura

Los agentes de inteligencia artificial para desarrollo de software sufren frecuentemente de dos limitaciones críticas:
1. **Pérdida de contexto:** Cada sesión arranca en blanco o el contexto se degrada tras compactaciones.
2. **Falta de determinismo:** Los modelos no deben "votar" qué fase sigue en un proyecto ni inventar rutas críticas.

**Axiom** resuelve estos problemas estructurando el desarrollo mediante:
* **Memoria Persistente (Engram):** Contexto acumulativo entre sesiones y agentes.
* **Gobernanza Determinista:** El estado del proyecto reside en el sistema de archivos (`axiom.yaml`, `openspec/`) y una CLI estricta en Go determina la única transición válida en cada momento.
* **Aislamiento por Workspace:** Axiom puede auto-programarse y gestionar repositorios sin sobreescribir configuraciones globales de usuario ni colisionar con otros proyectos.
* **Interfaces:** La CLI es la superficie completa; el Dashboard Web (`axiom ui`, que también abre `axiom` en una terminal interactiva) ofrece una vista interactiva del proyecto. Instalar agentes sigue siendo cosa de `axiom install`: la interfaz web aún no lo hace. La TUI se retiró; véanse las [notas de retirada](releases/notas-retirada-arranque.md).

---

## 2. Prerrequisitos del Sistema

Antes de instalar Axiom en una máquina nueva, asegúrate de contar con:

* **Nada de Go para instalar:** el camino normal es el binario de release (sección 3), que solo necesita `curl` y `minisign` en Linux/macOS, o PowerShell en Windows. **Go 1.27.5** solo hace falta para compilar desde el código o usar el canal beta.
* **Git 2.38+**:  
  Verifica con: `git --version`
* **Node.js (18+) y npm** *(necesario para herramientas satélite y análisis semántico)*:  
  Verifica con: `node -v` y `npm -v`
* **Tus agentes de IA habituales** instalados en el sistema (por ejemplo OpenCode, Claude Code, Cursor, etc.). Axiom no instala agentes: solo configura los que detecta en el equipo.

---

## 3. Instalación en un Equipo Nuevo

El camino normal es el binario de release: el script lo descarga, verifica su firma con `minisign` y lo deja en el `PATH`. Hay una versión visual de este apartado en el [manual interactivo](manual/index.html).

### Binario de release (recomendado)
```powershell
# Windows (PowerShell)
irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex
```
```bash
# Linux / macOS
curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | bash
```

`install.sh` admite `--channel stable|beta|nightly` (o `AXIOM_CHANNEL`), `--dir DIR` y `AXIOM_VERSION=vX.Y.Z` para una versión estable exacta. El canal beta compila desde `main` y sí necesita Go. Detalle completo en [quickstart.md](quickstart.md).

Abre una terminal nueva y comprueba la instalación con `axiom version` y `axiom doctor`. Para actualizar más adelante: `axiom upgrade` (o `axiom upgrade --to vX.Y.Z`) y después `axiom sync`.

### Compilación desde el código fuente
Solo si vas a modificar Axiom (requiere Go 1.27.5):
```bash
cd /ruta/hacia/axiom
go install ./cmd/axiom
```

El ejecutable queda en `$GOPATH/bin` (habitualmente `%USERPROFILE%\go\bin` en Windows o `~/go/bin` en Linux/macOS).

---

## 4. Diagnóstico Inicial de Salud (`doctor`)

Tras instalar, ejecuta las comprobaciones integradas:

```bash
# 1. Comprobar la versión instalada
axiom version

# 2. Diagnóstico exhaustivo del ecosistema
axiom doctor
```

`axiom doctor` audita:
* Binarios requeridos en el `PATH` (Git, Go, Node.js, npm, etc.).
* Agentes de IA detectados en el sistema.
* Disponibilidad de servidores MCP y memoria Engram.
* Huella de máquina: lo que Axiom tiene a nivel de usuario (binarios, registro del hub, CodeGraph global, entradas de PATH gestionadas) y qué elementos son restos de una instalación global. Para retirarlos, `axiom uninstall --all --scope global`; la guía de migración está en [Uso: migrar de una instalación global a una por proyecto](usage.md#migrar-de-una-instalación-global-a-una-por-proyecto). Con raíz de proyecto añade, solo como información, el contexto de Axiom `duplicado` entre usuario y workspace ([Uso: contexto duplicado](usage.md#contexto-duplicado-entre-usuario-y-workspace)).

---

## 5. Inicialización y Configuración de Proyectos

Axiom puede gobernar cualquier proyecto nuevo o existente en dos topologías:

### Topologías Soportadas

1. **`monorepo-embedded` (Por defecto):**  
   El código del proyecto y las especificaciones residen en el mismo repositorio Git (bajo la carpeta `openspec/`). Ideal para la mayoría de aplicaciones, microservicios agrupados o proyectos como el propio Axiom.
2. **`multirepo`:**  
   Uno o varios repositorios de código independientes (por ejemplo `frontend/`, `backend/`, `infra/`), coordinados bajo una carpeta paraguas común, con un repositorio canónico obligatorio para las especificaciones (`specs_repository`), que incluye el caso de un único repositorio de código con las especificaciones en un repositorio aparte.

---

### Opción A: Línea de Comandos (CLI)

#### 1. Para un Monorepo
Sitúate en la raíz del repositorio y ejecuta:
```bash
axiom init --name "MiProyecto"
```
El motor de detección heurística de Axiom identificará automáticamente el lenguaje primario, los frameworks (Go, Node, React, Python, etc.) y generará:
* El contrato `axiom.yaml`.
* Las carpetas canónicas: `openspec/specs/`, `openspec/changes/` y `.axiom/inbox/skills/`.
* El registro del proyecto en el Hub global de workspaces (`~/.axiom/workspaces.json`).

#### 2. Para un Multirepo
Sitúate en la **carpeta contenedora maestra** (la carpeta que contiene los subdirectorios de cada repositorio de código y el repositorio de specs) y ejecuta:
```bash
axiom init --name "MiProyecto" --topology multirepo \
  --specs-repo repo-specs --integration-branch develop \
  --role backend=repo-backend --role frontend=repo-frontend,design-system \
  --role-tech backend=dotnet --role-tech frontend=angular
```

El CLI es la vía oficial del alta multirepo y no pregunta nada:

* `--specs-repo <ruta>`: repositorio de especificaciones propio, relativo a la carpeta maestra. El alta escribe en él `axiom.yaml` y `openspec/`, y deja en la maestra el puntero `.axiom-workspace` (véase [Espacio Canónico Multirepo](#espacio-canónico-multirepo-montaje-manual)).
* `--role <clave>=<repo>[,<repo>...]`, repetible: cada rol con sus repositorios, relativos a la carpeta maestra.
* `--role-tech <clave>=<tech>[,<tech>...]`, repetible: la tecnología de un rol declarado con `--role`.
* `--integration-branch <rama>`: escribe `git.integration_branch`; sin ella rige `main`.

Si la carpeta maestra no tiene puntero y el repositorio indicado con `--specs-repo` ya trae su `axiom.yaml` (por ejemplo, el de specs del equipo recién clonado), el alta lo adopta como el `axiom.yaml` existente: sin `--force` no lo sobrescribe ni lo confirma, escribe solo el puntero en la maestra y lo indica en sus notas. Así se da de alta una segunda persona en un multirepo ya montado. Un alta que conserva un `axiom.yaml` existente no aplica `--role` ni `--integration-branch`: lo avisa en sus notas y te pide editar los bloques `roles:` o `git:` de ese fichero.

`--specs-repo`, `--role` y `--role-tech` solo se admiten con `--topology multirepo`. Una opción mal escrita, una clave repetida o una ruta inadmisible se rechazan antes de escribir ni registrar nada, con las mismas reglas que el formulario de `axiom ui`.

Si el `axiom.yaml` que escribe el alta (por CLI o por `axiom ui`) queda dentro de un repositorio git (el de specs en `multirepo`, el del proyecto en monorepo), el alta lo confirma en local con un commit que solo lleva ese fichero y te deja el push: lo que publique después `axiom sdd publish` depende de él. Si el commit falla (sin identidad de git, un hook), el alta termina igual y te da las órdenes para hacerlo a mano. Mientras siga sin versionar, `axiom sdd status` lo avisa en `notes` y `axiom doctor` con un aviso.

El alta la hace una sola persona. Las demás clonan los repositorios en su carpeta maestra y escriben a mano el puntero `.axiom-workspace` (véase [Espacio Canónico Multirepo](#espacio-canónico-multirepo-montaje-manual)) antes de `axiom setup`: sin el puntero, `axiom init` no ve el `axiom.yaml` del repositorio de specs y escribiría uno nuevo. Qué se versiona y qué repite cada persona: [Migrar desde un SDD propio](migracion-sdd-propio.md#2-qué-se-versiona-y-qué-instala-cada-persona).

---

### Opción B: Panel Web Interactivo (`axiom ui`)

Si prefieres una experiencia visual:

1. Lanza el dashboard desde cualquier terminal:
   ```bash
   axiom ui
   ```
2. Axiom abrirá automáticamente tu navegador en el servidor local, siempre en `http://127.0.0.1:47700` (cámbialo con `--port`). Puedes instalarlo como aplicación de escritorio: acceso directo `Axiom` del instalador, `--detach` o PWA de Edge/Chrome con el servidor arrancado por la tarea `Axiom` ([guía](usage.md#ui)).
3. En la barra superior o sección **Workspace / Proyectos**:
   * Pulsa en **"Agregar Proyecto"** o **"Inicializar Proyecto con Axiom (1 Clic)"**.
   * Introduce la ruta física (`path`), el nombre del proyecto y selecciona la topología (`monorepo-embedded` o `multirepo`).
   * El dashboard ejecutará en segundo plano el detector de tecnologías y creará la estructura sin necesidad de escribir comandos.
   * Puedes conmutar de un proyecto a otro instantáneamente desde el selector desplegable.

---

### Espacio Canónico Multirepo (Montaje Manual)

Para un multirepo con carpeta maestra no versionada, `axiom init --topology multirepo --specs-repo <repo>` (o el formulario de `axiom ui`) genera esta estructura; también se puede montar a mano. La carpeta maestra contiene un puntero `.axiom-workspace` que apunta a `<specs_repository>/axiom.yaml`, el repositorio de especificaciones y los repositorios de código hermanos:

```text
<maestra>/                  carpeta maestra, no versionada
├── .axiom-workspace        puntero: config: repo-specs/axiom.yaml
├── repo-specs/             repositorio de especificaciones (git)
│   ├── axiom.yaml          topology: multirepo, specs_repository: repo-specs
│   └── openspec/           planning home: changes/ y specs/
├── repo-backend/           repositorio de código (git)
└── repo-frontend/          repositorio de código (git)
```

1. Crea la carpeta maestra y, dentro, los repositorios de especificaciones y de código.
2. Escribe `.axiom-workspace` en la carpeta maestra con `config: repo-specs/axiom.yaml`.
3. Escribe `repo-specs/axiom.yaml` con `workspace.topology: "multirepo"`, `workspace.specs_repository: "repo-specs"` y los roles de cada repositorio de código (sus rutas son relativas a la carpeta maestra).
4. Comprueba la estructura con `axiom workspace validate --path <maestra>`. Ejecutado en el repositorio de especificaciones, donde vive `axiom.yaml`, valida contra la carpeta maestra que deduce ese `axiom.yaml` y lo avisa, como `axiom doctor`. En `multirepo` avisa (sin cambiar el resultado) si la spec o un repositorio de rol no están en ningún repositorio git: lo que no está versionado no lo ve nadie más. `axiom init` da el mismo aviso al terminar.

Desde la carpeta maestra, desde `repo-specs` o desde un repositorio de código (por ejemplo `repo-backend/src`), todos los verbos SDD (`sdd status`, `sdd continue`, `sdd kickoff`, `sdd gate`, `sdd-attempt grant`, `handoff` y `role`) resuelven el mismo planning home: `<maestra>/repo-specs/openspec`. El primitivo de resolución asciende desde el directorio de partida y gana el marcador más cercano (`.axiom-workspace`, `axiom.yaml` u `openspec/`). Un directorio `openspec/` propio en la carpeta maestra, junto al puntero, se rechaza por ambiguo: consolida sus cambios en el planning home o retira el puntero.

La autoridad de edición de un cambio parte del repositorio de especificaciones: los repositorios de código hermanos no se autorizan de forma implícita y requieren la autorización por cambio de `axiom sdd-attempt grant`.

Las rutas con espacios (`Repos EMT/api/x.go`) cuentan como destinos de edición en `tasks.md` solo si van ancladas: absolutas, con `./`, `../` o `~/`, con el primer segmento existente bajo la raíz del workspace, o bajo una declaración `Files:`/`Edit:`/`Touch:`. Un texto con espacios que lleva una opción (`--update`), un operador de shell (`&&`, `||`, `;`, `|`, `>`, `<`, `$(`) o una URL se sigue leyendo como comando. Las continuaciones que imprime Axiom entrecomillan esas rutas (`--cwd "C:\Repos EMT\maestra"`); el patrón `--cwd \S+` del schema publicado `contracts/sdd-integration/v1/schemas/consent.schema.json` no cubre una ruta entrecomillada con espacios, así que un validador estricto de ese schema la rechazaría (el schema está fijado por digest y no cambia).

**Evidencia `pr_merged`.** `axiom sdd gate record --evidence-kind pr_merged` se verifica contra el grafo git del repositorio de especificaciones (`workspaceRoot`), no contra el de un repositorio de código. La integración de un repositorio de código se acredita con las evidencias `deployment` o `attestation`. Axiom no puede comprobar ninguna de las dos, así que `--evidence-kind attestation` exige `--evidence "<texto>"` con lo que se comprobó y `--evidence-kind deployment` exige `--evidence "<entorno o URL>"` con el despliegue (esa aprobación cierra además las tareas diferidas); sin texto, `gate record` (y el panel) rechaza la aprobación sin escribir `gates.yaml`.

**Cambio de resolución respecto a versiones anteriores.** Antes, los verbos SDD lanzados desde un subdirectorio sin marcadores propios resolvían `<subdirectorio>/openspec`. Ahora resuelven el planning home del marcador más cercano. Lo mismo ocurre con un `axiom.yaml` directo de `multirepo` cuyo `specs_repository` no termina en `openspec`: el planning home pasa a ser `<repositorio de especificaciones>/openspec` y, si `<maestra>/openspec` existe y es otro directorio, `axiom sdd status` lo avisa en `notes`. Un binario anterior ignora el puntero en los verbos SDD, así que todo el equipo debe usar el binario nuevo.

---

### Aprovisionamiento Aislado de Agentes (`setup`)

Una vez inicializado el proyecto, ejecuta en la raíz del mismo:

```bash
axiom setup
```

**¿Qué hace `axiom setup`?**
* Ejecuta la instalación con **ámbito de workspace (`--scope=workspace`)**. La raíz del workspace es la del proyecto (el `axiom.yaml` más cercano o, si no hay, la raíz del repositorio git), no la subcarpeta desde la que lances el comando; Axiom avisa cuando son distintas.
* Crea o actualiza la configuración local del proyecto (por ejemplo `opencode.json` con `"default_agent": "axiom-orchestrator"`).
* **Garantía de Aislamiento:** No altera ni sobreescribe los archivos globales de usuario en `~/.config/opencode/` ni `~/.claude/`, ni ninguna otra carpeta de configuración de usuario de los agentes. Cada proyecto mantiene sus agentes, plugins, prompts, skills y configuración MCP de forma estrictamente local, en las rutas de proyecto que lee cada agente (por ejemplo `.claude/` y `.mcp.json` en Claude Code; `opencode.json` y `.opencode/` en OpenCode; `.gemini/AXIOM.md` registrado en `context.fileName` en Gemini CLI; `.kiro/` en Kiro (steering, agentes, skills, MCP y hook); `.codex/config.toml` y `.codex/axiom-instructions.md` en Codex; `.github/instructions/axiom.instructions.md` y `.mcp.json` en VS Code Copilot). Las skills se escriben una sola vez en `.agents/skills`, y en `.claude/skills` si Claude Code es uno de los agentes. La tabla completa está en [Agentes: modo workspace por agente](agents.md#modo-workspace-por-agente).
* **Agentes sin modo workspace:** Trae, Antigravity y GitHub Copilot CLI se omiten con un aviso; Qwen Code ya no se puede elegir.
* **Estado por proyecto:** lo que Axiom recuerda de la instalación (agentes, selección, persona y modelos) vive en `<raíz>/.axiom/state.json`, que no se versiona (Axiom lo excluye en `.git/info/exclude`). `~/.axiom` (o `AXIOM_STATE_DIR`) solo guarda el registro del hub, las copias de seguridad, `bin` y la caché.
* **Opcionales:** CodeGraph no se instala por defecto; hay que pedirlo expresamente, y si lo eliges conserva su huella en tu HOME, que Axiom avisa.
* **Permisos:** el componente `permissions` escribe sus reglas de denegación en el proyecto (por ejemplo `.claude/settings.json`) y nunca en tu HOME. Solo añade `deny`: no activa modos de autoaprobación como `bypassPermissions` y respeta el `deny` que ya tengas.
* **Directorios adicionales de Claude Code:** en un proyecto con `axiom.yaml`, `setup` y `sync` añaden a `permissions.additionalDirectories` de `.claude/settings.local.json` (fichero personal, que Claude Code no versiona) la raíz de worktrees de `axiom branch ensure` (la del hub, o `<maestra>-wt`; ninguna con el modo `in_place`) y, en multirepo, los repositorios de specs y de rol que quedan fuera de la carpeta maestra. Así una sesión abierta en la maestra lee, edita y ejecuta las pruebas de los worktrees sin pedir permiso en cada acceso. Las entradas que ya tengas se conservan.
* **Proyecto de Engram en multirepo:** la carpeta maestra contiene varios repositorios y Engram la vería ambigua; desde un repositorio o un worktree usaría el nombre de su remoto. Por eso, en multirepo, `setup` y `sync` crean `<maestra>/.engram/config.json` con `project_name` (el nombre de la carpeta maestra en minúsculas) si no existe, y añaden `--project <nombre>` a la entrada de Engram de la configuración MCP del proyecto, que gana a la detección por carpeta. Si el equipo ya fijó otro nombre en ese fichero, se respeta y no se reescribe; la desinstalación tampoco lo borra.
* **Inercia fuera del proyecto:** un directorio solo cuenta como proyecto de Axiom si tiene un `axiom.yaml` (propio o alcanzado por el puntero `.axiom-workspace`). Los hooks instalados no hacen nada en repositorios que no lo tienen, aunque lleven un `openspec/`.
* **Reversible:** `axiom uninstall --all` desde el proyecto retira lo que `setup` escribió ([Uso: uninstall](usage.md#uninstall)).

---

### Ramas y Worktrees (`axiom branch`)

Axiom prepara y retira las ramas y los worktrees de cada cambio con la familia `axiom branch`. Los orquestadores y las skills la invocan por ti (`axiom branch ensure` antes de la primera escritura de un cambio SDD o de un documento ODD); los mismos verbos están disponibles en la CLI. La política (rama de integración y prefijo) sale de `axiom.yaml` ([Política de Ramas (`git:`)](#política-de-ramas-git)); el modo de trabajo es una preferencia personal.

- `axiom branch ensure --change <cambio> [--lane sdd|odd] [--mode worktree|in_place] [--kind feature|fix] [--archive] [--fetch] [--json]`: crea solo lo que falta (rama del cambio, ramas de rol y sus worktrees) y devuelve las rutas absolutas con las que trabajar (`--cwd`, `git -C`). Es idempotente y no usa la red salvo con `--fetch`. Si una rama del cambio (de cambio, de rol o de archivado) no existe en local pero su referencia `refs/remotes/origin/<rama>` ya está traída (porque otra persona la publicó y hiciste `git fetch`, o con `--fetch`), `ensure` la adopta: la crea desde esa referencia con `origin/<rama>` como rama de seguimiento, sin red, e informa `createdFrom: remote` y `createdFromRef` en `branches[]` (`base.source` sigue describiendo solo la base de integración). Si no está traída y la rama se crea desde la base, el texto sugiere borrarla, hacer `git fetch origin` y repetir `ensure`; `ensure` nunca mueve una rama local existente. Con el modo `ask` y sin respuesta registrada devuelve `decision_required` (código de salida `1`) sin crear nada; se repite con `--mode`.
- `axiom branch status [--change <cambio>] [--json]`: solo lectura. Muestra el estado de las ramas y los worktrees del cambio, la rama destino propuesta para su PR (`prTarget`) y los cambios pendientes de archivar.
- `axiom branch scope --change <cambio> [--cwd <ruta>] [--json]`: solo lectura y sin red (no admite `--fetch`). Calcula, por repositorio de código, la rama del cambio, sus commits propios y los ficheros que tocan (sin la carpeta `openspec/changes/<cambio>/`), deja fuera como excluidos los commits ajenos que entraron en la rama o en la integración, indica si la rama ya está fusionada en la rama de integración y resume la oferta de verificación (`offer`: `offerable`, `pending_merge`, `unverifiable` o `nothing_to_verify`) en `axiom.branch-scope/v1`. Un repositorio cuya rama ya no existe se declara `unverifiable` (`branch_missing`, `base_missing` o `fork_point_undetermined`) con el `git fetch origin` que tú debes autorizar; `scope` nunca lo ejecuta. Es la entrada del verify conjunto: al presentar la compuerta `integration` de un cambio `checkpointed`, el orquestador declara si esa verificación está hecha, ofrecida o no verificable, sin bloquear nada; mientras no la hagas, conviene no borrar las ramas del cambio.
- `axiom branch done --change <cambio> [--force]`: tras fusionar, confirma la fusión por capas (ascendencia, árbol equivalente o PR fusionado con evidencia) y elimina el worktree y la rama local. Nunca toca una rama remota y repetirlo es idempotente.
- `axiom branch guard --agent <runtime>`: hook de la capa D (véase más abajo); no se invoca a mano.

Modelo de ramas por topología:

- **Monorepo embebido:** el cambio vive en `<prefijo>/<cambio>`, con su worktree en `<carpeta del proyecto>-wt/<cambio>/<repositorio>`. Si varios roles tocan el mismo repositorio, `<prefijo>/<cambio>` es la rama de seguimiento y cada rol saca `<prefijo>/<cambio>-<rol>` desde ella. Los artefactos de `openspec/` van en la rama del cambio desde la primera escritura.
- **Multirepo:** el repositorio de especificaciones se trabaja in situ en su rama de integración, sin ramas ni worktrees; cada repositorio de código con un rol recibe `<prefijo>/<cambio>` desde su propia rama de integración.
- **Adoptar una rama de código que ya existe** (un cambio en vuelo con `fix/<n>` o `feature/<n>` abierta antes de migrar): `axiom branch ensure --change <cambio> --branch <rama>` la usa como rama del cambio en cada repositorio de código del plan; si no existe en local pero sí `origin/<rama>` (tras `fetch`), la adopta con seguimiento, sin moverla y sin aplicar `--base`, siempre que comparta historia con la base (aunque se haya quedado atrás); si no la comparte (historias sin relación o un clon superficial), `ensure` se niega con `branch_not_from_base` sin crear nada. Un repositorio con un único rol no lleva sufijo de rol, así que también vale con `--role <rol>`. Pásala en el primer `ensure`, antes de `kickoff seal`, para que la instantánea del kickoff la lleve; si llega después, `ensure` avisa de que solo cambia en ese checkout y quien retome el cambio debe repetir `--branch`. Si la rama arrastra commits ajenos al cambio, crea la rama del cambio desde la base y lleva solo el arreglo con `git cherry-pick -x <sha>`. Un `--branch <rama>` sin cualificar vale para todos los repositorios de código del plan; para nombres distintos por repositorio, repite `--branch <repo>=<rama>` (como `--promotion`), por ejemplo `--branch repo-backend=fix/5978 --branch repo-frontend=feature/5978`: en ese repositorio gana al sin cualificar. `<repo>` es el nombre base de la ruta declarada en `axiom.yaml` (`repo-backend` para `apps/repo-backend`), no la ruta. Antes de `kickoff seal` el plan solo tiene el repositorio de specs, pero se admite cualquier repositorio de código que declaren los roles, y la excepción pasa a la instantánea del kickoff; un repositorio que no es del plan (ni, antes de sellar, de ningún rol) se rechaza con `invalid_name` sin crear nada. Las ramas de rol derivan de la de seguimiento (`<rama>-<rol>`): en un repositorio con dos o más roles, `--branch <repo>=<rama>` nombra la de seguimiento y no hay `--branch` por rol.
- **Declarar un bug sin work item** (`--kind feature|fix`): con una plantilla que use `{kind}` y sin work item de origen, `{kind}` vale `feature`; `axiom branch ensure --change <cambio> --kind fix` da `fix/…`. Es una excepción por cambio como `--prefix`, `--branch` y `--base`: pásala en el primer `ensure`, antes de `kickoff seal`, que la congela; repetirla igual es idempotente y cambiarla en un cambio ya materializado es `plan_conflict`. Con work item manda su tipo (`fix` si es un bug) y un `--kind` que lo contradice es `plan_conflict` sin crear nada. `--archive` no la admite.
- La persona publica (`push`) y abre los PR; `axiom branch` nunca lo hace.
- Cada parada de un cambio SDD con paradas ofrece tres salidas (véase «Compuertas de Bloque Formales»); ODD no tiene paradas propias (véase «Carril de Trabajo (`workflow:`)»). Con las salidas 2 y 3, «aprobar, publicar y parar» y «aprobar, publicar y seguir», el orquestador encadena `axiom sdd gate record` y `axiom sdd publish`: la aprobación es la autorización explícita de subir los documentos del cambio a `origin/<rama>` con las credenciales de git ya configuradas, y de nada más; el push de código, la PR y el merge siguen siendo de la persona. Quien continúa en otra máquina no necesita una PR fusionada: en un monorepo-embedded basta `git fetch origin` (o `axiom branch ensure --fetch`, con autorización) y `axiom branch ensure --change <cambio>`, que adopta la rama publicada. En el repositorio de specs de un multirepo se publica la rama de integración, sin PR.

Con `git.main_branch` declarada y distinta de la rama de integración, `axiom branch ensure --promotion branch|release|<repo>=branch|release` (repetible) fija el modo de promoción del cambio, que se registra con su origen; un modo distinto del ya registrado es `plan_conflict`, y no se admite con `--archive`. En el modo `branch`, `done` trabaja en dos etapas: tras fusionar la primera PR en la integración conserva la rama del cambio (`merge_not_confirmed`) hasta que se fusiona también en `main_branch`, y solo entonces la elimina; la rama de archivado se retira como siempre. El envoltorio `scripts/axiom-worktree.*` toma la rama de integración de `axiom branch status --json`, con `main` si no la obtiene.

El modo de trabajo (`worktree` por defecto, `in_place` o `ask`) y la raíz de los worktrees no se declaran en `axiom.yaml`: son preferencias personales del hub. Se fijan al registrar el proyecto (`axiom project add --worktree-mode in_place --worktree-root <ruta absoluta> <proyecto>`, o los dos campos del modal de registro de `axiom ui`) y `axiom branch ensure --mode` las sustituye para un cambio concreto.

#### Flujo de la rama de archivado (monorepo)

1. El PR del cambio se fusiona en la rama de integración.
2. `axiom branch ensure --change <cambio> --archive` crea la rama `<prefijo>/<cambio>-archive` (y su worktree) desde la rama de integración. Si la referencia local de integración aún no contiene el cambio, rechaza con `change_not_integrated` y sugiere `--fetch`, que solo se usa con tu autorización, salvo que tengas activado autofetch (véase «Autofetch del repositorio de specs»).
3. En esa rama, `sdd-archive` registra la evidencia `pr_merged`, compone el archivado y mueve el cambio a `openspec/changes/archive/`.
4. La persona publica la rama y abre un PR documental aparte hacia la rama de integración.
5. Tras fusionarlo, `axiom branch done --change <cambio>` retira el worktree y la rama de archivado. Si el PR documental se rechaza, se descarta la rama y el cambio sigue pendiente de archivar: `axiom branch status` lo lista con la orden que reinicia el flujo.

Mientras no se archiva, un cambio ya fusionado figura como pendiente de archivar en `axiom branch status` y en el dashboard, sin bloquear nada. En multirepo no hay rama de archivado: el archive se hace in situ en el repositorio de especificaciones con la evidencia de integración o despliegue (`pr_merged`, `deployment` o `attestation`).

#### Autofetch del repositorio de specs

`axiom autofetch enable|disable|status|run` es un interruptor personal por proyecto, guardado en el hub y apagado por defecto. Con él encendido, Axiom:

- hace `git fetch` del repositorio de specs;
- avanza la rama de integración local solo en avance rápido (`--ff-only`);
- avisa cuando lo traído es relevante para tus cambios activos;
- hace el fetch implícito dentro de `axiom branch ensure`, sin que tengas que pasar `--fetch`.

Nunca avanza ramas de cambio ni de código, nunca hace `push` y nunca hace `prune`. Se ejecuta desde el hook de sesión que `axiom sync` instala en Claude Code y Codex; `axiom autofetch run` lo lanza a mano y `axiom autofetch status` muestra el estado. Con el interruptor apagado, `--fetch` sigue exigiendo tu autorización explícita.

#### Hook de guarda (capa D) e instalación

`axiom sync` instala `axiom branch guard` como hook en Claude Code, Codex, OpenCode y, en el ámbito workspace, VS Code Copilot de forma idempotente, y no instala hooks de git en ningún repositorio. El hook bloquea la escritura de documentos de Axiom (la carpeta de un cambio u `odd/tasks/<cambio>.md`) cuando el repositorio no está en la rama que corresponde, con la orden `axiom branch ensure` que lo corrige, y avisa sin bloquear en el resto de ficheros de un cambio registrado. Con el ámbito workspace, que es el predeterminado, se instala en la configuración del proyecto (`.claude/settings.json`, `.codex/hooks.json`, `.opencode/plugins/`, `.github/hooks/axiom-branch-guard.json`), no en la de tu usuario. Es inerte fuera de un proyecto Axiom (el que tiene un `axiom.yaml`; un `openspec/` suelto no cuenta), falla en abierto y solo afecta a las escrituras del agente, nunca a un editor humano.

#### En este repositorio (política local)

- `axiom.yaml` declara `git: {integration_branch: main, branch_prefix: inc}`.
- El envoltorio `scripts/axiom-worktree.ps1` (o `.sh`) ofrece `new`, `pr`, `wait` y `done` sobre `axiom branch`: los worktrees quedan en `C:\repos\axiom-wt\<slug>\axiom` y necesita un `axiom` con `axiom branch` en el PATH (`go install ./cmd/axiom`). El registro de ramas es por carril: un cambio ODD (documento en `odd/tasks/`) usa `-Lane odd` (`--lane odd` en `.sh`) en los cuatro verbos; sin él rige `sdd` y la guarda esperaría el prefijo de `axiom.yaml` al escribir el documento. La rama de archivado de un cambio SDD ya fusionado se crea, se publica y se espera con `-Archive` (`--archive` en `.sh`) en `new`, `pr` y `wait`; `done` la retira con el mismo `<slug>`.
- El hook local `scripts/claude-hooks/guard-primary-checkout.ps1` deniega cualquier escritura en el checkout principal (siempre en `main`) y avisa si un comando lo deja fuera de `main`; complementa a `axiom branch guard`, que no cubre Bash ni PowerShell.

---

### Sincronización Continua de Especificaciones

Para evitar que agentes o desarrolladores trabajen sobre contratos desactualizados:
* **Detección Pasiva al Inicio de Sesión:** Al arrancar cualquier sesión, Axiom comprueba si existen commits entrantes en el repositorio de especificaciones (`behind > 0`). Si los detecta, avisa de inmediato al usuario y solicita autorización para ejecutar `git pull`.
* **Superficie Reactiva en Web UI (`axiom ui`):** Si el repositorio de specs está desincronizado con remoto, el dashboard web muestra un banner persistente en la cabecera (**"Specs Remotas Desactualizadas"**) con un botón **"Traer Cambios"** (`POST /api/workspace/repos/pull`) para sincronizar el repositorio con un solo clic.

---

## 6. El Archivo de Configuración Maestro (`axiom.yaml`)

El archivo `axiom.yaml` es la única fuente de verdad técnica de la estructura del proyecto. Ejemplo canónico:

```yaml
workspace:
  name: "MiProyecto"
  topology: "monorepo-embedded"   # Opciones: monorepo-embedded | multirepo
  specs_repository: "openspec"    # Carpeta local o subrepositorio Git de especificaciones
  skill_roots:                    # Opcional: directorios versionados con skills fuera de "skills/"
    - "internal/assets/skills"
  root: "."

roles:
  core:
    name: "Backend Core Service"
    repositories:
      - path: "."
    tech:
      - "go"
      - "postgres"
    gate_policy: "blocking"       # blocking detiene el avance hasta aprobar; deferred y optional no lo detienen

  frontend:
    name: "Web Application"
    repositories:
      - path: "frontend"
    tech:
      - "typescript"
      - "react"
    gate_policy: "blocking"

governance:
  language: "es"                  # Idioma obligatorio de comunicación y artefactos
  shared_memory: "engram"         # Conector de memoria persistente
```

`workspace.skill_roots` es opcional. Sirve para proyectos que guardan sus skills canónicas fuera de `skills/`: cada ruta debe ser relativa a la carpeta maestra y quedar dentro de ella (no se admiten rutas absolutas, `..` ni `.`). Esas raíces se escanean justo después de `skills/` y antes de los directorios de cada agente (`.claude/skills`, `.gemini/skills`, etc.), de modo que el índice de skills de `AGENTS.md` apunta a la copia versionada y no a una copia local.

`skill_roots` es el camino para incorporar al índice las skills de los demás repositorios del proyecto. De la carpeta maestra el registro lee `skills/` y las carpetas de cada agente; del repositorio de specs y de los de rol solo lee `skills/`. Las carpetas de agente de esos repositorios (por ejemplo, `Front/.github/skills`) no se leen por sí solas: se declaran en `skill_roots`, categoría a categoría si agrupan las skills. Así la persona decide qué copia es la canónica cuando un repositorio guarda la misma skill en varias carpetas de agente, y el índice compartido de `AGENTS.md` no cambia sin que nadie lo declare.

`setup` y `sync` en ámbito workspace leen `roles.*.tech`. Sin `--skills` explícito, el conjunto de skills por defecto omite las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` (o `golang`). Sin `tech` en ningún rol se instala el conjunto completo. Una lista `--skills` explícita no se filtra; `axiom doctor` avisa (`project:skill_stack`) de las skills de stack de esa lista que ningún rol pide. Además, la salida propone las rutas que añadir a `skill_roots` cuando un repositorio del proyecto tiene skills propias que el registro no indexa. Examina el repositorio de specs, los de rol, las entradas de `repositories:` y, en multirepo, cada repositorio git directamente bajo la carpeta maestra; en cada uno, las carpetas de agente (por ejemplo, `Front/.github/skills`) y, si no es de specs ni de rol, `skills/`. Como el registro lee un solo nivel (`<raíz>/<skill>/SKILL.md`), las skills agrupadas por categorías (`<raíz>/<categoría>/<skill>/SKILL.md`) se proponen categoría a categoría. En la propia carpeta maestra, en cualquier topología, también se proponen las categorías de `skills/` y de sus carpetas de agente (por ejemplo, `.github/skills/back`); sus skills directas ya las indexa el registro. No se propone una carpeta cuyas skills ya indexa el registro por nombre: las copias de una raíz declarada en otras carpetas de agente (por ejemplo, `.agents/skills` o `.claude/skills` del mismo repositorio) no aportan nada al índice. Entre dos carpetas sin declarar con las mismas skills, se propone solo la primera que se examina. Es solo una nota: `axiom.yaml` no se modifica.

Para validar en cualquier momento que la estructura de repositorios y roles cumple con las reglas:
```bash
axiom workspace validate
```

El comando también informa de cualquier entrada inválida de `workspace.skill_roots`; el escaneo de skills las ignora en silencio.

### Versión Mínima de Axiom (`axiom.min_version`)

En un equipo con versiones de Axiom mezcladas, quien tiene una antigua escribe `kickoff.yaml`, `gates.yaml` o documentos con reglas viejas. Para evitarlo, `axiom.yaml` puede exigir una versión mínima:

```yaml
axiom:
  min_version: "3.12.0"   # X.Y.Z, con "v" inicial opcional
```

- **Es una mínima, no una versión exacta.** Cualquier Axiom igual o más nuevo trabaja con normalidad.
- **Un valor que no sea `X.Y.Z` es un error de configuración.** `axiom workspace validate` lo rechaza nombrando `axiom.min_version`.
- **Con un Axiom más antiguo, las órdenes que escriben fallan antes de escribir**, con el mensaje «este proyecto exige Axiom ≥ 3.12.0; tienes v3.11.0; ejecuta `axiom upgrade`». Lo que no está en la lista de exentas se trata como escritura.
- **`axiom upgrade --to` avisa antes de bajar por debajo de la mínima.** Nombra cada proyecto registrado que quedará bloqueado, sin impedir la vuelta atrás: véase [Volver a la versión anterior](versionado.md#volver-a-la-versión-anterior).
- **Siguen funcionando** `version`, `help` (y cualquier orden con `--help`), `upgrade`, `update`, `doctor`, `ui` y las órdenes de solo lectura:
  - `sdd status`, `sdd gate show`, `sdd kickoff show`, `sdd archive-check` y `sdd trace`;
  - `workspace validate` y `workspace context`;
  - `branch status`, `branch scope` y `branch guard`;
  - `project list`, `role list`, `role status`, `handoff show` y `handoff validate`;
  - `change start` sin `--from`, `--adopt` ni `--discard`.
- **El proyecto que se comprueba** es el de `--cwd` o `--path` si la orden los recibe y, si no, el del directorio actual.
- **El panel** muestra el aviso con la versión exigida y el botón «Actualizar». Mientras tanto se puede consultar todo, pero los cambios se rechazan con `409` y el código `axiom_too_old`. Actualizar, reiniciar y cambiar de proyecto siguen disponibles.
- **Un binario `dev`** (compilado sin versión) no se bloquea, con el mismo criterio que la autoactualización.
- **`axiom sync` nunca escribe la clave.** La sube a mano quien mantiene el proyecto; en «Ajustes del proyecto» se ve, pero no se edita.
- **Límite.** Los Axiom anteriores a esta clave la ignoran: la protección rige desde la versión que la introduce.

### Captura de Prompts en Engram (`engram.capture_prompts`)

Por defecto, los agentes guardan en Engram el prompt literal de la persona junto a cada memoria. Un proyecto puede apagarlo:

```yaml
engram:
  capture_prompts: false
```

- **Cuándo rige.** En el siguiente `axiom sync` del proyecto: el protocolo de Engram que se inyecta en sus instrucciones pide `capture_prompt: false` en todos los guardados y no menciona `mem_save_prompt`. Quitar la clave o ponerla a `true` y repetir `axiom sync` lo restablece.
- **Valores.** `true` (por defecto) o `false`; cualquier otro valor es un error de configuración.
- **Límite.** Es una instrucción al agente, no un bloqueo técnico, y no borra lo ya capturado. Solo rige en el ámbito de proyecto. Qué datos guarda Axiom y cómo borrarlos: [privacidad.md](privacidad.md).
- En «Ajustes del proyecto» se ve, pero no se edita.

### Política de Ramas (`git:`)

`axiom.yaml` puede declarar un bloque opcional `git:` con la política de ramas del proyecto. Es política versionada que comparte todo el equipo, por eso vive en `axiom.yaml`:

```yaml
git:
  integration_branch: main   # Rama a la que se integra el trabajo (por defecto: main)
  branch_prefix: feat        # Prefijo de las ramas de cambio (por defecto: feat)
```

- Sin el bloque, o sin una de las claves, rigen `integration_branch: main` y `branch_prefix: feat`.
- Ambos valores deben ser nombres de referencia git válidos (reglas de `git check-ref-format`): cadenas no vacías, sin espacios ni caracteres de control, sin `..`, `@{`, `//` ni los caracteres `~ ^ : ? * [ \`, y sin componentes que empiecen por `.` o terminen en `.lock`. `branch_prefix` además no puede empezar ni terminar en `/` (`inc//` se rechaza).
- Una clave desconocida dentro de `git:` es un error. El modo de trabajo y la raíz de los worktrees **no** se declaran en `axiom.yaml`: son preferencias personales de cada usuario.
- `axiom workspace validate` rechaza un bloque `git:` inválido nombrando la clave, el valor y la regla incumplida, con código de salida `1`. Un `git:` inválido no impide resolver el proyecto (la resolución solo necesita la configuración base): solo fallan la carga estricta y la validación.
- Los binarios anteriores ignoran el bloque, así que declararlo no rompe a un equipo con versiones mezcladas.
- `main_branch` (opcional, sin valor por defecto) declara la rama principal a la que se promueve lo ya integrado. Sin ella, o igual a `integration_branch`, el trabajo se integra en una sola etapa; con ella distinta, el repositorio tiene dos etapas.
- `promotion` (opcional) decide cómo se recorren las dos etapas: `branch` (por defecto) saca la rama del cambio de la principal, su primera PR va a la rama de integración y, una vez fusionada, `axiom branch status` propone `main_branch` como destino de la segunda; `release` saca la rama de la integración y deja el paso a la principal a la release; `ask` pregunta por cada cambio (`decision_required`). Sin `main_branch` no tiene efecto y `axiom workspace validate` lo avisa sin invalidar la configuración.
- Compatibilidad: lo anterior vale para el bloque con `integration_branch` y `branch_prefix`. Un binario que ya lee `git:` pero es anterior a `main_branch` y `promotion` rechaza esas dos claves (`config_invalid`, clave desconocida); actualizad todo el equipo antes de declararlas o retiradlas antes de volver atrás.

### Ajustes por Repositorio (`repositories:`)

Cuando un repositorio necesita una rama de integración o un prefijo distintos de los del bloque `git:`, `axiom.yaml` puede declarar además un bloque opcional `repositories:` de primer nivel, con una entrada por repositorio. No confundirlo con la clave `repositories` de cada rol, que lista los repositorios sobre los que trabaja el rol:

```yaml
repositories:
  - path: repo-backend             # Obligatoria: ruta relativa a la carpeta maestra
    integration_branch: release    # Opcional: sustituye a git.integration_branch
  - path: repo-frontend
    branch_prefix: ui              # Opcional: sustituye a git.branch_prefix
```

- `path` es obligatoria y relativa a la carpeta maestra: no puede ser absoluta ni salir de la carpeta maestra, así que `/opt/repo`, `C:\repos\app` y `../fuera` se rechazan. Dos entradas con la misma ruta se rechazan nombrando las dos, aunque la escriban de forma distinta (`app` y `./app`).
- `integration_branch` y `branch_prefix` siguen las mismas reglas de validez que en `git:`. Un repositorio sin entrada, o una entrada sin una de las claves, hereda el valor del bloque `git:` (y, sin él, el valor por defecto): `repositories:` solo sustituye lo que declara.
- Una clave desconocida dentro de una entrada es un error, igual que una entrada sin `path`. El modo de trabajo y la raíz de los worktrees siguen sin declararse en `axiom.yaml`.
- `axiom workspace validate` rechaza un bloque `repositories:` inválido nombrando la entrada (`repositories[0]`), la clave, el valor y la regla incumplida, con código de salida `1`. Igual que `git:`, un `repositories:` inválido no impide resolver el proyecto: solo fallan la carga estricta y la validación.
- `promotion` (`branch`, `release` o `ask`) sustituye a `git.promotion` en ese repositorio y se hereda si falta; solo tiene efecto cuando `git.main_branch` existe y es distinta de la integración efectiva de la entrada.
- `axiom workspace validate` comprueba además en disco que cada `path` existe como directorio y obtiene su raíz git ascendiendo hasta una entrada `.git`, sin lanzar procesos (un worktree enlazado tiene su propia raíz): dos entradas que resuelven a la misma raíz git se rechazan nombrando ambas rutas y la raíz compartida (`app/web` y `app/api` dentro de un mismo repositorio). Una ruta que no pertenece a ningún repositorio git solo produce una advertencia que la nombra: el resultado sigue siendo `COMPLIANT`.
- Los binarios anteriores ignoran el bloque, como el de `git:`.

Los bloques `git:` y `repositories:` los aplica el verbo `axiom branch` (rama de integración y prefijo de cada repositorio): véase [Ramas y Worktrees (`axiom branch`)](#ramas-y-worktrees-axiom-branch).

### Carril de Trabajo (`workflow:`)

`axiom.yaml` puede declarar un bloque opcional `workflow:` con el carril por el que el agente aborda el trabajo sustancial del proyecto. Como la política de ramas, es política versionada que comparte todo el equipo:

```yaml
workflow:
  lane: ask        # odd | sdd | ask (por defecto: sdd)
```

- `odd`: carril ágil. El agente no pregunta el carril ni siquiera ante un alcance arquitectónico; solo entra en SDD si la persona lo pide de forma explícita en esa petición.
- `sdd`: carril formal. El agente entra directamente en el cuestionario de pre-vuelo de SDD, sin preguntar el carril.
- `ask`: conserva la pregunta bloqueante «¿ODD ágil o SDD formal?» en cada trabajo sustancial. Este repositorio declara `ask`.
- Sin el bloque, o sin la clave `lane`, rige `sdd`. **Cambio de comportamiento por defecto:** los proyectos con `axiom.yaml` que no declaran `workflow:` dejan de recibir la pregunta de carril y pasan a SDD; para conservar la pregunta se declara `workflow: {lane: ask}`.
- El trabajo pequeño y entendido no abre ningún carril: no crea documento de trabajo en ninguno.
- El valor distingue mayúsculas (`SDD` es inválido) y una clave desconocida es un error. `axiom workspace validate` rechaza un bloque inválido nombrando `workflow.lane`, con código de salida `1`; un `workflow:` inválido no impide planificar ramas ni resolver el espacio de trabajo.
- `axiom sdd status --json` proyecta el carril efectivo en el campo `workflow` (`lane` y `source`: `declared`, `default`, `no_workspace` o `invalid`), con o sin cambio seleccionado. Sin `axiom.yaml`, o con uno inválido, proyecta `ask`: el agente pregunta antes que entrar en SDD por su cuenta.
- ODD no tiene paradas propias: el agente crea el documento de la tarea y empieza a implementar. Las paradas con tres salidas son de las compuertas de SDD.
- Los binarios anteriores ignoran el bloque, como el de `git:`.

### Aviso de Cambio Grande (`delivery:`)

`axiom.yaml` puede declarar un bloque opcional `delivery:` con el umbral de un aviso de cambio grande. Como `workflow:`, es política versionada que comparte todo el equipo:

```yaml
delivery:
  split_hint_lines: 600   # entero mayor que cero (por defecto: sin aviso)
```

- Un cambio se entrega en una sola PR por defecto. Cuando `delivery.split_hint_lines` está declarado y la previsión de líneas cambiadas del cambio (el extremo superior del rango estimado) lo supera, el agente avisa una sola vez de que el cambio es grande y de que la persona puede pedir PRs encadenadas, y continúa sin esperar respuesta. El aviso nunca bloquea.
- Sin el bloque, o sin la clave `split_hint_lines`, el aviso está desactivado: no hay aviso y no se cita ningún número.
- La validación es estricta: el valor es un entero sin comillas mayor que cero (`0`, `-1`, `"600"`, `6e2`, `1.5`, `true` y el valor nulo se rechazan) y una clave desconocida o repetida es un error. `axiom workspace validate` rechaza un bloque inválido nombrando `delivery.split_hint_lines`, con código de salida `1`.
- Los binarios anteriores ignoran el bloque, como el de `git:`.
- `axiom init --force` conserva un `axiom.yaml` que declara `delivery:`, sea válido o no.

### Modo ISO y Perfil de Bug (`sdd:`)

`axiom.yaml` puede declarar un bloque opcional `sdd:` para un proyecto sometido a auditoría ISO. Como `workflow:`, es política versionada que comparte todo el equipo:

```yaml
sdd:
  iso: true        # true | false (por defecto: false)
  id_pattern: "RF-<DOM>-<NN>"   # opcional; sin ella rige REQ-<n>.<m>
```

- `iso: true` declara que el proyecto solo usa SDD: todo el trabajo, también el pequeño y entendido, se tramita por el carril SDD sin preguntar el carril (tampoco con `workflow.lane: ask`) y sin crear `odd/tasks/<tarea>.md`. La combinación con `workflow.lane: odd` es contradictoria: `axiom workspace validate` la rechaza (salida `1`, nombrando `sdd.iso` y `workflow.lane`) y `axiom sdd kickoff seal` se niega a sellar. El valor es un booleano sin comillas y una clave desconocida es un error.
- `axiom sdd kickoff seal` crea la carpeta del cambio y copia `iso` en su `kickoff.yaml`: no se crea la carpeta a mano antes. Un cambio ISO es el que se selló con esa instantánea; uno sin ella es no ISO aunque el proyecto declare ISO después, y un retrosellado (`--infer`) nunca la lleva.
- `axiom sdd status --json` proyecta el estado en el campo `iso` (`project`, `change`, `matrix` y `reason` si el bloque es `invalid`). Cada negativa es un motivo tipado `blocked(<token>)` con su continuación; la lista cerrada de trece tokens está en el contrato de status.
- Reglas de un cambio ISO: cada requisito de la delta lleva en su nombre un identificador válido según el patrón del proyecto (`sdd.id_pattern`; por defecto `REQ-<n>.<m>`) y al menos un `#### Scenario:`; las tareas citan cada requisito con una línea `Cubre: REQ-x[, REQ-y ...]`; `verify` es obligatorio y escribe en `verify-report.md` la sección `## Matriz de verificación` (una fila por escenario afectado, con referencia de prueba `ruta/fichero:símbolo` o `TestX`, comando y código de salida, o responsable, fecha y justificación si es manual; nunca líneas `verdict:`); `archive` se bloquea mientras la matriz falte, sea inválida o tenga una fila `fail`. Los hallazgos de la revisión independiente siguen siendo informativos: solo bloquea la validez de la matriz.

### HTML explicativo de spec y design (`sdd.explainer_html`)

Con el almacén `openspec` o `hybrid`, `sdd-spec` y `sdd-design` pueden escribir además `resumen-spec.html` y `resumen-design.html` junto al md: un resumen con diagramas, en castellano y autocontenido (sin `<script>` ni recursos externos), pensado para quien no lee specs técnicas. Lo que se aprueba sigue siendo el md.

```yaml
sdd:
  explainer_html: ask   # ask | always | never (por defecto: ask)
```

- `ask` hace que el orquestador pregunte una vez por cambio, antes de sellar, y pase la respuesta como `axiom sdd kickoff seal --explainer-html yes|no`; `always` sella `yes` y `never` sella `no` sin preguntar, y una bandera que los contradiga se rechaza sin escribir nada. Sellar con `ask` y sin bandera (por ejemplo desde el dashboard) sella `no` y avisa por stderr. `--explainer-html` no se combina con `--infer`; sin la clave en `kickoff.yaml` rige `no`.
- `axiom sdd status --json` proyecta `explainer` (valor de proyecto y, con `yes`, el estado `fresh`, `stale` o `missing` de cada HTML con su `expectedDigest`) y `governance.kickoff.explainerHtml`. Es solo informativo: un HTML desactualizado o ausente nunca bloquea una fase, una puerta ni el archivo, y no entra en el digest de las puertas.
- El dashboard (`axiom ui`) muestra la pestaña «Explicación» del detalle de cada cambio, que sirve el HTML en un `iframe` en sandbox y con una política CSP que impide scripts y recursos externos.
- `axiom sdd archive-check --cwd <ruta> --change <cambio> [--json]` comprueba, sin escribir, si un cambio ISO puede archivarse; la skill `sdd-archive` lo ejecuta antes de componer o mover y se detiene si sale distinto de cero. Con `--json` informa por dominio de `alreadyComposed`: para reanudar un archivado interrumpido solo se compone lo que sigue en `false`.
- `axiom sdd trace --cwd <ruta> --change <cambio> [--integration-branch <rama>] [--json]` deriva, sin escribir, la traza del cambio desde el historial git: commit de código, commit y carpeta de archivado, y la cadena requisito, línea `Cubre:` y filas de la matriz. Una divergencia con la evidencia de la compuerta `integration` se informa como discrepancia, nunca como error.
- `axiom trace <ID> [--json] [--integration-branch <rama>]` traza un requisito de punta a punta, con la misma lectura de solo lectura del historial git: véase [Trazabilidad de un Requisito](#trazabilidad-de-un-requisito-axiom-trace).
- Los binarios anteriores ignoran el bloque, como el de `git:`.

#### Patrón de identificadores de requisito (`sdd.id_pattern`)

Todo requisito de la spec viva lleva un identificador en su título, `### Requirement: <nombre> (<ID>)`. La forma de ese identificador la fija `sdd.id_pattern`, una plantilla de texto entre comillas; sin ella rige `REQ-<n>.<m>` (por ejemplo `RF-OLS-04`), que es el comportamiento de siempre. La plantilla se compone de literales y marcadores:

| Marcador | Significado | Ejemplo |
|---|---|---|
| `<DOM>` | código de dominio en mayúsculas (como máximo uno) | `USU` |
| `<n>` | número de serie, sin relleno (como máximo uno) | `30` |
| `<m>` | número de secuencia, sin relleno | `4` |
| `<NN>` a `<NNNNNN>` | número de secuencia con relleno a 2-6 cifras | `<NN>` da `01`, `09`, `10`, `100` |

Reglas: empieza por un literal de mayúsculas o cifras con un separador final (`RF-`, `HU-`); lleva exactamente un marcador de número; no junta dos marcadores; sus literales solo usan mayúsculas, cifras, `.`, `_` y `-`; y mide como máximo 64 caracteres. Ejemplos: `RF-<DOM>-<NN>` (`RF-USU-01`), `RF-<m>` (`RF-121`) y `HU-<NNN>` (`HU-007`).

Un proyecto con varias series vivas (por ejemplo, requisitos de dominio `RF-IDT-001` y requisitos por historia `RF-5008-01`) las declara todas con una lista; la primera plantilla es la **canónica**:

```yaml
sdd:
  id_pattern:
    - "RF-<DOM>-<NNN>"   # canónica: la siguen los identificadores nuevos
    - "RF-<n>-<NN>"
    - "NFR-<NNN>"
```

- Un identificador es válido si encaja con cualquiera de las plantillas; la primera con la que encaja fija su serie y su número, y el siguiente número libre de esa serie conserva su relleno (`RF-5008-01` da `RF-5008-02`). Así `axiom archive adopt check`, la integración, la búsqueda de repetidos y la trazabilidad reconocen todas las series.
- Los identificadores nuevos (los provisionales que numera la integración y las series que abre) siguen siempre la canónica. Los mensajes citan la canónica y la traza de archivado (`ids.yaml`) la guarda: añadir plantillas detrás de ella no invalida las trazas existentes.
- Una lista vacía, un elemento que no es un texto, una plantilla inválida o una repetida son errores de `axiom workspace validate` que nombran la línea del elemento. Una lista de una sola plantilla equivale a declararla como texto.
- **Legado aún no adoptado (`sdd.legacy_sources`).** Mientras un área del sistema anterior no se adopta, sus identificadores no están en `openspec/specs/` y la integración podría volver a usarlos (un provisional `prov:TIM:1` numerado como `RF-TIM-001` cuando el documento antiguo ya lo usa). Para evitarlo, declara esos documentos o carpetas, relativos al workspace, en `sdd.legacy_sources` (por ejemplo `legacy_sources: ["docs/requisitos.md", "legado/"]`). `axiom archive integrate` y `axiom sdd archive-integrate` los recorren enteros y todo fichero de texto de hasta 32 MiB aporta sus identificadores válidos para el patrón, aunque su nombre no diga «requisitos» y sea cual sea el número de ficheros (sin el tope de 2000 del escaneo); se excluyen las carpetas que `adopt scan` no recorre y las rutas de `technical_context`. Esos identificadores ocupan números: la numeración nueva los salta. Las rutas no admiten ancla `#`: el legado se lee entero No cuentan como repetidos, porque adoptar un requisito con su mismo identificador es legítimo. Una ruta que no existe o no se puede recorrer hace que la integración se niegue sin escribir; cuando un área se adopta, retira su ruta de la lista. Los orígenes `.docx`, `.xlsx` y `.pdf` no aportan identificadores. `axiom workspace validate` avisa (sin fallar) de una entrada con más de 2000 ficheros candidatos (`adopt scan` no puede inventariarla de una vez: adóptala por subcarpetas o por secciones con `--source <documento>#<ancla>`), de los binarios que no se leen y de una ruta ausente. `axiom doctor` lo informa en su comprobación `project:legacy_sources`: la ruta ausente es un aviso, y la carpeta grande y los binarios son información que no degrada el estado mientras dura la migración.
- El patrón se lee en vivo de `axiom.yaml`, nunca del `kickoff.yaml` de un cambio: cambiarlo es una migración de datos y los cambios en curso se revalidan con el patrón nuevo.
- Una plantilla inválida es un error de `axiom workspace validate` (salida `1`, con el motivo y un ejemplo válido). Con el patrón inaccesible (bloque `sdd:` inválido o configuración ilegible), `axiom archive integrate`, `axiom sdd archive-integrate` y `axiom sdd-archive-compose` se niegan sin escribir y `axiom sdd trace` y `axiom sdd archive-check` terminan con error, todos con la continuación `axiom workspace validate --path <proyecto>`; un cambio ISO lleva el motivo `iso_declaration_invalid` en la etapa `specs`. `axiom archive adopt check` mide con el patrón declarado (todas las plantillas de la lista) y, si no reconoce los identificadores del origen, propone la plantilla que falta; con un patrón ya declarado, propone añadirla a la lista detrás de la canónica.
- Axiom declara en su propio `axiom.yaml` el patrón `RF-<DOM>-<NN>` (`sdd.id_pattern: "RF-<DOM>-<NN>"`) y numera con él las specs vivas de este repositorio. Los identificadores `REQ-<n>.<m>` anteriores a la migración se conservan en `openspec/id-map.yaml` (esquema `axiom.id-map/v1`, generado una vez y no editable a mano), que asocia cada requisito con su ID nuevo, sus IDs antiguos y su capacidad; `axiom trace REQ-n.m` los acepta y responde con el ID nuevo (véase [Trazabilidad de un Requisito](#trazabilidad-de-un-requisito-axiom-trace)). Un proyecto sin ese mapa no ve ningún cambio.
- El siguiente identificador libre de una serie conserva el relleno de la plantilla (`RF-USU-09` da `RF-USU-10`) y no rellena huecos.
- Al archivar, un requisito MODIFIED, REMOVED o el nombre antiguo de un RENAMED se empareja con la spec viva por identificador cuando el nombre de la delta lleva uno válido, aunque el título haya cambiado; si varios requisitos llevan el mismo identificador, desempata el título exacto. ADDED y la colisión del nombre nuevo de un RENAMED siguen por título. Un ADDED con identificador provisional recibe su número al integrar (`axiom sdd archive-integrate` en SDD, `axiom archive integrate --odd` en ODD), nunca al escribirlo.

**Perfil de bug (todo proyecto, ISO o no).** Un bug se tramita siempre por SDD, por una de tres rutas; `proposal.md` fija cuál:

| Ruta | Cuándo | Delta | `Cubre:` | Secciones de `proposal.md` |
|---|---|---|---|---|
| Requisito existente | El bug restaura un requisito que ya existe | no | cita ese requisito | `## Informe de bug` |
| Sin impacto en la spec | El bug no toca ningún requisito | no | ninguna | `## Informe de bug` y `## Impacto en la spec` |
| Con delta | El requisito estaba mal especificado o faltaba | sí | como un cambio normal | ninguna |

```markdown
## Informe de bug

Observado: el total omite el IVA reducido.
Esperado: el total aplica el IVA de cada línea.
Referencia: JIRA-1234

## Impacto en la spec

Sin impacto en la spec
Motivo: el defecto estaba en el script de despliegue, no en un requisito.
```

`Observado:` y `Esperado:` son obligatorias y `Referencia:` es opcional. La ruta sin impacto exige la línea literal `Sin impacto en la spec` y un `Motivo:` no vacío; en un cambio ISO ese motivo es la evidencia, y la matriz ausente o vacía es válida. Una declaración incompleta mantiene abierta la fase de specs con `blocked(bug_report_incomplete)` o `blocked(bug_no_impact_incomplete)`.

### Integraciones con Trackers (`integrations:`)

`axiom.yaml` puede declarar un bloque opcional `integrations:` para conectar los cambios con un tracker externo mediante plugins de integración. Como `git:` o `sdd:`, es política versionada que comparte todo el equipo:

```yaml
integrations:
  <plugin>:          # identificador del catálogo de plugins
    enabled: true    # reservada: true por defecto; con false el plugin queda desactivado
    <clave>: <valor> # solo las claves que fija el manifiesto del plugin, con su tipo
```

- **Catálogo cerrado de plugins.** Solo se admiten los plugins que el binario trae compilados, cada uno con su manifiesto (identificador, capacidades, eventos, claves de configuración, secretos e identidad). En esta versión el catálogo es `azure-devops`: declarar cualquier otro plugin es un error de carga. `integrations: {}` es válido y no configura nada.
- **Plugin `azure-devops`.** Se configura con tres claves obligatorias, `organization` (la de `dev.azure.com/<organización>`), `project` y `team`; la URL base no es configurable. Su secreto es `pat` (variable `AXIOM_INTEGRATION_AZURE_DEVOPS_PAT`): un PAT de **una sola organización** (los PAT globales se retiran) con los scopes mínimos `vso.work_write` (work items; `vso.work`, que cubre las iteraciones, queda incluido), `vso.project` (proyectos, equipos y miembros) y `vso.code` (repositorios). El PAT nunca se escribe en `axiom.yaml`. **Autoría:** todo lo que escribe el plugin (etiquetas, descripción, Tasks, estados, asignaciones, horas) figura en el historial de Azure DevOps como hecho por el dueño del PAT, no por Axiom ni por quien lanzó el verbo; solo las etiquetas `axiom:<cambio>`, `axiom-task:<cambio>:<rol>` y `req:<id>` lo distinguen. Si el equipo necesita separar la autoría, usa un PAT de una cuenta de servicio.

  ```yaml
  integrations:
    azure-devops:
      organization: contoso
      project: Fabrikam
      team: Fabrikam Team
  ```
- **Validación estricta.** Un bloque nulo o que no es un mapeo, un plugin desconocido, una clave desconocida, una clave repetida, un tipo incorrecto, un valor fuera del enumerado y una clave obligatoria ausente (salvo con `enabled: false`) son errores de carga con su línea y las alternativas admitidas. `axiom workspace validate` los rechaza con salida `1`; un bloque inválido nunca bloquea el archivado ni impide planificar ramas, pero los verbos de compuerta avisan por stderr y no despachan.
- **Secretos.** Los secretos nunca se escriben en `axiom.yaml`: una clave de secreto es una clave desconocida y su valor jamás se imprime. Se guardan en el almacén de secretos del sistema con `axiom integrations secret set --plugin <id> --name <secreto>` (el valor entra solo por stdin, nunca como argumento) o se aportan en la variable de entorno `AXIOM_INTEGRATION_<PLUGIN>_<SECRETO>` (identificador del plugin en mayúsculas con `-` convertido en `_`), que gana al almacén. No hay respaldo en un fichero en texto plano. El almacén del sistema solo existe en Windows (Credential Manager) y macOS (llavero); en Linux y en cualquier otro sistema el único almacén es la variable de entorno: `secret set` se niega con un error que lo explica y `secret status` informa `env` o `missing`. `secret status` sale con `0` siempre que informa, también con un secreto `missing` (el estado está en el origen, no en el código), con `1` si el plugin no existe o `--name` no es un secreto suyo y con `2` por un error de uso (por ejemplo, sin `--plugin`).
- **Eventos y estado local.** Los plugins escuchan los eventos del ciclo de vida del cambio: `gate.spec.approved`, `gate.design.approved` y `role.apply.approved` (al aprobar las compuertas con `axiom sdd gate record`), `role.start` (con `axiom branch ensure --role <rol>`) y `archive` (con `axiom sdd publish --archive`; este evento no cambia ningún estado en el tracker: solo avisa de `axiom integrations archive close`). Cada entrega se encola antes de intentarse en `.integrations-outbox.yaml`, un fichero local con punto que `axiom sdd publish` nunca confirma y que se borra al quedar vacío; los vínculos devueltos por el tracker se guardan en `integrations.yaml`, un documento versionado del cambio. La entrega es al menos una vez con clave de idempotencia estable. Si una entrega falla, el verbo de origen sale igual con su resultado de siempre y avisa por stderr; la operación queda pendiente. Una entrega correcta sale por stderr en una línea `Integraciones: entregado <evento> [del rol <rol>] al plugin <id> (clave …)`, sin cambiar el texto ni el `--json` del verbo: así se ve que `axiom branch ensure --role <rol>` (arranque del rol, `role.start`) y `axiom sdd gate record --gate role-apply:<rol>` (`role.apply.approved`) pueden haber escrito el estado de la Task del rol. El efecto en la Task se ensaya con `axiom integrations emit --event role.start --role <rol> --dry-run` (o `role.apply.approved`), que da `task_state_kept` si la Task ya está en ese estado, o en el tracker. Para ver, antes de aprobar `role-apply:<rol>`, el `PATCH` que llevaría la Task a «Tech Review», `axiom integrations emit --event role.apply.approved --role <rol> --dry-run --assume-approved` ensaya la entrega como si la compuerta estuviera aprobada, sin registrar ninguna aprobación. **Al actualizar desde una versión en la que `archive` cambiaba estados:** un evento `archive` que quedó encolado con esa versión se entrega con la nueva sin escribir nada en el tracker; la entrega cuenta como hecha y deja el aviso `archive_close_manual` (por ejemplo, en `axiom integrations sync`). El work item y las Tasks de ese cambio siguen en su estado: revisa qué cambiaría con `axiom integrations archive close --change <cambio> --dry-run` y aplícalo sin `--dry-run` si estás de acuerdo.
- **Desde el dashboard.** La pantalla **Integraciones** (`axiom ui`, `#/integraciones`) configura el bloque, guarda el PAT (que nunca sale del servidor: solo se muestra su origen, con un límite de 2048 bytes; la variable de entorno lo tapa y en Linux es el único almacén), prueba la conexión, descubre el proceso del tracker y da el alta de un cambio desde un work item (fases 1 y 2; el sellado de `kickoff.yaml` queda para cuando retomes el cambio). El detalle de cada cambio tiene una pestaña «Integraciones». Detalle en [usage.md](usage.md#integraciones-desde-el-dashboard).
- **Verbos.** `axiom integrations sync` reintenta lo pendiente (`--retry-abandoned` reactiva lo abandonado y `--discard <clave>` retira una operación), `axiom integrations emit` emite a mano un evento y `axiom integrations secret set|status|delete` gestiona el ciclo de vida de un secreto. Dos verbos más trabajan sobre el plugin que indicas con `--plugin`, sin preguntas interactivas:
  - `axiom integrations connect --plugin <id> [--user <id>] [--json]` prueba la conexión con el PAT del almacén de secretos, resuelve tu identidad en el tracker y la guarda. En `azure-devops` la resuelve por `connectionData`; si el servidor no la devuelve, lista los miembros del equipo con su `id` y su nombre, no guarda nada y sale con código `1`: repite con `--user <id>` con tu `id` de esa lista (con `--user` no se consulta `connectionData`). Con `--json` imprime `axiom.integrations-connect/v1`. Sale con `0` si guardó la identidad, `1` si falló o hace falta `--user` y `2` por un error de uso.
  - `axiom integrations discover --plugin <id> [--json]` imprime el proceso del tracker: tipos de work item con sus estados (y la categoría tal como la devuelve Azure DevOps), sus campos, las iteraciones del equipo y los miembros. Es de solo lectura (no escribe ningún fichero) y falla entero ante cualquier consulta fallida: nunca imprime un resultado parcial. Con `--json` imprime `axiom.integration-discovery/v1`. Un `403` en iteraciones pide el scope `vso.work` (lo cubre `vso.work_write`); en miembros, proyectos y equipos, `vso.project`.
- **Arrancar un cambio desde un work item (`axiom change start`).** Con el plugin activo, el cambio nace de un work item existente. Tiene tres modos excluyentes y una consulta:
  - `axiom change start` sin modo es la consulta del orquestador: sin plugin activo responde «no aplica» (código `0`, sin red ni escrituras; con aviso si `axiom.yaml` es inválido, y entonces nombra `axiom workspace validate`); con plugin activo pide el work item (`work_item_required`, código `1`).
  - `axiom change start --from <id|url>` es la fase 1. Lee el work item una sola vez, lo valida en orden (existe, su tipo está en `item_keys`, no está cerrado por categoría `Completed` o `Removed` y no está enlazado a otro cambio abierto por una etiqueta `axiom:<otro>` o por un vínculo local) y deja el contexto importado en un staging bajo el common dir de git, en `<common>/axiom/change-start/v1/<cambio>/context/` (`work-item.md`, `work-item.json` y `attachments/`). No escribe en el árbol de trabajo ni en el work item, y no ejecuta git. Devuelve el nombre derivado (`<prefijo>-<id>-<slug>`, con un máximo de 48 caracteres), el perfil y la referencia `<alias>:<id>`. Repetirlo con el staging presente informa de él (`already_staged`) sin tocarlo.
  - `axiom change start --adopt --change <nombre> [--lane sdd|odd]` es la fase 2. Se ejecuta con el cambio ya preparado (`axiom branch ensure`, y `axiom sdd kickoff seal` en SDD) y desde su checkout: exige el registro de ramas del carril, la carpeta `openspec/changes/<cambio>/` (solo en SDD) y que el HEAD sea la rama del cambio o de uno de sus roles (sin ejecutar git; con el repositorio de especificaciones en el sitio de un multirepo solo exige registro y carpeta), o rechaza con `change_not_prepared` y la continuación que corresponde. Bajo el cerrojo del cambio, copia y verifica `context/` (rutas, tamaño y SHA-256) a `openspec/changes/<cambio>/context/` (SDD) o `odd/context/<cambio>/` (ODD) con un único renombrado, escribe el vínculo `kind: work_item` en `integrations.yaml` (solo SDD), añade a `.git/info/exclude` las entradas que dejan `context/` fuera de git, registra el carril y el enlace pendiente en `context/work-item.json`, retira el staging y añade la etiqueta `axiom:<cambio>` al work item (`added`, `present`, `pending` o `conflict`). Es reintentable e idempotente: sin staging y con el enlace hecho responde `already_adopted` sin red; un fallo del tracker avisa (código `0`) y `--adopt` lo completa; un fallo de E/S es `write_failed` con el staging intacto.
  - `axiom change start --discard --change <nombre>` retira el staging abandonado del cambio sin red y sin tocar el repositorio ni el work item: `discarded`, o `nothing_to_discard` con aviso si no había nada. Un nombre con separadores o `..` es un error de uso (código `2`) y no borra nada.
  - **Formas de `--from`.** El identificador numérico (`^[1-9][0-9]{0,9}$`, como máximo 2147483647) o una URL `https` del host y la organización configurados, con ruta `/<org>[/<proyecto>]/_workitems/edit/<id>`, `/<org>[/<proyecto>]/_apis/wit/workitems/<id>` o cualquier ruta bajo `/<org>/` con un único `?workitem=<id>` (tableros, backlogs y sprints). Si la ruta nombra un proyecto, debe ser el configurado. `{org}.visualstudio.com`, otra organización, `http`, `userinfo` o un valor que no sea un work item se rechazan con `work_item_reference_invalid`, sin red.
  - **`item_keys` y perfil.** `item_keys` lista los tipos admitidos como `Tipo=PREFIJO` (por defecto `User Story=US` y `Bug=BUG`, el proceso Agile; en Scrum o Basic se configura con el tipo de ese proceso). El perfil es `bug` solo si el tipo es literalmente `Bug` (sin distinguir mayúsculas); en un proceso heredado o localizado cuyo tipo de defecto se llame de otro modo (por ejemplo `Defect`) el perfil es `incremento`. El verbo nunca inventa `Observado:` ni `Esperado:`.
  - **Salida.** Con `--json` imprime `axiom.change-start/v1` con la fase, `applicable`, el estado, el nombre, el perfil, la referencia, las rutas, el resultado del vínculo y del enlace de vuelta (`link`, `backlink`), los contadores de adjuntos y los avisos; un rechazo lleva su código, mensaje y continuación. Sale con `0` (éxito, «no aplica» o éxito con avisos), `1` (rechazo tipado) o `2` (uso incorrecto). El texto del tracker nunca sale por este canal salvo el tipo sin mapear (neutralizado) y una etiqueta `axiom:<otro>` válida; el título, la descripción y los nombres de adjuntos solo viven en `context/work-item.md`, marcado como dato no fiable de un tercero.
  - **Cerrojos.** Las fases toman cerrojos locales en `<common>/axiom/change-start/v1/.locks/` (uno por work item y otro por cambio, con espera acotada de 5 s y rechazo `change_start_busy`). Son ficheros de cero bytes que no se borran: el sistema operativo libera el bloqueo de un proceso que murió, así que un cerrojo huérfano se recupera solo.
- **Tasks, resumen, imputación de horas y cierre del archivo.** Con `azure-devops` activo y el cambio ligado a un work item, el plugin lleva el trabajo de cada rol al tracker con cuatro familias de verbos (todas rechazan el carril ODD y, sin el plugin activo, responden «no aplica» con código `0` y sin red; todos aceptan `--cwd` y `--json`):
  - `axiom integrations tasks create --change <cambio> [--estimate <rol>=<horas>]...` crea, por cada rol del roster sellado, la Task hija del work item de origen, o reutiliza la existente (primero el vínculo `kind: task` de `integrations.yaml` y, sin él, la Task que lleva la marca `axiom-task:<cambio>:<rol>`). La estimación de cada rol es la de `--estimate` o la de la sección `## Estimación por rol` de `design.md`. Un rol que falla no impide los demás. Su verbo de rescate es `axiom integrations tasks bind --change <cambio> --role <rol>=<id> [--estimate <rol>=<horas>] [--replace]`, que vincula a mano una Task existente tras comprobar que existe, que es una Task y que cuelga del work item; `--replace` sustituye el vínculo conservando `started_at` y las imputaciones, y no exige compuerta ni artefacto.
  - `axiom integrations summary push --change <cambio>` escribe en el work item el resumen de la spec (HTML simple: los requisitos de cada `spec.md` y las entradas de los documentos tipados activados en `sdd.spec_documents`, con su título y su tipo) y las etiquetas de requisito (`req_tag_prefix` más el ID funcional, con tope en `req_tag_max`) con una sola escritura y solo si difieren de lo que ya tiene. El resumen va en un bloque «Resumen de Axiom» de la descripción, entre las marcas `[axiom:resumen:inicio]` y `[axiom:resumen:fin]`: solo se reescribe ese bloque y el texto del equipo se conserva (la primera vez el bloque se añade debajo). Si alguien rompe las marcas, no toca la descripción y avisa con `summary_block_damaged`. Las etiquetas ajenas se conservan y las de requisito retiradas se quitan. Sobre una carpeta ya archivada traduce los provisionales con `ids.yaml`; hazlo antes de `axiom sdd publish --archive`.
  - `axiom integrations time propose --change <cambio> --role <rol>` propone, de solo lectura, las horas imputables: el reloj desde el inicio del rol (o la última imputación de cierre) hasta ahora, recortado a `workday_hours` y a los `workdays`, redondeado al cuarto de hora. `axiom integrations time record --change <cambio> --role <rol> (--hours <horas> | --resolve-pending applied|discarded | --close-only)` registra esas horas en `integrations.yaml` sin escribirlas en el tracker y te da el recordatorio «Imputa <h> h en la Task <id>: <URL>» para que las imputes tú en Azure DevOps como lo haga tu equipo (con `Remaining Work` o con una extensión como Time Log); en `checkpointed` sale al aprobar `role-apply:<rol>`, y en `continuous`, en el resumen final. En texto, `time propose` y `time record` imprimen el estado actual de la Task («Estado de la Task: <estado>») cuando han leído el tracker; el JSON ya lo llevaba en `tracker.state`. Una intención de `.time-pending.yaml` que dejara una versión anterior (que sí escribía horas) la reconcilia el siguiente `time record` del rol. `--close-only` solo existe en `continuous` y pasa la Task al estado de cierre sin imputar horas (para un rol de 0 h o tras un fallo de la transición).
  - `axiom integrations archive close --change <cambio> [--dry-run]` cierra en el tracker un cambio ya archivado: lleva el work item de origen a `work_item_state_archive` (sin esa clave no cambia) y cada Task de rol vinculada a `task_state_archive` (por defecto `Closed`, independiente de `task_state_close`). Lo que ya está en el destino no se reescribe y un elemento cerrado en otro estado no se reabre (aviso `*_state_kept`); un estado que no existe en el proceso es `state_unknown` con los estados válidos. Archivar no cambia estados por sí solo: al terminar `archive`, el orquestador ejecuta la vista previa con `--dry-run`, te enseña qué elementos cambiarían y a qué estado, y solo lo aplica si dices que sí, también en `continuous`. Con un no, o sin respuesta, no se escribe nada y el archivado sigue adelante.
  - **Precondiciones por estilo.** En `checkpointed`, `tasks create` exige la compuerta `design` aprobada con su digest vigente, `summary push` la compuerta `spec` y `time propose|record` la compuerta `role-apply:<rol>`; las transiciones de estado de la Task las aplican los eventos `role.start` y `role.apply.approved`. En `continuous` no hay compuertas: los verbos exigen que existan los artefactos (`design.md` para `tasks create`, las deltas de `specs/` para `summary push`, un `spec.md` o un documento tipado activado) y `time record` también pasa la Task a `task_state_close`. Las claves opcionales del bloque (`task_state_start`, `task_state_apply_approved`, `task_state_close`, `task_state_archive`, `work_item_state_archive`, `req_tag_prefix`, `req_tag_max`, `workday_hours` y `workdays`) y sus valores por defecto están en `axiom.example.yaml`.
  - **Barrera `task_not_bound`.** Con el plugin activo y el work item del cambio vinculado, `axiom branch ensure --change <cambio> --role <rol>` rechaza con `task_not_bound`, sin crear ramas ni worktrees, si el rol no tiene Task vinculada; la continuación nombra `tasks create` y `tasks bind`. Si `integrations.yaml` no se puede leer, rechaza con `integrations_links_invalid` (la barrera falla cerrada). Al arrancar el rol, `ensure` registra `started_at` en el vínculo de la Task (o rechaza con `started_at_not_recorded` si no puede). El plugin desactivado, sin bloque o sin work item de origen no activa la barrera.
  - **Simulación (`--dry-run`).** `summary push`, `tasks create`, `time record --hours` y `archive close` admiten `--dry-run`: hacen las mismas lecturas y comprobaciones, pero no envían ninguna escritura al tracker y muestran las que harían (`plannedWrites` en `--json`: método, operación y cuerpo JSON; `status: dry_run`; `status: no_writes` si el tracker no necesita ninguna escritura; y en `tasks create` también `dry_run` en cada rol cuya Task se crearía o cambiaría). Tampoco escriben nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni el diario de `continuous`; `time record --dry-run` da el recordatorio y solo prevé la transición de cierre de `continuous`. Sirve para probar el plugin sobre un tracker productivo. `time record --dry-run` solo acompaña a `--hours` y se niega si el rol tiene una intención pendiente. Una Task que ya existe y se encuentra por su marca tampoco se vincula en `tasks create --dry-run`. Los eventos del ciclo de vida (`role.start`, `role.apply.approved`, `archive`) se ensayan con `axiom integrations emit --event <evento> [--role <rol>] --dry-run`: cada plugin que escucha el evento hace sus lecturas y anota sus escrituras sin enviarlas (`plannedWrites`), `preview` da su resultado (`planned`, `no_writes`, `failed` o `plugin_not_configured`) y no se encola nada ni se escribe `integrations.yaml`; sale con `1` si alguna entrega fallaría. Los eventos de compuerta (`gate.spec.approved`, `gate.design.approved`, `role.apply.approved`) exigen una aprobación real en `gates.yaml` también con `--dry-run`: `emit` no fabrica aprobaciones. Solo `--dry-run --assume-approved` ensaya una compuerta sin aprobar, con el digest vigente, el actor por defecto y el ordinal de la próxima aprobación; no escribe `gates.yaml`, no encola nada, la salida de texto dice «Ensayo con aprobación supuesta: la compuerta <compuerta> no está aprobada; no se ha registrado nada.» y el JSON lleva `assumedApproval: true`. Si la compuerta ya está aprobada se ensaya con su aprobación real (sin `assumedApproval`). `--assume-approved` sin `--dry-run`, o con un evento que no es de compuerta, es un error. El reintento de la cola se ensaya igual con `axiom integrations sync --dry-run`: cada operación que se reintentaría sale en `preview` con su resultado y sus escrituras en `plannedWrites`, sin tomar el cerrojo, cambiar `.integrations-outbox.yaml` ni `integrations.yaml` ni contar intentos (`--discard` y `--retry-abandoned` solo dicen qué harían); sale con `1` si el sync real dejaría algo en la cola. Las emisiones automáticas (`gate record`, `branch ensure --role`, el archivo) no tienen simulación: para que no escriban, desactiva el plugin.
  - **Desactivación.** `integrations.azure-devops.enabled: false` apaga todo lo anterior: los verbos responden «no aplica», la barrera no se aplica y ningún evento se entrega; el coste es cero.
- **MCP de Azure DevOps para el agente.** Con `azure-devops` activo, `axiom sync` (o `axiom install`) con `--scope workspace` registra en cada agente del proyecto el servidor MCP oficial de Azure DevOps, `azure-devops`, junto a Context7, con la `organization` del bloque y las herramientas de lectura (`core`, `work`, `work-items` y `search`). Antes, `axiom sync` instala el paquete `@azure-devops/mcp` una sola vez en `~/.axiom/mcp/azure-devops/<versión>/` (o bajo `AXIOM_STATE_DIR`) con el `package-lock.json` que trae el binario y `npm ci --ignore-scripts --omit=optional` (necesita Node 20 o superior con npm), y el agente lo lanza con `node` desde ahí, nunca con `npx`: así todo el árbol de dependencias queda fijado y no se ejecuta ningún script de instalación. Si la instalación no coincide con el lockfile, falla y no se registra el servidor. La rama opcional que se omite es el *broker* nativo de inicio de sesión: inicias sesión con tu cuenta de Microsoft (Entra) en el navegador la primera vez que el agente lo usa, y la configuración no lleva PAT ni otro secreto. La entrada lleva la ruta absoluta de tu instalación; cada persona la obtiene al ejecutar `axiom sync` en su equipo. Subir de versión el servidor requiere una versión nueva de Axiom. El agente lo usa para leer contexto, buscar duplicados y ayudar a redactar; las escrituras de los eventos del ciclo de vida son del binario (`axiom change start` y los verbos de arriba). Con `--scope global` no se registra, porque la organización es del proyecto. Desactivar el plugin no retira la entrada ya escrita: la retira `axiom uninstall --scope workspace`, con `--all` o con `--agents <agentes> --components context7`, tanto la actual con `node` como la anterior con `npx`, y conserva una entrada `azure-devops` que hayas definido tú. La instalación de `~/.axiom/mcp/azure-devops/` la comparten tus proyectos: la retira `axiom uninstall --all --scope global`.
- **Identidad por persona.** `connect` guarda la identidad en `~/.axiom/integration-identities.json` (o en el directorio que fije `AXIOM_STATE_DIR`), junto a `workspaces.json`: un fichero personal que no se versiona, con modo `0600`, indexado por plugin y por organización, con el `id`, el nombre, el origen (`connection_data` o `member_selection`) y la fecha. Nunca contiene el PAT. Si el fichero está corrupto, `connect` lo indica y no lo sobrescribe: revísalo o bórralo a mano.
- Sin el bloque, con `integrations: {}` o sin plugins activos que escuchen el evento, ningún verbo lee ni escribe estos ficheros: el coste es cero.
- Los binarios anteriores ignoran el bloque, como el de `git:`.

### Batería de Pruebas de Aceptación (`acceptance_tests:`)

En una topología `multirepo`, `axiom.yaml` puede declarar un bloque opcional `acceptance_tests:` para que `sdd-tasks` genere `pruebas.md`, una batería de pruebas de aceptación que cubre los escenarios de las specs delta del cambio:

```yaml
acceptance_tests:
  enabled: true
  environments: [local, dev, pre]
```

- **Estricto.** Solo admite las claves `enabled` (booleano, sin comillas) y `environments` (lista de cadenas). Una clave desconocida o repetida, un bloque nulo o que no es un mapeo, y un `enabled` que no sea `true` o `false` son errores de carga con su línea; nunca se asume un valor.
- **Entornos.** Con `enabled: true`, `environments` es obligatorio, no puede estar vacío ni repetir entornos (la comparación distingue mayúsculas), y ningún entorno puede estar vacío ni contener `;`, que separa los entornos de cada caso en `pruebas.md`.
- **Solo multirepo.** `enabled: true` en `monorepo-embedded` lo rechaza `axiom workspace validate`, con un error que nombra la clave y la topología. `enabled: false` y la ausencia del bloque son equivalentes y válidos en cualquier topología.
- **No bloquea.** Un bloque inválido no impide localizar el espacio de trabajo ni archivar un cambio: el error se expone y la función queda no activa. `axiom init --force` conserva el bloque.
- **Comprobación.** `axiom sdd tests check --cwd <raíz> --change <cambio>` cruza `pruebas.md` con las specs delta del cambio.

---

## 7. Gobernanza de Skills y Autoskills

Axiom integra un ecosistema de habilidades (*skills*) basado en el registro oficial auditado de `midudev/autoskills` (verificado criptográficamente con SHA-256). El análisis detecta el stack de todos los repositorios del proyecto (los de todos los roles en multirepo; el único repositorio en monorepo-embedded) y propone las skills del catálogo que le corresponden. Axiom no genera skills a partir de patrones del código.

> Tu organización puede distribuir Axiom [compilado sin autoskills](usage.md#compilar-axiom-sin-autoskills). En esa versión `axiom skill scan` y el botón «Analizar stack» no están disponibles; el resto de esta sección funciona igual, también para las propuestas que ya estén en el buzón.

### Flujo Human-in-the-Loop

Axiom nunca instala una habilidad de IA a ciegas en tu proyecto. Sigue un flujo riguroso:

```
[ Escaneo del stack ] ➔ [ Buzón Transitorio ] ➔ [ Aprobación Humana ] ➔ [ Promoción e Indexación ]
```

### Uso por CLI

1. **Analizar el stack y proponer skills del catálogo:**
   ```bash
   axiom skill scan
   ```
   *(Las skills candidatas se depositan en el buzón transitorio `.axiom/skills/inbox/`; `--offline` lee el registro solo de la caché local. En el dashboard, el botón «Analizar stack» de la pantalla Skills hace lo mismo).*

2. **Listar propuestas en el buzón:**
   ```bash
   axiom skill list --inbox
   ```

3. **Aprobar una skill para el proyecto:**
   ```bash
   axiom skill approve <nombre-de-la-skill>
   ```
   Al aprobarla, se copia formalmente a `skills/<nombre>/SKILL.md` y se regenera automáticamente el índice.

4. **Descartar una propuesta:**
   ```bash
   axiom skill reject <nombre-de-la-skill>
   ```

5. **Sincronizar el catálogo unificado en todos los destinos:**
   ```bash
   axiom skill index refresh
   ```
   Esto actualiza simultáneamente:
   * `.atl/skill-registry.md`
   * La tabla de habilidades en `AGENTS.md`
   * El tópico correspondiente en la memoria persistente de Engram MCP.

6. **Validar las skills de proyecto y de usuario:**
   ```bash
   axiom skill check            # informe por skill y de conjunto
   axiom skill check --json     # el mismo informe para máquinas
   ```
   Pasa las mismas reglas que el build y que `approve` (frontmatter, `name`, `description` con `Trigger:`, referencias) e informa de lo que el registro tolera en silencio: colisiones entre carpetas, nombres reservados, alcance por carpeta y registro desactualizado. Sale con código distinto de cero solo si hay errores. `axiom doctor` incluye un resumen (`project:skills`).

### Uso por Web UI (`axiom ui`)

1. Ve a la pestaña **Skills / Autoskills** en el panel web.
2. Pulsa en **"Escanear Skills"**.
3. Revisa la lista de habilidades propuestas, con su justificación, tecnologías asociadas y contenido.
4. Pulsa **"Aprobar"** o **"Rechazar"** directamente con un solo clic.

---

## 8. Gestión de Especificaciones Vivas (OpenSpec)

Axiom adopta y potencia el estándar **OpenSpec**:

* `openspec/specs/<dominio>/spec.md`: Especificaciones vivas consolidadas del sistema.
* `openspec/changes/<incremento>/`: Ciclos de cambio activos o en fase de propuesta.
* `openspec/changes/archive/`: Registro histórico inmutable de incrementos completados.
* El catálogo de la spec viva se lee de `openspec/specs/` con `axiom archive list` o en el panel: Axiom no genera ningún índice versionado. Un `openspec/INDEX.md` de versiones anteriores se conserva sin tocarlo y puede borrarse.

### Compatibilidad y Migración
* **Compatibilidad Directa:** Si un proyecto ya dispone de especificaciones en formato OpenSpec (`openspec/specs/<dominio>/spec.md`), Axiom y su Dashboard Web las leen de forma nativa e inmediata. Los requisitos en cualquier otro formato (documentos Markdown, Word, hojas de cálculo) no son spec viva hasta que se migran con la [adopción](#adopción-de-requisitos-previos-axiom-archive-adopt).
* **Proyecto con un SDD propio:** si además trae agentes, skills, incrementos y bugs en curso de un proceso anterior, sigue la [guía de migración desde un SDD propio](migracion-sdd-propio.md): orden de la adopción por áreas, conversión del trabajo en vuelo al retomarlo y convivencia con las instrucciones antiguas.
* **Síntesis desde Cambios Previos (`coldstart`):** Si dispones de carpetas de cambios previos y necesitas reconstruir el catálogo de especificaciones vivas:
  ```bash
  axiom archive coldstart <nombre-cambio>
  ```
* **Visor Web:** En `axiom ui`, la pestaña **Especificaciones** ofrece un árbol de navegación, buscador y visor con renderizado Markdown en tiempo real. Con `sdd.spec_documents` declarada, lista también los [documentos tipados](#la-spec-viva-es-openspec) de cada capacidad con sus entradas (una capacidad que solo tiene documentos tipados aparece igual) y su visor muestra cada documento junto a `spec.md`; un fichero de un tipo de la lista cerrada que el proyecto no activa no se lista y deja un aviso. Sin la clave, la pestaña es la de siempre. `axiom archive list` y `axiom archive show` leen el mismo catálogo: `list` añade la columna DOCUMENTOS con los tipos de cada capacidad cuando alguna los tiene, y `show` imprime, tras `spec.md`, cada documento tipado con su ruta, sus entradas y su Markdown, precedidos de los avisos de lectura de la capacidad. En un multirepo la ruta de un documento parte de la carpeta maestra.

### Identificadores de requisito únicos (`check-ids`)

Cada integración comprueba los identificadores que escribe, pero dos ramas que integran a la vez pueden asignar el mismo número y git las fusiona sin conflicto. Para que ese duplicado falle en la PR, ejecuta en la CI de cada PR (también en las que solo tocan `openspec/`):

```bash
axiom archive check-ids [--path <ruta>] [--json]
```

Solo lee: recorre `openspec/specs/*/spec.md` con el patrón de identificadores del proyecto y sale con código distinto de cero si un identificador se repite, nombrando cada identificador y sus ficheros. Con `--json` emite el informe `axiom.spec-ids/v1` (`ok` y `duplicates`). Para corregirlo, renumera la repetición con el siguiente número libre de su serie, o restaura la spec desde la base y vuelve a integrar.

### Podado Progresivo y Superación de Especificaciones (`--supersede`)

A medida que el sistema evoluciona, nuevas capacidades reemplazan contratos previos. Para evitar que el catálogo `openspec/specs/` acumule especificaciones obsoletas o contradictorias:
* **Comando con banderas de superación:**
  ```bash
  axiom sdd archive-integrate --cwd <raíz> --change <cambio> --supersede --superseded-requirements "Nombre del requisito (REQ-1.1), <capacidad>/Nombre del requisito (REQ-1.2)"
  ```
  `--supersede` vale para los REMOVED de todas las capacidades del cambio. Cada nombre de `--superseded-requirements` casa por su nombre completo, incluido el identificador entre paréntesis, y admite el prefijo `<capacidad>/`; sin prefijo debe casar en una sola capacidad.
* **Trazabilidad en el Catálogo:** El compilador de archivo retira la especificación obsoleta o genera la sección canónica `## Especificaciones Históricas Superadas`, referenciando el cambio que la sustituye y manteniendo la trazabilidad histórica completa sin contaminar los requerimientos activos.

### La Spec Viva es OpenSpec

La única spec viva de requisitos de un proyecto es `openspec/specs/` (en un `multirepo`, la del repositorio de especificaciones). Todo trabajo que cambia el comportamiento la actualiza por uno de los dos carriles, con la misma composición y la misma numeración, la del patrón de identificadores del proyecto (`sdd.id_pattern`; por defecto `(REQ-n.m)`):

* **SDD:** el archivado del cambio (`sdd-archive`) integra sus deltas con una sola invocación de `axiom sdd archive-integrate --cwd <raíz> --change <cambio>`: asigna el número de cada identificador provisional (`(prov:<serie>:<ordinal>)`), compone todas las capacidades, reescribe los provisionales en las deltas, en las líneas `Cubre:` de las tareas y en la columna `Requisito` de la matriz de `verify-report`, y deja el mapa en `ids.yaml`. Tras cada rebase de la rama de archivado, `axiom sdd archive-integrate --cwd <raíz> --change <cambio> --check` comprueba sin escribir que ningún número asignado se duplicó. `axiom sdd status --json` proyecta en `requirements` lo que el cambio crea y modifica.
* **ODD:** el propio documento `odd/tasks/<feature>.md` lleva la delta, con un provisional por requisito ADDED, y se integra con `axiom archive integrate --odd <feature>`, que asigna los números y reescribe el documento ODD (véase [Carril Cotidiano: ODD](#a-carril-cotidiano-odd-organic-driven-development)).

**Documentos de spec tipados (`sdd.spec_documents`).** Un proyecto cuyo legado trae, además de requisitos, glosario, modelo de datos, flujos de negocio, interfaces de usuario, integraciones o seguridad puede darle sitio en la spec viva activando esos tipos en `axiom.yaml` (`sdd: {spec_documents: [glosario, modelo-datos]}`; la lista cerrada es `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones` y `seguridad`). Cada tipo es un documento `openspec/specs/<dominio>/<tipo>.md` junto a `spec.md` (una capacidad puede tener solo documentos tipados), hecho de entradas `### <Título>` con cuerpo libre y líneas `Origen:` opcionales; la clave de una entrada es su título y no lleva identificador ni escenario. Un cambio SDD los modifica con `openspec/changes/<cambio>/specs/<dominio>/<tipo>.md` y las secciones `## ADDED Entries`, `## MODIFIED Entries`, `## REMOVED Entries` y `## RENAMED Entries` (RENAMED con `### Antiguo → Nuevo` y REMOVED con su `(Reason: ...)`, como los requisitos); un documento ODD, con una valla `openspec <tipo>` bajo su `### Capacidad:`. `axiom sdd archive-integrate` y `axiom archive integrate --odd` los componen por título en el mismo paso, todo o nada, y los informes los listan en `documents`. Un tipo que el proyecto no activa se rechaza con `spec_document_disabled`. El registro de identificadores y `axiom archive check-ids` ignoran las entradas. Sin la clave, nada cambia.

Un cambio de adopción también puede migrar el legado a estos documentos: véase el paso 3 de [Adopción de Requisitos Previos](#adopción-de-requisitos-previos-axiom-archive-adopt).

Un proyecto que ya tiene requisitos propios, en cualquier formato, los migra a OpenSpec con la adopción de la sección siguiente. El bloque `baseline:` de `axiom.yaml` se retiró: la vía para dejarlo es esta adopción (véase [Baseline Retirada y Migración](#baseline-retirada-y-migración)).

### Adopción de Requisitos Previos (`axiom archive adopt`)

La adopción es un cambio SDD ordinario (kickoff, compuertas y archivado) cuya fase `spec` migra los documentos de requisitos existentes a `openspec/specs/`:

1. **Inventario.** Desde el repositorio de especificaciones y en la rama del cambio:
   ```bash
   axiom archive adopt scan --change <cambio>
   ```
   Inventaría los orígenes (`.md`, `.markdown`, `.txt`, `.docx`, `.xlsx` y `.pdf` fuera de `openspec/`), sus unidades (encabezados con su ancla), los identificadores ajenos (`RF-120`…) y los candidatos a `technical_context`. Los identificadores ajenos son los de una lista cerrada de prefijos: `RF`, `RNF`, `RN`, `REQ`, `US`, `HU`, `UC`, `CU`, `FR` y `NFR`, con dominio opcional (`RF-PAG-001`) y separador `-` o `_`. No se reconoce cualquier sigla, porque `UTF-8`, `ISO-9001` o `SHA-256` pasarían por identificadores; con otro prefijo no hay propuesta de patrón y la persona declara `sdd.id_pattern` a mano. Si los orígenes traen identificadores, propone además su patrón en `proposed_id_pattern` como lista de plantillas (`templates`), una por esquema de identificador y la más frecuente primero (por ejemplo `RF-<NNN>`; `template` conserva la primera), con la evidencia y las líneas `sdd:` / `id_pattern:` listas para copiar, y muestra el patrón ya declarado frente al propuesto. Es determinista, solo lee y, con `--change`, escribe únicamente `adoption-inventory.yaml` en la carpeta del cambio; nunca escribe `axiom.yaml`. Sin `--change` solo informa. `axiom ui` muestra el mismo inventario al inicializar el proyecto. Cada unidad lleva además un tipo de destino propuesto (`kind`: `requisito`, `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones` o `seguridad`), deducido del título, del nombre del fichero y de sus identificadores; el texto de `scan` lo muestra como `(tipo propuesto: glosario)`. Es solo una propuesta: `adopt check` no la impone y la unidad sin propuesta no lleva el campo.

   **Adopción por áreas.** Con muchos orígenes, un solo cambio no es revisable: se adopta un área por cambio. `--source <documento|carpeta|documento#ancla>` (repetible, relativo al workspaceRoot) limita el inventario a ese origen y lo guarda como alcance (`scope`), de modo que `adopt check` solo exige la cobertura de ese origen:
   ```bash
   axiom archive adopt scan --source specs/requisitos-funcionales.md --change adopcion-dominio-a
   ```
   Cuando varias áreas comparten un documento, `documento#ancla` acota el inventario a una sección: el ancla es la del encabezado (`#area-a`) y la sección llega hasta el siguiente encabezado de nivel igual o superior, subsecciones incluidas (los encabezados H4 o inferiores pertenecen a la sección que los contiene). Se puede repetir con distintas anclas del mismo documento, y nombrar el documento entero absorbe sus anclas:
   ```bash
   axiom archive adopt scan --source "specs/requisitos.md#area-a" --change adopcion-area-a
   ```
   Un ancla inexistente, vacía, sobre una carpeta o un binario, o sobre un documento que ya está dentro de una carpeta del mismo alcance, se rechaza sin escribir nada; el error de un ancla inexistente lista las anclas válidas. La vigencia del inventario es por sección: editar otra sección del documento no lo desactualiza. El **preámbulo** (el título H1, su introducción y las H3 que cuelgan de una H1 antes de su primera H2: todo lo que no cae en ninguna sección H2) se adopta con el ancla reservada `#:preambulo` (`--source "specs/requisitos.md#:preambulo"`), que el plan de áreas del alta propone detrás de las secciones; así, adoptar todas las áreas de un documento cubre todas sus unidades, también la portada que se descarta con motivo. Los identificadores escritos antes del primer encabezado cuentan como de la primera unidad. Un fichero cuyo nombre contiene `#` se sigue nombrando tal cual.
   Una unidad no se adopta dos veces: `adopt check` falla con `unit_already_adopted` si una unidad del alcance ya la cubre otro cambio, activo o archivado. «Cubre» se lee de forma literal: el otro cambio la cita en un `Origen:` de su delta o la lista en `## Descartado` de su `adoption.md` (en un cambio archivado cuentan además los `Origen:` de la spec viva). El inventario de otro cambio no reclama nada y el propio cambio se excluye. Si falla, acota el alcance a las secciones pendientes con `axiom archive adopt scan --change <cambio> --source <documento>#<ancla>`.
   Un documento nombrado con `--source` siempre es origen y admite hasta 32 MiB; al recorrer carpetas, un fichero de más de 2 MiB solo se avisa, con la orden `--source` que lo inventaría. Por defecto el escaneo no recorre `context/`, `reports/`, `informes/`, `plans/`, `planes/`, `adr/`, `adrs/`, `decisions/` ni las rutas declaradas en `technical_context` (siguen proponiéndose como candidatos a `technical_context`); `--no-default-excludes` las recorre, `--exclude <ruta>` (repetible) añade exclusiones y una ruta nombrada con `--source` nunca queda excluida. Si el recorrido supera 2000 ficheros candidatos, la orden termina con error sin escribir nada y explica cómo acotar con `--source` o `--exclude`.
2. **Declaración del patrón.** La persona copia las líneas propuestas a `axiom.yaml` (`sdd.id_pattern`) en la rama de trabajo de la adopción: la del cambio o, en `multirepo`, la de integración del repositorio de especificaciones. Si el proyecto ya declara un patrón y el origen usa otra serie, la plantilla propuesta se añade a la lista de `sdd.id_pattern` detrás de la canónica, sin sustituirla. Si el origen mezcla prefijos, separadores o dominios, el escaneo propone una plantilla por esquema, ordenadas por frecuencia y después alfabéticamente, y la persona copia la lista (`id_pattern: ["RF-<NNN>", "RNF-<NNN>"]`, la primera es la canónica de los identificadores nuevos); solo un esquema que ninguna plantilla válida expresa queda como conflicto y entonces no se propone ninguna: se normalizan a mano los identificadores del origen (Axiom no los reescribe) y se vuelve a inventariar. Un origen sin identificadores no necesita declaración: rige el patrón por defecto y los requisitos llevan provisionales. Declarar el patrón del cliente es una decisión del proyecto: si `openspec/specs/` ya tiene specs vivas con otro esquema (`REQ-n.m`), esos requisitos dejan de indexarse con el patrón nuevo.
3. **Delta.** `sdd-spec` escribe por capacidad una delta con solo `## ADDED Requirements`. Cada requisito conserva el identificador del cliente de su unidad (`RF-120` sigue siendo `RF-120`, y coincide con el `<ID original>` de su `Origen:`) o lleva un provisional `prov:<serie>:<ordinal>` que numera el archivado (con un patrón de serie fija como `RF-<NNN>`, `prov::<ordinal>`). Una unidad sin identificador, o varias unidades unidas en un requisito, usan provisional. Cada requisito lleva al menos un escenario y una línea `Origen: <ruta>#<ancla> (<ID original>)` por unidad que migra. Lo que no se migra se declara con motivo en la sección `## Descartado` de `adoption.md`.

   **Documentos tipados.** Con `sdd.spec_documents` declarado por la persona, una unidad que es contenido de un documento tipado (un término del glosario, una entidad del modelo de datos, un flujo, una pantalla, una integración o una regla de seguridad) se migra como **entrada** de `openspec/changes/<cambio>/specs/<capacidad>/<tipo>.md`, con solo `## ADDED Entries`: cada `### <Título>` lleva su texto y al menos una línea `Origen: <ruta>#<ancla>`, sin identificador ni escenarios. El glosario y el modelo de datos ya no se descartan: se migran así, y solo se descarta lo que no pasa a ningún documento (portada, índice, historial de versiones). Una unidad que solo migra a entradas no exige `sdd.id_pattern` por sus identificadores. Si el tipo no está activado, `adopt check` falla con `format` y pide activarlo o mover el contenido a `spec.md`.
4. **Comprobación.**
   ```bash
   axiom archive adopt check --change <cambio>
   ```
   No escribe nada ni registra compuertas: mide con el patrón efectivo del proyecto, lista todos los fallos (`format`, `uniqueness`, `scenarios`, `origin`, `origin_id` por el identificador del cliente no conservado, `coverage`, `discard_reason`, `inventory_missing`, `inventory_stale`, `pattern_undeclared` por identificadores que el patrón no reconoce y `foreign_id_conflict` por una unidad con varios identificadores o dos con el mismo) y sale con 1 si hay alguno. Para los documentos tipados rechaza además un tipo no activado, un `## MODIFIED Entries` (o REMOVED o RENAMED), una delta sin ninguna entrada (`format`), una entrada sin `Origen:` (`origin`) y un título repetido en la delta o ya presente en el documento de la spec viva (`uniqueness`). Con un inventario de `scan --source`, la cobertura, los identificadores propios y la vigencia solo se exigen dentro de su alcance, que el informe muestra; un `Origen:` que cita un fichero fuera del inventario es un fallo `origin` con la orden que amplía el alcance.
5. **Compuerta `spec`.** Axiom comprueba la forma y la cobertura; **un humano aprueba que la migración es fiel** a sus orígenes. Ninguna orden juzga la fidelidad semántica.
6. **Archivado.** `axiom sdd archive-integrate --change <cambio>` integra la delta como en cualquier cambio: la spec viva conserva los identificadores del cliente y cada línea `Origen:` tal cual, y un provisional recibe el siguiente número tras el más alto de su serie. También integra los documentos tipados del cambio y los lista en `documents`; `archive-compose` no los compone: ante la delta de un documento tipado se niega sin escribir y remite a `axiom sdd archive-integrate --check`.

7. **Consultar el avance.** En cualquier momento, y sin escribir nada:
   ```bash
   axiom archive adopt status
   ```
   Cuenta, por cada documento del legado (los de `sdd.legacy_sources` y los que citan los inventarios y los `Origen:` de los cambios archivados), cuántas unidades están **adoptadas** (con su cambio y su requisito o entrada de documento tipado, según los `Origen:` de los cambios archivados y de la spec viva), **descartadas** (`## Descartado` de un cambio archivado) y **pendientes**; la orden no tiene columna de cambios activos: lo que un cambio sin archivar está adoptando aparece como pendiente. Lo pendiente es progreso, no un fallo: sale con `0` aunque queden unidades. Un ancla reclamada que ya no existe en el documento (por ejemplo, un encabezado renombrado), un documento ausente, uno de más de 32 MiB o una entrada inválida de `sdd.legacy_sources` son avisos. Un `Origen:` o un descarte sin ancla (`docs/req.md` en lugar de `docs/req.md#<ancla>`) solo reclama un fichero entero: en un documento con secciones no adopta ninguna, y `status` lo avisa (y `adopt check` lo explica en el fallo `coverage` de cada sección), porque cada sección se cita con su ancla. `--json` emite el esquema `axiom.openspec-adoption-status/v1`, con los documentos ordenados por ruta. No acepta `--change`, `--source` ni `--exclude`; en `multirepo` opera sobre el repositorio de especificaciones. En `axiom ui`, el panel plegable **Avance de la adopción** de la pestaña **Especificaciones** muestra el mismo informe (`GET /api/archive/adoption`): se calcula solo al abrirlo, no escribe nada y presenta lo pendiente como avance.

Los documentos de origen no se modifican. La propuesta de `technical_context` que sugiere el inventario la decide la persona.

### Contexto Técnico (`technical_context:`)

El contexto técnico es la documentación del proyecto que acompaña al código y se declara solo en `axiom.yaml` con dos modos: `maintained` (lo mantiene el archivado con un delta por cambio, `context-impact.md`) y `reference` (solo lectura: ninguna fase lo modifica). La plantilla `axiom.example.yaml` lo documenta. Con un contexto `maintained` el almacén de artefactos debe ser `openspec` o `hybrid`; `axiom workspace validate --path <maestra>` valida la declaración. Las rutas de `technical_context` son relativas a `workspaceRoot`, la carpeta del `axiom.yaml` (en un `multirepo` con repositorio de specs propio, ese repositorio), y no pueden salir de la carpeta maestra; las de `roles` y `repositories` son relativas a la carpeta maestra. Una ruta inexistente es una advertencia (un documento mantenido puede crearse al archivar), salvo si solo existe relativa a la carpeta maestra: entonces se escribió con la base equivocada y es un error que propone la ruta corregida. `axiom workspace context --cwd <repo> --json` proyecta el `entry` y las rutas absolutas de cada modo sin seleccionar ningún cambio SDD (sin declaración devuelve `technicalContext: null`; con una declaración inválida falla cerrado con código `1`); es lo que lee ODD al explorar y al cerrar.

Sus comprobaciones y su integración tienen un verbo propio, en la rama de archivado para los que escriben:

```bash
axiom archive context check --change <cambio>
axiom archive context prepare --change <cambio>
axiom archive context verify --change <cambio>
axiom archive context show --change <cambio>
```

`check` valida el delta sin escribir; `prepare` fija el plan y escribe solo `integration.yaml`; `verify` comprueba la edición (traza, presencia, anclas y alcance por diff); `show` imprime la traza que se añade al informe de archivado. Un ODD comprueba además, con `axiom archive integrate --odd`, que la rama no modifique rutas de referencia.

El `reason` de cada entrada de `integration.yaml` es texto libre: `prepare` copia el motivo de la entrada de `context-impact.md` tal como está, y como se ejecuta antes de `axiom sdd archive-integrate`, conserva los identificadores provisionales (`prov:<serie>:<ordinal>`) que el motivo citara. La integración asigna los números definitivos y los reescribe en las deltas, los documentos de spec tipados, las líneas `Cubre:` de los ficheros de tareas y de `pruebas.md` y la matriz de los informes de verify, pero no en `integration.yaml` ni en `context-impact.md`. El mapa de provisional a definitivo queda en `ids.yaml`; las ediciones del contexto que se hacen después de integrar ya deben citar el definitivo.

### Baseline Retirada y Migración

> **Retirada.** El bloque `baseline:` de `axiom.yaml` ya no existe: la única spec viva es OpenSpec (`openspec/specs/`). La vía para dejarlo es la adopción (véase [Adopción de Requisitos Previos](#adopción-de-requisitos-previos-axiom-archive-adopt)).

Un `axiom.yaml` que aún declara el bloque no se ignora ni se degrada a «sin baseline»: cada canal lo rechaza con el error tipado `baseline_retired`, que nombra la ruta, la línea y la continuación.

* **Carga.** `axiom workspace validate --path <maestra>` sale con código `1` y los verbos que cargan la configuración devuelven el mismo error.
* **Estado.** `axiom sdd status --json` no proyecta ninguna clave `baseline`: bloquea solo el archivado (`dependencies.archive`) con la causa, sin bloquear la planificación ni la resolución del planning home.
* **Archivado y escrituras.** El archivado se detiene sin escribir en `openspec/specs/` ni mover el cambio; `axiom archive coldstart` y `axiom sdd archive-compose` con salida a fichero se niegan con el mismo error, y `axiom init` se rechaza antes de escribir ni registrar nada.
* **Verbos retirados.** `axiom sdd integrate` ya no existe: remite a `axiom archive context check|prepare|verify|show` (contexto técnico) y a `axiom archive adopt` (migración). `axiom sdd archive-compose` solo admite `--canonical --delta`; los modos `--document`, `--change` e `--in-place` se rechazan con un motivo tipado.

#### Migración en tres pasos

1. Retira el bloque `baseline:` de `axiom.yaml`.
2. Migra sus requisitos a `openspec/specs/` con `axiom archive adopt scan --path <maestra> --change <cambio>` y el cambio de adopción.
3. Ejecuta `axiom workspace validate --path <maestra>` hasta que sea conforme.

Un binario anterior ignora el bloque `technical_context:` y no ve el puntero en los verbos SDD: todo el equipo debe usar el binario nuevo antes de migrar.

#### Modelo de `sdd-archive` con contexto mantenido

El contexto mantenido lo edita el propio `sdd-archive`, lo que exige un modelo de nivel de implementación. Claude Code lo resuelve solo: el orquestador lanza `sdd-archive` con el modelo asignado a `sdd-apply` cuando el estado proyecta contexto mantenido. En los runtimes con el modelo fijado por agente (OpenCode y otros) no existe esa elevación: al declarar contexto mantenido, asigna a `sdd-archive` un modelo de nivel de implementación con el selector de modelos existente. Nunca bloquea el archivado: `axiom archive context verify` protege el resultado con cualquier modelo.

### Trazabilidad de un Requisito (`axiom trace`)

`axiom trace <ID> [--json] [--integration-branch <rama>] [--cwd <dir>]` responde, sin escribir nada, qué incrementos tocaron un requisito: los cambios SDD archivados (`openspec/changes/archive/<fecha>-<cambio>/`) y los documentos ODD integrados (`odd/tasks/<feature>.md`), con su rol, su tipo, sus tareas y su commit en la línea `--first-parent` de la rama de integración.

* **ID.** Debe cumplir el patrón del proyecto (`sdd.id_pattern`; por defecto `REQ-<n>.<m>`) o ser un identificador provisional válido; se compara tal cual, sin normalizar. Un ID inválido se rechaza con el patrón y la continuación antes de ejecutar git. Consultar por el provisional o por el definitivo de una asignación da el mismo resultado: la equivalencia sale de la traza (`ids.yaml` y `## Identificadores asignados`).
* **IDs heredados.** Si el proyecto tiene `openspec/id-map.yaml`, un ID antiguo `REQ-n.m` que figura en el mapa también es válido: la consulta responde con todos los IDs nuevos que lo sustituyen y con las citas del ID antiguo en los cambios archivados. Un ID antiguo con más de un ID nuevo (el número solo es único dentro de una capacidad) emite el aviso `legacy_ambiguous` y resuelve todos; consulta por el ID nuevo para acotar. Un ID antiguo que no está en el mapa se rechaza como cualquier ID inválido, y un mapa inválido falla con un error tipado (`id_map_unreadable`, `id_map_malformed`, `id_map_schema_unknown` o `id_map_invariant`) antes de ejecutar git. Sin mapa, el comportamiento es el de siempre y no hay aviso.
* **Roles.** `created`, `modified`, `removed`, `renamed` (por la sección de la delta; en `RENAMED`, el nombre antiguo y el nuevo) y `covered` (línea `Cubre:` de `tasks*.md`, con su fichero y línea). Un mismo cambio con varios roles da un incremento por rol. Los cambios activos (sin archivar) no cuentan.
* **Tipos.** Un cambio SDD es `bug` si su propuesta tiene `## Informe de bug` o `## Impacto en la spec`; si no, `increment`. Un documento ODD es `bug` con la línea `Tipo: bug`. Limitación: un bug cuyo requisito estaba mal especificado (con delta y sin ninguna de esas secciones) sale como `increment`.
* **Commit de integración.** En SDD, el de código (el que trae `tasks*.md` y `verify-report.md`) o, sin él, el de archivado, anclado por la carpeta archivada. En ODD, el primer commit de la línea `--first-parent` que trae el documento: no es necesariamente el que añadió su `## Spec viva`. Funciona con merge, squash y rebase. Un incremento sin commit encontrado se informa con `found: false`, nunca como error; un documento ODD que la línea no contiene se omite con una advertencia.
* **Qué se lee.** Los ficheros se leen del árbol de trabajo y el anclaje usa la rama de integración (`--integration-branch`, la de `axiom.yaml` o `main`): lo archivado o los documentos ausentes del árbol de trabajo no aparecen, y ejecutarlo desde un worktree de feature da `found: false` u omisión. Si la rama no existe, el error nombra la rama y el repositorio y propone `--integration-branch`; nunca se ejecuta `fetch`. En un multirepo, cada ruta se ancla con la raíz git del repositorio que la contiene y es relativa a ella.
* **Tolerancia.** Un documento ODD que no cumple el formato de feature se busca por su texto con la advertencia `odd_unparseable` y la consulta termina con código `0`; una mención solo en prosa da `unclassified_mention` sin incremento. Los nombres fuera del juego seguro se omiten con `unsafe_name`.
* **JSON `axiom.trace/v1`.** `schema`, `id`, `resolvedIds`, `integrationBranch`, `increments` (`lane`, `name`, `path`, `type`, `role`, `ids`, `capabilities`, `tasks`, `integrationCommit`, `archiveCommit` y `assignments`) y `warnings`; las listas nunca son `null` y la salida es reproducible byte a byte. Con `--json`, stdout lleva solo el documento: los errores van siempre por stderr como texto. El texto sin `--json` no es un contrato estable.

`axiom sdd trace` no cambia: sigue derivando la traza de un cambio y no responde por un requisito.

---

## 9. Flujo Dual de Desarrollo: ODD Cotidiano vs. SDD Formal

Axiom respeta la naturaleza del trabajo de ingeniería ofreciendo dos carriles complementarios:

El carril por el que el agente aborda el trabajo sustancial lo fija el bloque `workflow:` de `axiom.yaml` (`odd`, `sdd` o `ask`; por defecto `sdd`): véase [Carril de Trabajo (`workflow:`)](#carril-de-trabajo-workflow). ODD no tiene paradas propias; las paradas con tres salidas pertenecen a las compuertas de SDD.

### A. Carril Cotidiano: ODD (Organic-Driven Development)
Para el 90% del trabajo diario: tareas concretas, correcciones de errores y refactorizaciones sin burocracia de fases:
* **Documento vivo:** el agente crea `odd/tasks/<nombre>.md` y lo mantiene tarea a tarea; no existe un verbo `axiom` para crearlo, consultarlo ni promoverlo (los retiró INC-20).
* **Seguimiento:** la pestaña **ODD** en `axiom ui`.
* **Promoción:** si una tarea ODD crece y requiere arquitectura formal, se pide el carril SDD y se abre un cambio con su propuesta.
* **Spec viva (`## Spec viva`):** si el trabajo cambia el comportamiento, el documento lleva una sección `## Spec viva` con un subapartado `### Capacidad: <dominio>` por capacidad afectada y, en cada uno, un único bloque de código vallado `openspec` con la delta (`## ADDED Requirements`, `## MODIFIED Requirements`, `## REMOVED Requirements` o `## RENAMED Requirements`, con `### Requirement:` y `#### Scenario:`). Un requisito ADDED lleva en el título un identificador provisional `(prov:<serie>:<ordinal>)` en lugar de un número elegido a mano: `(prov:30:1)` se une a la serie existente `30` y `(prov:a:1)` abre una serie nueva con la etiqueta `a` (solo con patrones que tienen `<n>`). El ordinal solo distingue provisionales de una misma serie dentro del documento; el número lo asigna la integración, en orden de aparición. Un identificador definitivo elegido a mano en un ADDED sigue siendo válido y se comprueba contra colisiones como siempre. El provisional solo vale en ADDED; MODIFIED, REMOVED y RENAMED citan el identificador definitivo existente.
* **Integración:** en la rama de la feature, antes de cerrarla:
  ```bash
  axiom archive integrate --odd <feature>
  ```
  Valida y compone todas las capacidades antes de escribir ninguna (todo o nada), asigna el siguiente número libre de cada serie a cada provisional y lo reescribe en el documento ODD (la valla `openspec` de `## Spec viva` y las líneas `Cubre:`) dentro del mismo conjunto atómico, escribe `openspec/specs/` y deja el mapa en una sección `## Identificadores asignados` del propio documento. No crea artefactos SDD. Es idempotente: repetirla sobre un documento ya integrado no cambia nada, y tras un rebase en el que otra rama ocupó el número, reasigna el siguiente libre y lo informa como `previous`. Con `--json` emite el informe `axiom.odd-integration/v1`. Un identificador definitivo ya usado en la spec viva o en el cambio de otra persona se rechaza con el siguiente libre de su serie.
* **Vista previa sin escribir:** `axiom archive integrate --odd <feature> --check` recorre la misma validación, la clasificación y la composición en memoria, sin escribir nada, y emite en JSON los `requirements` (`modifies` y `creates`) y las `assignments` con su estado (`assigned`, `kept` o `reassigned`). Es el equivalente ODD de `requirements` de `axiom sdd status --json`.
* **Impacto de los bugs (`## Impacto en la spec`):** un documento con la línea `Tipo: bug` debe declarar su impacto: una sección `## Spec viva` con delta o una sección `## Impacto en la spec` con la línea exacta `Sin impacto en la spec` y una línea `Motivo: <una línea>`. Sin ninguna de las dos, `axiom archive integrate --odd` se niega. Sin `Tipo:` o con `Tipo: incremento` (el valor por defecto) la sección no es obligatoria.
* **Contexto técnico:** con `technical_context:` en `axiom.yaml`, la integración se niega si la rama modifica rutas del modo `reference` y te informa de las rutas `maintained` que tocó, que debes actualizar en la misma unidad de trabajo.

### B. Carril Formal: SDD (Spec-Driven Development)
Para cambios estructurales profundos, refactorizaciones de arquitectura o requerimientos críticos:
```
[ sdd-explore ] ➔ [ sdd-propose ] ➔ [ sdd-spec ] ➔ [ sdd-design ] ➔ [ sdd-tasks ] ➔ [ sdd-apply ] ➔ [ sdd-verify ] ➔ [ sdd-archive ]
```
* **Determinación Temprana y Sello (`kickoff`):** Antes de crear la propuesta, `axiom sdd kickoff seal` fija de forma inmutable la modalidad de avance (continua o con paradas) y el roster de roles. `--docs-publication auto` (solo con `--execution-style continuous`, nunca inferido) autoriza además publicar los documentos sin preguntar al terminar `spec` y `design`, al cerrar `tasks` y tras archivar (`docs_publication: auto` en `kickoff.yaml`); sin él, un cambio continuo ofrece esas órdenes y espera. La política de relevos (`handoff_policy`, `--handoff-policy`) está deprecada: el flag se acepta y se ignora, y los kickoffs nuevos escriben `handoff_policy: none` solo como valor de compatibilidad con versiones anteriores. **`continuous` solo se sella con el rol único `fullstack`:** `seal --execution-style continuous` (o `--from-session-pace auto`, que deriva `continuous`) con cualquier otro roster se rechaza antes de escribir nada, y su mensaje nombra las dos salidas: sellar con `--execution-style checkpointed` o quitar las banderas `--role`. La regla es de sellado: un `kickoff.yaml` ya existente con `continuous` y varios roles se sigue leyendo, y el retro-sello `seal --infer` queda exento. Consecuencia deliberada: repetir `seal` con `continuous` y roles especializados sobre un cambio ya sellado así también se rechaza (antes respondía «Kickoff ya estaba sellado»); el kickoff en disco no se toca y se consulta con `axiom sdd kickoff show`. **Cambios solo de spec en `multirepo`:** un cambio que no toca ningún repositorio de código (por ejemplo, una adopción por áreas) se sella con el rol reservado `spec-only` (`--role spec-only`), siempre como único rol: el plan de ramas y la instantánea del kickoff solo llevan el repositorio de specs, y el plan y el informe son `tasks.md` y `verify-report.md`, como con `fullstack`. Fuera de `multirepo` se rechaza. **Cambios convertidos al retomarlos:** un cambio que sale de un incremento, bug o documento legado se sella con `--legacy-ref <ref>` (texto libre de una línea, también con `--infer`): queda como `legacy_ref` en `kickoff.yaml`, `kickoff show` y `sdd status` lo proyectan como `legacyRef`, y el sellado avisa de marcar el original como migrado a `openspec/changes/<cambio>` (`notices` en `--json`) para no mantener dos fuentes de estado. No hay importador por lotes: cada cambio se convierte cuando se retoma.
* **Revisión Independiente (opcional e informativa):** Tras el pre-vuelo, el orquestador recoge en una interacción propia (no es un cuarto grupo del pre-vuelo) la preferencia de la sesión: `after_apply` (`verify`, `verify-judgment` o `none`) y `coverage` (`yes` o `no`). No se guarda en `kickoff.yaml` ni en `gates.yaml`. Con ella, al concluir el `apply` de cada rol se lanza un `verify` acotado al diff de ese rol (informe `verify-report[.<rol>].md` con la sección «Cumplimiento técnico» y la línea final `**Estado:** limpio` o `**Estado:** no limpio — <motivo>`); con `verify-judgment` y un verify limpio, un juicio de dos jueces ciegos sobre ese diff, con arreglos acotados a las raíces de edición autorizadas (`review-ledger[.<rol>].md`); y, con `coverage: yes`, una revisión de cobertura tras `spec` y tras `design` (`coverage-review.spec.md` y `coverage-review.design.md`). Ninguna bloquea una fase, una compuerta ni el archivado, no cambia `nextRecommended` ni los digests. En `continuous` se aplican sin detener el flujo y se resumen al final; en `checkpointed` se presentan en la parada correspondiente. Sin la preferencia (orquestador anterior), no se lanza nada por iniciativa propia en `continuous` y se ofrece la elección en la parada en `checkpointed`; una petición explícita se atiende siempre.
* **Compuertas de Bloque Formales:** En modalidad con paradas, cada hito (`spec`, `design`, `tasks` y el `role-apply` de cada rol) es una parada con tres salidas, y `axiom sdd gate record` es el único modo de registrar la decisión:
  ```bash
  # 1. Iterar: sigues trabajando sobre el artefacto y la parada se vuelve a presentar
  axiom sdd gate record --gate spec|design|tasks|role-apply:<rol> --decision rejected --reason "<motivo>"
  # 2. Aprobar, publicar y parar: cede la fase siguiente a otra persona y se publican los documentos (solo con almacén openspec o hybrid)
  axiom sdd gate record --gate spec|design|tasks|role-apply:<rol> --decision approved --hand-off [--reason "<motivo>"]
  # 3. Aprobar, publicar y seguir: se publican los documentos y el orquestador continúa con la fase siguiente (con almacén engram o none no se publica nada)
  axiom sdd gate record --gate spec|design|tasks|role-apply:<rol> --decision approved [--reason "<motivo>"]
  ```
  `gate record` solo registra: no comprueba qué está confirmado (tampoco el trabajo de un rol), no ejecuta git y, tras escribir `gates.yaml`, devuelve en `--json` la orden `publish.invocation` (`axiom sdd publish --cwd <ruta> --change <cambio> --branch <rama>`, atada a la rama con `--branch`) con el `prTarget` informativo, o `publishUnavailable` si el destino no se puede calcular. La salida 2 añade la marca de cesión y la reanudación (`git fetch origin` y `axiom branch ensure`), sin exigir una PR fusionada. La pregunta tipada de la parada (`gateQuestion`) nombra el remoto y la rama (`publication`) antes de decidir. Una publicación rechazada no deshace la aprobación ya registrada: se informa con su código y su continuación. `axiom sdd status` muestra la cesión (`handedOff`, `handedOffTo`) sin bloquear ninguna fase. La compuerta `integration` conserva sus dos salidas (aprobar con evidencia o rechazar).
  Una aprobación solo se registra sobre una compuerta abierta, con el mismo criterio con que `axiom sdd status` la proyecta: `spec`, `design` y `tasks` cuando existe su artefacto; `role-apply:<rol>` cuando el fichero de tareas del rol existe y no le quedan tareas pendientes; `integration` cuando todos los roles `blocking` tienen su `role-apply` aprobado o existe `verify-report.md` (en un cambio ISO, solo con `verify-report.md`, porque ahí el verify es obligatorio). Fuera de ISO el verify sigue siendo opcional: sin él, la parada `integration` aparece en cuanto se aprueba el último rol `blocking` y `axiom sdd status` la ofrece con `await-gate`. Si no está abierta, `gate record` se niega con `gate_not_open`, dice qué falta y no escribe nada: una aprobación es terminal y, registrada antes de tiempo, contaría sola sobre un artefacto distinto del revisado. Un rechazo se admite siempre. La barrera de archivo (`axiom role status`, `axiom role barrier` y la vista de roles del panel) no lee las compuertas: un rol `blocking` con su `role-apply` aprobado sigue bloqueándola mientras su informe de verify no tenga veredicto `pass` (una línea `verdict: pass` o `**Estado:** limpio`), aunque fuera de ISO `integration` ya esté abierta.
  Una aprobación es terminal (decisión D-08): la compuerta sigue `approved` aunque su artefacto cambie después, porque avanzar implica cambiar artefactos (`sdd-apply` marca las casillas del fichero de tareas). Editar un fichero de tareas ya aprobado no reabre `tasks`, desmarcar y volver a marcar una tarea tras aprobar `role-apply` no anula la aprobación, y un registro posterior, sea aprobación o rechazo, tampoco la cambia. Solo un rechazo se reabre por digest: cuando cambia el artefacto que juzgó, la compuerta vuelve a `pending`. No hay verbo para reabrir una compuerta aprobada; si un artefacto aprobado necesita otra revisión, se revisa fuera de la compuerta. Con un roster sin ningún rol `blocking` (todos `deferred` u `optional`, algo que solo cabe en un `multirepo`), ningún `role-apply` abre `integration`: la compuerta solo se abre con `verify-report.md`, también fuera de ISO.
  Con `technical_context.maintained` declarado y sin `context-impact.md`, mientras la parada abierta es `design`, `axiom sdd status` lo avisa en `notes` con la ruta del delta, y `gate record --gate design --decision approved` registra la aprobación con un aviso equivalente. Ninguno de los dos bloquea ni cambia la ruta; el archivo sí exige el delta (RF-CTX-11).
  Las mismas decisiones se pueden tomar desde el detalle del incremento en `axiom ui`, con el mismo núcleo, el aviso de operación remota antes de publicar y reintento si la aprobación queda sin publicar; los agentes siguen usando solo `axiom sdd gate record`. Detalle en [usage.md](usage.md#decidir-las-puertas-desde-el-dashboard).
* **Publicación de los documentos (`axiom sdd publish`):** `axiom sdd publish --change <nombre> [--archive] [--branch <rama>] [--include-change <otro>]... [--json]` confirma solo las rutas de documentación del cambio (su carpeta en `openspec/changes/<nombre>/`, `openspec/specs/` y las rutas de `technical_context.maintained` y de `sdd.legacy_sources` declaradas en `axiom.yaml`, de modo que el marcado del original como migrado sube con el cambio; nunca `reference` ni `odd/tasks/`) y sube solo la rama del cambio a `origin` con `refs/heads/<rama>:refs/heads/<rama>`, sin forzar y sin saltarse hooks. No consulta compuertas: publica los documentos tal como están, aprobados o no; la aprobación la registra `axiom sdd gate record`. El commit usa `git commit --only` sobre esas rutas: el código preparado sigue preparado y el no preparado, intacto. No hace `fetch`, no sube código ni abre PR: si la rama tiene commits de código sin subir, los informa (`code_commits_unpublished`) y los sube la persona. Los commits sin subir con documentos de otro cambio (`openspec/changes/<otro>/` o su carpeta archivada) no son código ni de este cambio: se niega antes de confirmar nada (`foreign_docs_unpublished`), propone repetir la orden con `--include-change <otro>` o publicar antes ese cambio con su `axiom sdd publish --change <otro>`, y nunca propone subir la rama a mano. Con `--include-change <otro>` (repetible), la persona decide publicar los dos juntos: los commits ya confirmados de `<otro>` suben en el mismo push que los de este cambio y la salida los lista (`includedChanges` en `--json`); los documentos sin confirmar de `<otro>` no se confirman, un commit de `<otro>` que toca código sigue siendo código y los de un cambio que la bandera no nombra siguen negando la publicación. Es la salida cuando dos cambios con commits de documentos sin subir, mezclados en la misma rama, se niegan el uno al otro. Los de `axiom.yaml` no son documento de ningún cambio: si la rama no tiene documentos de otro cambio sin subir, suben con esta publicación y la salida lo avisa (`config_commits_included`, en `warnings`); si los tiene, subirán con la publicación de ese otro cambio. Un commit de `axiom.yaml` que toca también código sigue siendo código. En el repositorio de specs de un `multirepo` sube su rama de integración; en un monorepo o en un repositorio de código nunca sube `main` (`integration_branch`). Con `--archive` publica la rama de archivado, que sin el flag es `wrong_branch`. La salida es 0 con `published` y `up_to_date`, y 1 con una negativa tipada; `--json` escribe `axiom.sdd-publish/v1` también cuando se rechaza. Solo existe con el almacén `openspec` o `hybrid` (`store_without_files` con `engram` o `none`). Lo encadena el orquestador tras cada aprobación de una parada (véase «Compuertas de Bloque Formales») y, en continuo con `docs_publication: auto`, al terminar `spec` y `design`, al cerrar `tasks` y tras archivar con `--archive`. Nota para otros proyectos: el push de la rama puede disparar su CI, que queda fuera del control de Axiom.
  En un `multirepo`, cada ruta de código de `tasks.md` y `tasks.<rol>.md` empieza por el nombre del repositorio declarado en `axiom.yaml` (por ejemplo `web-app/src/app.ts`), y `axiom sdd status` la resuelve en el worktree del rol. Si las tareas nombran rutas con `..` o absolutas, también marcadas `(read-only)`, `axiom sdd status` bloquea apply con `blocked(task_path_not_portable)` y `axiom sdd publish` se niega sin escribir nada (`task_paths_not_portable`): dependen de dónde está cada carpeta en una máquina y no deben llegar a la spec del equipo.
* **Verificación Formal y Precondición de Integración:**
  1. `verify` valida el código mediante tests automatizados y genera `verify-report.md`. En un cambio ISO es obligatorio: escribe la `## Matriz de verificación` y el archivado se bloquea hasta que sea válida y con éxito (véase «Modo ISO y Perfil de Bug»).
  2. **`archive` no procede inmediatamente tras verificar:** exige registrar previamente evidencia formal de integración o despliegue en la compuerta de integración:
     ```bash
     axiom sdd gate record --gate integration --decision approved --evidence-kind pr_merged|deployment|attestation [--commit <sha>] [--base-ref <rama>] [--evidence "<texto>"]
     ```
     `pr_merged` lleva `--commit` y, si la rama base no es la de integración, `--base-ref`, y solo ella: con otra clase, o sin `--evidence-kind`, `--commit` y `--base-ref` se rechazan (los commits van en `--evidence`). `attestation` lleva `--evidence` con lo que se comprobó y `deployment`, `--evidence` con el entorno o la URL del despliegue; con `pr_merged` `--evidence` se rechaza, porque su referencia es el commit.
  3. Cumplida la compuerta, `axiom sdd archive-integrate` asigna los números de los provisionales y consolida las especificaciones en `openspec/specs/` y el cambio se congela en `openspec/changes/archive/`.
* **Filtro Dinámico de Roles en Web UI:** En `axiom ui` (pestaña Tareas / SDD), un selector dinámico permite filtrar las tareas activas según el rol asignado (`core`, `frontend`, `qa`, `fullstack`).

---

## 10. Relevos Estructurados entre Roles y Fases (Handoffs)

El documento **`handoff.md`** es una utilidad general de Axiom para dejar por escrito un traspaso de contexto entre roles o fases (por ejemplo `core`, `frontend`, `qa`) cuando no quieres que dependa de mensajes informales en un chat. **No es un paso del flujo SDD**: el flujo SDD no lo escribe, no lo exige y no lo consulta. La cesión de una fase a otra persona se hace con la salida 2 de las paradas (véase «Compuertas de Bloque Formales»), que la registra en `gates.yaml`, y `verify` en un cambio multirrol se habilita cuando están aprobados los `role-apply` de todos los roles `blocking` (un rol `deferred` u `optional` pendiente no lo bloquea y se nombra en una nota). Los `handoff.md` que generaron versiones anteriores siguen siendo legibles con `axiom handoff`.

### Estructura Canónica del Relevo (`handoff.md`)
Cada relevo se redacta en castellano peninsular y se divide en 5 secciones obligatorias y un Frontmatter YAML con metadatos:

```markdown
---
change: "inc-05-mi-funcionalidad"
from_phase: "design"
to_phase: "tasks"
from_role: "core"
to_role: "qa"
timestamp: 2026-09-23T20:00:00Z
status: "ready" # 'ready', 'blocked' o 'needs_clarification'
---

## 1. Resumen Ejecutivo
Síntesis clara de los objetivos completados y el estado actual del incremento.

## 2. Artefactos Modificados y Creados
Rutas exactas a los archivos de especificación, diseño, código fuente o pruebas generadas.

## 3. Decisiones Técnicas y Acuerdos
Compromisos de arquitectura adoptados, patrones empleados y dependencias establecidas.

## 4. Riesgos, Bloqueos y Preguntas Abiertas
Puntos de fricción, dependencias pendientes de terceros o dudas que requieren respuesta.

## 5. Instrucciones Directas para el Siguiente Rol
Órdenes claras, secuenciales y accionables para el agente o ingeniero que toma el relevo.
```

### Comandos de Relevo (CLI)

1. **Crear una plantilla de relevo validada:**
   ```bash
   axiom handoff create --change <slug-cambio> --from <rol-emisor> --to <rol-receptor> --from-phase <fase-origen> --to-phase <fase-destino>
   ```
2. **Consultar el relevo activo de un cambio:**
   ```bash
   axiom handoff show --change <slug-cambio>
   ```
3. **Validar la consistencia y reglas de transición:**
   ```bash
   axiom handoff validate --change <slug-cambio>
   ```

### Réplica en Memoria Persistente (Engram MCP) y Web UI
* **Espejo Automático:** Al crearse o actualizarse un relevo, Axiom lo replica en Engram bajo el tópico `sdd/<slug-cambio>/handoff`. El nuevo agente que asuma el trabajo consulta su memoria antes de re-leer ficheros innecesarios.
* **Superficie Visual:** En `axiom ui`, la pestaña **Relevos / Handoffs** permite inspeccionar gráficamente la cadena de relevos, los roles involucrados y su estado de bloqueo.

---

## 11. Mantenimiento, Actualizaciones y Sincronización

### Actualizar Axiom en tu Máquina

1. **Mediante el comando `upgrade` (recomendado):**
   ```bash
   # Utilizando el canal beta/nightly (apuntando a main):
   AXIOM_CHANNEL=beta axiom upgrade

   # O canal estable:
   axiom upgrade

   # Volver a una versión concreta, también anterior (ver docs/versionado.md):
   axiom upgrade --to v3.10.0
   ```

### Sincronizar Agentes en el Repositorio Local (Workspace-Scoped)
En Axiom, la sincronización se acota por defecto al ámbito del proyecto (`--scope workspace` es el valor predeterminado) para aislar configuraciones y evitar colisiones:

```bash
axiom sync --scope=workspace
```

Este comando asegura que los prompts, agentes locales (`opencode.json`) y herramientas del proyecto reflejen las últimas directivas sin tocar tu configuración global de usuario en `~/.config/opencode/`. Usa la raíz del proyecto aunque lo lances desde una subcarpeta y actualiza el estado de `<raíz>/.axiom/state.json`.

### CodeGraph en Uso Directo

Los agentes consultan el código con CodeGraph directamente: por su MCP, que Axiom registra cuando eliges CodeGraph al instalar (no se instala por defecto), y por su CLI (`codegraph explore "<consulta>"`). Axiom no tiene comandos ni panel propios de análisis semántico. Para preparar o refrescar el índice de un proyecto, usa la CLI de CodeGraph en su raíz: `codegraph init` la primera vez y `codegraph index` después de refactorizaciones mayores.

El índice es `.codegraph/codegraph.db`, es local de cada máquina y no se versiona. La carpeta `.codegraph/` sola no es un índice: si falta ese fichero, hay que inicializar.

Si tu repositorio versiona `.codegraph/.gitignore`, usa el formato actual de CodeGraph:

```gitignore
# CodeGraph data files — local to each machine, not for committing.
# Ignore everything in .codegraph/ except this file itself, so transient
# files (the database, daemon.pid, sockets, logs) never show up in git.
*
!.gitignore
```

CodeGraph (comprobado en la 1.6.7) sustituye el formato antiguo que él mismo generaba, sin la línea `*`, al inicializar y al abrir el índice. Por eso `axiom codegraph init` puede dejar ese fichero modificado en `git status`. No es un error: confirma el cambio en un commit una vez y no se repetirá. Los demás ficheros de `.codegraph/` que ya estén versionados, como `config.json`, siguen en git.

### Automatización Post-Archivado y Scripts de Soporte

Para acelerar el flujo tras finalizar un incremento o generar una release:

1. **Actualización local tras archivar un incremento (`scripts/post-archive-sync.ps1`):**  
   Tras mergear y archivar un cambio en `main`, este script avanza en rápido la rama `main` del checkout principal (sin cambiar de rama) y ejecuta en él `axiom sync --scope=workspace`. Se puede lanzar desde el checkout principal o desde un worktree. No compila: el `axiom` del `PATH` se actualiza con el instalador de una release.
2. **Lanzamiento de Release Oficial (`scripts/release-milestone.ps1`):**  
   Cuando un incremento represente un hito mayor consolidado, se ejecuta pasando el número de versión (ej. `./scripts/release-milestone.ps1 -Version v0.2.0`). El script valida que el repositorio esté limpio, genera el tag anotado en Git y hace `push` hacia GitHub, disparando el flujo automatizado de GoReleaser sin intervención manual.

---

*Axiom — Rigor de Arquitectura, Determinismo y Memoria para Agentes de Software.*
