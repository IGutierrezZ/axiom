package azuredevops

import (
	"html"
	"regexp"
	"strings"
)

var (
	htmlCommentRE = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlTagRE     = regexp.MustCompile(`<[^>]*>`)
	htmlTagNameRE = regexp.MustCompile(`^<\s*(/?)\s*([a-zA-Z][a-zA-Z0-9]*)`)
)

// sameHTMLContent dice si dos valores de un campo HTML tienen el mismo contenido (H-66). Azure DevOps
// normaliza el HTML al guardarlo (quita comentarios, atributos y el espacio entre etiquetas, reescribe
// las referencias de carácter y el editor web envuelve en div), así que lo guardado no coincide byte a
// byte con lo enviado aunque el contenido sea el mismo. Se comparan la secuencia de etiquetas, sin
// atributos ni envoltorios div o span, y el texto, decodificado y con el espacio en blanco colapsado.
func sameHTMLContent(a, b string) bool {
	return htmlContent(a) == htmlContent(b)
}

// htmlContent devuelve la forma comparable de s: una pieza por línea, cada etiqueta como «<nombre>» o
// «</nombre>» en minúsculas y cada texto no vacío ya normalizado.
func htmlContent(s string) string {
	s = htmlCommentRE.ReplaceAllString(s, "")
	var pieces []string
	addText := func(text string) {
		text = strings.ReplaceAll(html.UnescapeString(text), " ", " ")
		if fields := strings.Fields(text); len(fields) > 0 {
			pieces = append(pieces, strings.Join(fields, " "))
		}
	}
	last := 0
	for _, loc := range htmlTagRE.FindAllStringIndex(s, -1) {
		addText(s[last:loc[0]])
		last = loc[1]
		m := htmlTagNameRE.FindStringSubmatch(s[loc[0]:loc[1]])
		if m == nil {
			continue
		}
		name := strings.ToLower(m[2])
		if name == "div" || name == "span" {
			continue
		}
		pieces = append(pieces, "<"+m[1]+name+">")
	}
	addText(s[last:])
	return strings.Join(pieces, "\n")
}
