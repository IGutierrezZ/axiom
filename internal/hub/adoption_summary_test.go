package hub

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Con el tope de ficheros superado, el informe del hub resume el inventario parcial y
// avisa de cómo acotarlo, en lugar de desaparecer (H-14).
func TestAdoptionSummaryKeepsThePartialInventoryAtTheFileLimit(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 2005; i++ {
		path := filepath.Join(root, "docs", fmt.Sprintf("doc%04d.md", i))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# RF-001 x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	summary, _, ok := adoptionSummary(root, nil)
	if !ok || summary.SourceCount != 2000 {
		t.Fatalf("informe = %v (ok %v), quería el inventario parcial de 2000 orígenes", summary.SourceCount, ok)
	}
	last := summary.Warnings[len(summary.Warnings)-1]
	if !strings.Contains(last, "--source") {
		t.Fatalf("el último aviso debe explicar cómo acotar con --source: %q", last)
	}
}

// H-97: el informe del alta parte de `sdd.legacy_sources` y no recorre incrementos ni bugs.
func TestAdoptionSummaryStartsFromLegacySourcesAndSkipsIncrements(t *testing.T) {
	root := t.TempDir()
	writeHubFile(t, root, "docs/requisitos.md", adoptionRequisitos)
	writeHubFile(t, root, "legado/01_requisitos.md", adoptionRequisitos)
	writeHubFile(t, root, "legado/increments/US-1/spec.md", adoptionRequisitos)
	writeHubFile(t, root, "legado/bugs/BUG-1.md", adoptionRequisitos)

	summary, _, ok := adoptionSummary(root, []string{"legado"})
	if !ok || summary.SourceCount != 1 || summary.Sources[0].Path != "legado/01_requisitos.md" {
		t.Fatalf("informe = %+v (ok %v), quería solo legado/01_requisitos.md", summary, ok)
	}
	summary, _, ok = adoptionSummary(root, nil)
	if !ok || summary.SourceCount != 2 {
		t.Fatalf("sin legado declarado, los documentos de primer nivel: %+v", summary.Sources)
	}
}
