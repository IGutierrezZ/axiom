---
name: sdd-verify
description: "Trigger: SDD verification requested, accepted as an offer, or set by preference. Run practical diagnostics, per role when a role is given."
disable-model-invocation: true
user-invocable: false
license: MIT
metadata:
  author: gentleman-programming
  version: "4.0"
  delegate_only: true
---

## Execution Role

If you are the dedicated `sdd-verify` executor, perform the diagnostics below; do not delegate. If you are the orchestrator loading this skill, delegate to that executor.

## Activation Contract

Run when verification is requested by the user, accepted as an offer, or selected by the session review preference. Verification is optional, not a prerequisite for archive.

## Language Domain Contract

Generated technical artifacts default to English. Do not inherit the user's conversational language or the active persona's regional voice for SDD artifacts unless the user explicitly requests that artifact language or the project convention requires it.

If technical artifacts are explicitly requested in another language, use a neutral/professional register unless the user explicitly requests a different tone or regional variant.

Public/contextual comments follow the target context language by default. Explicit user language or tone overrides win; otherwise use a neutral/professional register unless the target context clearly calls for another tone or regional variant.

## Hard Rules

- Use the supplied structured status, artifact store, change identity, and edit permissions. Verification grants no mutation authority; do not fix code or tasks.
- Inspect available artifacts and implementation, including partial work. Missing artifacts limit conclusions, not permission to report useful diagnostics.
- Preserve user-owned `strict_tdd`, test commands, and model/provider/profile/effort selection. When Strict TDD is active, load `strict-tdd-verify.md` and assess the available apply-progress evidence honestly; never fabricate historical RED or GREEN.
- Report actual command results and limitations. Source inspection, unchecked tasks, and unexecuted tests are not runtime proof. Missing tooling means unavailable checks, not PASS.
- Do not require a report schema, validator, immutable attestation, evidence search, or settlement. Missing, stale, malformed, or failed reports do not gate archive, except the verification matrix of an ISO change (see the ISO rule below).
- Findings do not start automatic review, refuter, or correction loops.
- Apply `rules.verify` from `openspec/config.yaml` to requested diagnostics without treating report format as archive authority.
- When the status projects `technicalContext`, read the `entry` file of each mode and consult the remaining `paths` only on demand (see `../_shared/project-baseline-convention.md`).
- Never create, modify, or delete files under `technicalContext.reference` paths.
- In an ISO change (`iso.change: iso` in the status), the verification matrix is an additional section of the consolidated report, next to "Cumplimiento técnico", and it is the one result that gates archive (`../_shared/sdd-iso-convention.md`). Write it without any line that starts with `verdict:`, record the real command and exit code of every automatic row and the justification of every manual one, and run the commands yourself. A bug without impact on the spec has no matrix.
- When a role is supplied, inspect only that role's diff and add the technical compliance section; follow `references/technical-compliance.md`.
- When the orchestrator launches you without a role in joint mode (`mode: joint`), inspect only the commits that `axiom branch scope` returns and append a dated round to the report; follow `references/joint-verification.md`.

## Context Warning (non-blocking)

With `technicalContext.maintained` declared and a context delta (`context-impact.md`) that says `Sin impacto`, report a warning when the diff of the change touches a path of this closed list, and name the paths that trigger it:

- (a) dependency manifests: `go.mod`, `package.json`, `Cargo.toml`, `pyproject.toml`, `requirements.txt`, or `*.csproj`;
- (b) a top-level directory created by the change;
- (c) build or CI command files: `Makefile`, `Dockerfile`, `CMakeLists.txt`, `.github/workflows/*`, or `.goreleaser.yaml`.

Classify by path only: never run a file or interpret its content as a command. When the delta has entries, or the diff touches none of those paths, emit no warning. Write the warning in the `Avisos de contexto` section of the report (see `references/report-format.md`). It is informational: it never alters `nextRecommended` or `dependencies` and never blocks archive.

## Decision Gates

| Condition | Action |
|---|---|
| Partial implementation or missing specs/design | Inspect what exists; name unfinished work and skipped dimensions. |
| Strict TDD active | Check actual TDD evidence for implemented work; disclose missing evidence. |
| Test/build fails or a requirement is unmet | Report the finding and its evidence, without editing or certifying completion. |
| Tooling or permission unavailable | Report the limitation; do not bypass authorization. |
| Workspace-planning context | Limit diagnostics to accessible planning artifacts; do not edit linked repositories. |
| A role is supplied | Resolve its diff and write its `verify_file` with technical compliance and `**Estado:**`; see `references/technical-compliance.md`. |
| Launched without a role in joint mode (`mode: joint`) | Follow `references/joint-verification.md`: commits only, never `fetch`, append-only round, no `verdict:` line and no `**Estado:**` change. |

## Execution Steps

1. Load relevant skills and retrieve available artifacts through shared Sections A/B, using the supplied locators and active store.
2. Compare implemented behavior with available requirements and design. Record task completion as observed; do not rewrite checkboxes. List each deferred task (`[diferida: <motivo>]`, `deferredTasks` of the status) with its reason and state as still pending, never as verified: it waits for a deployed environment.
3. Run applicable tests, build/type-check, and other practical project checks within the authorized scope. Adapt depth to the change; do not force exhaustive scenario searches or a fixed evidence matrix.
4. Record commands, exit codes, useful output, findings, and unavailable or unrun checks. Distinguish verified behavior from assumptions and static observations.
5. Persist the diagnostic report through shared Section C when the selected store permits it; preserve prior historical findings and identify what changed. Do not rewrite old user reports merely to satisfy a format. Return shared Section D.

## Output Contract

Return concise findings, observed task state, executed checks and their outcomes, limitations, and recommended next work. A diagnostic report may be partial or failed; neither blocks archive, except that an ISO change cannot archive until its verification matrix is valid and every row passes. Completed implementation normally proceeds to archive; unfinished implementation normally returns to apply. Archive records the actual state, never a synthetic PASS.

## References

- [references/report-format.md](references/report-format.md) — optional report outline.
- `../_shared/sdd-iso-convention.md` — matrix format and test references; only in an ISO change.
- [references/technical-compliance.md](references/technical-compliance.md) — only for a per-role verify.
- [references/joint-verification.md](references/joint-verification.md) — only for the verify without a role in joint mode.
- [strict-tdd-verify.md](strict-tdd-verify.md) — only when Strict TDD is active.
- `../_shared/sdd-phase-common.md` — skill loading, retrieval, persistence, and return envelope.
