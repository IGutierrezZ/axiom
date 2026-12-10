package main

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-96: validate avisa de lo que sdd.legacy_sources no puede inventariar bien, sin invalidar.
func TestWorkspaceValidateWarnsLegacySources(t *testing.T) {
	master := validateWorkspace(t, "sdd:\n  legacy_sources:\n    - grande\n    - docs\n    - ausente\n", "")
	for i := 0; i < 2001; i++ {
		workspacetest.WriteFile(t, filepath.Join(master, "grande", fmt.Sprintf("n%04d.md", i)), "")
	}
	workspacetest.WriteFile(t, filepath.Join(master, "docs", "plan.docx"), "x")

	output, code := runAxiom(t, "workspace", "validate", "--path", master)
	if code != 0 {
		t.Fatalf("los avisos del legado no cambian el código de salida; salió con %d:\n%s", code, output)
	}
	wantOutput(t, output, "Advertencias:", "`grande`", "más de 2000", "docs/plan.docx", "ausente", "COMPLIANT")
}
