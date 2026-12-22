package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// errNoDetectedAgents es el error de un install sin --agent en un equipo sin ningún
// agente: Axiom no proporciona agentes, así que no hay nada que configurar.
var errNoDetectedAgents = errors.New("no se detecta ningún agente en este equipo y Axiom no los instala: instala antes tu agente, ábrelo una vez y repite `axiom install`; si ya está instalado, indícalo con `axiom install --agent <agente>`")

// splitDetectedAgents separa los agentes que están en el equipo de los que no. Es el
// único punto donde install y sync aplican la regla de configurar solo los detectados.
func splitDetectedAgents(homeDir string, agentIDs []model.AgentID) (detected, undetected []model.AgentID) {
	for _, id := range agentIDs {
		if agents.IsDetected(id, homeDir) {
			detected = append(detected, id)
		} else {
			undetected = append(undetected, id)
		}
	}
	return detected, undetected
}

// requireInstallAgents rechaza, antes de escribir nada, una instalación sin agentes o
// con alguno que no está en el equipo. La lista pedida no se recorta en silencio.
func requireInstallAgents(homeDir string, agentIDs []model.AgentID) error {
	if len(agentIDs) == 0 {
		return errNoDetectedAgents
	}
	if _, undetected := splitDetectedAgents(homeDir, agentIDs); len(undetected) > 0 {
		return errUndetectedAgents(undetected)
	}
	return nil
}

// errUndetectedAgents es el error de un --agent que nombra agentes que no están en el equipo.
func errUndetectedAgents(undetected []model.AgentID) error {
	names := make([]string, 0, len(undetected))
	for _, id := range undetected {
		names = append(names, string(id))
	}
	return fmt.Errorf("no se detecta en este equipo: %s. Axiom solo configura agentes ya instalados: instala el que falta y ábrelo una vez, o quítalo de --agent; sin --agent, `axiom install` y `axiom sync` solo usan los detectados", strings.Join(names, ", "))
}

// noteUndetectedAgents avisa de los agentes registrados que sync omite porque no están
// en este equipo. Siguen en el estado: en un proyecto compartido los puede usar otra persona.
func noteUndetectedAgents(undetected []model.AgentID) {
	for _, id := range undetected {
		fmt.Fprintf(workspaceAgentsNoticeWriter, "%s omitido: no se detecta en este equipo; sigue registrado y se sincronizará cuando esté instalado.\n", id)
	}
}
