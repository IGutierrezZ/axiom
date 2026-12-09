package cli

import (
	"context"
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
)

// `--dry-run` de los verbos de tracker que escriben a petición de la persona (H-06): `summary push`,
// `tasks create` y `time record --hours`. El verbo hace las mismas lecturas y comprobaciones, el
// plugin anota cada escritura en vez de enviarla (integrations.DryRun) y la salida las muestra. No se
// escribe nada local: ni vínculos, ni horas, ni intenciones, ni el diario de `continuous`.

const (
	// trackerStatusDryRun es el estado de un verbo que habría escrito en el tracker y no lo ha hecho.
	trackerStatusDryRun = "dry_run"
	// tasksResultDryRun es el resultado de un rol cuya Task se habría creado o reparado.
	tasksResultDryRun = "dry_run"

	dryRunFlagUsage = "muestra lo que se escribiría en el tracker sin escribirlo"
)

// runContext es el contexto acotado de las llamadas al plugin; en dry-run lleva el registro de
// escrituras previstas.
func (c *trackerContext) runContext() (context.Context, context.CancelFunc) {
	run, cancel := trackerRunContext()
	if c.DryRun != nil {
		run = integrations.WithDryRun(run, c.DryRun)
	}
	return run, cancel
}

// plannedWrites devuelve las escrituras previstas (nil fuera de dry-run).
func (c *trackerContext) plannedWrites() []integrations.PlannedWrite {
	if c == nil || c.DryRun == nil {
		return nil
	}
	return c.DryRun.Writes()
}

// printPlannedWrites escribe en texto las escrituras previstas de un dry-run.
func printPlannedWrites(w io.Writer, writes []integrations.PlannedWrite) {
	fmt.Fprintf(w, "  dry-run: no se ha escrito nada en el tracker; %d escritura(s) prevista(s).\n", len(writes))
	for _, pw := range writes {
		fmt.Fprintf(w, "  - %s %s: %s\n", pw.Method, pw.Operation, pw.Body)
	}
}
