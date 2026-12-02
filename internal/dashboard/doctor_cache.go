package dashboard

import (
	"sync"
	"time"
)

// doctorCacheTTL es lo que se reutiliza el diagnóstico del Doctor (F1-2, A-01). El Doctor arranca el
// MCP de Engram para comprobar que responde; con esta caché eso ocurre como mucho una vez cada 5
// minutos salvo que se fuerce («Volver a diagnosticar» o tras una operación que cambia el estado).
const doctorCacheTTL = 5 * time.Minute

// doctorCache guarda el último diagnóstico del proyecto abierto. clear lo descarta y sube la
// generación, de modo que un diagnóstico que empezó antes no se guarda después como vigente. El
// valor cero está listo para usarse.
type doctorCache struct {
	mu     sync.Mutex
	gen    uint64
	root   string
	at     time.Time
	report *DoctorReport
}

// get devuelve el diagnóstico de root si se hizo hace menos de doctorCacheTTL.
func (c *doctorCache) get(root string, now time.Time) (*DoctorReport, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.report == nil || c.root != root || now.Sub(c.at) >= doctorCacheTTL || now.Before(c.at) {
		return nil, false
	}
	return c.report, true
}

// generation es la generación vigente, que put exige para guardar.
func (c *doctorCache) generation() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen
}

// put guarda el diagnóstico de root hecho en at si nadie vació la caché desde gen.
func (c *doctorCache) put(gen uint64, root string, at time.Time, report *DoctorReport) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if gen != c.gen {
		return
	}
	c.root, c.at, c.report = root, at, report
}

// clear descarta el diagnóstico guardado: lo llaman las operaciones que cambian lo que el Doctor mira.
func (c *doctorCache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gen++
	c.root, c.at, c.report = "", time.Time{}, nil
}
