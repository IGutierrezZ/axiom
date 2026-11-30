package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	// DefaultPort es el puerto fijo de `axiom ui`. Una PWA instalada queda ligada
	// a su origen exacto, así que el puerto no puede variar entre ejecuciones.
	// Está en el rango registrado (1024-49151), fuera del dinámico de Windows.
	DefaultPort = 47700

	// ServiceID identifica al dashboard de Axiom en `GET /api/health`.
	ServiceID = "axiom-dashboard"

	// probeTimeout acota el sondeo de un puerto local: si nada responde, falla rápido.
	probeTimeout = 800 * time.Millisecond
)

// ErrPortInUse indica que el puerto solicitado ya está ocupado por otro proceso.
var ErrPortInUse = errors.New("el puerto está ocupado")

// healthResponse es el cuerpo de `GET /api/health`.
type healthResponse struct {
	Service string `json:"service"`
	Version string `json:"version"`
}

// SetVersion fija la versión de Axiom que publica `GET /api/health`.
func (s *Server) SetVersion(version string) {
	s.version = version
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.respondJSON(w, http.StatusOK, healthResponse{Service: ServiceID, Version: s.version})
}

// ProbeResult es lo que hay en un puerto local, visto desde `axiom ui`.
type ProbeResult int

const (
	// ProbeNone: no escucha nada, o escucha otra aplicación.
	ProbeNone ProbeResult = iota
	// ProbeOurs: un dashboard de Axiom que acepta el secreto de este usuario.
	ProbeOurs
	// ProbeForeign: se anuncia como dashboard de Axiom pero rechaza el secreto de este usuario
	// (de otro usuario de la máquina, o una versión anterior sin sesión): no es el nuestro.
	ProbeForeign
)

// ProbeAxiom informa de qué atiende en 127.0.0.1:port. Consulta `GET /api/health` y, si se anuncia
// como dashboard de Axiom, `GET /api/session` presentando el secreto: solo un 200 lo da por
// propio. Un puerto sin nada escuchando, o con otra aplicación, devuelve (ProbeNone, nil): solo los
// errores de construcción de la petición se propagan.
func ProbeAxiom(ctx context.Context, port int, secret string) (ProbeResult, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+pathHealth, nil)
	if err != nil {
		return ProbeNone, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProbeNone, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ProbeNone, nil
	}
	var body healthResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Service != ServiceID {
		return ProbeNone, nil
	}

	req, err = http.NewRequestWithContext(ctx, http.MethodGet, base+pathSession, nil)
	if err != nil {
		return ProbeNone, err
	}
	req.Header.Set("Authorization", "Bearer "+secret)
	auth, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProbeForeign, nil
	}
	defer auth.Body.Close()
	if auth.StatusCode == http.StatusOK {
		return ProbeOurs, nil
	}
	return ProbeForeign, nil
}
