package dashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
	"github.com/IGutierrezZ/axiom/v4/internal/upgradereport"
)

// EcosystemUpgradeRequest encapsula los parámetros de actualización de herramientas
// desde la API. Version (vX.Y.Z, opcional) lleva Axiom a esa release, también
// anterior a la instalada, como `axiom upgrade --to`; vacía, se actualiza a la
// última del canal.
type EcosystemUpgradeRequest struct {
	Channel string `json:"channel,omitempty"`
	Version string `json:"version,omitempty"`
}

// MinVersionCheckResponse es la respuesta de GET /api/ecosystem/upgrade/min-version:
// los proyectos registrados que quedarían bloqueados con Axiom en esa versión. Error
// dice que el registro no se pudo leer, y entonces no se ha comprobado nada.
type MinVersionCheckResponse struct {
	Version  string                  `json:"version"`
	Projects []hub.MinVersionProject `json:"projects"`
	Error    string                  `json:"error,omitempty"`
}

// upgradeToReportFn es la fase upgrade de la cadena cuando se pide una versión: la
// misma orden que `axiom upgrade --to`, inyectada por cmd/axiom. Es una costura de
// paquete para que las pruebas no sustituyan binarios.
var upgradeToReportFn = runUpgradeTo

// invalidUpgradeVersion explica por qué version no vale, con el mismo patrón que
// `axiom upgrade --to`; "" si vale.
func invalidUpgradeVersion(version string) string {
	if update.StableReleaseTagPattern.MatchString(version) {
		return ""
	}
	return fmt.Sprintf("%q no es una etiqueta estable exacta; usa el formato vX.Y.Z, por ejemplo v3.10.0", version)
}

// handleEcosystemUpgrade responde POST /api/ecosystem/upgrade: arranca la cadena
// upgrade -> sync en el trabajo en segundo plano del proceso, con el canal pedido o
// hacia la versión pedida, y contesta enseguida (202) con su estado, como POST
// /api/system/update. El informe por fases llega en `result` de GET
// /api/system/update/status. Ejecutarla dentro de la petición superaba el
// WriteTimeout (15 s): el navegador perdía la respuesta y nadie relanzaba el
// dashboard si Axiom se sustituía. Una versión que no es vX.Y.Z responde 400 sin
// lanzar nada.
func (s *Server) handleEcosystemUpgrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req EcosystemUpgradeRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	version := strings.TrimSpace(req.Version)
	if version == "" {
		st, _ := s.service.StartEcosystemUpgrade(req.Channel)
		s.respondJSON(w, http.StatusAccepted, st)
		return
	}
	if msg := invalidUpgradeVersion(version); msg != "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"code": "invalid_version", "error": msg})
		return
	}
	st, _ := s.service.StartEcosystemUpgradeTo(version)
	s.respondJSON(w, http.StatusAccepted, st)
}

// handleEcosystemUpgradeMinVersion responde GET
// /api/ecosystem/upgrade/min-version?version=vX.Y.Z: el panel lo consulta antes de
// llevar Axiom a esa versión para mostrar el mismo aviso que `axiom upgrade --to`.
func (s *Server) handleEcosystemUpgradeMinVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	version := strings.TrimSpace(r.URL.Query().Get("version"))
	if msg := invalidUpgradeVersion(version); msg != "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"code": "invalid_version", "error": msg})
		return
	}
	s.respondJSON(w, http.StatusOK, s.service.ProjectsAboveVersion(version))
}

// ProjectsAboveVersion lista los proyectos registrados cuyo axiom.min_version es
// mayor que version (vX.Y.Z), con la misma regla que `axiom upgrade --to`.
func (s *Service) ProjectsAboveVersion(version string) MinVersionCheckResponse {
	target := strings.TrimPrefix(version, "v")
	resp := MinVersionCheckResponse{Version: target, Projects: []hub.MinVersionProject{}}
	manager := s.hubManager
	if manager == nil {
		mgr, err := hub.NewManager("")
		if err != nil {
			resp.Error = err.Error()
			return resp
		}
		manager = mgr
	}
	projects, err := manager.ProjectsAboveVersion(target)
	if err != nil {
		resp.Error = err.Error()
		return resp
	}
	if projects != nil {
		resp.Projects = projects
	}
	return resp
}

// StartEcosystemUpgradeTo arranca la cadena upgrade -> sync de Ecosistema hacia la
// versión pedida (vX.Y.Z) en el único trabajo del proceso, como
// StartEcosystemUpgrade. Si ya hay un trabajo en curso devuelve su estado y no lanza
// otro.
func (s *Service) StartEcosystemUpgradeTo(version string) (UpdateJobStatus, bool) {
	initial := UpdateJobStatus{Kind: updateJobKindEcosystem, Phase: updatePhaseUpgrading, Message: fmt.Sprintf("Llevando Axiom a %s…", version)}
	hint := fmt.Sprintf("axiom upgrade --to %s", version)
	return s.startJob(initial, func() {
		s.runEcosystemUpgradeJob(hint, func() (*EcosystemActionResponse, error) { return s.RunUpgradeSequenceTo(version) })
	})
}

// RunUpgradeSequenceTo ejecuta la cadena upgrade -> sync (RF-UPD-04) con la fase
// upgrade de `axiom upgrade --to version`: solo cambia Axiom, en el canal estable,
// con la misma verificación y el mismo aviso por axiom.min_version en su salida.
func (s *Service) RunUpgradeSequenceTo(version string) (*EcosystemActionResponse, error) {
	return s.runUpgradeSequence(func(ctx context.Context, w io.Writer) (upgradereport.Report, error) {
		return upgradeToReportFn(ctx, w, version)
	})
}

// upgradeSequenceMessage resume la cadena para el consumidor del DTO.
func upgradeSequenceMessage(upgrade UpgradePhaseReport, sync SyncPhaseReport) string {
	switch {
	case !upgrade.Success:
		return "Error durante la actualización de herramientas"
	case sync.SkippedReason == "restart-required":
		return "Upgrade completado; sync omitido — reinicia axiom antes de sincronizar"
	case sync.SkippedReason == "upgrade-failed":
		return "Upgrade falló; sync no se ejecutó"
	case sync.Executed && !sync.Success:
		return "Upgrade completado; sync con errores"
	case sync.Executed:
		return "Upgrade y sync completados"
	default:
		return "Actualización procesada exitosamente"
	}
}
