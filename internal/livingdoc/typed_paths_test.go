package livingdoc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-141: en un multirepo la ruta de un documento tipado es relativa a la carpeta maestra, así
// que empieza por el repositorio de specs, en el catálogo y en el detalle.
func TestTypedDocumentPathIsRelativeToTheMasterFolderInAMultirepo(t *testing.T) {
	ws := workspacetest.Canonical(t)
	configPath := filepath.Join(ws.Specs, "axiom.yaml")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, configPath, string(config)+typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "datos", "glosario.md"), glossaryText)

	const want = "repo-specs/openspec/specs/datos/glosario.md"
	entry := entryOf(t, typedCatalog(t, ws), "datos")
	if len(entry.Documents) != 1 || entry.Documents[0].Path != want {
		t.Fatalf("catálogo: documents = %+v; ruta esperada %q", entry.Documents, want)
	}
	detail, _, err := NewService(ws.Master, nil, nil).GetSpecDetail("datos")
	if err != nil {
		t.Fatalf("GetSpecDetail: %v", err)
	}
	if len(detail.Documents) != 1 || detail.Documents[0].Path != want {
		t.Fatalf("detalle: documents = %+v; ruta esperada %q", detail.Documents, want)
	}
}
