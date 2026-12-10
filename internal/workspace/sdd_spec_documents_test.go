package workspace

import (
	"reflect"
	"testing"
)

// H-95: `sdd.spec_documents` es una lista no vacía, sin repetir, de tipos de la lista cerrada.
func TestDecodeSDDSpecDocuments(t *testing.T) {
	got, err := decodeSDD(sddNode(t, "sdd:\n  spec_documents: [glosario, modelo-datos]\n"))
	if err != nil || got == nil || !reflect.DeepEqual(got.SpecDocuments, []string{"glosario", "modelo-datos"}) {
		t.Fatalf("decodeSDD = %+v, %v", got, err)
	}
	if got, err := decodeSDD(sddNode(t, "sdd:\n  iso: true\n")); err != nil || got.SpecDocuments != nil {
		t.Fatalf("sin la clave no hay documentos tipados: %+v, %v", got, err)
	}
	invalid := []struct {
		name, source string
		wants        []string
	}{
		{"texto", "sdd:\n  spec_documents: glosario\n", []string{"sdd.spec_documents (línea 2)", "lista no vacía", "glosario, modelo-datos, flujos, interfaz, integraciones, seguridad"}},
		{"lista vacía", "sdd:\n  spec_documents: []\n", []string{"sdd.spec_documents (línea 2)", "lista no vacía"}},
		{"desconocido", "sdd:\n  spec_documents:\n    - glosario\n    - casos-de-uso\n", []string{"sdd.spec_documents (línea 4)", `"casos-de-uso"`, "glosario, modelo-datos, flujos, interfaz, integraciones, seguridad"}},
		{"elemento mapa", "sdd:\n  spec_documents:\n    - {a: b}\n", []string{"sdd.spec_documents (línea 3)"}},
		{"repetido", "sdd:\n  spec_documents: [glosario, glosario]\n", []string{"sdd.spec_documents (línea 2)", `"glosario"`, "repetido"}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			got, err := decodeSDD(sddNode(t, tc.source))
			if got != nil {
				t.Errorf("un bloque inválido no devuelve configuración: %+v", got)
			}
			wantErrorContains(t, err, tc.wants...)
		})
	}
}

// La lista cerrada tiene los seis tipos del diseño, en su orden y con su título.
func TestSpecDocumentTypes(t *testing.T) {
	var names, titles []string
	for _, d := range SpecDocumentTypes() {
		names = append(names, d.Name)
		titles = append(titles, d.Title)
	}
	if want := []string{"glosario", "modelo-datos", "flujos", "interfaz", "integraciones", "seguridad"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("tipos = %v, quiero %v", names, want)
	}
	if want := []string{"Glosario", "Modelo de datos", "Flujos de negocio", "Interfaz de usuario", "Integraciones", "Seguridad"}; !reflect.DeepEqual(titles, want) {
		t.Fatalf("títulos = %v, quiero %v", titles, want)
	}
}
