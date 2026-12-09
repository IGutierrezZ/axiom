# ODD: Agentes en multirepo — directorios, MCP, Engram, identidad git y VS Code (agentes-multirepo)

Rama: `inc/agentes-multirepo` · Worktree: `C:\repos\axiom-wt\agentes-multirepo\axiom`
Origen: plan de correcciones KVP25, sesión S07 (U7: H-36, H-47, H-12, H-19, H-25, H-13).

## Objetivo

Que un proyecto multirepo funcione con los agentes sin pasos manuales ocultos: el agente de Claude Code puede leer, escribir y ejecutar pruebas en los worktrees de rol y en los repositorios de rol fuera de la maestra; `doctor` avisa de cualquier MCP de proyecto sin aprobar y de los repositorios sin identidad git; Engram resuelve un único proyecto desde la maestra y desde los worktrees; y `setup` explica qué carpeta abrir en VS Code cuando el equipo usa un `.code-workspace` multi-root.

## Problema y porqué

- **H-36.** La sesión se abre en la maestra y el worktree del rol vive en la hermana `<maestra>-wt`. Claude Code no lo trata como directorio de trabajo: cada lectura o escritura pide permiso y `npm`/`npx` quedan bloqueados allí.
- **H-47.** Consecuencia de H-36: el `verify` en multirepo no puede ejecutar pruebas ni build del código de rol y se limita a leerlo. Además, el subagente `sdd-verify` no tiene `Write` y escribe su informe con `cat >`.
- **H-12.** Claude Code no arranca los MCP del `.mcp.json` de proyecto hasta que se aprueban. `doctor` solo lo detecta para Engram; `context7` queda sin cargar y nadie avisa.
- **H-19.** Engram responde «ambiguo» en la maestra (contiene varios repositorios) y el nombre del remoto en cada repositorio o worktree: el protocolo de memoria no arranca y las memorias se dispersan.
- **H-25.** Sin `user.name`/`user.email`, compuertas y kickoff registran el actor `cli`. Solo se avisa al registrar una compuerta, demasiado tarde para la auditoría.
- **H-13.** Las instrucciones, agentes y MCP de Axiom viven en `.github/` y `.mcp.json` de la maestra. Un `.code-workspace` multi-root cuyas raíces son los repositorios (y no la maestra) los deja fuera.

## Decisiones

- **H-36.** `setup` y `sync` (ámbito workspace, Claude Code) declaran `permissions.additionalDirectories` en `<maestra>/.claude/settings.local.json`, no en `settings.json`: la raíz de worktrees es una preferencia personal (el hub puede guardar otra) y las rutas son absolutas de la máquina. Se declaran la raíz de worktrees efectiva (salvo modo `in_place`) y, en multirepo, los repositorios de specs y de rol que quedan fuera de la maestra. Fusión por unión: no se quita nada del usuario.
- **H-47.** `sdd-verify` recibe `Write` (solo escribe su informe); la ejecución de pruebas en el worktree la habilita H-36.
- **H-12.** Comprobación nueva `project:mcp_approval`: lista los servidores del `.mcp.json` de proyecto que Claude Code aún no tiene aprobados (`enableAllProjectMcpServers`, `enabledMcpjsonServers`, `disabledMcpjsonServers`), solo si Claude Code está instalado en el proyecto.
- **H-19.** Verificado con Engram 3.7.2 y datos sintéticos: `.engram/config.json` (`project_name`) solo resuelve en su carpeta o bajo la raíz git que lo contiene; dentro de un repositorio con remoto manda el remoto, también en un worktree; `engram mcp --project <nombre>` («process_override») gana siempre, aunque se pase `directory`. Por eso, en multirepo, `setup`/`sync` (1) crean `<maestra>/.engram/config.json` si no existe, respetando el nombre que ya declare, y (2) añaden `--project <nombre>` a la entrada de Engram de la configuración MCP del proyecto. Nombre por defecto: carpeta maestra en minúsculas.
- **H-25.** Comprobación nueva `project:git_identity` en `doctor` sobre cada repositorio del proyecto (maestra si es git, specs y roles), con `gitidentity.Resolve` (la misma lectura que usa el aviso de actor de S11, H-50). `setup` añade la misma nota a sus acciones manuales.
- **H-13.** La documentación de VS Code no dice si Copilot lee `.github/` de todas las raíces de un multi-root (véase Exploración). `setup` en multirepo con VS Code avisa de abrir la maestra o incluirla como primera raíz del `.code-workspace`; `doctor` avisa (`project:code_workspace`) de un `.code-workspace` en la maestra o en su carpeta padre que no incluye la maestra. Axiom no genera ni modifica `.code-workspace`. La comprobación manual va a F7.

## Alcance autorizado

`internal/cli` (setup/sync y doctor), `internal/components/engram`, `internal/doctor`, `internal/assets/claude/agents/sdd-verify.md`, `internal/gitidentity` (solo lectura), `docs/` afectados y este documento. Nada de KVP25.

## Modo TDD

Activo por el brief de la sesión (RED observado antes de cada corrección). Runner: `go test ./<paquete> -run <Test>`; en `internal/cli`, siempre con `-run`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

- **H-36.** `additionalDirectories` no aparece en el código. `.claude/settings.json` de proyecto lo escribe el overlay estático de permisos (`internal/components/permissions/inject.go:41-101`, unión solo en `permissions.deny`, `:158-160`) en la raíz que decide `permissionsRoot` (`internal/cli/run.go:2480-2488`). La raíz de worktrees por defecto es `<padre>/<maestra>-wt` (`internal/branch/planner.go:26-29`); el hub puede guardar otra y un modo (`internal/hub/prefs.go:60-84`), y el motor la lee así (`internal/branch/engine/prefs.go:62-105`). Los pasos de proyecto de install y sync siguen el patrón de `workspaceInstructionsStep` (`internal/cli/run.go:825`, `internal/cli/sync.go:643`).
- **H-47.** `internal/assets/claude/agents/sdd-verify.md:8`: `tools: Read, Grep, Glob, Bash, …mem_*`, sin `Write`. El de Kiro sí lo tiene. Ninguna prueba fija esa lista.
- **H-12.** `claudeProjectEngramPendingApproval` (`internal/cli/doctor_engram_approval.go:28-71`) mira solo `mcpServers.engram` y sale si Engram está registrado a nivel de usuario; lo llama `checkEngramReachable` (`internal/cli/doctor.go:669-677`). Claves documentadas por Claude Code: `enabledMcpjsonServers`, `disabledMcpjsonServers`, `enableAllProjectMcpServers` (code.claude.com/docs/en/settings-reference).
- **H-19.** Axiom no escribe `.engram/config.json` en ningún sitio. La entrada de Engram es `["mcp","--tools=agent"]` (`internal/components/engram/inject.go:94-134` y `:144-157`); en Claude va a `<proyecto>/.mcp.json` (`:674-716`). `sddstatus.inferEngramProject` (`internal/sddstatus/status.go:1006-1019`) usa `ENGRAM_PROJECT`, el remoto o la carpeta; `app.resolveEngramProject` (`internal/app/skill_index.go:353`) usa la carpeta. Sonda sintética (scratchpad): maestra con `.engram/config.json` → `config`; repo con remoto dentro de la maestra → `git_remote`; worktree hermano → `git_remote`; `engram mcp --project x` con `directory` del worktree → `process_override`.
- **H-25.** `internal/gitidentity` (`Resolve` `:98`, `Missing` `:58`, `KeyName`/`KeyEmail` `:20-21`) ya es la lectura común; `sdd_actor_identity.go:38-71` avisa al registrar. `doctor` no lo mira.
- **H-13.** `workspaceTrustNotes` (`internal/cli/workspace_instructions.go:316-328`) solo habla de Workspace Trust. Ningún `.go` lee ni genera `.code-workspace`. Referencias de VS Code (code.visualstudio.com/docs/agents/reference/*): las instrucciones son relativas a la raíz del repositorio, `.mcp.json` «at the workspace root», y para skills «the primary root takes precedence»; qué ocurre con varias raíces no está documentado. Un `.code-workspace` admite `settings` globales y rutas de carpeta absolutas o relativas (docs/editor/multi-root-workspaces).
- **¿Dónde más?** El aviso de aprobación solo existe para Engram; el resto de agentes con MCP de proyecto (VS Code) dependen de Workspace Trust, ya avisado. `inferEngramProject` y `resolveEngramProject` no leen `.engram/config.json` (candidato C1).
- **Validez del triaje.** Las seis decisiones siguen siendo válidas.

## Tareas

- [x] T1 (H-36): `setup`/`sync` declaran la raíz de worktrees y los repos fuera de la maestra en `additionalDirectories` de `.claude/settings.local.json`. Ruta: inline.
- [x] T2 (H-47): `sdd-verify` con `Write`, con prueba que fija su lista. Ruta: inline.
- [x] T3 (H-12): `doctor` avisa de todos los MCP de `.mcp.json` sin aprobar (`project:mcp_approval`). Ruta: inline.
- [x] T4 (H-19): multirepo fija el proyecto Engram (`.engram/config.json` y `--project`). Ruta: inline.
- [x] T5 (H-25): `doctor` (`project:git_identity`) y `setup` avisan de repos sin identidad git. Ruta: inline.
- [x] T6 (H-13): aviso de `setup` para VS Code en multirepo y `doctor` (`project:code_workspace`). Ruta: inline.
- [x] T7: integrar la spec viva y cerrar la feature.

Rutas: todas inline (unidades de menos de ~200 líneas, sin paralelismo útil: comparten `internal/cli`).

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## ADDED Requirements

### Requirement: Los Worktrees y los Repositorios Externos son Directorios Adicionales de Claude Code (RF-BRA-49)

En una instalación de ámbito workspace que incluye Claude Code, en un proyecto con `axiom.yaml`, `axiom setup` y `axiom sync` DEBEN añadir a `permissions.additionalDirectories` de `<maestra>/.claude/settings.local.json` la raíz de worktrees efectiva del proyecto (la que guarde el hub o, si no, `<padre>/<maestra>-wt`) salvo con el modo de trabajo `in_place`, y, en `multirepo`, cada repositorio de specs o de rol declarado fuera de la carpeta maestra. La fusión DEBE ser por unión: las entradas del usuario y el resto del fichero se conservan, y repetir la orden no duplica nada. Un `settings.local.json` que existe y no es JSON NO DEBE sobrescribirse.

#### Scenario: Multirepo con un repositorio de rol hermano

- **DADO** un multirepo con el repositorio de specs dentro de la maestra y un repositorio de rol en `../repo-externo`
- **CUANDO** se ejecuta `axiom setup` con Claude Code
- **ENTONCES** `additionalDirectories` contiene `<padre>/<maestra>-wt` y `repo-externo`
- **Y** no contiene el repositorio que está dentro de la maestra

#### Scenario: Preferencias del hub

- **DADO** un hub que guarda otra raíz de worktrees para el proyecto
- **CUANDO** se ejecuta `axiom setup` dos veces
- **ENTONCES** se declara esa raíz, una sola vez, junto a las entradas que ya tenía el usuario
- **Y** con el modo `in_place` no se declara ninguna raíz de worktrees
```

### Capacidad: sdd-orchestrator-assets

```openspec
## ADDED Requirements

### Requirement: El Agente de Verify Escribe su Informe y Prueba en el Worktree del Rol (RF-ORQ-35)

El agente `sdd-verify` de Claude Code DEBE tener la herramienta `Write`, para escribir su informe sin redirecciones del shell, y NO DEBE tener `Edit`. Sus instrucciones DEBEN pedir que, en un multirepo o con worktrees, ejecute las pruebas en el worktree o repositorio del rol por su ruta absoluta.

#### Scenario: Concesión de herramientas

- **DADO** el asset `claude/agents/sdd-verify.md`
- **CUANDO** se lee su campo `tools:`
- **ENTONCES** es `Read, Grep, Glob, Bash, Write` y las herramientas de Engram
```

### Capacidad: engram-protocol-injection

```openspec
## ADDED Requirements

### Requirement: Proyecto de Engram Fijo en un Multirepo (RF-ENG-08)

En un proyecto `multirepo` de ámbito workspace, `axiom setup` y `axiom sync` DEBEN crear `<maestra>/.engram/config.json` con `project_name` igual al nombre de la carpeta maestra en minúsculas cuando no existe, y NO DEBEN reescribirlo cuando existe. La entrada MCP de Engram de la configuración del proyecto de cada agente DEBE llevar `--project <project_name>`, de modo que Engram resuelva el mismo proyecto desde la maestra, los repositorios y los worktrees. La configuración de usuario y los proyectos de otra topología NO DEBEN cambiar.

#### Scenario: Multirepo sin configuración previa

- **DADO** un multirepo sin `.engram/config.json` en la maestra `maestra`
- **CUANDO** se ejecuta `axiom setup` con Claude Code y Codex
- **ENTONCES** `.engram/config.json` declara `project_name: maestra`
- **Y** la entrada de Engram de `.mcp.json` y de `.codex/config.toml` lleva `--project maestra`

#### Scenario: Nombre fijado por el equipo

- **DADO** un `.engram/config.json` en la maestra con `project_name: equipo-x`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** el fichero no cambia y la entrada MCP lleva `--project equipo-x`
```

### Capacidad: tui-ui-parity

```openspec
## ADDED Requirements

### Requirement: `axiom doctor` Avisa de los Servidores MCP de Proyecto sin Aprobar (RF-UIP-08)

Con Claude Code instalado en el proyecto, `axiom doctor` DEBE incluir la comprobación `project:mcp_approval`, que avisa (sin fallar) de cada servidor declarado en `<raíz>/.mcp.json` que Claude Code no arranca: sin `enableAllProjectMcpServers: true` ni su nombre en `enabledMcpjsonServers`, o con su nombre en `disabledMcpjsonServers`, en `.claude/settings.local.json`, `.claude/settings.json` o `~/.claude/settings.json`. El detalle DEBE nombrar cada servidor pendiente y el remedio, la aprobación en Claude Code. El doctor NUNCA aprueba nada.

#### Scenario: Solo Engram aprobado

- **DADO** un `.mcp.json` con `context7`, `engram` e `interno` y solo `engram` en `enabledMcpjsonServers`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:mcp_approval` avisa nombrando `context7, interno`

### Requirement: `axiom doctor` y `setup` Avisan de los Repositorios sin Identidad Git (RF-UIP-09)

En un proyecto con `axiom.yaml`, `axiom doctor` DEBE incluir la comprobación `project:git_identity`, que avisa de cada repositorio git del proyecto (la carpeta maestra si lo es, el de specs y los de rol) sin `user.name` o `user.email` en su configuración efectiva, nombrando las claves que faltan y que compuertas y kickoff registrarían el actor `cli`. `axiom setup` DEBE dar el mismo aviso entre sus acciones manuales.

#### Scenario: Repositorio de rol sin email

- **DADO** un repositorio de rol con `user.name` y sin `user.email`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:git_identity` avisa con `<repo> (user.email)`

### Requirement: `axiom doctor` y `setup` Señalan la Carpeta que Debe Abrir VS Code (RF-UIP-10)

Con VS Code Copilot instalado en un proyecto con `axiom.yaml`, `axiom doctor` DEBE incluir la comprobación `project:code_workspace`, que avisa de cada `.code-workspace` de la carpeta maestra o de su carpeta padre que no incluye la maestra entre sus raíces (`folders[].path`, relativas al fichero o absolutas, con comentarios admitidos). En un `multirepo`, `axiom setup` DEBE indicar entre sus acciones manuales que se abra la carpeta maestra o se incluya como primera raíz del `.code-workspace`. Axiom NO DEBE crear ni modificar ficheros `.code-workspace`.

#### Scenario: Espacio multi-root sin la maestra

- **DADO** un `equipo.code-workspace` junto a la maestra con solo los repositorios como raíces
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:code_workspace` avisa nombrando `equipo.code-workspace`
```

## Verificación en F7

- Claude Code abierto en la maestra: lee, edita y ejecuta `npm test` en un worktree de rol sin pedir permiso de directorio.
- `verify` de un rol ejecuta las pruebas del worktree y escribe el informe con `Write`.
- `mem_current_project` desde la maestra y desde un worktree devuelve el mismo proyecto.
- VS Code: abrir la maestra y, aparte, un `.code-workspace` con la maestra como primera raíz; comprobar que Copilot carga `.github/instructions`, `.github/agents` y los MCP de `.mcp.json`. Y con un `.code-workspace` sin la maestra: confirmar que no los carga.

## Candidatos a hallazgo

- C1: `sddstatus.inferEngramProject` y `app.resolveEngramProject` no leen `.engram/config.json`: con el almacén `engram` en multirepo resuelven otro proyecto que el que fija `setup`.

## Progreso

T1 a T7 hechos. Siguiente: PR, CI y merge.

## Commits

- `48bc82b8b` T1 (H-36): additionalDirectories en `.claude/settings.local.json`. Pruebas: `TestInstallInWorkspaceDeclaresWorktreeRootAsClaudeAdditionalDirectory`, `TestClaudeAdditionalDirectoriesFollowTheHubPrefsAndKeepUserEntries`.
- `31a2e652a` T2 (H-47): `sdd-verify` con `Write` y la indicación de ejecutar las pruebas en el worktree. Prueba: `TestSDDVerifyAgentToolGrantWritesItsReport`; dorado regenerado.
- `1276b5729` T3 (H-12): `project:mcp_approval` lista los servidores de `.mcp.json` sin aprobar en Claude Code; el aviso de Engram reutiliza la misma lectura. Prueba: `TestDoctorWarnsAboutEveryUnapprovedProjectMCPServer`; `TestCheckEngramReachable_ProjectMCPApproval` sigue verde.
- `7fc26fee3` T4 (H-19): en multirepo, `<maestra>/.engram/config.json` (si no existe) y `--project` en la entrada MCP de Engram del proyecto (Claude, VS Code, OpenCode, Gemini, Codex…). Prueba: `TestInstallInWorkspaceFixesTheEngramProjectInMultirepo`.
- `94f930c72` T5 (H-25): `project:git_identity` y aviso de `setup` con `gitidentity.Resolve` sobre la maestra, specs y roles. Pruebas: `TestDoctorWarnsAboutProjectReposWithoutGitIdentity`, `TestInstallInWorkspaceNotesReposWithoutGitIdentity`.
- `1142c8d80` T6 (H-13): `project:code_workspace` y aviso de `setup` para VS Code en multirepo. Pruebas: `TestDoctorWarnsAboutACodeWorkspaceWithoutTheMasterFolder`, `TestInstallInWorkspaceTellsWhichFolderToOpenInVSCodeForMultirepo`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:BRA:1
    definitive: RF-BRA-49
    capability: change-branch-lifecycle
    requirement: Los Worktrees y los Repositorios Externos son Directorios Adicionales de Claude Code (RF-BRA-49)
  - provisional: prov:ORQ:1
    definitive: RF-ORQ-35
    capability: sdd-orchestrator-assets
    requirement: El Agente de Verify Escribe su Informe y Prueba en el Worktree del Rol (RF-ORQ-35)
  - provisional: prov:ENG:1
    definitive: RF-ENG-08
    capability: engram-protocol-injection
    requirement: Proyecto de Engram Fijo en un Multirepo (RF-ENG-08)
  - provisional: prov:UIP:1
    definitive: RF-UIP-08
    capability: tui-ui-parity
    requirement: '`axiom doctor` Avisa de los Servidores MCP de Proyecto sin Aprobar (RF-UIP-08)'
  - provisional: prov:UIP:2
    definitive: RF-UIP-09
    capability: tui-ui-parity
    requirement: '`axiom doctor` y `setup` Avisan de los Repositorios sin Identidad Git (RF-UIP-09)'
  - provisional: prov:UIP:3
    definitive: RF-UIP-10
    capability: tui-ui-parity
    requirement: '`axiom doctor` y `setup` Señalan la Carpeta que Debe Abrir VS Code (RF-UIP-10)'
```
