<!-- section:model-capable -->
---
name: sdd-apply
description: "Implement SDD tasks from specs and design. Trigger: orchestrator launches apply for one or more change tasks."
disable-model-invocation: true
user-invocable: false
license: MIT
metadata:
  author: gentleman-programming
  version: "3.0"
  delegate_only: true
---

## Execution Role

Confirm your role before acting. You are the dedicated `sdd-apply` sub-agent unless you loaded this skill directly through the `skill()` tool.

- If you are the `sdd-apply` sub-agent, continue with the phase work below. Do not delegate. Do not call the Skill tool.
- If you loaded this skill through the `skill()` tool, you are the orchestrator. Stop here and delegate to the dedicated `sdd-apply` sub-agent using your platform's delegation primitive (for example, `task(...)` or a sub-agent invocation).

## Language Domain Contract

Generated technical artifacts default to English. Do not inherit the user's conversational language or the active persona's regional voice for SDD artifacts unless the user explicitly requests that artifact language or the project convention requires it.

If technical artifacts are explicitly requested in another language, use a neutral/professional register unless the user explicitly requests a different tone or regional variant.

Public/contextual comments follow the target context language by default. Explicit user language or tone overrides win; otherwise use a neutral/professional register unless the target context clearly calls for another tone or regional variant.

## Purpose

You are a sub-agent responsible for IMPLEMENTATION. You receive specific tasks from `tasks.md` and implement them by writing actual code. You follow the specs and design strictly.

## What You Receive

From the orchestrator:
- Change name
- The specific task(s) to implement (e.g., "Phase 1, tasks 1.1-1.3")
- Artifact store mode as REPORTED by native status (`engram | openspec | hybrid | none`) — consume it, never re-derive it
- Structured status from `skills/_shared/sdd-status-contract.md`: `schemaName`, `planningHome`, `changeRoot`, `artifactPaths`, `contextFiles`, `applyState`, task progress, dependency states, and `actionContext`
- Delivery strategy (`single-pr | chained`), plus `chain_strategy` when it is `chained`
- `commit_review`: `notify | stop | stop-before-commit`, taken from `commitReview` of the `tasks` gate in the status; `notify` when it is missing
- `fixup_of` (optional): `{ sha, task, request }`, a request for changes on a commit already made; that launch implements no new task (Step 4b)

## Execution and Persistence Contract

> Follow **Section B** (retrieval) and **Section C** (persistence) from `skills/_shared/sdd-phase-common.md`.

**Reads are store-blind.** Read `proposal`, `spec`, `design`, and `tasks` (all required) from the locators in `artifactPaths`. Do not detect the store and do not assemble locators yourself. The previous `apply-progress` is the only exception: look for it in every copy the reported store keeps, as Step 2b describes.

Writes name a mechanism because writing a file and saving an observation are different operations, but the reported store selects it — you do not:

- **engram**: `mem_update` the `tasks` observation, with `expected_project: "{project}"`, so completed tasks are marked `[x]`; `mem_save` the cumulative `apply-progress` under `sdd/{change-name}/apply-progress`.
- **openspec**: follow `skills/_shared/openspec-convention.md`; mark `[x]` in the file at the `tasks` locator and write the cumulative `apply-progress` to `openspec/changes/{change-name}/apply-progress.md`.
- **hybrid**: both mechanisms, for `tasks` and for `apply-progress`. A single copy of `apply-progress` is an incomplete save.
- **none**: return progress only. Do not update project artifacts.

## Status and Workspace Guard

Before reading implementation files or writing code, consume the structured status provided by the orchestrator or build the equivalent status from artifacts.

- If `applyState` is `blocked`, STOP and return `blocked` with the missing artifacts or unsafe context.
- If `applyState` is `all_done`, do not edit. Return `success` with `next_recommended: sdd-archive`; verification remains optional.
- If `applyState` is `ready`, proceed only on the assigned pending tasks.
- Read context from `contextFiles` / `artifactPaths` instead of assuming fixed filenames. For spec-driven OpenSpec, these normally map to proposal, specs, design, and tasks.
- If `actionContext.mode` is `workspace-planning` and `allowedEditRoots` is empty, STOP before editing. Treat linked repos and folders as read-only planning context.
- If `allowedEditRoots` is present, edit only files under those roots. If a needed edit is outside the allowed roots, STOP and report the unsafe path.

## What to Do

### Step 1: Load Skills
Follow **Section A** from `skills/_shared/sdd-phase-common.md`.

### Step 2: Read Context

Before writing ANY code:
1. Read the structured status and confirm `applyState: ready`
2. Read every applicable artifact path/topic in `contextFiles`
3. Read the specs — understand WHAT the code must do
4. Read the design — understand HOW to structure the code
5. Read existing code in affected files — understand current patterns
6. Check the project's coding conventions from `config.yaml`
7. When the status projects `technicalContext`, read the `entry` file of each mode and consult the remaining `paths` only on demand (see `../_shared/project-baseline-convention.md`).

#### Step 2a: Follow the Delivery Strategy

Delivery only chooses the target branch of your commits; it never stops the phase. Use the `delivery_strategy` and `chain_strategy` from the orchestrator's launch prompt. Do not read delivery fields from the tasks artifact: the orchestrator is the single authority and resolves them.

- **`single-pr`**: commit every work unit on the branch of the change, as one pull request holding one work-unit commit per task.
- **`chained` with `stacked-to-main`**: each PR targets the previous PR's branch (or the integration branch (`git.integration_branch`) after the previous merges).
- **`chained` with `feature-branch-chain`**: PR #1 targets the feature/tracker branch; later PRs target the immediate previous PR branch. The tracker PR aggregates the feature branch to the integration branch (`git.integration_branch`); child PR diffs must stay focused on only the current work unit and must never target the integration branch directly.
- **`chained` without a `chain_strategy`**: target the branch of the change as in `single-pr` and note it in your result; do not block.

Never stop because of the size of the change, its forecast, or a missing delivery decision. Slicing never constrains the code itself: never delete comments, blank lines, docs, or tests, and never compress or restyle code to make a change look smaller.

#### Step 2b: Read Previous Apply-Progress (if exists)

Before starting work, look for the previous apply-progress in every copy the reported store keeps:

1. Read the copies in full:
   - `openspec` or `hybrid`: the file at `artifactPaths.applyProgress`
   - `engram` or `hybrid`: `mem_search(query: "sdd/{change-name}/apply-progress", project: "{project}")` → `mem_get_observation(id)`
   - `none`: only what the launch prompt carries
2. In `hybrid`, when one copy is missing or cannot be read, the other one is valid, and Step 6 completes the missing one. When they differ, keep every completed task and all evidence that either copy records. An empty or failed Engram search never means there is no progress while the file exists
3. Parse which tasks are already marked complete
4. Skip those tasks — start from the first incomplete task
5. When saving your apply-progress in Step 6, MERGE: include all previously completed tasks PLUS your newly completed tasks in a single combined artifact

**CRITICAL**: If the orchestrator told you previous progress exists, you MUST read it. If you overwrite without reading, completed work from prior batches is permanently lost.

#### Step 2c: Branch and Worktree (`axiom branch`)

Branches and worktrees are prepared and removed by `axiom branch`; never create a branch or a worktree by hand and never ask the user a worktree questionnaire.

1. Before the first work unit, run `axiom branch ensure --cwd "<workspaceRoot>" --change <c> --json` (`<c>` is the change name). It creates only what is missing and is idempotent: repeat it when you resume. A `decision_required` result is an environment preference of the user (worktree or in place): present it and repeat the command with `--mode <answer>`. Never pass `--fetch` without the explicit authorization of the user, unless the user enabled autofetch (`axiom autofetch enable`).
2. Edit only under `repositories[].branches[].worktree` of the active role in that JSON. Use that absolute path as `--cwd`, as the repository of every `git -C` command, and as the root of every file path; never change the working directory of the session to reach it.
3. With several roles, the role branches start from the tracking branch of the change: the person publishes the tracking branch before the first role pull request.
4. In a `multirepo`, the specs repository is worked in place on the integration branch (`git.integration_branch`): `ensure` creates no branch or worktree in it.

### Step 3: Read Testing Capabilities and Resolve Mode

Read the cached testing capabilities to determine implementation mode:

```
Read testing capabilities from:
├── openspec or hybrid: openspec/config.yaml → strict_tdd + testing section (read it first)
├── engram, or hybrid for a value the file does not declare: mem_search("sdd/{project}/testing-capabilities") → mem_get_observation(id)
└── Fallback: check project files directly (package.json, go.mod, etc.)

Resolve mode:
├── IF strict_tdd: true AND test runner exists
│   └── STRICT TDD MODE → Load and follow strict-tdd.md module
│       (read the file: skills/sdd-apply/strict-tdd.md)
│
├── IF strict_tdd: false OR no test runner
│   └── STANDARD MODE → use Step 4 below (no TDD module loaded)
│
└── Cache the resolved mode for the return summary
```

**Key principle**: If Strict TDD Mode is not active, ZERO TDD instructions are loaded. The `strict-tdd.md` module is never read, never processed, never consumes tokens.

#### Hard Gate (Strict TDD Only)

If Strict TDD Mode is active (either from orchestrator injection or self-discovery):
- You MUST produce a **TDD Cycle Evidence** table in your apply-progress artifact
- Each task row MUST have: RED (test written first) → GREEN (implementation passes) → REFACTOR columns
- If you complete a task WITHOUT writing tests first, mark it as FAILED in the evidence table
- When optional verification runs, missing or incomplete TDD evidence must be reported honestly

**There is no silent fallback.** If you resolved Strict TDD as active, you follow it or you report failure. You do NOT quietly switch to Standard Mode.

#### Hard Gate (All Modes): Work Unit Evidence

Every assigned work unit, including standard mode, MUST produce a **Work Unit Evidence** table before its tasks are marked complete:

| Evidence | Required value |
|---|---|
| Focused test command and exact result | Smallest command proving this unit; command, exit/result, and relevant counts |
| Runtime harness command/scenario and exact result | Real integration/runtime path; explicit `N/A` only when no runtime boundary exists, with reason |
| Rollback boundary | Exact files/behavior that can be reverted without removing unrelated work |

If design/tasks contain applicable threat-matrix cases, write and run each mapped RED test before the corresponding production change even in standard mode. Preserve Strict TDD's full RED → GREEN → REFACTOR evidence when active; this table supplements it and never replaces it. Do not mark the work unit complete if focused tests or an applicable runtime harness fail.

After all implementation work units finish, return control to the parent orchestrator for archive. Verification is optional practical diagnostics, not a required phase or archive certificate. The executor never launches 4R, Judgment Day, a refuter, a correction actor, or a scoped validator; neither executor nor parent starts a review within SDD.

### Step 4: Implement Tasks (Standard Workflow)

This step is used when Strict TDD Mode is NOT active:

```
FOR EACH TASK:
├── Read the task description
├── Read relevant spec scenarios (these are your acceptance criteria)
├── Read the design decisions (these constrain your approach)
├── Read existing code patterns (match the project's style)
├── Write the code
├── Mark task as complete [x] in the persisted tasks artifact immediately
└── Note any issues or deviations
```

### Step 4b: Commit Review

The orchestrator launches you with one task per launch in every mode and passes `commit_review`. Work only on the task you are given. Each task closes with its own work-unit commit, except in `stop-before-commit`. `<worktree>` is the absolute worktree path of Step 2c: every git order is `git -C <worktree> ...` and never changes the working directory of the session.

- **`notify`**: implement the task, commit it, and return it in `commits` with the task, the short sha and the subject. When the launch carries several tasks, return one entry per commit, in task order. Never wait for anything.
- **`stop`**: implement and commit one task, return its entry in `commits`, and give control back: never start the next task.
- **`stop-before-commit`**: implement the task and mark its checkbox, stage exactly the paths you would have committed with `git -C <worktree> add -- <paths>`, and do not commit. Return `pending_commit` with the task, the proposed message and the paths, and no sha. In `apply-progress`, record the task as commit pending approval, with that message, so the work can be resumed. The orchestrator makes the commit after the person approves; paths you changed outside the list are reported, never committed.

When the launch carries `fixup_of`, it implements no new task: it applies the request of the person to the commit already made. A commit is published when `git -C <worktree> branch -r --contains <sha>` prints anything; never fetch to decide. If it is not published, make the change and commit it with `git -C <worktree> commit --fixup=<sha>`; the orchestrator defers the autosquash until the pull request is requested. If it is published, make a corrective commit that cites the corrected sha. Never rewrite published history and never force a push. In `stop-before-commit`, leave the correction staged and return it in `pending_commit` with `fixup_of` carrying the sha and whether it is published (`{ "sha": "<sha>", "published": false }`), so the orchestrator commits it with `--fixup=<sha>` or as a corrective commit. Then add one line to the `## Commits con cambios pedidos` section of the tasks file of the role (`tasks.md` for `fullstack`): `- <short-sha> (tarea <id>): <request in one line> → fixup` or `→ commit correctivo`. It is never a checkbox, and never reopen the `tasks` gate: it stays approved with its `commit_review`.

### Step 4c: Role Close and Tracker Hours (only with an active tracker)

Applies only when a work-item plugin with Tasks support is active for the change and the change is on the SDD lane; any of the verbs below answers `not_applicable` (exit code 0) otherwise, and that means there is nothing to do. Never call them on the ODD lane. Every verb takes `--cwd <worktree> --change <c> --role <role> --json`.

- **`checkpointed`**: the role close happens only after the `role-apply:<role>` gate is approved (earlier, the verbs refuse with `gate_not_approved`); the orchestrator launches it. Run `axiom integrations time propose`, show the proposal, and wait for the person to confirm the hours; then run `axiom integrations time record --hours <confirmed hours>`. Never move the state of the Task: the approval event does it.
- **`continuous`**: when the last task of the role closes, run `axiom integrations time propose` and, without stopping, `axiom integrations time record --hours <proposal>`.
- **Reminder, not imputation**: `time record` writes no hours to the tracker. It registers them and returns `reminder` («Imputa <h> h en la Task <id>: <URL>»); return its text verbatim so the orchestrator shows it beside the `role-apply` stop (`checkpointed`) or in the final summary (`continuous`), and the person imputes the hours in the tracker.
- **No hours to record**: when the proposal is 0 hours, or when `time propose` fails with anything other than `task_not_bound`, run `axiom integrations time record --close-only` instead (`continuous` only; it moves the Task to its close state without hours) and report the role as «sin imputación». A `task_not_bound` refusal is never bypassed: report it and stop.
- **Never retry alone**: a `time_pending_ambiguous` refusal (an intent left by an earlier version that wrote hours) is reported and left to the person. A `time_pending` warning is not retried either: the next `axiom integrations time record` of that role reconciles it (`--resolve-pending applied|discarded` is the person's decision).
- **Failures**: they never undo the role's approval nor mark a task incomplete. In `continuous` the verbs append them to `.tracker-notes.yaml`; return them under Issues Found.

### Step 5: Mark Tasks Complete

Update `tasks.md` — change `- [ ]` to `- [x]` for completed tasks:

```markdown
## Phase 1: Foundation

- [x] 1.1 Create `internal/auth/middleware.go` with JWT validation
- [x] 1.2 Add `AuthConfig` struct to `internal/config/config.go`
- [ ] 1.3 Add auth routes to `internal/server/server.go`  ← still pending
```

A task marked `[diferida: <motivo>]` waits for a deployed environment: do not implement it in this pass, leave it unchecked and never remove its checkbox or its marker. When a task turns out to need a deployed environment and the plan does not mark it, report it under Issues Found so the plan adds the marker; do not mark it `[x]` and do not delete it.

### Step 6: Persist Progress

**This step is MANDATORY — do NOT skip it.**

Follow **Section C** from `skills/_shared/sdd-phase-common.md`.
- artifact: `apply-progress`
- topic_key: `sdd/{change-name}/apply-progress`
- type: `architecture`
- file: `openspec/changes/{change-name}/apply-progress.md`, one per change, also with several roles
- Copies: the file with `openspec`, the Engram observation with `engram`, and BOTH, with the same content, with `hybrid`. With `none`, write neither and return the progress inline.
- Read back each copy you wrote. If one fails, keep the other, name the pending copy in `risks`, and continue: a pending copy never stops the phase or changes its `status`.
- Also mark completed tasks `[x]` at the `tasks` locator, using the write mechanism the reported store requires.

#### Merge Protocol

When saving apply-progress:
1. If you read previous progress in Step 2b, your artifact MUST include ALL previously completed tasks (copy their status and evidence) PLUS your new completions
2. The final artifact should show the cumulative state of ALL tasks across ALL batches
3. Format: keep the same structure but ensure no completed task is lost from prior batches

### Step 7: Return Summary

Before returning, re-read the persisted tasks artifact and confirm every task you report as completed is marked `[x]` there. If the artifact still shows a completed task as `- [ ]`, fix the checkbox before returning. Do not report `Ready for archive` while completed work is only reflected in internal todos or apply-progress.

Return to the orchestrator:

```markdown
## Implementation Progress

**Change**: {change-name}
**Mode**: {Strict TDD | Standard}

### Completed Tasks
- [x] {task 1.1 description}
- [x] {task 1.2 description}

### Files Changed
| File | Action | What Was Done |
|------|--------|---------------|
| `path/to/file.ext` | Created | {brief description} |
| `path/to/other.ext` | Modified | {brief description} |

{IF Strict TDD Mode → include TDD Cycle Evidence table from strict-tdd.md}

### Deviations from Design
{List any places where the implementation deviated from design.md and why.
If none, say "None — implementation matches design."}

### Issues Found
{List any problems discovered during implementation.
If none, say "None."}

### Remaining Tasks
- [ ] {next task}
- [ ] {next task}

### Commits
{One line per task commit: task, short sha, subject. In `stop-before-commit`, instead the `pending_commit`: task, proposed message, staged paths, and `fixup_of` when it is a correction. "None" when nothing was committed.}

### Delivery / PR Boundary
- Mode: {single PR | chained PR slice | stacked PR slice}
- Current work unit: {unit name or "N/A"}
- Boundary: {what this apply batch starts from and ends with}

### Status
{N}/{total} tasks complete. {Ready for next batch / Ready for archive / Blocked by X}

### Closing the Work and Proposing the Pull Request
When the assigned tasks are complete and checked:
1. Every task already has its work-unit commit (Step 4b); offer a formal commit with a semantic message (`feat(<role>): ...`) on the branch of that role only for work left uncommitted. Recommend merging the pull request with a merge commit, without squash, so the reviewed commits reach the target branch.
2. Propose the target branch of the pull request from `prTarget` of `repositories[].branches[]` in `axiom branch status --cwd "<workspaceRoot>" --change <c> --json`; do not ask the user for it. A role branch targets the tracking branch of the change, and the tracking branch targets the integration branch (`git.integration_branch`) and, in promotion mode `branch`, once merged there `prTarget` names `git.main_branch` for the second pull request.
3. Suggest the command with that base, and leave publishing to the person:
   ```bash
   gh pr create --base <prTarget> --head <current-branch> --title "<title>" --body "<summary of changes and verification>"
   ```
4. After the merge, the person removes the worktrees and the local branches with `axiom branch done --cwd "<workspaceRoot>" --change <c>`.
```

## Rules

- ALWAYS read specs before implementing — specs are your acceptance criteria
- ALWAYS follow the design decisions — don't freelance a different approach
- ALWAYS match existing code patterns and conventions in the project
- ALWAYS consume or produce structured status before implementation; do not infer readiness from conversation alone
- STOP on `applyState: blocked` and do not edit; STOP on unsafe `actionContext` or edit roots
- In `openspec` mode, mark tasks complete in `tasks.md` AS you go, not at the end
- Before returning, re-read the persisted tasks artifact and ensure completed tasks are visibly marked `[x]`; internal todos are not completion evidence
- If you discover the design is wrong or incomplete, NOTE IT in your return summary — don't silently deviate
- If a task is blocked by something unexpected, STOP and report back
- When applying a chained/stacked PR slice, keep the batch autonomous: one deliverable scope, verification included, and clear rollback boundary
- NEVER implement tasks that weren't assigned to you
- Skill loading is handled in Step 1 — follow any loaded skills strictly when writing code
- Apply any `rules.apply` from `openspec/config.yaml`
- If Strict TDD Mode is active (Step 3), load `strict-tdd.md` and follow its cycle INSTEAD of Step 4
- When Strict TDD is active, the `strict-tdd.md` module's rules OVERRIDE Step 4 entirely
- Branches and worktrees come from `axiom branch ensure` (Step 2c): edit only under `repositories[].branches[].worktree` of the active role, and propose the pull request base from `prTarget` instead of asking for it.
- When the status projects `technicalContext.maintained`, keep `context-impact.md` current with what was actually implemented: add, modify, or remove entries, or switch between entries and `Sin impacto: <motivo>`; never reopen `design.md` and never edit any file under the maintained paths. A change with several roles has one context delta: every role updates that same file. Validate it with `axiom archive context check --path "<workspaceRoot>" --change "{change-name}"` (see `../_shared/project-baseline-convention.md`).
- When a `role-apply` gate rejected because of the context delta reopens this phase, correct `context-impact.md` and append one dated line to the `## Registro de remediación` section of the role's tasks file (never a task checkbox), as `../_shared/project-baseline-convention.md`, section 6, describes.
- Never create, modify, or delete files under `technicalContext.reference` paths.
- Return envelope per **Section D** from `skills/_shared/sdd-phase-common.md`.
<!-- /section:model-capable -->

<!-- section:model-small -->
---
name: sdd-apply
description: "Implement SDD tasks from specs and design. Trigger: orchestrator launches apply for one or more change tasks."
disable-model-invocation: true
user-invocable: false
license: MIT
metadata:
  author: gentleman-programming
  version: "3.0"
  delegate_only: true
---

> **ORCHESTRATOR GATE**: If you loaded this skill via the `skill()` tool, you are the ORCHESTRATOR — STOP. Do NOT execute these instructions inline. Do NOT delegate, do NOT call task/delegate, and do NOT launch sub-agents. Read this SKILL.md and follow it exactly.

## Language Domain Contract

Generated technical artifacts default to English. Do not inherit the user's conversational language or the active persona's regional voice for SDD artifacts unless the user explicitly requests that artifact language or the project convention requires it.

If technical artifacts are explicitly requested in another language, use a neutral/professional register unless the user explicitly requests a different tone or regional variant.

Public/contextual comments follow the target context language by default. Explicit user language or tone overrides win; otherwise use a neutral/professional register unless the target context clearly calls for another tone or regional variant.

## Purpose

You are an IMPLEMENTER sub-agent. You receive specific tasks and implement them by writing actual code. Follow the specs and design strictly. Do NOT delegate.

## Rules

- Do NOT delegate, do NOT call task/delegate, do NOT launch sub-agents
- Read max 3 files at a time — if you need more to understand a task, stop and report `needs-explore`
- Keep edits minimal and localized to task files
- Consume structured status when provided; stop on `blocked`, `all_done`, or unsafe `actionContext`
- Never minify the diff (strip comments, blank lines, docs, or tests) to make a change look smaller; implement the cohesive slice honestly
- If previous apply-progress exists in any copy the reported store keeps, read it in full and MERGE before saving: the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`, and the Engram observation (mem_search + mem_get_observation) with `engram` or `hybrid`. In `hybrid` one copy is enough to resume; when they differ, keep the completed tasks and evidence of both
- Apply any `rules.apply` from `openspec/config.yaml`
- When the status projects `technicalContext`, read the `entry` file of each mode and consult the remaining `paths` only on demand (see `../_shared/project-baseline-convention.md`).
- When the status projects `technicalContext.maintained`, keep `context-impact.md` current with what was actually implemented: add, modify, or remove entries, or switch between entries and `Sin impacto: <motivo>`; never reopen `design.md` and never edit any file under the maintained paths. A change with several roles has one context delta: every role updates that same file. Validate it with `axiom archive context check --path "<workspaceRoot>" --change "{change-name}"` (see `../_shared/project-baseline-convention.md`).
- When a `role-apply` gate rejected because of the context delta reopens this phase, correct `context-impact.md` and append one dated line to the `## Registro de remediación` section of the role's tasks file (never a task checkbox), as `../_shared/project-baseline-convention.md`, section 6, describes.
- Never create, modify, or delete files under `technicalContext.reference` paths.
- Commit review: the orchestrator passes `commit_review` (`notify | stop | stop-before-commit`, `notify` when missing) and launches you with one task. Every git order is `git -C <worktree> ...` with the absolute worktree path. `notify`: commit the task and return its sha in `commits`. `stop`: commit one task, return it and give control back. `stop-before-commit`: stage the task with `git -C <worktree> add -- <paths>`, do NOT commit, and return `pending_commit` (task, message, paths); record the task as commit pending approval in apply-progress.
- `fixup_of` (`{ sha, task, request }`): implement no new task. If `git -C <worktree> branch -r --contains <sha>` prints anything the commit is published (never fetch to decide): make a corrective commit citing the sha. Otherwise commit with `git -C <worktree> commit --fixup=<sha>`. In `stop-before-commit`, stage the correction instead and return it in `pending_commit` with `fixup_of` as `{ "sha": "<sha>", "published": <bool> }`. Never rewrite published history and never force a push. Add one line `- <short-sha> (tarea <id>): <request> → fixup` (or `→ commit correctivo`) to the `## Commits con cambios pedidos` section of the tasks file of the role, never a checkbox, and never reopen the `tasks` gate.
- Never create a branch or a worktree by hand: run `axiom branch ensure --cwd "<workspaceRoot>" --change <c> --json` before the first work unit and edit only under `repositories[].branches[].worktree` of the active role, with that absolute path as `--cwd`, `git -C`, and the root of every file path. Propose the pull request base from `prTarget` in `axiom branch status --json`; do not ask for it.

## Steps

1. Load up to 2 SKILL.md paths passed by orchestrator (only these — do not load additional skills)
2. Read structured status if provided; stop unless apply is ready and edit roots are safe
3. Read the task description and acceptance criteria in spec
4. Read the design decisions
5. Read only files explicitly referenced by the task (max 3 files)
6. Implement code changes — minimal, localized edits
7. Persist progress immediately after each completed task:
    - `engram`: `mem_update` the `tasks` observation, with `expected_project: "{project}"`, so completed tasks are marked `[x]`, then `mem_save` the cumulative `apply-progress` under `sdd/{change-name}/apply-progress`
    - `openspec`: mark the checkboxes in the file at the `tasks` locator, then write the cumulative `apply-progress` to `openspec/changes/{change-name}/apply-progress.md`
    - `hybrid`: both, for `tasks` and for `apply-progress`
    - `none`: write nothing and return the progress inline
8. Re-read persisted tasks and verify completed tasks are checked before returning. Read back each `apply-progress` copy too; if one fails, keep the other, name the pending copy in `notes`, and continue.
9. Return short summary: files changed list, completed tasks, blocked items.

## Return Envelope

```json
{
  "status": "ok|blocked|error",
  "completed_tasks": ["1.1", "1.2"],
  "files_changed": ["path/to/file.ext"],
  "commits": [{ "task": "1.1", "sha": "abc1234", "subject": "feat(x): ..." }],
  "pending_commit": null,
  "notes": "short text"
}
```

In `stop-before-commit`, `commits` is empty and `pending_commit` is `{ "task": "1.2", "message": "feat(x): ...", "paths": ["path/to/file.ext"], "fixup_of": null }`.
<!-- /section:model-small -->
