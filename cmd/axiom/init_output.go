package main

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// printInitSummary imprime el resumen de `axiom init`: el proyecto, la estructura creada según el
// perfil, el registro global con el proyecto que queda activo, las preferencias de worktree y los
// avisos del alta. hubMgr es nil cuando no hay registro global.
func printInitSummary(stdout io.Writer, res *hub.InitResult, effectiveProfile string, hubMgr *hub.Manager, previousActive *hub.WorkspaceRecord) {
	fmt.Fprintln(stdout, "================================================================================")
	if res.AlreadyExisted {
		fmt.Fprintln(stdout, "             Axiom — Proyecto Vinculado al Hub Global")
	} else {
		fmt.Fprintln(stdout, "             Axiom — Proyecto Inicializado Exitosamente")
	}
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintf(stdout, "  - Proyecto:            %s (ID: %s)\n", res.Record.Name, res.Record.ID)
	fmt.Fprintf(stdout, "  - Directorio:          %s\n", res.Record.Path)
	fmt.Fprintf(stdout, "  - Topología:           %s\n", res.Record.Topology)
	fmt.Fprintf(stdout, "  - Archivo Config:      %s\n", res.ConfigPath)
	// Con un axiom.yaml ilegible no se crea openspec/specs/.
	specsSkipped := res.SpecsSkipped
	if res.AlreadyExisted {
		fmt.Fprintln(stdout, "  - Estado:              Ya contenía axiom.yaml (registrado y marcado como activo)")
	} else if effectiveProfile == "knowledge" {
		if specsSkipped {
			fmt.Fprintln(stdout, "  - Estructura creada:   openspec/changes/, .mcp.json")
		} else {
			fmt.Fprintln(stdout, "  - Estructura creada:   openspec/specs/, openspec/changes/, .mcp.json")
		}
		fmt.Fprintln(stdout, "  - Perfil activo:       knowledge (multirepo, documentación viva, sin arneses de testeo)")
	} else if specsSkipped {
		fmt.Fprintln(stdout, "  - Estructura creada:   openspec/changes/, .axiom/inbox/skills/")
	} else {
		fmt.Fprintln(stdout, "  - Estructura creada:   openspec/specs/, openspec/changes/, .axiom/inbox/skills/")
	}
	if hubMgr != nil {
		fmt.Fprintf(stdout, "  - Registro global:     %s\n", hubMgr.GetConfigPath())
		printActiveProject(stdout, res.Record, previousActive)
	}
	printWorktreePrefs(stdout, res.Record)
	// Avisos de la inicialización: la omisión de openspec/specs/, la conservación del
	// axiom.yaml con --force y las violaciones de sus declaraciones.
	for _, note := range res.Notes {
		fmt.Fprintf(stdout, "  - [AVISO] %s\n", note)
	}
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintln(stdout, "¡Listo! Ejecuta 'axiom ui' para abrir el panel de control interactivo.")
}
