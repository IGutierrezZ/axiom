package openspecdoc

import "strings"

// LineEnding devuelve el final de línea de los textos, en el orden dado: el del primer salto
// de línea del primer texto que lo tenga, `\r\n` si ese salto es CRLF y `\n` en otro caso, también
// si ningún texto tiene saltos. Es la única regla de final de línea de los documentos de spec
// (H-226): un documento mezclado se escribe con el de su primer salto, determinista y sin
// recuentos, y un documento sin saltos (vacío) deja decidir al siguiente texto.
func LineEnding(texts ...string) string {
	for _, text := range texts {
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			if i > 0 && text[i-1] == '\r' {
				return "\r\n"
			}
			return "\n"
		}
	}
	return "\n"
}

// WithLineEnding devuelve el texto con todos sus saltos de línea en eol (`\n` o `\r\n`). No
// toca nada más: ni el BOM ni un `\r` que no sea parte de un `\r\n`.
func WithLineEnding(text, eol string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if eol == "\r\n" {
		return strings.ReplaceAll(text, "\n", "\r\n")
	}
	return text
}
