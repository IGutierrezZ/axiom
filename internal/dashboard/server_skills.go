package dashboard

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/IGutierrezZ/axiom/v4/internal/autoskill"
)

// SkillsStatusDTO dice a la pantalla de skills si este binario puede escanear y, si no, por qué.
type SkillsStatusDTO struct {
	ScanEnabled bool   `json:"scan_enabled"`
	Reason      string `json:"reason,omitempty"`
}

func (s *Server) handleSkillsStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	status := SkillsStatusDTO{ScanEnabled: autoskill.RegistryEnabled()}
	if !status.ScanEnabled {
		status.Reason = autoskill.ErrRegistryDisabled.Error()
	}
	s.respondJSON(w, http.StatusOK, status)
}

func (s *Server) handleSkillsScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	report, err := s.service.ScanSkills(r.Context(), req.Role, req.Offline)
	if errors.Is(err, autoskill.ErrRegistryDisabled) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"code": "autoskills_disabled", "error": err.Error()})
		return
	}
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "skills_scan_failed", err)
		return
	}
	s.respondJSON(w, http.StatusOK, report)
}

func (s *Server) handleSkillsApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Campo 'name' es requerido en el cuerpo JSON", http.StatusBadRequest)
		return
	}

	name, ok := s.panelName(w, req.Name, "Campo 'name' es requerido en el cuerpo JSON")
	if !ok {
		return
	}
	warning, err := s.service.ApproveSkill(name)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	message := fmt.Sprintf("Skill '%s' aprobada e instalada con éxito", name)
	if warning != "" {
		// Warning, never an error: the promotion stands (RF-SKI-04).
		message += " (aviso: " + warning + ")"
	}
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status":  "approved",
		"message": message,
	})
}

func (s *Server) handleSkillsReject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Campo 'name' es requerido en el cuerpo JSON", http.StatusBadRequest)
		return
	}

	name, ok := s.panelName(w, req.Name, "Campo 'name' es requerido en el cuerpo JSON")
	if !ok {
		return
	}
	if err := s.service.RejectSkill(name); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status":  "rejected",
		"message": fmt.Sprintf("Propuesta '%s' descartada del buzón", name),
	})
}
