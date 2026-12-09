package dashboard

import (
	"net/http"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
)

// panelName recoge un nombre que llega en una petición del panel (cambio,
// incremento, rol, skill, dominio) y que después forma una ruta. Responde 400 con
// missing si llega vacío, o con el motivo si no es un único componente de ruta.
// Devuelve el valor de pathsafe.Name, que CodeQL trata como saneado: los
// manejadores usan ese valor, nunca el de la petición.
func (s *Server) panelName(w http.ResponseWriter, raw, missing string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": missing})
		return "", false
	}
	name, err := pathsafe.Name(raw)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return "", false
	}
	return name, true
}
