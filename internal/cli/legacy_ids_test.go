package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

func legacyLocation(root string, sources ...string) workspace.Location {
	loc := workspace.Location{WorkspaceRoot: root}
	if len(sources) > 0 {
		loc.Declarations.SDD = &workspace.SDDConfig{LegacySources: sources}
	}
	return loc
}

// H-96: LegacySourceWarnings avisa de la carpeta grande, de los binarios y de la ruta ausente.
func TestLegacySourceWarnings_CarpetaGrandeBinariosYAusentes(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"con-binarios/a.docx": "x", "con-binarios/b.md": "# B\n"}
	for i := 0; i < 2001; i++ {
		files[fmt.Sprintf("grande/n%04d.md", i)] = ""
	}
	for rel, content := range files {
		writeWorkspaceDoctorFile(t, root+"/"+rel, content)
	}

	got := strings.Join(LegacySourceWarnings(legacyLocation(root, "grande", "con-binarios", "ausente")), "\n")
	for _, want := range []string{"`grande`", "más de 2000", "1 binario", "con-binarios/a.docx", "ausente"} {
		if !strings.Contains(got, want) {
			t.Errorf("los avisos no contienen %q:\n%s", want, got)
		}
	}
}

// Sin la clave sdd.legacy_sources no hay nada que auditar.
func TestLegacySourceWarnings_SinClaveNoAvisa(t *testing.T) {
	if got := LegacySourceWarnings(legacyLocation(t.TempDir())); got != nil {
		t.Fatalf("sin sdd.legacy_sources no debe avisar: %q", got)
	}
}
