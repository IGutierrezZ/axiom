package openspecdoc

import "strings"

// RenderNewSpec escribe la especificación de una capacidad que aún no existe a partir
// de los requisitos ADDED de una delta: el título, el propósito con el documento ODD
// de origen y los bloques, en su orden, separados por una línea en blanco. El
// resultado se puede componer después con Compose.
func RenderNewSpec(capability, origin string, added []Requirement) string {
	var b strings.Builder
	b.WriteString("# Especificación: " + capability + "\n\n")
	b.WriteString("## Propósito\n\n")
	b.WriteString("Integrada desde el documento ODD `" + origin + "`.\n\n")
	b.WriteString("## Requirements\n")
	for _, r := range added {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(strings.ReplaceAll(r.Body, "\r\n", "\n"), " \t\n"))
		b.WriteString("\n")
	}
	return b.String()
}

// RenderNewDocument escribe un documento de spec tipado que aún no existe (H-95) a partir
// de las entradas ADDED de una delta: el encabezado `# <title>`, una línea con el origen y
// las entradas, en su orden, separadas por una línea en blanco. El resultado se puede
// componer después con ComposeEntries. Todo el documento usa el final de línea de sus
// entradas (LineEnding de sus cuerpos: CRLF si el primer salto de línea de la primera
// entrada con alguno es CRLF; LF en otro caso).
func RenderNewDocument(title, origin string, added []Requirement) string {
	bodies := make([]string, len(added))
	for i, r := range added {
		bodies[i] = r.Body
	}
	var b strings.Builder
	b.WriteString("# " + title + "\n\n")
	b.WriteString("Integrado desde " + origin + ".\n")
	for _, r := range added {
		b.WriteString("\n")
		b.WriteString(strings.TrimRight(strings.ReplaceAll(r.Body, "\r\n", "\n"), " \t\n"))
		b.WriteString("\n")
	}
	return WithLineEnding(b.String(), LineEnding(bodies...))
}
