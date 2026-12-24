---
description: Guided SDD walkthrough — onboard a user through the full SDD cycle using their real codebase
---

INIT GUARD:
Before launching this phase, apply the "SDD Init Guard" of `.claude/skills/_shared/sdd-orchestrator-workflow.md` under the workspace; if absent, read `~/.claude/skills/_shared/sdd-orchestrator-workflow.md`. If a copy of the initialization is missing, run `sdd-init` first. The file limits of this command apply to its own phase, never to `sdd-init`; creating a missing `openspec/config.yaml` needs no permission.

If the native `sdd-onboard` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-onboard/SKILL.md` FIRST, then follow its instructions exactly inline.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Artifact store: the `artifactStore` that `axiom sdd status --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Guide the user through a complete SDD cycle using their actual codebase. This is a real change with real artifacts, not a toy example. The goal is to teach by doing — walk through exploration, proposal, spec, design, tasks, apply, verify, and archive.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
This applies to every artifact of the guided cycle. The onboarding progress itself is session state and lives only in Engram; save it as you go:
  mem_save(title: "sdd-onboard/{project}", topic_key: "sdd-onboard/{project}", type: "architecture", project: "{project}", capture_prompt: false, content: "{onboarding state}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.
topic_key enables upserts — re-running updates, not duplicates.

Return a structured result with: status, executive_summary, artifacts, and next_recommended.
