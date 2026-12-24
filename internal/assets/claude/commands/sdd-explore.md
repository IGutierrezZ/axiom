---
description: Explore and investigate an idea or feature — reads codebase and compares approaches
---

INIT GUARD:
Before launching this phase, apply the "SDD Init Guard" of `.claude/skills/_shared/sdd-orchestrator-workflow.md` under the workspace; if absent, read `~/.claude/skills/_shared/sdd-orchestrator-workflow.md`. If a copy of the initialization is missing, run `sdd-init` first. The file limits of this command apply to its own phase, never to `sdd-init`; creating a missing `openspec/config.yaml` needs no permission.

If the native `sdd-explore` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-explore/SKILL.md` FIRST, then follow its instructions exactly inline.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Topic to explore: $ARGUMENTS
- Artifact store: the `artifactStore` that `axiom sdd status --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Explore the topic "$ARGUMENTS" in this codebase. Investigate the current state, identify affected areas, compare approaches, and provide a recommendation.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
Read project context (optional):
  mem_search(query: "sdd-init/{project}", project: "{project}") → if found, mem_get_observation(id) for full content
Files copy: `exploration.md` in the change folder, only when the exploration is tied to a named change; a standalone exploration has no files copy.
Engram copy:
  mem_save(title: "sdd/$ARGUMENTS/explore", topic_key: "sdd/$ARGUMENTS/explore", type: "architecture", project: "{project}", capture_prompt: false, content: "{exploration}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.

This is an exploration only — do NOT modify code. During the exploration, `exploration.md` is the only file you may create; `sdd-init` runs before it and is not bound by this limit. Research, save the result as above, and return your analysis.

Return a structured result with: status, executive_summary, detailed_report, artifacts, and next_recommended.
