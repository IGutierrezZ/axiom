package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/livespec"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// prov:SPD:5: `axiom archive integrate --odd` integra las vallas `openspec <tipo>`. Todos los
// textos son inventados.

func TestArchiveIntegrateTypedFenceReachesTheLivingSpec(t *testing.T) {
	f := newODDFixture(t, true)
	config := filepath.Join(f.root, "axiom.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, config, string(data)+"sdd:\n  spec_documents: [glosario]\n")
	f.writeDoc(t, oddDoc("", "## Spec viva\n\n### Capacidad: facturacion\n\n```openspec glosario\n## ADDED Entries\n\n### Abono\n\nDevolución parcial de una factura.\n```\n"))

	out, err := f.run(t, "--json")
	if err != nil {
		t.Fatalf("RunArchiveIntegrate: %v\n%s", err, out)
	}
	report := decodeODDReport(t, out)
	if len(report.Documents) != 1 || report.Documents[0].Type != "glosario" || report.Documents[0].Outcome != livespec.OutcomeCreated {
		t.Fatalf("documents = %+v", report.Documents)
	}
	if got := readODDFile(t, filepath.Join(f.ws.Home, "specs", "facturacion", "glosario.md")); !strings.Contains(got, "### Abono") {
		t.Fatalf("glosario:\n%s", got)
	}
	if spec := readODDFile(t, f.specPath("facturacion")); spec != oddFacturacionSpec {
		t.Fatalf("spec.md no cambia:\n%s", spec)
	}

	text, err := f.run(t)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Documentos tipados:") || !strings.Contains(text, "facturacion/glosario: already_integrated") {
		t.Fatalf("salida:\n%s", text)
	}
}

func TestArchiveIntegrateTypedFenceWithoutTheKeyIsRejected(t *testing.T) {
	f := newODDFixture(t, true)
	f.writeDoc(t, oddDoc("", "## Spec viva\n\n### Capacidad: facturacion\n\n```openspec glosario\n## ADDED Entries\n\n### Abono\n\nDevolución.\n```\n"))
	out, err := f.run(t)
	if err == nil || !strings.Contains(err.Error(), "sdd.spec_documents") {
		t.Fatalf("debía rechazar: %v\n%s", err, out)
	}
	if _, statErr := os.Stat(filepath.Join(f.ws.Home, "specs", "facturacion", "glosario.md")); !os.IsNotExist(statErr) {
		t.Fatalf("no se escribe nada: %v", statErr)
	}
}
