package livingdoc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// SpecDocument es un documento de spec tipado de una capacidad (H-95, RF-SPD-02).
type SpecDocument struct {
	Type         string      `json:"type"`  // nombre de la lista cerrada: glosario, flujos…
	Title        string      `json:"title"` // workspace.SpecDocumentType.Title
	Path         string      `json:"path"`  // relativa a la raíz del workspace, con '/'
	Entries      []EntryMeta `json:"entries"`
	LastModified time.Time   `json:"last_modified"`
	Content      string      `json:"content,omitempty"` // solo en GetSpecDetail
}

// EntryMeta es una entrada `### <Título>` de un documento tipado, sin su cuerpo.
type EntryMeta struct {
	Title      string `json:"title"`
	LineNumber int    `json:"line_number"`
}

// WithSpecDocuments devuelve una copia del indexador que lista los documentos tipados de
// los tipos dados (sdd.spec_documents), con sus rutas relativas a root, la carpeta maestra
// del workspace (H-141); el indexador original no cambia. Sin tipos, el catálogo es el de
// siempre.
func (idx *Indexer) WithSpecDocuments(types []string, root string) *Indexer {
	clone := *idx
	clone.specDocuments = append([]string(nil), types...)
	clone.documentsRoot = root
	return &clone
}

// attachTypedDocuments añade los documentos tipados activados a cada capacidad
// (subdirectorio de primer nivel de specsRoot): a la entrada de su spec.md si existe o a
// una entrada nueva sin requisitos. Devuelve los avisos, en orden determinista.
func (idx *Indexer) attachTypedDocuments(specsRoot string, catalog *LivingCatalog) []string {
	dirs, err := os.ReadDir(specsRoot)
	if err != nil {
		return nil
	}
	var warnings []string
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		docs, docWarnings := idx.readTypedDocuments(specsRoot, d.Name(), false)
		warnings = append(warnings, docWarnings...)
		if len(docs) == 0 {
			continue
		}
		specPath := filepath.ToSlash(filepath.Clean(filepath.Join(specsRoot, d.Name(), "spec.md")))
		attached := false
		for i := range catalog.Specs {
			if filepath.ToSlash(filepath.Clean(catalog.Specs[i].FilePath)) == specPath {
				catalog.Specs[i].Documents = docs
				attached = true
				break
			}
		}
		if !attached {
			catalog.Specs = append(catalog.Specs, typedOnlyEntry(d.Name(), docs))
		}
	}
	return warnings
}

// readTypedDocuments lee, en el orden de la lista cerrada, los `<tipo>.md` de una
// capacidad. Sin tipos activados devuelve nil, nil sin tocar el disco. Un tipo no activado
// cuyo fichero existe solo genera un aviso: no se lee ni se lista.
func (idx *Indexer) readTypedDocuments(specsRoot, domain string, withContent bool) ([]SpecDocument, []string) {
	if len(idx.specDocuments) == 0 {
		return nil, nil
	}
	active := make(map[string]bool, len(idx.specDocuments))
	for _, name := range idx.specDocuments {
		active[name] = true
	}
	var docs []SpecDocument
	var warnings []string
	for _, t := range workspace.SpecDocumentTypes() {
		file := filepath.Join(specsRoot, domain, t.Name+".md")
		rel := relativeTo(idx.documentsRoot, file)
		info, err := os.Stat(file)
		if !active[t.Name] {
			if err == nil {
				warnings = append(warnings, fmt.Sprintf("`%s` es un documento tipado de un tipo que el proyecto no activa en sdd.spec_documents (axiom.yaml): no se lista; añade %s a sdd.spec_documents o retira el fichero", rel, t.Name))
			}
			continue
		}
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil && info.IsDir() {
			err = errors.New("es un directorio")
		}
		var data []byte
		if err == nil {
			data, err = os.ReadFile(file)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("`%s` no se puede leer (%v): no se lista", rel, err))
			continue
		}
		text := string(data)
		parsed := openspecdoc.ParseEntries(text)
		entries := make([]EntryMeta, 0, len(parsed))
		for _, e := range parsed {
			entries = append(entries, EntryMeta{Title: e.Name, LineNumber: e.Line})
		}
		doc := SpecDocument{
			Type:         t.Name,
			Title:        t.Title,
			Path:         rel,
			Entries:      entries,
			LastModified: info.ModTime(),
		}
		if withContent {
			doc.Content = text
		}
		docs = append(docs, doc)
	}
	return docs, warnings
}

// relativeTo devuelve file relativo a root, la carpeta maestra del workspace, y con '/': en
// un multirepo la ruta empieza por el repositorio de specs (H-141). Sin raíz, o si no se
// puede relativizar, devuelve file entero.
func relativeTo(root, file string) string {
	if root == "" {
		return filepath.ToSlash(file)
	}
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return filepath.ToSlash(file)
	}
	return filepath.ToSlash(rel)
}

// typedOnlyEntry es la entrada de una capacidad que solo tiene documentos tipados: sin
// requisitos ni escenarios, con la modificación más reciente de sus documentos.
func typedOnlyEntry(domain string, docs []SpecDocument) LivingSpecEntry {
	entry := LivingSpecEntry{
		Domain:       domain,
		Title:        domain,
		Requirements: make([]RequirementMeta, 0),
		Documents:    docs,
	}
	for _, d := range docs {
		if d.LastModified.After(entry.LastModified) {
			entry.LastModified = d.LastModified
		}
	}
	return entry
}
