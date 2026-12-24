---
description: Validate implementation matches specs, design, and tasks
---

INIT GUARD:
Before launching this phase, apply the "SDD Init Guard" of `.claude/skills/_shared/sdd-orchestrator-workflow.md` under the workspace; if absent, read `~/.claude/skills/_shared/sdd-orchestrator-workflow.md`. If a copy of the initialization is missing, run `sdd-init` first. The file limits of this command apply to its own phase, never to `sdd-init`; creating a missing `openspec/config.yaml` needs no permission.

If the native `sdd-verify` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-verify/SKILL.md` FIRST, then follow its instructions exactly inline.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Artifact store: the `artifactStore` that `axiom sdd status [change] --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Verify the active SDD change. Read the available proposal, specs, design, and tasks artifacts. Then:

This is optional practical verification, including partial diagnostics, with no review-state prerequisite. Report findings without an automatic review/refuter/fix loop. After verify returns, rerun native SDD status and route only from its refreshed `nextRecommended`. Completed implementation normally proceeds toward archive regardless of diagnostic findings; unfinished implementation normally returns to apply.

STATUS GATE:
Read `{{AXIOM_SKILLS_DIR}}/_shared/sdd-status-contract.md` and produce structured status before acting. If `$ARGUMENTS` is missing or ambiguous, ask the user to choose and STOP. Do not guess. Missing inputs limit conclusions, not useful partial diagnostics; report missing artifacts and unavailable checks honestly, and never invent passing checks or completed tasks. If status reports `workspace-planning`, STOP and explain that full workspace implementation verification is not supported in this slice. Carry `contextFiles`, task progress, dependency states, and `actionContext` into the native sub-agent prompt when delegating.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
Read each dependency at the locator native status reports in `artifactPaths`: a path is read as a file; a topic key needs mem_search followed by mem_get_observation(id), because mem_search returns 300-char PREVIEWS, not full content.
Read the available spec, design, and tasks (topic keys `sdd/{change-name}/spec`, `sdd/{change-name}/design`, `sdd/{change-name}/tasks`); do not invent IDs or paths for missing artifacts.
Files copy: the verification report in the change folder.
Engram copy:
  mem_save(title: "sdd/{change-name}/verify-report", topic_key: "sdd/{change-name}/verify-report", type: "architecture", project: "{project}", capture_prompt: false, content: "{verification report}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.

Then:
1. Report observed completed and unfinished tasks without changing their state.
2. Check correctness — does code match specs?
3. Check coherence — were design decisions followed?
4. Run tests and build (real execution)
5. Build the spec compliance matrix

Return a structured verification report with: status, executive_summary, detailed_report, artifacts, and next_recommended.
