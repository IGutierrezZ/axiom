package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// H-123 (prov:ARC:2): la delta de un documento tipado no se compone; la orden se niega con un
// error tipado que nombra la delta y remite a archive-integrate, y no escribe el destino.
// Todos los textos son inventados.
func TestRunSDDArchiveComposeRefusesATypedDocumentDelta(t *testing.T) {
	root := t.TempDir()
	canonicalPath := filepath.Join(root, "openspec", "specs", "datos", "glosario.md")
	deltaPath := filepath.Join(root, "openspec", "changes", "c", "specs", "datos", "glosario.md")
	outputPath := filepath.Join(root, "salida.md")
	writeCLIFixture(t, canonicalPath, "# Glosario\n\n### Cliente\n\nQuien compra.\n")
	writeCLIFixture(t, deltaPath, "## ADDED Entries\n\n### Pedido\n\nUna compra.\n")

	var out bytes.Buffer
	err := runSDDArchiveCompose([]string{"--canonical", canonicalPath, "--delta", deltaPath, "--output", outputPath}, &out)
	var typed *TypedDeltaComposeError
	if !errors.As(err, &typed) || typed.Delta != deltaPath {
		t.Fatalf("error = %v; quiero *TypedDeltaComposeError con la delta", err)
	}
	for _, want := range []string{deltaPath, "documento tipado", "axiom sdd archive-integrate", "--check"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error no contiene %q: %v", want, err)
		}
	}
	if _, statErr := os.Stat(outputPath); !os.IsNotExist(statErr) {
		t.Errorf("el destino no debe escribirse (%v)", statErr)
	}
	if out.Len() != 0 {
		t.Errorf("no debe escribir en la salida estándar: %q", out.String())
	}
}

// La ayuda de archive-compose dice que no compone documentos tipados (H-123).
func TestSDDArchiveComposeHelpNamesTheTypedDocumentRefusal(t *testing.T) {
	var out bytes.Buffer
	if err := renderSDDArchiveComposeHelp(&out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "documento tipado") || !strings.Contains(out.String(), "archive-integrate") {
		t.Errorf("la ayuda no nombra el rechazo de los documentos tipados:\n%s", out.String())
	}
}
