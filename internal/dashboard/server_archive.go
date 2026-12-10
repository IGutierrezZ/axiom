package dashboard

import (
	"net/http"
	"strings"
)

func (s *Server) handleArchiveSpecs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	catalog, err := s.service.GetLivingSpecs(r.Context())
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "living_specs_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, catalog)
}

func (s *Server) handleArchiveSpecDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	domain, ok := s.panelName(w, strings.TrimPrefix(r.URL.Path, "/api/archive/specs/"), "Dominio de especificación requerido")
	if !ok {
		return
	}
	entry, content, err := s.service.GetLivingSpecDetail(domain)
	if err != nil {
		s.respondJSON(w, nameErrorStatus(err, http.StatusNotFound), map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, map[string]interface{}{
		"entry":   entry,
		"content": content,
	})
}

// handleArchiveAdoption devuelve el avance de la adopción del legado. Es de solo lectura y no
// recibe ninguna ruta de la petición.
func (s *Server) handleArchiveAdoption(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	status, err := s.service.GetAdoptionStatus()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "adoption_status_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, status)
}
