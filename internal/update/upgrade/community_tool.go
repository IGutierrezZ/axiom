package upgrade

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/communitytool"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// communityToolInstall es la instalación verificada de las herramientas de la
// comunidad. Variable de paquete para que las pruebas no ejecuten npm.
var communityToolInstall = communitytool.Install

// communityToolUpgrade actualiza una herramienta de la comunidad (CodeGraph) a la
// versión fijada por Axiom reutilizando su instalador: obtiene el paquete exacto,
// verifica su integridad, lo instala y reconcilia la configuración de los agentes.
func communityToolUpgrade(_ context.Context, r update.UpdateResult) error {
	id := model.CommunityToolID(r.Tool.Name)
	workspaceDir, err := os.Getwd()
	if err != nil {
		workspaceDir = ""
	}
	runner := communitytool.RunnerFunc(func(name string, args ...string) error {
		output, err := execCommand(name, args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
		}
		return nil
	})
	if _, err := communityToolInstall(id, workspaceDir, runner); err != nil {
		return fmt.Errorf("actualizar %s a la versión fijada %s: %w", r.Tool.Name, r.LatestVersion, err)
	}
	return nil
}
