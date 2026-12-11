package dashboard

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-143: el detalle de un cambio lista como specs los documentos tipados activados en
// `sdd.spec_documents`, con la misma regla que `axiom sdd status`; un tipo no activado no
// aparece. Todos los textos son inventados.
func TestIncrementDetailListsEnabledTypedDocumentsAsSpecs(t *testing.T) {
	ws := embeddedProject(t, hub.WorktreeModeInPlace)
	config, err := os.ReadFile(filepath.Join(ws.Master, "axiom.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"), string(config)+"sdd:\n  spec_documents: [glosario]\n")
	root := filepath.Join(ws.Home, "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(root, "proposal.md"), "# c\n")
	workspacetest.WriteFile(t, filepath.Join(root, "specs", "pagos", "glosario.md"), "## ADDED Entries\n\n### Recibo\n\nJustificante.\n")
	workspacetest.WriteFile(t, filepath.Join(root, "specs", "pagos", "seguridad.md"), "## ADDED Entries\n\n### Acceso\n\nSolo lectura.\n")

	dto, err := NewService(ws.Master).GetIncrementDetail("c")
	if err != nil {
		t.Fatal(err)
	}
	wantFiles(t, "Specs", dto.Specs, []ArtifactFileDTO{
		{Path: "specs/pagos/glosario.md", Content: "## ADDED Entries\n\n### Recibo\n\nJustificante.\n"},
	})
	if !dto.HasSpec {
		t.Errorf("HasSpec = false con un documento tipado activado")
	}
}
