package dashboard

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
)

// El panel sondea sus fuentes desde cada pestaña visible (F1-2, A-01). Este fichero reúne lo que
// hace que ese sondeo escale: una sola ejecución compartida por fuente y proyecto, y la caché de la
// evaluación de cada carpeta de cambio con una clave barata de calcular.

// errFlightInterrupted es lo que reciben quienes esperaban una ejecución compartida que terminó con
// un pánico: nunca un resultado vacío que parezca correcto.
var errFlightInterrupted = errors.New("la consulta compartida se interrumpió antes de terminar; vuelve a intentarlo")

// flight agrupa las ejecuciones simultáneas de una misma clave: la primera petición ejecuta el
// trabajo y las que llegan mientras dura esperan y reciben su mismo resultado. No guarda nada
// después: lo que llega cuando ya terminó vuelve a ejecutarlo. El valor cero está listo para usarse.
type flight[T any] struct {
	mu    sync.Mutex
	calls map[string]*flightCall[T]
}

type flightCall[T any] struct {
	done chan struct{}
	val  T
	err  error
	// shared cuenta las llamadas que se unieron a esta ejecución en lugar de lanzar otra.
	shared int
}

// do ejecuta fn una sola vez por clave entre las llamadas simultáneas. El resultado es compartido:
// quien lo recibe no debe modificarlo.
func (f *flight[T]) do(key string, fn func() (T, error)) (T, error) {
	f.mu.Lock()
	if call, ok := f.calls[key]; ok {
		call.shared++
		f.mu.Unlock()
		<-call.done
		return call.val, call.err
	}
	if f.calls == nil {
		f.calls = map[string]*flightCall[T]{}
	}
	call := &flightCall[T]{done: make(chan struct{}), err: errFlightInterrupted}
	f.calls[key] = call
	f.mu.Unlock()

	defer func() {
		f.mu.Lock()
		delete(f.calls, key)
		f.mu.Unlock()
		close(call.done)
	}()
	call.val, call.err = fn()
	return call.val, call.err
}

// folderStamp es la huella de una carpeta de cambio: el mtime de la carpeta y el nombre, el tipo, el
// mtime y el tamaño de cada entrada de primer nivel. inspectIncrement solo lee ficheros de ese nivel
// y si `specs/` tiene entradas, que cambian el mtime de `specs/`; con la misma huella su resultado es
// el mismo. ok es falso si la carpeta no se puede leer: entonces no se usa la caché.
func folderStamp(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "", false
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", false
	}
	var stamp strings.Builder
	fmt.Fprintf(&stamp, "%d", info.ModTime().UnixNano())
	for _, entry := range entries {
		entryInfo, err := entry.Info()
		if err != nil {
			return "", false
		}
		fmt.Fprintf(&stamp, "|%s:%t:%d:%d", entry.Name(), entry.IsDir(), entryInfo.ModTime().UnixNano(), entryInfo.Size())
	}
	return stamp.String(), true
}

// inspectionCache guarda la evaluación de cada carpeta de cambio (activa o archivada) con su huella.
// Un archivado no cambia, así que en régimen estable el listado solo hace `stat` y `ReadDir`. El
// valor cero está listo para usarse.
type inspectionCache struct {
	mu      sync.Mutex
	entries map[string]inspectionEntry
}

type inspectionEntry struct {
	name, kind, stamp string
	summary           IncrementSummaryDTO
}

// summary devuelve la evaluación de la carpeta path, de la caché si su huella no cambió. seen recoge
// las rutas consultadas en esta ronda para retain. inspect dice además si su evaluación está completa:
// una incompleta (el límite de tiempo de la ronda cortó la consulta del status, H-62) se devuelve sin
// guardarse, para que la ronda siguiente la repita.
func (c *inspectionCache) summary(path, name, kind string, seen map[string]bool, inspect func() (IncrementSummaryDTO, bool)) IncrementSummaryDTO {
	seen[path] = true
	stamp, ok := folderStamp(path)
	if !ok {
		summary, _ := inspect()
		return summary
	}
	c.mu.Lock()
	entry, hit := c.entries[path]
	c.mu.Unlock()
	if hit && entry.name == name && entry.kind == kind && entry.stamp == stamp {
		return cloneSummary(entry.summary)
	}
	summary, complete := inspect()
	if !complete {
		return summary
	}
	c.mu.Lock()
	if c.entries == nil {
		c.entries = map[string]inspectionEntry{}
	}
	c.entries[path] = inspectionEntry{name: name, kind: kind, stamp: stamp, summary: cloneSummary(summary)}
	c.mu.Unlock()
	return summary
}

// retain olvida las carpetas que no se consultaron en la última ronda (cambios borrados o de otro
// proyecto), para que la caché no crezca sin límite.
func (c *inspectionCache) retain(seen map[string]bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for path := range c.entries {
		if !seen[path] {
			delete(c.entries, path)
		}
	}
}

// cloneSummary copia el resumen sin compartir la lista de roles pendientes: quien lo recibe puede
// completarlo (worktree, rama, pendiente de archivar) sin tocar la caché.
func cloneSummary(summary IncrementSummaryDTO) IncrementSummaryDTO {
	if summary.PendingRoles != nil {
		summary.PendingRoles = append([]string(nil), summary.PendingRoles...)
	}
	return summary
}

// listingEngine es el motor de ramas con la caché del listado del panel: reutiliza el estado de los
// worktrees ODD y los pendientes de archivar mientras no cambien sus claves (engine.ListingCache).
func (s *Service) listingEngine() *engine.Engine {
	return engine.Default().WithListingCache(&s.listing)
}
