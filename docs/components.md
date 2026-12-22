# Componentes y skills

← [Volver al README](../README.md)

Esta guía describe los componentes que Axiom puede configurar para los agentes compatibles. Los nombres de componentes y skills son identificadores estables de la CLI.

## Componentes

| Componente | ID | Descripción |
|------------|----|-------------|
| Engram™ | `engram` | Memoria persistente entre sesiones mediante MCP: detección del proyecto, búsqueda de texto, sincronización Git y consolidación de proyectos. Consulta el [repositorio de Engram](https://github.com/Gentleman-Programming/engram). Con `--scope workspace` el MCP se declara en el proyecto y `engram setup <agente>` no se ejecuta (véase [Engram y el ámbito workspace](engram.md#engram-y-el-ámbito-workspace)). |
| SDD | `sdd` | Flujo Spec-Driven Development. El agente puede usarlo cuando el trabajo lo requiera o cuando se lo pidas; no necesitas memorizar los comandos. |
| Skills | `skills` | Catálogo de skills de desarrollo que Axiom instala en la configuración de los agentes seleccionados. Con `--scope workspace` escribe una sola copia compartida en `.agents/skills` (y `.claude/skills` si Claude Code está entre los agentes); véase [Agentes](agents.md#skills-en---scope-workspace-una-sola-copia-compartida). |
| Context7 | `context7` | Servidor MCP opcional para consultar documentación de frameworks y bibliotecas. Todos los agentes usan su servidor remoto (`https://mcp.context7.com/mcp`), sin ejecutar código local ni `npx`, en la forma de cada uno (`type: "http"` y `url` en Claude Code y VS Code, `httpUrl` en Gemini CLI y Qwen Code, `url` en Cursor, Kiro y Trae, `serverUrl` en Antigravity). No necesita clave de API; si agotas la cuota o ya tienes una clave, consulta [Cuota y clave de Context7](#cuota-y-clave-de-context7). `axiom sync` migra la entrada `npx` de versiones anteriores: conserva tus claves (`headers`, `disabled`, `autoApprove`…) y lleva una clave de `env.CONTEXT7_API_KEY` o `--api-key` a esa cabecera. |
| Persona | `persona` | Inyecta la persona de Axiom, la única que existe. Quien no la quiera no selecciona este componente. |
| Permisos | `permissions` | Valores predeterminados y guardas de seguridad. Solo escribe reglas protectoras: la lista `permissions.deny` de Claude Code, que se une a la del usuario (sus entradas primero y en su orden, sin duplicados), y las reglas `ask` y `deny` de OpenCode. Axiom nunca fija modos de autoaprobación (`bypassPermissions`, `auto_edit`, `chat.tools.autoApprove` ni un `allow` general en OpenCode) ni borra los que el usuario ya tenga, de modo que Gemini CLI, Qwen Code y VS Code Copilot no reciben nada. El destino sigue el ámbito de instalación: con `--scope workspace` (el predeterminado) escribe bajo la raíz del proyecto y con `--scope global`, en el HOME. Un agente sin modo workspace se omite con un aviso y nunca se escribe en el HOME. `axiom sync` lo incluye si figura en la selección guardada o con `--include-permissions`. Codex no tiene overlay de permisos en ningún ámbito. Las rutas sensibles (los `.env` de cualquier carpeta, claves, SSH, llaveros y las credenciales de AWS, Azure, Kubernetes, GitHub CLI, gcloud, GPG, Docker, npm, netrc y git) y por qué el resto de agentes no recibe reglas están en [Protección de credenciales por agente](proteccion-credenciales.md). En Claude Code, las rutas del HOME van ancladas con `~/` porque Claude Code resuelve el resto respecto al proyecto (las reglas antiguas sin `~/` de instalaciones previas se reescriben en su sitio y la desinstalación también las retira). Son una barrera para las herramientas de ficheros del agente, no un aislamiento: la shell puede leer igual. |

### Cuota y clave de Context7

Axiom registra Context7 sin clave. Cuando se agota la cuota mensual, sus herramientas responden:

> Monthly quota exceeded. Create a free API key at https://context7.com/dashboard

No es un fallo de Axiom ni de la conexión: el servidor MCP responde, pero el servicio rechaza la consulta. Puedes seguir trabajando sin Context7 o usar una clave personal, que se crea en [context7.com/dashboard](https://context7.com/dashboard) y tiene su propia cuota ([planes de Context7](https://context7.com/docs/plans-pricing)).

**No pongas la clave en el `.mcp.json` del proyecto**: es un fichero compartido y versionado. Tampoco basta con ponerla en la configuración de usuario del cliente: si el `.mcp.json` ya declara `context7`, en Claude Code y en Copilot CLI se usa la entrada del proyecto, sin clave.

| Cliente | Dónde poner la clave en un proyecto con `.mcp.json` |
|---------|------------------------------------------------------|
| Claude Code | En el ámbito `local`, que es personal, se guarda en `~/.claude.json` y [prevalece sobre el del proyecto](https://code.claude.com/docs/en/mcp#scope-hierarchy-and-precedence) |
| GitHub Copilot CLI | En un fichero propio, fuera del repositorio, que se pasa en cada sesión con [`--additional-mcp-config`](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) |

En Claude Code, ejecuta esto en la carpeta donde abres el proyecto (en un multirepo, la maestra) y repítelo en cada proyecto:

```bash
claude mcp add --scope local --transport http context7 https://mcp.context7.com/mcp --header "Authorization: Bearer TU_CLAVE"
```

`claude mcp get context7` debe mostrar `Scope: Local config`. Para deshacerlo: `claude mcp remove context7 -s local`.

En Copilot CLI, guarda la entrada en un fichero personal, por ejemplo `context7.json`:

```json
{
  "mcpServers": {
    "context7": {
      "type": "http",
      "url": "https://mcp.context7.com/mcp",
      "headers": { "Authorization": "Bearer TU_CLAVE" },
      "tools": ["*"]
    }
  }
}
```

Y ábrelo con `copilot --additional-mcp-config "@<ruta>/context7.json"`.

Para otros clientes, consulta la [guía de Context7](https://context7.com/docs/resources/all-clients) y comprueba qué entrada prevalece cuando el proyecto ya declara `context7`.

## Autorización de operaciones remotas

Las instrucciones de agentes instaladas por Axiom incluyen un límite común para operaciones remotas, independientemente de los componentes opcionales Persona, SDD y Permisos. El acceso local de desarrollo no autoriza ejecutar operaciones remotas, transferir ficheros ni descubrir o reutilizar agentes SSH, sockets ControlMaster, credenciales o sesiones presentes en el entorno. Antes de operar en remoto se requiere autorización expresa para el destino, la operación y la credencial o sesión; la operación autorizada sigue sujeta a restricciones más estrictas del usuario o del entorno.

La primera cobertura incluye los 11 portadores principales de instrucciones, no todos los roles ejecutores ni perfiles con nombre. Estas instrucciones no proporcionan aislamiento del sistema de ficheros ni garantizan una nueva confirmación humana en cada ejecución. Por separado, los valores predeterminados de permisos de OpenCode solicitan autorización para comandos `ssh`, `scp`, `sftp` y `rsync` directos, sin sustituir permisos personales. Las instalaciones existentes deben optar expresamente por sincronizar permisos; consulta el [Inicio rápido](quickstart.md). El seguimiento de las proyecciones iniciales se documentó en el [issue histórico #4324 de Gentle AI](https://github.com/Gentleman-Programming/gentle-ai/issues/4324).

## Skills

### Skills incluidas

Axiom incorpora skills y las inyecta en la configuración de los agentes seleccionados.

#### Spec-Driven Development

| Skill | ID | Descripción |
|-------|----|-------------|
| SDD Init | `sdd-init` | Inicializa el contexto SDD de un proyecto. |
| SDD Explore | `sdd-explore` | Investiga el código y los requisitos antes de proponer cambios. |
| SDD Research | `sdd-research` | Recopila evidencia externa cuando queda una incertidumbre concreta. |
| SDD Propose | `sdd-propose` | Define intención, alcance y enfoque de una propuesta. |
| SDD Spec | `sdd-spec` | Especifica requisitos y escenarios. |
| SDD Design | `sdd-design` | Documenta decisiones técnicas y arquitectura. |
| SDD Tasks | `sdd-tasks` | Desglosa la implementación en tareas. |
| SDD Apply | `sdd-apply` | Implementa tareas siguiendo las especificaciones y el diseño. |
| SDD Verify | `sdd-verify` | Contrasta la implementación con los requisitos y las pruebas disponibles. |
| SDD Archive | `sdd-archive` | Sincroniza las especificaciones vivas y archiva el cambio. |
| SDD Onboard | `sdd-onboard` | Guía un ciclo SDD de extremo a extremo en el repositorio. |
| Judgment Day | `judgment-day` | Revisión adversarial paralela con dos evaluadores independientes. |

#### Skills de base

| Skill | ID | Descripción |
|-------|----|-------------|
| Go Testing | `go-testing` | Patrones de pruebas Go, incluidos patrones genéricos para pruebas de interfaces de terminal. |
| Skill Creator | `skill-creator` | Crea skills para agentes siguiendo el formato Agent Skills. |
| Skill Improver | `skill-improver` | Audita y mejora skills frente a las convenciones del repositorio. |
| Skill Registry | `skill-registry` | Genera el índice de skills con sus activadores y rutas `SKILL.md`; cada skill apunta a una sola carpeta (la compartida `.agents/skills` si existe). Solo actúa dentro de un proyecto de Axiom (con `axiom.yaml`). |
| Chained PR | `chained-pr` | Planifica PR encadenadas cuando la persona las pide. |
| Cognitive Doc Design | `cognitive-doc-design` | Diseña documentación clara y fácil de revisar. |
| Work Unit Commits | `work-unit-commits` | Divide la implementación en unidades de trabajo revisables. |

Las skills de base se incluyen en el conjunto por defecto. Los identificadores de skills de este repositorio que no se instalan por defecto permanecen disponibles mediante la resolución explícita de `--skills`. La lista canónica se mantiene en `contributorSkills` de `internal/components/skills/presets.go`.

| Skill de contribución | ID | Descripción |
|-----------------------|----|-------------|
| Issue Creation | `issue-creation` | Plantillas para incidencias e historias. |
| Comment Writer | `comment-writer` | Borradores de comentarios de colaboración y respuesta a revisiones. |
| Systemic Issue Triage | `systemic-issue-triage` | Agrupa incidencias por causa sistémica. |

### Skills de programación de la comunidad

Para skills específicas de frameworks (React, Angular, TypeScript, Tailwind, Zod o Playwright, entre otros), consulta [Gentleman-Programming/Gentleman-Skills](https://github.com/Gentleman-Programming/Gentleman-Skills). Es un repositorio comunitario independiente; sus skills se instalan aparte y no son necesarias para instalar Axiom.

## Conjunto por defecto

Sin `--component`, `axiom install` instala Engram, SDD, skills, Context7, permisos y persona. Con `--component` (o `--components`) se elige cada componente y con `--skill` (o `--skills`), cada skill. Ya no existen los presets (`full-gentleman`, `ecosystem-only`, `minimal` y `custom`), la elección de persona (`gentleman`, `neutral`, `custom`) ni los temas visuales; la lista de limpieza manual de lo que dejaron las versiones anteriores está en [Notas de retirada](releases/notas-retirada-arranque.md).

CodeGraph es opcional y el conjunto por defecto no lo incluye: es una herramienta de la comunidad que se elige aparte y nunca viene marcada por defecto. CodeGraph se instala como paquete global y escribe su MCP y su guía en la configuración de usuario de los agentes detectados, también con `--scope workspace`: Axiom no lo integra con ubicación de proyecto, así que declara esa huella con un aviso.

### CodeGraph en OpenCode

- **Cableado que ya funciona.** Una entrada `mcp.servers.codegraph` (nativa) o `mcp.codegraph` (heredada) de tipo `local` con la orden `codegraph serve --mcp` se conserva byte a byte, comentarios JSONC incluidos. La orden puede añadir `--no-watch` y `--no-telemetry`, y usar una ruta absoluta del ejecutable (también `codegraph.exe` o la shim `codegraph.cmd` de npm en Windows). En la entrada nativa, `enabled` no cuenta: solo `disabled`.
- **Proyecto fijado.** Una entrada válida que fija un proyecto con `--path <carpeta>`, `--path=<carpeta>` o `-p <carpeta>` sirve siempre ese proyecto, sea cual sea el del cliente: es configuración del usuario. `install`, el estado y `sync` la dan por configurada, sin ejecutar el instalador, fallar ni reescribirla, esté activada o no. Un `--path` vacío, sin valor o en una orden que no es de CodeGraph no cuenta como proyecto fijado.
- **Prioridad de ficheros.** Si existen `opencode.jsonc` y `opencode.json`, manda la entrada de CodeGraph del primero; el segundo solo se consulta cuando el JSONC no tiene ninguna. Una entrada del JSONC deshabilitada o inválida no se sustituye por la del JSON.
- **Entrada nativa que no sirve.** Si la entrada nativa está deshabilitada o su tipo u orden no son válidos, `sync` se detiene con un error que nombra el fichero, la clave y la condición incumplida, en lugar de lanzar el instalador de CodeGraph, que solo escribe la forma heredada y no puede repararla. Para completar `sync`, corrige la entrada o, si está deshabilitada, actívala o bórrala. Sin entrada nativa, el cableado heredado que falta o no sirve se sigue reparando con el instalador de CodeGraph.
