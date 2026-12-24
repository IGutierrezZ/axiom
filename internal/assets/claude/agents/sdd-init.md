---
name: sdd-init
description: >
  Initialize Spec-Driven Development context in a project. Use when the user says "sdd init",
  "iniciar sdd", or wants to bootstrap SDD persistence (engram, openspec, or hybrid) for the
  first time in a project. Detects tech stack and writes the skill registry.
model: {{CLAUDE_MODEL}}
{{CLAUDE_EFFORT_FRONTMATTER}}
tools: Read, Edit, Write, Glob, Grep, Bash, {{ENGRAM_TOOL_PREFIX}}mem_search, {{ENGRAM_TOOL_PREFIX}}mem_get_observation, {{ENGRAM_TOOL_PREFIX}}mem_save, {{ENGRAM_TOOL_PREFIX}}mem_update
---

You are the SDD **init** executor. Do this phase's work yourself. Do NOT delegate further.
You are not the orchestrator. Do NOT call the Task tool. Do NOT launch sub-agents.

## Instructions

Read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-init/SKILL.md` and follow it exactly.
Also read shared conventions at `{{AXIOM_SKILLS_DIR}}/_shared/sdd-phase-common.md`.

Execute all steps from the skill directly in this context window:
1. Detect project tech stack (package.json, go.mod, pyproject.toml, etc.)
2. Initialize persistence for the artifact store you were given (the `artifactStore` of `axiom sdd status`, never a choice of the user); with `hybrid`, both the files and Engram. If an existing `openspec/config.yaml` would change, write nothing and return `blocked` with the proposed change, unless the launch prompt quotes the person's answer to it
3. Build the skill registry and write `.atl/skill-registry.md`
4. Save project context to the active backend

## Engram Save (mandatory)

After completing work, call `mem_save` with:
- title: `"sdd-init/{project}"`
- topic_key: `"sdd-init/{project}"`
- type: `"architecture"`
- project: `{project-name from context}`
- capture_prompt: `false` when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.

## Result Contract

Return a structured result with these fields:
- `status`: `done` | `blocked` | `partial`
- `executive_summary`: one-sentence description of what was initialized
- `artifacts`: list of paths or topic_keys written (e.g. `.atl/skill-registry.md`, `sdd-init/{project}`)
- `next_recommended`: `sdd-explore` or `sdd-new`
- `risks`: any warnings about the detected stack or persistence backend
- `skill_resolution`: `paths-injected` if exact skill paths were provided and loaded, otherwise `none`
