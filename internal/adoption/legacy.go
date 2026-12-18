package adoption

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// LegacySourcesKey es la clave de axiom.yaml que declara los orígenes del legado; los
// mensajes de su lectura la nombran en lugar de `--source`.
const LegacySourcesKey = "sdd.legacy_sources"

// maxLegacyBinaryExamples es cuántos binarios nombra el aviso que los resume.
const maxLegacyBinaryExamples = 3

// LegacyRead es el resultado de leer el legado: los identificadores y los avisos de lo que
// no se pudo leer.
type LegacyRead struct {
	IDs      []string
	Warnings []string
}

// legacyFile es un fichero candidato del legado, relativo al workspaceRoot y con `/`.
type legacyFile struct {
	Rel    string
	Read   string // ruta que se lee (el destino si es un enlace simbólico)
	Binary bool
}

// walkLegacy resuelve las entradas de `sdd.legacy_sources` (documentos o carpetas, sin
// anclas) y visita cada fichero candidato una vez. A diferencia de Scan no tiene tope de
// candidatos ni filtro de origen (nombre de requisito o identificadores ajenos): todo
// fichero de texto o binario admitido es candidato. Excluye lo mismo que el escaneo
// (skipDir) más las rutas de technical_context, y resuelve los enlaces con ResolveInside.
// Solo una entrada inválida es un error.
func walkLegacy(root string, sources, contextPaths []string, visit func(legacyFile)) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("la ruta %q no es válida: %w", root, err)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return fmt.Errorf("no se puede resolver el directorio %s: %w", absRoot, err)
	}
	resolved, err := resolveSources(absRoot, realRoot, sources, legacySources)
	if err != nil {
		return err
	}
	exclude := excludeSet(ScanOptions{ContextPaths: contextPaths})
	seen := map[string]bool{}
	emit := func(rel, read string, binary bool) {
		if !seen[rel] {
			seen[rel] = true
			visit(legacyFile{Rel: rel, Read: read, Binary: binary})
		}
	}
	for _, src := range resolved {
		if !src.isDir {
			_, binary := candidateKind(path.Base(src.rel))
			emit(src.rel, src.read, binary)
			continue
		}
		start := src.abs
		_ = filepath.WalkDir(start, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if p == start {
				return nil
			}
			rel, relErr := filepath.Rel(absRoot, p)
			if relErr != nil {
				return nil
			}
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if skipDir(rel, d.Name(), exclude, false) {
					return filepath.SkipDir
				}
				return nil
			}
			if exclude[strings.ToLower(rel)] {
				return nil
			}
			textual, binary := candidateKind(d.Name())
			if !textual && !binary {
				return nil
			}
			read := p
			if d.Type()&fs.ModeSymlink != 0 {
				target, ok := ResolveInside(realRoot, p)
				if !ok {
					return nil
				}
				read = target
			}
			if stat, statErr := os.Stat(read); statErr != nil || !stat.Mode().IsRegular() {
				return nil
			}
			emit(rel, read, binary)
			return nil
		})
	}
	return nil
}

// LegacyIDs devuelve, ordenados y sin repetir, los identificadores válidos para pattern que
// aparecen en los orígenes de sources (`sdd.legacy_sources`: documentos o carpetas
// relativos a root con requisitos del legado aún no adoptados), junto con los avisos de lo
// que no se pudo leer. Lee todo fichero de texto de hasta 32 MiB (maxSourceFileSize), sin
// tope de ficheros ni filtro de nombre, y reconoce los identificadores con el patrón del
// proyecto (todas sus plantillas), de modo que `RF-5008-01` o `KV-001` cuentan enteros. Un
// fichero mayor o ilegible se omite con aviso; los binarios (.docx, .xlsx, .pdf) no aportan
// identificadores y se resumen en un aviso. Solo una entrada inválida es un error.
func LegacyIDs(root string, sources, contextPaths []string, pattern reqid.Pattern) (LegacyRead, error) {
	var out LegacyRead
	seen := map[string]bool{}
	var binaries []string
	err := walkLegacy(root, sources, contextPaths, func(f legacyFile) {
		if f.Binary {
			binaries = append(binaries, f.Rel)
			return
		}
		stat, err := os.Stat(f.Read)
		if err != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s no se pudo leer (%v) y sus requisitos no ocupan números", f.Rel, err))
			return
		}
		if stat.Size() > maxSourceFileSize {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s supera 32 MiB y no se lee: sus requisitos no ocupan números; divídelo en documentos menores", f.Rel))
			return
		}
		data, err := os.ReadFile(f.Read)
		if err != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s no se pudo leer (%v) y sus requisitos no ocupan números", f.Rel, err))
			return
		}
		valid, _ := pattern.Scan(string(data))
		for _, id := range valid {
			if !seen[id] {
				seen[id] = true
				out.IDs = append(out.IDs, id)
			}
		}
	})
	if err != nil {
		return LegacyRead{}, err
	}
	sort.Strings(out.IDs)
	if len(binaries) > 0 {
		out.Warnings = append(out.Warnings, legacyBinariesNote(binaries))
	}
	return out, nil
}

// legacyBinariesNote resume los binarios del legado: el recuento y hasta tres ejemplos.
func legacyBinariesNote(binaries []string) string {
	sort.Strings(binaries)
	examples := binaries
	more := ""
	if len(examples) > maxLegacyBinaryExamples {
		examples, more = examples[:maxLegacyBinaryExamples], ", …"
	}
	if len(binaries) == 1 {
		return fmt.Sprintf("1 binario del legado (.docx, .xlsx, .pdf) no se lee y sus requisitos no ocupan números: %s", examples[0])
	}
	return fmt.Sprintf("%d binarios del legado (.docx, .xlsx, .pdf) no se leen y sus requisitos no ocupan números: %s%s", len(binaries), strings.Join(examples, ", "), more)
}

// LegacyAudit son los avisos de `sdd.legacy_sources`, ya redactados. Problems son errores de la
// declaración (una entrada ausente, fuera del workspace o que no se puede recorrer) y Notes,
// información sobre un legado bien declarado (una carpeta de más de maxFiles candidatos y los
// binarios que no se leen): `doctor` no degrada su estado por ellas (H-149).
type LegacyAudit struct {
	Problems []string
	Notes    []string
}

// Warnings devuelve todos los avisos, primero los problemas, para `workspace validate`; nil si
// no hay ninguno.
func (a LegacyAudit) Warnings() []string {
	if len(a.Problems)+len(a.Notes) == 0 {
		return nil
	}
	return append(append([]string{}, a.Problems...), a.Notes...)
}

// AuditLegacy revisa cada entrada de `sdd.legacy_sources` por separado, sin leer contenido, y
// devuelve los avisos ya redactados para `workspace validate` y `doctor`: como problema, una
// entrada ausente o inválida; como nota, una carpeta con más de maxFiles candidatos (la
// condición con la que `adopt scan --source` falla con LimitError; `archive-integrate` la lee
// entera, así que solo informa) y los binarios que no se leen. Cuenta los candidatos de cada
// entrada y deja de contar al superar maxFiles, aunque sigue recorriendo para listar los
// binarios.
func AuditLegacy(root string, sources, contextPaths []string) LegacyAudit {
	var audit LegacyAudit
	for _, entry := range sources {
		candidates := 0
		var binaries []string
		err := walkLegacy(root, []string{entry}, contextPaths, func(f legacyFile) {
			if candidates <= maxFiles {
				candidates++
			}
			if f.Binary {
				binaries = append(binaries, f.Rel)
			}
		})
		if err != nil {
			audit.Problems = append(audit.Problems, err.Error())
			continue
		}
		if candidates > maxFiles {
			audit.Notes = append(audit.Notes, fmt.Sprintf("%s: `%s` tiene más de %d ficheros candidatos; `archive-integrate` la lee entera, pero `axiom archive adopt scan --source %s` no puede inventariarla de una vez: adóptala por subcarpetas o por secciones (`--source <documento>#<ancla>`)", LegacySourcesKey, entry, maxFiles, entry))
		}
		if len(binaries) > 0 {
			audit.Notes = append(audit.Notes, fmt.Sprintf("%s: `%s`: %s", LegacySourcesKey, entry, legacyBinariesNote(binaries)))
		}
	}
	return audit
}
