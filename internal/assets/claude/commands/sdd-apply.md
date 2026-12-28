---
description: Implement SDD tasks — writes code following specs and design
---

INIT GUARD:
Before launching this phase, apply the "SDD Init Guard" of `.claude/skills/_shared/sdd-orchestrator-workflow.md` under the workspace; if absent, read `~/.claude/skills/_shared/sdd-orchestrator-workflow.md`. If a copy of the initialization is missing, run `sdd-init` first. The file limits of this command apply to its own phase, never to `sdd-init`; creating a missing `openspec/config.yaml` needs no permission.

If the native `sdd-apply` sub-agent is available, delegate this command to it.
Otherwise, read the skill file at `{{AXIOM_SKILLS_DIR}}/sdd-apply/SKILL.md` FIRST, then follow its instructions exactly inline.

The sdd-apply skill (v2.0) supports TDD workflow (RED-GREEN-REFACTOR cycle) when `tdd: true` is configured in the task metadata. When TDD is active, write a failing test first, then implement the minimum code to pass, then refactor.

CONTEXT:
- Working directory: Detect agent-side before proceeding by running `git rev-parse --show-toplevel` with the Bash tool; if that fails, run `pwd` with the Bash tool.
- Current project: Derive agent-side from the detected working directory basename. Do not use slash-command shell interpolation for this value.
- Artifact store: the `artifactStore` that `axiom sdd status [change] --cwd <repo> --json` reports. Never ask for it, detect it, or default it; if the status does not report one, say so and STOP. Pass it to the native sub-agent when delegating.

TASK:
Implement the remaining incomplete tasks for the active SDD change.

STATUS GATE:
Read `{{AXIOM_SKILLS_DIR}}/_shared/sdd-status-contract.md` and produce structured status before acting. If `$ARGUMENTS` is missing or ambiguous, ask the user to choose and STOP. Do not guess. Continue only when status says apply is `ready`, spec/design/tasks exist, and `actionContext` allows implementation edits. If status reports `workspace-planning` with no allowed edit roots, STOP before launching apply or editing inline. Carry `contextFiles`, task progress, dependency states, and `actionContext` into the native sub-agent prompt when delegating.

PERSISTENCE:
Follow `{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md` for the reported `artifactStore`. With `hybrid`, write BOTH copies, the files and the Engram observation, and read each one back. If one write fails, keep the other and report the missing copy as partial persistence.
Read each dependency at the locator native status reports in `artifactPaths`: a path is read as a file; a topic key needs mem_search followed by mem_get_observation(id), because mem_search returns 300-char PREVIEWS, not full content.
Required: spec, design, and tasks (topic keys `sdd/{change-name}/spec`, `sdd/{change-name}/design`, `sdd/{change-name}/tasks`).
Previous progress, before starting work: look for apply-progress in every copy the reported store keeps, the file at `artifactPaths.applyProgress` and the topic key `sdd/{change-name}/apply-progress`. With `hybrid`, one copy is enough when the other is missing. Read it in full, skip completed tasks, and MERGE it when saving.
Files copy: mark each completed task [x] in the tasks file and save the cumulative progress report as `openspec/changes/{change-name}/apply-progress.md`.
Engram copy, as you complete tasks:
  mem_search(query: "sdd/{change-name}/tasks", project: "{project}") → tasks_id
  mem_update(id: {tasks_id}, expected_project: "{project}", content: "{updated tasks with [x] marks}")
  mem_save(title: "sdd/{change-name}/apply-progress", topic_key: "sdd/{change-name}/apply-progress", type: "architecture", project: "{project}", capture_prompt: false, content: "{cumulative progress report}")
  Set capture_prompt: false when the Engram tool schema supports it; if an older schema rejects or does not expose the field, omit it rather than failing.

For each task:
1. Read the relevant spec scenarios (acceptance criteria)
2. Read the design decisions (technical approach)
3. Read existing code patterns in the project
4. Write the code (if TDD is enabled: write failing test first, then implement, then refactor)
5. Mark the task as complete [x]

Return a structured result with: status, executive_summary, detailed_report (files changed), artifacts, and next_recommended.

SDD CONTINUATION:
Return control to the parent orchestrator. Apply itself never routes to review — `nextRecommended` proceeds to `archive` once tasks are complete; verification is optional.

Never auto-launch Judgment Day.
