# OpenCode compatibility

Axiom selects integrations from the detected OpenCode major version. It does
not silently migrate an existing installation. Unknown, unsupported or ambiguous
version evidence refuses incompatible writes rather than assuming V2.

| Surface | V1 | V2 (tested release: 2.0.4) |
| --- | --- | --- |
| Config, model references and permissions | Existing behavior retained | Native config/profile/MCP handling and permission-preserving merges tested |
| Managed plugins | Existing assets retained | Separate model catalog, skill registry, SDD task-result artifacts and branch guard assets (no telemetry plugin; a copy left by an earlier version is removed by hand, see [the retirement notes](releases/notas-retirada-gga-telemetria.md)) |
| Community TUI plugins | Existing integration retained | Compatibility unproven; installation/update refuses, not silently omitted |

## What is checked

- The CI job `opencode-v2-contracts` runs `scripts/test-opencode-v2-contracts.sh`:
  the four V2 assets typecheck in strict mode against the released
  `@opencode/plugin@2.0.4` declarations, in a disposable fixture with no
  lifecycle scripts, global install or user configuration.
- `internal/assets/opencode_v2_plugins_test.go` runs the model catalog and skill
  registry assets under Node against a stubbed host: catalog refresh on model
  events, per-workspace caches and disposal, and the registry's project guard and
  child cleanup. The test is skipped when Node is not available.

There is no actual-host or end-to-end V2 runtime check: behavior that depends on
a running OpenCode V2 host, such as subagent dispatch, remains unproven until it
is checked on a real installation.

## Installation boundaries

New CLI installation advice uses `@opencode/cli`; its required install scripts must
not be disabled. Plugin dependencies differ: V1 uses `@opencode-ai/plugin`, while
V2 uses `@opencode/plugin`. Existing user-owned incompatible assets are preserved.
