package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/livespec"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// prov:SPD:4: `axiom sdd archive-integrate` integra las deltas de los documentos tipados
// activados. Todos los textos son inventados.

// sddIntegrateTypedProject activa los documentos tipados dados en axiom.yaml.
func sddIntegrateTypedProject(t *testing.T, types string, files map[string]string) workspacetest.Workspace {
	t.Helper()
	ws := sddIntegrateProject(t, files)
	path := filepath.Join(ws.Master, "axiom.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, path, string(data)+"sdd:\n  spec_documents: ["+types+"]\n")
	return ws
}

func TestSDDArchiveIntegrateTypedDocumentsReachTheLivingSpec(t *testing.T) {
	ws := sddIntegrateTypedProject(t, "glosario, modelo-datos", map[string]string{
		"changes/x/specs/pagos/glosario.md":     "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n",
		"changes/x/specs/pagos/modelo-datos.md": "## ADDED Entries\n\n### Cobro\n\nEntidad con importe y fecha.\n",
	})
	out, err := runSDDIntegrate(t, ws, "--json")
	if err != nil {
		t.Fatalf("RunSDDArchiveIntegrate: %v\n%s", err, out)
	}
	report := decodeSDDReport(t, out)
	if len(report.Documents) != 2 || report.Documents[0].Type != "glosario" || report.Documents[0].Outcome != livespec.OutcomeCreated || report.Documents[1].Type != "modelo-datos" {
		t.Fatalf("documents = %+v", report.Documents)
	}
	if got := readODDFile(t, filepath.Join(ws.Home, "specs", "pagos", "glosario.md")); !strings.HasPrefix(got, "# Glosario: pagos\n") || !strings.Contains(got, "### Recibo") {
		t.Fatalf("glosario:\n%s", got)
	}

	text, err := runSDDIntegrate(t, ws)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Documentos tipados:", "pagos/glosario: already_integrated", "No había nada que integrar"} {
		if !strings.Contains(text, want) {
			t.Errorf("la salida debe contener %q:\n%s", want, text)
		}
	}
}

func TestSDDArchiveIntegrateDisabledTypedDocumentIsRejectedInTheReport(t *testing.T) {
	ws := sddIntegrateTypedProject(t, "glosario", map[string]string{
		"changes/x/specs/pagos/seguridad.md": "## ADDED Entries\n\n### Cifrado\n\nEn reposo.\n",
	})
	out, err := runSDDIntegrate(t, ws, "--json")
	if err == nil {
		t.Fatalf("debía rechazar:\n%s", out)
	}
	report := decodeSDDReport(t, out)
	if report.Error == nil || report.Error.Code != livespec.CodeSpecDocumentDisabled || !strings.Contains(report.Error.File, "seguridad.md") || len(report.Written) != 0 {
		t.Fatalf("informe = %+v", report)
	}
	if _, statErr := os.Stat(filepath.Join(ws.Home, "specs", "pagos", "seguridad.md")); !os.IsNotExist(statErr) {
		t.Fatalf("no se escribe nada: %v", statErr)
	}
}
