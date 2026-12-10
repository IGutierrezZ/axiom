package workspace

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// SDDConfig es el bloque `sdd:` de axiom.yaml (RF-ISO-01 y RF-RID-01).
type SDDConfig struct {
	ISO bool
	// IDPattern es la plantilla de identificadores de requisito declarada en
	// `sdd.id_pattern`, ya compilada (compuesta si se declara una lista, con la primera
	// como canónica); nil si no se declara (rige el defecto).
	IDPattern *reqid.Pattern
	// ExplainerHTML es lo declarado en `sdd.explainer_html`; vacío si la clave no
	// está (rige ask).
	ExplainerHTML ExplainerHTMLMode
	// LegacySources son los documentos o carpetas de `sdd.legacy_sources` (relativos al
	// workspaceRoot, tal cual) con requisitos del legado aún no adoptados, cuyos
	// identificadores ocupan números al integrar; nil si no se declaran.
	LegacySources []string
	// SpecDocuments son los tipos de documento de spec tipado activados en
	// `sdd.spec_documents` (H-95), de la lista cerrada SpecDocumentTypes; nil si no se declaran.
	SpecDocuments []string
}

// ExplainerHTMLMode es `sdd.explainer_html`: si los cambios SDD del proyecto
// generan el HTML explicativo de la spec y del diseño.
type ExplainerHTMLMode string

const (
	ExplainerHTMLAsk    ExplainerHTMLMode = "ask"    // defecto: se pregunta una vez por cambio
	ExplainerHTMLAlways ExplainerHTMLMode = "always" // se sella yes sin preguntar
	ExplainerHTMLNever  ExplainerHTMLMode = "never"  // se sella no sin preguntar
)

// sddKeys es la lista cerrada de claves del bloque `sdd:`.
var sddKeys = []string{"iso", "id_pattern", "explainer_html", "legacy_sources", "spec_documents"}

// idPatternExample es la plantilla de ejemplo que citan los mensajes de error de
// `sdd.id_pattern`.
const idPatternExample = "RF-<DOM>-<NN>"

// ErrISOWorkflowContradiction identifica la declaración contradictoria de
// RF-ISO-01: `sdd.iso: true` junto a `workflow.lane: odd`. errors.Is lo reconoce
// dentro de Declarations.SDDErr.
var ErrISOWorkflowContradiction = errors.New("sdd.iso: true es incompatible con workflow.lane: odd")

// decodeSDD decodifica y valida el bloque `sdd:`. Rechaza un nodo que no es un
// mapeo (incluido el nulo), las claves fuera de sddKeys o repetidas, un `iso`
// que no sea un escalar booleano (`true` o `false` sin comillas) y un `id_pattern`
// que no sea un texto no vacío o una lista no vacía de ellos que compilen como plantillas
// (reqid.Parse, reqid.ParseList).
func decodeSDD(node *yaml.Node) (*SDDConfig, error) {
	node = resolveAlias(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil, errors.New("el bloque 'sdd' debe ser un mapeo con las claves opcionales 'iso' (true o false), 'id_pattern' (una plantilla de texto o una lista de ellas), 'explainer_html' (ask, always o never), 'legacy_sources' (una lista de rutas) y 'spec_documents' (una lista de tipos de documento de spec); para no declararlo, elimina el bloque")
	}

	errs := unknownKeys(node, "sdd", sddKeys)
	config := &SDDConfig{}
	seen := map[string]bool{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		if !containsString(sddKeys, key.Value) {
			continue // ya reportada por unknownKeys
		}
		if seen[key.Value] {
			errs = append(errs, fmt.Errorf("clave duplicada '%s' en 'sdd' (línea %d)", key.Value, key.Line))
			continue
		}
		seen[key.Value] = true

		if key.Value == "id_pattern" {
			pattern, err := sddPattern(key.Line, node.Content[i+1])
			if err != nil {
				errs = append(errs, err)
				continue
			}
			config.IDPattern = &pattern
			continue
		}

		if key.Value == "explainer_html" {
			mode, err := sddExplainerHTML(key.Line, node.Content[i+1])
			if err != nil {
				errs = append(errs, err)
				continue
			}
			config.ExplainerHTML = mode
			continue
		}

		if key.Value == "legacy_sources" {
			sources, err := sddLegacySources(key.Line, node.Content[i+1])
			if err != nil {
				errs = append(errs, err)
				continue
			}
			config.LegacySources = sources
			continue
		}

		if key.Value == "spec_documents" {
			types, err := sddSpecDocuments(key.Line, node.Content[i+1])
			if err != nil {
				errs = append(errs, err)
				continue
			}
			config.SpecDocuments = types
			continue
		}

		value, err := sddBool("sdd."+key.Value, node.Content[i+1])
		if err != nil {
			errs = append(errs, err)
			continue
		}
		config.ISO = value
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return config, nil
}

// sddPattern lee `sdd.id_pattern`: un escalar de texto no vacío que compila con
// reqid.Parse, o una lista no vacía de ellos sin repetidos, que compila con
// reqid.ParseList (la primera es la canónica). El error de plantilla cita la línea del
// elemento, el valor, el motivo, un ejemplo válido y cómo volver al patrón por defecto.
func sddPattern(line int, node *yaml.Node) (reqid.Pattern, error) {
	node = resolveAlias(node)
	if node != nil && node.Kind == yaml.SequenceNode {
		return sddPatternList(line, node)
	}
	template, err := sddTemplate(line, node)
	if err != nil {
		return reqid.Pattern{}, err
	}
	return reqid.Parse(template)
}

// sddPatternList lee la forma de lista de `sdd.id_pattern`.
func sddPatternList(line int, node *yaml.Node) (reqid.Pattern, error) {
	if len(node.Content) == 0 {
		return reqid.Pattern{}, fmt.Errorf("sdd.id_pattern (línea %d) es una lista vacía: declara al menos una plantilla, por ejemplo %q, o retira la clave para el patrón por defecto (%s)", line, idPatternExample, reqid.Default().Template())
	}
	templates := make([]string, 0, len(node.Content))
	seen := map[string]bool{}
	for _, item := range node.Content {
		template, err := sddTemplate(item.Line, item)
		if err != nil {
			return reqid.Pattern{}, err
		}
		if seen[template] {
			return reqid.Pattern{}, fmt.Errorf("sdd.id_pattern (línea %d): la plantilla %q está repetida en la lista; deja una sola", item.Line, template)
		}
		seen[template] = true
		templates = append(templates, template)
	}
	return reqid.ParseList(templates)
}

// sddTemplate valida una plantilla de `sdd.id_pattern` (el escalar o un elemento de la
// lista) y la devuelve tal cual.
func sddTemplate(line int, node *yaml.Node) (string, error) {
	node = resolveAlias(node)
	if isNull(node) || node.Kind != yaml.ScalarNode || node.Tag != "!!str" || strings.TrimSpace(node.Value) == "" {
		return "", fmt.Errorf("sdd.id_pattern (línea %d) debe ser un texto no vacío con la plantilla del identificador, o una lista de ellas con la canónica primero, por ejemplo %q; para el patrón por defecto (%s) retira la clave", line, idPatternExample, reqid.Default().Template())
	}
	if _, err := reqid.Parse(node.Value); err != nil {
		return "", fmt.Errorf("sdd.id_pattern (línea %d): %w; un ejemplo válido es %q; para el patrón por defecto (%s) retira la clave", line, err, idPatternExample, reqid.Default().Template())
	}
	return node.Value, nil
}

// ExplainerHTMLModes devuelve el vocabulario cerrado de `sdd.explainer_html`
// (ask, always y never), en una copia nueva por llamada.
func ExplainerHTMLModes() []ExplainerHTMLMode {
	return []ExplainerHTMLMode{ExplainerHTMLAsk, ExplainerHTMLAlways, ExplainerHTMLNever}
}

// sddExplainerHTML lee `sdd.explainer_html`: solo un escalar !!str con ask, always
// o never. El nulo, las listas, los mapeos y el booleano sin comillas se rechazan.
func sddExplainerHTML(line int, node *yaml.Node) (ExplainerHTMLMode, error) {
	node = resolveAlias(node)
	value := ""
	if node != nil && node.Kind == yaml.ScalarNode {
		value = node.Value
		if node.Tag == "!!str" {
			if mode := ExplainerHTMLMode(value); slices.Contains(ExplainerHTMLModes(), mode) {
				return mode, nil
			}
		}
	}
	return "", fmt.Errorf("sdd.explainer_html (línea %d): el valor %q no es válido: usa ask, always o never", line, value)
}

// sddBool lee un booleano estricto: solo el escalar con etiqueta !!bool, de modo
// que `"true"` entre comillas, el nulo, las listas y los mapeos se rechazan.
func sddBool(label string, node *yaml.Node) (bool, error) {
	node = resolveAlias(node)
	switch {
	case isNull(node):
		return false, fmt.Errorf("%s no puede ser un valor nulo: debe ser true o false", label)
	case node.Kind == yaml.SequenceNode:
		return false, fmt.Errorf("%s debe ser true o false, no una lista", label)
	case node.Kind != yaml.ScalarNode:
		return false, fmt.Errorf("%s debe ser true o false, no un mapeo", label)
	case node.Tag != "!!bool":
		return false, fmt.Errorf("%s: el valor '%s' no es válido: usa true o false, sin comillas", label, node.Value)
	}
	var value bool
	if err := node.Decode(&value); err != nil {
		return false, fmt.Errorf("%s: el valor '%s' no es válido: usa true o false", label, strings.TrimSpace(node.Value))
	}
	return value, nil
}

// checkISOWorkflow devuelve un error que envuelve ErrISOWorkflowContradiction
// solo con `sdd.iso` true y `workflow.lane` odd; con cualquier otra combinación,
// también sin alguno de los dos bloques, devuelve nil.
func checkISOWorkflow(sdd *SDDConfig, workflow *WorkflowConfig) error {
	if sdd == nil || !sdd.ISO || workflow == nil || workflow.Lane != WorkflowLaneODD {
		return nil
	}
	return fmt.Errorf("declaración contradictoria: sdd.iso es true y workflow.lane es odd, pero un proyecto ISO tramita todo el trabajo por el carril SDD; retira workflow.lane: odd (o fíjalo en sdd), o retira sdd.iso (o ponlo en false): %w", ErrISOWorkflowContradiction)
}
