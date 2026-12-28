# OpenSpec File Convention (shared across all SDD skills)

## Directory Structure

```
openspec/
├── config.yaml              <- Project-specific SDD config
├── specs/                   <- Source of truth (main specs)
│   └── {domain}/
│       └── spec.md
└── changes/                 <- Active changes
    ├── archive/             <- Completed changes (YYYY-MM-DD-{change-name}/)
    └── {change-name}/       <- Active change folder
        ├── kickoff.yaml     <- sealed by `axiom sdd kickoff seal` (INC-21, RF-PRE-01/RF-PRE-02); write-once
        ├── gates.yaml       <- append-only block-review-gate ledger, written by `axiom sdd gate record` (INC-21, RF-GAT-02–RF-GAT-06)
        ├── state.yaml       <- optional recovery hint; may contain dependsOn
        ├── exploration.md   <- (optional) from sdd-explore
        ├── research.md      <- (optional) source-backed research notes
        ├── proposal.md      <- from sdd-propose
        ├── specs/           <- from sdd-spec
        │   └── {domain}/
        │       └── spec.md  <- Delta spec
        ├── design.md        <- from sdd-design
        ├── tasks.md         <- from sdd-tasks (updated by sdd-apply); or tasks.<role>.md per role when kickoff.yaml seals more than one role (RF-GAT-04)
        ├── apply-progress.md <- from sdd-apply: cumulative progress of every batch; one per change, also with several roles
        ├── verify-report.md <- from sdd-verify; or verify-report.<role>.md per role (a per-role verify; `fullstack` keeps verify-report.md)
        ├── review-ledger.md <- optional judgment ledger of the single role; review-ledger.<role>.md per role (written by the orchestrator)
        ├── coverage-review.spec.md <- optional coverage review after spec (informational; never digested by a gate)
        ├── coverage-review.design.md <- optional coverage review after design (informational; never digested by a gate)
        ├── handoff.md       <- legacy: written by earlier versions when the last active role's role-apply gate was approved; today only `axiom handoff create` writes it, and no SDD phase or status reads it
        ├── context-impact.md <- context delta, only when the status projects `technicalContext.maintained`: drafted by sdd-design, kept current by sdd-apply
        └── integration.yaml <- context integration plan and trace, written by `axiom archive context prepare` and updated by `axiom archive context verify`; written by no skill
```

## Artifact File Paths

| Skill | Creates / Reads | Path |
|-------|----------------|------|
| orchestrator | Optional recovery hint | `openspec/changes/{change-name}/state.yaml` |
| sdd-init | Creates | `openspec/config.yaml`, `openspec/specs/`, `openspec/changes/`, `openspec/changes/archive/` |
| orchestrator | Seals once (`axiom sdd kickoff seal`) | `openspec/changes/{change-name}/kickoff.yaml` |
| orchestrator | Appends (`axiom sdd gate record`) | `openspec/changes/{change-name}/gates.yaml` |
| sdd-explore | Creates (optional) | `openspec/changes/{change-name}/exploration.md` |
| orchestrator | Creates optional research notes | `openspec/changes/{change-name}/research.md` |
| sdd-propose | Creates | `openspec/changes/{change-name}/proposal.md` |
| sdd-spec | Creates | `openspec/changes/{change-name}/specs/{domain}/spec.md` |
| sdd-design | Creates | `openspec/changes/{change-name}/design.md` |
| sdd-tasks | Creates | `openspec/changes/{change-name}/tasks.md`, or `tasks.<role>.md` per role when `kickoff.yaml` seals more than one role |
| sdd-apply | Updates | `openspec/changes/{change-name}/tasks.md` (marks `[x]`) |
| sdd-apply | Creates, then merges every batch (Engram: `sdd/{change-name}/apply-progress`) | `openspec/changes/{change-name}/apply-progress.md` |
| sdd-verify | Creates | `openspec/changes/{change-name}/verify-report.md` |
| sdd-verify (per role) | Creates (informational; Engram: `sdd/{change-name}/verify-report/{role}`, and `sdd/{change-name}/verify-report` for `fullstack`) | `openspec/changes/{change-name}/verify-report.<role>.md` for a role other than `fullstack` |
| orchestrator (judgment) | Writes (informational; Engram: `sdd/{change-name}/review-ledger`, and `sdd/{change-name}/review-ledger/{role}` for a role other than `fullstack`) | `openspec/changes/{change-name}/review-ledger.md`, or `review-ledger.<role>.md` for a role other than `fullstack` |
| orchestrator (coverage review) | Writes, one dated round per run (informational; Engram: `sdd/{change-name}/coverage-review/spec` and `sdd/{change-name}/coverage-review/design`) | `openspec/changes/{change-name}/coverage-review.spec.md`, `openspec/changes/{change-name}/coverage-review.design.md` |
| none (legacy) | Written by earlier versions when the last active role's role-apply gate was approved; today only `axiom handoff create` writes it, outside the SDD flow | `openspec/changes/{change-name}/handoff.md` |
| sdd-design, sdd-apply | Create, then keep current (only when the status projects `technicalContext.maintained`) | `openspec/changes/{change-name}/context-impact.md` |
| native `axiom archive context` | Writes (`prepare`, then `verify`) | `openspec/changes/{change-name}/integration.yaml` |
| sdd-archive | Moves | `openspec/changes/{change-name}/` → `openspec/changes/archive/YYYY-MM-DD-{change-name}/` |
| sdd-archive | Updates | `openspec/specs/{domain}/spec.md` (merges deltas into main specs) |

## Reading Artifacts

```
Proposal:   openspec/changes/{change-name}/proposal.md
Specs:      openspec/changes/{change-name}/specs/  (all domain subdirectories)
Design:     openspec/changes/{change-name}/design.md
Tasks:      openspec/changes/{change-name}/tasks.md
Progress:   openspec/changes/{change-name}/apply-progress.md
Verify:     openspec/changes/{change-name}/verify-report.md
Config:     openspec/config.yaml
Main specs: openspec/specs/{domain}/spec.md
```

`research.md` stores optional source-backed notes. Preserve historical research and preproposal files; no schema, revision or equality with Engram is required to propose.

## Writing Rules

- Always create the change directory before writing artifacts
- If a file already exists, READ it first and UPDATE it (don't overwrite blindly)
- If the change directory already exists with artifacts, the change is being CONTINUED
- Use `openspec/config.yaml` `rules` section for project-specific constraints per phase

## Delta Spec Sections

Delta specs MAY include these sections:

```markdown
## ADDED Requirements
## MODIFIED Requirements
## REMOVED Requirements
## RENAMED Requirements
```

- `ADDED` appends new requirements to the main spec.
- `MODIFIED` replaces the full matching requirement block in the main spec. The delta MUST contain the entire updated requirement, including unchanged scenarios that must be preserved.
- `REMOVED` deletes the matching requirement from the main spec. Each removed requirement MUST include `(Reason: ...)` and SHOULD include `(Migration: ...)` when consumers or persisted behavior are affected.
- `RENAMED` changes a requirement heading/name without changing behavior unless the delta also includes a `MODIFIED` block for the new requirement. Each rename MUST state old and new names explicitly.

## Config File Reference

```yaml
# openspec/config.yaml
schema: spec-driven

context: |
  Tech stack: {detected}
  Architecture: {detected}
  Testing: {detected}
  Style: {detected}

rules:
  proposal:
    - Include rollback plan for risky changes
  specs:
    - Use Given/When/Then for scenarios
    - Use RFC 2119 keywords (MUST, SHALL, SHOULD, MAY)
  design:
    - Include sequence diagrams for complex flows
    - Document architecture decisions with rationale
  tasks:
    - Group by phase, use hierarchical numbering
    - Keep tasks completable in one session
  apply:
    guidelines:
      - Follow existing code patterns
    tdd: false           # Set to true to enable RED-GREEN-REFACTOR
    test_command: ""
  verify:
    test_command: ""
    build_command: ""
    coverage_threshold: 0
  archive:
    - Warn before merging destructive deltas
```

## Archive Structure

When archiving, the change folder moves to:
```
openspec/changes/archive/YYYY-MM-DD-{change-name}/
```

Use today's date in ISO format. The archive is an AUDIT TRAIL — never delete or modify archived changes.
