package adotest

import (
	"html"
	"regexp"
	"strings"
)

var (
	htmlComment   = regexp.MustCompile(`(?s)<!--.*?-->`)
	htmlAttribute = regexp.MustCompile(`(?i)\s+(?:id|class|data-[a-z0-9_-]+)\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	htmlTag       = regexp.MustCompile(`<[^>]*>`)
	// lineBreakBetweenTags es el espacio en blanco con algún salto de línea entre dos etiquetas: el
	// que deja un HTML escrito con una etiqueta por línea.
	lineBreakBetweenTags = regexp.MustCompile(`>[ \t\r\f]*\n\s*<`)
	textEscaper          = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", " ", "&nbsp;")
)

// sanitizeHTML imita el saneado y la normalización que Azure DevOps aplica a los campos HTML al
// guardarlos (H-53, H-66):
//   - quita los comentarios y los atributos id, class y data-*: un delimitador que dependa de ellos no
//     sobrevive; el texto visible y las etiquetas sin atributos, sí;
//   - quita el espacio en blanco con saltos de línea entre etiquetas;
//   - reescribe las referencias de carácter del texto como lo hace un serializador de DOM: solo
//     escapa «&», «<», «>» y el espacio duro, así que «&#39;» se guarda como «'» y «&#34;» como «"».
//
// Lo que guarda, por tanto, no es byte a byte lo que se envió aunque el contenido sea el mismo.
func sanitizeHTML(value any) any {
	s, ok := value.(string)
	if !ok {
		return value
	}
	s = htmlAttribute.ReplaceAllString(htmlComment.ReplaceAllString(s, ""), "")
	s = lineBreakBetweenTags.ReplaceAllString(s, "><")
	return reencodeText(s)
}

// reencodeText reescribe el texto que queda fuera de las etiquetas: decodifica sus referencias de
// carácter y vuelve a escapar solo lo imprescindible. Las etiquetas no se tocan.
func reencodeText(s string) string {
	var b strings.Builder
	last := 0
	for _, loc := range htmlTag.FindAllStringIndex(s, -1) {
		b.WriteString(textEscaper.Replace(html.UnescapeString(s[last:loc[0]])))
		b.WriteString(s[loc[0]:loc[1]])
		last = loc[1]
	}
	b.WriteString(textEscaper.Replace(html.UnescapeString(s[last:])))
	return b.String()
}
