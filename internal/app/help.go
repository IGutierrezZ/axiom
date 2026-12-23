package app

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
)

func printHelp(w io.Writer, version string) {
	fmt.Fprintf(w, `axiom — Axiom: Autonomous Agent Engineering System (%s)

USAGE
  axiom                     Launch interactive TUI
  axiom <command> [flags]

COMMANDS
  install      Configure AI coding agents on this machine
  setup        Provision AI coding agents isolated to this workspace (--scope workspace)
  uninstall    Remove Axiom managed files (--scope workspace|global; --all, --purge-state)
  sync         Sync agent configs and skills to current version (--scope global|workspace)
  odd          Organic Driven Development task lifecycle (create, status, promote)
  sdd          Spec-Driven Development orchestration (kickoff, gate, status, continue, archive-compose)
  skill-registry refresh
               Refresh .atl/skill-registry.md with cache-hit fast path
  sdd-status [<change> | --change <change>]
               Print native SDD phase status for orchestrators
  sdd-continue [<change> | --change <change>]
               Print native SDD dispatcher routing output
  sdd-attempt grant --cwd <repo> --change <change>
               Record explicitly authorized edit roots for one change instance
  update       Check for available updates
  upgrade      Aplica actualizaciones (--to vX.Y.Z instala esa versión de Axiom, también anterior)
  restore      Restore a config backup
  doctor       Run ecosystem health diagnostics
  version      Print version

FLAGS
  --help, -h    Show global help

Run 'axiom help' for this message.
Documentation: %s
`, version, projectURL())
}

// projectURL es la página del proyecto del que este binario toma sus versiones. La ayuda la
// muestra: es también la forma de comprobar con qué origen se compiló.
func projectURL() string {
	if web := releaseorigin.WebURL(); web != "" {
		return web
	}
	return "https://github.com/IGutierrezZ/axiom"
}
