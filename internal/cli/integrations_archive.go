package cli

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
)

// `axiom integrations archive close` (H-57): al cerrar el archivo de un cambio, lleva el work item de
// origen a work_item_state_archive y cada Task de rol a task_state_archive. El evento archive ya no
// escribe en el tracker: este verbo solo se ejecuta tras la aprobación explícita de la persona, y su
// --dry-run es la vista previa sobre la que se pregunta.

const integrationsArchiveSchema = "axiom.integrations-archive/v1"

const integrationsArchiveHelp = `Uso: axiom integrations archive close --change <cambio> [--cwd <ruta>] [--dry-run] [--json]

Cierra en el tracker un cambio ya archivado: lleva el work item de origen al estado
work_item_state_archive (sin esa clave, el work item no cambia) y cada Task de rol vinculada en
integrations.yaml al estado task_state_archive (por defecto Closed). Lo que ya está en el destino no se
reescribe y un elemento cerrado en otro estado no se reabre (aviso *_state_kept). Ejecútalo solo si la
persona ha aprobado esos cambios: revisa antes la vista previa con --dry-run.

Solo actúa sobre la carpeta archivada del cambio. Sin plugin activo con el puerto de Tasks responde
not_applicable con código 0 y sin red. El carril ODD no está admitido. No escribe ningún fichero local.

Banderas:
  --change <cambio>  Cambio SDD archivado (obligatorio)
  --cwd <ruta>       Directorio de partida (por defecto, el directorio de trabajo)
  --dry-run          Vista previa: lista qué cambiaría (planned) y las escrituras previstas sin enviarlas; status dry_run, o no_writes
                     si no hay nada que cambiar
  --json             Imprime el resultado como ` + integrationsArchiveSchema + `

Sale con 0 si quedó hecho, en dry-run o no aplica; con 1 si se rechazó; con 2 por un error de uso.
`

const integrationsArchiveFamilyHelp = `Uso: axiom integrations archive close --change <cambio> [banderas]

  close   Lleva el work item de origen y las Tasks de rol de un cambio archivado a sus estados de archivo

Ejecuta ` + "`axiom integrations archive close --help`" + ` para ver las banderas.
Acepta --cwd, --dry-run y --json (` + integrationsArchiveSchema + `).
`

// Resultados de cada elemento de `archive close`.
const (
	archiveItemChanged   = "changed"
	archiveItemUnchanged = "unchanged"
	archiveItemKept      = "kept"
	archiveItemPlanned   = "planned"
	archiveItemSkipped   = "skipped"

	archiveKindWorkItem = "work_item"
	archiveKindTask     = "task"

	defaultTaskStateArchive = "Closed"
)

// archiveCloseItem es un elemento de la salida: el work item o una Task, su estado antes de la
// petición, el destino y el resultado.
type archiveCloseItem struct {
	Kind   string `json:"kind"`
	Role   string `json:"role,omitempty"`
	ID     string `json:"id"`
	URL    string `json:"url,omitempty"`
	From   string `json:"from,omitempty"`
	To     string `json:"to,omitempty"`
	Result string `json:"result"`
}

// archiveCloseJSON es la salida `axiom.integrations-archive/v1`.
type archiveCloseJSON struct {
	Schema   string             `json:"schema"`
	Change   string             `json:"change"`
	Plugin   string             `json:"plugin"`
	Status   string             `json:"status"`
	Items    []archiveCloseItem `json:"items"`
	Wrote    bool               `json:"wrote"`
	Refusal  *trackerRefusal    `json:"refusal"`
	Warnings []trackerWarning   `json:"warnings"`
	// DryRun y PlannedWrites solo aparecen con `--dry-run`.
	DryRun        bool                        `json:"dryRun,omitempty"`
	PlannedWrites []integrations.PlannedWrite `json:"plannedWrites,omitempty"`
}

// runIntegrationsArchive ejecuta `axiom integrations archive`.
func runIntegrationsArchive(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, integrationsArchiveFamilyHelp)
		return integrationsExitUsage
	}
	switch subcommand, rest := args[0], args[1:]; subcommand {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, integrationsArchiveFamilyHelp)
		return integrationsExitOK
	case "close":
		return runIntegrationsArchiveClose(rest, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Error: subcomando '%s' no reconocido para integrations archive; el único disponible es close.\n", subcommand)
		fmt.Fprint(stdout, integrationsArchiveFamilyHelp)
		return integrationsExitUsage
	}
}

func runIntegrationsArchiveClose(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("integrations archive close", flag.ContinueOnError)
	cwd := flags.String("cwd", ".", "directorio de partida")
	change := flags.String("change", "", "cambio")
	dryRun := flags.Bool("dry-run", false, dryRunFlagUsage)
	asJSON := flags.Bool("json", false, "imprime el resultado como JSON")
	if code, done := parseIntegrationsFlags(flags, args, integrationsArchiveHelp, stdout, stderr); done {
		return code
	}
	const verb = "archive close"
	if flags.NArg() > 0 {
		return trackerUsage(stderr, verb, "sobran argumentos: %s", strings.Join(flags.Args(), " "))
	}
	if msg := trackerChangeUsageError(*change); msg != "" {
		return trackerUsage(stderr, verb, "%s", msg)
	}
	loc, ok := locateIntegrationsWorkspace(*cwd, stderr)
	if !ok {
		return integrationsExitFail
	}

	out := &archiveCloseJSON{Schema: integrationsArchiveSchema, Change: *change, Items: []archiveCloseItem{}, Warnings: []trackerWarning{}}
	resolution := trackerTarget(loc, *cwd, *change, trackerOptions{Verb: verb, AllowArchived: true}, stderr)
	switch {
	case resolution.NotApplicable:
		out.Status = trackerStatusNotApplicable
		return printArchiveCloseOutput(out, *asJSON, stdout, stderr)
	case resolution.Refusal != nil:
		out.Refusal = resolution.Refusal
		if resolution.Ctx != nil {
			out.Plugin = resolution.Ctx.PluginID
		}
		return printArchiveCloseOutput(out, *asJSON, stdout, stderr)
	}
	ctx := resolution.Ctx
	out.Plugin = ctx.PluginID
	if !ctx.Archived {
		out.Refusal = newTrackerRefusal("change_not_archived",
			fmt.Sprintf("el cambio %s no está archivado: `archive close` solo cierra en el tracker un cambio cuya carpeta ya está en openspec/changes/archive/.", ctx.Change),
			fmt.Sprintf("axiom sdd status --change %s", ctx.Change))
		return printArchiveCloseOutput(out, *asJSON, stdout, stderr)
	}
	if *dryRun {
		ctx.DryRun = &integrations.DryRun{}
	}
	closeArchive(ctx, out)
	if ctx.DryRun != nil {
		out.DryRun, out.PlannedWrites = true, ctx.plannedWrites()
	}
	return printArchiveCloseOutput(out, *asJSON, stdout, stderr)
}

// closeArchive recorre el work item y las Tasks de rol, por orden de rol, y lleva cada uno a su estado
// de archivo. Se detiene en el primer error, que queda como rechazo tipado.
func closeArchive(ctx *trackerContext, out *archiveCloseJSON) {
	tasks, err := integrations.TaskLinks(ctx.Folder)
	if err != nil {
		out.Refusal = newTrackerRefusal("integrations_links_invalid",
			fmt.Sprintf("no se puede leer integrations.yaml del cambio %s: %v.", ctx.Change, err),
			fmt.Sprintf("axiom integrations tasks bind --change %s --role <rol>=<id>", ctx.Change))
		return
	}
	own := tasks[:0]
	for _, l := range tasks {
		if l.Plugin == ctx.PluginID && l.ID != "" {
			own = append(own, l)
		}
	}
	sort.SliceStable(own, func(i, j int) bool { return own[i].Role < own[j].Role })

	workItemState := configString(ctx.Config.Values, "work_item_state_archive", "")
	taskState := configString(ctx.Config.Values, "task_state_archive", defaultTaskStateArchive)
	run, cancel := ctx.runContext()
	defer cancel()
	retry := fmt.Sprintf("axiom integrations archive close --change %s", ctx.Change)

	transition := func(item archiveCloseItem) bool {
		if item.To == "" {
			item.Result = archiveItemSkipped
			out.Items = append(out.Items, item)
			return true
		}
		result, err := callTasks(ctx, func(t integrations.TaskTracker, req integrations.PortRequest) (integrations.ItemTransitionResult, error) {
			return t.TransitionItem(run, integrations.ItemTransitionRequest{PortRequest: req, ItemID: item.ID, State: item.To})
		})
		if err != nil {
			out.Refusal = classifyTrackerError(ctx, err, retry)
			return false
		}
		item.From, item.To = result.From, result.To
		switch {
		case result.Planned:
			item.Result = archiveItemPlanned
		case result.Changed:
			item.Result = archiveItemChanged
			out.Wrote = true
		case len(result.Warnings) > 0:
			item.Result = archiveItemKept
		default:
			item.Result = archiveItemUnchanged
		}
		out.Warnings = append(out.Warnings, fromPortWarnings(item.Role, result.Warnings)...)
		out.Items = append(out.Items, item)
		return true
	}

	if !transition(archiveCloseItem{Kind: archiveKindWorkItem, ID: ctx.WorkItem.ID, URL: ctx.WorkItem.URL, To: workItemState}) {
		return
	}
	for _, l := range own {
		if !transition(archiveCloseItem{Kind: archiveKindTask, Role: l.Role, ID: l.ID, URL: l.URL, To: taskState}) {
			return
		}
	}
}

// configString lee una clave de texto de la configuración del plugin; la carga de axiom.yaml ya aplicó
// los valores por defecto del manifiesto y esta lectura repite el suyo por seguridad.
func configString(values map[string]any, key, fallback string) string {
	if s, ok := values[key].(string); ok && strings.TrimSpace(s) != "" {
		return s
	}
	return fallback
}

// printArchiveCloseOutput imprime la salida y devuelve el código: 0 con done, dry_run, no_writes o not_applicable;
// 1 con refused o partial.
func printArchiveCloseOutput(out *archiveCloseJSON, asJSON bool, stdout, stderr io.Writer) int {
	if out.Status == "" {
		switch {
		case out.Refusal != nil && out.Wrote:
			out.Status = trackerStatusPartial
		case out.Refusal != nil:
			out.Status = trackerStatusRefused
		case out.DryRun && len(out.PlannedWrites) == 0:
			out.Status = trackerStatusNoWrites // H-184: no hay nada que cambiar en el tracker.
		case out.DryRun:
			out.Status = trackerStatusDryRun
		default:
			out.Status = trackerStatusDone
		}
	}
	if asJSON {
		writeIntegrationsJSON(stdout, out)
	} else {
		if out.Status == trackerStatusNotApplicable {
			fmt.Fprintf(stdout, "No hay plugin activo con el puerto de Tasks: `archive close` no aplica al cambio %s.\n", out.Change)
		} else {
			fmt.Fprintf(stdout, "archive close del cambio %s (plugin %s): %s\n", out.Change, out.Plugin, out.Status)
		}
		for _, item := range out.Items {
			label := "Work item " + item.ID
			if item.Kind == archiveKindTask {
				label = fmt.Sprintf("Task %s (rol %s)", item.ID, item.Role)
			}
			switch {
			case item.Result == archiveItemSkipped:
				fmt.Fprintf(stdout, "  %s: sin estado de archivo configurado; no cambia (%s)\n", label, item.Result)
			default:
				fmt.Fprintf(stdout, "  %s: %s → %s (%s)\n", label, item.From, item.To, item.Result)
			}
		}
		if out.DryRun {
			printPlannedWrites(stdout, out.PlannedWrites)
		}
		printTrackerWarnings(stdout, out.Warnings)
	}
	if out.Refusal != nil {
		fmt.Fprintf(stderr, "Error: %s\n", out.Refusal)
	}
	if trackerStatusOK(out.Status) {
		return integrationsExitOK
	}
	return integrationsExitFail
}
