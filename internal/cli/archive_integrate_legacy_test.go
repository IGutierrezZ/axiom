package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-24: los identificadores del legado declarado en `sdd.legacy_sources` ocupan números al
// integrar, aunque esa área aún no se haya adoptado. Todos los textos son inventados.

const oddLegacyConfig = `workspace:
  name: ejemplo-embebido
  topology: monorepo-embedded
  specs_repository: "."
roles:
  core:
    name: Core
    repositories:
      - path: .
sdd:
  legacy_sources:
    - docs/legado.md
`

const oddLegacyDoc = "# Requisitos previos\n\n## REQ-31.2 Abono parcial\n\nTexto.\n\n## REQ-31.3 Devolución\n\nTexto.\n"

func TestArchiveIntegrateSkipsTheNumbersOfTheDeclaredLegacy(t *testing.T) {
	f := newODDFixtureWith(t, true, map[string]string{"axiom.yaml": oddLegacyConfig, "docs/legado.md": oddLegacyDoc})
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	out, err := f.run(t, "--json")
	if err != nil {
		t.Fatalf("RunArchiveIntegrate: %v", err)
	}
	report := decodeODDReport(t, out)
	if len(report.Assignments) != 1 || report.Assignments[0].Definitive != "REQ-31.4" {
		t.Fatalf("el provisional debe saltar REQ-31.2 y REQ-31.3 del legado: %+v", report.Assignments)
	}
}

func TestArchiveIntegrateRefusesAMissingLegacySource(t *testing.T) {
	f := newODDFixtureWith(t, true, map[string]string{"axiom.yaml": strings.Replace(oddLegacyConfig, "docs/legado.md", "docs/no-existe.md", 1)})
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	_, err := f.run(t, "--json")
	if err == nil || !strings.Contains(err.Error(), "sdd.legacy_sources") || !strings.Contains(err.Error(), "docs/no-existe.md") || strings.Contains(err.Error(), "--source") {
		t.Fatalf("un origen del legado que no existe debe negarse nombrando sdd.legacy_sources: %v", err)
	}
	if doc := readODDFile(t, f.docPath(oddFeature)); !strings.Contains(doc, "prov:31:1") {
		t.Errorf("la negativa no escribe el documento:\n%s", doc)
	}
}

// H-24 en el carril SDD: `sdd archive-integrate` también salta los números del legado.
func TestSDDArchiveIntegrateSkipsTheNumbersOfTheDeclaredLegacy(t *testing.T) {
	ws := sddIntegrateProject(t, sddIntegrateFiles())
	config := filepath.Join(ws.Master, "axiom.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\nsdd:") {
		t.Fatalf("el fixture ya declara sdd:; la prueba necesita añadir el bloque:\n%s", data)
	}
	workspacetest.WriteFile(t, config, string(data)+"sdd:\n  legacy_sources:\n    - docs/legado.md\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "legado.md"), "# Legado\n\n## REQ-30.3 Cobro en efectivo\n\n## REQ-30.4 Cobro con tarjeta\n")

	out, err := runSDDIntegrate(t, ws, "--json")
	if err != nil {
		t.Fatalf("RunSDDArchiveIntegrate: %v", err)
	}
	got := map[string]string{}
	for _, a := range decodeSDDReport(t, out).Assignments {
		got[a.Provisional] = a.Definitive
	}
	if got["prov:30:1"] != "REQ-30.5" {
		t.Fatalf("el provisional debe saltar REQ-30.3 y REQ-30.4 del legado: %v", got)
	}
}
