package adoption

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
)

var (
	// planWorkDirs son las carpetas de trabajo del legado que el plan de áreas no recorre:
	// incrementos, bugs, prompts y artefactos no son documentos de requisitos de primer nivel
	// (H-97).
	planWorkDirs = regexp.MustCompile(`(?i)^(increments?|incrementos?|bugs?|prompts?|artifacts?|artefactos?)$`)
	// planWorkFiles son los ficheros de trabajo que el plan de áreas no propone como orígenes.
	planWorkFiles = regexp.MustCompile(`(?i)changelog|checklist|prompt`)
)

// PlanOptions acota el plan de adopción del legado.
type PlanOptions struct {
	// LegacySources son las entradas de `sdd.legacy_sources`; sin ellas, el plan parte de la
	// raíz del workspace.
	LegacySources []string
}

// planner acumula el inventario del plan de adopción.
type planner struct {
	absRoot, realRoot string
	inv               Inventory
	candidates        int
	limited           bool
	seenSources       map[string]bool
	seenContext       map[string]bool
}

// Plan inventaría los orígenes que el alta propone adoptar por áreas (RF-HUB-10, H-32, H-97):
// los documentos de `sdd.legacy_sources` y los documentos de primer nivel de sus carpetas o,
// sin legado declarado, los del workspace. Un documento de primer nivel es un origen que está
// directamente en una carpeta: si una carpeta tiene alguno, el plan no baja a sus subcarpetas;
// si no, baja. La raíz del workspace siempre baja. No recorre las carpetas de incrementos,
// bugs, prompts ni artefactos ni propone ficheros de changelog, checklist o prompts, además de
// las exclusiones por defecto de Scan; lee cada documento hasta 32 MiB. Una entrada del legado
// que no se puede resolver es un aviso y el plan parte de la raíz. Si llega al tope de ficheros
// devuelve el inventario parcial junto con un *LimitError.
func Plan(root string, opts PlanOptions) (Inventory, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Inventory{}, fmt.Errorf("la ruta %q no es válida: %w", root, err)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return Inventory{}, fmt.Errorf("no se puede resolver el directorio %s: %w", absRoot, err)
	}
	p := &planner{
		absRoot: absRoot, realRoot: realRoot,
		inv:         Inventory{Schema: InventorySchema, Sources: []Source{}, ContextCandidates: []ContextCandidate{}, Warnings: []string{}},
		seenSources: map[string]bool{},
		seenContext: map[string]bool{},
	}
	var sources []scanSource
	if len(opts.LegacySources) > 0 {
		sources, err = resolveSources(absRoot, realRoot, opts.LegacySources, legacySources)
		if err != nil {
			p.inv.Warnings = append(p.inv.Warnings, fmt.Sprintf("%v; el plan de áreas parte de todo el workspace", err))
			sources = nil
		}
	}
	if len(sources) == 0 {
		p.visit(absRoot, true)
	}
	for _, src := range sources {
		if p.limited {
			break
		}
		if src.isDir {
			p.visit(src.abs, false)
			continue
		}
		p.addDocument(src.rel, src.read, true)
	}
	sort.SliceStable(p.inv.Sources, func(i, j int) bool { return p.inv.Sources[i].Path < p.inv.Sources[j].Path })
	sort.SliceStable(p.inv.ContextCandidates, func(i, j int) bool { return p.inv.ContextCandidates[i].Path < p.inv.ContextCandidates[j].Path })
	p.inv.ProposedIDPattern = ProposePattern(p.inv.Sources)
	if p.limited {
		return p.inv, &LimitError{Limit: maxFiles}
	}
	return p.inv, nil
}

// visit toma los documentos de primer nivel de dir y baja a sus subcarpetas si no tiene
// ninguno, o siempre con descend (la raíz del workspace). dir es absoluta y está dentro del
// workspace que eligió la persona (pathsafe.LocalPath).
func (p *planner) visit(dir string, descend bool) {
	dir, err := pathsafe.LocalPath(dir)
	if err != nil {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	found := false
	var subdirs []string
	for _, e := range entries {
		if p.limited {
			return
		}
		abs := filepath.Join(dir, e.Name())
		rel, relErr := filepath.Rel(p.absRoot, abs)
		if relErr != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		name := e.Name()
		if e.IsDir() {
			if c, ok := contextCandidate(rel, true); ok {
				p.addContext(c)
			}
			if !skipDir(rel, name, nil, false) && !planWorkDirs.MatchString(name) {
				subdirs = append(subdirs, abs)
			}
			continue
		}
		if c, ok := contextCandidate(rel, false); ok {
			p.addContext(c)
		}
		if planWorkFiles.MatchString(name) {
			continue
		}
		textual, binary := candidateKind(name)
		if !textual && !binary {
			continue
		}
		p.candidates++
		if p.candidates > maxFiles {
			p.limited = true
			return
		}
		read := abs
		if e.Type()&fs.ModeSymlink != 0 {
			target, ok := ResolveInside(p.realRoot, abs)
			if !ok {
				continue
			}
			read = target
		}
		if p.addDocument(rel, read, false) {
			found = true
		}
	}
	if found && !descend {
		return
	}
	for _, sub := range subdirs {
		p.visit(sub, false)
	}
}

// addDocument inventaría un documento entero, hasta maxSourceFileSize. Uno declarado en
// `sdd.legacy_sources` es siempre un origen; el resto, si su nombre casa con el patrón de
// requisitos o, siendo de texto, cita identificadores ajenos. Dice si lo añadió.
func (p *planner) addDocument(rel, read string, declared bool) bool {
	name := path.Base(rel)
	textual, binary := candidateKind(name)
	nameMatch := sourceNamePattern.MatchString(name)
	if !declared && binary && !nameMatch {
		return false
	}
	read, err := pathsafe.LocalPath(read)
	if err != nil {
		return false
	}
	stat, err := os.Stat(read)
	if err != nil || !stat.Mode().IsRegular() {
		return false
	}
	if stat.Size() > maxSourceFileSize {
		p.inv.Warnings = append(p.inv.Warnings, fmt.Sprintf("%s supera 32 MiB y no se inventaría; divídelo en documentos menores y adopta cada uno en su cambio", rel))
		return false
	}
	data, err := os.ReadFile(read)
	if err != nil {
		p.inv.Warnings = append(p.inv.Warnings, fmt.Sprintf("%s no se pudo leer (%v) y no se inventaría", rel, err))
		return false
	}
	sum := sha256.Sum256(data)
	source := Source{Path: rel, SHA256: hex.EncodeToString(sum[:])}
	if binary || !textual {
		source.Kind = KindFile
		source.Units = []Unit{{Anchor: "", Title: name, Line: 1}}
	} else {
		text := string(data)
		if !declared && !nameMatch && len(foreignIDs(text)) == 0 {
			return false
		}
		source.Kind = KindMarkdown
		source.Units = Units(text, name)
	}
	if p.seenSources[source.Path] {
		return true
	}
	p.seenSources[source.Path] = true
	p.inv.Sources = append(p.inv.Sources, source)
	return true
}

func (p *planner) addContext(c ContextCandidate) {
	if !p.seenContext[c.Path] {
		p.seenContext[c.Path] = true
		p.inv.ContextCandidates = append(p.inv.ContextCandidates, c)
	}
}

// Area es un área de adopción del plan: una sección H2 de un documento Markdown
// (`documento#ancla`) o un documento entero. Source es el valor de `--source`.
type Area struct {
	Source   string `json:"source"`
	Document string `json:"document"`
	Title    string `json:"title"`
	Units    int    `json:"units"`
}

// PlanAreas propone las áreas de adopción de un inventario recién escaneado (H-32): una por
// sección H2 de cada origen Markdown, con sus subsecciones; detrás, la de su preámbulo
// (`#:preambulo`, las unidades fuera de toda H2) cuando lo tiene (H-134); y una por documento
// entero cuando no tiene secciones H2 o no es Markdown. Conserva el orden del inventario y de
// cada documento.
func PlanAreas(inv Inventory) []Area {
	areas := []Area{}
	for _, src := range inv.Sources {
		before := len(areas)
		if src.Kind == KindMarkdown {
			for i, u := range src.Units {
				if u.level == 2 {
					areas = append(areas, Area{Source: src.Path + "#" + u.Anchor, Document: src.Path, Title: u.Title, Units: sectionEnd(src.Units, i) - i})
				}
			}
			if units, err := SectionUnits(src.Units, []string{PreambleAnchor}); err == nil {
				areas = append(areas, Area{Source: src.Path + "#" + PreambleAnchor, Document: src.Path, Title: "Preámbulo", Units: len(units)})
			}
		}
		if len(areas) == before {
			areas = append(areas, Area{Source: src.Path, Document: src.Path, Title: path.Base(src.Path), Units: len(src.Units)})
		}
	}
	return areas
}
