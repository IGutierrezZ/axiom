package integrations

import (
	"context"
	"errors"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations/manifest"
)

// Vista previa de un evento del ciclo de vida (`axiom integrations emit --dry-run`, H-82): cada plugin
// que escucha el evento recibe la entrega con un DryRun en el contexto, así que hace sus lecturas y
// anota sus escrituras en vez de enviarlas. A diferencia de Dispatch no toma el cerrojo, no lee ni
// escribe la cola, no fusiona vínculos en integrations.yaml y no cuenta intentos: no escribe nada.

// Resultados de un plugin en la vista previa.
const (
	// PreviewPlanned: el plugin anotó al menos una escritura prevista.
	PreviewPlanned = "planned"
	// PreviewNoWrites: la entrega habría terminado sin escribir nada en el tracker.
	PreviewNoWrites = "no_writes"
	// PreviewFailed: la entrega habría fallado; Error lleva el motivo saneado.
	PreviewFailed = "failed"
)

// PreviewOperation es el resultado de un plugin en la vista previa. Result es PreviewPlanned,
// PreviewNoWrites, PreviewFailed o ReasonPluginNotConfigured.
type PreviewOperation struct {
	Key    string `json:"key"`
	Plugin string `json:"plugin"`
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

// PreviewReport es el resultado de Preview. Nunca lleva secretos.
type PreviewReport struct {
	Operations  []PreviewOperation
	Writes      []PlannedWrite
	Warnings    []string
	NothingToDo bool  // ningún plugin activo escucha el evento
	Err         error // fallo que impide la vista previa (evento inválido, guarda, vínculos ilegibles)
}

// Failed dice si alguna entrega habría fallado o no tiene un plugin configurado.
func (r PreviewReport) Failed() bool {
	for _, op := range r.Operations {
		if op.Result == PreviewFailed || op.Result == ReasonPluginNotConfigured {
			return true
		}
	}
	return false
}

// Preview entrega ev en modo de ensayo a los plugins activos que lo escuchan y devuelve, por plugin,
// qué habría pasado, junto con las escrituras que habrían enviado. Aplica las mismas validaciones y la
// misma guarda que Dispatch, y no escribe ningún fichero.
func (d *Dispatcher) Preview(ctx context.Context, changeRoot string, ev Event) PreviewReport {
	folder := Folder{WorkspaceRoot: d.WorkspaceRoot, Root: changeRoot}
	var report PreviewReport
	if err := d.validate(ev); err != nil {
		report.Err = err
		return report
	}
	listening := d.listening(ev.Type)
	if len(listening) == 0 {
		report.NothingToDo = true
		return report
	}
	if ev.OccurredAt.IsZero() {
		ev.OccurredAt = d.now()
	}
	if d.Guard != nil {
		if err := d.Guard(folder); err != nil {
			report.Err = err
			return report
		}
	}
	links, err := readLinks(folder)
	if err != nil {
		report.Err = err
		return report
	}

	dry := &DryRun{}
	deliverCtx, cancel := context.WithTimeout(WithDryRun(ctx, dry), d.immediate())
	defer cancel()
	for _, p := range listening {
		op := PreviewOperation{Key: ev.IdempotencyKey, Plugin: p.ID}
		var plugin Plugin
		registered := false
		if d.Registry != nil {
			plugin, registered = d.Registry.Get(p.ID)
		}
		if !registered {
			op.Result = ReasonPluginNotConfigured
			report.Operations = append(report.Operations, op)
			continue
		}
		tracker := newSecretTracker()
		result := call(deliverCtx, plugin, d.newDelivery(ev, p, plugin, links.Links, tracker))
		switch {
		case result.err == nil:
			op.Result = PreviewNoWrites
			for _, w := range result.outcome.Warnings {
				if text := sanitizeText(w, tracker); text != "" {
					report.Warnings = append(report.Warnings, text)
				}
			}
		case errors.Is(result.err, ErrDryRun):
			op.Result = PreviewPlanned
		default:
			op.Result, op.Error = PreviewFailed, sanitizeError(result.err, tracker)
		}
		report.Operations = append(report.Operations, op)
	}
	report.Writes = dry.Writes()
	return report
}

// validate comprueba que el evento es del catálogo y lleva clave de idempotencia.
func (d *Dispatcher) validate(ev Event) error {
	if !manifest.ValidEvent(ev.Type) {
		return &UnknownEventError{Name: string(ev.Type)}
	}
	if ev.IdempotencyKey == "" {
		return errors.New("el evento no lleva clave de idempotencia")
	}
	return nil
}
