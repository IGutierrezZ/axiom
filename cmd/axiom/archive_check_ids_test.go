package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/workspace/workspacetest"
)

// `axiom archive check-ids` sale con código distinto de cero ante un identificador
// repetido, con un mensaje que nombra el identificador y los ficheros, y con 0 si no hay
// ninguno. La ayuda del grupo y la global la anuncian.
func TestArchiveCheckIDsExitCode(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	requirement := func(title string) string {
		return "### Requirement: " + title + "\n\nTexto.\n\n#### Scenario: S\n- DADO x\n\n"
	}
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "facturacion", "spec.md"), "# Facturación\n\n"+requirement("Emitir factura (REQ-1.1)"))
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "pagos", "spec.md"), "# Pagos\n\n"+requirement("Cobrar (REQ-2.1)"))

	var stdout, stderr bytes.Buffer
	if code := runArchive([]string{"check-ids", "--path", ws.Master}, &stdout, &stderr); code != 0 {
		t.Fatalf("specs sanas: código %d\n%s", code, stderr.String())
	}

	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "pagos", "spec.md"), "# Pagos\n\n"+requirement("Cobrar (REQ-1.1)"))
	stdout.Reset()
	stderr.Reset()
	if code := runArchive([]string{"check-ids", "--path", ws.Master}, &stdout, &stderr); code == 0 {
		t.Fatalf("un identificador repetido debe salir con código distinto de cero:\n%s", stdout.String())
	}
	for _, want := range []string{"REQ-1.1 aparece 2 veces", "openspec/specs/facturacion/spec.md", "openspec/specs/pagos/spec.md"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr no contiene %q:\n%s", want, stderr.String())
		}
	}

	stdout.Reset()
	if code := runArchive([]string{"--help"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "\n  check-ids ") {
		t.Errorf("la ayuda del grupo debe listar check-ids:\n%s", stdout.String())
	}
	if !strings.Contains(axiomHelpText(), "\n  archive check-ids ") {
		t.Errorf("la ayuda global debe listar `archive check-ids`")
	}
}
