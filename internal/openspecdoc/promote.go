package openspecdoc

import (
	"regexp"
	"sort"
	"strings"
)

// openSpecTitleLine es un encabezado de primer nivel.
var openSpecTitleLine = regexp.MustCompile(`(?m)^#[ \t]+\S[^\n]*$`)

// openSpecDeltaTitle reconoce el título de una delta: `# Delta para <X>` (también `for`,
// `de` y `del`), `# Delta: <X>` y `# Delta` a secas. El grupo 1 es <X>, vacío en el último.
var openSpecDeltaTitle = regexp.MustCompile(`(?i)^#[ \t]+delta(?:(?:[ \t]+(?:para|for|del|de)[ \t]+|[ \t]*:[ \t]*)(\S.*?))?[ \t]*$`)

// PromoteNewSpec devuelve la spec viva de una capacidad nueva, que aún no tiene spec viva, a
// partir de su fichero del cambio (H-148). Una spec completa (sin secciones de delta) se
// devuelve tal cual. Una delta con solo `## ADDED Requirements`, la forma que exige la
// adopción, se promueve a spec completa: el título `# Delta para <X>` (o `for`, `de`, `del`,
// `Delta: <X>`) pasa a `# <X>`, un `# Delta` a secas pasa a `# <capability>` y cada
// encabezado `## ADDED Requirements` pasa a `## Requirements`. El resto del texto, requisitos
// incluidos, no cambia, y lo que está dentro de un bloque de código tampoco. Una delta con
// MODIFIED, REMOVED o RENAMED se devuelve tal cual: el archivado la rechaza antes.
func PromoteNewSpec(text, capability string) string {
	fences := fencedRanges(text)
	var added [][]int
	for _, m := range openSpecDeltaSectionHeading.FindAllStringSubmatchIndex(text, -1) {
		if insideAnyRange(fences, m[0]) {
			continue
		}
		if text[m[2]:m[3]] != "ADDED" {
			return text
		}
		added = append(added, m)
	}
	if len(added) == 0 {
		return text
	}

	type replacement struct {
		start, end int
		with       string
	}
	var edits []replacement
	for _, m := range openSpecTitleLine.FindAllStringIndex(text, -1) {
		if insideAnyRange(fences, m[0]) {
			continue
		}
		line := strings.TrimSuffix(text[m[0]:m[1]], "\r")
		if title := openSpecDeltaTitle.FindStringSubmatch(line); title != nil {
			name := strings.TrimSpace(title[1])
			if name == "" {
				name = capability
			}
			edits = append(edits, replacement{m[0], m[0] + len(line), "# " + name})
		}
		break // solo el primer título del documento
	}
	for _, m := range added {
		end := m[1]
		if end > m[0] && text[end-1] == '\r' {
			end--
		}
		edits = append(edits, replacement{m[0], end, "## Requirements"})
	}

	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var b strings.Builder
	last := 0
	for _, e := range edits {
		b.WriteString(text[last:e.start])
		b.WriteString(e.with)
		last = e.end
	}
	b.WriteString(text[last:])
	return b.String()
}
