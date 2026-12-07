package update

import (
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/components/toolpins"
)

// Tools is the static registry of managed tools that can be checked for updates.
//
// InstallMethod controls which non-Homebrew upgrade strategy the executor uses:
//   - InstallBrew: explicitly managed via Homebrew
//   - InstallGoInstall: installed via `go install <GoImportPath>@version`
//   - InstallBinary: downloaded binary from GitHub Releases (atomic replace)
//
// On platforms where Homebrew is available, the executor selects brew only
// when Homebrew confirms it owns the specific tool. Otherwise this field is
// the fallback strategy.
var Tools = []ToolInfo{
	{
		Name:          SelfToolName,
		Owner:         "IGutierrezZ",
		Repo:          "axiom",
		DetectCmd:     nil, // version comes from build-time ldflags (app.Version)
		VersionPrefix: "v",
		// axiom (the Axiom CLI itself): authenticated binary
		// release download on Linux/macOS, and `go install` on Windows, where no
		// official signed binary is published.
		InstallMethod: InstallBinary,
		// GoImportPath is what makes the Windows self-upgrade possible. It is
		// deliberately NOT a general opt-in to go-install: effectiveMethod routes
		// axiom on Linux/macOS to InstallBinary regardless of this field, so
		// those platforms keep the minisign-verified release download.
		GoImportPath: "github.com/IGutierrezZ/axiom/v4/cmd/axiom",
		// GoModulePath is the `module` directive go.mod actually declares
		// (go.mod:1). It is deliberately NOT derived from Owner/Repo: only the
		// declared module decides whether `go install` is resolvable (RF-UPD-02).
		GoModulePath: "github.com/IGutierrezZ/axiom/v4",
	},
	{
		Name:          "engram",
		Owner:         "Gentleman-Programming",
		Repo:          "engram",
		DetectCmd:     []string{"engram", "version"},
		VersionPrefix: "v",
		// Axiom fija la versión de Engram con la que se probó (toolpins): la comprobación
		// compara con ella, nunca con la última release upstream.
		PinnedVersion: toolpins.Engram.Version,
		// engram: Homebrew when the package is brew-owned, binary download elsewhere.
		InstallMethod: InstallBinary,
		// FallbackPaths covers the Windows stale-PATH scenario (and Linux ~/.local/bin
		// when not yet in PATH): AddToUserPath updates the registry/profile but the
		// current process does not see the change until a new shell session starts.
		FallbackPaths: func(homeDir, localAppData string) []string {
			var paths []string
			// Windows: %LOCALAPPDATA%\engram\bin\engram.exe
			if localAppData != "" {
				paths = append(paths, filepath.Join(localAppData, "engram", "bin", "engram.exe"))
			} else if homeDir != "" {
				// LOCALAPPDATA is not set (e.g. restricted environment or CI on Windows).
				// Derive the standard path from homeDir for parity with the installer.
				paths = append(paths, filepath.Join(homeDir, "AppData", "Local", "engram", "bin", "engram.exe"))
			}
			// Linux/macOS: ~/.local/bin/engram (when /usr/local/bin is not writable,
			// the binary installer places it here, which may not be in PATH yet).
			if homeDir != "" {
				paths = append(paths, filepath.Join(homeDir, ".local", "bin", "engram"))
			}
			return paths
		},
	},
	{
		Name:          "opencode-subagent-statusline",
		Owner:         "Joaquinvesapa",
		Repo:          "sub-agent-statusline",
		VersionPrefix: "v",
		InstallMethod: InstallOpenCodePlugin,
		NpmPackage:    "opencode-subagent-statusline",
	},
	{
		Name:          "opencode-sdd-engram-manage",
		Owner:         "j0k3r-dev-rgl",
		Repo:          "sdd-engram-plugin",
		VersionPrefix: "v",
		InstallMethod: InstallOpenCodePlugin,
		NpmPackage:    "opencode-sdd-engram-manage",
	},
	{
		Name:      "codegraph",
		Owner:     "colbymchenry",
		Repo:      "codegraph",
		DetectCmd: []string{"codegraph", "--version"},
		// Axiom fija la versión de CodeGraph con la que se probó (toolpins): la comprobación
		// compara con ella, sin consultar la red, y la actualización reutiliza el instalador
		// verificado de communitytool.
		VersionPrefix: "v",
		PinnedVersion: toolpins.CodeGraph.Version,
		InstallMethod: InstallCommunityTool,
	},
}
