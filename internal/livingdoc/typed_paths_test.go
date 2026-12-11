package livingdoc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// H-142: el detalle lleva los avisos de lectura de los documentos tipados de la capacidad,
// con spec.md y sin él, y responde igual.
func TestTypedDetailCarriesTheReadingWarnings(t *testing.T) {
	for name, withSpec := range map[string]bool{"con spec.md": true, "solo tipada": false} {
		t.Run(name, func(t *testing.T) {
			ws := typedProject(t, typedBlock("glosario"))
			if withSpec {
				workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
			}
			workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), glossaryText)
			workspacetest.WriteFile(t, specFile(ws, "proyecto", "flujos.md"), "### Alta\n")

			entry, _, err := NewService(ws.Master, nil, nil).GetSpecDetail("proyecto")
			if err != nil {
				t.Fatalf("GetSpecDetail: %v", err)
			}
			if len(entry.Documents) != 1 {
				t.Errorf("documents = %+v, solo glosario está activado", entry.Documents)
			}
			found := false
			for _, w := range entry.Warnings {
				if strings.Contains(w, "flujos.md") && strings.Contains(w, "sdd.spec_documents") {
					found = true
				}
			}
			if !found {
				t.Errorf("warnings = %q; se esperaba el aviso de flujos.md", entry.Warnings)
			}
		})
	}
}

// H-142: sin avisos el campo se omite del JSON del detalle.
func TestTypedDetailWithoutWarningsOmitsTheField(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "datos", "glosario.md"), glossaryText)
	entry, _, err := NewService(ws.Master, nil, nil).GetSpecDetail("datos")
	if err != nil {
		t.Fatalf("GetSpecDetail: %v", err)
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"warnings"`) {
		t.Errorf("sin avisos el JSON no lleva warnings: %s", raw)
	}
}
