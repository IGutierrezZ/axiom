package cli

import (
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/mcp"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/manifest"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// ensureAzureDevOpsMCP instala (o reutiliza) el servidor MCP de Azure DevOps con el
// lockfile incrustado. Es una costura para las pruebas.
var ensureAzureDevOpsMCP = mcp.EnsureAzureDevOpsMCP

// installAzureDevOpsMCP deja instalado el servidor antes de registrarlo en los
// agentes. Falla cerrada: sin una instalación verificada no se escribe ninguna
// entrada que apunte a ella.
func installAzureDevOpsMCP(homeDir string) (mcp.AzureDevOpsMCPInstall, error) {
	install, err := ensureAzureDevOpsMCP(homeDir)
	if err != nil {
		return mcp.AzureDevOpsMCPInstall{}, fmt.Errorf("instalar el servidor MCP de Azure DevOps: %w", err)
	}
	return install, nil
}

// azureDevOpsMCPOrganization devuelve la organización del plugin azure-devops
// cuando está activo en el axiom.yaml de workspaceDir, para que el componente
// MCP inyecte también el servidor MCP oficial de Azure DevOps (C-07-g). Devuelve
// "" fuera del ámbito workspace, sin axiom.yaml, con el plugin ausente o
// desactivado, o con una configuración inválida: en todos esos casos nada
// cambia, y `axiom workspace validate` es quien informa de la configuración.
func azureDevOpsMCPOrganization(scope InstallScope, workspaceDir string) string {
	if scope != ScopeWorkspace || strings.TrimSpace(workspaceDir) == "" {
		return ""
	}
	loc, err := workspace.LocateAt(workspaceDir)
	if err != nil || loc.ConfigErr != nil || loc.Declarations.IntegrationsErr != nil {
		return ""
	}
	for _, plugin := range loc.Declarations.Integrations.Active() {
		if plugin.ID == manifest.AzureDevOpsID {
			organization, _ := plugin.Values["organization"].(string)
			return strings.TrimSpace(organization)
		}
	}
	return ""
}
