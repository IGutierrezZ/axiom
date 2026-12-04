package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

func (s *Server) handleEcosystemDoctor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	// force=1 («Volver a diagnosticar» y tras una operación) se salta el diagnóstico guardado (F1-2).
	report, err := s.service.GetDoctorDiagnostics(r.URL.Query().Get("force") == "1")
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "doctor_failed", err)
		return
	}
	s.respondJSON(w, http.StatusOK, report)
}

// handleEcosystemDoctorAction responde POST /api/ecosystem/doctor/action {"action": "<id>"}: ejecuta
// una acción de remedio de la lista cerrada del servidor. Una acción desconocida es 400.
func (s *Server) handleEcosystemDoctorAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req DoctorActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "cuerpo no válido"})
		return
	}
	resp, err := s.service.RunDoctorAction(req.Action)
	switch {
	case errors.Is(err, ErrUnknownDoctorAction):
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrDoctorActionBusy):
		s.respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case err != nil:
		s.respondError(w, http.StatusInternalServerError, "doctor_action_failed", err)
	default:
		s.respondJSON(w, http.StatusOK, resp)
	}
}

// handleEcosystemDoctorBundle responde GET /api/ecosystem/doctor/bundle con el paquete de
// diagnóstico del proyecto abierto como adjunto zip. Lo arma en memoria con la misma función
// que `axiom doctor --bundle` y no escribe nada en disco. Pasa por la cadena de seguridad de
// toda la API (Host y Origin locales y sesión).
func (s *Server) handleEcosystemDoctorBundle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var buf bytes.Buffer
	if err := s.service.WriteDoctorBundle(&buf); err != nil {
		s.respondError(w, http.StatusInternalServerError, "doctor_bundle_failed", err)
		return
	}
	name := "axiom-diagnostico-" + s.clock().UTC().Format("20060102-150405") + ".zip"
	h := w.Header()
	h.Set("Content-Type", "application/zip")
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Length", strconv.Itoa(buf.Len()))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
