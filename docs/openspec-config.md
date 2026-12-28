# OpenSpec Config for SDD

`openspec/config.yaml` is a documented project-level convention for SDD in `axiom` when working in `openspec` or `hybrid` persistence modes.

It is useful, and parts of the SDD prompt/skill stack look for it today, but this should not be read as a formally versioned runtime schema enforced by Go code.

## What "Support" Means Today

In the current repo, `openspec/config.yaml` support is mostly prompt-driven:

- SDD skills and orchestrator prompts tell agents to read or write this file
- `sdd-init` and shared convention examples show file shapes agents are expected to create
- later phases may reuse values such as `context`, `strict_tdd`, `rules`, and `testing`

What is NOT true today:

- there is no Go-side parser or validator that enforces a canonical `openspec/config.yaml` schema
- there is no strong compatibility contract guaranteeing every documented field is consumed uniformly across all phases
- the exact shape is still best understood as the repo's current convention, not a locked public spec

## What This File Can Customize

This file is used by the SDD skills as shared project context and as a place to declare phase-specific rules.

`openspec/config.yaml` can be used to customize SDD behavior by project conventions, specifically:

- project context reused across phases
- strict TDD enablement
- phase-specific rules for proposal, specs, design, tasks, apply, verify, and archive
- command and coverage overrides used by apply/verify prompts
- cached testing capabilities for apply/verify flows

## Which Phases Reference It

The following SDD phases explicitly reference `openspec/config.yaml` in the current prompt/skill assets:

| Phase | How it uses the config |
|-------|-------------------------|
| `sdd-init` | In OpenSpec and hybrid modes, prompt instructions tell the agent to create the file and write detected `context`, `rules`, and `testing` sections. An existing file changes only with your approval: the agent shows each key with its current and proposed value first. |
| `sdd-explore` | Reads it as part of project context discovery. |
| `sdd-propose` | Applies `rules.proposal` if present. |
| `sdd-design` | Applies `rules.design` if present. |
| `sdd-spec` | Applies `rules.specs` if present. |
| `sdd-tasks` | Applies `rules.tasks` if present. |
| `sdd-apply` | Reads `strict_tdd`, `testing`, and `rules.apply` if present. |
| `sdd-verify` | Reads `strict_tdd`, `testing`, and `rules.verify` if present. |
| `sdd-archive` | Applies `rules.archive` if present. |

## Synthesized Convention Example

Combining the current shared convention doc, `sdd-init` guidance, and apply/verify references, the practical top-level structure looks like this:

```yaml
schema: spec-driven

context: |
  Tech stack: ...
  Architecture: ...
  Testing: ...
  Style: ...

strict_tdd: true

rules:
  proposal:
    - Include rollback plan for risky changes
  specs:
    - Use Given/When/Then for scenarios
  design:
    - Document architecture decisions with rationale
  tasks:
    - Keep tasks completable in one session
  apply:
    - Follow existing code patterns
  verify:
    test_command: ""
    build_command: ""
    coverage_threshold: 0
  archive:
    - Warn before merging destructive deltas

testing:
  strict_tdd: true
  detected: "YYYY-MM-DD"
  runner:
    command: "go test ./..."
    framework: "Go standard testing"
```

Treat this as a practical synthesis of fields the prompt layer currently may read or emit, not as a strict schema definition.

## Field Reference

### `schema`

- Expected value in examples: `spec-driven`
- Purpose: identifies the file as an SDD/OpenSpec config in current examples and shared conventions.

### `context`

- Type: multiline string
- Purpose: cached project context for later SDD phases.
- Typical contents: stack, architecture, testing, style, and other project conventions.

### `strict_tdd`

- Type: boolean
- Referenced by: `sdd-init`, orchestrator prompts, `sdd-apply`, `sdd-verify`
- Purpose: enables or disables strict TDD behavior when testing support exists.

### `rules`

- Type: phase-keyed map
- Purpose: attach project conventions to each SDD phase.
- Known phase keys:
  - `proposal`
  - `specs`
  - `design`
  - `tasks`
  - `apply`
  - `verify`
  - `archive`

### `testing`

- Type: structured object
- Usually written by: `sdd-init`
- Referenced by: `sdd-apply`, `sdd-verify`
- Purpose: cache detected testing capabilities so phases do not have to rediscover them every time.

## Caveats

### Shape Is Not Fully Uniform

There are important inconsistencies in the current examples and skill references:

- `sdd-init` shows `rules.apply` and `rules.verify` as plain instruction lists.
- The shared OpenSpec convention doc shows `rules.apply` with `tdd` and `test_command`, and `rules.verify` with structured override keys.
- `sdd-apply/strict-tdd.md` refers to `rules.apply.test_command`.
- `sdd-verify` refers to `rules.verify.test_command`, `rules.verify.build_command`, and `rules.verify.coverage_threshold`.

That means `rules.apply` and `rules.verify` are currently treated as if they may contain structured keys, while other examples also show those same phase rules as plain lists.

### Prefer "Current Convention" Over "Stable Contract"

If you are documenting or relying on this file, the safest framing today is:

- `openspec/config.yaml` is part of the documented OpenSpec workflow
- several SDD skills and prompt assets look for it and may write to it
- the documented fields reflect current repo conventions
- consumers should not assume a formally enforced, versioned runtime schema unless the implementation adds explicit parsing/validation later

## Configuration boundary with `axiom.yaml`

An SDD project is configured in two files, and each one has its own responsibility. The boundary is:

| File | What it declares | What validates it |
|------|------------------|-------------------|
| `axiom.yaml` | The structural declaration: `technical_context` (the `maintained` and `reference` technical context) and the project policy blocks. `governance.context` is unchanged and coexists with them. The `baseline` block is retired | Loading `axiom.yaml` (strict syntax) and `axiom workspace validate` (files and artifact store) |
| `openspec/config.yaml` | The behavioral rules: `rules.<phase>`, `strict_tdd`, `testing`, and `artifact_store` | Nothing in Go: it is the convention described in this document |

Specifically:

- `technical_context` lives only in `axiom.yaml`. A key with that name in `openspec/config.yaml` has no effect: the status does not project it and archive does not read it. The retired `baseline` block is not accepted in `axiom.yaml` either: it is rejected with the typed error `baseline_retired` and the continuation `axiom archive adopt`.
- The behavioral rules (`rules.<phase>`, `strict_tdd`, `artifact_store`) stay in `openspec/config.yaml` and do not move to `axiom.yaml`.
- A maintained technical context (`technical_context.maintained`) requires a file-based artifact store, because the archive integration reads and writes the change folder. If `openspec/config.yaml` declares `artifact_store`, it must be `openspec` or `hybrid`. With `engram` or `none`, `axiom workspace validate` reports an error and the status blocks only archiving, naming the cause and the continuation. When no `artifact_store` is declared, validation reports nothing for this reason and `axiom sdd status` reports `hybrid`; a context declared only as `reference` does not require a file-based store.
- SDD artifacts are always saved to both OpenSpec and Engram. `axiom sdd status` reports `hybrid` when `artifact_store` is missing and also when it is `openspec`, so there is no need to declare it. Status still reads those changes from their files; if Engram is unavailable, the phase keeps the files and reports the Engram copy as pending. This includes the progress of `sdd-apply`: `openspec/changes/<change>/apply-progress.md` and the observation `sdd/<change>/apply-progress` hold the same cumulative report. A later batch resumes from whichever copy exists and completes the missing one.
- `acceptance_tests` also lives only in `axiom.yaml`: `acceptance_tests: { enabled: <bool>, environments: [<string>, ...] }`, valid with `enabled: true` only in a `multirepo` topology (checked by `axiom workspace validate`). When active, `sdd-tasks` writes `pruebas.md`, which `axiom sdd tests check --change <name>` cross-checks against the change's delta specs. An invalid block never blocks archiving.
- Skills do not interpret `axiom.yaml` on their own: they read the `technicalContext` locators from the status (`axiom sdd status --json`).

To check the declaration: `axiom workspace validate --path <master folder>`.

### Where each piece lives (RF-CTX-21)

- `technical_context` lives in `axiom.yaml` and nowhere else. The `baseline` block is retired: the only living spec is OpenSpec (`openspec/specs/`), and a project with its own requirement documents migrates them with `axiom archive adopt scan` and `axiom archive adopt check`.
- `rules.<phase>`, `strict_tdd` and `artifact_store` stay in `openspec/config.yaml`; none of them moves to `axiom.yaml`.
- The technical context is checked and integrated with `axiom archive context check|prepare|verify|show`, and the living spec of an ODD feature with `axiom archive integrate --odd <feature>`.

### Requirement identifiers of this repository (`sdd.id_pattern` and `openspec/id-map.yaml`)

Axiom's own living specs number their requirements with its own pattern, declared in `axiom.yaml`:

```yaml
sdd:
  id_pattern: "RF-<DOM>-<NN>"
```

Every `### Requirement:` title in `openspec/specs/` ends with an identifier of that form, for example `RF-TRC-02`. Projects that declare no `sdd.id_pattern` keep the default `REQ-<n>.<m>`; the default is unchanged and is what other projects see.

The identifiers that Axiom used before the migration (`REQ-<n>.<m>`) are not lost:

- `openspec/id-map.yaml` (schema `axiom.id-map/v1`) maps each requirement to its new identifier, its old identifier or identifiers, and the capability that owns it. A legacy number is only unique inside a capability, so the same old identifier can map to several new ones. The file is generated once, never edited by hand, and a permanent test pins its fingerprint.
- `axiom trace REQ-n.m` accepts an old identifier that appears in the map and answers with the new identifier of each capability that used it; when it maps to more than one, it reports a `legacy_ambiguous` warning and resolves all of them, so query the new identifier to narrow the answer. Without the map the command behaves as before, and an invalid map fails with a typed error before git runs.
- Archived changes under `openspec/changes/archive/` keep their original identifiers: history is not rewritten.
- Remaining mentions of an old identifier outside the archive are declared, with their reason, in `internal/idmigration/residues.yaml`; a test fails on any undeclared one.
