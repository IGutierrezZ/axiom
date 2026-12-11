package livingdoc

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Service provee la interfaz unificada para operaciones de documentación viva.
//
// El servicio no guarda rutas: conserva solo el directorio de partida y resuelve
// el planning home con workspace.Locate en cada llamada pública (RF-PLH-10,
// D-07). El dashboard y la TUI viven mucho tiempo, y una raíz cacheada en el
// constructor quedaría obsoleta si el proyecto cambia entre dos llamadas.
type Service struct {
	start       string
	indexer     *Indexer
	synthesizer *Synthesizer
}

// NewService inicializa una nueva instancia del servicio de documentación viva.
// start es el directorio de partida de la resolución del planning home; no es
// necesario que sea la raíz del workspace.
func NewService(start string, indexer *Indexer, synthesizer *Synthesizer) *Service {
	if start == "" {
		start = "."
	}
	if indexer == nil {
		indexer = NewIndexer()
	}
	if synthesizer == nil {
		synthesizer = NewSynthesizer(indexer)
	}

	return &Service{
		start:       start,
		indexer:     indexer,
		synthesizer: synthesizer,
	}
}

// resolve localiza el planning home desde el directorio de partida. Un fallo de
// Locate se propaga tal cual: nombra la causa y una continuación accionable.
func (s *Service) resolve() (workspace.Location, error) {
	return workspace.Locate(s.start)
}

// indexerFor devuelve el indexador del servicio con el patrón de identificadores del
// workspace de loc (RF-RID-01). livingdoc es informativo y nunca falla por el patrón: si no es
// accesible (bloque `sdd:` inválido o configuración ilegible) indexa con el patrón por
// defecto y devuelve un aviso que nombra el error y la continuación (RF-RID-08).
func (s *Service) indexerFor(loc workspace.Location) (*Indexer, string) {
	pattern, err := loc.Declarations.IDPattern()
	if err != nil {
		master := loc.Master
		if master == "" {
			master = loc.WorkspaceRoot
		}
		warning := fmt.Sprintf("El patrón de identificadores de requisito no es accesible (%v); se indexa con el patrón por defecto %s hasta que lo corrijas con `axiom workspace validate --path %s`",
			err, reqid.Default().Template(), pathquote.Quote(master))
		return s.indexer.WithPattern(reqid.Default()).WithSpecDocuments(specDocumentTypesOf(loc), documentsRootOf(loc)), warning
	}
	return s.indexer.WithPattern(pattern).WithSpecDocuments(specDocumentTypesOf(loc), documentsRootOf(loc)), ""
}

// documentsRootOf es la raíz de las rutas de los documentos tipados: la carpeta maestra del
// workspace, que en un multirepo contiene el repositorio de specs (H-141).
func documentsRootOf(loc workspace.Location) string {
	if loc.Master != "" {
		return loc.Master
	}
	return loc.WorkspaceRoot
}

// specDocumentTypesOf devuelve los tipos de `sdd.spec_documents`, o nil sin bloque `sdd:`
// válido (H-95).
func specDocumentTypesOf(loc workspace.Location) []string {
	if loc.Declarations.SDD == nil {
		return nil
	}
	return loc.Declarations.SDD.SpecDocuments
}

func specsRootOf(loc workspace.Location) string {
	return filepath.Join(loc.PlanningHome, "specs")
}

// opColdStart nombra la operación que escribe <planning home>/specs, tal como la
// nombra el rechazo de la guarda (RF-TOP-12).
const opColdStart = "la adopción orgánica (`axiom archive coldstart`)"

// GetCatalog devuelve el catálogo completo de especificaciones vivas consolidadas.
// Lee solo <planning home>/specs. Warnings reúne los avisos del escaneo (RF-LDO-03)
// y, si existe la ubicación antigua divergente (Q14), la nombra.
//
// Un `baseline:` residual (RF-TOP-12) no oculta el catálogo: se lee `<planning
// home>/specs` como siempre, porque leer no escribe, y se avisa de la causa y de
// la migración.
func (s *Service) GetCatalog(ctx context.Context) (*LivingCatalog, error) {
	loc, err := s.resolve()
	if err != nil {
		return nil, err
	}
	indexer, patternWarning := s.indexerFor(loc)
	catalog, scanWarnings, err := indexer.ScanSpecs(specsRootOf(loc))
	if err != nil {
		return catalog, err
	}
	catalog.Warnings = append(catalog.Warnings, scanWarnings...)
	if patternWarning != "" {
		catalog.Warnings = append(catalog.Warnings, patternWarning)
	}
	if retired := loc.Declarations.BaselineRetiredErr; retired != nil {
		catalog.Warnings = append(catalog.Warnings, retired.Error())
	}
	if warning, ok := loc.LegacySpecsDivergence(); ok {
		catalog.Warnings = append(catalog.Warnings, warning)
	}
	return catalog, nil
}

// GetSpecDetail obtiene los metadatos y el contenido Markdown completo de una especificación viva.
// entry.Warnings lleva los avisos de lectura de spec.md (RF-LDO-03), los de sus documentos
// tipados y el del patrón de identificadores inaccesible (H-142, RF-LDO-14): informan y
// nunca hacen fallar el detalle.
func (s *Service) GetSpecDetail(domain string) (*LivingSpecEntry, string, error) {
	loc, err := s.resolve()
	if err != nil {
		return nil, "", err
	}
	domainDir, err := pathsafe.Join(specsRootOf(loc), domain)
	if err != nil {
		return nil, "", fmt.Errorf("dominio de especificación viva no válido: %w", err)
	}
	specPath := filepath.Join(domainDir, "spec.md")
	indexer, patternWarning := s.indexerFor(loc)
	docs, warnings := indexer.readTypedDocuments(specsRootOf(loc), domain, true)
	if patternWarning != "" {
		warnings = append(warnings, patternWarning)
	}
	contentBytes, err := os.ReadFile(specPath)
	if err != nil {
		// Una capacidad solo tipada no tiene spec.md (prov:LDO:2).
		if errors.Is(err, fs.ErrNotExist) && len(docs) > 0 {
			entry := typedOnlyEntry(domain, docs)
			entry.Warnings = warnings
			return &entry, "", nil
		}
		return nil, "", fmt.Errorf("especificación viva para dominio '%s' no encontrada: %w", domain, err)
	}

	fi, _ := os.Stat(specPath)
	modTime := fi.ModTime()

	entry, specWarnings := indexer.ParseSpecContent(string(contentBytes), domain, specPath, modTime)
	entry.Documents = docs
	entry.Warnings = append(specWarnings, warnings...)
	return entry, string(contentBytes), nil
}

// ColdStart ejecuta la adopción orgánica para un cambio. Con un `baseline:`
// residual se rechaza antes de escribir nada con un
// *workspace.BaselineRetiredError (RF-TOP-12).
func (s *Service) ColdStart(changeName, domain string) (*LivingSpecEntry, error) {
	loc, err := s.resolve()
	if err != nil {
		return nil, err
	}
	if err := loc.GuardSpecsWrite(opColdStart); err != nil {
		return nil, err
	}
	return s.synthesizer.ColdStart(loc.WorkspaceRoot, changeName, domain)
}

// GetSpecsRoot retorna el directorio donde residen las especificaciones vivas.
func (s *Service) GetSpecsRoot() (string, error) {
	loc, err := s.resolve()
	if err != nil {
		return "", err
	}
	return specsRootOf(loc), nil
}
