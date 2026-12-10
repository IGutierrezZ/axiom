package dashboard

import (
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
