package openspecdoc

import (
	"strings"
	"testing"
)

// RF-ARC-12: el separador `---` entre dos requisitos es contenido entre bloques. Una delta
// MODIFIED sustituye el requisito, no la línea que lo separa del siguiente.

const separatedCanonical = "# Spec\n\n## Requirements\n\n" +
	"### Requirement: Primero\n\nTexto viejo.\n\n---\n\n" +
	"### Requirement: Segundo\n\nOtro texto.\n"

const modifyFirst = "## MODIFIED Requirements\n\n### Requirement: Primero\n\nTexto nuevo.\n\n"

func TestComposeModifiedKeepsTheSeparatorThatClosedTheRequirement(t *testing.T) {
	got, err := Compose(separatedCanonical, modifyFirst, ComposeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "# Spec\n\n## Requirements\n\n" +
		"### Requirement: Primero\n\nTexto nuevo.\n\n---\n\n" +
		"### Requirement: Segundo\n\nOtro texto.\n"
	if got != want {
		t.Errorf("composición:\n%q\nse esperaba:\n%q", got, want)
	}
}

// Una delta que ya trae su separador no lo duplica.
func TestComposeModifiedDoesNotDuplicateTheSeparatorOfTheDelta(t *testing.T) {
	got, err := Compose(separatedCanonical, modifyFirst+"---\n\n", ComposeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, "---"); n != 1 {
		t.Errorf("la composición lleva %d separadores, se esperaba 1:\n%s", n, got)
	}
}

// En una canónica CRLF el separador conservado mantiene sus bytes y se une al bloque nuevo
// con el final de línea de la canónica.
func TestComposeModifiedKeepsTheSeparatorInCRLF(t *testing.T) {
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	got, err := Compose(crlf(separatedCanonical), modifyFirst, ComposeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Texto nuevo.\r\n\r\n---\r\n\r\n### Requirement: Segundo") {
		t.Errorf("composición CRLF:\n%q", got)
	}
}

// Sin separador en la canónica, la salida no cambia respecto de la de siempre.
func TestComposeModifiedWithoutSeparatorIsUnchanged(t *testing.T) {
	canonical := strings.Replace(separatedCanonical, "---\n\n", "", 1)
	got, err := Compose(canonical, modifyFirst, ComposeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := "# Spec\n\n## Requirements\n\n" +
		"### Requirement: Primero\n\nTexto nuevo.\n\n" +
		"### Requirement: Segundo\n\nOtro texto.\n"
	if got != want {
		t.Errorf("composición:\n%q\nse esperaba:\n%q", got, want)
	}
}
