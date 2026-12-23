package update

import (
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// updateHint returns a platform-specific instruction string for updating the given tool.
func updateHint(tool ToolInfo, profile system.PlatformProfile) string {
	if IsSelfTool(tool) {
		return selfToolHint(tool, profile)
	}
	switch tool.Name {
	case "engram":
		return engramHint(profile)
	case "codegraph":
		return "axiom upgrade (instala la versión de CodeGraph fijada por Axiom)"
	case "opencode-subagent-statusline", "opencode-sdd-engram-manage":
		return "axiom upgrade updates ~/.config/opencode npm deps, clears this plugin's @latest cache, then requires OpenCode restart/reload"
	default:
		return ""
	}
}

func updateHintForOwnership(tool ToolInfo, profile system.PlatformProfile, ownership HomebrewOwnership) string {
	if profile.PackageManager == "brew" && ownership != HomebrewNone {
		return fmt.Sprintf("brew upgrade --%s %s", ownership, tool.Name)
	}
	return updateHint(tool, profile)
}

func openCodeRegisteredNotMaterializedHint(tool ToolInfo) string {
	pkg := strings.TrimSpace(tool.NpmPackage)
	if pkg == "" {
		pkg = tool.Name
	}
	return fmt.Sprintf("registered in ~/.config/opencode/tui.json; pending npm dependency materialization for %s. Run axiom upgrade to install/update ~/.config/opencode dependencies, then restart or reload OpenCode; if it stays pending, check OpenCode logs for package or peer dependency errors.", pkg)
}

// selfToolHint is the update instruction of the self-tool. Every value is derived
// from tool; no upstream coordinate is hardcoded (D-04).
func selfToolHint(tool ToolInfo, profile system.PlatformProfile) string {
	switch profile.OS {
	case "linux":
		if releaseorigin.WebURL() != "" {
			// install.sh descarga de GitHub: con origen GitLab solo sirve el actualizador.
			return tool.Name + " upgrade (downloads pre-built binary)"
		}
		return "curl -fsSL https://raw.githubusercontent.com/" + tool.Owner + "/" + tool.Repo + "/main/scripts/install.sh | bash"
	case "darwin", "windows":
		// Windows downloads its published zip too (F1-10).
		return tool.Name + " upgrade (downloads pre-built binary)"
	default:
		return ""
	}
}

func engramHint(profile system.PlatformProfile) string {
	if profile.PackageManager == "brew" && homebrewPackageInstalled("engram") {
		return "brew upgrade engram"
	}
	return "axiom upgrade (downloads pre-built binary)"
}
