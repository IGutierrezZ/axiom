package dashboard

import (
	"regexp"
	"strings"
	"testing"
)

// H-151b: tras el alta por el panel, la barra de repositorios seguía con el estado de antes del alta
// («La carpeta no es un repositorio git») hasta recargar. Los dos flujos de alta olvidan los datos
// del proyecto anterior con resetProjectData antes de recargar, como el cambio de proyecto y «unirse».
func TestBothInitFlowsResetTheProjectDataBeforeReloading(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		asset, until string
	}{
		{"js/screens/inicio.js", "reloadAll()"},
		{"js/projects.js", "loadProjects()"},
	} {
		js := readAsset(t, tc.asset)
		flow := regexp.MustCompile(`(?s)api\('/api/projects/init',.*?` + regexp.QuoteMeta(tc.until)).FindString(js)
		if flow == "" {
			t.Errorf("%s: no se encontró el alta seguida de %s", tc.asset, tc.until)
			continue
		}
		if !strings.Contains(flow, "resetProjectData();") {
			t.Errorf("%s: el alta debe llamar a resetProjectData() antes de %s:\n%s", tc.asset, tc.until, flow)
		}
	}
}
