package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
)

// Dry-run de los verbos de tracker (H-06): el verbo pone un DryRun en el contexto de la llamada al
// plugin; el cliente del plugin, en sus primitivas de escritura, anota la escritura prevista con Hold y
// devuelve ErrDryRun sin enviarla. Las lecturas se hacen igual, así que lo anotado es lo que se
// escribiría con el estado actual del tracker. Como ninguna escritura llega a hacerse, el verbo no
// persiste nada local (vínculos, horas, intenciones ni diario).

// ErrDryRun indica que una escritura se ha anotado en el DryRun del contexto en vez de enviarse.
var ErrDryRun = errors.New("dry-run: la escritura no se ha enviado al tracker")

// PlannedWrite es una escritura que el plugin enviaría: método HTTP, la operación en lenguaje de la
// persona (por ejemplo «modificar el work item 100») y el cuerpo JSON tal cual se enviaría.
type PlannedWrite struct {
	Method    string          `json:"method"`
	Operation string          `json:"operation"`
	Body      json.RawMessage `json:"body,omitempty"`
}

// DryRun acumula las escrituras previstas de una ejecución. Es seguro para uso concurrente.
type DryRun struct {
	mu     sync.Mutex
	writes []PlannedWrite
}

// Hold anota la escritura prevista y devuelve ErrDryRun, que quien escribe propaga sin enviarla.
func (d *DryRun) Hold(w PlannedWrite) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.writes = append(d.writes, w)
	return ErrDryRun
}

// Writes devuelve una copia de las escrituras anotadas, en orden (nunca nil).
func (d *DryRun) Writes() []PlannedWrite {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]PlannedWrite{}, d.writes...)
}

type dryRunKey struct{}

// WithDryRun devuelve un contexto cuyas escrituras de tracker se anotan en d en vez de enviarse.
func WithDryRun(ctx context.Context, d *DryRun) context.Context {
	return context.WithValue(ctx, dryRunKey{}, d)
}

// DryRunFrom devuelve el DryRun del contexto, o nil si la ejecución escribe de verdad.
func DryRunFrom(ctx context.Context) *DryRun {
	d, _ := ctx.Value(dryRunKey{}).(*DryRun)
	return d
}
