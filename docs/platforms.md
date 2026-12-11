# Supported Platforms

← [Back to README](../README.md)

---

| Platform | Package Manager | Status |
|----------|----------------|--------|
| macOS (Apple Silicon + Intel) | Homebrew | Supported |
| Linux (Ubuntu/Debian) | apt | Supported |
| Linux (Arch) | pacman | Supported |
| Linux (Fedora/RHEL family) | dnf | Supported |
| Linux (Fedora Silverblue) | rpm-ostree | Supported |
| Windows 10/11 | winget (dependencies) | Supported |

The "Package Manager" column is the system manager Axiom uses for dependencies. Axiom itself is not distributed through Homebrew: it comes from the release archive authenticated with minisign, through `curl -fsSL .../scripts/install.sh | bash` on Linux/macOS and `irm .../scripts/install.ps1 | iex` on Windows. The Homebrew tap of Gentleman Programming only serves `engram`.

Derivatives are detected via `ID_LIKE` in `/etc/os-release` (Linux Mint, Pop!_OS, Manjaro, EndeavourOS, CentOS Stream, Rocky Linux, AlmaLinux, etc.).

Release archives are produced for macOS and Linux (`tar.gz`) and Windows (`zip`), each on amd64 and arm64. The Windows executable is not Authenticode-signed; like the other archives, it is authenticated by the minisign-signed `checksums.txt` (see [Windows distribution](release-signing.md#windows-distribution-unsigned-binary)). Scoop is not published.

## OpenCode Managed Launcher

When OpenCode background subagents are enabled through `axiom install` or `axiom sync`, Axiom writes only its own launcher files under `~/.axiom/bin/` (or `<AXIOM_STATE_DIR>/bin/` when that variable is set). POSIX systems use `~/.axiom/bin/opencode`; Windows uses `opencode.cmd` and `opencode.ps1`. The launcher sets `OPENCODE_EXPERIMENTAL_BACKGROUND_SUBAGENTS=true` only when the variable is not already defined, so an explicit `false` always selects foreground execution.

Deactivation removes managed launcher files but may leave `~/.axiom/bin/` in `PATH`; Axiom does not clean up shell profiles.

Restart OpenCode after enabling managed activation. Restart the shell if the launcher directory has not entered PATH. OpenCode `serve`, `attach`, Desktop, or any session started outside the managed launcher uses foreground fallback rather than receiving an unsafe partial activation.

---

## Fedora Silverblue (rpm-ostree) Notes

- **Package Layering and Live Application:** On Fedora Silverblue hosts, system dependencies are layered with `rpm-ostree install -y --apply-live <package>`. The `--apply-live` flag creates a transient overlayfs over `/usr` so newly installed binaries are immediately available in the active session without requiring a reboot.
- **Precedence:** When Homebrew on Linux (`brew`) is present on an `rpm-ostree` host, Homebrew takes precedence because it installs packages entirely into user space (`/home/linuxbrew/.linuxbrew`) and does not modify the immutable sysroot. On mutable Fedora, `dnf` takes precedence when both managers are on `PATH`. On OSTree-booted Fedora Silverblue, `rpm-ostree` takes precedence over `dnf`.
- **Degraded Path (Pending Deployments):** If an OS upgrade or prior package operation has already staged a pending deployment, `rpm-ostree` will refuse `--apply-live`. In this state, stage the installation without live-apply and reboot to apply the layered deployment:

  ```bash
  rpm-ostree install <package>
  systemctl reboot
  ```

  Alternatively, reboot the machine first to finalize the pending deployment before retrying the installation with `--apply-live`.
- **Validation Evidence:** Manually tested and verified on Fedora Linux 44.20260827.0 (Silverblue) with `rpm-ostree` 2026.2 (Git: 2a87ed0ffc35fd62bf2c0040cf372f33b139afa4).

---

## Windows Notes

- **Install the published binary** with `irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex`. No Go is needed. The script checks the zip's SHA-256 against `checksums.txt` and installs `axiom.exe` in `%LOCALAPPDATA%\Programs\Axiom\bin`, which it adds to your user PATH. It requires `minisign.exe` on `PATH` (`winget install jedisct1.minisign`) to verify the signature of `checksums.txt`, and stops before downloading anything without it.
- **`axiom upgrade` downloads the stable release zip**, verifies the minisign signature and the checksum, and swaps the running `axiom.exe` (the old one is moved aside to a `.old` name and removed on a later upgrade). An `axiom.exe` installed with `go install` is replaced in place by the published binary on its next stable upgrade.
   To go back to an earlier release, run `axiom upgrade --to v3.10.0`; if `axiom` does not start, reinstall it with `.\install.ps1 -Version v3.10.0` (or `$env:AXIOM_VERSION="v3.10.0"` before `irm ... | iex`). Both verify the signature and the checksum like an upgrade: see [Volver a la versión anterior](versionado.md#volver-a-la-versión-anterior).
   On the beta/development channel, `$env:AXIOM_CHANNEL="beta"; axiom upgrade` advances the binary from `main` and refreshes managed tools. If a manual source install sees stale `main` commits, run `GOPROXY=direct go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main` (PowerShell: `$env:GOPROXY="direct"; go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main`).
   Re-running either installer defaults to stable, so preserve beta explicitly: `curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | bash -s -- --channel beta` on macOS/Linux, or `$env:AXIOM_CHANNEL="beta"; irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex` in PowerShell. Both installers (and `axiom upgrade`) read `AXIOM_CHANNEL`.
- **The beta channel builds `main` with Go 1.27.5+.** Without Go on `PATH`, a beta upgrade fails closed: it downloads and executes nothing, and prints the runnable command instead. The stable channel needs no Go.
- **The binary is not Authenticode-signed**, so Windows SmartScreen or an EDR may flag it until it is allowed; each release has one fingerprint per architecture. `axiom upgrade` never executes a remote update script, and Scoop is not published.
- **npm global installs** do not require `sudo` on Windows (user-writable by default).
- **curl** is pre-installed on Windows 10+ and does not require separate installation.
- **PowerShell** is the default shell when `$SHELL` is not set.
- **PowerShell source-installer output** is forced to UTF-8 and installs through Go's configured `GOBIN`/`GOPATH`.
- **Fresh install detection** falls back to known Engram™ install locations when the running process has a stale `PATH`.
- **Running the test suite on Windows** (contributors): see [Windows test policy](testing/windows-tests.md) for focused local runs, symlink skips, `TEMP` placement, and when CI runs the Windows tests.

---

## Windows Config Paths (ámbito global)

Estas son las rutas que usa `--scope global`. El ámbito predeterminado es `workspace`: en él Axiom escribe en la raíz del proyecto (por ejemplo `.claude/`, `.codex/`, `.gemini/`, `.cursor/`, `.kiro/`, `opencode.json` y `.opencode/`, `.mcp.json` y `.github/instructions/`), con las skills compartidas en `.agents/skills/`, y no toca estas carpetas de usuario. Trae, Antigravity, Pi y GitHub Copilot CLI solo tienen configuración global y se omiten en workspace con un aviso. El detalle por agente está en [Agentes](agents.md#modo-workspace-por-agente).

| Agent | Windows Config Path |
|-------|-------------------|
| Claude Code | `%USERPROFILE%\.claude\` |
| OpenCode | `%USERPROFILE%\.config\opencode\` |
| Gemini CLI | `%USERPROFILE%\.gemini\` |
| Cursor | `%USERPROFILE%\.cursor\` |
| VS Code Copilot | `%APPDATA%\Code\User\` (settings, prompts) + `%USERPROFILE%\.copilot\` (skills, aunque `COPILOT_HOME` esté definida) + `%COPILOT_HOME%` o `%USERPROFILE%\.copilot\` (`mcp-config.json`, compartido con Copilot CLI) |
| GitHub Copilot CLI (solo global) | `%COPILOT_HOME%` o `%USERPROFILE%\.copilot\` (instrucciones, `settings.json`, `mcp-config.json` y skills) |
| Codex | `%USERPROFILE%\.codex\` |
| Kiro (IDE y CLI) | `%USERPROFILE%\.kiro\` (steering, agentes, skills, hooks y `settings\mcp.json`; véase [Kiro](kiro.md)) |
| Antigravity (solo global) | `%USERPROFILE%\.gemini\antigravity\` |
| Trae (solo global) | `%USERPROFILE%\.trae\` (skills) + `%APPDATA%\Trae\User\user_rules.md` (rules) + `%APPDATA%\Trae\User\mcp.json` (MCP) |
| Pi | `%USERPROFILE%\.pi\` (Pi config, project agents/chains, Axiom support assets) |
