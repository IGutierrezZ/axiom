package settings

import (
	"reflect"
	"strings"
	"testing"
)

// idPatternEntry devuelve la entrada `sdd.id_pattern` del catálogo del proyecto.
func idPatternEntry(t *testing.T, p project) Entry {
	t.Helper()
	snap, err := Read(p.path)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range snap.Entries {
		if e.Key == "sdd.id_pattern" {
			return e
		}
	}
	t.Fatal("falta la entrada sdd.id_pattern")
	return Entry{}
}

// H-15: Ajustes muestra y edita `sdd.id_pattern` como lista de plantillas (una por línea),
// también cuando está declarado como texto.
func TestIDPatternIsAListOfTemplates(t *testing.T) {
	p := newProject(t, monoDoc+"sdd:\n  id_pattern: \"RF-<DOM>-<NN>\"\n")
	entry := idPatternEntry(t, p)
	if entry.Type != TypeStringList || !reflect.DeepEqual(entry.Value, []string{"RF-<DOM>-<NN>"}) {
		t.Fatalf("un texto se muestra como lista de una: tipo %s, valor %#v", entry.Type, entry.Value)
	}

	if _, err := p.write(t, Patch{"sdd.id_pattern": []string{"RF-<DOM>-<NNN>", "RF-<n>-<NN>"}}); err != nil {
		t.Fatal(err)
	}
	if got := string(p.bytes(t)); !strings.Contains(got, "id_pattern:\n    - \"RF-<DOM>-<NNN>\"\n    - \"RF-<n>-<NN>\"\n") {
		t.Fatalf("la lista se escribe como secuencia:\n%s", got)
	}
	if entry := idPatternEntry(t, p); !reflect.DeepEqual(entry.Value, []string{"RF-<DOM>-<NNN>", "RF-<n>-<NN>"}) {
		t.Fatalf("valor leído = %#v", entry.Value)
	}

	// Una sola plantilla vuelve a la forma de texto.
	if _, err := p.write(t, Patch{"sdd.id_pattern": []string{"HU-<NNN>"}}); err != nil {
		t.Fatal(err)
	}
	if got := string(p.bytes(t)); !strings.Contains(got, "id_pattern: \"HU-<NNN>\"\n") {
		t.Fatalf("una plantilla se escribe como texto:\n%s", got)
	}
	// Un texto sigue admitiéndose en el parche.
	if _, err := p.write(t, Patch{"sdd.id_pattern": "RF-<m>"}); err != nil {
		t.Fatal(err)
	}
	if got := string(p.bytes(t)); !strings.Contains(got, "id_pattern: \"RF-<m>\"\n") {
		t.Fatalf("el texto se escribe tal cual:\n%s", got)
	}
	// La validación del motor sigue rechazando una plantilla repetida o inválida.
	p.rejects(t, Patch{"sdd.id_pattern": []string{"RF-<m>", "RF-<m>"}}, CodeValidationFailed)
	p.rejects(t, Patch{"sdd.id_pattern": []string{"RF-<m>", "sin-marcadores"}}, CodeValidationFailed)
}

// H-24: Ajustes edita `sdd.legacy_sources` como lista de rutas.
func TestLegacySourcesIsAnEditableList(t *testing.T) {
	p := newProject(t, monoDoc)
	if _, err := p.write(t, Patch{"sdd.legacy_sources": []string{"docs/requisitos.md", "legado/"}}); err != nil {
		t.Fatal(err)
	}
	if got := string(p.bytes(t)); !strings.Contains(got, "legacy_sources:\n    - \"docs/requisitos.md\"\n    - \"legado/\"\n") {
		t.Fatalf("la lista se escribe como secuencia:\n%s", got)
	}
	p.rejects(t, Patch{"sdd.legacy_sources": []string{"docs/a.md", "docs/a.md"}}, CodeValidationFailed)
}
