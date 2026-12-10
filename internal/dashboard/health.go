package dashboard

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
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

// healthResponse es el cuerpo de `GET /api/health`. Workspace es la ruta registrada del espacio
// de trabajo que sirve el panel (H-100): `axiom ui` la compara con el proyecto pedido para no
// entregar el panel de otro proyecto sin avisar. No lleva nada derivado del secreto.
type healthResponse struct {
	Service   string `json:"service"`
	Version   string `json:"version"`
	Workspace string `json:"workspace,omitempty"`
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
	s.respondJSON(w, http.StatusOK, healthResponse{Service: ServiceID, Version: s.version, Workspace: s.servedWorkspace()})
}

// servedWorkspace es la ruta absoluta del espacio de trabajo que sirve el panel ahora (cambia
// con el selector de proyectos); "" si no se puede resolver.
func (s *Server) servedWorkspace() string {
	if s.service == nil {
		return ""
	}
	abs, err := filepath.Abs(s.service.getRootPath())
	if err != nil {
		return ""
	}
	return abs
}

// ServedWorkspace devuelve el espacio de trabajo que publica `GET /api/health` en
// 127.0.0.1:port, o "" si el panel no lo publica (una versión anterior). `axiom ui` lo
// consulta solo después de que ProbeAxiom haya dado ProbeOurs.
func ServedWorkspace(ctx context.Context, port int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d%s", port, pathHealth), nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s respondió %d", pathHealth, resp.StatusCode)
	}
	var body healthResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return "", err
	}
	return body.Workspace, nil
}

// ProbeResult es lo que hay en un puerto local, visto desde `axiom ui`.
type ProbeResult int

const (
	// ProbeNone: no escucha nada, o escucha otra aplicación.
	ProbeNone ProbeResult = iota
	// ProbeOurs: un dashboard de Axiom que demuestra conocer el secreto de este usuario.
	ProbeOurs
	// ProbeForeign: se anuncia como dashboard de Axiom pero no supera el reto con el secreto de
	// este usuario (de otro usuario de la máquina, una versión anterior o un impostor).
	ProbeForeign
)

// ProbeAxiom informa de qué atiende en 127.0.0.1:port. Consulta `GET /api/health` y, si se anuncia
// como dashboard de Axiom, le plantea un reto: `GET /api/session/challenge?nonce=<aleatorio>`. Solo
// quien conoce el secreto firma el reto, ligado al puerto al que nos conectamos; la CLI calcula el
// valor esperado en local y lo compara en tiempo constante. El secreto, ni nada derivado que sirva
// en otro puerto, sale nunca del proceso. Un puerto sin nada escuchando, o con otra aplicación,
// devuelve (ProbeNone, nil): solo los errores de construcción de la petición se propagan.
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

	raw := make([]byte, probeNonceBytes)
	if _, err := rand.Read(raw); err != nil {
		return ProbeNone, err
	}
	nonce := hex.EncodeToString(raw)
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, base+pathChallenge+"?nonce="+nonce, nil)
	if err != nil {
		return ProbeNone, err
	}
	chal, err := http.DefaultClient.Do(req)
	if err != nil {
		return ProbeForeign, nil
	}
	defer chal.Body.Close()
	if chal.StatusCode != http.StatusOK {
		return ProbeForeign, nil
	}
	var proof struct {
		Proof string `json:"proof"`
	}
	if err := json.NewDecoder(io.LimitReader(chal.Body, 4096)).Decode(&proof); err != nil {
		return ProbeForeign, nil
	}
	if hmac.Equal([]byte(proof.Proof), []byte(probeProof(secret, port, nonce))) {
		return ProbeOurs, nil
	}
	return ProbeForeign, nil
}
