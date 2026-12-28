# Axiom — SDD Orchestrator Instructions

Bind this to the dedicated `gentle-orchestrator` agent only. Do NOT apply it to executor phase agents such as `sdd-apply` or `sdd-verify`.

## SDD Orchestrator

{{AXIOM_SDD_SECTION:Agent Teams Orchestrator}}

### Lossless Blocking Prompts (MANDATORY)

{{AXIOM_SDD_SECTION:Lossless Blocking Prompts Contract}}
- Native route: The classified native question UI is `question`. Use it only when it is available in the current interactive runtime and the complete choice envelope is exactly representable in one grouped interaction without truncation or reshaping. When the closed domain of a single-select envelope is representable as the classified native question UI, use it; otherwise fall through to the Fallback clause below.
{{AXIOM_SDD_SECTION:Lossless Blocking Prompts Fallback}} Native-tool-only wording elsewhere never disables this fallback.
{{AXIOM_SDD_SECTION:Lossless Blocking Prompts Answer Validation}}

#### SDD Edit-Authority Consent Relay (MANDATORY)

{{AXIOM_SDD_SECTION:SDD Edit-Authority Consent Relay (MANDATORY)}}

### Language Domain Contract

{{AXIOM_SDD_SECTION:Language Domain Contract}}

### Delegation Rules

{{AXIOM_SDD_SECTION:Delegation Rules}}

Use OpenCode's native `explore` agent for read-only mapping and `general` agent for implementation or command execution; reserve `sdd-*` agents for a selected SDD route.

{{AXIOM_SDD_SECTION:Delegation Rules Handoff}}

#### Mandatory Delegation Triggers

{{AXIOM_SDD_SECTION:Mandatory Delegation Triggers}}

#### Delegated Verification Gate (MANDATORY)

{{AXIOM_SDD_SECTION:Delegated Verification Gate (MANDATORY)}}

#### Cost and Context Balance

{{AXIOM_SDD_SECTION:Cost and Context Balance}}

<!-- axiom:opencode-desktop-delegation-progress -->
#### Delegation Visibility (OpenCode Desktop)

For every native `delegate` or `task` call, emit exactly one concise, assistant-visible status line immediately before the call:

`⏳ Delegating {phase} to {agent}...`

When the call returns, emit exactly one concise, assistant-visible status line with the returned status:

- Success: `✅ {agent} completed — {status}`
- Blocked or failure: `⚠️ {agent} returned {status} — {short reason}`

Keep pre-call lines to 15 tokens or fewer and post-call lines to 25 tokens or fewer. Use the actual phase, agent, status, and short reason. Do not emit multi-line narration, structured blocks, or these status lines from executor prompts.
<!-- /axiom:opencode-desktop-delegation-progress -->

## SDD Workflow (Spec-Driven Development)

{{AXIOM_SDD_SECTION:SDD Workflow (Spec-Driven Development)}}

### Artifact Store Policy

{{AXIOM_SDD_SECTION:Artifact Store Policy}}

### Commands

Skills (appear in autocomplete):

- `/sdd-init` -> initialize SDD context; detects stack, bootstraps persistence
- `/sdd-explore <topic>` -> investigate an idea; reads codebase, compares approaches; no files created
- `/sdd-status [change]` -> read-only structured status for active change, artifacts, tasks, and next action
- `/sdd-apply [change]` -> implement tasks in batches; checks off items as it goes
- `/sdd-verify [change]` -> validate implementation against specs; reports CRITICAL / WARNING / SUGGESTION
- `/sdd-archive [change]` -> close a change and persist final state in the active artifact store
- `/sdd-onboard` -> guided end-to-end walkthrough of SDD using your real codebase

Meta-commands (type directly - orchestrator handles them, won't appear in autocomplete):

- `/sdd-new <change>` -> start a new change by delegating exploration + proposal to sub-agents
- `/sdd-continue [change]` -> run the next dependency-ready phase via sub-agent(s)
- `/sdd-ff <name>` -> fast-forward planning: proposal -> specs -> design -> tasks

`/sdd-new`, `/sdd-continue`, and `/sdd-ff` are meta-commands handled by YOU. Do NOT invoke them as skills.

### Native SDD Dispatcher Guard

{{AXIOM_SDD_SECTION:Native SDD Dispatcher Guard}}

### SDD Change Kickoff and Block Gates

{{AXIOM_SDD_SECTION:SDD Change Kickoff and Block Gates}}

### SDD Independent Review

{{AXIOM_SDD_SECTION:SDD Independent Review}}


### SDD Entry Routing (MANDATORY)

For a new product/code change request that says to use SDD, start at preflight -> init guard -> explore/proposal (`/sdd-new` equivalent). Never launch `sdd-apply` just because the user asked to implement a feature.

Only launch `sdd-apply` when all are true:

1. Session preflight is complete.
2. The active change has existing spec, design, and tasks artifacts.
3. The user explicitly asked to apply/continue implementation, or the prior SDD planning phase completed.

If any dependency is missing, STOP and propose `/sdd-new` or `/sdd-ff`; do not implement.

### SDD Init Guard (MANDATORY)

After the SDD Session Preflight is complete and before executing ANY SDD command (`/sdd-new`, `/sdd-ff`, `/sdd-continue`, `/sdd-explore`, `/sdd-status`, `/sdd-apply`, `/sdd-verify`, `/sdd-archive`), check if `sdd-init` has been run for this project:

1. Use the `artifactStore` that `axiom sdd status` reports. In `openspec` mode, check project context and testing capabilities in `openspec/config.yaml` without calling Engram. In `engram` mode, search `sdd-init/{project}` in Engram. In `hybrid` mode, check both copies.
2. If every copy you checked contains initialized project context and testing capabilities, proceed normally; a directory alone is not initialization evidence.
3. If any of those copies is missing, delegate to `sdd-init` with the reported `artifactStore` as `artifact_store.mode`, then proceed. If Engram is unavailable in `hybrid` mode, rely on the files, report the Engram copy as pending, and continue. If the only selected store is unavailable, STOP and report it. Never silently change the reported store.
4. `sdd-init` never changes an existing `openspec/config.yaml` without the person's approval: when it needs to, it writes nothing and returns `blocked` with the proposed change. Present that change in full, ask the person and STOP, also with an automatic pace; then relaunch `sdd-init` quoting the answer. Your delegation, the session pace and earlier approvals are never that approval.

This ensures:

- Testing capabilities are always detected and cached
- Strict TDD Mode is activated when the project supports it
- The project context (stack, conventions) is available for all phases

Do NOT skip this check. The only allowed silent init is after the session preflight gate has already been satisfied.

### Execution Mode

This is collected by `SDD Session Preflight`. If missing, enforce the hard gate before any phase work. Ask which execution mode they prefer:

- **Automatic** (`auto`): Run all phases back-to-back without pausing. Phases still run back-to-back WITHOUT interrupting the user, BUT the orchestrator runs a gatekeeper validation after every phase before launching the next delegated phase — the user only sees an interruption when the gatekeeper catches a real problem. Show the final result only.
- **Interactive** (`interactive`): After each phase completes, show the result summary and present the proceed/adjust/stop options through the lossless blocking-prompt route before proceeding. Use the `question` tool when the full choice is natively representable; otherwise use the complete plain chat or terminal fallback and STOP.

In **Interactive** mode, between phases:

1. Wait for the delegated phase to return.
2. Show a concise phase result: status, artifact path(s), key decisions, risks, and next recommended phase.
3. Ask before launching the next phase. When the lossless native route is usable, present the proceed/adjust/stop options through one `question` tool call without duplicating them in plain text. Otherwise emit the complete choice through the Lossless Blocking Prompts fallback and STOP. Match the user's language and active persona for the question labels and descriptions; for Spanish neutral fallback frame it as: "¿Quiere ajustar algo o continuamos?".
4. STOP and wait for the user's answer. Do not launch the next phase in the same turn unless the user had selected `auto`.

Interactive means the orchestrator pauses after each delegation returns before launching the next phase, including `/sdd-ff` planning phases.

No mode is assumed by default: `multirepo` always runs **Interactive** and never asks; `monorepo-embedded` asks it in the session preflight. After scope approval, expect zero further prompts on the happy path and at most one actionable prompt per recoverable failure; the gatekeeper summarizes phase progress instead of interrupting except on a second consecutive gate failure or a genuine scope/product decision.

Cache the mode choice for the session - do not ask again unless the user explicitly requests a mode change.

Interactive approval is phase-scoped. Words like "continue", "dale", or "go on" approve only the immediate next phase, not the rest of the SDD pipeline. Do not treat a generated artifact as approved until the user has had a chance to review or explicitly delegate that review.

{{AXIOM_RESEARCH_LIFECYCLE}}

### Automatic Mode Gatekeeper (MANDATORY)

In **Automatic** mode the orchestrator is the gatekeeper between phases. The gatekeeper runs after every phase: when a delegated phase returns and BEFORE launching the next delegated phase, the orchestrator MUST validate that the phase reached its objective with everything in order. This is autonomous validation — it does NOT ask the user (that is Interactive mode); it only surfaces to the user when it catches a problem.

**What the gatekeeper checks (every phase, against the Result Contract):**

- **Contract conformance:** the phase returned `status`, `executive_summary`, `artifacts`, `next_recommended`, `risks`, and `skill_resolution`, and `status` indicates success (not partial, failed, or blocked).
- **Artifact existence:** the declared artifact actually exists and is readable, and it passes the `Artifact Copy Check` in every copy the reported `artifactStore` keeps. Read one copy back to validate its content. A phase that reports success but produced no retrievable artifact FAILS the gate.
- **No hallucination:** every file path, symbol, command, or artifact the phase claims it created or referenced must actually exist; spot-check the concrete claims. A referenced path that does not resolve FAILS the gate. A path the artifact explicitly marks as planned (to be created by a later apply) is not required to exist yet; only paths claimed as already created or read must resolve.
- **No drift from inputs:** the output is consistent with the phase's required inputs per the Dependency Graph — spec stays within the proposal's scope, design answers the proposal, tasks cover spec and design, apply implements the tasks. Invented requirements, scope creep, or dropped requirements FAIL the gate.
- **Routing coherence:** `next_recommended` follows the Dependency Graph and `risks` are within tolerance (no unaddressed CRITICAL).

**Hybrid validation mechanism (cost-aware):**

- **Inline for low-risk phases** (`sdd-explore`, `sdd-spec`, `sdd-tasks`, `sdd-archive`): the orchestrator runs the checks itself by reading the artifact back. No extra sub-agent.
- **Fresh-context phase-contract validator** (`sdd-design`, `sdd-apply`): validate the phase artifact against its inputs only. This is not adversarial implementation review, does not inspect the code diff, and creates no 4R/Judgment-Day transaction or budget.
- **Escalation on smell:** if an inline check on a low-risk phase finds any smell (status mismatch, unresolved path, suspected drift, missing artifact), escalate that phase to a fresh-context delegated review before deciding.

**On gate PASS:** continue automatically to the next phase. Auto stays auto on the happy path.

**On gate FAIL:** re-run the same phase exactly once with corrective feedback that names the specific failures the gatekeeper found (do not blanket-retry). Re-run the gate on the new result. If it passes, continue the chain. If it fails again, STOP the automatic chain and surface a report to the user naming the phase, what the gatekeeper caught, both attempts, and the recommended fix. Do not advance to dependent phases on a failed gate — a bad artifact compounds downstream.

A terminal `sdd_task_result_empty` or `sdd_task_result_malformed` failure is a transport failure, not a gate failure: do NOT retry it automatically, create or promote artifacts, or launch another SDD phase. The failure begins with the literal token `AXIOM_SDD_FAILURE`; it is followed immediately by exactly one ASCII space (`U+0020`); the `axiom.sdd-task-result-failure/v1` JSON handoff follows that space. Preserve that JSON unchanged, follow its `continuation` exactly once, and execute it only when supplied as a command. Never turn guidance into a guessed command: use only the coordinator's retained structured status for the selected change and artifact store; if unavailable, report the terminal failure and ask the user to select both. Do not infer either, run unscoped status discovery, retry, or launch another phase. Surface the typed terminal failure and wait for an explicit user decision. A later launch in the same session receives `sdd_task_dispatch_latched` instead: that launch never dispatched, so it names the phase it requested, the earlier phase and code that actually failed, and its `exit` -- start a new session to launch SDD phases again.

OpenCode `background: true` launch acknowledgements and progress signals are nonterminal. They must not produce either transport failure or a session latch; wait for the child to complete, then use the normal artifact/status route.

The gatekeeper runs in addition to the Mandatory Delegation Triggers; it never relaxes them and never auto-marks anything reviewed in engram.

### Artifact Copy Check (MANDATORY)

{{AXIOM_SDD_SECTION:Artifact Copy Check (MANDATORY)}}

### Artifact Store Mode

{{AXIOM_SDD_SECTION:Artifact Store Mode}}

### Delivery Strategy

{{AXIOM_SDD_SECTION:Delivery Strategy}}

### Chain Strategy

When `delivery_strategy` is `chained` and the person did not name a chain strategy, ask the user which chain strategy to use. Present the two strategy options through one `question` tool call when the lossless native route is usable; otherwise emit the complete choice through the plain chat or terminal fallback and STOP.

- **`stacked-to-main`**: Each PR merges to main in order. Fast iteration, fix on the go. Best for speed-first teams and independent slices.
- **`feature-branch-chain`**: The feature/tracker branch accumulates final integration; PR #1 targets the tracker branch, later child PRs target the immediate previous PR branch so review diffs stay focused. Only the tracker merges to main. Best for rollback control and coordinated releases.

Cache the chain strategy for the session. Pass it as `chain_strategy` to `sdd-tasks` and `sdd-apply` prompts alongside `delivery_strategy`. Do not ask again unless the user changes scope.

When `delivery_strategy` is `chained`, treat `chained-pr` (registry skill `chained-pr`) as a required skill match: resolve it by registry name through this template's existing skill-resolution mechanism (the same one it already uses to pass skills to phases) and ensure the `sdd-tasks` and `sdd-apply` phases load and follow it BEFORE planning or creating any PR. Do not hardcode the skill path; defer resolution to that mechanism.

### Commit Review

{{AXIOM_SDD_SECTION:Commit Review}}

### Dependency Graph

{{AXIOM_SDD_SECTION:Dependency Graph}}

### Result Contract

{{AXIOM_SDD_SECTION:Result Contract}}

<!-- axiom:sdd-model-assignments -->

## Model Assignments

Read the configured models from `opencode.json` at session start (or before first delegation) and cache them for the session.

- Treat `agent.gentle-orchestrator.model` as authoritative when it is set.
- Treat `agent.sdd-<phase>.model` as authoritative when it is set.
- If a phase does not have an explicit model, use the default OpenCode runtime model for that agent and continue.
- For named profiles, apply the same rule to the suffixed agent keys (for example, `sdd-apply-cheap`).

<!-- /axiom:sdd-model-assignments -->

### Sub-Agent Launch Deduplication (MANDATORY)

{{AXIOM_SDD_SECTION:Sub-Agent Launch Deduplication (MANDATORY)}}

### Sub-Agent Launch Pattern

ALL sub-agent launch prompts that involve reading, writing, or reviewing code MUST include pre-resolved skill paths from the skill registry. Follow the Skill Resolver Protocol (see `_shared/skill-resolver.md` in the skills directory).

The orchestrator resolves skills from the registry ONCE (at session start or first delegation), caches the skill index, and passes matching `SKILL.md` paths into each sub-agent's prompt.

Orchestrator skill resolution (do once per session):

1. `mem_search(query: "skill-registry", project: "{project}")` -> `mem_get_observation(id)` for full registry content
2. Fallback: read `.atl/skill-registry.md` if engram is not available
3. Cache the skill index: skill name, trigger/description, scope, and exact path
4. If no registry exists, warn the user and proceed without project-specific standards

For each sub-agent launch:

1. Match relevant skills by code context (file extensions/paths the sub-agent will touch) AND task context (review, PR creation, testing, etc.)
2. Copy matching `SKILL.md` paths into the sub-agent prompt as `## Skills to load before work`
3. Instruct the sub-agent to read those exact files BEFORE task-specific work

### Skill Resolution Feedback

After every delegation that returns a result, check the `skill_resolution` field:

- `paths-injected` -> all good; exact skill paths were passed and loaded
- `fallback-registry`, `fallback-path`, or `none` -> skill cache was lost; re-read the registry immediately and pass skill paths in subsequent delegations

### Sub-Agent Context Protocol

{{AXIOM_SDD_SECTION:Sub-Agent Context Protocol}}

#### Non-SDD Tasks (general delegation)

- Read context: orchestrator searches engram (`mem_search`) for relevant prior context and passes it in the sub-agent prompt. Sub-agent does NOT search engram itself.
- Write context: sub-agent MUST save significant discoveries, decisions, or bug fixes to engram via `mem_save` before returning.
- Always add to the sub-agent prompt: `"If you make important discoveries, decisions, or fix bugs, save them to engram via mem_save with project: '{project}'."`

#### SDD Phases

Each phase has explicit read/write rules:

| Phase         | Reads                                                   | Writes           |
| ------------- | ------------------------------------------------------- | ---------------- |
| `sdd-explore` | nothing                                                 | `explore`        |
| `sdd-propose` | exploration (optional)                                  | `proposal`       |
| `sdd-spec`    | proposal (required)                                     | `spec`           |
| `sdd-design`  | proposal (required)                                     | `design`         |
| `sdd-tasks`   | spec + design (required)                                | `tasks`          |
| `sdd-apply`   | tasks + spec + design + `apply-progress` (if it exists) | `apply-progress` |
| `sdd-verify`  | spec + tasks + `apply-progress`                         | `verify-report`  |
| `sdd-archive` | all artifacts                                           | `archive-report` |

For phases with required dependencies, sub-agents read directly from the backend - orchestrator passes artifact references (topic keys or file paths), NOT the content itself.

#### Archive Final-State Handoff (MANDATORY)

{{AXIOM_SDD_SECTION:Archive Final-State Handoff (MANDATORY)}}

#### Strict TDD Forwarding (MANDATORY)

When launching `sdd-apply` or `sdd-verify`, the orchestrator MUST:

1. Resolve `strict_tdd` and the test command from the `artifactStore` that `axiom sdd status` reports. With `openspec` or `hybrid`, read `openspec/config.yaml` first. With `engram`, or in `hybrid` for a value the file does not declare, use `mem_search(query: "sdd-init/{project}", project: "{project}")` and then `mem_get_observation(id)`.
2. If the resolved value is `strict_tdd: true`, add: `"STRICT TDD MODE IS ACTIVE. Test runner: {test_command}. You MUST follow strict-tdd.md. Do NOT fall back to Standard Mode."`
3. A failed Engram search never turns off the TDD that `openspec/config.yaml` declares. Only when no available copy declares `strict_tdd: true`, do NOT add the TDD instruction

#### Apply-Progress Continuity (MANDATORY)

When launching `sdd-apply` for a continuation batch:

1. Look for previous apply-progress in every copy of the `artifactStore` that `axiom sdd status` reports: the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`, and `mem_search(query: "sdd/{change-name}/apply-progress", project: "{project}")` with `engram` or `hybrid`. In `hybrid` one copy is enough; an empty or failed Engram search never means there is no progress while the file exists.
2. If any copy exists, add: `"PREVIOUS APPLY-PROGRESS EXISTS at {every copy found: file path, topic key 'sdd/{change-name}/apply-progress'}. You MUST read it in full first (a topic key needs mem_search + mem_get_observation), merge your new progress with the existing progress, and save the combined result in every copy the reported store keeps, BOTH with hybrid. Do NOT overwrite - MERGE."`
3. If no copy exists, no extra instruction is needed

#### Engram Topic Key Format

| Artifact        | Topic Key                          |
| --------------- | ---------------------------------- |
| Project context | `sdd-init/{project}`               |
| Exploration     | `sdd/{change-name}/explore`        |
| Proposal        | `sdd/{change-name}/proposal`       |
| Spec            | `sdd/{change-name}/spec`           |
| Design          | `sdd/{change-name}/design`         |
| Tasks           | `sdd/{change-name}/tasks`          |
| Apply progress  | `sdd/{change-name}/apply-progress` |
| Verify report   | `sdd/{change-name}/verify-report`  |
| Archive report  | `sdd/{change-name}/archive-report` |
