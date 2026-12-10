package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// runArchiveAdoptStatus informa el avance de la adopción por documento del legado (RF-ADP-08).
// Es de solo lectura e informativo: lo pendiente es progreso y la orden termina con 0. Resuelve
// el workspaceRoot como `scan` y `check`, de modo que en multirepo opera sobre el repositorio
// de especificaciones (RF-ADP-06).
func runArchiveAdoptStatus(args []string, stdout io.Writer) error {
	parsed, err := parseAdoptArgs("status", args)
	if err != nil {
		return err
	}
	loc, err := locateAdopt("status", parsed)
	if err != nil {
		return err
	}
	opts := adoption.StatusOptions{ContextPaths: technicalContextPaths(loc.Declarations.TechnicalContext)}
	if loc.Declarations.SDD != nil {
		opts.LegacySources = loc.Declarations.SDD.LegacySources
	}
	report, err := adoption.AdoptionStatus(loc.WorkspaceRoot, loc.PlanningHome, opts)
	if err != nil {
		return fmt.Errorf("archive adopt status: %w; vuelve a ejecutar `%s`", err, adoptCommandLine("status"))
	}
	if parsed.asJSON {
		return encodeJSON(stdout, report)
	}
	_, err = io.WriteString(stdout, adoptStatusText(loc.WorkspaceRoot, report))
	return err
}

// adoptStatusText redacta el avance: por documento, su recuento y cada unidad con su estado.
func adoptStatusText(root string, report adoption.Status) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Avance de la adopción de %s\n", root)
	if len(report.Documents) == 0 {
		b.WriteString("\nNo hay documentos del legado: ni `sdd.legacy_sources` los declara, ni los cambios archivados citan ninguno.\n")
	} else {
		var adopted, discarded, pending int
		fmt.Fprintf(&b, "\nDocumentos del legado (%d):\n", len(report.Documents))
		for _, doc := range report.Documents {
			adopted, discarded, pending = adopted+doc.Adopted, discarded+doc.Discarded, pending+doc.Pending
			absent := ""
			if !doc.Exists {
				absent = " (ya no existe)"
			}
			fmt.Fprintf(&b, "  - %s%s: %d unidad(es): %d adoptada(s), %d descartada(s), %d pendiente(s)\n",
				doc.Path, absent, len(doc.Units), doc.Adopted, doc.Discarded, doc.Pending)
			for _, unit := range doc.Units {
				ref := "(fichero entero)"
				if unit.Anchor != "" {
					ref = "#" + unit.Anchor
				}
				fmt.Fprintf(&b, "      %s  %s  → %s\n", ref, unit.Title, adoptUnitState(unit))
			}
		}
		fmt.Fprintf(&b, "\nTotal: %d adoptada(s), %d descartada(s), %d pendiente(s)\n", adopted, discarded, pending)
		if pending > 0 {
			fmt.Fprintf(&b, "Lo pendiente es progreso, no un fallo. Para adoptarlo: `axiom archive adopt scan --path %s --source <documento>#<ancla> --change <cambio>`\n", pathquote.Quote(root))
		}
	}
	if len(report.Warnings) > 0 {
		b.WriteString("\nAvisos:\n")
		for _, w := range report.Warnings {
			fmt.Fprintf(&b, "  - %s\n", w)
		}
	}
	return b.String()
}

// adoptUnitState describe el estado de una unidad: quién la adopta (cambio, capacidad y
// requisito o entrada), quién la descarta (cambio y motivo) o que está pendiente.
func adoptUnitState(unit adoption.UnitStatus) string {
	switch unit.State {
	case adoption.StateAdopted:
		parts := make([]string, len(unit.Adoptions))
		for i, a := range unit.Adoptions {
			who := "la spec viva"
			if a.Change != "" {
				who = "cambio " + a.Change
			}
			if a.Document != "" {
				parts[i] = fmt.Sprintf("%s, capacidad %s, entrada «%s» de %s", who, a.Capability, a.Requirement, a.Document)
				continue
			}
			parts[i] = fmt.Sprintf("%s, capacidad %s, requisito «%s»", who, a.Capability, a.Requirement)
		}
		return "adoptada: " + strings.Join(parts, "; ")
	case adoption.StateDiscarded:
		reason := ""
		if unit.Discard.Reason != "" {
			reason = " (" + unit.Discard.Reason + ")"
		}
		return fmt.Sprintf("descartada: cambio %s%s", unit.Discard.Change, reason)
	}
	return "pendiente"
}
