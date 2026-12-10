package adoption

import (
	"path"
	"strings"
	"unicode"
)

// KindRequirement es el tipo propuesto para una unidad que se migra a un requisito de
// `spec.md`; el resto de tipos son los documentos de spec tipados (workspace.SpecDocumentTypes).
const KindRequirement = "requisito"

// kindKeywords son las palabras clave de cada tipo de documento tipado, en el orden en que
// se evalúan. `integraciones` va antes que `interfaz` para que «Interfaces externas» no se
// lea como interfaz de usuario. Las claves ya vienen normalizadas (normalizeKindText).
var kindKeywords = []struct {
	kind  string
	words []string
}{
	{"modelo-datos", []string{"modelo de datos", "modelo datos", "data model", "diccionario de datos", "entidad", "entidades", "esquema de datos", "base de datos", "tablas"}},
	{"integraciones", []string{"integracion", "integraciones", "interfaces externas", "sistemas externos", "servicios externos", "api", "apis", "web service", "web services", "interoperabilidad"}},
	{"glosario", []string{"glosario", "glossary", "terminologia", "terminos", "definiciones", "acronimos", "abreviaturas"}},
	{"interfaz", []string{"interfaz", "interfaces", "pantalla", "pantallas", "ui", "mockup", "mockups", "prototipo", "prototipos", "wireframe", "wireframes"}},
	{"flujos", []string{"flujo", "flujos", "proceso de negocio", "procesos de negocio", "workflow", "circuito", "circuitos"}},
	{"seguridad", []string{"seguridad", "security", "permisos", "autenticacion", "autorizacion", "control de acceso", "privacidad"}},
}

// ProposeKinds rellena Unit.Kind con el tipo de destino propuesto para cada unidad de un
// documento llamado fileName. Es solo una propuesta: `adopt check` no la impone. Orden de
// decisión: `requisito` si el título lleva un identificador ajeno; el tipo de las palabras
// clave del título; el de las del nombre del fichero; `requisito` si la sección lleva un
// identificador ajeno; vacío.
func ProposeKinds(units []Unit, fileName string) {
	fileText := normalizeKindText(strings.TrimSuffix(fileName, path.Ext(fileName)))
	fileKind := matchKind(fileText)
	for i := range units {
		u := &units[i]
		switch {
		case len(foreignIDs(u.Title)) > 0:
			u.Kind = KindRequirement
		case matchKind(normalizeKindText(u.Title)) != "":
			u.Kind = matchKind(normalizeKindText(u.Title))
		case fileKind != "":
			u.Kind = fileKind
		case len(u.ForeignIDs) > 0:
			u.Kind = KindRequirement
		default:
			u.Kind = ""
		}
	}
}

// matchKind devuelve el primer tipo cuya palabra clave aparece, como palabra completa, en
// el texto ya normalizado; vacío si ninguno.
func matchKind(normalized string) string {
	for _, group := range kindKeywords {
		for _, word := range group.words {
			if strings.Contains(normalized, " "+word+" ") {
				return group.kind
			}
		}
	}
	return ""
}

// normalizeKindText pasa a minúsculas, quita las tildes y convierte en espacio todo lo que
// no es letra ni dígito; el resultado va entre espacios para comparar por palabras completas.
func normalizeKindText(text string) string {
	var b strings.Builder
	b.WriteByte(' ')
	space := true
	for _, r := range strings.ToLower(text) {
		switch r {
		case 'á':
			r = 'a'
		case 'é':
			r = 'e'
		case 'í':
			r = 'i'
		case 'ó':
			r = 'o'
		case 'ú', 'ü':
			r = 'u'
		case 'ñ':
			r = 'n'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
			continue
		}
		if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	if !space {
		b.WriteByte(' ')
	}
	return b.String()
}
