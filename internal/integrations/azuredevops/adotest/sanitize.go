package adotest

import "regexp"

var (
	htmlComment   = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlAttribute = regexp.MustCompile(`(?i)\s+(?:id|class|data-[a-z0-9_-]+)\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
)

// sanitizeHTML imita el saneado que Azure DevOps aplica a los campos HTML al guardarlos (H-53): quita
// los comentarios y los atributos id, class y data-*. Un delimitador que dependa de ellos no
// sobrevive; el texto visible y las etiquetas sin atributos, sí.
func sanitizeHTML(value any) any {
	s, ok := value.(string)
	if !ok {
		return value
	}
	return htmlAttribute.ReplaceAllString(htmlComment.ReplaceAllString(s, ""), "")
}
