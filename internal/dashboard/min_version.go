package dashboard

import (
	"net/http"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/app"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// codeAxiomTooOld es el código con el que el panel rechaza una escritura cuando el
// binario que lo sirve es más antiguo que `axiom.min_version` del proyecto abierto.
const codeAxiomTooOld = "axiom_too_old"

// minVersionExemptPaths son las rutas de la API que escriben y aun así se admiten con
// un binario antiguo: actualizar y reiniciar Axiom, abrir la sesión y cambiar de
// proyecto (solo escribe el hub del usuario y permite salir del proyecto).
var minVersionExemptPaths = []string{
	"/api/system/update",
	"/api/system/restart",
	"/api/ecosystem/upgrade",
	"/api/session/challenge",
	"/auth",
	"/api/projects/switch",
}

// binaryVersion es la versión del proceso que sirve el panel, la que escribiría.
func (s *Service) binaryVersion() string {
	if s.versions != nil && s.versions.current != nil {
		return s.versions.current()
	}
	return app.Version
}

// projectMinVersion lee `axiom.min_version` del proyecto abierto y la compara con el
// binario. required es "" si el proyecto no la declara, si no hay proyecto o si su
// configuración no carga; unmet es no nil si el binario no la cumple.
func (s *Service) projectMinVersion() (required string, unmet *workspace.MinVersionError) {
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil || loc.Config == nil {
		return "", nil
	}
	return strings.TrimSpace(loc.Config.Axiom.MinVersion), loc.Config.CheckMinVersion(s.binaryVersion())
}

// withProjectMinVersion completa la respuesta de versión con la mínima del proyecto.
// Se calcula en cada consulta: el proyecto abierto y su axiom.yaml pueden cambiar
// sin que cambie la versión publicada que se guarda en caché.
func (s *Service) withProjectMinVersion(info VersionInfo) VersionInfo {
	required, unmet := s.projectMinVersion()
	info.ProjectMinVersion = required
	info.BelowProjectMin = unmet != nil
	return info
}

// withMinVersion rechaza las escrituras de la API con 409 axiom_too_old mientras el
// binario sea más antiguo que la mínima del proyecto abierto. Las lecturas y las
// rutas exentas siguen.
func (s *Server) withMinVersion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if minVersionGuarded(r) {
			if _, unmet := s.service.projectMinVersion(); unmet != nil {
				s.respondJSON(w, http.StatusConflict, map[string]string{
					"code":     codeAxiomTooOld,
					"error":    unmet.Error(),
					"required": unmet.Required,
					"current":  unmet.Current,
				})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// minVersionGuarded dice si la petición escribe a través de la API y no está exenta.
func minVersionGuarded(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return false
	}
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	return !slices.Contains(minVersionExemptPaths, r.URL.Path)
}
