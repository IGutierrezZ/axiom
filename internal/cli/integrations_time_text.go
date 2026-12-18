package cli

import (
	"fmt"
	"io"
)

// Texto de `time propose` y `time record`. Vive aparte de integrations_time.go (trinquete de
// tamaños) y es el único sitio que da forma a la salida de texto; el JSON es timeJSON.

// printTimeText imprime el resultado de un verbo `time` en texto. Las líneas del tracker (Tracker y
// Estado de la Task) salen solo si el verbo ha leído la Task (H-222).
func printTimeText(out *timeJSON, stdout io.Writer) {
	if out.Status == trackerStatusNotApplicable {
		fmt.Fprintf(stdout, "No hay plugin activo con el puerto de Tasks: `time %s` no aplica al cambio %s.\n", out.Verb, out.Change)
		return
	}
	fmt.Fprintf(stdout, "time %s del cambio %s, rol %s (plugin %s): %s\n", out.Verb, out.Change, out.Role, out.Plugin, out.Status)
	if out.Task != nil {
		fmt.Fprintf(stdout, "  Task: %s\n", out.Task.ID)
	}
	if out.EstimateHours != nil {
		fmt.Fprintf(stdout, "  Estimación del vínculo: %s h\n", formatHours(*out.EstimateHours))
	}
	if out.Tracker != nil {
		original := "sin estimación"
		if out.Tracker.OriginalEstimate != nil {
			original = formatHours(*out.Tracker.OriginalEstimate) + " h"
		}
		fmt.Fprintf(stdout, "  Tracker (rev %d): OriginalEstimate %s, RemainingWork %s h, CompletedWork %s h\n",
			out.Tracker.Rev, original, formatHours(out.Tracker.RemainingWork), formatHours(out.Tracker.CompletedWork))
		if out.Tracker.State != "" {
			fmt.Fprintf(stdout, "  Estado de la Task: %s\n", out.Tracker.State)
		}
	}
	if out.Clock != nil && out.Timezone != nil {
		fmt.Fprintf(stdout, "  Reloj: desde %s hasta %s (zona %s, %s %s), jornada de %d h\n",
			out.Clock.Since, out.Clock.Now, out.Timezone.Name, out.Timezone.Abbreviation, out.Timezone.Offset, out.Clock.WorkdayHours)
	}
	if out.Proposal != nil {
		fmt.Fprintf(stdout, "  Propuesta: %s h (%d min)\n", formatHours(out.Proposal.Hours), out.Proposal.Minutes)
	}
	if out.Recorded != nil {
		fmt.Fprintf(stdout, "  Imputación %s: %s h (%d min) el %s por %s\n", out.Recorded.Source, formatHours(out.Recorded.Hours), out.Recorded.Minutes, out.Recorded.Date, out.Recorded.Actor)
	}
	if out.Reminder != nil {
		fmt.Fprintf(stdout, "  Recordatorio: %s\n", out.Reminder.Text)
	}
	if out.Transition != nil {
		fmt.Fprintf(stdout, "  Estado de cierre: %s (cambiado: %t)\n", out.Transition.State, out.Transition.Changed)
	}
	if out.Pending != "" {
		fmt.Fprintf(stdout, "  Intención pendiente: %s\n", out.Pending)
	}
	printTrackerWarnings(stdout, out.Warnings)
}
