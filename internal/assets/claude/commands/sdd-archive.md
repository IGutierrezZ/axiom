---
description: Archive a completed SDD change — syncs specs and closes the cycle
---

INIT GUARD:
Before launching this phase, apply the "SDD Init Guard" of `.claude/skills/_shared/sdd-orchestrator-workflow.md` under the workspace; if absent, read `~/.claude/skills/_shared/sdd-orchestrator-workflow.md`. If a copy of the initialization is missing, run `sdd-init` first. The file limits of this command apply to its own phase, never to `sdd-init`; creating a missing `openspec/config.yaml` needs no permission.

If the native `sdd-archive` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-archive/SKILL.md` FIRST, then follow its instructions exactly inline.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Artifact store: the `artifactStore` that `axiom sdd status [change] --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Archive the active SDD change. Read available diagnostics as history, not an archive certificate. Then:

STATUS GATE:
Read `{{AXIOM_SKILLS_DIR}}/_shared/sdd-status-contract.md` and produce structured status before acting. If `$ARGUMENTS` is missing or ambiguous, ask the user to choose and STOP. Do not guess. Use refreshed native SDD status and preserve actual edit permissions. Completed implementation normally recommends archive; an explicit archive request may close unfinished work without a verification certificate. Missing, stale, malformed, or failed optional reports and unfinished tasks do not gate archive. Preserve their bytes and report unresolved work honestly. If status reports `workspace-planning`, STOP and explain that workspace archive is not supported in this slice. Carry `contextFiles`, task progress, dependency states, and `actionContext` into the native sub-agent prompt when delegating.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
Read each dependency at the locator native status reports in `artifactPaths`: a path is read as a file; a topic key needs mem_search followed by mem_get_observation(id), because mem_search returns 300-char PREVIEWS, not full content.
Read every available artifact: proposal, spec, design, tasks, and verify-report (topic keys `sdd/{change-name}/{artifact}`). Missing reports do not gate archive.
Record in the archive report the locator of every artifact read and, when the store includes Engram, the observation IDs found with mem_search, for traceability.
Treat `verify-report` and `apply-progress` as intermediate snapshots: the archive report records the state at close per the skill's Final-State Authority section, and explicit final-state facts in your launch prompt outrank stale snapshot claims.

Archival is a MECHANICAL filesystem operation: copy/move artifacts with `cp -R`/`mv`/`git mv` via the shell only — NEVER via model Read/Write, which can truncate bytes silently while reporting success. After every copy/move, run `diff -r` (source vs. destination, archive-report additive-only) and include its verbatim output in the result; an empty diff is the only passing evidence, and a skipped/missing `diff -r` FAILS the phase. If shell access is unavailable, STOP and report `blocked` — do NOT fall back to Read/Write copying.
Save the archive report. Files copy: in the archived change folder, as the sdd-archive skill describes. Engram copy:
  mem_save(title: "sdd/{change-name}/archive-report", topic_key: "sdd/{change-name}/archive-report", type: "architecture", project: "{project}", capture_prompt: false, content: "{archive report with observation IDs}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.

Then:
1. Sync delta specs into main specs (source of truth)
2. Move the change folder to archive with date prefix
3. Verify the archive is complete

Return a structured result with: status, executive_summary, artifacts, and next_recommended.
