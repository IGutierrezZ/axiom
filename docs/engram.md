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

## Full Documentation

For the complete source, configuration options, and contribution guide: [github.com/Gentleman-Programming/engram](https://github.com/Gentleman-Programming/engram)
