// Alta de quien se une a un proyecto ya configurado: inspeccionar lo que comparte una carpeta,
// registrarla con solo lo personal y el autorregistro del dashboard (RF-HUB-18).
package dashboard

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// ProjectInspectDTO es la respuesta de `GET /api/projects/inspect`: lo que una carpeta ya comparte
// por su axiom.yaml efectivo (directo o tras el puntero .axiom-workspace), para que el alta del
// panel pida solo lo personal. Es de solo lectura.
type ProjectInspectDTO struct {
	Path            string   `json:"path"`
	Configured      bool     `json:"configured"`
	ConfigPath      string   `json:"config_path,omitempty"`
	Name            string   `json:"name,omitempty"`
	Topology        string   `json:"topology,omitempty"`
	SpecsRepository string   `json:"specs_repository,omitempty"`
	Roles           []string `json:"roles"`
	Integrations    []string `json:"integrations"`
	Registered      bool     `json:"registered"`
	Problem         string   `json:"problem,omitempty"`
}

// ProjectAddResponse es la respuesta de `POST /api/projects/add`: la entrada del hub, con sus
// campos planos como siempre, y, si se pidieron adaptadores, lo que pasó con ellos.
type ProjectAddResponse struct {
	hub.WorkspaceRecord
	Adapters *AdaptersOutcome `json:"adapters,omitempty"`
}

// InspectProject describe la configuración compartida de la carpeta raw sin escribir nada. Una
// carpeta sin configuración efectiva sale con Configured a false; un puntero roto o un axiom.yaml
// que no resuelve lo explica en Problem.
func (s *Service) InspectProject(raw string) (*ProjectInspectDTO, error) {
	path, err := panelDir(raw, "debes especificar la ruta de la carpeta ('path')")
	if err != nil {
		return nil, err
	}
	dto := &ProjectInspectDTO{Path: path, Roles: []string{}, Integrations: []string{}}
	if s.ensureHubManager() == nil {
		if _, err := s.hubManager.FindWorkspace(path); err == nil {
			dto.Registered = true
		}
	}
	loc, err := workspace.LocateAt(path)
	if err != nil {
		dto.Problem = err.Error()
		return dto, nil
	}
	if loc.ConfigPath == "" {
		return dto, nil
	}
	dto.Configured = true
	dto.ConfigPath = loc.ConfigPath
	if topology, ok := loc.GoverningTopology(); ok {
		dto.Topology = string(topology)
	}
	if loc.Config == nil {
		if loc.ConfigErr != nil {
			dto.Problem = loc.ConfigErr.Error()
		}
		return dto, nil
	}
	dto.Name = strings.TrimSpace(loc.Config.Workspace.Name)
	dto.SpecsRepository = loc.Config.Workspace.SpecsRepository
	for id := range loc.Config.Roles {
		dto.Roles = append(dto.Roles, id)
	}
	sort.Strings(dto.Roles)
	if loc.Config.Integrations != nil {
		for _, plugin := range loc.Config.Integrations.Plugins {
			if plugin.Enabled {
				dto.Integrations = append(dto.Integrations, plugin.ID)
			}
		}
	}
	return dto, nil
}

// installRequestedAdapters instala en projectDir los adaptadores pedidos, sin repetir. Sin
// ninguno devuelve nil. Un fallo de la instalación se informa en el resultado y no deshace el
// alta, que ya está hecha.
func installRequestedAdapters(projectDir string, requested []string) *AdaptersOutcome {
	adapters := uniqueAdapterIDs(requested)
	if len(adapters) == 0 {
		return nil
	}
	outcome := &AdaptersOutcome{Requested: adapters, Installed: []string{}}
	installed, err := installAdapters(projectDir, adapters)
	if err != nil {
		outcome.Error = err.Error()
	} else {
		outcome.Installed = installed
	}
	return outcome
}

func (s *Server) handleProjectsAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req ProjectAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	if err := validateWorktreePrefs(req.WorktreeMode, req.WorktreeRoot); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	rec, err := s.service.AddProject(req)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.respondJSON(w, http.StatusOK, rec)
}

// handleProjectsInspect responde `GET /api/projects/inspect?path=` con lo que la carpeta ya
// comparte por su axiom.yaml efectivo. Es de solo lectura.
func (s *Server) handleProjectsInspect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	dto, err := s.service.InspectProject(r.URL.Query().Get("path"))
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, dto)
}

// autoRegister registra rootPath en el hub cuando es una carpeta configurada (axiom.yaml propio o
// puntero .axiom-workspace que resuelve a uno) y no un worktree enlazado. El nombre y la
// topología los decide el hub a partir de la configuración declarada.
func autoRegister(hubMgr *hub.Manager, rootPath string) {
	if hub.IsGitWorktree(rootPath) {
		return
	}
	if loc, err := workspace.LocateAt(rootPath); err != nil || loc.ConfigPath == "" {
		return
	}
	_, _ = hubMgr.Register(rootPath, "", "")
}

// AddProject registra un proyecto existente en el Hub sin escribir su axiom.yaml: es el alta de
// quien se une a un proyecto ya configurado. Guarda las preferencias personales (worktree y
// autofetch) y, si se piden, instala los adaptadores en modo workspace.
func (s *Service) AddProject(req ProjectAddRequest) (*ProjectAddResponse, error) {
	if err := s.ensureHubManager(); err != nil {
		return nil, err
	}

	path, err := panelDir(req.Path, "debes especificar la ruta del proyecto ('path')")
	if err != nil {
		return nil, err
	}
	// Los adaptadores inválidos se rechazan antes de registrar nada.
	if violations := adapterViolations(req.Adapters); len(violations) > 0 {
		return nil, &hub.InitValidationError{Violations: violations}
	}

	// El hub rechaza los worktrees enlazados con un mensaje que nombra su checkout principal.
	rec, err := s.hubManager.RegisterWithWorktreePrefs(path, req.Name, req.Topology, hub.WorktreePrefs{Mode: req.WorktreeMode, Root: req.WorktreeRoot})
	if err != nil {
		return nil, err
	}
	if req.Autofetch != nil {
		updated, _, err := s.hubManager.SetAutofetch(rec.Path, *req.Autofetch)
		if err != nil {
			return nil, err
		}
		rec = updated
	}
	return &ProjectAddResponse{WorkspaceRecord: *rec, Adapters: installRequestedAdapters(rec.Path, req.Adapters)}, nil
}

// ProjectAddRequest representa la solicitud para registrar un proyecto en el Hub. Las
// preferencias personales de worktree (RF-HUB-07) son opcionales: vacías, no se guarda ninguna.
// Con un axiom.yaml efectivo en la carpeta, la topología la decide lo declarado. Adapters son los
// adaptadores que se instalan en modo workspace y Autofetch, si viene, el interruptor personal del
// autofetch (RF-HUB-13).
type ProjectAddRequest struct {
	Path         string   `json:"path"`
	Name         string   `json:"name,omitempty"`
	Topology     string   `json:"topology,omitempty"`
	WorktreeMode string   `json:"worktree_mode,omitempty"`
	WorktreeRoot string   `json:"worktree_root,omitempty"`
	Adapters     []string `json:"adapters,omitempty"`
	Autofetch    *bool    `json:"autofetch,omitempty"`
}
