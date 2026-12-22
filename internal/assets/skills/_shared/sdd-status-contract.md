# SDD Status and Instructions Contract

Shared OpenSpec-style contract for SDD commands and phase skills. Use it before acting on a change so orchestration does not guess state, paths, or edit scope.

## Purpose

Commands that select, continue, apply, verify, or archive an SDD change MUST first produce or consume structured status. The status is the handoff between orchestrator and phase executor.

## Change Selection

- If a change name is provided, use that exact change after confirming it exists in the selected artifact store.
- If no change name is provided, infer only when the active change is unambiguous from session state or there is exactly one active change.
- If multiple active changes match or the active change is unclear, ask the user to choose. Do not guess.
- If no active changes exist, report that no SDD change is active and suggest `/sdd-new <change>`.

## Native Engine

Native `axiom.sdd-status/v2` is the sole status contract. A request for v1 or another prior contract fails read-only with one instruction: start a fresh implementation state and rerun `axiom sdd status --contract axiom.sdd-status/v2`. Research is optional and does not add a proposal-admission gate. Ask about real unresolved product decisions; pause only dependent work.

- When the `axiom` binary is available, prefer `axiom sdd status [change] --cwd <repo> --json --instructions` for read-only status and `axiom sdd continue [change] --cwd <repo>` only for explicit authorized continuation. This holds for every artifact store: the dispatcher resolves the declared store itself.
- The native dispatcher resolves the artifact store from what the workspace DECLARES in `openspec/config.yaml` and reports in `artifactStore` the store phases persist to: `hybrid` when `openspec/config.yaml` declares nothing or declares `openspec`, because SDD artifacts are always saved to both stores. In those two cases status still reads the change from its files. A declared store is authoritative in both directions: it selects the resolver, and an empty declared store reports as empty rather than silently serving the other store's artifacts. Never re-resolve artifact status yourself, and never branch on the store: read the locators the dispatcher returned in `artifactPaths`.
- For every store, treat native status JSON as authoritative over prompt inference or manually reconstructed state.
- When `blockedReasons` is non-empty, do not proceed to terminal, archive, or apply work. Return or report `blockedReasons` and stop. Explicit read-only verification may still diagnose accessible work without granting edit authority. When `nextRecommended` is `resolve-blockers`, always report `blockedReasons` and stop. When `nextRecommended` is a planning token (`propose`, `spec`, `design`, or `tasks`), launch the corresponding planning phase — missing planning artifacts are the expected output of those phases, not genuine blockers.
- `notes` is a separate, always-present array of informational diagnostics. A non-empty `notes` NEVER blocks anything: never withhold apply, sync, archive, or a terminal route because a note is present, and never read a note as a blocker. Report notes next to the route you report, so a human sees a future authority need before reaching it. `blockedReasons` stays reserved for genuine blockers, so the gate above reads `blockedReasons` alone.
- `nextRecommended` is a bounded machine token for routing, not human prose. Route only by `nextRecommended` and dependency states. A genuine blocker's human-readable explanation belongs in `blockedReasons`; a non-blocking explanation belongs in `notes`.
- If the binary is unavailable or invalid, report that native status is unresolved. Do not fabricate native-shaped status, recompute readiness, or invoke continue as a fallback.

## Status Schema

Render the native projection as markdown or JSON. These fields document the exact frozen external `StatusV2Projection`, not permission to reconstruct native readiness:

```yaml
schemaName: axiom.sdd-status
schemaVersion: 2
changeName: <change-name-or-null>
artifactStore: openspec | engram | hybrid | none
planningHome:
  mode: repo-local
  path: <absolute path to openspec>
changeRoot: <absolute path to openspec/changes/<change> or null>
artifactPaths:
  proposal: [<absolute path>]
  specs: [<absolute paths>]
  design: [<absolute path>]
  tasks: [<absolute path>]
  applyProgress: [<absolute path>]
  verifyReport: [<absolute path>]
contextFiles:
  proposal: [<absolute readable files>]
  specs: [<absolute readable files>]
  design: [<absolute readable files>]
  tasks: [<absolute readable files>]
  applyProgress: [<absolute readable files>]
  verifyReport: [<absolute readable files>]
artifacts:
  proposal: missing | done | partial
  specs: missing | done | partial
  design: missing | done | partial
  tasks: missing | done | partial
  applyProgress: missing | done | partial
  verifyReport: missing | done | partial
taskProgress:
  total: 0
  completed: 0
  pending: 0
  deferred: 0 # omitted when 0
  allComplete: false
  deferredTasks: [{ file, line, text, reason, state: pending | closed }] # omitted when there is none
dependencies:
  proposal: blocked | ready | all_done
  specs: blocked | ready | all_done
  design: blocked | ready | all_done
  tasks: blocked | ready | all_done
  apply: blocked | ready | all_done
  verify: blocked | ready | all_done
  archive: blocked | ready | all_done
applyState: blocked | all_done | ready
actionContext:
  mode: repo-local
  workspaceRoot: <absolute path>
  allowedEditRoots: [<absolute paths>]
relationships:
  dependsOn: []
  supersedes: []
  amends: []
  conflictsWith: []
  sameDomainActiveChanges: []
consent: <optional exact axiom.sdd-integration.consent/v1 envelope>
technicalContext: # optional; present only with a valid `technical_context:` declaration in axiom.yaml
  maintained: # optional mode
    paths: [<absolute paths>]
    entry: <absolute path, optional>
  reference: # optional mode, same shape
    paths: [<absolute paths>]
workflow: # always present, with or without a selected change
  lane: odd | sdd | ask
  source: declared | default | no_workspace | invalid
iso: # optional; omitted when axiom.yaml has no `sdd:` block and the selected change is not ISO
  project: iso | not_iso | invalid
  reason: <only with project invalid>
  change: iso | not_iso # absent without a selected change
  matrix: # only in an ISO change whose apply is finished
    state: valid | invalid | missing | not_required
    successful: <boolean>
    findings: <count>
requirements: # optional; omitted when the change declares no requirements in readable delta files
  modifies: [<requirement item>] # MODIFIED, REMOVED and RENAMED (the old name)
  creates: [<requirement item>] # ADDED, including a new capability written as a full spec
  # <requirement item>: {capability, id?, provisional?, operation, requirement}
phaseInstructions:
  apply: [<instruction strings>]
  verify: [<instruction strings>]
  archive: [<instruction strings>]
nextRecommended: propose | spec | design | tasks | apply | verify | archive | sdd-new | select-change | resolve-blockers
blockedReasons: []
notes: []
```

SDD status never reads review mode or exposes review state. After completed implementation, proceed directly toward archive; verification is optional (except in an ISO change, see `ISO Evidence`) and standalone non-SDD review remains separate.

`phaseInstructions` is optional and appears only when instructions are requested. It carries execution-phase keys (`apply`, `verify`, `archive`); planning-phase instructions (`propose`, `spec`, `design`, `tasks`) are surfaced in dispatcher markdown. `consent` requires an OpenSpec-backed native status reporting `blocked(edit_authority_missing)` with a valid persisted marker; never reconstruct it. Empty path fields MUST be arrays, not null. `blockedReasons` and `notes` are always arrays as well, both `[]` rather than null when empty. `changeName` and `changeRoot` are nullable; all other non-optional sections are required in native output.

## Technical Context

`technicalContext` is an additive, optional field of the status. It projects the structural declaration of `axiom.yaml` (`technical_context:`) so phase skills never interpret that file themselves. The status never projects a `baseline` key: the living specification is only `openspec/specs/`.

- Read the locators from the status: `technicalContext.maintained` / `technicalContext.reference` (each with absolute `paths` and, when declared, an absolute `entry`). Never read `axiom.yaml` to find them, and never assume a default location for them.
- The field is omitted entirely (never `null`, never empty) when `axiom.yaml` declares no valid block. A mode that is not declared does not appear.
- An invalid declaration is never projected, not even partially. The status stays operational: planning and `apply` are never blocked by it.
- Only archive is gated by a declaration cause: `dependencies.archive` is `blocked` when `axiom.yaml` is unreadable, a declared block is invalid or the retired `baseline_retired` block remains, when `technicalContext.maintained` is declared and the change has no `context-impact.md`, or when a maintained context is declared with an artifact store that has no files (`engram` or `none`). The cause always appears in `notes`; it appears in `blockedReasons` (and `nextRecommended` becomes `resolve-blockers`) only when the route would otherwise be `archive`.
- The context delta (`context-impact.md`) is not projected: `artifacts`, `artifactPaths`, and `contextFiles` are unchanged by it.

## Project Workflow Lane

`workflow` is an additive field of the status, always present (with or without a selected change). It projects the effective project lane declared in the `workflow:` block of `axiom.yaml`, so orchestrators never read that file themselves.

- `lane` is `odd`, `sdd` or `ask`. `source` says where it comes from: `declared` (the block sets `lane`), `default` (a valid `axiom.yaml` without the block or without `workflow.lane`; the lane is `sdd`), `no_workspace` (there is no `axiom.yaml`) or `invalid` (`axiom.yaml` or its `workflow:` block cannot be read or is invalid, even when the block itself is valid but the rest of the file is not).
- `no_workspace` and `invalid` always project `ask`: the rule fails closed toward asking the lane question. If the status does not answer, the orchestrator acts as `ask`.
- The field is informational: it adds no note and no blocking reason, and the recommended route does not depend on it.

## Requirements

`requirements` is an additive, optional field of the status. It projects what the deltas of the selected change create and modify, so orchestrators and phase skills never parse the deltas themselves. It never changes the route.

- Each item has `capability` (the folder under `specs/`), `operation` (`ADDED`, `MODIFIED`, `REMOVED` or `RENAMED`) and `requirement` (the exact name in the delta; the old name in a RENAMED entry). Items are ordered by capability and, within it, by their order in the delta.
- `id` is present only when the requirement name carries a valid identifier or a provisional (`prov:<series>:<ordinal>`); then `provisional: true` marks the provisional ones. A name without an identifier has no `id`: it is resolved by exact title when composed, and the canonical spec is never read here.
- `creates` holds the ADDED requirements, with a new capability written as a full spec counting as ADDED; `modifies` holds MODIFIED, REMOVED and RENAMED. An item never appears in both lists.
- The field is omitted entirely, and the output is byte-for-byte what it was before, only when: the change has no readable delta files (no `specs/`, deltas without any requirement, or the `engram` or `none` store, which keeps no files); the change is already archived (its declaration is integrated and the saved trace replaces it); or the ID pattern is inaccessible.
- `nextRecommended`, `dependencies` and `blockedReasons` never depend on it.

## ISO Evidence

`iso` is an additive, optional field of the status. It projects the ISO declaration of the project (`sdd: {iso: true}` in `axiom.yaml`) and of the selected change, so orchestrators and phase skills never read `axiom.yaml` or `kickoff.yaml` themselves. The formats the rules refer to are in `sdd-iso-convention.md`.

- `project` is `iso` (the project declares `iso: true`), `not_iso` (`iso: false`, or an `sdd:` block without the key) or `invalid` (the block is invalid, contradicts `workflow.lane: odd`, or `axiom.yaml` cannot be read). `invalid` fails closed: it is never read as `not_iso`, and `reason` carries the error and its correction, with or without a selected change.
- `change` is `iso` or `not_iso`, read from the snapshot that `axiom sdd kickoff seal` copied into `kickoff.yaml`. Only a seal made in an ISO project carries that snapshot, so a change without it (a project that is not ISO, a seal made before the declaration existed, or a retro-seal with `--infer`) is not ISO, even if the project later declares ISO, and no ISO rule applies to it. When the snapshot differs from the current declaration, a note says so and the rules of the change follow its snapshot.
- `matrix` appears only in an ISO change whose apply is finished: `state` is `valid`, `invalid`, `missing`, or `not_required` (a bug without impact on the spec and without matrix), `successful` is true when the matrix is valid (or not required) and no row fails, and `findings` counts the findings; their detail is in `blockedReasons`. The orchestrator reads it to decide whether a verify is clean, without reading the report.
- An ISO project only uses SDD: every project that projects `project: iso` sends all work, including small, understood work, through the SDD lane.

### Typed reasons

An ISO refusal is a typed reason in `blockedReasons` (or `notes`), in the form `blocked(<token>): <detail>; <continuation>`. The detail names the domain, section, requirement, row or file; the continuation says what to do. One finding produces one reason, and `axiom sdd continue` reflects them unchanged. Follow the continuation: never reinterpret a token. The closed list:

| Token | Applies to | Stage | Continuation |
|---|---|---|---|
| `bug_report_incomplete` | every project | specs | complete `Observado:` or `Esperado:`, or add `## Informe de bug` to `proposal.md` |
| `bug_no_impact_incomplete` | every project | specs | add the line `Sin impacto en la spec` or a non-empty `Motivo:` to `## Impacto en la spec` |
| `iso_declaration_invalid` | selected change with an invalid or contradictory `sdd:` | archive | `axiom workspace validate`; for the contradiction, retire `iso` or the `odd` lane |
| `iso_requirement_id` | ISO | specs | add or fix an identifier valid for the project's `sdd.id_pattern` (default `REQ-<n>.<m>`) in the requirement name; a RENAMED entry when the requirement exists without one |
| `iso_requirement_scenarios` | ISO | specs | add a `#### Scenario:` to the requirement, or rename a repeated scenario |
| `iso_coverage` | ISO | tasks | add `Cubre: REQ-x` to some task |
| `iso_cubre_unknown` | ISO | tasks | fix the cited identifier or remove it |
| `iso_bug_requirement` | ISO | tasks | cite the existing requirement with `Cubre:`, or handle it as a normal change with a delta |
| `iso_bug_contradiction` | ISO | tasks | remove the `Cubre:` line, or remove the no-impact mark and cite an existing requirement |
| `iso_matrix_missing` | ISO | archive | run `sdd-verify` to write `## Matriz de verificación` in `verify-report.md` |
| `iso_matrix_invalid` | ISO | archive | run `sdd-verify` to fix the row the reason names |
| `iso_matrix_failed` | ISO | archive | fix the failing behaviour, then run `sdd-verify` again |
| `iso_store_unsupported` | ISO change with `engram` or `none` store | archive | declare `artifact_store: openspec` or `hybrid` in `openspec/config.yaml` |

- The reasons of the `specs` and `tasks` stages are blocking reasons: the route stays on the phase that must fix them. The reasons of the `archive` stage always appear in `notes`, and in `blockedReasons` only when, without them, the route would be `archive`; a change with pending tasks keeps routing to `apply`.
- Outside an ISO change none of the `iso_*` tokens appears. `bug_report_incomplete` and `bug_no_impact_incomplete` also apply outside ISO, because the bug profile is available to every project; `iso_declaration_invalid` applies to any selected change when the project declaration is invalid.
- `blocked(wrong_branch)` is still projected first.

### Verify route in an ISO change

In an ISO change `verify` is mandatory before archive. When apply is finished and the matrix is missing or invalid (`iso_matrix_missing`, `iso_matrix_invalid`), `nextRecommended` is `verify` with the reason in `blockedReasons`, and a `continuous` orchestrator chains it like any other recommended phase. With a valid matrix that has failing rows (`iso_matrix_failed`) the route is `resolve-blockers`. The `verify` route replaces `await-gate` only when the open gate is `integration`; the gates `spec`, `design`, `tasks` and `role-apply:<role>` keep their precedence. Every other change keeps verification optional.

## Governance (sealed kickoff)

`governance` is an additive, optional field. It is omitted entirely (never `null`) for a change with no sealed `kickoff.yaml`; every sealed change carries it:

```yaml
governance:
  kickoff: { schema, flowMode, executionStyle: continuous | checkpointed, docsPublication?, explainerHtml?, sealedAt, sealedBy } # handoffPolicy? appears only when an older kickoff.yaml carries it; it is deprecated and changes nothing; docsPublication? is `auto` only when the person authorized it at sealing
  roster: { source: kickoff, roles: [<role>, ...] } # in the order the kickoff names them
  gates: [{ key, status, blocks, reason?, reopened?, handedOff?, handedOffTo?, commitReview?, evidenceKind? }]
```

- `taskProgress.deferred` counts the deferred tasks: unchecked checkboxes that carry `[diferida: <motivo>]` (or `[deferred: <motivo>]`) with a non-empty reason. They stay in `total`, never count in `pending`, so they neither keep `role-apply` closed nor block verify and archive (`allComplete` is `total > 0` and `pending == 0`). `taskProgress.deferredTasks` lists each one with its tasks file, 1-based line, text, reason and `state`: `pending` until the `integration` gate is approved with `deployment` evidence, `closed` afterwards. `evidenceKind` appears only on the approved `integration` gate. Removing a checkbox is never the way to defer a task.

- `roster` is present for every sealed change, in both execution styles, so a multi-role change (for example `backend` and `frontend`) is visible even when it runs `continuous`. Task progress per role is not a separate field: `taskProgress` is the aggregate over every role's `tasks.<role>.md`, and `artifactPaths.tasks` lists those files in roster order.
- `kickoff.docsPublication` is `auto` only in a `continuous` change whose kickoff was sealed with `--docs-publication auto`: the orchestrator then runs `axiom sdd publish` without asking when `spec`, `design` and `tasks` close and after archive. It is absent otherwise, and a kickoff sealed before this field never publishes automatically.
- `kickoff.explainerHtml` is `yes` or `no`, present only when the `kickoff.yaml` carries the key; absent is `no`. With `yes`, `sdd-spec` and `sdd-design` also write `resumen-spec.html` and `resumen-design.html`.
- `explainer` (optional, at the root of the status) is informational, also in an ISO change: it never changes `nextRecommended`, `dependencies`, `blockedReasons`, `iso` or a gate digest. It is omitted (never `null`) unless `axiom.yaml` has an `sdd:` block (valid or not) or is unreadable, or the selected, non-archived change is sealed with `explainerHtml: yes`; an existing `resumen-*.html` alone never makes it appear. `project` is `ask`, `always`, `never` or `invalid`, and `reason` carries the error with its continuation only with `invalid`; absent means `ask`. `error` reports a failure to read the change documents. `spec` and `design` appear only with `explainerHtml: yes` and the `openspec` or `hybrid` store, and only when the source md exists: `{ state, path, expectedDigest, error? }`, where `state` is `fresh`, `stale` or `missing` (absent next to `error`), `path` is the absolute path of `resumen-<kind>.html`, and `expectedDigest` (`sha256:<hex>`) is the literal value the phase copies into `<meta name="axiom-source-digest">`: never compute a digest by hand.
- `acceptanceTests` (optional, at the root of the status) is informational: it never changes `nextRecommended`, `dependencies`, `blockedReasons`, `notes`, `gates` or a gate digest, and it never blocks a gate or archive. It is omitted (never `null`) unless `axiom.yaml` declares an `acceptance_tests:` block (valid or not) or is unreadable, or the selected, non-archived change has a `pruebas.md`; omitted is the same as `active: false`, so the status of a project without the block does not change. `active` is the effective `acceptance_tests.enabled` (never assumed: with an invalid block or a topology rule violation it is `false` and `error` carries the cause with the continuation `corrígela con axiom workspace validate --path <master>`); `environments` appears only with `active` and is the closed domain of the `Entornos` column. `warning` (`pruebas_ausente: ...`) appears only with `active`, finished tasks and no `pruebas.md`, and is informative. `battery` appears only when the selected change has a `pruebas.md`: `{ path, cases, scenarios: {covered,total}, requirements: {covered,total}, findings, error? }`, where `findings` is the number of findings of `axiom sdd tests check`; `error` (an unreadable kickoff, an inaccessible ID pattern, no delta specs) replaces the counts. With the function not active and a `pruebas.md` present, the check runs without validating `Entornos` (there is no declared domain). `marks` appears only in a `multirepo` change with `active`, a `pruebas.md` and a `pruebas-estado.yaml` with valid entries (or unreadable): `{ path, summary, environments: [{environment,total,ok,ko,blocked,na,unmarked,stale}], orphans, invalid, pending?, pendingUnavailable?, error? }`. `summary` is the canonical text per environment (for example `pre: 5/5 ok; local: 1/2 ok, 1 caducada`) that `integration` and the `archive-report` copy verbatim; `pending` is the number of local marks missing from `refs/remotes/origin/<integration branch>` (read without network) and is replaced by `pendingUnavailable` (the engine refusal code) when that read is not possible; `error` (an unreadable file) replaces the counts. It is informative: it never changes `nextRecommended`, `dependencies`, `blockedReasons`, `notes`, `gates` or a digest. `sdd-tasks` writes `pruebas.md` only when `acceptanceTests.active` is `true` in an SDD change; an ODD change never does.
- `gates` is populated only when `kickoff.executionStyle` is `checkpointed`. Under `continuous` it is always `[]`: no gate is evaluated or presented, and the orchestrator chains phases without stopping.
- `handedOff` and `handedOffTo` appear on a gate approved with exit 2 of its stop (approve, publish and stop): `handedOffTo` names the phase handed to another person (`design`, `tasks`, `apply`, `apply:<role>,<role>` for the roles still pending, or `verify` after the last role). Both are absent on exits 1 and 3. They are information only: the route (`nextRecommended`) is the one an ordinary approval yields, and nothing is blocked by them.
- `commitReview` appears only on the `tasks` gate once it is `approved`, in a `checkpointed` change: it is the per-commit review mode recorded with that approval (`notify`, `stop` or `stop-before-commit`), or `notify` when the record carries none. Its absence on any consumer means `notify`: it is absent on a pending `tasks` gate, on every other gate and under `continuous`. It survives exit 2 (`handedOff`) and is information only: it never changes `nextRecommended` or the dependencies.
- `gateQuestion` (the typed gate-decision envelope) appears only while `nextRecommended` is `await-gate`, which only a `checkpointed` change with an open gate can reach. Never expect it under `continuous`. For `spec`, `design`, `tasks` and `role-apply:<role>` it offers three choices in the order `rejected`, `hand_off`, `approved`, every one resolved with `axiom sdd gate record`; with the `none` artifact store it offers two (`rejected`, `approved`) plus `handOffUnavailable`, which names the store that makes exit 2 unavailable. The `integration` gate keeps its two choices. On a planning gate whose store keeps files, the question also carries `publication: { remote, branch, prTarget?, invocation }` (the remote is always `origin`, `branch` is the branch that is pushed, `prTarget` is informative and absent in the in-place integration of a `multirepo` specs repository, and `invocation` is an `axiom sdd publish` bound to that branch with `--branch`), or `publicationUnavailable: "<code>"` (for example `wrong_branch`) when the target cannot be resolved; the choices are then still the `gate record` ones. Approving with exit 2 or 3 is the authorization of that push of documents and of nothing else. `axiom sdd gate record --json` returns the same `publish` (or `publishUnavailable`) on every approval except `integration`: it only calculates the invocation, and the orchestrator runs it once afterwards.
- `publication` (optional, at the root of the status, next to `gateQuestion`) says whether `axiom sdd publish` has something to do for the selected change right now, calculated with reads only (no network, no writes). It appears only when the moment of publication has arrived (a `checkpointed` change with an approved gate other than `integration` whose next phase has not started yet: the phase judged by the first open gate has no artifact, and for `role-apply:<role>` no completed task and no apply progress, so iterating a phase publishes nothing; a `continuous` change with `docsPublication: auto` whose `specs`, `design` or `tasks` are done, none of them partial, before `apply` starts; an archived `continuous` change with `docsPublication: auto`, with `archive: true`) and the artifact store keeps files. `state` is `pending` (documentation uncommitted, or unpushed commits that only touch documentation or the versioned `axiom.yaml` when no other change has unpushed documents on the branch, which `axiom sdd publish` then carries with this change and warns about; it carries `invocation`, the same as `gateQuestion.publication.invocation`, with `--archive` at the archive moment), `code_unpublished` (unpushed commits touch code, so `axiom sdd publish` would refuse; it carries the `pushCommand` for the person, never run by Axiom, and `codeCommits` except for `range_too_big`), `foreign_unpublished` (unpushed commits carry documents of another change, and with them any commit of the versioned `axiom.yaml`, so `axiom sdd publish` would refuse with `foreign_docs_unpublished` before committing anything; it comes before `pending`, carries `foreignCommits`, the other changes to publish first in `foreignChanges` and the configuration path in `foreignConfig`, and never a push command nor an `invocation`) or `unavailable` (the state could not be read; `unavailable` names the code, for example `git_failed`, `wrong_branch` or `unpublished_range_unknown`). With `pending` and `code_unpublished`, `configCommits` lists those commits of `axiom.yaml` as the warning before publishing. `reasons` lists `docs_uncommitted`, `branch_ahead`, `remote_branch_missing`, `code_commits`, `range_too_big` and `foreign_docs`; `remote`, `branch` and `prTarget?` have the same shape as in the gate question. It is omitted when there is nothing to commit or push, when `origin` is not configured, with the `engram` or `none` store, and for a change that has not reached the moment of publication. The field is informational: `nextRecommended`, `dependencies` and `blockedReasons` never depend on it.
- Gate-only preconditions never apply to `continuous`: archive is not blocked by a missing `integration` gate.
- In a `checkpointed` multi-role change, `verify` is blocked until every active role has its `role-apply` gate approved, counting only the roles whose gate policy is `blocking` (the reason names the roles still pending). A `deferred` or `optional` role that is still pending never blocks `verify`: a note names it with its policy and state. The last-active-role notice of `axiom sdd gate record` is emitted when the approved gate closes the last `blocking` role. `handoff.md` plays no part in it: a `handoff.md` that exists is ignored.

## Apply State

- `blocked`: Required apply artifacts are missing, task selection is ambiguous, or action context makes edits unsafe.
- `all_done`: Tasks artifact exists and every implementation task is checked `[x]`.
- `ready`: Tasks artifact exists, at least one implementation task remains unchecked, and edit scope is safe.

## Dependency States

- `proposal`, `specs`, `design`, and `tasks` report whether prerequisite artifacts are blocked, ready, or all done.
- `apply` is `ready` only when specs, design, and tasks are available and task progress is not all done.
- `verify` is an optional diagnostic and may inspect partial implementation. Its availability never certifies a report or task completion; missing artifacts limit conclusions. In an ISO change it is mandatory before archive (see `ISO Evidence`).
- Completed implementation normally recommends `archive`; pending work normally recommends `apply`. Explicit archive can record incomplete work, but actual edit permissions and mechanical archive/spec-composition safety checks remain mandatory.
- Report presence is a locator/status fact, not a verdict. Missing, stale, malformed, or failed reports do not block archive or create remediation state, except the verification matrix of an ISO change, which is validated and must be successful. Preserve historical bytes and report actual unfinished tasks and findings without inventing PASS.
- No SDD phase launches ordinary 4R or Judgment Day. Delivery follows ordinary repository policy; optional diagnostics create no review or delivery authority.

## Action Context Guard

The orchestrator MUST carry `actionContext` into any phase launch.

- If manually reconstructed context cannot prove edit ownership or allowed edit roots, stop before editing.
- If `allowedEditRoots` is present, only edit files within those roots.
- If a command cannot prove a file is inside the authoritative workspace or allowed edit roots, stop and ask for clarification.

## Branch Guard (`blocked(wrong_branch)`)

`blocked(wrong_branch)` is the second typed reason of `blockedReasons`, next to `blocked(edit_authority_missing)`. It appears when the repository the change writes to is not on the branch the change expects.

- The reason names the repository, the current branch and the expected branch, and carries an executable continuation: `axiom branch ensure --cwd <absolute path> --change <change>` (plus `--lane` when it applies). Run it, then repeat the status. It has no consent envelope: the continuation is a command the orchestrator runs, not a grant the human answers.
- In a repository with a change branch (`monorepo-embedded`) it applies in every phase. In the archive phase the expected branch is the archive branch `<branch_prefix>/<change>-archive` and the continuation adds `--archive`: standing on the change branch, on the integration branch, or on a role branch blocks. In a `multirepo`, a code repository is checked only when apply evaluates a work unit that touches it, and the specs repository expects the integration branch, also in the archive phase.
- When `wrong_branch` and `edit_authority_missing` both apply, `wrong_branch` is projected first, because the authorized edit roots depend on the right branch; after the branch is corrected, `blocked(edit_authority_missing)` may appear.
- A change whose `kickoff.yaml` has no branch-policy snapshot (sealed before the branch policy, or with `--infer`) is exempt. Without git, or outside a git repository, the guard does not block and adds a note.
- `axiom sdd continue` reports the same block and authorizes no next phase.

## Edit Authority Consent

Status inspection requires no launch, review, delivery, or archive preflight and never runs a phase.
Without a persisted marker, missing-root status omits consent and displays explicit preparation guidance.
Before continue, the host must check current human scope includes the change-local marker; a planning-only
marker grant does not grant source roots. Read-only/excluded-marker scope suppresses the mutating call.
Continue preserves valid marker bytes and reads back the no-replace winner; malformed, inaccessible,
failed publication/readback, or detected directory replacement emits no usable consent. No universal
atomic visibility is claimed for publisher copy fallbacks. Grant and grant replay consume the CURRENT
persisted marker and refuse absent/stale identity without initializing a marker or appending authority.


A change whose tasks.md work units target paths outside `allowedEditRoots` never reports apply ready. Native status reports `applyState: blocked` and `blockedReasons` carries a `blocked(edit_authority_missing)` reason naming each unauthorized edit root and the three exits: edit tasks.md so every work unit stays inside the authorized edit roots, grant this change edit authority for the named edit roots, or mark a read-only input with `(read-only)` on its line.

- Detection is conservative prose inspection: backticked path-like tokens inside markdown checkbox lines that resolve to a path outside the authorized roots. A different repository is named by its Git root; a same-repository target is narrowed to its containing edit root; a directory in no Git repository is named as itself. A backticked path immediately followed by `(read-only)` (case-insensitive) is a read-only input and not an edit target; the marker annotates only the path it follows, so an unmarked path on the same line still counts.
- In a `multirepo`, a task path starts with the name of a repository declared in `axiom.yaml` (`web-app/src/app.ts`) and resolves in that repository: in the worktree of the role that owns the plan when `axiom branch ensure` registered it, otherwise in the repository checkout. A task path with a `..` segment or an absolute path (drive letter, UNC, `~/`, or `/` with an extension), even marked `(read-only)`, is never resolved or granted: status reports `applyState: blocked` with a `blocked(task_path_not_portable)` reason that names the plan files, the paths as written and the declared repositories, with no `consent` block. The only exit is to rewrite the paths with the repository name. `axiom sdd publish` refuses the same plans with `task_paths_not_portable` and writes nothing.
- Read-only status never prepares consent; after explicit authorized `sdd-continue` preparation, an OpenSpec-backed status reporting `blocked(edit_authority_missing)` carries the typed `axiom.sdd-integration.consent/v1` envelope as the optional `consent` block: headline, reason, `value`, the missing roots as evidence, exactly two choices with answer tokens `granted` and `declined` (each with label, effect, and an exact invocation), and an off-path note.
- A later work unit's own unauthorized root does NOT block the current work unit. It is reported as a `note(future_edit_roots)` entry in `notes` naming that future root, so the current unit's `applyState` stays `ready` and `blockedReasons` stays empty until that work unit is reached.
- Answer flow: the orchestrator relays the COMPLETE envelope losslessly as a blocking prompt. Only on the human's explicit `granted` answer does the agent execute the envelope's named grant invocation, verbatim and exactly once, then re-enter through native status. The agent NEVER runs the grant unprompted and NEVER answers on the human's behalf.
- Decline stays blocked: the agent runs the envelope's decline invocation, nothing is persisted, the change stays `blocked(edit_authority_missing)`, and the reason names all three exits.

## Status Output

Every command that acts on a change MUST show status before launching an executor or performing archive work:

- Active change selection and schemaName.
- Artifact statuses and paths/topics used as context.
- Task progress and unchecked task list when tasks exist.
- Next recommended action.
- `blockedReasons` whenever it is non-empty, including any edit-root blockers.
- `notes` whenever it is non-empty, labeled as informational and explicitly not a blocker.

For an already archived change, terminal `all_done` dependencies mean no phase remains; they do not certify implementation or verification. Read the archive report and preserved task/report artifacts for actual outcomes.
