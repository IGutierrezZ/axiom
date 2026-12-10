package workspace

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// sddLegacySources lee `sdd.legacy_sources`: una lista no vacía de textos no vacíos y sin
// repetir, cada uno un documento o una carpeta relativos al workspaceRoot con requisitos
// del legado aún no adoptados. Que existan y queden dentro del workspace lo comprueba quien
// los lee, al integrar (resuelve entradas con las mismas reglas de ruta que `adopt scan --source`, sin anclas; el legado se lee entero, sin tope de ficheros).
func sddLegacySources(line int, node *yaml.Node) ([]string, error) {
	node = resolveAlias(node)
	const usage = "debe ser una lista no vacía de rutas (documentos o carpetas relativos al workspaceRoot con los requisitos del legado aún no adoptados), por ejemplo [\"docs/requisitos.md\"]; si ya no queda legado por adoptar, retira la clave"
	if node == nil || node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		return nil, fmt.Errorf("sdd.legacy_sources (línea %d) %s", line, usage)
	}
	sources := make([]string, 0, len(node.Content))
	seen := map[string]bool{}
	for _, item := range node.Content {
		item = resolveAlias(item)
		if isNull(item) || item.Kind != yaml.ScalarNode || item.Tag != "!!str" || strings.TrimSpace(item.Value) == "" {
			return nil, fmt.Errorf("sdd.legacy_sources (línea %d): cada elemento %s", item.Line, usage)
		}
		if seen[item.Value] {
			return nil, fmt.Errorf("sdd.legacy_sources (línea %d): la ruta %q está repetida; deja una sola", item.Line, item.Value)
		}
		seen[item.Value] = true
		sources = append(sources, item.Value)
	}
	return sources, nil
}
