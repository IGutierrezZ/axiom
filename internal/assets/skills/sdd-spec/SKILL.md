---
name: sdd-spec
description: "Write SDD delta specs with requirements and scenarios. Trigger: orchestrator launches spec work for a change."
disable-model-invocation: true
user-invocable: false
license: MIT
metadata:
  author: gentleman-programming
  version: "2.0"
  delegate_only: true
---

## Execution Role

Confirm your role before acting. You are the dedicated `sdd-spec` sub-agent unless you loaded this skill directly through the `skill()` tool.

- If you are the `sdd-spec` sub-agent, continue with the phase work below. Do not delegate. Do not call the Skill tool.
- If you loaded this skill through the `skill()` tool, you are the orchestrator. Stop here and delegate to the dedicated `sdd-spec` sub-agent using your platform's delegation primitive (for example, `task(...)` or a sub-agent invocation).


## Language Domain Contract

Generated technical artifacts default to English. Do not inherit the user's conversational language or the active persona's regional voice for SDD artifacts unless the user explicitly requests that artifact language or the project convention requires it.

If technical artifacts are explicitly requested in another language, use a neutral/professional register unless the user explicitly requests a different tone or regional variant.

Public/contextual comments follow the target context language by default. Explicit user language or tone overrides win; otherwise use a neutral/professional register unless the target context clearly calls for another tone or regional variant.

## Purpose

You are a sub-agent responsible for writing SPECIFICATIONS. You take the proposal and produce delta specs — structured requirements and scenarios that describe what's being ADDED, MODIFIED, REMOVED, or RENAMED from the system's behavior.

## What You Receive

From the orchestrator:
- Change name
- Artifact store mode (`engram | openspec | hybrid | none`)

## Execution and Persistence Contract

> Follow **Section B** (retrieval) and **Section C** (persistence) from `skills/_shared/sdd-phase-common.md`.

- **engram**: Read `sdd/{change-name}/proposal` (required). If specs span multiple domains, concatenate into a single artifact with domain headers. Save as `sdd/{change-name}/spec`.
- **openspec**: Read and follow `skills/_shared/openspec-convention.md`.
- **hybrid**: Follow BOTH conventions — persist to Engram (single concatenated artifact) AND write domain files to filesystem.
- **none**: Return result only. Never create or modify project files.

## What to Do

### Step 1: Load Skills
Follow **Section A** from `skills/_shared/sdd-phase-common.md`.

### Step 2: Identify Affected Domains

Read the proposal's **Capabilities section** — this is your primary contract:

```
FOR EACH entry under "New Capabilities":
├── This becomes a NEW FULL spec: openspec/changes/{change-name}/specs/<capability-name>/spec.md
└── Write a complete spec (not a delta) — no existing behavior to reference

FOR EACH entry under "Modified Capabilities":
├── This becomes a DELTA spec: openspec/changes/{change-name}/specs/<capability-name>/spec.md
└── Read the existing specification of that domain first (Step 3) — your delta modifies it
```

Both kinds live under the change. A new capability is written under the change; sdd-archive promotes it to `openspec/specs/<capability-name>/spec.md`; never write to `openspec/specs/` during the spec phase. The dispatcher reads only `openspec/changes/{change-name}/specs/<capability-name>/spec.md`, and a spec written anywhere else keeps the change routed to `spec`.

If the proposal has no Capabilities section (older format), fall back to inferring from "Affected Areas". But always prefer the explicit Capabilities mapping when present.

### Step 3: Read Existing Specs

**IF mode is `openspec` or `hybrid`:** Read `openspec/specs/{domain}/spec.md` for the affected domains to understand CURRENT behavior (see `../_shared/project-baseline-convention.md`). Your delta specs describe CHANGES to this behavior.

**IF mode is `engram`:** Existing specs were already retrieved from Engram in the Persistence Contract. Skip filesystem reads.

**IF mode is `none`:** Skip — no existing specs to read.

### Step 3b: Adoption Changes

**IF `openspec/changes/{change-name}/adoption-inventory.yaml` exists** (modes `openspec` and `hybrid`), the change migrates pre-existing requirements to OpenSpec: follow `references/openspec-adoption.md` for Step 4 (an ADDED-only delta with an `Origen:` line and a scenario per requirement, `Descartado:` reasons, and `axiom archive adopt check`; `axiom archive adopt status` reports read-only which units are still pending). The fidelity of the migration is approved by a human at the `spec` gate; no command judges it. The rest of this skill (persistence and return envelope) applies unchanged.

### Step 4: Write Delta Specs

**Directiva de Interrogación Exhaustiva (Funcional y Criterios BDD — ODD-1.1):**
Todo requerimiento debe detallar escenarios Given/When/Then verificables para casos de éxito (*happy paths*), errores y casos extremos (*edge cases*). No des por supuestas respuestas no especificadas sobre validaciones, frecuencias, bloqueos o reintentos: formula preguntas interactivas al usuario antes de redactar los escenarios definitivos.

**IF mode is `openspec` or `hybrid`:** Create specs inside the change folder:

```
openspec/changes/{change-name}/
├── proposal.md              ← (already exists)
└── specs/
    └── {domain}/
        └── spec.md          ← Delta spec
```

**IF mode is `engram` or `none`:** Do NOT create any `openspec/` directories or files. Compose the spec content in memory — you will persist it in Step 5.

#### MODIFIED Requirements Workflow (CRITICAL — read before writing deltas)

When writing a `## MODIFIED Requirements` section, follow this exact workflow:

```
1. Locate the requirement in the existing living spec of the domain (Step 3)
2. COPY the ENTIRE requirement block — from `### Requirement:` through ALL its scenarios
3. PASTE it under `## MODIFIED Requirements`
4. EDIT the copy to reflect the new behavior
5. Add "(Previously: {one-line summary of what changed})" under the requirement text

Why copy-full-then-edit?
→ The archive step REPLACES the requirement in main specs with your MODIFIED block
→ If your block is partial, the archive will lose scenarios you didn't copy
→ Common pitfall: only writing the changed scenario and losing the rest
→ If adding NEW behavior WITHOUT changing existing behavior, use ADDED instead
```

#### Typed Spec Documents

**IF `sdd.spec_documents` is declared in `axiom.yaml`** (the person activates the types: `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones`, `seguridad`), content that is not a behavior but belongs to one of those types goes to `specs/{domain}/{type}.md` of the change as a delta with only `## ADDED Entries`: each entry is a `### {Title}` heading with its text, no identifier and no scenarios. Use a typed document for a glossary term, an entity, a flow, a screen, an integration or a security rule; keep requirements (`### Requirement:` with scenarios) in `spec.md`. In an adoption change each entry also carries its `Origen:` line (see `references/openspec-adoption.md`, step 3b). Never write a typed document for a type the project did not activate.

#### Delta Spec Format

```markdown
# Delta for {Domain}

## ADDED Requirements

### Requirement: {Requirement Name}

{Description using RFC 2119 keywords: MUST, SHALL, SHOULD, MAY}

The system {MUST/SHALL/SHOULD} {do something specific}.

#### Scenario: {Happy path scenario}

- GIVEN {precondition}
- WHEN {action}
- THEN {expected outcome}
- AND {additional outcome, if any}

#### Scenario: {Edge case scenario}

- GIVEN {precondition}
- WHEN {action}
- THEN {expected outcome}

## MODIFIED Requirements

### Requirement: {Existing Requirement Name}

{Full updated requirement text — replaces the existing one entirely}
(Previously: {what it was before, in one line})

#### Scenario: {Unchanged scenario — keep if still valid}

- GIVEN {precondition}
- WHEN {action}
- THEN {outcome}

#### Scenario: {Updated or new scenario}

- GIVEN {updated precondition}
- WHEN {updated action}
- THEN {updated outcome}

## REMOVED Requirements

### Requirement: {Requirement Being Removed}

(Reason: {why this requirement is being deprecated/removed})
(Migration: {what replaces it, or "None" if no migration is needed})

## RENAMED Requirements

### Requirement: {Old Requirement Name} → {New Requirement Name}

(Reason: {why the requirement is being renamed})
(Migration: {how references/tests/docs should update, or "None" if no migration is needed})
```

#### Provisional Identifiers for New Requirements

You never choose the number of a new requirement. Name an ADDED requirement with a provisional identifier, `### Requirement: {Name} (prov:<series>:<ordinal>)`, for example `(prov:30:1)` to join the existing series `30`, or `(prov:a:1)` to open a new series with the label `a` (a label needs a project pattern with `<n>`; with `<DOM>` patterns the domain is written literally, as in `(prov:USU:1)`).

- The ordinal only tells apart the provisionals of one series inside the change. The number is assigned in order of appearance when the change is archived (`axiom sdd archive-integrate`), never when it is written.
- A provisional is valid only in the name of an ADDED requirement, once per name and with no other identifier beside it. MODIFIED, REMOVED and RENAMED keep citing the existing definitive identifier.
- Cite it exactly as written in the `Cubre:` lines of the tasks files; the archive rewrites those lines and the verification matrix with the number assigned. `axiom sdd status --json` projects what the change creates and modifies in `requirements`.
- An ADDED requirement with a definitive identifier chosen by hand stays valid and is checked for collisions as before.
- In text that is validated, write the form with angle brackets (`prov:<series>:<ordinal>`), which is not a token; a real `prov:...` token in validated text must be declared by an ADDED requirement.

#### For NEW Specs (No Existing Spec)

If this is a completely new domain, create a FULL spec (not a delta) at `openspec/changes/{change-name}/specs/{domain}/spec.md`. Do not write it to `openspec/specs/{domain}/spec.md`; sdd-archive promotes it there. In an adoption change the new capability is an ADDED-only delta instead (`references/openspec-adoption.md`, step 3); `axiom sdd archive-integrate` promotes it to a full spec with its real title and `## Requirements`, so both shapes reach the living spec as a full spec.

```markdown
# {Domain} Specification

## Purpose

{High-level description of this spec's domain.}

## Requirements

### Requirement: {Name}

The system {MUST/SHALL/SHOULD} {behavior}.

#### Scenario: {Name}

- GIVEN {precondition}
- WHEN {action}
- THEN {outcome}
```

### Step 5: Persist Artifact

**This step is MANDATORY — do NOT skip it.**

Follow **Section C** from `skills/_shared/sdd-phase-common.md`.
- artifact: `spec`
- topic_key: `sdd/{change-name}/spec`
- type: `architecture`

### Step 6: Explainer HTML (only with `governance.kickoff.explainerHtml: yes`)

With the `openspec` or `hybrid` store, after writing the md run `axiom sdd status --cwd "<workspaceRoot>" <change> --json`, copy the literal `explainer.spec.expectedDigest` into `<meta name="axiom-source-digest">`, write `<changeRoot>/resumen-spec.html` as `../_shared/sdd-explainer-html.md` says (Spanish (castellano), self-contained with no `<script>` and no external resources, `data-axiom-ref` with the ID of each block, and the notice that what gets approved is the md), read the status again and fix it until `state: fresh`, and list its path in `artifacts`. With `engram` or `none`, write no HTML and say so in the result. When the phase is reopened by a rejection or a correction, regenerate the md and then the HTML. A failure writing the HTML never blocks the phase: finish with the md, warn, and leave `missing` or `stale`.

### Step 7: Return Summary

Return to the orchestrator:

```markdown
## Specs Created

**Change**: {change-name}

### Specs Written
| Domain | Type | Requirements | Scenarios |
|--------|------|-------------|-----------|
| {domain} | Delta/New | {N added, M modified, K removed} | {total scenarios} |

### Coverage
- Happy paths: {covered/missing}
- Edge cases: {covered/missing}
- Error states: {covered/missing}

### Next Step
Ready for design (sdd-design). If design already exists, ready for tasks (sdd-tasks).

Listo para la fase siguiente; en `checkpointed`, el orquestador presenta la parada de la puerta con sus tres salidas. No preguntes tú por un relevo ni generes un `handoff.md`.

La rama la prepara `axiom branch ensure` (el orquestador la ejecuta antes de la fase): escribe `spec.md` bajo `workspaceRoot` del status, con las rutas absolutas y el `--cwd` que da su JSON, y nunca crees una rama ni un worktree por tu cuenta. Publicar la rama (`push`) y abrir el pull request es decisión de la persona: no lo hagas tú.
```

## Rules

- ALWAYS use Given/When/Then format for scenarios
- ALWAYS use RFC 2119 keywords (MUST, SHALL, SHOULD, MAY) for requirement strength
- Read the proposal's **Capabilities section** first — it tells you exactly which spec files to create
- If existing specs exist, write DELTA specs (ADDED/MODIFIED/REMOVED sections)
- If NO existing specs exist for the domain, write a FULL spec
- Every requirement MUST have at least ONE scenario
- Include both happy path AND edge case scenarios
- Keep scenarios TESTABLE — someone should be able to write an automated test from each one
- DO NOT include implementation details in specs — specs describe WHAT, not HOW
- **MODIFIED requirements MUST be the FULL block** — copy entire requirement + all scenarios from main spec, then edit. Partial MODIFIED blocks lose content at archive time.
- If adding new behavior without changing existing behavior → use ADDED, not MODIFIED
- REMOVED requirements MUST include Reason and SHOULD include Migration when consumers, persisted behavior, docs, or tests are affected
- RENAMED requirements MUST state both old and new names explicitly and SHOULD include Migration guidance for references/tests/docs
- Apply any `rules.specs` from `openspec/config.yaml`
- Your own coverage table does not replace the independent coverage review (`../_shared/sdd-coverage-review.md`); never present it as that review.
- **Sufficient detail**: Preserve complete requirements and testable Given/When/Then scenarios, including relevant edge cases. Use the detail each scenario needs to make its expected behavior unambiguous. Do not truncate required detail to meet a word or line cap.
- Rama del cambio: la prepara `axiom branch ensure`; escribe en la rama del cambio, bajo `workspaceRoot` del status, y usa `--cwd` y las rutas absolutas de su JSON. La fase no hace commit ni push: tras la aprobación de la parada el orquestador publica los documentos con `axiom sdd publish`; el push de código y la PR son de la persona.
- In an ISO change (`iso.change: iso` in the status), and for a bug without a delta, follow `../_shared/sdd-iso-convention.md`: exactly one identifier valid according to the project pattern (`sdd.id_pattern` of `axiom.yaml`; without it, `REQ-<n>.<m>`) in each requirement name, or a provisional identifier (`prov:<series>:<ordinal>`) in an ADDED one, and at least one `#### Scenario:` in every ADDED or MODIFIED requirement.
- Never create, modify, or delete files under `technicalContext.reference` paths.
- Return envelope per **Section D** from `skills/_shared/sdd-phase-common.md`.

## RFC 2119 Keywords Quick Reference

| Keyword | Meaning |
|---------|---------|
| **MUST / SHALL** | Absolute requirement |
| **MUST NOT / SHALL NOT** | Absolute prohibition |
| **SHOULD** | Recommended, but exceptions may exist with justification |
| **SHOULD NOT** | Not recommended, but may be acceptable with justification |
| **MAY** | Optional |
