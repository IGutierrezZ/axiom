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
	printAdoptionPlan(stdout, res)
	// Avisos de la inicialización: la omisión de openspec/specs/, la conservación del
	// axiom.yaml con --force y las violaciones de sus declaraciones.
	for _, note := range res.Notes {
		fmt.Fprintf(stdout, "  - [AVISO] %s\n", note)
	}
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintln(stdout, "¡Listo! Ejecuta 'axiom ui' para abrir el panel de control interactivo.")
}

// contextModeLabels traduce el modo de un candidato a technical_context como el modal del panel.
var contextModeLabels = map[string]string{"maintained": "mantenida", "reference": "de referencia"}

// printAdoptionPlan imprime el informe de adopción del alta (RF-HUB-11, H-151a), lo mismo que
// muestra el modal del panel: los orígenes, las áreas propuestas agrupadas por documento con el
// cambio de cada una, los candidatos a technical_context, los avisos y la instrucción para el
// agente. Sin informe no imprime nada y sin orígenes no da la instrucción. No ejecuta nada.
func printAdoptionPlan(stdout io.Writer, res *hub.InitResult) {
	report := res.Adoption
	if report == nil {
		return
	}
	fmt.Fprintf(stdout, "  - Adopción de requisitos: %s, %s\n", plural(report.SourceCount, "origen", "orígenes"), plural(report.UnitCount, "unidad", "unidades"))
	var documents []string
	byDocument := map[string][]hub.AdoptionArea{}
	for _, area := range res.AdoptionAreas {
		document := area.Document
		if document == "" {
			document = area.Source
		}
		if _, seen := byDocument[document]; !seen {
			documents = append(documents, document)
		}
		byDocument[document] = append(byDocument[document], area)
	}
	if len(documents) > 0 {
		fmt.Fprintf(stdout, "  - Áreas propuestas (%d), un cambio SDD por área:\n", len(res.AdoptionAreas))
	}
	for _, document := range documents {
		fmt.Fprintf(stdout, "      %s\n", document)
		for _, area := range byDocument[document] {
			title := ""
			if area.Title != "" {
				title = " «" + area.Title + "»"
			}
			fmt.Fprintf(stdout, "        · %s%s (%s) → cambio %s\n", area.Source, title, plural(area.Units, "unidad", "unidades"), area.Change)
		}
	}
	for _, candidate := range report.ContextCandidates {
		mode := contextModeLabels[candidate.Mode]
		if mode == "" {
			mode = candidate.Mode
		}
		fmt.Fprintf(stdout, "  - Candidato a technical_context (%s): %s", mode, candidate.Path)
		if candidate.Reason != "" {
			fmt.Fprintf(stdout, " — %s", candidate.Reason)
		}
		fmt.Fprintln(stdout)
	}
	for _, warning := range report.Warnings {
		fmt.Fprintf(stdout, "  - [AVISO] Adopción: %s\n", warning)
	}
	if report.SourceCount > 0 && res.AdoptionInstruction != "" {
		fmt.Fprintln(stdout, "  - Instrucción para el agente:")
		fmt.Fprintf(stdout, "      %s\n", res.AdoptionInstruction)
	}
}

// plural escribe n con la forma singular o plural del sustantivo.
func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", singular)
	}
	return fmt.Sprintf("%d %s", n, pluralForm)
}
