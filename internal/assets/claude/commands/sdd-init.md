---
description: Initialize SDD context — detects project stack and bootstraps persistence backend
---

If the native `sdd-init` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-init/SKILL.md` FIRST, then follow its instructions exactly inline.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Artifact store: the `artifactStore` that `axiom sdd status --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Initialize Spec-Driven Development in this project. Detect the tech stack, existing conventions, and architecture patterns. Bootstrap persistence for the reported artifact store.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
Files copy: `openspec/config.yaml` and the missing skeleton directories, as the sdd-init skill describes.
An existing `openspec/config.yaml` changes only with the person's approval of that exact change. When delegating, never authorize it yourself, not even to update what is outdated. If the sub-agent returns `blocked` with a proposed change, present it in full, ask the person and STOP; then relaunch quoting the answer.
Engram copy, after detecting the project context:
  mem_save(title: "sdd-init/{project}", topic_key: "sdd-init/{project}", type: "architecture", project: "{project}", capture_prompt: false, content: "{detected context}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.
topic_key enables upserts — re-running init updates, not duplicates.

Return a structured result with: status, executive_summary, artifacts, and next_recommended.
