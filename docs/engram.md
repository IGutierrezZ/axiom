# Engram™ Command Reference

<- [Back to README](../README.md)

---

Engram works automatically. Your AI agent saves decisions, discoveries, and context to persistent memory without you doing anything. You do not need to memorize commands or manage memory manually.

This page exists for when you want to inspect, share, or fix your memories by hand.

---

## Day-to-Day Commands

These are the only commands most people ever need.

```bash
# Browse memories visually -- search, filter, drill into observations
engram tui

# Search from the terminal without opening the TUI
engram search "auth refactor"
```

`engram tui` is the fastest way to see what your agent has been saving. Start there.

---

## Project Management

Engram groups memories by project name, auto-detected from your git remote since v1.11.0. Sometimes projects end up with duplicate names (e.g., "my-app" vs "My-App" vs "my-app-frontend"). These commands fix that.

```bash
# List all projects with observation counts
engram projects list

# Interactively merge duplicate project names into one
engram projects consolidate
```

`projects list` shows every project engram knows about and how many observations each has. If you see the same project under multiple names, run `projects consolidate` to merge them.

The MCP equivalent is `mem_merge_projects`, which the AI agent can call directly when it detects name drift.

---

## Memory Stays Local

Engram memory is personal: each person's memories live in their own local store and are not shared through git. Where that store lives, how to stop capturing prompts in a project (`engram.capture_prompts: false`) and how to delete memories or prompts: [privacidad.md](privacidad.md). What the team shares is the documentation of each change in OpenSpec (or the ODD feature document), which Axiom keeps in the repository. The only versioned Engram file is `.engram/config.json`, which identifies the project; `.engram/chunks/` and `.engram/manifest.json` are ignored, so do not commit memory exports.

---

## MCP Tools Reference

These are the tools the AI agent uses behind the scenes. You never call them directly, but understanding them helps you know what your agent is doing.

### Core Tools

| Tool | What it does |
|------|--------------|
| `mem_save` | Saves a decision, bug fix, discovery, or convention to memory. Engram v1.15.3+ captures the user prompt best-effort by default when prompt context was already fed for the same project/session |
| `mem_search` | Searches memory by keywords -- returns matching observations |
| `mem_context` | Gets recent session history (called at session start) |
| `mem_session_summary` | Saves an end-of-session summary so the next session has context |
| `mem_get_observation` | Retrieves full untruncated content of a specific observation by ID |
| `mem_save_prompt` | Saves the user's prompt and feeds session activity so a later `mem_save` can capture/dedupe it |

`mem_save` accepts optional `capture_prompt`. Leave it unset for normal human/proactive saves. Use `capture_prompt: false` only for automated artifacts such as SDD proposal/spec/design/tasks/apply/verify/archive/init reports, testing-capabilities caches, onboarding/state artifacts, or skill-registry output. If the MCP server has no prompt context, `mem_save` still succeeds and does not invent prompt text.

Agents or plugin hooks that can observe the user's prompt should call `mem_save_prompt` before any derived `mem_save` calls so Engram can attach and dedupe the real prompt context.

### Advanced Tools

<details>
<summary>Click to expand -- rarely needed, but available</summary>

| Tool | What it does |
|------|--------------|
| `mem_update` | Updates an existing observation by ID |
| `mem_suggest_topic_key` | Suggests a stable topic key for evolving topics |
| `mem_session_start` / `mem_session_end` | Session lifecycle management |
| `mem_stats` | Memory statistics (observation count, project breakdown) |
| `mem_delete` | Deletes an observation by ID |
| `mem_timeline` | Chronological view of observations |
| `mem_capture_passive` | Extracts learnings from conversation passively |
| `mem_merge_projects` | Merges project name variants (CLI equivalent: `engram projects consolidate`) |

</details>

---

## How Project Detection Works

Since v1.11.0, engram reads the git remote URL at startup, normalizes it to lowercase, and uses that as the project name. If it finds similar existing project names, it warns you. This prevents the most common issue -- the same project accumulating memories under slightly different names.

If you're working outside a git repo, engram falls back to the directory name.

---

## Engram y el ámbito workspace

Con `axiom install --scope workspace` (el ámbito predeterminado), Axiom declara el servidor MCP de Engram en el proyecto: `.mcp.json` para Claude Code, `.codex/config.toml` para Codex, el mismo `.mcp.json` para VS Code Copilot, `opencode.json` para OpenCode, etc. No ejecuta `engram setup <agente>`, porque ese comando escribe en la carpeta de usuario del agente. Axiom lo avisa al terminar como acción manual opcional (por ejemplo, `engram setup codex`): ejecútalo solo si quieres además el registro a nivel de usuario, sabiendo que escribe fuera del proyecto. Con `--scope global` se ejecuta como siempre. El binario de Engram sí es una dependencia de máquina y sigue instalándose.

---

## Dos definiciones de Engram en Claude Code: es lo esperado

Claude Code puede avisar de que `engram` está definido en el ámbito de usuario y en el de proyecto. No hay nada que arreglar: Axiom escribe las dos entradas a propósito y el aviso es informativo.

| Ámbito | Fichero | Orden | La escribe |
| --- | --- | --- | --- |
| Usuario | `~/.claude.json` | `engram mcp --tools=agent` | `install` o `sync` con `--scope global`. No se escribe si el plugin `engram@engram` de Claude Code está activado |
| Proyecto | `.mcp.json` de la carpeta del proyecto (la maestra, en un multirepo) | En un multirepo, `engram mcp --tools=agent --project "<proyecto>"`; en las demás topologías (por ejemplo, `monorepo-embedded`), sin `--project` | `install`, `setup` y `sync` con el ámbito workspace (el predeterminado) |

La orden es `engram` o la ruta absoluta de su binario, según qué agente escribió primero el fichero.

### Por qué hay dos

- **La de usuario no fija proyecto.** Es de todos tus proyectos, así que Axiom nunca le añade `--project`.
- **La de proyecto lo fija en un multirepo.** La maestra contiene varios repositorios y no es un repositorio. Sin `--project`, Engram resolvería el proyecto por la carpeta o el remoto git de cada repositorio o worktree, y las memorias de una misma maestra acabarían repartidas en proyectos distintos. El nombre sale de `project_name` en `<maestra>/.engram/config.json`. Si el fichero falta, `setup` lo crea con el nombre de la carpeta maestra en minúsculas; si existe, no lo reescribe.
- **VS Code Copilot comparte el `.mcp.json`.** Su entrada de Engram es la misma que la de Claude Code más `type: "stdio"` y `tools: ["*"]`. Claude Code acepta esas dos claves.

### Qué hacer

Nada. Para ver cuál se usa, ejecuta desde la carpeta del proyecto (la maestra, en un multirepo):

```bash
claude mcp list
claude mcp get engram
```

`claude mcp get engram` muestra el ámbito (`Scope`), el estado, la orden y los argumentos. Si `Args` incluye `--project`, es la entrada de proyecto.

Según la documentación de Claude Code, cuando un servidor está en varios ámbitos prevalece el local, después el de proyecto y por último el de usuario. Axiom no lo ha comprobado en vivo, así que no lo da por cierto. En una comprobación puntual (Claude Code 2.1.341, un `monorepo-embedded` con la misma entrada en los dos ámbitos), `claude mcp get engram` mostró el ámbito de usuario. No se averiguó la causa, por ejemplo si el `.mcp.json` estaba sin aprobar.

### Cuándo sí es un problema

Solo en un multirepo, y solo si Claude Code usa la entrada de usuario, que no lleva `--project`. Entonces Engram resuelve el proyecto por carpeta y las memorias se reparten.

| Síntoma | Causa probable | Qué hacer |
| --- | --- | --- |
| `claude mcp get engram` desde la maestra muestra `Args` sin `--project` | El `.mcp.json` del proyecto no está aprobado en Claude Code, y se usa solo la entrada de usuario | Aprueba los MCP del proyecto: [Aprobar los MCP del proyecto](migracion-sdd-propio.md#3-aprobar-los-mcp-del-proyecto). `axiom doctor` lo avisa como `project:mcp_approval` |
| Las memorias de un mismo proyecto aparecen con varios nombres en `engram projects list` | Sesiones abiertas con la entrada de usuario | Corrige la aprobación y consolida los nombres con `engram projects consolidate` ([Project Management](#project-management)) |

Si solo trabajas con instalaciones por proyecto, puedes retirar la entrada de usuario siguiendo [Migrar de una instalación global a una por proyecto](usage.md#migrar-de-una-instalación-global-a-una-por-proyecto). Esa guía retira toda la configuración global de Axiom, no solo la de Engram.

---

## Full Documentation

For the complete source, configuration options, and contribution guide: [github.com/Gentleman-Programming/engram](https://github.com/Gentleman-Programming/engram)
