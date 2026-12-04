package cli

import (
	"context"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/changestart"
	"github.com/IGutierrezZ/axiom/v3/internal/integrations"
)

// IntegrationsGateway es la pasarela que el dashboard usa para probar la conexión, descubrir el
// proceso del tracker y saber si el alta desde un work item aplica (D-04). Envuelve las funciones
// de `axiom integrations connect|discover` y `axiom change start` sin moverlas ni duplicar su
// lógica; los errores del plugin ya llegan saneados (nunca llevan el PAT).
type IntegrationsGateway struct{}

// NewIntegrationsGateway devuelve la pasarela. No guarda estado.
func NewIntegrationsGateway() *IntegrationsGateway { return &IntegrationsGateway{} }

// Connect resuelve la identidad por el puerto del plugin y la guarda. Un
// *integrations.IdentitySelectionError pide elegir usuario entre los miembros del equipo.
func (*IntegrationsGateway) Connect(ctx context.Context, cwd, pluginID, user string) (integrations.IntegrationConnectOutcome, error) {
	result, err := connectIntegration(ctx, cwd, pluginID, strings.TrimSpace(user))
	if err != nil {
		return integrations.IntegrationConnectOutcome{}, err
	}
	return integrations.IntegrationConnectOutcome{Identity: result.Identity, ResolvedAt: result.ResolvedAt, Replaced: result.Replaced}, nil
}

// Discover devuelve el proceso del tracker. No escribe ningún fichero.
func (*IntegrationsGateway) Discover(ctx context.Context, cwd, pluginID string) (integrations.Discovery, error) {
	return discoverIntegration(ctx, cwd, pluginID)
}

// changestart.WorkItemApplicability calcula la aplicabilidad con la misma regla que `axiom change start`.
func (*IntegrationsGateway) WorkItemApplicability(cwd string) changestart.WorkItemApplicability {
	_, app := resolveWorkItemTracker(cwd)
	if app.tracker != nil {
		return changestart.WorkItemApplicability{Applicable: true, Plugin: app.tracker.PluginID(), RefAlias: app.tracker.RefAlias()}
	}
	return changestart.WorkItemApplicability{Reason: workItemReason(app)}
}
