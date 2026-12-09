package adoption

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// H-24: LegacyIDs lee con el patrón del proyecto los identificadores del legado declarado,
// con las reglas de `adopt scan --source`.
func TestLegacyIDsReadsEverySeriesOfTheDeclaredSources(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"docs/fichajes.md":          "# Fichajes\n\n## RF-TIM-001 Fichar\n\nVer RF-TIM-004 y RF-5008-01.\n",
		"legado/hu/historias.md":    "# Historias\n\n## RF-5008-02 Corregir\n\nTexto. NFR-007.\n",
		"legado/context/notas.md":   "# Notas\n\nRF-TIM-099 no cuenta: context/ se excluye.\n",
		"otros/fuera-del-legado.md": "# Otros\n\n## RF-TIM-050 No declarado\n",
	}
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pattern, err := reqid.ParseList([]string{"RF-<DOM>-<NNN>", "RF-<n>-<NN>"})
	if err != nil {
		t.Fatal(err)
	}
	ids, err := LegacyIDs(root, []string{"docs/fichajes.md", "legado"}, pattern)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"RF-5008-01", "RF-5008-02", "RF-TIM-001", "RF-TIM-004"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("LegacyIDs = %q, quiero %q (NFR-007 no es del patrón; context/ y lo no declarado no cuentan)", ids, want)
	}

	if _, err := LegacyIDs(root, []string{"docs/no-existe.md"}, pattern); err == nil || !strings.Contains(err.Error(), "docs/no-existe.md") {
		t.Fatalf("un origen que no existe es un error que lo nombra: %v", err)
	}
}
