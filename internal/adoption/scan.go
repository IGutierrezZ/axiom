package adoption

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

const (
	// maxFiles es el número máximo de ficheros candidatos (por extensión) que Scan examina.
	maxFiles = 2000
	// maxFileSize es el tamaño máximo de un fichero candidato al recorrer carpetas (2 MiB).
	maxFileSize = 2 << 20
	// maxSourceFileSize es el tamaño máximo de un documento nombrado con --source (32 MiB).
	maxSourceFileSize = 32 << 20
)

var (
	// excludedDirs son los directorios que Scan nunca recorre, a cualquier profundidad;
	// tampoco recorre ningún directorio oculto.
	excludedDirs = map[string]bool{
		"openspec": true, ".openspec": true, "odd": true, ".git": true,
		"node_modules": true, "vendor": true, "testdata": true,
	}
	// defaultExcludedDirs son los directorios que Scan no recorre por defecto, a cualquier
	// profundidad: el contexto técnico, los informes, los planes y los ADR no son orígenes de
	// requisitos. Siguen proponiéndose como candidatos a technical_context; se recorren con
	// ScanOptions.NoDefaultExcludes o nombrándolos en ScanOptions.Sources.
	defaultExcludedDirs = map[string]bool{
		"context": true, "reports": true, "informes": true, "plans": true, "planes": true,
		"adr": true, "adrs": true, "decisions": true,
	}
	sourceNamePattern = regexp.MustCompile(`(?i)requisit|requirement|prd|srs|especificaci|specification|historias|user-?stor|casos?-de-uso|use-?case`)
	// toolingTextNames son ficheros .txt de herramientas (pip, CMake…) que nunca son un
	// origen aunque su nombre case con el patrón de requisitos.
	toolingTextNames = regexp.MustCompile(`(?i)^(requirements([-_.].*)?|constraints|cmakelists|robots|licen[cs]e|copying|manifest|version)\.txt$`)
	// foreignIDPrefixes es la lista cerrada de prefijos de los identificadores ajenos, la misma
	// para reconocerlos (foreignIDPattern) y para descomponerlos (idShape) (H-129). No se abre
	// a cualquier sigla: `UTF-8`, `ISO-9001`, `SHA-256` o `CVE-2024` pasarían por
	// identificadores, y los ficheros que los citan, por orígenes. Con otro prefijo, la persona
	// declara el patrón a mano en `sdd.id_pattern`.
	foreignIDPrefixes = `RF|RNF|RN|REQ|US|HU|UC|CU|FR|NFR`
	foreignIDPattern  = regexp.MustCompile(`\b(?:` + foreignIDPrefixes + `)[-_](?:[A-Z]{2,5}[-_])?\d{1,5}\b`)
	atxHeading        = regexp.MustCompile(`^ {0,3}(#{1,3})[ \t]+(.*?)(?:[ \t]+#+)?[ \t]*$`)
	fenceLine         = regexp.MustCompile("^ {0,3}(```+|~~~+)")
)

// ScanOptions acota el escaneo para adoptar por áreas. Su valor cero recorre el workspace
// entero con las exclusiones por defecto.
type ScanOptions struct {
	// Sources son los documentos o carpetas, relativos al workspaceRoot (o absolutos dentro
	// de él), que se inventarían en lugar del árbol entero. Un documento nombrado es siempre
	// un origen; una carpeta se recorre con las reglas ordinarias.
	Sources []string
	// Exclude son rutas relativas al workspaceRoot que no se recorren, además de las de por
	// defecto.
	Exclude []string
	// ContextPaths son las rutas declaradas en technical_context: no se recorren salvo con
	// NoDefaultExcludes.
	ContextPaths []string
	// NoDefaultExcludes desactiva las exclusiones por defecto (defaultExcludedDirs y
	// ContextPaths).
	NoDefaultExcludes bool
}

// LimitError dice que el recorrido llegó al tope de ficheros candidatos sin terminar: el
// inventario quedaría incompleto y su cobertura sería falsa.
type LimitError struct{ Limit int }

func (e *LimitError) Error() string {
	return fmt.Sprintf("se alcanzó el límite de %d ficheros candidatos sin terminar el recorrido y el inventario quedaría incompleto; acota el escaneo con --source <documento|carpeta> (repetible; un cambio de adopción por área) o excluye carpetas con --exclude <ruta>", e.Limit)
}

// scanSource es una ruta de ScanOptions.Sources ya resuelta.
type scanSource struct {
	rel   string // relativa al workspaceRoot, con `/`
	abs   string
	read  string // ruta que se lee (el destino si es un enlace simbólico)
	isDir bool
	// anchors son las secciones pedidas con `documento#ancla`, ordenadas y sin repetir; whole
	// dice que el documento se nombró también sin ancla y las absorbe.
	anchors []string
	whole   bool
}

// scanner acumula el inventario de un escaneo.
type scanner struct {
	absRoot, realRoot string
	opts              ScanOptions
	exclude           map[string]bool // rutas excluidas en minúsculas, con `/`
	inv               Inventory
	candidates        int
	seenSources       map[string]bool
	seenContext       map[string]bool
	limited           bool
}

// Scan inventaría los orígenes de requisitos previos bajo root (el workspaceRoot): solo
// lee, es determinista y no entra en openspec/, .openspec/, odd/, .git/, node_modules/,
// vendor/, testdata/ ni en directorios ocultos; por defecto tampoco en los de
// defaultExcludedDirs ni en las rutas de technical_context. Con opts.Sources inventaría
// solo esos documentos y carpetas y guarda el alcance en el inventario. No exige que
// exista openspec/. Si llega al tope de ficheros devuelve el inventario parcial junto con
// un *LimitError.
func Scan(root string, opts ScanOptions) (Inventory, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Inventory{}, fmt.Errorf("la ruta %q no es válida: %w", root, err)
	}
	info, err := os.Stat(absRoot)
	if err != nil {
		return Inventory{}, fmt.Errorf("no se puede leer el directorio %s: %w", absRoot, err)
	}
	if !info.IsDir() {
		return Inventory{}, fmt.Errorf("%s no es un directorio", absRoot)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return Inventory{}, fmt.Errorf("no se puede resolver el directorio %s: %w", absRoot, err)
	}
	sources, err := resolveSources(absRoot, realRoot, opts.Sources, scanSources)
	if err != nil {
		return Inventory{}, err
	}

	s := &scanner{
		absRoot: absRoot, realRoot: realRoot, opts: opts,
		exclude:     excludeSet(opts),
		inv:         Inventory{Schema: InventorySchema, Sources: []Source{}, ContextCandidates: []ContextCandidate{}, Warnings: []string{}},
		seenSources: map[string]bool{},
		seenContext: map[string]bool{},
	}
	if len(sources) == 0 {
		if err := s.walk(absRoot); err != nil {
			return Inventory{}, err
		}
	}
	for _, src := range sources {
		s.inv.Scope = append(s.inv.Scope, src.scopeEntries()...)
		if s.limited {
			continue
		}
		if !src.isDir {
			if err := s.addNamed(src); err != nil {
				return Inventory{}, err
			}
			continue
		}
		if err := s.walk(src.abs); err != nil {
			return Inventory{}, err
		}
	}
	sort.SliceStable(s.inv.Sources, func(i, j int) bool { return s.inv.Sources[i].Path < s.inv.Sources[j].Path })
	sort.SliceStable(s.inv.ContextCandidates, func(i, j int) bool { return s.inv.ContextCandidates[i].Path < s.inv.ContextCandidates[j].Path })
	s.inv.ProposedIDPattern = ProposePattern(s.inv.Sources)
	if s.limited {
		return s.inv, &LimitError{Limit: maxFiles}
	}
	return s.inv, nil
}

// sourceKind describe de dónde vienen las entradas de resolveSources: la etiqueta con la que
// los mensajes las nombran y si admiten un ancla `documento#ancla`.
type sourceKind struct {
	label   string
	anchors bool
}

// scanSources son las entradas de `adopt scan --source`, que admiten ancla.
var scanSources = sourceKind{label: "--source", anchors: true}

// legacySources son las entradas de `sdd.legacy_sources`: sin anclas (el legado se lee
// entero) y con la clave de axiom.yaml en los mensajes.
var legacySources = sourceKind{label: LegacySourcesKey, anchors: false}

// resolveSources valida y normaliza ScanOptions.Sources: cada ruta existe, queda dentro del
// workspace (también tras resolver enlaces), fuera de los directorios que Scan nunca
// recorre y, si es un documento, con una extensión admitida. Con kind.anchors, una entrada
// `documento#ancla` acota el documento a esa sección; el `#` es literal si existe un fichero
// con ese nombre. Sin repetidas y ordenadas.
func resolveSources(absRoot, realRoot string, raw []string, kind sourceKind) ([]scanSource, error) {
	label := kind.label
	byRel := map[string]*scanSource{}
	for _, r := range raw {
		trimmed := strings.TrimSpace(r)
		if trimmed == "" {
			return nil, fmt.Errorf("%s está vacío; indica un documento o una carpeta del workspace", label)
		}
		entry, anchor, hasAnchor := trimmed, "", false
		if kind.anchors && strings.Contains(trimmed, "#") && !literalExists(absRoot, trimmed) {
			idx := strings.LastIndex(trimmed, "#")
			entry, anchor, hasAnchor = trimmed[:idx], trimmed[idx+1:], true
			if strings.TrimSpace(anchor) == "" {
				return nil, fmt.Errorf("%s %s tiene un ancla vacía; indica `documento#ancla` o quita el `#`", label, trimmed)
			}
		}
		abs := entry
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(absRoot, filepath.FromSlash(entry))
		}
		rel, err := filepath.Rel(absRoot, filepath.Clean(abs))
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
			return nil, fmt.Errorf("%s %s queda fuera del workspace %s; indica una ruta dentro de él", label, trimmed, absRoot)
		}
		if rel == "." {
			hint := ""
			if kind == scanSources {
				hint = " (sin --source se recorre todo el workspace)"
			}
			return nil, fmt.Errorf("%s %s es el workspace entero; indica un documento o una carpeta concretos%s", label, trimmed, hint)
		}
		rel = filepath.ToSlash(rel)
		for _, part := range strings.Split(rel, "/") {
			if excludedDirs[strings.ToLower(part)] || strings.HasPrefix(part, ".") {
				return nil, fmt.Errorf("%s %s está en %s, que el escaneo nunca recorre; indica un origen fuera de openspec/, odd/ y de los directorios ocultos o de dependencias", label, trimmed, part)
			}
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("%s %s no existe o no se puede leer (%v); indica un documento o una carpeta del workspace", label, trimmed, err)
		}
		read, ok := ResolveInside(realRoot, abs)
		if !ok {
			return nil, fmt.Errorf("%s %s resuelve fuera del workspace %s por un enlace simbólico; indica una ruta dentro de él", label, trimmed, absRoot)
		}
		src := scanSource{rel: rel, abs: abs, read: read, isDir: info.IsDir()}
		if !src.isDir {
			name := path.Base(rel)
			ext := strings.ToLower(path.Ext(name))
			textual, binary := candidateKind(name)
			if !(textual || binary) || !info.Mode().IsRegular() {
				return nil, fmt.Errorf("%s %s no es un documento admitido; indica un fichero .md, .markdown, .txt, .docx, .xlsx o .pdf, o una carpeta", label, trimmed)
			}
			if hasAnchor && (ext == ".docx" || ext == ".xlsx" || ext == ".pdf") {
				return nil, fmt.Errorf("%s %s: un binario (%s) no tiene secciones y no admite ancla; nómbralo sin `#%s`", label, trimmed, ext, anchor)
			}
		} else if hasAnchor {
			return nil, fmt.Errorf("%s %s: una carpeta no admite ancla; nombra un documento (`carpeta/documento.md#%s`)", label, trimmed, anchor)
		}
		cur := byRel[rel]
		if cur == nil {
			cur = &scanSource{rel: rel, abs: abs, read: read, isDir: src.isDir}
			byRel[rel] = cur
		}
		switch {
		case !hasAnchor:
			cur.whole = true
		case !slices.Contains(cur.anchors, anchor):
			cur.anchors = append(cur.anchors, anchor)
		}
	}
	sources := make([]scanSource, 0, len(byRel))
	for _, src := range byRel {
		sort.Strings(src.anchors)
		if src.whole {
			src.anchors = nil
		}
		sources = append(sources, *src)
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].rel < sources[j].rel })
	// Un documento con ancla dentro de una carpeta del mismo alcance es ambiguo: la
	// carpeta significa «todo» y el ancla «solo esto».
	for _, src := range sources {
		if len(src.anchors) == 0 {
			continue
		}
		for _, dir := range sources {
			if dir.isDir && strings.HasPrefix(src.rel, dir.rel+"/") {
				return nil, fmt.Errorf("%s %s#%s está dentro de la carpeta `%s`, que el alcance ya recorre entera; quita una de las dos entradas", label, src.rel, src.anchors[0], dir.rel)
			}
		}
	}
	return sources, nil
}

// literalExists dice si existe un fichero o carpeta con el nombre literal de la entrada
// (relativa al workspaceRoot o absoluta), `#` incluido.
func literalExists(absRoot, entry string) bool {
	abs := entry
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(absRoot, filepath.FromSlash(entry))
	}
	_, err := os.Stat(abs)
	return err == nil
}

// excludeSet normaliza las rutas excluidas (las de --exclude y, salvo NoDefaultExcludes,
// las de technical_context) a minúsculas, con `/` y sin `/` final.
func excludeSet(opts ScanOptions) map[string]bool {
	set := map[string]bool{}
	add := func(p string) {
		clean := strings.Trim(filepath.ToSlash(filepath.Clean(filepath.FromSlash(strings.TrimSpace(p)))), "/")
		if clean != "" && clean != "." {
			set[strings.ToLower(clean)] = true
		}
	}
	for _, p := range opts.Exclude {
		add(p)
	}
	if !opts.NoDefaultExcludes {
		for _, p := range opts.ContextPaths {
			add(p)
		}
	}
	return set
}

func (s *scanner) addContext(c ContextCandidate) {
	if !s.seenContext[c.Path] {
		s.seenContext[c.Path] = true
		s.inv.ContextCandidates = append(s.inv.ContextCandidates, c)
	}
}

func (s *scanner) addSource(src Source) {
	if !s.seenSources[src.Path] {
		ProposeKinds(src.Units, path.Base(src.Path))
		s.seenSources[src.Path] = true
		s.inv.Sources = append(s.inv.Sources, src)
	}
}

// scopeEntries son las entradas del alcance de la fuente: `ruta`, o una `ruta#ancla` por
// cada sección pedida.
func (src scanSource) scopeEntries() []string {
	if len(src.anchors) == 0 {
		return []string{src.rel}
	}
	entries := make([]string, len(src.anchors))
	for i, a := range src.anchors {
		entries[i] = src.rel + "#" + a
	}
	return entries
}

// addNamed inventaría un documento nombrado con --source: siempre es un origen, aunque su
// nombre no case con el patrón de requisitos, y admite hasta maxSourceFileSize. Con anclas,
// inventaría solo esas secciones y sus subsecciones, y la huella cubre solo su texto.
func (s *scanner) addNamed(src scanSource) error {
	stat, err := os.Stat(src.read)
	if err != nil {
		return fmt.Errorf("--source %s no se puede leer (%v)", src.rel, err)
	}
	if stat.Size() > maxSourceFileSize {
		return fmt.Errorf("--source %s supera 32 MiB; divídelo en documentos menores y adopta cada uno en su cambio", src.rel)
	}
	data, err := os.ReadFile(src.read)
	if err != nil {
		return fmt.Errorf("--source %s no se puede leer (%v)", src.rel, err)
	}
	name := path.Base(src.rel)
	sum := sha256.Sum256(data)
	source := Source{Path: src.rel, SHA256: hex.EncodeToString(sum[:])}
	switch strings.ToLower(path.Ext(name)) {
	case ".docx", ".xlsx", ".pdf":
		source.Kind = KindFile
		source.Units = []Unit{{Anchor: "", Title: name, Line: 1}}
	default:
		source.Kind = KindMarkdown
		source.Units = Units(string(data), name)
		if len(src.anchors) > 0 {
			scoped, digest, err := scopeToAnchors(src, string(data), source.Units)
			if err != nil {
				return err
			}
			source.Units, source.SHA256 = scoped, digest
		}
	}
	s.addSource(source)
	return nil
}

// walk recorre una carpeta (el workspaceRoot o una de --source) con las reglas ordinarias.
// La carpeta de partida nunca se excluye.
func (s *scanner) walk(start string) error {
	walkErr := filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if p == start {
			return nil
		}
		rel, relErr := filepath.Rel(s.absRoot, p)
		if relErr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		name := d.Name()

		if d.IsDir() {
			if neverWalked(name) {
				return filepath.SkipDir
			}
			if c, ok := contextCandidate(rel, true); ok {
				s.addContext(c)
			}
			if skipDir(rel, name, s.exclude, s.opts.NoDefaultExcludes) {
				return filepath.SkipDir
			}
			return nil
		}
		if s.exclude[strings.ToLower(rel)] {
			return nil
		}

		readPath := p
		if d.Type()&fs.ModeSymlink != 0 {
			target, ok := ResolveInside(s.realRoot, p)
			if !ok {
				return nil
			}
			readPath = target
		}
		if c, ok := contextCandidate(rel, false); ok {
			s.addContext(c)
		}

		textual, binary := candidateKind(name)
		if !textual && !binary {
			return nil
		}
		s.candidates++
		if s.candidates > maxFiles {
			s.limited = true
			return filepath.SkipAll
		}
		nameMatch := sourceNamePattern.MatchString(name)
		if binary && !nameMatch {
			return nil
		}
		stat, statErr := os.Stat(readPath)
		if statErr != nil || !stat.Mode().IsRegular() {
			return nil
		}
		if stat.Size() > maxFileSize {
			if nameMatch || textual {
				s.inv.Warnings = append(s.inv.Warnings, fmt.Sprintf("%s supera 2 MiB y no se inventaría al recorrer carpetas; inventaríalo solo con --source %s (hasta 32 MiB, un cambio de adopción por documento) o divídelo", rel, pathquote.ShellWord(rel)))
			}
			return nil
		}
		data, readErr := os.ReadFile(readPath)
		if readErr != nil {
			s.inv.Warnings = append(s.inv.Warnings, fmt.Sprintf("%s no se pudo leer (%v) y no se inventaría", rel, readErr))
			return nil
		}
		sum := sha256.Sum256(data)
		source := Source{Path: rel, SHA256: hex.EncodeToString(sum[:])}
		if binary {
			source.Kind = KindFile
			source.Units = []Unit{{Anchor: "", Title: name, Line: 1}}
			s.addSource(source)
			return nil
		}
		text := string(data)
		if !nameMatch && len(foreignIDs(text)) == 0 {
			return nil
		}
		source.Kind = KindMarkdown
		source.Units = Units(text, name)
		s.addSource(source)
		return nil
	})
	if walkErr != nil {
		return fmt.Errorf("no se pudo recorrer %s: %w", start, walkErr)
	}
	return nil
}

// neverWalked dice si un directorio no se recorre nunca: los de excludedDirs y los ocultos.
func neverWalked(name string) bool {
	return excludedDirs[strings.ToLower(name)] || strings.HasPrefix(name, ".")
}

// skipDir dice si un recorrido no entra en un directorio (rel relativa al workspaceRoot, con
// `/`): los de neverWalked, las rutas de exclude y, salvo noDefaults, los de
// defaultExcludedDirs. La carpeta de partida del recorrido nunca se pregunta. Lo comparten
// scanner.walk y walkLegacy para que ambos recorridos excluyan lo mismo.
func skipDir(rel, name string, exclude map[string]bool, noDefaults bool) bool {
	return neverWalked(name) || exclude[strings.ToLower(rel)] || (!noDefaults && defaultExcludedDirs[strings.ToLower(name)])
}

// candidateKind clasifica un fichero por su extensión: de texto (.md, .markdown, .txt) o
// binario (.docx, .xlsx, .pdf). Los .txt de herramientas (toolingTextNames) no son candidatos.
func candidateKind(name string) (textual, binary bool) {
	ext := strings.ToLower(path.Ext(name))
	textual = ext == ".md" || ext == ".markdown" || ext == ".txt"
	binary = ext == ".docx" || ext == ".xlsx" || ext == ".pdf"
	if ext == ".txt" && toolingTextNames.MatchString(name) {
		return false, false
	}
	return textual, binary
}

// ResolveInside resuelve un enlace simbólico y solo lo acepta si su destino está dentro
// de realRoot (el directorio raíz con sus enlaces ya resueltos).
func ResolveInside(realRoot, link string) (string, bool) {
	target, err := filepath.EvalSymlinks(link)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(realRoot, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", false
	}
	return target, true
}

// contextCandidate dice si una ruta relativa (con `/`) es un candidato a `technical_context`:
// ARCHITECTURE.md y docs/arquitectura*, docs/architecture*, docs/design* como maintained;
// adr/, docs/adr/ y docs/decisions/ como reference. Un directorio lleva `/` final.
func contextCandidate(rel string, isDir bool) (ContextCandidate, bool) {
	lower := strings.ToLower(rel)
	suffix := ""
	if isDir {
		suffix = "/"
		switch lower {
		case "adr", "docs/adr", "docs/decisions":
			return ContextCandidate{Path: rel + suffix, Mode: ModeReference, Reason: "registro de decisiones de arquitectura"}, true
		}
	}
	if !isDir && lower == "architecture.md" {
		return ContextCandidate{Path: rel, Mode: ModeMaintained, Reason: "documento de arquitectura"}, true
	}
	if dir, base := path.Split(lower); dir == "docs/" {
		for _, prefix := range []string{"arquitectura", "architecture", "design"} {
			if strings.HasPrefix(base, prefix) {
				return ContextCandidate{Path: rel + suffix, Mode: ModeMaintained, Reason: "documentación de arquitectura o diseño"}, true
			}
		}
	}
	return ContextCandidate{}, false
}

// foreignIDs devuelve, ordenados y sin repetir, los identificadores ajenos del texto
// (`RF-120`…), descartando los `REQ-n.m` de OpenSpec (los que siguen con `.<dígito>`).
func foreignIDs(text string) []string {
	seen := map[string]bool{}
	var ids []string
	for _, m := range foreignIDPattern.FindAllStringIndex(text, -1) {
		rest := text[m[1]:]
		if len(rest) >= 2 && rest[0] == '.' && rest[1] >= '0' && rest[1] <= '9' {
			continue
		}
		id := text[m[0]:m[1]]
		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	return ids
}

// Units devuelve las unidades de un documento Markdown: sus encabezados ATX H1–H3 fuera
// de vallas, cada uno con su ancla y los identificadores ajenos de su sección (hasta el
// siguiente encabezado H1–H3); la primera unidad suma los del texto anterior al primer
// encabezado. Sin encabezados, el fichero entero es una unidad de ancla
// vacía y título fallbackTitle. Lo comparten Scan y Check, de modo que el ancla de un
// `Origen:` se resuelve con el mismo algoritmo que la generó.
func Units(text, fallbackTitle string) []Unit {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	slugs := newSlugger()
	var units []Unit
	var sections []*strings.Builder
	var lead strings.Builder // texto anterior al primer encabezado
	fence := ""
	for i, line := range lines {
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			marker := m[1][:1]
			switch {
			case fence == "":
				fence = marker
			case fence == marker:
				fence = ""
			}
		} else if fence == "" {
			if m := atxHeading.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[2]) != "" {
				title := strings.TrimSpace(m[2])
				units = append(units, Unit{Anchor: slugs.next(title), Title: title, Line: i + 1, level: len(m[1])})
				sections = append(sections, &strings.Builder{})
			}
		}
		if len(sections) > 0 {
			sections[len(sections)-1].WriteString(line)
			sections[len(sections)-1].WriteByte('\n')
		} else {
			lead.WriteString(line)
			lead.WriteByte('\n')
		}
	}
	if len(units) == 0 {
		return []Unit{{Anchor: "", Title: fallbackTitle, Line: 1, ForeignIDs: foreignIDs(text)}}
	}
	for i := range units {
		units[i].ForeignIDs = foreignIDs(sections[i].String())
	}
	// El texto anterior al primer encabezado no es de ninguna sección: sus identificadores
	// van a la primera unidad para que no desaparezcan del inventario (H-134).
	units[0].ForeignIDs = foreignIDs(lead.String() + sections[0].String())
	return units
}

// scopeToAnchors acota las unidades de un documento a las secciones de src.anchors y calcula
// la huella de esas secciones. Un ancla inexistente es un error que nombra la entrada y
// lista las anclas válidas.
func scopeToAnchors(src scanSource, text string, units []Unit) ([]Unit, string, error) {
	scoped, err := SectionUnits(units, src.anchors)
	if err == nil {
		var digest string
		if digest, err = SectionDigest(text, src.anchors); err == nil {
			return scoped, digest, nil
		}
	}
	var anchorErr *AnchorError
	if errors.As(err, &anchorErr) {
		return nil, "", fmt.Errorf("--source %s#%s: %v; consulta la lista completa con `axiom archive adopt scan --source %s`", src.rel, anchorErr.Missing[0], anchorErr, src.rel)
	}
	return nil, "", err
}
