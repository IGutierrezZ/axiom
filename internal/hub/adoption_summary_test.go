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
	summary, ok := adoptionSummary(root)
	if !ok || summary.SourceCount != 2000 {
		t.Fatalf("informe = %v (ok %v), quería el inventario parcial de 2000 orígenes", summary.SourceCount, ok)
	}
	last := summary.Warnings[len(summary.Warnings)-1]
	if !strings.Contains(last, "--source") {
		t.Fatalf("el último aviso debe explicar cómo acotar con --source: %q", last)
	}
}
