package adoption

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// maxListedAnchors es el número de anclas válidas que lista el error de un ancla inexistente.
const maxListedAnchors = 20

// AnchorError dice que alguna ancla pedida no existe en el documento. Valid son todas las
// anclas H1–H3 del documento, en orden de documento; vacía si el documento no tiene
// encabezados.
type AnchorError struct {
	Missing []string
	Valid   []string
}

func (e *AnchorError) Error() string {
	missing := make([]string, len(e.Missing))
	for i, a := range e.Missing {
		missing[i] = "`#" + a + "`"
	}
	if len(e.Valid) == 0 {
		return fmt.Sprintf("el ancla %s no existe: el documento no tiene encabezados H1–H3 y no admite ancla", strings.Join(missing, ", "))
	}
	listed := e.Valid
	if len(listed) > maxListedAnchors {
		listed = listed[:maxListedAnchors]
	}
	valid := make([]string, len(listed))
	for i, a := range listed {
		valid[i] = "`#" + a + "`"
	}
	more := ""
	if len(e.Valid) > len(listed) {
		more = ", …"
	}
	return fmt.Sprintf("el ancla %s no existe; anclas válidas: %s%s (%d en total)", strings.Join(missing, ", "), strings.Join(valid, ", "), more, len(e.Valid))
}

// anchorError comprueba que cada ancla existe entre las unidades y, si falta alguna,
// devuelve el *AnchorError. Un documento sin encabezados (unidad de nivel 0) no tiene
// anclas válidas; PreambleAnchor solo es válida en un documento con preámbulo, y entonces
// encabeza la lista.
func anchorError(units []Unit, anchors []string) error {
	valid := make([]string, 0, len(units)+1)
	known := map[string]bool{}
	if _, ok := preambleMask(units); ok {
		valid = append(valid, PreambleAnchor)
		known[PreambleAnchor] = true
	}
	for _, u := range units {
		if u.level == 0 {
			continue
		}
		valid = append(valid, u.Anchor)
		known[u.Anchor] = true
	}
	var missing []string
	for _, a := range anchors {
		if !known[a] {
			missing = append(missing, a)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return &AnchorError{Missing: missing, Valid: valid}
}

// sectionEnd devuelve el índice (exclusivo) de la última unidad de la sección que abre
// units[i]: las siguientes hasta la primera de nivel igual o menor.
func sectionEnd(units []Unit, i int) int {
	end := i + 1
	for end < len(units) && units[end].level > units[i].level {
		end++
	}
	return end
}

// PreambleAnchor es el ancla reservada del preámbulo de un documento (H-134): las unidades
// que no caen en ninguna sección H2 (cada H1 y las H3 que cuelgan de una H1 antes de su
// primera H2), cuyo texto incluye además el anterior al primer encabezado. Ningún encabezado
// genera un ancla que empiece por `:`, porque Slug descarta la puntuación.
const PreambleAnchor = ":preambulo"

// preambleMask marca las unidades del preámbulo y dice si el documento lo tiene: alguna
// sección H2 y alguna unidad fuera de todas ellas. Sin H2 el documento entero es su área y
// no hay preámbulo que separar.
func preambleMask(units []Unit) ([]bool, bool) {
	mask := make([]bool, len(units))
	inH2, hasH2, found := false, false, false
	for i, u := range units {
		switch u.level {
		case 0:
			return nil, false
		case 1:
			inH2 = false
		case 2:
			inH2, hasH2 = true, true
		}
		if !inH2 {
			mask[i], found = true, true
		}
	}
	return mask, hasH2 && found
}

// lineSpan es un tramo de líneas de un documento (índice desde 0), con end exclusivo.
type lineSpan struct{ start, end int }

// sectionLineEnd devuelve la línea (exclusiva) en que termina la sección que abre units[i]:
// la del siguiente encabezado de nivel igual o menor, o el final del documento.
func sectionLineEnd(units []Unit, i, lines int) int {
	if next := sectionEnd(units, i); next < len(units) {
		return units[next].Line - 1
	}
	return lines
}

// preambleSpans devuelve los tramos de líneas que quedan fuera de toda sección H2: el texto
// del preámbulo, desde la primera línea del documento.
func preambleSpans(units []Unit, lines int) []lineSpan {
	var spans []lineSpan
	start := 0
	for i, u := range units {
		if u.level != 2 {
			continue
		}
		if u.Line-1 > start {
			spans = append(spans, lineSpan{start: start, end: u.Line - 1})
		}
		start = sectionLineEnd(units, i, lines)
	}
	if start < lines {
		spans = append(spans, lineSpan{start: start, end: lines})
	}
	return spans
}

// SectionUnits devuelve, en orden de documento y sin repetir, la unidad de cada ancla y las
// subsecciones que contiene: las unidades siguientes hasta la primera de nivel igual o
// menor. Los encabezados H4 o inferiores no son unidades y su texto pertenece a la sección
// que los contiene. PreambleAnchor selecciona las unidades del preámbulo. Una ancla inexistente
// da un *AnchorError.
func SectionUnits(units []Unit, anchors []string) ([]Unit, error) {
	if err := anchorError(units, anchors); err != nil {
		return nil, err
	}
	selected := make([]bool, len(units))
	for _, a := range anchors {
		if a == PreambleAnchor {
			mask, _ := preambleMask(units)
			for i, in := range mask {
				selected[i] = selected[i] || in
			}
			continue
		}
		for i, u := range units {
			if u.level != 0 && u.Anchor == a {
				for j := i; j < sectionEnd(units, i); j++ {
					selected[j] = true
				}
				break
			}
		}
	}
	out := make([]Unit, 0, len(units))
	for i, u := range units {
		if selected[i] {
			out = append(out, u)
		}
	}
	return out, nil
}

// SectionDigest devuelve el SHA-256 hexadecimal del texto de las secciones de anchors: cada
// una va desde la línea de su encabezado hasta la anterior al siguiente encabezado H1–H3 de
// nivel igual o menor (o hasta el final). Normaliza `\r\n` a `\n`, fusiona los rangos
// anidados o solapados y los toma en orden de documento, de modo que ni el orden de las
// anclas ni una sección anidada en otra cambian la huella. PreambleAnchor cubre las líneas
// fuera de toda sección H2, también las anteriores al primer encabezado. Una ancla
// inexistente da un *AnchorError.
func SectionDigest(text string, anchors []string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	units := Units(text, "")
	if err := anchorError(units, anchors); err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var spans []lineSpan
	for _, a := range anchors {
		if a == PreambleAnchor {
			spans = append(spans, preambleSpans(units, len(lines))...)
			continue
		}
		for i, u := range units {
			if u.level == 0 || u.Anchor != a {
				continue
			}
			spans = append(spans, lineSpan{start: u.Line - 1, end: sectionLineEnd(units, i, len(lines))})
			break
		}
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	h := sha256.New()
	covered := 0
	for _, sp := range spans {
		start := sp.start
		if start < covered {
			start = covered
		}
		for l := start; l < sp.end; l++ {
			h.Write([]byte(lines[l]))
			h.Write([]byte{'\n'})
		}
		if sp.end > covered {
			covered = sp.end
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// ScopeAnchors devuelve, ordenadas y sin repetir, las anclas que el alcance de un inventario
// (las entradas de `scan --source`) pide del documento rel. Una entrada `rel#<ancla>` aporta
// su ancla; si el alcance nombra el documento entero (`rel`), o no lo nombra con ancla,
// devuelve nil: el documento se toma entero.
func ScopeAnchors(scope []string, rel string) []string {
	var anchors []string
	seen := map[string]bool{}
	for _, entry := range scope {
		if entry == rel {
			return nil
		}
		anchor, ok := strings.CutPrefix(entry, rel+"#")
		if !ok || anchor == "" || seen[anchor] {
			continue
		}
		seen[anchor] = true
		anchors = append(anchors, anchor)
	}
	sort.Strings(anchors)
	return anchors
}
