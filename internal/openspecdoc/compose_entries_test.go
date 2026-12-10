package openspecdoc

import (
	"errors"
	"strings"
	"testing"
)

const glossaryCanonical = `# Glosario: agenda

Términos de la agenda.

### Cita

Reserva de una franja para un paciente.

Origen: docs/legado.md#cita

### Paciente

Persona atendida.

### Turno

Bloque de horas de un profesional.
`

// prov:SPD:3: las cuatro operaciones sobre un documento tipado, por título exacto.
func TestComposeEntriesAppliesTheFourOperations(t *testing.T) {
	delta := "## RENAMED Entries\n\n### Turno → Franja\n\n(Reason: el negocio habla de franjas)\n\n" +
		"## MODIFIED Entries\n\n### Paciente\n\nPersona atendida o en lista de espera.\n\n" +
		"## REMOVED Entries\n\n### Cita\n\n(Reason: se sustituye por Reserva)\n\n" +
		"## ADDED Entries\n\n### Sala\n\n| Campo | Valor |\n|---|---|\n| Planta | 1 |\n"
	got, err := ComposeEntries(glossaryCanonical, delta)
	if err != nil {
		t.Fatal(err)
	}
	want := `# Glosario: agenda

Términos de la agenda.

### Paciente

Persona atendida o en lista de espera.

### Franja

Bloque de horas de un profesional.
### Sala

| Campo | Valor |
|---|---|
| Planta | 1 |
`
	if got != want {
		t.Fatalf("composición:\n%s\nquiero:\n%s", got, want)
	}
	entries := ParseEntries(got)
	var names []string
	for _, e := range entries {
		names = append(names, e.Name)
	}
	if strings.Join(names, "|") != "Paciente|Franja|Sala" {
		t.Fatalf("entradas = %v", names)
	}
}

// Una canónica sin entradas acepta ADDED al final, sin tocar el texto previo.
func TestComposeEntriesOnACanonicalWithoutEntries(t *testing.T) {
	got, err := ComposeEntries("# Glosario: agenda\n\nSin términos aún.\n", "## ADDED Entries\n\n### Sala\n\nEspacio físico.\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Glosario: agenda\n\nSin términos aún.\n### Sala\n\nEspacio físico.\n"; got != want {
		t.Fatalf("composición:\n%q\nquiero:\n%q", got, want)
	}
}

func TestComposeEntriesRejects(t *testing.T) {
	cases := []struct {
		name, delta, section, entry string
	}{
		{"ADDED existente", "## ADDED Entries\n\n### Paciente\n\nOtro.\n", "ADDED", "Paciente"},
		{"MODIFIED ausente", "## MODIFIED Entries\n\n### Sala\n\nX.\n", "MODIFIED", "Sala"},
		{"REMOVED ausente", "## REMOVED Entries\n\n### Sala\n\n(Reason: x)\n", "REMOVED", "Sala"},
		{"REMOVED sin motivo", "## REMOVED Entries\n\n### Cita\n", "REMOVED", "Cita"},
		{"RENAMED sin motivo", "## RENAMED Entries\n\n### Cita → Reserva\n", "RENAMED", "Cita → Reserva"},
		{"RENAMED a existente", "## RENAMED Entries\n\n### Cita → Turno\n\n(Reason: x)\n", "RENAMED", "Turno"},
		{"sin entradas", "## ADDED Requirements\n\n### Requirement: R\n", "DELTA", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ComposeEntries(glossaryCanonical, tc.delta)
			var unapplied *UnappliedDeltaError
			if !errors.As(err, &unapplied) || got != "" {
				t.Fatalf("ComposeEntries = %q, %v; quiero un *UnappliedDeltaError", got, err)
			}
			if unapplied.Section != tc.section || unapplied.Requirement != tc.entry {
				t.Fatalf("rechazo = %+v; quiero sección %s y entrada %q", unapplied, tc.section, tc.entry)
			}
		})
	}
}

// Un provisional en una entrada no llega a la spec viva.
func TestComposeEntriesRejectsAProvisional(t *testing.T) {
	_, err := ComposeEntries(glossaryCanonical, "## ADDED Entries\n\n### Sala\n\nLa regula (prov:AGE:1).\n")
	var provisional *ProvisionalIDError
	if !errors.As(err, &provisional) || provisional.Section != "ADDED" || provisional.Requirement != "Sala" {
		t.Fatalf("err = %v; quiero un *ProvisionalIDError de ADDED Sala", err)
	}
}

// Un encabezado dentro de una valla no es una entrada, y MODIFIED conserva el separador.
func TestComposeEntriesKeepsFencesAndSeparators(t *testing.T) {
	canonical := "# Flujos: agenda\n\n### Alta\n\n```text\n### no es una entrada\n```\n\n---\n\n### Baja\n\nFin.\n"
	got, err := ComposeEntries(canonical, "## MODIFIED Entries\n\n### Alta\n\nNuevo cuerpo.\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := "# Flujos: agenda\n\n### Alta\n\nNuevo cuerpo.\n\n---\n\n### Baja\n\nFin.\n"; got != want {
		t.Fatalf("composición:\n%q\nquiero:\n%q", got, want)
	}
	if n := len(ParseEntries(canonical)); n != 2 {
		t.Fatalf("la valla no aporta entradas: %d", n)
	}
}

func TestParseEntryDelta(t *testing.T) {
	d := ParseEntryDelta("## ADDED Entries\n\n### Sala\n\nX.\n\n## REMOVED Entries\n\n### Cita\n\n(Reason: y)\n\n## Notas\n")
	if len(d.Added) != 1 || d.Added[0].Name != "Sala" || d.Added[0].Line != 3 || len(d.Removed) != 1 || d.Removed[0].Name != "Cita" {
		t.Fatalf("delta = %+v", d)
	}
	if len(d.Unknown) != 1 || d.Unknown[0] != "## Notas" {
		t.Fatalf("secciones desconocidas = %v", d.Unknown)
	}
	if req := ParseEntryDelta("## ADDED Requirements\n\n### Requirement: R\n"); !req.Empty() {
		t.Fatalf("una delta de requisitos no aporta entradas: %+v", req)
	}
}

func TestRenderNewDocument(t *testing.T) {
	added := ParseEntryDelta("## ADDED Entries\n\n### Sala\n\nEspacio.\n\n### Box\n\nPuesto.\n").Added
	got := RenderNewDocument("Glosario: agenda", "el cambio SDD `c`", added)
	want := "# Glosario: agenda\n\nIntegrado desde el cambio SDD `c`.\n\n### Sala\n\nEspacio.\n\n### Box\n\nPuesto.\n"
	if got != want {
		t.Fatalf("documento:\n%q\nquiero:\n%q", got, want)
	}
	if again, err := ComposeEntries(got, "## ADDED Entries\n\n### Mostrador\n\nAtención.\n"); err != nil || !strings.HasSuffix(again, "### Box\n\nPuesto.\n### Mostrador\n\nAtención.\n") {
		t.Fatalf("el documento nuevo se puede componer: %q, %v", again, err)
	}
}
