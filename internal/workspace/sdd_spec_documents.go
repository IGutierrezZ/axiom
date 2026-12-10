package workspace

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// SpecDocumentType es un tipo de documento de spec tipado (H-95): un fichero
// `openspec/specs/<dominio>/<Name>.md` junto a `spec.md`, con entradas `### <Título>`.
type SpecDocumentType struct {
	// Name es el tipo tal como se declara en `sdd.spec_documents` y el nombre del fichero.
	Name string
	// Title es el título legible con el que se encabeza un documento nuevo.
	Title string
}

// SpecDocumentTypes devuelve la lista cerrada de tipos de documento de spec, en el orden
// del diseño, en una copia nueva por llamada.
func SpecDocumentTypes() []SpecDocumentType {
	return []SpecDocumentType{
		{Name: "glosario", Title: "Glosario"},
		{Name: "modelo-datos", Title: "Modelo de datos"},
		{Name: "flujos", Title: "Flujos de negocio"},
		{Name: "interfaz", Title: "Interfaz de usuario"},
		{Name: "integraciones", Title: "Integraciones"},
		{Name: "seguridad", Title: "Seguridad"},
	}
}

// LookupSpecDocumentType devuelve el tipo de la lista cerrada con ese nombre.
func LookupSpecDocumentType(name string) (SpecDocumentType, bool) {
	for _, d := range SpecDocumentTypes() {
		if d.Name == name {
			return d, true
		}
	}
	return SpecDocumentType{}, false
}

func specDocumentNames() string {
	names := make([]string, 0, len(SpecDocumentTypes()))
	for _, d := range SpecDocumentTypes() {
		names = append(names, d.Name)
	}
	return strings.Join(names, ", ")
}

// sddSpecDocuments lee `sdd.spec_documents`: una lista no vacía, sin repetir, de tipos de
// la lista cerrada (SpecDocumentTypes).
func sddSpecDocuments(line int, node *yaml.Node) ([]string, error) {
	node = resolveAlias(node)
	usage := "debe ser una lista no vacía de tipos de documento de spec, de entre " + specDocumentNames() + "; si el proyecto no usa documentos tipados, retira la clave"
	if node == nil || node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		return nil, fmt.Errorf("sdd.spec_documents (línea %d) %s", line, usage)
	}
	types := make([]string, 0, len(node.Content))
	seen := map[string]bool{}
	for _, item := range node.Content {
		item = resolveAlias(item)
		if isNull(item) || item.Kind != yaml.ScalarNode || item.Tag != "!!str" {
			return nil, fmt.Errorf("sdd.spec_documents (línea %d): cada elemento %s", item.Line, usage)
		}
		if _, ok := LookupSpecDocumentType(item.Value); !ok {
			return nil, fmt.Errorf("sdd.spec_documents (línea %d): el tipo %q no es válido; usa uno de %s", item.Line, item.Value, specDocumentNames())
		}
		if seen[item.Value] {
			return nil, fmt.Errorf("sdd.spec_documents (línea %d): el tipo %q está repetido; deja uno solo", item.Line, item.Value)
		}
		seen[item.Value] = true
		types = append(types, item.Value)
	}
	return types, nil
}
