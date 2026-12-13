package assets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H-172 y H-187: ningún PR omite `Go Format` ni `Unit Tests` por tocar solo documentos.
// Las guardas transversales (TestRepositoryLegacyIDResidues, entre otras) leen `odd/`,
// `openspec/` y `docs/plan/`: el atajo `artifacts_only` del job `changes`, que omitía las
// pruebas en un PR solo de `openspec/` o `docs/plan/`, ya no existe y no debe volver.
func TestCIHasNoShortcutForDocumentOnlyPRs(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	for _, banned := range []string{"artifacts_only", "is_planning_artifact"} {
		if strings.Contains(workflow, banned) {
			t.Errorf("ci.yml declara %q: un PR solo de documentos omitiría las guardas transversales", banned)
		}
	}
}
