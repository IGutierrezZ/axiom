package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// projectAddCommand es el cuerpo de `axiom project add` con sus salidas inyectadas, para
// probarlo sin terminar el proceso. Devuelve el código de salida: 0, 1 ante un error y 2 ante
// una opción desconocida o una segunda ruta. Las opciones pueden ir antes o después de la ruta
// posicional (H-175).
func projectAddCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("project add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	nameFlag := fs.String("name", "", "Nombre descriptivo del proyecto")
	topologyFlag := fs.String("topology", "monorepo-embedded", "Topología del proyecto")
	worktreeModeFlag := fs.String("worktree-mode", "", "Modo de trabajo personal del proyecto (worktree, in_place, ask); sin él se pregunta en una terminal interactiva")
	worktreeRootFlag := fs.String("worktree-root", "", "Raíz absoluta de los worktrees del proyecto; sin ella se pregunta en una terminal interactiva")
	paths, err := parseFlagsAroundPositionals(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if len(paths) == 0 {
		fmt.Fprintln(stdout, "Error: debes especificar la ruta del directorio. Ej: 'axiom project add C:\\repos\\ludeka'")
		return 1
	}
	if len(paths) > 1 {
		fmt.Fprintf(stderr, "project add: admite una sola ruta y sobra %q; las opciones pueden ir antes o después de la ruta.\n", paths[1])
		return 2
	}
	targetPath := paths[0]

	hubMgr, err := hub.NewManager("")
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] No se pudo cargar el gestor de Hub: %v\n", err)
		return 1
	}

	// La carpeta maestra del valor por defecto de la raíz es la ruta absoluta del proyecto.
	master, err := filepath.Abs(targetPath)
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] Ruta inválida: %v\n", err)
		return 1
	}
	prefs, err := registrationWorktreePrefs(*worktreeModeFlag, *worktreeRootFlag, master)
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] Preferencias de worktree no válidas: %v\n", err)
		return 1
	}

	rec, err := hubMgr.RegisterWithWorktreePrefs(targetPath, *nameFlag, *topologyFlag, prefs)
	if err != nil {
		fmt.Fprintf(stdout, "[ERROR] Error registrando proyecto: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "[OK] Proyecto registrado en el Hub global:\n")
	fmt.Fprintf(stdout, "  - ID:        %s\n", rec.ID)
	fmt.Fprintf(stdout, "  - Nombre:    %s\n", rec.Name)
	fmt.Fprintf(stdout, "  - Ruta:      %s\n", rec.Path)
	fmt.Fprintf(stdout, "  - Topología: %s\n", rec.Topology)
	printWorktreePrefs(stdout, *rec)
	return 0
}

// parseFlagsAroundPositionals analiza las opciones de fs estén antes, entre o después de los
// argumentos posicionales, que devuelve en orden. flag.Parse se detiene en el primer
// posicional y dejaría sin aplicar las opciones que lo siguen; aquí el análisis se reanuda tras
// cada posicional. Tras `--`, todo lo que queda es posicional.
func parseFlagsAroundPositionals(fs *flag.FlagSet, args []string) ([]string, error) {
	var positionals []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return positionals, nil
		}
		if consumed := len(args) - len(rest); consumed > 0 && args[consumed-1] == "--" {
			return append(positionals, rest...), nil
		}
		positionals = append(positionals, rest[0])
		args = rest[1:]
	}
}
