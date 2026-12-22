package dashboard

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/catalog"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// installAdapters instala adaptadores en la raíz de un proyecto. Es una variable
// para que las pruebas no ejecuten la instalación real.
var installAdapters = installAdaptersInWorkspace

// AdapterDTO describe un adaptador (agente) elegible al dar de alta un proyecto.
// Workspace es si se puede instalar en el modo workspace, el único que usa el alta;
// los que no, llevan en Reason el motivo. Detected es si está en este equipo.
type AdapterDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Workspace bool   `json:"workspace"`
	Detected  bool   `json:"detected"`
	Reason    string `json:"reason,omitempty"`
}

// AdaptersOutcome es el resultado de instalar los adaptadores pedidos en el alta.
// Error no vacío es un fallo parcial: el proyecto ya está creado y no se deshace.
type AdaptersOutcome struct {
	Requested []string `json:"requested"`
	Installed []string `json:"installed"`
	Error     string   `json:"error,omitempty"`
}

// ProjectInitResponse es la respuesta de POST /api/projects/init: el resultado del
// alta (con su forma de siempre) y, si se pidieron adaptadores, lo que pasó con ellos.
type ProjectInitResponse struct {
	*hub.InitResult
	Adapters *AdaptersOutcome `json:"adapters,omitempty"`
}

// ListAdapters devuelve el catálogo de adaptadores seleccionables, en el orden del catálogo.
func (s *Service) ListAdapters() []AdapterDTO {
	agents := catalog.SelectableAgents()
	detected := detectedAgents()
	out := make([]AdapterDTO, 0, len(agents))
	for _, agent := range agents {
		out = append(out, AdapterDTO{
			ID:        string(agent.ID),
			Name:      agent.Name,
			Workspace: catalog.AgentSupportsWorkspace(agent.ID),
			Detected:  detected[agent.ID],
			Reason:    catalog.WorkspaceUnsupportedReason(agent.ID),
		})
	}
	return out
}

// adapterViolations valida los identificadores pedidos: deben existir, ser
// seleccionables, admitir el modo workspace y estar en el equipo. Los repetidos se cuentan una vez.
func adapterViolations(ids []string) []string {
	var violations []string
	seen := map[string]bool{}
	detected := map[model.AgentID]bool{}
	if len(ids) > 0 {
		detected = detectedAgents()
	}
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if seen[id] {
			continue
		}
		seen[id] = true
		agent := model.AgentID(id)
		switch {
		case !catalog.IsSupportedAgent(agent):
			violations = append(violations, fmt.Sprintf("el adaptador %q no existe", id))
		case !catalog.IsSelectableAgent(agent):
			violations = append(violations, fmt.Sprintf("el adaptador %q no está disponible de momento", id))
		case !catalog.AgentSupportsWorkspace(agent):
			violations = append(violations, fmt.Sprintf("el adaptador %q no se puede instalar en el proyecto: %s", id, catalog.WorkspaceUnsupportedReason(agent)))
		case !detected[agent]:
			violations = append(violations, fmt.Sprintf("el adaptador %q no se detecta en este equipo: instala antes el agente", id))
		}
	}
	return violations
}

// uniqueAdapterIDs devuelve los identificadores sin repetir ni vacíos, en orden.
func uniqueAdapterIDs(ids []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// checkRequest rechaza, antes de escribir nada, un alta con adaptadores
// inválidos o un alta de 1 clic (sin topología) en una carpeta que no la admite
// (hub.QuickInitProblem, H-174). Reúne con ellos las violaciones de la
// configuración del proyecto para que el usuario vea todos los errores a la vez.
func checkRequest(ini *hub.Initializer, opts hub.InitOptions, ids []string) error {
	violations := adapterViolations(ids)
	if opts.Topology == "" {
		if problem := hub.QuickInitProblem(opts.Path); problem != "" {
			violations = append(violations, problem)
		}
	}
	if len(violations) == 0 {
		return nil
	}
	var all []string
	var invalid *hub.InitValidationError
	if err := ini.ValidateInit(opts); errors.As(err, &invalid) {
		all = append(all, invalid.Violations...)
	}
	return &hub.InitValidationError{Violations: append(all, violations...)}
}

// installAdaptersInWorkspace instala los adaptadores en la raíz del proyecto con el
// mismo núcleo que `axiom install --scope workspace`, sin depender del directorio
// actual del proceso.
func installAdaptersInWorkspace(projectDir string, ids []string) ([]string, error) {
	detection, err := system.Detect(context.Background())
	if err != nil {
		detection = system.DetectionResult{}
	}
	agents, err := installInWorkspace(projectDir, []string{"--agent", strings.Join(ids, ",")}, detection)
	if err != nil {
		return nil, err
	}
	installed := make([]string, 0, len(agents))
	for _, agent := range agents {
		installed = append(installed, string(agent))
	}
	return installed, nil
}
