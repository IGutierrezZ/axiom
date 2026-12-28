## SDD Workflow (Spec-Driven Development)

SDD is the structured planning layer for substantial changes. This file is the lazy-loaded Claude Code workflow surface; read it before handling `/sdd-*`, SDD meta-commands, SDD/Judgment-Day phase delegation, or SDD continuation/routing.

### Artifact Store Policy

The session artifact store is always `hybrid` and is never asked. Pass the `artifactStore` that `axiom sdd status` reports to every phase; never detect or default a separate choice.

### Commands

Skills and slash commands:

- `/sdd-init` → initialize SDD context; detects stack and testing capabilities.
- `/sdd-explore <topic>` → investigate an idea; no implementation.
- `/sdd-status [change]` → read-only structured status.
- `/sdd-apply [change]` → implement pending tasks in batches.
- `/sdd-verify [change]` → validate implementation against specs/tasks.
- `/sdd-archive [change]` → close a completed change.
- `/sdd-onboard` → guided end-to-end walkthrough.

Meta-commands are handled by the orchestrator directly and do not appear in autocomplete:

- `/sdd-new <change>` → run exploration then proposal.
- `/sdd-continue [change]` → run the next dependency-ready phase.
- `/sdd-ff <name>` → fast-forward proposal → specs → design → tasks.

### Native SDD Dispatcher Guard

For inspection and before routing an SDD change, invoke the native dispatcher using only `axiom sdd status [change] --cwd <repo> --json --instructions`. Inspection needs no execution preflight, review, delivery, or archive authorization; this read-only rule takes precedence over phase preflight/init guards. No recommendation is executed during inspection, including planning phases or a displayed preparation invocation.

Use native v2 for every declared artifact store, including Engram. The dispatcher resolves the store the workspace declares and returns `artifactStore` and `artifactPaths`. Do NOT determine the artifact store yourself, and do NOT branch on it or reconstruct readiness locally. Native JSON is authoritative over prompt inference. If native resolution fails or is invalid, report it and stop without a local dispatch fallback.

Only explicit authorized continuation may call `axiom sdd continue [change] --cwd <repo>`. First inspect with status and confirm the current human scope covers the selected change-directory marker. Read-only or excluded-marker scope forbids this mutating call; native allowed roots do not grant human consent. Preparation grants no source roots or attempts. Carry native `actionContext` intersected with the current narrower human scope into any executor.

For authorized phase routing only: Route only by `nextRecommended` and dependency states; honor `blockedReasons` and never infer from free text. If `blockedReasons` is non-empty, do not proceed to apply, archive, or terminal work. If `nextRecommended` is `verify`, verification/remediation may run only to refresh evidence; if `nextRecommended` is `resolve-blockers`, report `blockedReasons` and stop; if `nextRecommended` is a planning token (`propose`, `spec`, `design`, or `tasks`), launch the corresponding planning phase only within the authorized scope.

If the binary is unavailable, use the existing prompt contract for non-authoritative diagnostics only. Do not fabricate native-shaped status, readiness, or mutation authority, and never substitute continue for inspection.

<!-- Session preflight is projected here by the installer from the shared canonical authority. -->

### SDD Entry Routing (MANDATORY)

For a new product/code change request that says to use SDD, start at preflight -> init guard -> explore/proposal (`/sdd-new` equivalent). Never launch `sdd-apply` just because the user asked to implement a feature.

Only launch `sdd-apply` when all are true:

1. Session preflight is complete.
2. The active change has existing spec, design, and tasks artifacts.
3. The user explicitly asked to apply/continue implementation, or the prior SDD planning phase completed.

If any dependency is missing, STOP and propose `/sdd-new` or `/sdd-ff`; do not implement.

### SDD Init Guard (MANDATORY)

Before executing any SDD command or meta-command, check whether `sdd-init` has run for this project:

1. Use the `artifactStore` that `axiom sdd status` reports. In `openspec` mode, check project context and testing capabilities in `openspec/config.yaml` without calling Engram. In `engram` mode, search `sdd-init/{project}` in Engram. In `hybrid` mode, check both copies.
2. If every copy you checked contains initialized project context and testing capabilities, proceed normally; a directory alone is not initialization evidence.
3. If any of those copies is missing, delegate to `sdd-init` with the reported `artifactStore` as `artifact_store.mode`, then proceed. If Engram is unavailable in `hybrid` mode, rely on the files, report the Engram copy as pending, and continue. If the only selected store is unavailable, STOP and report it. Never silently change the reported store.
4. `sdd-init` never changes an existing `openspec/config.yaml` without the person's approval: when it needs to, it writes nothing and returns `blocked` with the proposed change. Present that change in full, ask the person and STOP, also with an automatic pace; then relaunch `sdd-init` quoting the answer. Your delegation, the session pace and earlier approvals are never that approval.

This ensures testing capabilities, Strict TDD mode, and project context are available to later phases.

### Execution Mode

This is collected by `SDD Session Preflight`. If missing, enforce the hard gate before any phase work. Cache the collected mode for the session:

- **Automatic** (`auto`): phases run back-to-back without pausing, but the orchestrator gatekeeper validates after each phase before launching the next.
- **Interactive** (`interactive`): after each phase, show a concise summary and ask whether to adjust or continue.

No mode is assumed by default: `multirepo` always runs **Interactive** and never asks; `monorepo-embedded` asks it in the session preflight. After scope approval, expect zero further prompts on the happy path and at most one actionable prompt per recoverable failure; the gatekeeper summarizes phase progress instead of interrupting except on a second consecutive gate failure or a genuine scope/product decision. Interactive approval is phase-scoped; words like "continue", "dale", or "go on" approve only the immediate next phase.

{{AXIOM_RESEARCH_LIFECYCLE}}

### Automatic Mode Gatekeeper (MANDATORY)

In Automatic mode, the orchestrator validates every delegated phase result before launching the next phase. The gatekeeper runs after every phase and before launching the next sub-agent.

Gate checks:

- **Contract conformance:** returned `status`, `executive_summary`, `artifacts`, `next_recommended`, `risks`, and `skill_resolution`; status is not partial/failed/blocked.
- **Artifact existence:** declared artifact is readable and passes the `Artifact Copy Check` in every copy the reported `artifactStore` keeps.
- **No hallucination:** claimed files, symbols, commands, and artifacts exist.
- **No drift from inputs:** proposal/spec/design/tasks/apply outputs stay consistent with their dependencies.
- **Routing coherence:** `next_recommended` follows the dependency graph and no unaddressed CRITICAL risk remains.

Hybrid validation:

- Inline for low-risk phases: `sdd-explore`, `sdd-spec`, `sdd-tasks`, `sdd-archive`.
- Fresh-context phase-contract validator for `sdd-design` and `sdd-apply`: validate only the phase artifact against its inputs. This is not adversarial implementation review, inspects no code diff, and creates no 4R/Judgment-Day budget.
- Escalate to fresh-context review when an inline gate smells wrong.

On gate failure, re-run the same phase exactly once with specific corrective feedback. If the second result fails, STOP the automatic chain and report; do not advance dependent phases.

### Artifact Copy Check (MANDATORY)

This check runs after every phase, in both execution modes, **Automatic** and **Interactive**. When a phase that saves an artifact in the change returns, and before you show its result or launch the next phase, confirm that every copy the reported `artifactStore` keeps exists and comes from this run, without loading both bodies just to compare them: the file with `openspec` or `hybrid`, and the `sdd/{change-name}/{artifact}` observation, found with `mem_search`, with `engram` or `hybrid`. With `hybrid`, one copy is not enough.

- Engram is unavailable, or the phase reported its Engram copy as pending: name the pending copy to the person and continue. That alone never fails the phase, even when it returned `partial` only for that reason.
- A copy is missing and the phase did not report it: relaunch the phase once, only to save the missing copy from the one that exists, without redoing its work. If the file is still missing, STOP and report it; if only the Engram copy is, report it as pending and continue.
- No copy exists: the phase produced no artifact; treat it as failed.

### Artifact Store Mode

The artifact store is never asked: in Axiom SDD artifacts are always saved to both OpenSpec and Engram, `hybrid`. Pass, as `artifact_store.mode` to every phase launch, the `artifactStore` and `artifactPaths` that `axiom sdd status` reports for the change: that native value (`hybrid` when `openspec/config.yaml` declares nothing or declares `openspec`) is the authority phases persist to. When Engram is unavailable, phases keep the files, report the Engram copy as pending, and continue. `axiom workspace validate` rejects a declared `engram` or `none`.

### Delivery Strategy

{{AXIOM_SDD_SECTION:Delivery Strategy}}

### Chain Strategy

When `delivery_strategy` is `chained` and the person did not name a chain strategy, ask once for chain strategy and cache it:

- `stacked-to-main` — each PR targets the previous PR branch or main in sequence.
- `feature-branch-chain` — PR #1 targets the tracker branch; child PRs target the immediate previous PR branch; only the tracker merges to main.

When `delivery_strategy` is `chained`, treat `chained-pr` (registry skill `chained-pr`) as a required skill match. Resolve and forward it by registry path to `sdd-tasks` and `sdd-apply`; do not hardcode its path.

Pass it as `chain_strategy` to `sdd-tasks` and `sdd-apply` prompts alongside `delivery_strategy`.

### Commit Review

{{AXIOM_SDD_SECTION:Commit Review}}

#Verification is optional and may inspect partial work. Diagnostic findings never trigger the gatekeeper retry loop or gate archive. Archive records actual unfinished tasks and findings, not synthetic completion.

## Dependency Graph

```text
proposal -> specs --> tasks -> apply -> archive
                                 \-> verify (optional diagnostics)
             ^
             |
           design
```

The per-role verify, the judgment, and the coverage review are offered or applied as `SDD Independent Review` describes; they are not phases of this graph.

### Result Contract

Every SDD phase returns: `status`, `executive_summary`, `artifacts`, `next_recommended`, `risks`, and `skill_resolution`.

### Sub-Agent Launch Deduplication (MANDATORY)

Maintain a session-scoped launch log of `(phase, task-fingerprint)` pairs. If the same pair already exists, do NOT launch again. Emit exactly one launch per distinct task and append the pair after launch.

### Sub-Agent Launch Protocol

ALL sub-agent launch prompts that involve reading, writing, or reviewing code MUST include pre-resolved skill paths from the skill registry. Follow `{{AXIOM_SKILLS_DIR}}/_shared/skill-resolver.md`.

Resolve skills once per session, cache the registry, and pass exact `SKILL.md` paths. If a delegated result reports `skill_resolution` as `fallback-registry`, `fallback-path`, or `none`, re-read the registry before subsequent delegations.

**Key Learnings closing (generic delegations):** When delegating to generic agents (Explore, general-purpose), instruct the sub-agent to close its final message with a `## Key Learnings` section containing 1–5 numbered items, each a standalone factual sentence of ≥4 words and ≥20 characters. This enables engram passive capture of learnings across delegation boundaries. SDD phase agents load this requirement from `{{AXIOM_SKILLS_DIR}}/_shared/sdd-phase-common.md` section F automatically.

### Context Protocol

Sub-agents start with fresh context. The orchestrator controls what context they receive.

For non-SDD delegation:

- Orchestrator searches Engram for relevant prior context and passes it in the prompt.
- Sub-agent saves significant discoveries, decisions, and bug fixes to Engram before returning.
- Orchestrator forwards exact skill paths.

For SDD phases, sub-agents read/write the active backend directly using artifact references, not copied artifact bodies.

| Phase         | Reads                                                  | Writes           |
| ------------- | ------------------------------------------------------ | ---------------- |
| `sdd-explore` | nothing                                                | `explore`        |
| `sdd-propose` | exploration (optional)                                 | `proposal`       |
| `sdd-spec`    | proposal (required)                                    | `spec`           |
| `sdd-design`  | proposal (required)                                    | `design`         |
| `sdd-tasks`   | spec + design (required)                               | `tasks`          |
| `sdd-apply`   | tasks + spec + design + apply-progress if present      | `apply-progress` |
| `sdd-verify`  | spec + tasks + apply-progress                          | `verify-report`  |
| `sdd-archive` | all artifacts                                          | `archive-report` |

### Strict TDD Forwarding (MANDATORY)

When launching `sdd-apply` or `sdd-verify`, resolve `strict_tdd` and the test command from the `artifactStore` that `axiom sdd status` reports. With `openspec` or `hybrid`, read `openspec/config.yaml` first. With `engram`, or in `hybrid` for a value the file does not declare, use `mem_search(query: "sdd-init/{project}", project: "{project}")` and then `mem_get_observation(id)`. A failed Engram search never turns off the TDD that `openspec/config.yaml` declares. If `strict_tdd: true`, add: `STRICT TDD MODE IS ACTIVE. Test runner: {test_command}. You MUST follow strict-tdd.md. Do NOT fall back to Standard Mode.`

### Apply-Progress Continuity (MANDATORY)

When launching `sdd-apply` after prior batches, look for previous apply-progress in every copy of the `artifactStore` that `axiom sdd status` reports: the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`, and `mem_search(query: "sdd/{change-name}/apply-progress", project: "{project}")` with `engram` or `hybrid`. In `hybrid` one copy is enough; an empty or failed Engram search never means there is no progress while the file exists. If any copy exists, tell the sub-agent which ones you found and to read them in full first, merge new progress into them, and save the combined result in every copy the reported store keeps, BOTH with `hybrid`. Do not overwrite.

### Archive Final-State Handoff (MANDATORY)

When launching `sdd-archive`, forward explicit final-state facts for any work completed after `apply-progress` or `verify-report` were persisted — verify warnings fixed in later commits, blockers resolved, tasks finished, updated test or issue counts — with commit or evidence references where available. Those two artifacts are intermediate snapshots, valid at the time they were written; the archive report records the state at close, and explicit final-state facts in the `sdd-archive` launch prompt outrank stale snapshot claims.

### Archive Directed Integration Model (MANDATORY)

When launching `sdd-archive`, read the native status: when it projects `technicalContext.maintained`, launch `sdd-archive` with the model assigned to `sdd-apply` in the Model Assignments table, because the integration of the maintained context edits prose and needs an implementation-level model; in every other case launch it with the model of the `sdd-archive` row. Claude Code accepts `model` per call, so this elevation is deterministic and comes from the status, never from reading `axiom.yaml`. Never block or delay archive on this rule: `axiom archive context verify` protects the result whatever the model. The reasoning and the advice for runtimes that fix the model per agent are in `project-baseline-convention.md`, section 7.

### Topic Keys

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
| DAG state       | `sdd/{change-name}/state`          |

Sub-agents retrieve full Engram content in two steps: `mem_search(query: "{topic_key}", project: "{project}")`, then `mem_get_observation(id)`.

### State and Conventions

Convention files live under the agent's global skills directory, including `engram-convention.md`, `persistence-contract.md`, and `openspec-convention.md`.

### Recovery

{{AXIOM_SDD_SECTION:Recovery Rule}}
