# Non-Interactive Mode

Use non-interactive mode for CI, scripts, or reproducible local setup.

## Command

```bash
go run ./cmd/axiom install [flags]
```

## Supported flags

- `--agent`, `--agents`: comma-separated and repeatable.
- `--component`, `--components`: comma-separated and repeatable. Without it, `install` uses the default set: Engram, SDD, skills, Context7, permissions and persona.
- `--skill`, `--skills`: comma-separated and repeatable.
- `--sdd-mode`: `single` or `multi`.
- `--scope`: `workspace` (default, writes agent-scoped files to the project root: the nearest `axiom.yaml`, else the git repository root, else the current directory) or `global` (writes to each selected agent's global config directory).
- `--dry-run`: render plan without executing.

## Environment variables

| Variable | Values | Description |
|----------|--------|-------------|
| `AXIOM_INSTALL_SCOPE` | `workspace` | Sets the install scope without a flag. Useful in CI. Only `workspace` is accepted: `global` is refused with an error and the global scope must be requested explicitly with `--scope global`. Default: `workspace`. |
| `AXIOM_NO_PERSISTENT_PATH` | `1` | On Windows, skips every write to the persistent user `PATH` (`HKCU\Environment`) and logs a short diagnostic instead; the current process `PATH` is still updated. Meant for test harnesses and CI that run the real binary. Only the exact value `1` enables it. |

With `--agent`, the install merges into the state already saved: the other agents and model assignments are kept. When the saved state already records a selection, only the fields given explicitly (`--component`, `--skills`, `--sdd-mode`) replace it. When it records none (for example, a new project seeded from the global state), any of those flags saves the whole selection of the run, so `sync` restores it and `doctor` can check an explicit `--skills` list (`project:skill_stack`). An `--agent` run without them saves no selection.

`workspace` scope applies to the selected agents' agent-scoped files such as system prompts, skills, SDD agents, and the persona file. Global-only integrations, like package installs or agent settings that must live in the tool's global config, remain global.

## Platform behavior

The installer detects the platform automatically at runtime — there is no flag to override platform selection. The detected platform profile determines which package manager is used for install commands:

| Platform | Package manager | Example install command |
|---|---|---|
| macOS | `brew` | `brew install anomalyco/tap/opencode` |
| Ubuntu/Debian | `apt` | `sudo npm install -g opencode-ai` |
| Arch | `pacman` | `sudo npm install -g opencode-ai` |
| Fedora/RHEL family | `dnf` | `sudo npm install -g opencode-ai` |

The `--dry-run` output includes a `Platform decision` line showing `os`, `distro`, `package-manager`, and `status`.

## Examples

macOS (or any supported platform — same flags, platform is auto-detected):

```bash
go run ./cmd/axiom install \
  --agent claude-code,opencode \
  --component engram,sdd,skills \
  --skill sdd-apply \
  --dry-run
```

The flags are identical across platforms. Only the resolved install commands change based on detection.

## Error handling

- Unknown or unsupported options fail fast with validation errors.
- Running on an unsupported platform exits immediately before any install work begins.
