package openspecdoc

import (
	"strings"
	"testing"
)

// H-226 (ronda 9, F7.8 F4): con core.autocrlf=true en Windows los documentos de spec viven en
// CRLF. La composición y el renderizado deben conservar el final de línea del documento y no
// mezclar: ningún `\n` sin `\r` si es CRLF, ningún `\r` si es LF.

func toCRLF(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

// bareLF dice si el texto tiene algún salto `\n` sin `\r` delante.
func bareLF(s string) bool { return strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\n") }

// strayCR dice si el texto tiene algún `\r` que no es parte de un `\r\n`.
func strayCR(s string) bool { return strings.Contains(strings.ReplaceAll(s, "\r\n", ""), "\r") }

var entryDeltas = []struct{ name, delta string }{
	{"ADDED", "## ADDED Entries\n\n### Sala\n\nEspacio físico.\n"},
	{"MODIFIED", "## MODIFIED Entries\n\n### Paciente\n\nPersona atendida o en lista de espera.\n"},
	{"RENAMED", "## RENAMED Entries\n\n### Turno → Franja\n\n(Reason: el negocio habla de franjas)\n"},
	{"REMOVED", "## REMOVED Entries\n\n### Cita\n\n(Reason: se sustituye por Reserva)\n"},
	{"las cuatro", "## RENAMED Entries\n\n### Turno → Franja\n\n(Reason: el negocio habla de franjas)\n\n" +
		"## MODIFIED Entries\n\n### Paciente\n\nPersona atendida o en lista de espera.\n\n" +
		"## REMOVED Entries\n\n### Cita\n\n(Reason: se sustituye por Reserva)\n\n" +
		"## ADDED Entries\n\n### Sala\n\nEspacio físico.\n"},
}

// El resultado en LF es la referencia: en CRLF debe ser el mismo texto con CRLF, sea cual sea el
// final de línea de la delta, y sin recurrir a nada distinto de ComposeEntries.
func TestComposeEntriesKeepsTheCanonicalLineEnding(t *testing.T) {
	cases := []struct {
		name      string
		canonical func(string) string
		delta     func(string) string
		crlf      bool
	}{
		{"canónica y delta CRLF", toCRLF, toCRLF, true},
		{"canónica CRLF y delta LF", toCRLF, func(s string) string { return s }, true},
		{"canónica LF y delta CRLF", func(s string) string { return s }, toCRLF, false},
	}
	for _, op := range entryDeltas {
		reference, err := ComposeEntries(glossaryCanonical, op.delta)
		if err != nil {
			t.Fatalf("%s en LF: %v", op.name, err)
		}
		for _, tt := range cases {
			t.Run(op.name+"/"+tt.name, func(t *testing.T) {
				got, err := ComposeEntries(tt.canonical(glossaryCanonical), tt.delta(op.delta))
				if err != nil {
					t.Fatalf("ComposeEntries: %v", err)
				}
				want := reference
				if tt.crlf {
					want = toCRLF(reference)
				}
				if got != want {
					t.Errorf("composición:\n%q\nquiero:\n%q", got, want)
				}
				if tt.crlf && bareLF(got) || !tt.crlf && strings.Contains(got, "\r") || strayCR(got) {
					t.Errorf("el resultado mezcla finales de línea: %q", got)
				}
			})
		}
	}
}

// Los títulos de una canónica CRLF no arrastran `\r`, ni al analizarla ni al emparejar.
func TestEntryTitlesDoNotCarryTheCarriageReturn(t *testing.T) {
	for _, e := range ParseEntries(toCRLF(glossaryCanonical)) {
		if strings.ContainsAny(e.Name, "\r\n") {
			t.Errorf("el título %q arrastra un final de línea", e.Name)
		}
	}
	doc := parseBlockDocument(entryGrammar, toCRLF(glossaryCanonical))
	for _, s := range doc.Segments {
		if s.IsRequirement && strings.ContainsAny(s.Name, "\r\n") {
			t.Errorf("el segmento %q arrastra un final de línea", s.Name)
		}
	}
}

// Una canónica sin saltos de línea no decide el final de línea: lo hace la delta.
func TestComposeEntriesOnAnEmptyCanonicalFollowsTheDelta(t *testing.T) {
	for _, tt := range []struct{ name, delta, want string }{
		{"delta CRLF", toCRLF("## ADDED Entries\n\n### Sala\n\nEspacio.\n"), toCRLF("### Sala\n\nEspacio.\n")},
		{"delta LF", "## ADDED Entries\n\n### Sala\n\nEspacio.\n", "### Sala\n\nEspacio.\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComposeEntries("", tt.delta)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("composición:\n%q\nquiero:\n%q", got, tt.want)
			}
		})
	}
}

// Regla del final de línea: el del primer salto de la canónica. Lo que la edición no toca se
// conserva byte a byte (RF-ARC-12), aunque el documento esté mezclado.
func TestComposeEntriesOnAMixedCanonicalUsesTheFirstLineBreak(t *testing.T) {
	const added = "## ADDED Entries\n\n### Sala\n\nEspacio.\n"
	for _, tt := range []struct{ name, canonical, want string }{
		{"empieza en CRLF", "# G\r\n\r\n### Cita\r\ncuerpo\n", "# G\r\n\r\n### Cita\r\ncuerpo\n### Sala\r\n\r\nEspacio.\r\n"},
		{"empieza en LF", "# G\n\n### Cita\ncuerpo\r\n", "# G\n\n### Cita\ncuerpo\r\n### Sala\n\nEspacio.\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComposeEntries(tt.canonical, added)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("composición:\n%q\nquiero:\n%q", got, tt.want)
			}
		})
	}
}

const paymentsCanonical = `# Especificación: pagos

## Requirements

### Requirement: Cobro (REQ-30.1)

El sistema DEBE cobrar.

### Requirement: Pago (REQ-30.2)

El sistema DEBE pagar.

### Requirement: Abono (REQ-30.3)

El sistema DEBE abonar.
`

const paymentsDelta = "## RENAMED Requirements\n\n### Requirement: Abono (REQ-30.3) → Reembolso (REQ-30.3)\n\n(Reason: nombre del negocio)\n\n" +
	"## MODIFIED Requirements\n\n### Requirement: Cobro (REQ-30.1)\n\nEl sistema DEBE cobrar con tarjeta.\n\n" +
	"## REMOVED Requirements\n\n### Requirement: Pago (REQ-30.2)\n\n(Reason: ya no se usa)\n\n" +
	"## ADDED Requirements\n\n### Requirement: Cuota (REQ-30.4)\n\nEl sistema DEBE fraccionar.\n"

// La misma regla vale para los requisitos de un spec.md, incluidos los que la delta renombra
// y los que supera (RF-ARC-12: los bloques editados usan el final de línea del documento).
func TestComposeKeepsTheCanonicalLineEnding(t *testing.T) {
	for _, supersede := range []bool{false, true} {
		opts := ComposeOptions{SupersedeRemoved: supersede}
		reference, err := Compose(paymentsCanonical, paymentsDelta, opts)
		if err != nil {
			t.Fatalf("en LF: %v", err)
		}
		for _, tt := range []struct {
			name  string
			delta string
		}{{"delta LF", paymentsDelta}, {"delta CRLF", toCRLF(paymentsDelta)}} {
			name := tt.name
			if supersede {
				name += "/superado"
			}
			t.Run(name, func(t *testing.T) {
				got, err := Compose(toCRLF(paymentsCanonical), tt.delta, opts)
				if err != nil {
					t.Fatalf("Compose: %v", err)
				}
				if want := toCRLF(reference); got != want {
					t.Errorf("composición:\n%q\nquiero:\n%q", got, want)
				}
				if bareLF(got) || strayCR(got) {
					t.Errorf("el resultado mezcla finales de línea: %q", got)
				}
			})
		}
		t.Run("canónica LF y delta CRLF", func(t *testing.T) {
			got, err := Compose(paymentsCanonical, toCRLF(paymentsDelta), opts)
			if err != nil {
				t.Fatalf("Compose: %v", err)
			}
			if got != reference || strings.Contains(got, "\r") {
				t.Errorf("composición:\n%q\nquiero:\n%q", got, reference)
			}
		})
	}
}

// RenderNewDocument escribe el documento nuevo con el final de línea de sus entradas.
func TestRenderNewDocumentFollowsTheLineEndingOfItsEntries(t *testing.T) {
	const body = "### Sala\n\nEspacio.\n"
	lf := RenderNewDocument("Glosario: agenda", "el cambio `x`", []Requirement{{Name: "Sala", Body: body}})
	if want := "# Glosario: agenda\n\nIntegrado desde el cambio `x`.\n\n### Sala\n\nEspacio.\n"; lf != want {
		t.Fatalf("LF:\n%q\nquiero:\n%q", lf, want)
	}
	crlf := RenderNewDocument("Glosario: agenda", "el cambio `x`", []Requirement{{Name: "Sala", Body: toCRLF(body)}})
	if want := toCRLF(lf); crlf != want {
		t.Errorf("CRLF:\n%q\nquiero:\n%q", crlf, want)
	}
	if bareLF(crlf) || strayCR(crlf) {
		t.Errorf("el documento mezcla finales de línea: %q", crlf)
	}
}
