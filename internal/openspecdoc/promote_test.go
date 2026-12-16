package openspecdoc

import (
	"strings"
	"testing"
)

// H-148: una delta solo ADDED de una capacidad nueva se promueve a spec completa; una spec
// completa, una delta con otras secciones y lo que va dentro de una valla no cambian. Todos
// los textos son inventados.
func TestPromoteNewSpec(t *testing.T) {
	const req = "### Requirement: Alta (RF-DOC-01)\n\nEl sistema DEBE dar de alta.\n\nOrigen: docs/req.md#alta (RF-01)\n\n#### Scenario: Alta\n\n- GIVEN algo\n- WHEN pasa\n- THEN sale\n"
	cases := []struct {
		name, in, want string
	}{
		{
			name: "delta para con título real",
			in:   "# Delta para Documentos (Gestión Documental)\n\n## ADDED Requirements\n\n" + req,
			want: "# Documentos (Gestión Documental)\n\n## Requirements\n\n" + req,
		},
		{
			name: "delta for",
			in:   "# Delta for Pagos\n\n## ADDED Requirements\n\n" + req,
			want: "# Pagos\n\n## Requirements\n\n" + req,
		},
		{
			name: "delta con dos puntos",
			in:   "# Delta: Pagos\n\n## ADDED Requirements\n\n" + req,
			want: "# Pagos\n\n## Requirements\n\n" + req,
		},
		{
			name: "delta a secas toma el nombre de la capacidad",
			in:   "# Delta\n\n## ADDED Requirements\n\n" + req,
			want: "# documentos\n\n## Requirements\n\n" + req,
		},
		{
			name: "sin título solo cambia la cabecera",
			in:   "## ADDED Requirements\n\n" + req,
			want: "## Requirements\n\n" + req,
		},
		{
			name: "un título que no es de delta se conserva",
			in:   "# Documentos\n\n## Purpose\n\nGestión.\n\n## ADDED Requirements\n\n" + req,
			want: "# Documentos\n\n## Purpose\n\nGestión.\n\n## Requirements\n\n" + req,
		},
		{
			name: "una spec completa no cambia",
			in:   "# Delta para Documentos\n\n## Requirements\n\n" + req,
			want: "# Delta para Documentos\n\n## Requirements\n\n" + req,
		},
		{
			name: "una delta con MODIFIED no cambia",
			in:   "# Delta para Documentos\n\n## ADDED Requirements\n\n" + req + "\n## MODIFIED Requirements\n\n### Requirement: Baja (RF-DOC-02)\n\nB.\n",
			want: "# Delta para Documentos\n\n## ADDED Requirements\n\n" + req + "\n## MODIFIED Requirements\n\n### Requirement: Baja (RF-DOC-02)\n\nB.\n",
		},
		{
			name: "lo que va dentro de una valla no cambia",
			in:   "```\n# Delta para Ejemplo\n## ADDED Requirements\n```\n\n# Delta para Documentos\n\n## ADDED Requirements\n\n" + req,
			want: "```\n# Delta para Ejemplo\n## ADDED Requirements\n```\n\n# Documentos\n\n## Requirements\n\n" + req,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := PromoteNewSpec(c.in, "documentos"); got != c.want {
				t.Errorf("PromoteNewSpec:\n%q\nquiero\n%q", got, c.want)
			}
		})
	}
}

// Ronda 8 (F4 de la prueba KVP25): una delta con finales de línea CRLF, como la deja git con
// core.autocrlf=true en Windows, también se promueve y conserva sus CRLF.
func TestPromoteNewSpecWithCRLF(t *testing.T) {
	crlf := func(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }
	const req = "### Requirement: Alta (RF-DOC-01)\n\nEl sistema DEBE dar de alta.\n"
	in := crlf("# Delta para Documentos (Gestión Documental)\n## ADDED Requirements\n" + req)
	want := crlf("# Documentos (Gestión Documental)\n## Requirements\n" + req)
	if got := PromoteNewSpec(in, "documentos"); got != want {
		t.Errorf("PromoteNewSpec CRLF:\n%q\nquiero\n%q", got, want)
	}
}
