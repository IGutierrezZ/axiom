---
description: Start a new SDD change — runs exploration then creates a proposal
agent: axiom-orchestrator
---

Follow the SDD orchestrator workflow for starting a new change named "$ARGUMENTS".

HARD GATE:
SDD Session Preflight must already be complete for this session: the pace the topology asks (the artifact store is always `hybrid` and delivery is `single-pr` unless the person asks for chained PRs). If missing, ask the exact orchestrator preflight prompt and STOP. Do not launch exploration or proposal in the same turn.

WORKFLOW:

1. Launch sdd-explore sub-agent to investigate the codebase for this change
2. Present the exploration summary to the user
3. Launch sdd-propose sub-agent to create a proposal based on the exploration
4. Present the proposal summary and ask the user if they want to continue with specs and design

CONTEXT:

- Working directory: before doing anything else, run `git rev-parse --show-toplevel 2>/dev/null || pwd` with your bash tool and use the returned path as the authoritative workspace. In OpenCode Desktop (Electron) the parse-time interpolation resolves to the app data directory, not the project.
- Current project: the `basename` of the detected workspace above.
- Change name: $ARGUMENTS
- Execution mode: ask/cache per orchestrator
- Artifact store mode: the `artifactStore` that `axiom sdd status` reports; never ask it and never hardcode one
- Delivery strategy: never asked; `single-pr` unless the person asks for chained PRs

ENGRAM NOTE:
Sub-agents handle persistence automatically using the selected artifact store. In engram/hybrid, each phase saves with topic_key "sdd/$ARGUMENTS/{type}".

Read the orchestrator instructions to coordinate this workflow. Do NOT execute phase work inline — delegate to sub-agents.
