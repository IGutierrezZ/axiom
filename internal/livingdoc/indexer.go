package livingdoc

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

var (
	titleRegex    = regexp.MustCompile(`^#\s+(.+)$`)
	scenarioRegex = regexp.MustCompile(`^####\s+Scenario:\s*(.+)$`)
)

// Indexer analiza especificaciones canónicas y compila el índice maestro. Lee el
// identificador de un requisito con el patrón del proyecto (reqid.Pattern; el valor cero
// es el patrón por defecto, `REQ-<n>.<m>`).
type Indexer struct {
	pattern       reqid.Pattern
	specDocuments []string // tipos de documento tipado activados (sdd.spec_documents)
	documentsRoot string   // raíz de las rutas de los documentos tipados: la carpeta maestra
}

// NewIndexer crea una nueva instancia del indexador de documentación viva.
func NewIndexer() *Indexer {
	return &Indexer{}
}

// WithPattern devuelve una copia del indexador que lee los identificadores con el patrón
// dado; el indexador original no cambia.
func (idx *Indexer) WithPattern(p reqid.Pattern) *Indexer {
	clone := *idx
	clone.pattern = p
	return &clone
}

// ScanSpecs recorre el directorio raíz de especificaciones vivas e indexa cada spec.md.
func (idx *Indexer) ScanSpecs(specsRoot string) (*LivingCatalog, []string, error) {
	catalog := &LivingCatalog{
		Specs:    make([]LivingSpecEntry, 0),
		LastSync: time.Now().UTC(),
	}
	var allWarnings []string

	if fi, err := os.Stat(specsRoot); err != nil || !fi.IsDir() {
		return catalog, nil, nil
	}

	err := filepath.WalkDir(specsRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}

		if d.Name() == "spec.md" {
			info, err := d.Info()
			modTime := time.Now()
			if err == nil {
				modTime = info.ModTime()
			}

			domain := filepath.Base(filepath.Dir(path))
			entry, warnings, err := idx.ParseSpecFile(path, domain, modTime)
			if err == nil && entry != nil {
				catalog.Specs = append(catalog.Specs, *entry)
				catalog.TotalRequirements += len(entry.Requirements)
				catalog.TotalScenarios += entry.TotalScenarios
				allWarnings = append(allWarnings, warnings...)
			}
		}

		return nil
	})

	if err != nil {
		return nil, nil, err
	}

	if len(idx.specDocuments) > 0 {
		allWarnings = append(allWarnings, idx.attachTypedDocuments(specsRoot, catalog)...)
	}

	sort.Slice(catalog.Specs, func(i, j int) bool {
		return catalog.Specs[i].Domain < catalog.Specs[j].Domain
	})

	return catalog, allWarnings, nil
}

// ParseSpecFile lee y analiza sintácticamente un archivo spec.md.
func (idx *Indexer) ParseSpecFile(filePath, domain string, modTime time.Time) (*LivingSpecEntry, []string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, err
	}

	entry, warnings := idx.ParseSpecContent(string(content), domain, filePath, modTime)
	return entry, warnings, nil
}

// ParseSpecContent analiza el texto Markdown de una especificación extrayendo sus requerimientos y escenarios.
func (idx *Indexer) ParseSpecContent(content, domain, filePath string, modTime time.Time) (*LivingSpecEntry, []string) {
	entry := &LivingSpecEntry{
		Domain:       domain,
		FilePath:     filepath.ToSlash(filePath),
		Requirements: make([]RequirementMeta, 0),
		LastModified: modTime,
	}
	if idx.documentsRoot != "" {
		entry.Path = relativeTo(idx.documentsRoot, filePath)
	}
	var warnings []string

	scanner := bufio.NewScanner(strings.NewReader(content))
	lineNum := 0
	var currentReq *RequirementMeta

	for scanner.Scan() {
		lineNum++
		line := strings.TrimRight(scanner.Text(), "\r\n")
		trimmed := strings.TrimSpace(line)

		// 1. Título principal
		if entry.Title == "" && strings.HasPrefix(trimmed, "# ") {
			if match := titleRegex.FindStringSubmatch(trimmed); len(match) > 1 {
				entry.Title = strings.TrimSpace(match[1])
			}
			continue
		}

		// 2. Requerimiento canónico
		if strings.HasPrefix(trimmed, "### Requirement:") {
			if currentReq != nil {
				if len(currentReq.Scenarios) == 0 {
					warnings = append(warnings, fmt.Sprintf("Dominio '%s': Requerimiento '%s' (%s) no tiene escenarios BDD asociados", domain, currentReq.Title, currentReq.ID))
				}
				entry.Requirements = append(entry.Requirements, *currentReq)
			}

			reqID := ""
			reqTitle := strings.TrimPrefix(trimmed, "### Requirement:")
			reqTitle = strings.TrimSpace(reqTitle)

			// Lectura laxa: un `(<literal inicial>…)` final se toma como identificador sin
			// validarlo; el resto del título es el nombre.
			if rest, candidate, ok := idx.pattern.TrailingCandidate(reqTitle); ok {
				reqTitle, reqID = strings.TrimSpace(rest), candidate
			}

			if reqID == "" {
				// Sin identificador, el sintético queda fuera del espacio válido de cualquier
				// patrón (RF-RID-06).
				reqID = reqid.Synthetic(domain, len(entry.Requirements)+1)
			}

			currentReq = &RequirementMeta{
				ID:         reqID,
				Title:      reqTitle,
				Scenarios:  make([]string, 0),
				LineNumber: lineNum,
			}
			continue
		}

		// 3. Escenario BDD
		if currentReq != nil && strings.HasPrefix(trimmed, "#### Scenario:") {
			if match := scenarioRegex.FindStringSubmatch(trimmed); len(match) > 1 {
				scName := strings.TrimSpace(match[1])
				currentReq.Scenarios = append(currentReq.Scenarios, scName)
				entry.TotalScenarios++
			}
			continue
		}

		// 4. Capturar descripción inicial
		if entry.Description == "" && currentReq == nil && trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.HasPrefix(trimmed, "---") && !strings.HasPrefix(trimmed, ">") {
			entry.Description = trimmed
		}
	}

	if currentReq != nil {
		if len(currentReq.Scenarios) == 0 {
			warnings = append(warnings, fmt.Sprintf("Dominio '%s': Requerimiento '%s' (%s) no tiene escenarios BDD asociados", domain, currentReq.Title, currentReq.ID))
		}
		entry.Requirements = append(entry.Requirements, *currentReq)
	}

	if entry.Title == "" {
		entry.Title = domain
	}

	return entry, warnings
}
