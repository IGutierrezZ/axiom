package reqid

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// listCache memoriza los patrones compuestos por su lista de plantillas, de modo que dos
// ParseList iguales dan valores Pattern iguales. Lo protege cacheMu.
var listCache = map[string]*compiled{}

// ParseList compila una lista de plantillas en un único patrón compuesto (`sdd.id_pattern`
// con varias series vivas). La primera es la canónica: es la que devuelven Template,
// Compact y SeriesCompact y la que siguen los identificadores nuevos (los provisionales y
// las series nuevas). Un identificador es válido si encaja con cualquiera; la primera que
// encaja fija su serie y su número. Una lista de una plantilla es Parse de esa plantilla.
// Rechaza la lista vacía, una plantilla inválida (*TemplateError) y una repetida.
func ParseList(templates []string) (Pattern, error) {
	if len(templates) == 0 {
		return Pattern{}, errors.New("la lista de plantillas está vacía")
	}
	if len(templates) == 1 {
		return Parse(templates[0])
	}
	alts := make([]*compiled, 0, len(templates))
	seen := map[string]bool{}
	for _, template := range templates {
		if seen[template] {
			return Pattern{}, fmt.Errorf("la plantilla %q está repetida en la lista", template)
		}
		seen[template] = true
		p, err := Parse(template)
		if err != nil {
			return Pattern{}, err
		}
		alts = append(alts, p.get())
	}
	key := strings.Join(templates, "\x00")
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if c, ok := listCache[key]; ok {
		return Pattern{c: c}, nil
	}
	c := *alts[0]
	c.alts = alts
	listCache[key] = &c
	return Pattern{c: &c}, nil
}

// Templates devuelve las plantillas del patrón en orden, la canónica primero; una sola en
// un patrón que no es compuesto.
func (p Pattern) Templates() []string {
	alts := p.get().alternatives()
	out := make([]string, len(alts))
	for i, c := range alts {
		out[i] = c.template
	}
	return out
}

// alternatives devuelve las plantillas con las que se reconoce un identificador.
func (c *compiled) alternatives() []*compiled {
	if c.alts == nil {
		return []*compiled{c}
	}
	return c.alts
}

// inSeries dice si id es válido y pertenece a la serie s.
func (p Pattern) inSeries(id string, s Series) bool {
	got, ok := p.Series(id)
	return ok && got == s
}

// candidates devuelve los candidatos del texto en orden de aparición. En un patrón
// compuesto reúne los de todas las plantillas: en una misma posición gana el válido y, si
// no, el más largo; un candidato dentro de otro ya tomado no cuenta.
func (p Pattern) candidates(text string) []string {
	alts := p.get().alternatives()
	if len(alts) == 1 {
		return alts[0].candidate.FindAllString(text, -1)
	}
	type hit struct {
		end   int
		valid bool
	}
	best := map[int]hit{}
	for _, c := range alts {
		for _, m := range c.candidate.FindAllStringIndex(text, -1) {
			valid := p.Valid(text[m[0]:m[1]])
			h, seen := best[m[0]]
			if !seen || (valid && !h.valid) || (valid == h.valid && m[1] > h.end) {
				best[m[0]] = hit{end: m[1], valid: valid}
			}
		}
	}
	starts := make([]int, 0, len(best))
	for start := range best {
		starts = append(starts, start)
	}
	sort.Ints(starts)
	var out []string
	taken := -1
	for _, start := range starts {
		if start < taken {
			continue
		}
		out = append(out, text[start:best[start].end])
		taken = best[start].end
	}
	return out
}
