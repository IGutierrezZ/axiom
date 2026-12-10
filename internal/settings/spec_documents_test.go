package settings

import (
	"strings"
	"testing"
)

// H-95: Ajustes edita `sdd.spec_documents` como lista y el motor rechaza un tipo fuera de
// la lista cerrada.
func TestSpecDocumentsIsAnEditableList(t *testing.T) {
	p := newProject(t, monoDoc)
	if _, err := p.write(t, Patch{"sdd.spec_documents": []string{"glosario", "modelo-datos"}}); err != nil {
		t.Fatal(err)
	}
	if got := string(p.bytes(t)); !strings.Contains(got, "spec_documents:\n    - \"glosario\"\n    - \"modelo-datos\"\n") {
		t.Fatalf("la lista se escribe como secuencia:\n%s", got)
	}
	p.rejects(t, Patch{"sdd.spec_documents": []string{"casos-de-uso"}}, CodeValidationFailed)
	p.rejects(t, Patch{"sdd.spec_documents": []string{"glosario", "glosario"}}, CodeValidationFailed)
}
