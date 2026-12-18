// Package openspecdoc es el paquete hoja que analiza y compone documentos OpenSpec
// (especificaciones canónicas y deltas con ADDED, MODIFIED, REMOVED y RENAMED). Lo
// comparten el archivado SDD (sddstatus), la integración ODD (livespec) y la adopción
// sin que ninguno dependa de otro; solo importa la biblioteca estándar y
// internal/reqid, que define la forma de los identificadores de requisito.
package openspecdoc

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// UnappliedDeltaError names exactly one delta requirement that
// Compose could not apply. Callers MUST refuse — never
// report success on a partial composition (#4119: archive previously wrote
// drift or reported success while a delta went unapplied).
type UnappliedDeltaError struct {
	// Section is ADDED, MODIFIED, REMOVED, RENAMED, DELTA, or CANONICAL (the
	// last two describe a malformed input, not one named requirement).
	Section string
	// Requirement es el título del bloque: un requisito o, en un documento tipado, una entrada.
	Requirement string
	Reason      string

	// entry dice que el bloque es una entrada de un documento tipado (ComposeEntries).
	entry bool
}

func (e *UnappliedDeltaError) Error() string {
	if e.Requirement == "" {
		return fmt.Sprintf("sdd-archive-compose: %s: %s", e.Section, e.Reason)
	}
	noun := "requirement"
	if e.entry {
		noun = "entry"
	}
	return fmt.Sprintf("sdd-archive-compose: unapplied %s delta for %s %q: %s", e.Section, noun, e.Requirement, e.Reason)
}

// UnknownRequirementIDError es el rechazo de un MODIFIED, un REMOVED o el nombre antiguo de un
// RENAMED cuyo nombre lleva un identificador válido que ningún requisito de la canónica
// lleva (RF-RID-11). El paquete no conoce la capacidad: la añade quien la sabe (livespec o
// la orden `archive-compose`, por la carpeta).
type UnknownRequirementIDError struct {
	Section     string
	Requirement string
	ID          string

	// name es el nombre que se buscó en la canónica (el antiguo, en un RENAMED).
	name string
}

func (e *UnknownRequirementIDError) Error() string { return e.Unwrap().Error() }

// Unwrap devuelve el *UnappliedDeltaError equivalente, de modo que quien ya lo trata con
// errors.As siga viéndolo.
func (e *UnknownRequirementIDError) Unwrap() error {
	return &UnappliedDeltaError{Section: e.Section, Requirement: e.Requirement, Reason: fmt.Sprintf("no canonical requirement named %q", e.searched())}
}

func (e *UnknownRequirementIDError) searched() string {
	if e.name != "" {
		return e.name
	}
	return e.Requirement
}

// ProvisionalIDError es el rechazo de un requisito cuyo nombre o cuerpo contiene un
// identificador provisional: la composición produce la spec viva, y un provisional nunca
// llega a ella (RF-RID-09, RF-ARC-11).
type ProvisionalIDError struct {
	Section     string
	Requirement string
	Token       string

	entry bool
}

func (e *ProvisionalIDError) Error() string {
	if e.entry {
		return fmt.Sprintf("la entrada %q de %s contiene el identificador provisional %s, que no puede llegar a la spec viva; asigna los números definitivos antes de componer", e.Requirement, e.Section, e.Token)
	}
	return fmt.Sprintf("el requisito %q de %s contiene el identificador provisional %s, que no puede llegar a la spec viva; asigna los números definitivos antes de componer", e.Requirement, e.Section, e.Token)
}

// En las gramáticas, `\r?` acepta finales CRLF: en Go, `$` con (?m) solo casa antes de `\n`
// (ronda 8, F4; ronda 9, H-226). En los encabezados deja el `\r` fuera del grupo del nombre;
// la coincidencia sí lo incluye, y quien reescribe la línea lo conserva.
var openSpecReqHeadingLine = regexp.MustCompile(`(?m)^### Requirement:[ \t]*(.+?)[ \t]*\r?$`)
var openSpecH2Heading = regexp.MustCompile(`(?m)^## \S`)

var openSpecDeltaSectionHeading = regexp.MustCompile(`(?m)^## (ADDED|MODIFIED|REMOVED|RENAMED) Requirements[ \t]*\r?$`)

// Gramática de los documentos tipados (H-95): entradas `### <Título>` y secciones
// `## <OP> Entries`.
var openSpecEntryHeadingLine = regexp.MustCompile(`(?m)^###[ \t]+(.+?)[ \t]*\r?$`)
var openSpecEntrySectionHeading = regexp.MustCompile(`(?m)^## (ADDED|MODIFIED|REMOVED|RENAMED) Entries[ \t]*\r?$`)

// blockGrammar es la forma de los bloques que compone el compositor: requisitos
// `### Requirement:` de un spec.md o entradas `### <Título>` de un documento tipado.
type blockGrammar struct {
	heading *regexp.Regexp // la línea de encabezado del bloque; el grupo 1 es el nombre
	section *regexp.Regexp // la sección de la delta; el grupo 1 es la operación
	prefix  string         // con lo que se reescribe el encabezado al renombrar
	entry   bool           // entradas: por título exacto, sin superación ni canónica obligatoria
}

var (
	requirementGrammar = blockGrammar{heading: openSpecReqHeadingLine, section: openSpecDeltaSectionHeading, prefix: "### Requirement: "}
	entryGrammar       = blockGrammar{heading: openSpecEntryHeadingLine, section: openSpecEntrySectionHeading, prefix: "### ", entry: true}
)

// unapplied construye el rechazo con el sustantivo de la gramática.
func (g blockGrammar) unapplied(section, name, reason string) *UnappliedDeltaError {
	return &UnappliedDeltaError{Section: section, Requirement: name, Reason: reason, entry: g.entry}
}

var openSpecRenameArrow = regexp.MustCompile(`[ \t]*(?:\x{2192}|->)[ \t]*`)
var openSpecReasonNote = regexp.MustCompile(`(?m)^\(Reason:.+\)[ \t]*$`)

type specRequirementBlock struct {
	Name, Text string
	// Offset es la posición en bytes del bloque dentro del texto analizado.
	Offset int
}

// specSegment is one contiguous slice of a canonical spec: either a
// "### Requirement:" block or a non-requirement span (preamble, an
// interstitial "## Section", or trailing content). Segments partition the
// whole document with no gaps, so re-emitting every segment in order
// reproduces the input byte-for-byte (#4119 follow-up: a preamble/
// requirements/trailing model silently dropped a "## Section" that sat
// between two requirement blocks, since it belonged to none of the three).
type specSegment struct {
	IsRequirement bool
	Name, Text    string
}

type specDocument struct {
	Segments []specSegment
}

func (d specDocument) hasRequirement() bool {
	for _, s := range d.Segments {
		if s.IsRequirement {
			return true
		}
	}
	return false
}

// FenceMarker reports whether line opens or closes a ``` / ~~~ fence: the
// fence character, its run length, and whether trailing content follows the
// run (an info string, which only a valid opener may carry).
func FenceMarker(line string) (ch byte, length int, hasInfo, ok bool) {
	if len(line) < 3 || (line[0] != '`' && line[0] != '~') {
		return 0, 0, false, false
	}
	ch = line[0]
	for length < len(line) && line[length] == ch {
		length++
	}
	if length < 3 {
		return 0, 0, false, false
	}
	return ch, length, strings.TrimSpace(line[length:]) != "", true
}

// fencedRanges scans text line-by-line and returns the byte ranges that lie
// inside a fenced code block, so a "## " or "### Requirement:" line found
// only inside a fence (e.g. as sample content) is never treated as a
// document boundary. A close only matches the same fence character with a
// run at least as long as the opener, and carries no info string. An
// unterminated fence is treated as fenced through end of document.
func fencedRanges(text string) [][2]int {
	var ranges [][2]int
	inFence, fenceChar, fenceLen, fenceStart := false, byte(0), 0, 0
	for pos := 0; pos <= len(text); {
		nl := strings.IndexByte(text[pos:], '\n')
		lineEnd := len(text)
		next := len(text) + 1
		if nl != -1 {
			lineEnd, next = pos+nl, pos+nl+1
		}
		line := text[pos:lineEnd]
		if !inFence {
			if ch, n, _, ok := FenceMarker(line); ok {
				inFence, fenceChar, fenceLen, fenceStart = true, ch, n, pos
			}
		} else if ch, n, hasInfo, ok := FenceMarker(line); ok && ch == fenceChar && n >= fenceLen && !hasInfo {
			ranges, inFence = append(ranges, [2]int{fenceStart, lineEnd}), false
		}
		pos = next
	}
	if inFence {
		ranges = append(ranges, [2]int{fenceStart, len(text)})
	}
	return ranges
}

func insideAnyRange(ranges [][2]int, pos int) bool {
	for _, r := range ranges {
		if pos >= r[0] && pos < r[1] {
			return true
		}
	}
	return false
}

// parseBlockDocument parte un documento con la gramática g (requisitos o entradas) en cada
// encabezado de bloque y cada encabezado "## " fuera de una valla de código. Cada byte de la
// entrada pertenece a exactamente un segmento.
func parseBlockDocument(g blockGrammar, text string) specDocument {
	fences := fencedRanges(text)

	var reqMatches [][]int
	for _, m := range g.heading.FindAllStringSubmatchIndex(text, -1) {
		if !insideAnyRange(fences, m[0]) {
			reqMatches = append(reqMatches, m)
		}
	}
	if len(reqMatches) == 0 {
		if text == "" {
			return specDocument{}
		}
		return specDocument{Segments: []specSegment{{Text: text}}}
	}

	reqAt := make(map[int]int, len(reqMatches))
	boundaries := make([]int, 0, len(reqMatches)+2)
	for i, m := range reqMatches {
		reqAt[m[0]] = i
		boundaries = append(boundaries, m[0])
	}
	for _, m := range openSpecH2Heading.FindAllStringIndex(text, -1) {
		if !insideAnyRange(fences, m[0]) {
			boundaries = append(boundaries, m[0])
		}
	}
	boundaries = append(boundaries, 0, len(text))
	sort.Ints(boundaries)

	var doc specDocument
	for i := 0; i < len(boundaries)-1; i++ {
		start, end := boundaries[i], boundaries[i+1]
		if start == end {
			continue
		}
		if m, ok := reqAt[start]; ok {
			name := strings.TrimSpace(text[reqMatches[m][2]:reqMatches[m][3]])
			doc.Segments = append(doc.Segments, specSegment{IsRequirement: true, Name: name, Text: text[start:end]})
			continue
		}
		doc.Segments = append(doc.Segments, specSegment{Text: text[start:end]})
	}
	return doc
}

type openSpecDelta struct {
	Added, Modified, Removed, Renamed []specRequirementBlock
}

// parseBlockDelta divide una delta en sus bloques ADDED/MODIFIED/REMOVED/RENAMED con la
// gramática g (skills/_shared/openspec-convention.md).
func parseBlockDelta(g blockGrammar, text string) openSpecDelta {
	fences := fencedRanges(text)
	var sections [][]int
	for _, m := range g.section.FindAllStringSubmatchIndex(text, -1) {
		if !insideAnyRange(fences, m[0]) {
			sections = append(sections, m)
		}
	}
	var delta openSpecDelta
	for i, m := range sections {
		kind, start, end := text[m[2]:m[3]], m[1], len(text)
		if i+1 < len(sections) {
			end = sections[i+1][0]
		}
		blocks := parseDeltaBlocks(g, text[start:end], fences, start)
		for j := range blocks {
			blocks[j].Offset += start
		}
		switch kind {
		case "ADDED":
			delta.Added = append(delta.Added, blocks...)
		case "MODIFIED":
			delta.Modified = append(delta.Modified, blocks...)
		case "REMOVED":
			delta.Removed = append(delta.Removed, blocks...)
		case "RENAMED":
			delta.Renamed = append(delta.Renamed, blocks...)
		}
	}
	return delta
}

// parseDeltaBlocks recibe las vallas del documento completo y el desplazamiento de text
// dentro de él para descartar los encabezados que empiezan dentro de una valla.
func parseDeltaBlocks(g blockGrammar, text string, fences [][2]int, base int) []specRequirementBlock {
	var matches [][]int
	for _, m := range g.heading.FindAllStringSubmatchIndex(text, -1) {
		if !insideAnyRange(fences, base+m[0]) {
			matches = append(matches, m)
		}
	}
	blocks := make([]specRequirementBlock, 0, len(matches))
	for i, m := range matches {
		end := len(text)
		if i+1 < len(matches) {
			end = matches[i+1][0]
		}
		name := strings.TrimSpace(text[m[2]:m[3]])
		blocks = append(blocks, specRequirementBlock{Name: name, Text: text[m[0]:end], Offset: m[0]})
	}
	return blocks
}

func splitRenamePair(name string) (oldName, newName string, ok bool) {
	parts := openSpecRenameArrow.Split(name, 2)
	if len(parts) != 2 {
		return "", "", false
	}
	oldName, newName = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	return oldName, newName, oldName != "" && newName != ""
}

func renameBlockHeading(g blockGrammar, text, newName string) string {
	replaced := false
	return g.heading.ReplaceAllStringFunc(text, func(line string) string {
		if replaced {
			return line
		}
		replaced = true
		return g.prefix + newName + carriageReturnOf(line)
	})
}

// carriageReturnOf es el `\r` con el que termina una línea de encabezado coincidente (la
// coincidencia no incluye el `\n`), para que reescribirla no cambie su final de línea.
func carriageReturnOf(line string) string {
	if strings.HasSuffix(line, "\r") {
		return "\r"
	}
	return ""
}

// openSpecThematicBreak es una línea de separación de Markdown (`---`, `***` o `___`, con
// espacios entre las marcas).
var openSpecThematicBreak = regexp.MustCompile(`^ {0,3}(?:(?:-[ \t]*){3,}|(?:\*[ \t]*){3,}|(?:_[ \t]*){3,})$`)

// separatorTail es la cola con la que un segmento de requisito cierra con una línea de
// separación: desde la primera línea en blanco tras su último contenido hasta el final. El
// separador pertenece al segmento porque los segmentos se cortan en los encabezados. Sin
// separador, o sin una línea en blanco que lo aparte del contenido (entonces subraya un
// encabezado), devuelve "".
func separatorTail(text string) string {
	lines := strings.SplitAfter(text, "\n")
	blank := func(line string) bool { return strings.TrimSpace(line) == "" }
	last := len(lines) - 1
	for last >= 0 && blank(lines[last]) {
		last--
	}
	if last < 0 || !openSpecThematicBreak.MatchString(strings.TrimRight(lines[last], "\r\n")) {
		return ""
	}
	content := last - 1
	for content >= 0 && blank(lines[content]) {
		content--
	}
	if content < 0 || content == last-1 {
		return ""
	}
	return strings.Join(lines[content+1:], "")
}

// keepSeparatorTail conserva, al sustituir un requisito por MODIFIED, el separador que lo
// cerraba en la canónica (RF-ARC-12): es contenido entre bloques, no parte del requisito, y
// se une al bloque nuevo con el final de línea de la canónica. Si el bloque de la delta ya
// trae su propio separador, manda el de la delta.
func keepSeparatorTail(old, replacement string) string {
	tail := separatorTail(old)
	if tail == "" || separatorTail(replacement) != "" {
		return replacement
	}
	eol := "\n"
	if strings.HasPrefix(tail, "\r\n") {
		eol = "\r\n"
	}
	return strings.TrimRight(replacement, "\r\n") + eol + tail
}

// ensureTrailingEOL asegura que el texto termine en salto de línea; si no, añade eol. Con
// eol `\n` es la única normalización de un bloque ADDED que reproducen otros paquetes
// (isoevidence).
func ensureTrailingEOL(text, eol string) string {
	if strings.HasSuffix(text, "\n") {
		return text
	}
	return text + eol
}

// ComposeOptions configura el comportamiento opcional de poda progresiva y archivado (ODD-4.1).
type ComposeOptions struct {
	// SupersedeRemoved marca los requisitos de REMOVED con [SUPERSEDED / DEPRECADO] en lugar de borrarlos físicamente.
	SupersedeRemoved bool
	// ExplicitSuperseded lista nombres de requisitos adicionales que deben marcarse como superados.
	ExplicitSuperseded []string
	// IDPattern es el patrón de identificadores del proyecto con el que MODIFIED, REMOVED y el
	// nombre antiguo de RENAMED se resuelven por identificador (RF-ARC-11). El valor cero es el
	// patrón por defecto, `REQ-<n>.<m>`.
	IDPattern reqid.Pattern
}

// ambiguousReason es el motivo, en castellano, de un identificador que llevan varios
// requisitos de la canónica sin que ninguno tenga el título exacto de la delta.
func ambiguousReason(segments []specSegment, name string, p reqid.Pattern) string {
	id := p.InTitle(name)
	var titles []string
	for _, s := range segments {
		if s.IsRequirement && !reqid.IsSuperseded(s.Name) && p.InTitle(s.Name) == id {
			titles = append(titles, fmt.Sprintf("%q", s.Name))
		}
	}
	return fmt.Sprintf("el identificador %s lo llevan %d requisitos de la canónica (%s) y ninguno se llama %q; deja en la delta el título exacto de uno de ellos", id, len(titles), strings.Join(titles, ", "), name)
}

func extractReason(text string) string {
	match := openSpecReasonNote.FindString(text)
	if match != "" {
		match = strings.TrimSpace(match)
		match = strings.TrimPrefix(match, "(Reason:")
		match = strings.TrimPrefix(match, "(Reason :")
		match = strings.TrimSuffix(match, ")")
		return strings.TrimSpace(match)
	}
	return "Requisito superado durante la consolidación de especificaciones"
}

func annotateRequirementSuperseded(text, name, reason, eol string) string {
	replaced := false
	out := openSpecReqHeadingLine.ReplaceAllStringFunc(text, func(line string) string {
		if replaced {
			return line
		}
		replaced = true
		note := fmt.Sprintf("\n> [!CAUTION]\n> **REQUISITO HISTÓRICO SUPERADO / DEPRECADO:** Este requisito ha sido superado o deprecado.\n> Motivo: %s\n", reason)
		return WithLineEnding("### Requirement: "+name+reqid.SupersededSuffix+note, eol) + carriageReturnOf(line)
	})
	return ensureTrailingEOL(out, eol)
}

// Compose merges an OpenSpec delta spec into a canonical
// spec's byte content. Every unrelated canonical requirement is preserved
// verbatim; RENAMED, MODIFIED, REMOVED, then ADDED delta requirements are
// applied in that order, so a rename is visible to a same-change MODIFIED
// for its new name.
//
// It never returns a partial composition: an unmatched, duplicate, or
// malformed delta requirement returns *UnappliedDeltaError instead (#4119 —
// archive previously reported success on exactly this kind of drift).
//
// opts permite además la preservación de requisitos deprecados
// ([SUPERSEDED / DEPRECADO]) para poda progresiva.
func Compose(canonical, delta string, opts ComposeOptions) (string, error) {
	return composeBlocks(requirementGrammar, canonical, delta, opts)
}

// ComposeEntries compone la delta de un documento de spec tipado (H-95: secciones
// `## ADDED|MODIFIED|REMOVED|RENAMED Entries` con bloques `### <Título>`) sobre su documento
// canónico, con la misma mecánica que Compose: mismo orden de operaciones, mismas notas
// `(Reason: ...)`, mismo separador y mismo rechazo de provisionales, sin composición
// parcial. Difiere en tres cosas: las entradas se emparejan por título exacto (no llevan
// identificador), no hay superación y la canónica puede no tener entradas (un ADDED va
// entonces al final del documento).
func ComposeEntries(canonical, delta string) (string, error) {
	return composeBlocks(entryGrammar, canonical, delta, ComposeOptions{})
}

func composeBlocks(g blockGrammar, canonical, delta string, opts ComposeOptions) (string, error) {
	// Único punto de decisión del final de línea (H-226): el de la canónica, o el de la
	// delta si la canónica no tiene ningún salto. La delta se analiza siempre en LF y sus
	// bloques se convierten a ese final de línea al insertarlos o sustituir otros.
	eol := LineEnding(canonical, delta)
	delta = strings.ReplaceAll(delta, "\r\n", "\n")
	canonicalDoc := parseBlockDocument(g, canonical)
	if !g.entry && !canonicalDoc.hasRequirement() {
		return "", &UnappliedDeltaError{Section: "CANONICAL", Reason: `canonical spec has no "### Requirement:" headings to compose against`}
	}

	deltaDoc := parseBlockDelta(g, delta)
	if len(deltaDoc.Added) == 0 && len(deltaDoc.Modified) == 0 && len(deltaDoc.Removed) == 0 && len(deltaDoc.Renamed) == 0 {
		plural := "requirements"
		if g.entry {
			plural = "entries"
		}
		return "", g.unapplied("DELTA", "", "delta spec declares no ADDED, MODIFIED, REMOVED, or RENAMED "+plural)
	}

	// Un provisional en el nombre o el cuerpo de cualquier requisito se rechaza antes de
	// tocar nada (RF-ARC-11). Se mira en el orden en que se aplican las secciones. Un token
	// dentro de código es un ejemplo de la forma, no un provisional (RF-RID-12).
	for _, group := range []struct {
		section string
		blocks  []specRequirementBlock
	}{{"RENAMED", deltaDoc.Renamed}, {"MODIFIED", deltaDoc.Modified}, {"REMOVED", deltaDoc.Removed}, {"ADDED", deltaDoc.Added}} {
		for _, r := range group.blocks {
			if spans := reqid.ScanProvisionalRefs(r.Text); len(spans) > 0 {
				return "", &ProvisionalIDError{Section: group.section, Requirement: r.Name, Token: spans[0].Token, entry: g.entry}
			}
		}
	}

	// segments re-emits the whole document, including non-requirement spans
	// between requirement blocks, so nothing but a targeted delta edit ever
	// changes a byte of it.
	c := &blockComposer{g: g, opts: opts, eol: eol, segments: append([]specSegment(nil), canonicalDoc.Segments...)}
	if err := c.renamed(deltaDoc.Renamed); err != nil {
		return "", err
	}
	if err := c.modified(deltaDoc.Modified); err != nil {
		return "", err
	}
	// addAnchor is "insert the next ADDED requirement right after this
	// index". It starts at the last requirement segment and is adjusted as
	// REMOVED deletes segments, so a REMOVE-then-ADD on the last remaining
	// requirement falls back to the non-requirement segment that preceded
	// it (e.g. the "## Requirements" heading) instead of index 0.
	addAnchor := c.lastBlockIndex()
	if g.entry && addAnchor == -1 {
		// Un documento tipado sin entradas: el ADDED va al final.
		addAnchor = len(c.segments) - 1
	}
	addAnchor, err := c.removed(deltaDoc.Removed, addAnchor)
	if err != nil {
		return "", err
	}
	c.supersedeExplicit()
	if err := c.added(deltaDoc.Added, addAnchor); err != nil {
		return "", err
	}
	return c.render(), nil
}

// blockComposer aplica las secciones de una delta sobre los segmentos de la canónica.
type blockComposer struct {
	g    blockGrammar
	opts ComposeOptions
	// eol es el final de línea con el que se emiten los bloques insertados o sustituidos.
	eol      string
	segments []specSegment
}

// fit devuelve un bloque de la delta (en LF) con el final de línea del documento y terminado
// en salto de línea.
func (c *blockComposer) fit(block string) string {
	return ensureTrailingEOL(WithLineEnding(block, c.eol), c.eol)
}

func (c *blockComposer) indexOf(name string) int {
	for i, s := range c.segments {
		if s.IsRequirement && s.Name == name {
			return i
		}
	}
	return -1
}

func (c *blockComposer) lastBlockIndex() int {
	last := -1
	for i, s := range c.segments {
		if s.IsRequirement {
			last = i
		}
	}
	return last
}

// resolve empareja el nombre de una delta con un requisito de la canónica por
// identificador, con vuelta al título exacto (RF-ARC-11). Devuelve el índice del
// segmento y, si no hay emparejamiento, la causa para el rechazo.
func (c *blockComposer) resolve(section, name, display string) (int, error) {
	if c.g.entry {
		// Las entradas no llevan identificador: solo el título exacto.
		if i := c.indexOf(name); i != -1 {
			return i, nil
		}
		return -1, c.g.unapplied(section, display, fmt.Sprintf("no canonical entry named %q", name))
	}
	var names []string
	var at []int
	for i, s := range c.segments {
		if s.IsRequirement {
			names = append(names, s.Name)
			at = append(at, i)
		}
	}
	p := c.opts.IDPattern
	k, match := p.Resolve(names, name)
	switch match {
	case reqid.MatchFound:
		return at[k], nil
	case reqid.MatchAmbiguous:
		return -1, &UnappliedDeltaError{Section: section, Requirement: display, Reason: ambiguousReason(c.segments, name, p)}
	}
	if id := p.InTitle(name); id != "" {
		return -1, &UnknownRequirementIDError{Section: section, Requirement: display, ID: id, name: name}
	}
	return -1, &UnappliedDeltaError{Section: section, Requirement: display, Reason: fmt.Sprintf("no canonical requirement named %q", name)}
}

func (c *blockComposer) renamed(blocks []specRequirementBlock) error {
	for _, r := range blocks {
		oldName, newName, ok := splitRenamePair(r.Name)
		if !ok {
			return c.g.unapplied("RENAMED", r.Name, `heading must state "Old Name → New Name"`)
		}
		i, err := c.resolve("RENAMED", oldName, r.Name)
		if err != nil {
			return err
		}
		if !openSpecReasonNote.MatchString(r.Text) {
			return c.g.unapplied("RENAMED", r.Name, `missing required "(Reason: ...)" note`)
		}
		if j := c.indexOf(newName); j != -1 && j != i {
			return c.g.unapplied("RENAMED", newName, "target name already exists")
		}
		c.segments[i].Text = renameBlockHeading(c.g, c.segments[i].Text, newName)
		c.segments[i].Name = newName
	}
	return nil
}

func (c *blockComposer) modified(blocks []specRequirementBlock) error {
	for _, r := range blocks {
		i, err := c.resolve("MODIFIED", r.Name, r.Name)
		if err != nil {
			return err
		}
		c.segments[i].Text = keepSeparatorTail(c.segments[i].Text, c.fit(r.Text))
		// El segmento toma el nombre de la delta: las operaciones siguientes de la misma
		// delta lo ven con el título nuevo (RF-ARC-11).
		c.segments[i].Name = r.Name
	}
	return nil
}

// removed aplica REMOVED y devuelve el ancla de ADDED ajustada a los segmentos borrados.
func (c *blockComposer) removed(blocks []specRequirementBlock, addAnchor int) (int, error) {
	for _, r := range blocks {
		if !openSpecReasonNote.MatchString(r.Text) {
			return addAnchor, c.g.unapplied("REMOVED", r.Name, `missing required "(Reason: ...)" note`)
		}
		i, err := c.resolve("REMOVED", r.Name, r.Name)
		if err != nil {
			return addAnchor, err
		}
		if c.opts.SupersedeRemoved {
			// La anotación usa el nombre del segmento de la canónica, que puede diferir del
			// de la delta cuando el requisito se resolvió por identificador.
			reason := extractReason(r.Text)
			canonicalName := c.segments[i].Name
			c.segments[i].Text = annotateRequirementSuperseded(c.segments[i].Text, canonicalName, reason, c.eol)
			c.segments[i].Name = canonicalName + reqid.SupersededSuffix
			continue
		}
		switch {
		case i == addAnchor:
			addAnchor = i - 1
		case i < addAnchor:
			addAnchor--
		}
		c.segments = append(c.segments[:i], c.segments[i+1:]...)
	}
	return addAnchor, nil
}

func (c *blockComposer) supersedeExplicit() {
	for _, name := range c.opts.ExplicitSuperseded {
		if i := c.indexOf(name); i != -1 {
			c.segments[i].Text = annotateRequirementSuperseded(c.segments[i].Text, name, "Superado por consolidación de arquitectura", c.eol)
			c.segments[i].Name = name + reqid.SupersededSuffix
		}
	}
}

func (c *blockComposer) added(blocks []specRequirementBlock, addAnchor int) error {
	for _, r := range blocks {
		if c.indexOf(r.Name) != -1 {
			if c.g.entry {
				return c.g.unapplied("ADDED", r.Name, fmt.Sprintf("an entry named %q already exists in the canonical document", r.Name))
			}
			return &UnappliedDeltaError{Section: "ADDED", Requirement: r.Name, Reason: fmt.Sprintf("a requirement named %q already exists in the canonical spec", r.Name)}
		}
		insertAt := addAnchor + 1
		newSegment := specSegment{IsRequirement: true, Name: r.Name, Text: c.fit(r.Text)}
		c.segments = append(c.segments[:insertAt], append([]specSegment{newSegment}, c.segments[insertAt:]...)...)
		addAnchor = insertAt
	}
	return nil
}

func (c *blockComposer) render() string {
	var b strings.Builder
	for _, s := range c.segments {
		if s.IsRequirement {
			b.WriteString(ensureTrailingEOL(s.Text, c.eol))
			continue
		}
		b.WriteString(s.Text)
	}
	return b.String()
}
