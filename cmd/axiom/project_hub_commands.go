package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// projectCommand describe un subcomando de `axiom project` sin opciones propias.
type projectCommand struct {
	name    string
	operand string // argumento que admite; vacío si no admite ninguno
	summary string
}

var (
	projectListSpec   = projectCommand{name: "list", summary: "Lista los proyectos registrados en el Hub y marca el activo."}
	projectSwitchSpec = projectCommand{name: "switch", operand: "<id|ruta>", summary: "Cambia el proyecto activo del Hub."}
	projectRemoveSpec = projectCommand{name: "remove", operand: "<id|ruta>", summary: "Quita un proyecto del Hub, sin borrar sus archivos."}
	projectPruneSpec  = projectCommand{name: "prune", summary: "Quita del Hub los registros sin carpeta y los de worktrees, sin borrar archivos."}
)

// parse valida los argumentos antes de tocar el hub (H-258). Devuelve el argumento, vacío si
// falta, y si hay que seguir; si no, code es el código de salida: 0 tras `--help` y 2 ante una
// opción desconocida o un argumento sobrante. Tras `--`, todo lo que queda es posicional.
func (c projectCommand) parse(args []string, stdout, stderr io.Writer) (operand string, code int, proceed bool) {
	var operands []string
	for i, arg := range args {
		if arg == "--" {
			operands = append(operands, args[i+1:]...)
			break
		}
		if arg == "-h" || arg == "-help" || arg == "--help" {
			fmt.Fprintf(stdout, "Uso: %s\n%s\n", strings.TrimSpace("axiom project "+c.name+" "+c.operand), c.summary)
			return "", 0, false
		}
		if len(arg) > 1 && arg[0] == '-' {
			fmt.Fprintf(stderr, "project %s: opción desconocida %q; este subcomando no tiene más opción que --help.\n", c.name, arg)
			return "", 2, false
		}
		operands = append(operands, arg)
	}

	switch {
	case c.operand == "" && len(operands) > 0:
		fmt.Fprintf(stderr, "project %s: no admite argumentos y sobra %q.\n", c.name, operands[0])
		return "", 2, false
	case len(operands) > 1:
		fmt.Fprintf(stderr, "project %s: admite un solo argumento, %s, y sobra %q.\n", c.name, c.operand, operands[1])
		return "", 2, false
	case len(operands) == 1:
		operand = operands[0]
	}
	return operand, 0, true
}

// projectListCommand es el cuerpo de `axiom project list` con sus salidas inyectadas.
func projectListCommand(args []string, stdout, stderr io.Writer) int {
	if _, code, proceed := projectListSpec.parse(args, stdout, stderr); !proceed {
		return code
	}

	hubMgr, err := hub.NewManager("")
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo cargar el gestor de Hub: %v\n", err)
		return 1
	}

	cfg, err := hubMgr.Load()
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] Error cargando catálogo de proyectos: %v\n", err)
		return 1
	}

	if len(cfg.Workspaces) == 0 {
		fmt.Fprintln(stdout, "\nNo hay proyectos registrados en el Hub global de Axiom (~/.axiom/workspaces.json).")
		fmt.Fprintln(stdout, "Usa 'axiom init' o 'axiom project add <ruta>' para incorporar proyectos.")
		return 0
	}

	fmt.Fprintf(stdout, "\nCatálogo Global de Proyectos de Axiom (%d registrados):\n", len(cfg.Workspaces))
	fmt.Fprintf(stdout, "%-18s %-20s %-8s %-20s %-14s %s\n", "ID", "NOMBRE", "ACTIVO", "TOPOLOGÍA", "ESTADO", "RUTA")
	fmt.Fprintln(stdout, strings.Repeat("-", 100))
	for _, w := range cfg.Workspaces {
		activeMark := ""
		if w.ID == cfg.ActiveWorkspace || w.Path == cfg.ActiveWorkspace {
			activeMark = "★ SÍ"
		}
		fmt.Fprintf(stdout, "%-18s %-20s %-8s %-20s %-14s %s\n", w.ID, w.Name, activeMark, w.Topology, projectConfigStatus(w.Path), w.Path)
	}
	fmt.Fprintln(stdout)
	return 0
}

// projectSwitchCommand es el cuerpo de `axiom project switch` con sus salidas inyectadas.
func projectSwitchCommand(args []string, stdout, stderr io.Writer) int {
	target, code, proceed := projectSwitchSpec.parse(args, stdout, stderr)
	if !proceed {
		return code
	}
	if target == "" {
		fmt.Fprintln(stdout, "Error: debes especificar el ID, nombre o ruta del proyecto. Ej: 'axiom project switch ludeka'")
		return 1
	}

	hubMgr, err := hub.NewManager("")
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo cargar el gestor de Hub: %v\n", err)
		return 1
	}

	rec, err := hubMgr.SetActive(target)
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo conmutar el proyecto: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "[OK] Proyecto activo conmutado exitosamente:\n")
	fmt.Fprintf(stdout, "  - ID:     %s\n", rec.ID)
	fmt.Fprintf(stdout, "  - Nombre: %s\n", rec.Name)
	fmt.Fprintf(stdout, "  - Ruta:   %s\n", rec.Path)
	return 0
}

// projectRemoveCommand es el cuerpo de `axiom project remove` con sus salidas inyectadas.
func projectRemoveCommand(args []string, stdout, stderr io.Writer) int {
	target, code, proceed := projectRemoveSpec.parse(args, stdout, stderr)
	if !proceed {
		return code
	}
	if target == "" {
		fmt.Fprintln(stdout, "Error: debes especificar el ID o ruta del proyecto a desvincular. Ej: 'axiom project remove ludeka'")
		return 1
	}

	hubMgr, err := hub.NewManager("")
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo cargar el gestor de Hub: %v\n", err)
		return 1
	}

	if err := hubMgr.Unregister(target); err != nil {
		fmt.Fprintf(stdout, "[ERROR] Error al desvincular proyecto: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "[OK] Proyecto '%s' desvinculado del Hub global (los archivos en disco no fueron alterados).\n", target)
	return 0
}

// projectPruneCommand es el cuerpo de `axiom project prune` con sus salidas inyectadas.
func projectPruneCommand(args []string, stdout, stderr io.Writer) int {
	if _, code, proceed := projectPruneSpec.parse(args, stdout, stderr); !proceed {
		return code
	}

	hubMgr, err := hub.NewManager("")
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo cargar el gestor de Hub: %v\n", err)
		return 1
	}

	pruned, err := hubMgr.Prune()
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] Error purgando proyectos del Hub: %v\n", err)
		return 1
	}

	if len(pruned) == 0 {
		fmt.Fprintln(stdout, "[OK] El catálogo global del Hub está limpio; no hay rutas huérfanas ni worktrees registrados.")
		return 0
	}

	fmt.Fprintf(stdout, "[OK] Se purgaron %d proyecto(s) inválidos o correspondientes a worktrees del Hub global:\n", len(pruned))
	for _, id := range pruned {
		fmt.Fprintf(stdout, "  - %s\n", id)
	}
	return 0
}
