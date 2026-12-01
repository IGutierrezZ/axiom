# ODD: Reintegrar Kiro (IDE y CLI) como un solo agente (kiro)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/kiro.md`. Espejo Engram: `odd/kiro/tasks`.
> Rama: `feat/kiro` · worktree `C:\repos\axiom-wt\kiro\axiom`, desde `origin/main` `646690580`.

## Objetivo

Que Axiom vuelva a dar soporte a Kiro, ahora como **un solo agente `kiro`** que cubre Kiro IDE (1.0+) y Kiro CLI (V3+). Tiene que funcionar en ámbito global y en ámbito workspace, con instalación, sincronización, desinstalación, doctor y documentación.

## Problema y porqué

C-08-d (`odd/tasks/retirar-agentes.md`, PR #310, 2026-11-25) retiró Kiro IDE (`kiro-ide`) porque no se usaba. La empresa va a adoptar Kiro, así que tiene que volver a ser un agente disponible.

## Decisiones

- **Un solo agente `kiro` (usuario, 2026-12-01).** Según la documentación oficial (kiro.dev, nov. 2026), Kiro IDE y Kiro CLI leen las mismas rutas de `~/.kiro/` y de `<proyecto>/.kiro/`, y con los mismos formatos:
  - `steering/`;
  - `agents/*.md|*.json`;
  - `settings/mcp.json`;
  - `skills/<nombre>/SKILL.md`;
  - `hooks/*.json` (`version: v1`).

  Dos agentes escribirían dos veces los mismos ficheros, y desinstalar uno borraría lo del otro. Lo que solo tiene el CLI (`.kiro/prompts/`, `.agents/skills/` desde 3.7.1, hooks globales en `~/.kiro/hooks/`) es un detalle dentro de este agente.
- **Identificador nuevo `kiro`.** Un `state.json` con el antiguo `kiro-ide` sigue ignorándose con un aviso (lector tolerante de C-08-d). No se migra.
- **Reescribir sobre HEAD, sin `git revert` ni `git checkout` del commit `53115740f`.**
  - Revertirlo traería maquinaria que no queremos: selector de modelos, `KiroModelAssignments`, `StrategySteeringFile`, `SkillRegistryHookPath`, `{{AXIOM_SKILLS_DIR_WIN}}` y los marcadores `GENTLE_AI_*`.
  - Toca unos 40 ficheros compartidos que han cambiado mucho desde entonces.
  - Kiro ha cambiado sus formatos: los agentes en `.md` con `permissions` sustituyen a `allowedTools`/`toolsSettings`, y los hooks son JSON `v1`.
  - Patrón: **Cursor** (mismas capacidades: `FileSubAgents`, `Skills`, `SystemPrompt` y `MCP`).
  - Lista de sitios a tocar: el alta de Copilot CLI (`a29b473b2`) y la de Trae (`b03c86873`).
  - Del commit viejo solo se consultan datos propios de Kiro: rutas y particularidades de Windows.
- **Solo cosas de Kiro.** No se arrastra ningún cambio ajeno. Una pieza compartida que el commit viejo creó solo para Kiro se resuelve con el mecanismo genérico actual o se crea nueva y mínima.
- **Sin selector ni alias de modelos.** Los subagentes no fijan `model` y usan el modelo activo de Kiro. Tampoco se añade estado por agente.
- **Versiones mínimas: Kiro IDE 1.0 y Kiro CLI V3.** Sin campos legados (`allowedTools`, `toolsSettings`, `toolAliases`, `keyboardShortcut`). Los perfiles viejos de la persona los migra `/upgrade-agent` de Kiro, no Axiom.
- **Hooks portables.** Solo eventos comunes a IDE y CLI: Prompt Submit, Session Start, Agent Stop, Pre/Post Tool Use, File * y Compaction.

## Fuentes (kiro.dev, consultadas el 2026-12-01)

- Steering: https://kiro.dev/docs/steering/
- Agentes: https://kiro.dev/docs/custom-agents/ y https://kiro.dev/docs/custom-agents/configuration-reference/
- MCP: https://kiro.dev/docs/mcp/configuration/
- Skills: https://kiro.dev/docs/skills/
- Hooks: https://kiro.dev/docs/hooks/ y https://kiro.dev/docs/hooks/types/
- Instalación: https://kiro.dev/docs/getting-started/installation/

Huecos de evidencia que hay que cerrar antes de la tarea que los usa:
- ruta del binario de Kiro IDE en cada sistema operativo y cómo se instala Kiro CLI en Windows (T1, T7);
- mecánica de la herramienta `subagent` (T3);
- si el IDE lee `.kiro/prompts/` (T7).

## Alcance autorizado

- **Registro:**
  - `internal/model` (`AgentID`, `IsKnownAgentID`);
  - `internal/catalog`;
  - `internal/agents/factory.go`;
  - `internal/agents/capabilitymanifest`;
  - el paquete nuevo `internal/agents/kiro`;
  - `cli/validate.go`, `cli/doctor.go`, `cli/workspace_agents.go`;
  - `system/config_scan.go`;
  - `semantic/detector.go`;
  - `dashboard`.
- **Componentes:**
  - `sdd` (orquestador, subagentes, skills, hook de skill-registry);
  - `persona`, `permissions`, `engram`, `mcp`;
  - `communitytool` (CodeGraph);
  - `uninstall`;
  - `skillregistry` y `PROJECT_MARKERS` de los plugins `skill-registry.ts`;
  - `installcmd` (solo `kiro-cli`).
- **Assets:** `internal/assets/kiro/**` nuevos.
- **Pruebas y goldens:** goldens de Kiro nuevos y pruebas que fijan el número de agentes.
- **Documentación y especificación:** docs (`docs/kiro.md`, `docs/agents.md`, `README.md` y las que enumeran agentes) y las specs vivas que enumeran agentes o plantillas.

Fuera de alcance:
- los demás agentes y cualquier refactor de código compartido que Kiro no necesite;
- el selector de modelos;
- el soporte de Kiro CLI 1.x/2.x;
- *powers* de Kiro;
- migrar `kiro-ide` en el estado.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y el usuario no ha elegido otra cosa. Comprobaciones: `go vet` y `go test` de los paquetes tocados, con `-run` cuando el paquete es grande (`cli`). Nada de baterías completas en local ni de binarios sueltos de `axiom`. La batería completa la ejecuta la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 2.500–3.500 líneas, con pruebas y goldens.

## Tareas

- [x] T1 · **Registro y adaptador `kiro`.**
  - `AgentKiro` en `model`, catálogo, factoría y manifiesto de capacidades (como Cursor).
  - Adaptador nuevo con:
    - rutas de `~/.kiro` (instrucciones, agentes, skills, `settings/mcp.json`, hooks);
    - detección por `~/.kiro`, por el binario `kiro-cli` o por el IDE;
    - `validate`, `config_scan`, `doctor` (binario `kiro-cli`) y `semantic`.
  - Pruebas del adaptador y recuentos de agentes.
- [x] T2 · **Instrucciones y orquestador.**
  - `internal/assets/kiro/sdd-orchestrator.md` con los marcadores `{{AXIOM_SDD_SECTION:…}}` actuales.
  - Personas.
  - Entrega del prompt: global en `~/.kiro/steering/axiom.md` con `inclusion: always`, reutilizando el *front matter* de steering si sigue sirviendo o con un caso mínimo nuevo. En workspace, decidir entre `AGENTS.md` (Kiro lo lee siempre) y `.kiro/steering/axiom.md`, sin duplicar instrucciones.
  - Goldens.
- [x] T3 · **Subagentes y skills.**
  - `.kiro/agents/sdd-*.md` y `jd-*.md` con `permissions`: los jueces de Judgment Day, de solo lectura.
  - `tools` con `@engram` y `@codegraph` donde corresponda.
  - Sin `model`.
  - Skills en `.kiro/skills/`.
  - Goldens.
- [x] T4 · **MCP y permisos.** Engram, Context7 y CodeGraph en `settings/mcp.json`, con la tabla de compatibilidad de CodeGraph y los permisos del agente.
- [x] T5 · **Hooks.**
  - Hook de skill-registry en `.kiro/hooks/axiom-skill-registry.json` (`version: v1`, evento portable) por el mecanismo genérico de hooks por fichero, si encaja.
  - Tiene que ser inerte fuera de proyectos Axiom (`odd/tasks/huella-usuario-workspace.md`).
  - Valorar en la misma tarea la guarda de rama (`axiom branch guard`) con Pre Tool Use.
- [x] T6 · **Workspace y desinstalación.**
  - Modo workspace: todo bajo `<proyecto>/.kiro/`, sin tocar `~/.kiro`, con pruebas como las de Cursor.
  - Copia de seguridad y verificación.
  - Desinstalación global y de workspace.
  - Directorios de `skillregistry` y `PROJECT_MARKERS`.
  - Dashboard.
- [x] T7 · **Lo propio de Kiro CLI.**
  - `installcmd` de `kiro-cli` (macOS, Linux y Windows si hay instalador documentado).
  - Decidir si los comandos de Axiom van en `.kiro/prompts/`.
  - Interacción con `.agents/skills/` compartido, sin duplicar skills.
- [x] T8 · **Docs, specs vivas y criterio.**
  - `docs/kiro.md` nuevo y las docs que enumeran agentes.
  - `## Spec viva` con las enumeraciones de agentes y plantillas.
  - `axiom archive integrate --odd kiro`.

Ruta de todas las tareas: inline. Cada tarea es una unidad pequeña sobre el patrón de Cursor; no hay unidades independientes de varios minutos con superficies disjuntas que justifiquen escritores en paralelo.

## Criterio de terminado

- `axiom install|sync --agent kiro` en los dos ámbitos deja en `~/.kiro` o en `<proyecto>/.kiro` lo que esperan Kiro IDE 1.0 y Kiro CLI V3. Lo cubren pruebas con el HOME aislado.
- En ámbito workspace no se escribe nada en `~/.kiro`.
- `axiom uninstall` retira lo que Axiom escribió, en los dos ámbitos.
- Ningún cambio fuera de lo que necesita Kiro. Los goldens de los demás agentes no cambian.
- `go vet ./...` limpio y `go test` de los paquetes tocados en verde.

## Spec viva

Recoge los activos que Axiom genera para Kiro y añade Kiro a las enumeraciones de las specs vivas que C-08-d había recortado al retirar `kiro-ide`. No cambia ningún requisito de los demás agentes.

### Capacidad: sdd-orchestrator-assets

```openspec
## ADDED Requirements

### Requirement: Activos SDD de Kiro para Kiro IDE y Kiro CLI (RF-ORQ-34)

El agente `kiro` DEBE cubrir con un único juego de activos Kiro IDE 1.0 o posterior y Kiro CLI V3 o posterior, que leen la misma configuración en `<raíz>/.kiro`, donde la raíz es la carpeta de usuario con `--scope global` y la del proyecto con `--scope workspace`. Axiom DEBE escribir el orquestador SDD genérico y la persona en `<raíz>/.kiro/steering/axiom.md` sin front matter, para que Kiro lo incluya siempre, y NO DEBE escribir el `AGENTS.md` del proyecto con ese fin. DEBE instalar en `<raíz>/.kiro/agents` un agente Markdown por cada fase SDD (`sdd-init`, `sdd-explore`, `sdd-propose`, `sdd-research`, `sdd-spec`, `sdd-design`, `sdd-tasks`, `sdd-apply`, `sdd-verify`, `sdd-archive`, `sdd-onboard`) y por cada rol de Judgment Day (`jd-judge-a`, `jd-judge-b`, `jd-fix-agent`), cuyo front matter declare `name`, `description`, una lista explícita `tools` sin `subagent`, `@builtin` ni `*`, e `includeMcpJson: true`, y NO declare `model` ni los campos de Kiro CLI 2.x (`allowedTools`, `toolsSettings`, `toolAliases`, `keyboardShortcut`). Con CodeGraph activo, cada agente DEBE recibir `"@codegraph"` una sola vez en su lista `tools`. Axiom DEBE instalar en `<raíz>/.kiro/hooks/axiom-skill-registry.json` un fichero propio con esquema `version: "v1"` y un único hook `SessionStart` que ejecute `axiom skill-registry refresh --quiet --no-gitignore --cwd .`, y la desinstalación DEBE retirarlo solo si su contenido es el que escribió Axiom.

#### Scenario: Instalación de Kiro en el proyecto

- **DADO** un proyecto sin carpeta `.kiro`
- **CUANDO** se ejecuta `axiom install --scope workspace --agent kiro`
- **ENTONCES** existen `.kiro/steering/axiom.md` sin front matter, los catorce agentes de `.kiro/agents`, las skills de `.kiro/skills` y `.kiro/hooks/axiom-skill-registry.json`
- **Y** `.kiro/settings/mcp.json` declara `engram` en `mcpServers`
- **Y** no se crea `AGENTS.md` ni cambia ningún fichero de la carpeta de usuario

#### Scenario: Una fase de Kiro no delega

- **DADO** los agentes de Kiro que instala Axiom
- **CUANDO** se inspecciona el front matter de cada uno
- **ENTONCES** su lista `tools` no contiene `subagent`, `@builtin` ni `*`
- **Y** no declara `model`

#### Scenario: Desinstalación con un hook editado

- **DADO** una instalación de Kiro cuyo `.kiro/hooks/axiom-skill-registry.json` editó la persona
- **CUANDO** se desinstala Kiro
- **ENTONCES** el fichero se conserva y la desinstalación avisa de ello
- **Y** los demás ficheros de `.kiro/hooks` no se tocan

## MODIFIED Requirements

### Requirement: Optional Research Lifecycle Parity Across Catalog Agents (RF-ORQ-15)

All source orchestrator templates MUST render equivalent optional research lifecycle guidance; mappings MAY be shared. Every AgentID returned by `catalog.AllAgents()` MUST render that guidance, including Pi/VS Code Copilot/Trae/Kiro using the generic runtime family.
(Previously: the generic runtime family listed Pi, VS Code Copilot and Trae; Kiro returns to the catalog as `kiro` and uses the generic template.)

#### Scenario: Catalog-derived parity test renders all agents

- GIVEN the current catalog's supported AgentIDs
- WHEN each ID is passed through the real orchestrator asset renderer
- THEN every rendered variant contains the optional research lifecycle guidance
- AND no rendered variant contains a `Review Execution Contract` section, its marker, `review/start(target)` or a refuter batch
- AND optional research guidance is rendered identically across the equivalent runtime families

### Requirement: Read-Only Judgment Day Judges (RF-ORQ-16)

Every Judgment Day judge (`jd-judge-a`, `jd-judge-b`) MUST be structurally read-only for its adapter. OpenCode overlays MUST explicitly disable write, edit, bash, and task for these roles; Claude/Cursor assets MUST use their equivalent read-only capability boundary; Kiro agents MUST omit the `write` and `shell` tools and MUST deny the `fs_write` and `shell` capabilities in their `permissions` rules.
(Previously: only Claude and Cursor assets were listed besides the OpenCode overlays.)

#### Scenario: Judge finishes

- GIVEN a Judgment Day judge receives its target
- WHEN its sweep completes
- THEN it returns structured findings and terminates
- AND it cannot modify files or launch another role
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

#### Scenario: Directorio de modelos en Pi
- **DADO** el adaptador de Pi
- **CUANDO** se resuelve la configuración de modelos
- **ENTONCES** la ruta de configuración apunta a `~/.pi/axiom/`

#### Scenario: Archivo de steering en Kiro
- **DADO** el adaptador de Kiro
- **CUANDO** se consulta la ruta del archivo de system prompt mediante `SystemPromptFile()`
- **ENTONCES** la ruta retornada es `~/.kiro/steering/axiom.md`
- **Y** el steering heredado `~/.kiro/steering/gentle-ai.md` figura en `LegacySystemPromptFiles()`
```

## Progreso

### T1 · Registro y adaptador `kiro`

- **Alta del agente.** `model.AgentKiro` (`"kiro"`) en `knownAgentIDs`, catálogo («Kiro», `~/.kiro`), factoría, manifiesto, `config_scan`, `validate` (detección por defecto) y `doctor` (`agentConfigDir`).
- **Adaptador nuevo `internal/agents/kiro`:**
  - Rutas bajo `<raíz>/.kiro`, que valen igual para `~` y para un proyecto: `steering/axiom.md` con `StrategyFileReplace` (sin front matter, Kiro lo incluye siempre), `skills/` y `settings/mcp.json` con `StrategyMCPConfigFile`.
  - Heredado `steering/gentle-ai.md` retirado por `LegacySystemPromptFiles`.
  - `SettingsPath` vacío: Kiro no tiene un `settings.json` en el que Axiom escriba; los permisos van en los agentes (T4).
- **Detección.** Kiro está instalado si encuentra en el PATH `kiro-cli` (Kiro CLI) o `kiro` (lanzador de Kiro IDE), o si existe `~/.kiro`. Lo de `kiro` como lanzador del IDE sale del adaptador antiguo; la documentación de kiro.dev no lo confirma, pero da igual porque `~/.kiro` basta para detectarlo.
- **Capacidades incrementales.** Cada tarea enciende lo suyo, para que ningún commit intermedio escriba algo a medias:
  - T1 declara `Skills`, `SystemPrompt` y `MCP`. Hasta T2 recibe el orquestador genérico, como Pi y Trae.
  - `FileSubAgents` llega en T3.
  - CodeGraph queda como `excludedCompatibility` hasta T4.
  - `InstallCommand` devuelve `AgentNotInstallableError` hasta T7.
- **Modo workspace.** `agentSupportsWorkspace` admite Kiro por defecto. Sin `WithWorkspace`, sus rutas cuelgan de la raíz del proyecto, como las de Claude Code. Lo comprueba T6.
- `semantic/detector.go`, que citaba el mapeo, ya no existe en HEAD: no hay nada que tocar.
- **Pruebas:**
  - `agents/kiro/adapter_test.go`: detección, rutas, estrategias e instalación.
  - Recuentos de agentes (11 → 12) en `agents`, `catalog`, `agentguidance` y `sdd`, y la tabla de detección de `cli`.
  - La prueba del dashboard que usaba `kiro` como agente desconocido pasa a `kiro-ide` (el retirado).
- **Evidencia:**
  - `gofmt` limpio y `go vet` limpio en los paquetes tocados.
  - `go test` ok en `agents/...`, `model`, `catalog`, `system`, `state`, `components/{communitytool,agentguidance,sdd,engram,mcp,persona,permissions,uninstall}`, `components` (goldens), `app`, `skillregistry` y `dashboard`.
  - En `cli`, con `-run` de detección, doctor, workspace y validación.
- Commit: `4e3e619e2`.

### T2 · Instrucciones y orquestador

- **Sin plantilla propia.** Kiro usa el orquestador genérico, igual que VS Code Copilot y Copilot CLI, y entra con ellos en la cohorte del preflight de sesión:
  - `usesFallbackSessionPreflight`;
  - la cláusula del almacén de artefactos;
  - la acción de `sdd-init`.

  Motivos: la plantilla de Cursor arrastra secciones copiadas que ya están en `_shared`, y una plantilla nueva sumaría deriva y una novena plantilla a los recuentos (`orchestratorTemplateCount` sigue en 8). El genérico ya sirve a un agente con subagentes por fichero (VS Code).
- **Personas.** Kiro recibe la genérica, como Cursor y VS Code. No se recuperan `persona-axiom.md` ni `persona-gentleman.md` del commit viejo.
- **Workspace: `.kiro/steering/axiom.md` y no `AGENTS.md`.**
  - Cada agente tiene su propio fichero en el proyecto (VS Code `.github/`, Gemini `.gemini/AXIOM.md`, Codex `.codex/config.toml`) y Axiom no escribe `AGENTS.md` en ámbito workspace.
  - El `AGENTS.md` del equipo, si existe, lo sigue leyendo Kiro sin que Axiom lo toque.
  - El steering sin front matter se incluye siempre.
- **Pruebas:**
  - Kiro se añade a las listas de la cohorte en `inject_test`, `orchestrator_composition_test`, `session_preflight_test` y `orchestrator_shared_sections_test`.
  - Golden nuevo `TestGoldenSDD_Kiro`: `sdd-kiro-steering.golden` y `sdd-kiro-skill-sdd-init.golden`. Es idéntico al de VS Code salvo su front matter, y la prueba exige que el steering no lleve front matter.
- **Evidencia:** `gofmt` limpio, `go vet` limpio, y `go test` ok en `components/sdd`, `components/persona`, `components/agentguidance`, `assets` y `components` (goldens; los de los demás agentes, sin cambios).

- Commit: `16ddaca5b`.

### T3 · Subagentes y skills

- **Hueco cerrado (kiro.dev, 2026-12-01):**
  - Cualquier agente de `.kiro/agents` se puede invocar como subagente, en el IDE y en el CLI (https://kiro.dev/docs/custom-agents/subagents/). Se le nombra por su `name`.
  - Quien delega necesita la herramienta `subagent`. El agente por defecto la tiene, y los agentes de fase no la llevan.
  - El formato `.md` lleva la configuración en el front matter y el prompt en el cuerpo. `permissions.rules` admite `capability` (`fs_write`, `shell`…), `match` y `effect` (`allow`/`ask`/`deny`), y `deny` gana siempre (https://kiro.dev/docs/custom-agents/configuration-reference/).
- **14 agentes nuevos en `internal/assets/kiro/agents/`**, generados a partir de los actuales: las 11 fases `sdd-*` con el cuerpo de las de Cursor, y `jd-judge-a`, `jd-judge-b` y `jd-fix-agent` con el de Claude, que es el único con jueces. El front matter es propio de Kiro:
  - `tools` explícito, sin `subagent`, `@builtin` ni `*`, para que una fase no delegue;
  - `includeMcpJson: true`, para que `@engram` vea el servidor de `settings/mcp.json`;
  - sin `model`: usa el modelo activo de Kiro;
  - sin los campos de CLI 2.x.
- **Permisos:**
  - Las fases que escriben llevan `["read", "write", "shell", "web", "@engram"]`.
  - Los jueces (`["read", "@engram"]`) y `sdd-research` (`["read", "web", "@engram"]`) son de solo lectura, con `deny` de `fs_write` y `shell` (RF-ORQ-16; `sdd-research` ya era `readonly` en Cursor).
- **Rutas de skills.** Se resuelven con `{{AXIOM_SKILLS_DIR}}`: `~/.kiro/skills` en global y `.kiro/skills` en workspace. No se recupera `{{AXIOM_SKILLS_DIR_WIN}}`. Riesgo pendiente de comprobar en un Windows real: que Kiro expanda `~` al leer el fichero.
- **Adaptador:** `FileSubAgents` encendido en el manifiesto, `SubAgentsDir` = `<raíz>/.kiro/agents` y `EmbeddedSubAgentsDir` = `kiro/agents`. `all:kiro` se añade al `go:embed`.
- **Skills.** Ya se instalaban en `.kiro/skills` desde T1: el golden de T2 comprueba las 11 de SDD.
- **Pruebas:**
  - `assets/kiro_agents_test.go` fija el esquema: campos obligatorios, campos prohibidos, solo lectura por agente y los 14 ficheros.
  - Goldens `sdd-kiro-agent-sdd-apply` y `sdd-kiro-agent-jd-judge-a`, y recuento de 14 agentes en `~/.kiro/agents`.
  - La prueba del adaptador cubre `SubAgentsDir`.
- **Evidencia:** `gofmt` limpio, `go vet` limpio, y `go test` ok en `agents/...`, `assets`, `components` (goldens), `components/sdd`, `components/uninstall`, `components/persona` y `skillregistry`.

- Commit: `dbb08a186`.

### T4 · MCP y permisos

- **Engram y Context7.** Usan la vía genérica de `StrategyMCPConfigFile`, sin código nuevo: se fusionan en `mcpServers` de `<raíz>/.kiro/settings/mcp.json` sin tocar los servidores de la persona.
  - Engram guarda la ruta absoluta del binario (Kiro no está en `isStandardAgent`): Kiro IDE es una aplicación gráfica que puede no ver el PATH, como VS Code.
  - Sin `engram setup`: `SetupAgentSlug` devuelve `false` por defecto.
- **CodeGraph nativo.** CodeGraph 1.6.7 tiene el destino `kiro`, comprobado leyendo `installer/targets/kiro.js` del paquete instalado; no se ejecutó `codegraph install`, que las instrucciones del usuario prohíben, ni con `--print-config`.
  - Escribe `mcpServers.codegraph` en `~/.kiro/settings/mcp.json` (global) o `<cwd>/.kiro/settings/mcp.json` (local), la misma ruta que `MCPConfigPath`. Además retira un `steering/codegraph.md` heredado.
  - Kiro pasa de `excludedCompatibility` a `nativeCompatibility(kiro, "kiro")`.
- **Permiso de CodeGraph en los subagentes.** Con CodeGraph activo, cada agente de `.kiro/agents` recibe `"@codegraph"` al final de su lista JSON de `tools` (`kiroCodeGraphToolGrant`). `injectCodeGraphToolGrantIntoPrompt` ya admitía listas JSON: solo faltaba el caso de Kiro.
- **Permisos.** `permissions` no escribe nada para Kiro: no tiene un `settings.json` de permisos. Cada agente lleva los suyos (T3) y Axiom no impone autoaprobación al agente por defecto. Se deja el caso explícito con su motivo.
- **Pruebas:**
  - `components/kiro_mcp_test.go`, en global: Engram y Context7 en el `mcp.json` compartido, conservando un servidor propio, e idempotente.
  - En workspace: todo en `<proyecto>/.kiro/settings/mcp.json`, sin crear `~/.kiro`.
  - `sdd/prompts_test.go`: `@codegraph` una vez por agente e idempotente; sin CodeGraph no se toca nada; una lista vacía de Kiro se respeta.
  - La matriz de protocolo de Engram suma Kiro (10 → 11).
- **Evidencia:** `gofmt` limpio, `go vet ./internal/components/...` limpio, y `go test` ok en `components` (goldens), `sdd`, `engram`, `mcp`, `permissions`, `communitytool` y `uninstall`.

- Commit: `25f06b063`.

### T5 · Hooks

- **Evidencia (kiro.dev/docs/hooks, /hooks/types y /hooks/actions, 2026-12-01):**
  - Cada hook es un `.kiro/hooks/<id>.json` independiente con `version: "v1"` y una lista `hooks`, y el `trigger` va en PascalCase.
  - `SessionStart` es el literal canónico (CLI V3; acepta `AgentSpawn` por compatibilidad).
  - Las acciones `command` se ejecutan en la raíz del proyecto, con el contexto por stdin.
  - Un código distinto de 0 solo bloquea en Pre Tool Use y Prompt Submit.
  - `.kiro/hooks/` lo cargan Kiro IDE 1.0 y Kiro CLI V3; `~/.kiro/hooks/` solo Kiro CLI V3.
- **Hook del registro de skills.** Fichero propio de Axiom `<raíz>/.kiro/hooks/axiom-skill-registry.json` (`KiroSkillRegistryHooksFile` y `KiroSkillRegistryHooksJSON`):
  - Un único hook `SessionStart` con `axiom skill-registry refresh --quiet --no-gitignore --cwd .` y 30 s de límite.
  - `--cwd .` porque Kiro ejecuta en la raíz del proyecto; así no depende de la shell, sin `$PWD` ni `|| true`.
  - El comando no hace nada fuera de un proyecto Axiom (`odd/tasks/huella-usuario-workspace.md`).
  - Se escribe desde `installSkillRegistryAutomation` en los dos ámbitos: en global solo lo usará Kiro CLI.
- **Guarda de rama: fuera de alcance.**
  - `axiom branch guard` solo entiende la carga de Claude, Codex, OpenCode y VS Code.
  - kiro.dev no documenta qué recibe Pre Tool Use para las herramientas nativas de escritura (solo trae ejemplos de MCP y PermissionRequest).
  - Un hook que no entienda la carga, o bloquearía todo (código distinto de 0) o no protegería nada. Queda como posible cambio aparte, cuando se pueda observar la carga real.
- **Copia de seguridad y desinstalación:**
  - `componentPaths` (`cli/run.go`) incluye el fichero en la copia de SDD.
  - `uninstall` lo retira solo si su contenido es el que escribe Axiom. Para ello se extrae `removeAxiomOwnedFile` del borrado del fichero de la guarda de rama de VS Code, que ahora la reutiliza sin cambiar de comportamiento. Si la persona lo editó, se conserva y avisa en `ManualActions`.
  - Los demás ficheros de `.kiro/hooks` no se tocan.
- **Pruebas:**
  - `sdd/kiro_hooks_test.go`: contenido, esquema v1, `SessionStart`, comando, idempotencia y que `Inject` lo instala.
  - `uninstall/kiro_hooks_test.go`: lo retira y conserva un hook de la persona; si se editó, lo conserva con un aviso.
- **Evidencia:** `gofmt` limpio, `go vet` limpio en `sdd`, `uninstall` y `cli`, y `go test` ok en `components/sdd`, `components/uninstall`, `components` (goldens) y `cli -run 'ComponentPaths|Verification|Uninstall|Backup'`.

- Commit: `fb0960165`.

### T6 · Workspace y desinstalación

- **Modo workspace sin código nuevo.** El adaptador resuelve todas sus rutas desde la raíz que recibe, como Claude Code, así que `--scope workspace` ya escribía todo en `<proyecto>/.kiro`: steering, agentes, skills, `settings/mcp.json` y hook. `agentSupportsWorkspace` admite Kiro por defecto y no hace falta `WithWorkspace`.
  - Los agentes del proyecto leen las skills en `.kiro/skills`, relativa al proyecto.
  - No se crea `AGENTS.md`.
- **Desinstalación sin código nuevo** (salvo el hook de T5). Es genérica por adaptador: retira el steering, los 14 agentes, las skills de Axiom, el hook y las entradas `engram` y `context7` de `mcp.json`. Conserva lo de la persona: su steering, sus agentes, sus skills, sus hooks y sus servidores MCP.
- **Registro de skills:**
  - `UserSkillDirs` y `ProjectSkillDirs` añaden `.kiro/skills`, y `perAgentSkillsPrefixes` añade `.kiro/skills/`.
  - Como la prueba de paridad exige que `PROJECT_MARKERS` de los plugins `skill-registry.ts` de OpenCode (v1 y v2) coincida con `ProjectSkillDirs`, se añade `.kiro/skills` también ahí.
  - Siguiendo la política de plugins gestionados, se anota el digest de la revisión que se sustituye: v1 `a9c15a8c`, v2 `68390a96`; se calcula sobre el blob y coincide con los bytes en disco.
  - Es el único cambio que toca ficheros de otro agente, y lo impone Kiro.
- **Dashboard.** Usa `AgentSupportsWorkspace` y el catálogo, que ya incluyen Kiro: no hay nada que tocar.
- **Pruebas:**
  - `cli/workspace_kiro_test.go`, instalación: todo en `<proyecto>/.kiro`, skills relativas al proyecto, sin `AGENTS.md`, y HOME byte a byte igual.
  - `cli/workspace_kiro_test.go`, desinstalación: el proyecto queda como antes, con el steering, el hook, el agente, el `mcp.json` y el `AGENTS.md` del equipo intactos.
  - `uninstall/kiro_test.go` (renombrado desde `kiro_hooks_test.go`), desinstalación global: retira lo de Axiom de `~/.kiro` y conserva lo de la persona.
  - Recuentos: `ProjectSkillDirs("")` suma `.kiro/skills`, y los digests históricos de `skill-registry.ts` pasan a v1 7 y v2 3.
- **Evidencia:** `gofmt` limpio, `go vet` limpio, y `go test` ok en `assets`, `skillregistry`, `components/sdd`, `components` (goldens), `opencode/...`, `components/uninstall` y `cli -run 'WorkspaceKiro|SkillRegistry|Doctor'`.

- Commit: `c88207762`.

### T7 · Lo propio de Kiro CLI

Se cierra sin código: las tres decisiones son no añadir nada.

- **Sin instalador de `kiro-cli`.**
  - `agentInstallStep` (`cli/run.go`) solo ejecuta `InstallCommand` para Pi, y ningún otro camino de producción lo muestra. Los resolvedores de Claude, OpenCode y Copilot CLI solo los usan sus pruebas.
  - Un `resolveKiroCLIInstall` sería código sin uso real, contra la regla de código muerto de `AGENTS.md`.
  - El instalador documentado es `curl -fsSL https://cli.kiro.dev/install | bash`, y para Windows no hay comando documentado.
  - `InstallCommand` sigue devolviendo `AgentNotInstallableError`, con el enlace a https://kiro.dev.
  - `doctor` no exige el binario `kiro-cli` (`agentToolBinaries`): una instalación solo con Kiro IDE es válida.
- **Sin `.kiro/prompts/`.**
  - Los prompts reutilizables solo están documentados para Kiro CLI; el IDE no tiene equivalente.
  - Los metacomandos `/sdd-new`, `/sdd-continue` y `/sdd-ff` los resuelve el orquestador por texto, y las fases están como skills en `.kiro/skills`.
  - Kiro no declara `SlashCommands` en el manifiesto.
- **`.agents/skills` sin duplicados.**
  - Kiro CLI 3.7.1+ lee también `.agents/skills` y `~/.agents/skills`. Dentro de un mismo ámbito `.kiro/skills` gana (https://kiro.dev/docs/skills/), y las copias de Axiom en las dos carpetas son las mismas skills.
  - No se puede usar solo `.agents/skills`, como Cursor en el proyecto, porque Kiro IDE no la lee.
  - Se mantiene la copia propia en `.kiro/skills`.
- **`AGENTS.md` del proyecto.** Kiro lo incluye siempre. Axiom solo escribe ahí el bloque `axiom:skills-index` del registro de skills, con marcadores, nunca el orquestador. No hay instrucciones duplicadas con `.kiro/steering/axiom.md`, y el índice le sirve a Kiro.
- **Global y proyecto a la vez.** Si existen `~/.kiro/steering/axiom.md` y `<proyecto>/.kiro/steering/axiom.md`, con el mismo nombre gana el del proyecto (https://kiro.dev/docs/steering/). `axiom doctor` informa de la duplicidad con la comprobación genérica `ContextDuplicates`, que ya recorre Kiro por el registro.

- Commit: `6160d9514`.

### T8 · Docs, specs vivas y criterio

- **Docs.** Ruta delegada en un escritor, por paralelismo con la spec viva: superficies disjuntas.
  - `docs/kiro.md` es nuevo: instalación, qué escribe y dónde, subagentes, MCP y CodeGraph, hook, permisos, desinstalación y limitaciones conocidas.
  - Kiro se añade a las tablas y listas de agentes de `docs/agents.md` (matriz, modo workspace, skills en workspace, SDD y sección propia), `README.md` (de 10 a 11 integraciones), `PRD.md`, `docs/{architecture,codebase/interfaces,components,intended-usage,manual-de-inicio,platforms,usage}.md`.
  - El padre lo revisó contra el código: es documentación pasiva, así que basta la relectura estructural, y se repitió el contrato de docs.
- **Spec viva.** Integrada con `axiom archive integrate --odd kiro` (antes validada con `--check`):
  - `sdd-orchestrator-assets`: ADDED `prov:ORQ:1 → RF-ORQ-34` (activos de Kiro) y MODIFIED RF-ORQ-15 (Kiro en la familia genérica) y RF-ORQ-16 (frontera de solo lectura de los jueces de Kiro).
  - `visual-decoupling`: MODIFIED RF-VIS-01, con el escenario del steering de Kiro.
  - Se actualiza `openspec/INDEX.md`.
  - `tui-ui-parity` no se toca: el doctor del panel no enumera agentes por nombre en el código.
- **Criterio de terminado:**
  - Instalación y sincronización en los dos ámbitos, con pruebas de HOME aislado (T2–T6).
  - Workspace sin escribir en `~/.kiro` (T4 y T6).
  - Desinstalación en los dos ámbitos (T5 y T6).
  - Goldens de los demás agentes sin cambios.
  - `go vet` limpio y `go test` en verde en los paquetes tocados.
  - Único cambio fuera de Kiro: `.kiro/skills` en `PROJECT_MARKERS` de los plugins de OpenCode, impuesto por la prueba de paridad (T6).
- **Evidencia:**
  - `scripts/pre-pr-check.sh`: `gofmt`, guardas y ratchet de código muerto, todo en verde.
  - El ratchet avisa de que `UpsertCodexMCPServerBlock` (Codex) ya no está muerto. Viene de `main` y no es de Kiro, así que no se ajusta el registro base en esta PR.
  - `go test ./internal/workspace/ -run Docs` ok.
- **CI de la PR #396.** `Go Tests (cli)` falló en `TestNormalizeInstallFlagsDefaults`. Sin detección, la selección por defecto son todos los agentes seleccionables del catálogo, y la prueba fijaba la lista sin `kiro`: era un recuento que se escapó en T1. Se añade `model.AgentKiro` al final de la lista esperada en un commit de corrección, sin reescribir el historial publicado. Verificado con `go test ./internal/cli/ -run 'NormalizeInstallFlags|DefaultAgents|SelectableAgents|InstallFlags'`.
- **Pendiente fuera del código:** probar en una instalación real de Kiro IDE y de Kiro CLI en Windows que `~` se expande al leer `~/.kiro/skills/...` y que los subagentes y el hook se cargan.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr kiro -Lane odd`, CI, merge y `done`. Antes conviene una prueba manual en Kiro (pendiente de arriba).

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ORQ:1
    definitive: RF-ORQ-34
    capability: sdd-orchestrator-assets
    requirement: Activos SDD de Kiro para Kiro IDE y Kiro CLI (RF-ORQ-34)
```
