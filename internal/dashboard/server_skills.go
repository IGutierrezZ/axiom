package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
)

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
