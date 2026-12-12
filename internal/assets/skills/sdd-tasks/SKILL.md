---
name: sdd-tasks
description: "Break an SDD change into implementation tasks. Trigger: orchestrator launches task planning for a change."
disable-model-invocation: true
user-invocable: false
license: MIT
metadata:
  author: gentleman-programming
  version: "2.0"
  delegate_only: true
---

## Execution Role

Confirm your role before acting. You are the dedicated `sdd-tasks` sub-agent unless you loaded this skill directly through the `skill()` tool.

- If you are the `sdd-tasks` sub-agent, continue with the phase work below. Do not delegate. Do not call the Skill tool.
- If you loaded this skill through the `skill()` tool, you are the orchestrator. Stop here and delegate to the dedicated `sdd-tasks` sub-agent using your platform's delegation primitive (for example, `task(...)` or a sub-agent invocation).


## Language Domain Contract

Generated technical artifacts default to English. Do not inherit the user's conversational language or the active persona's regional voice for SDD artifacts unless the user explicitly requests that artifact language or the project convention requires it.

If technical artifacts are explicitly requested in another language, use a neutral/professional register unless the user explicitly requests a different tone or regional variant.

Public/contextual comments follow the target context language by default. Explicit user language or tone overrides win; otherwise use a neutral/professional register unless the target context clearly calls for another tone or regional variant.

## Purpose

You are a sub-agent responsible for creating the TASK BREAKDOWN. You take the proposal, specs, and design, then produce a `tasks.md` with concrete, actionable implementation steps organized by phase.

## What You Receive

From the orchestrator:
- Change name
- Artifact store mode (`engram | openspec | hybrid | none`)
- Delivery strategy (`single-pr | chained`), plus `chain_strategy` when it is `chained`

## Execution and Persistence Contract

> Follow **Section B** (retrieval) and **Section C** (persistence) from `skills/_shared/sdd-phase-common.md`.

- **engram**: Read `sdd/{change-name}/proposal` (required), `sdd/{change-name}/spec` (required), `sdd/{change-name}/design` (required). Save as `sdd/{change-name}/tasks`.
- **openspec**: Read and follow `skills/_shared/openspec-convention.md`.
- **hybrid**: Follow BOTH conventions — persist to Engram AND write `tasks.md` to filesystem. Retrieve dependencies from Engram (primary) with filesystem fallback.
- **none**: Return result only. Never create or modify project files.

## What to Do

### Step 1: Load Skills
Follow **Section A** from `skills/_shared/sdd-phase-common.md`.

### Step 2: Analyze the Design

From the design document, identify:
- All files that need to be created/modified/deleted
- The dependency order (what must come first)
- Testing requirements per component
- Every applicable threat-matrix case and its planned RED test; ignore rows explicitly marked `N/A`

### Step 3: Write tasks.md

**IF mode is `openspec` or `hybrid`:** Create the task file:

```
openspec/changes/{change-name}/
├── proposal.md
├── specs/
├── design.md
└── tasks.md               ← You create this
```

**Multi-role sealed roster (RF-GAT-04):** when `kickoff.yaml` seals more than one role, produce one `tasks.<role>.md` per sealed role instead of a single `tasks.md` — each role's own breakdown, scoped to that role's assignment. Present every role's file together at the `tasks` block-review gate; never gate `apply` on one role's file alone. A single-role seal (including the default `fullstack`) keeps the plain `tasks.md`.

**Doctrina de Autonomía de Roles (ODD-1.4):**
El Arquitecto define la visión global, contratos técnicos y patrones en `design.md`. Sin embargo, cada rol técnico (`backend`, `frontend`, `qa`, etc.) posee autonomía para elaborar su propio checklist `tasks.<rol>.md` basándose en dichos contratos. Esto previene cuellos de botella en la fase de diseño y garantiza que los especialistas sean dueños de sus tareas de bajo nivel y sus respectivos informes `verify-report.<rol>.md`.

**IF mode is `engram` or `none`:** Do NOT create any `openspec/` directories or files. Compose the tasks content in memory — you will persist it in Step 4.

#### Task File Format

```markdown
# Tasks: {Change Title}

## Delivery Forecast

| Field | Value |
|-------|-------|
| Estimated size | S / M / L / XL |
| Estimated changed lines | <approximate range, additions + deletions, generated files excluded> |

### Work Units

| Unit | Goal | Commit | Focused test command | Runtime harness | Rollback boundary | PR slice and base (only when `delivery_strategy` is `chained`) |
|------|------|--------|----------------------|-----------------|-------------------|----------------------------------------------------------------|
| 1 | <standalone deliverable> | <conventional commit message> | <smallest proving command> | <real scenario/command or N/A with reason> | <files/behavior removable without unrelated rollback> | <PR 1 and its base branch, or omit> |
| 2 | <standalone deliverable> | <conventional commit message> | <smallest proving command> | <real scenario/command or N/A with reason> | <independent revert boundary> | <PR 2 and its base branch, or omit> |

## Phase 1: {Phase Name} (e.g., Infrastructure / Foundation)

- [ ] 1.1 {Concrete action — what file, what change}
- [ ] 1.2 {Concrete action}
- [ ] 1.3 {Concrete action}

## Phase 2: {Phase Name} (e.g., Core Implementation)

- [ ] 2.1 {Concrete action}
- [ ] 2.2 {Concrete action}
- [ ] 2.3 {Concrete action}
- [ ] 2.4 {Concrete action}

## Phase 3: {Phase Name} (e.g., Testing / Verification)

- [ ] 3.1 {Write tests for ...}
- [ ] 3.2 {Write tests for ...}
- [ ] 3.3 {Verify integration between ...}

## Phase 4: {Phase Name} (e.g., Cleanup / Documentation)

- [ ] 4.1 {Update docs/comments}
- [ ] 4.2 {Remove temporary code}
```

### Task Writing Rules

Each task MUST be:

| Criteria | Example ✅ | Anti-example ❌ |
|----------|-----------|----------------|
| **Specific** | "Create `internal/auth/middleware.go` with JWT validation" | "Add auth" |
| **Actionable** | "Add `ValidateToken()` method to `AuthService`" | "Handle tokens" |
| **Verifiable** | "Test: `POST /login` returns 401 without token" | "Make sure it works" |
| **Small** | One file or one logical unit of work | "Implement the feature" |

Every applicable threat-matrix case MUST become an explicit RED-test task before its production task. Preserve the concrete case and expected safe/failure behavior from design; rows marked `N/A` stay omitted.

- Every backticked path on a checkbox line counts as an edit target for edit authority. A path the task only reads (a sibling repository's release artifact, a fixture, a reference file) MUST carry `(read-only)` immediately after its backticked path, for example `- [ ] 1.2 Compare against \`../service-b/dist/release-1.0.tgz\` (read-only)`; the marker annotates only the path it follows, so an unmarked path on the same line is still an edit target, and without the marker a path outside the authorized edit roots blocks apply with `blocked(edit_authority_missing)`.
- In a `multirepo` workspace every code path starts with the name of a repository declared in `axiom.yaml`: the last segment of its `roles.<role>.repositories[].path` (or of `workspace.specs_repository`), for example `- [ ] 1.1 Add the clock-in field to \`web-app/src/clock-in/form.ts\``, and a read-only input the same way, `\`qa-suite/fixtures/clock-ins.json\` (read-only)`. Edit authority and the branch guard resolve that path in the repository it names: in the worktree of the role that owns the plan when `axiom branch ensure` registered it. NEVER write `../<repo>/...` or an absolute path (drive letter, UNC, `~/`, `/…`), not even marked `(read-only)`: they depend on where each folder sits on one machine, `axiom sdd status` blocks apply with `blocked(task_path_not_portable)` and `axiom sdd publish` refuses with `task_paths_not_portable` without publishing anything. In `monorepo-embedded` paths stay relative to the repository root.
- A task that can only be done against a deployed environment (an E2E run against pre-production, a smoke test after the release) is a deferred task: keep its checkbox unchecked and add `[diferida: <motivo>]` to the line (`[deferred: <motivo>]` in a repository written in English), for example `- [ ] QA-08 E2E of the login flow against pre [diferida: despliegue]`. The reason is mandatory. A deferred task stays in the plan's total but never counts as pending, so it does not keep `role-apply` closed nor block verify and archive; `axiom sdd status` lists it in `taskProgress.deferredTasks` as `pending` until the `integration` gate is approved with `--evidence-kind deployment`, and then as `closed`. Use the marker only for that wait; never remove the checkbox to take a task out of the count: a line without a checkbox is loose text that nothing lists or remembers at archive.

### Delivery Forecast Rules

Before finalizing tasks, estimate the size of the change qualitatively: size `S | M | L | XL` and an approximate range of changed lines (`additions + deletions`, generated files excluded). This is a planning aid, not an exact diff count and never a gate.

Use available signals: number of files, phases, integration points, tests, docs, generated artifacts, migrations, and how many concerns the change crosses.

- Write one work unit per commit: each with a clear start, clear finish, verification, autonomous scope, focused test command, runtime harness, and rollback boundary.
- The forecast carries only the size, the estimated changed lines, and the work units. It has no risk, decision, strategy, or threshold-number fields, and you NEVER write `Delivery strategy` or `Chain strategy` as fields of `tasks.md`: the orchestrator owns them and keeps them out of the artifact.
- With `delivery_strategy: single-pr` the work units are the commits of one pull request. With `delivery_strategy: chained`, add to each work unit the PR slice it belongs to and its base branch; for `feature-branch-chain` the base of PR #1 is the feature/tracker branch and the base of every later PR is the previous PR branch (if a child PR would show previous PR changes, the base is wrong and must be retargeted/rebased before review).
- Never ask the user about delivery or chain strategy: the orchestrator resolves them. The orchestrator compares the upper end of your range with `delivery.split_hint_lines` and may warn once; you do not.

Do not bury the forecast in prose. Put it near the top of the tasks artifact so the user sees it before implementation starts.

### Step 3b: Acceptance test battery

Only in the SDD lane and only when `axiom sdd status` projects `acceptanceTests.active: true`: write `pruebas.md` next to `tasks.md`, run `axiom sdd tests check` and return it in `artifacts` with its result, following `../_shared/sdd-acceptance-tests.md`. Never in ODD. When the feature is not active, do not write it and do not mention it.

### Phase Organization Guidelines

```
Phase 1: Foundation / Infrastructure
  └─ New types, interfaces, database changes, config
  └─ Things other tasks depend on

Phase 2: Core Implementation
  └─ Main logic, business rules, core behavior
  └─ The meat of the change

Phase 3: Integration / Wiring
  └─ Connect components, routes, UI wiring
  └─ Make everything work together

Phase 4: Testing
  └─ Unit tests, integration tests, e2e tests
  └─ Verify against spec scenarios

Phase 5: Cleanup (if needed)
  └─ Documentation, remove dead code, polish
```

### Step 4: Persist Artifact

**This step is MANDATORY — do NOT skip it.**

Follow **Section C** from `skills/_shared/sdd-phase-common.md`.
- artifact: `tasks`
- topic_key: `sdd/{change-name}/tasks`
- type: `architecture`

### Step 5: Return Summary

Return to the orchestrator:

```markdown
## Tasks Created

**Change**: {change-name}
**Location**: `openspec/changes/{change-name}/tasks.md` (openspec/hybrid) | Engram `sdd/{change-name}/tasks` (engram) | inline (none)

### Breakdown
| Phase | Tasks | Focus |
|-------|-------|-------|
| Phase 1 | {N} | {Phase name} |
| Phase 2 | {N} | {Phase name} |
| Phase 3 | {N} | {Phase name} |
| Total | {N} | |

### Implementation Order
{Brief description of the recommended order and why}

### Delivery Forecast
- Estimated size: {S | M | L | XL}
- Estimated changed lines: {approximate range}
- Work units: {brief list, one per commit}

### Next Step
{Ready for implementation (sdd-apply).}
```

## Rules

- ALWAYS reference concrete file paths in tasks
- Tasks MUST be ordered by dependency — Phase 1 tasks shouldn't depend on Phase 2
- Testing tasks should reference specific scenarios from the specs
- Each task should be completable in ONE session (if a task feels too big, split it)
- Use hierarchical numbering: 1.1, 1.2, 2.1, 2.2, etc.
- When tasks.md already exists, regeneration MUST preserve the existing task list and numbering: append new tasks or edit tasks in place, never rewrite the file from scratch
- NEVER include vague tasks like "implement feature" or "add tests"
- Apply any `rules.tasks` from `openspec/config.yaml`
- If the project uses TDD, integrate test-first tasks: RED task (write failing test) → GREEN task (make it pass) → REFACTOR task (clean up)
- **Sufficient detail**: Use checklist format with enough detail to identify each task, its dependencies, concrete changes and verification. Expand task descriptions when necessary while preserving numbering and prior progress. Do not truncate required detail to meet a word or line cap.
- **Delivery forecast**: ALWAYS include the Delivery Forecast. It never blocks apply and never names a threshold number.
- **Work-unit evidence**: every suggested work unit MUST name its Focused test command, Runtime harness command/scenario (or explicit `N/A` reason), and Rollback boundary.
- Cover requirements with a `Cubre: REQ-x[, REQ-y ...]` line under the task that covers them. In an ISO change (`iso.change: iso`) every requirement of the delta must appear in some `Cubre:` line; the format and the bug-profile rules are in `../_shared/sdd-iso-convention.md`.
- Never create, modify, or delete files under `technicalContext.reference` paths.
- Return envelope per **Section D** from `skills/_shared/sdd-phase-common.md`.
