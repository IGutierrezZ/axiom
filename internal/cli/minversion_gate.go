package cli

import (
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// minVersionExempt son las órdenes de primer nivel que nunca comprueba la versión
// mínima del proyecto: dan información, diagnostican o actualizan el propio Axiom.
// `ui` queda fuera porque el panel aplica su propia puerta a las escrituras.
var minVersionExempt = []string{"version", "--version", "-v", "help", "--help", "-h", "upgrade", "update", "doctor", "ui"}

// minVersionReadOnly son las subórdenes que solo leen, por orden de primer nivel.
// Lo que no está aquí se trata como escritura: la puerta falla cerrado.
var minVersionReadOnly = map[string][]string{
	"sdd":       {"status", "archive-check", "trace"},
	"workspace": {"validate", "context"},
	"branch":    {"status", "scope", "guard"},
	"project":   {"list"},
	"role":      {"list", "status"},
	"handoff":   {"show", "validate"},
}

// minVersionReadOnlyNested son las subórdenes de tercer nivel que solo leen
// (`axiom sdd gate show`, `axiom sdd kickoff show`).
var minVersionReadOnlyNested = map[string][]string{
	"sdd gate":    {"show"},
	"sdd kickoff": {"show"},
}

// changeStartWriteFlags son las opciones con las que `axiom change start` escribe;
// sin ninguna solo informa de si hay un plugin de work items activo.
var changeStartWriteFlags = []string{"--from", "--adopt", "--discard"}

// CheckMinVersion es la puerta de la versión mínima (`axiom.min_version`) que main
// aplica antes de despachar cualquier orden. args son los argumentos sin el nombre
// del programa y version la del binario. El proyecto es el de `--cwd` o `--path` si
// la orden los recibe y, si no, el directorio actual. Devuelve nil si la orden está
// exenta, si no hay proyecto o su configuración no carga (la propia orden informa
// del error), si el binario es `dev` o si cumple la mínima.
func CheckMinVersion(args []string, version string, getwd func() (string, error)) error {
	if minVersionExemptCommand(args) {
		return nil
	}
	dir := minVersionTargetDir(args)
	if dir == "" {
		wd, err := getwd()
		if err != nil {
			return nil
		}
		dir = wd
	}
	loc, err := workspace.Locate(dir)
	if err != nil || loc.Config == nil {
		return nil
	}
	if unmet := loc.Config.CheckMinVersion(version); unmet != nil {
		return unmet
	}
	return nil
}

// minVersionExemptCommand dice si la orden no escribe en el proyecto.
func minVersionExemptCommand(args []string) bool {
	if len(args) == 0 || slices.Contains(minVersionExempt, args[0]) {
		return true
	}
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		return true
	}
	cmd, sub := args[0], ""
	if len(args) > 1 {
		sub = args[1]
	}
	if cmd == "sdd-status" {
		return true
	}
	if cmd == "change" && sub == "start" {
		return !slices.ContainsFunc(args[2:], func(a string) bool {
			for _, flag := range changeStartWriteFlags {
				if a == flag || strings.HasPrefix(a, flag+"=") || a == flag[1:] || strings.HasPrefix(a, flag[1:]+"=") {
					return true
				}
			}
			return false
		})
	}
	if slices.Contains(minVersionReadOnly[cmd], sub) {
		return true
	}
	if len(args) > 2 && slices.Contains(minVersionReadOnlyNested[cmd+" "+sub], args[2]) {
		return true
	}
	return false
}

// minVersionTargetDir devuelve el valor de `--cwd` o `--path` (también con un solo
// guion y con la forma `--cwd=<ruta>`), o "" si la orden no los recibe.
func minVersionTargetDir(args []string) string {
	for i, arg := range args {
		for _, name := range []string{"cwd", "path"} {
			for _, flag := range []string{"--" + name, "-" + name} {
				if arg == flag && i+1 < len(args) {
					return args[i+1]
				}
				if value, ok := strings.CutPrefix(arg, flag+"="); ok {
					return value
				}
			}
		}
	}
	return ""
}
