package azuredevops

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
)

const (
	fieldDescription = "System.Description"

	// maxSummaryAttempts es el número de lecturas y escrituras del resumen ante conflictos de /rev.
	maxSummaryAttempts = 3
	// maxTagsPerItem y maxTagLength son los topes de Azure DevOps para las etiquetas de un work item.
	maxTagsPerItem = 100
	maxTagLength   = 400
)

// UpdateSummary implementa integrations.TaskTracker (D12): lee el work item, calcula la descripción y
// el conjunto de etiquetas y envía un único PATCH con test /rev solo con las operaciones necesarias.
// Sin diferencias no escribe. Ante un conflicto relee y repite hasta tres veces.
func (p *Plugin) UpdateSummary(ctx context.Context, req integrations.SummaryRequest) (integrations.SummaryResult, error) {
	client, err := p.NewClient(req.Config, req.Secrets)
	if err != nil {
		return integrations.SummaryResult{}, err
	}
	id, err := strconv.Atoi(strings.TrimSpace(req.ItemID))
	if err != nil || id <= 0 {
		return integrations.SummaryResult{}, invalidWorkItemID(id)
	}
	var lastRev int
	for attempt := 1; attempt <= maxSummaryAttempts; attempt++ {
		wi, err := client.GetWorkItem(ctx, id)
		if err != nil {
			return integrations.SummaryResult{}, mapReadError(err)
		}
		lastRev = wi.Rev
		result, ops := planSummary(wi, req)
		if len(ops) == 0 {
			return result, nil
		}
		if _, err := client.UpdateWorkItem(ctx, id, wi.Rev, ops); err != nil {
			var conflict *RevConflictError
			if errors.As(err, &conflict) {
				continue
			}
			return integrations.SummaryResult{}, mapWriteError(err)
		}
		result.Wrote = true
		return result, nil
	}
	return integrations.SummaryResult{}, &integrations.RevConflictError{Rev: lastRev}
}

// planSummary calcula, para la lectura wi, las operaciones del PATCH y el resultado esperado.
// Las etiquetas propias son las que empiezan por req.TagPrefix (con distinción de mayúsculas): las
// ajenas se conservan. Por encima de los topes, o con una etiqueta no válida, el conjunto final son
// solo las ajenas y se avisa; la descripción se actualiza igualmente. La descripción solo cambia
// dentro del bloque «Resumen de Axiom» (H-53): el resto es del equipo y se conserva.
func planSummary(wi WorkItem, req integrations.SummaryRequest) (integrations.SummaryResult, []PatchOp) {
	var result integrations.SummaryResult
	var ops []PatchOp

	currentDescription := fieldString(wi.Fields, fieldDescription)
	description, intact := mergeSummaryBlock(currentDescription, req.HTML)
	if !intact {
		result.Warnings = append(result.Warnings, integrations.Warning{
			Code: "summary_block_damaged",
			Message: fmt.Sprintf("la descripción tiene las marcas %s y %s incompletas, repetidas o desordenadas; no se toca: déjalas una vez cada una, en orden, o bórralas para que el resumen se añada al final",
				summaryStartMarker, summaryEndMarker),
		})
	} else if !sameHTMLContent(description, currentDescription) {
		// Se compara el contenido, no los bytes (H-66): el servicio guarda el bloque normalizado.
		ops = append(ops, PatchOp{Op: "add", Path: "/fields/" + fieldDescription, Value: description})
		result.DescriptionChanged = true
	}

	current := splitTags(fieldString(wi.Fields, fieldTags))
	var own, foreign []string
	for _, tag := range current {
		if req.TagPrefix != "" && strings.HasPrefix(tag, req.TagPrefix) {
			own = append(own, tag)
		} else {
			foreign = append(foreign, tag)
		}
	}
	final, warnings := finalTags(foreign, uniqueStrings(req.Tags), req.TagMax)
	result.Warnings = append(result.Warnings, warnings...)

	if !sameStringSet(current, final) {
		// En System.Tags, «add» añade a las etiquetas existentes y nunca retira ninguna (H-56): con
		// etiquetas previas el conjunto final se fija con «replace». Sin ninguna, «add» equivale a fijarlo.
		op := "add"
		if len(current) > 0 {
			op = "replace"
		}
		ops = append(ops, PatchOp{Op: op, Path: "/fields/" + fieldTags, Value: strings.Join(final, "; ")})
		result.TagsSent = true
		result.Added, result.Removed = diffOwnTags(own, final, req.TagPrefix)
	}
	return result, ops
}

// finalTags devuelve el conjunto final de etiquetas (las ajenas y, si caben, las deseadas) y los avisos.
func finalTags(foreign, desired []string, limit int) ([]string, []integrations.Warning) {
	for _, tag := range desired {
		if utf8.RuneCountInString(tag) > maxTagLength || strings.ContainsAny(tag, ",;") {
			return foreign, []integrations.Warning{{
				Code:    "req_tag_invalid",
				Message: fmt.Sprintf("la etiqueta %q no es válida (más de %d caracteres o contiene «,» o «;»); no se escribe ninguna etiqueta de requisito", tag, maxTagLength),
			}}
		}
	}
	if len(desired) > limit || len(foreign)+len(desired) > maxTagsPerItem {
		return foreign, []integrations.Warning{{
			Code: "req_tags_over_limit",
			Message: fmt.Sprintf("hay %d etiquetas de requisito y el tope es %d (y %d en total por work item); no se escribe ninguna etiqueta de requisito",
				len(desired), limit, maxTagsPerItem),
		}}
	}
	final := append([]string(nil), foreign...)
	return append(final, desired...), nil
}

func uniqueStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func sameStringSet(a, b []string) bool {
	set := make(map[string]bool, len(a))
	for _, s := range a {
		set[s] = true
	}
	other := uniqueStrings(b)
	if len(set) != len(other) {
		return false
	}
	for _, s := range other {
		if !set[s] {
			return false
		}
	}
	return true
}

// diffOwnTags devuelve las etiquetas propias nuevas de final y las propias actuales que desaparecen.
func diffOwnTags(own, final []string, prefix string) (added, removed []string) {
	was := make(map[string]bool, len(own))
	for _, s := range own {
		was[s] = true
	}
	now := make(map[string]bool, len(final))
	for _, s := range final {
		if prefix != "" && strings.HasPrefix(s, prefix) {
			now[s] = true
			if !was[s] {
				added = append(added, s)
			}
		}
	}
	for _, s := range own {
		if !now[s] {
			removed = append(removed, s)
		}
	}
	return added, removed
}

// Marcas del bloque «Resumen de Axiom» en System.Description (H-53). Son texto visible y ASCII porque
// Azure DevOps sanea el HTML al guardarlo: quita los comentarios y atributos como id, class o data-*.
const (
	summaryStartMarker = "[axiom:resumen:inicio]"
	summaryEndMarker   = "[axiom:resumen:fin]"
)

// summaryBlock envuelve el resumen entre las dos marcas, en párrafos sin atributos.
func summaryBlock(html string) string {
	return "<p>" + summaryStartMarker + " <strong>Resumen de Axiom</strong>: Axiom reescribe este bloque en cada resumen; escribe fuera de él.</p>" +
		html + "<p>" + summaryEndMarker + "</p>"
}

// mergeSummaryBlock devuelve la descripción con el bloque del resumen puesto y si se pudo poner. Sin
// marcas, el bloque va solo (descripción vacía) o detrás del texto que ya hubiera, que no se toca.
// Con una marca de inicio y otra de fin, en ese orden, sustituye lo que va de una a otra junto con las
// etiquetas de apertura que preceden a la de inicio y las de cierre que siguen a la de fin, emparejadas:
// si el saneado anida el bloque en otros elementos, se lleva su envoltorio y nunca el texto que lo
// rodea. Con las marcas incompletas, repetidas o desordenadas devuelve la descripción tal cual y false.
func mergeSummaryBlock(current, html string) (string, bool) {
	block := summaryBlock(html)
	starts, ends := strings.Count(current, summaryStartMarker), strings.Count(current, summaryEndMarker)
	if starts == 0 && ends == 0 {
		if strings.TrimSpace(current) == "" {
			return block, true
		}
		return current + block, true
	}
	start, end := strings.Index(current, summaryStartMarker), strings.Index(current, summaryEndMarker)
	if starts != 1 || ends != 1 || end < start {
		return current, false
	}
	end += len(summaryEndMarker)
	opens, closes := openingTagsBefore(current, start), closingTagsAfter(current, end)
	if n := min(len(opens), len(closes)); n > 0 {
		start, end = opens[n-1], closes[n-1]
	}
	return current[:start] + block + current[end:], true
}

// openingTagsBefore devuelve, de dentro afuera, dónde empiezan las etiquetas de apertura seguidas
// (solo separadas por espacios) que preceden a la posición pos.
func openingTagsBefore(s string, pos int) []int {
	var out []int
	for {
		p := pos
		for p > 0 && isHTMLSpace(s[p-1]) {
			p--
		}
		if p == 0 || s[p-1] != '>' {
			return out
		}
		lt := strings.LastIndexByte(s[:p-1], '<')
		if lt < 0 {
			return out
		}
		tag := s[lt:p]
		if strings.HasPrefix(tag, "</") || strings.HasPrefix(tag, "<!") || strings.HasSuffix(tag, "/>") {
			return out
		}
		out = append(out, lt)
		pos = lt
	}
}

// closingTagsAfter devuelve, de dentro afuera, dónde terminan las etiquetas de cierre seguidas (solo
// separadas por espacios) que siguen a la posición pos.
func closingTagsAfter(s string, pos int) []int {
	var out []int
	for {
		p := pos
		for p < len(s) && isHTMLSpace(s[p]) {
			p++
		}
		if !strings.HasPrefix(s[p:], "</") {
			return out
		}
		gt := strings.IndexByte(s[p:], '>')
		if gt < 0 {
			return out
		}
		out = append(out, p+gt+1)
		pos = p + gt + 1
	}
}

func isHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}
