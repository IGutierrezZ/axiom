package livingdoc

import (
	"time"
)

// RequirementMeta describe un requerimiento canónico extraído de una spec viva.
type RequirementMeta struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Scenarios  []string `json:"scenarios"`
	LineNumber int      `json:"line_number"`
}

// LivingSpecEntry representa una especificación viva consolidada en <planning home>/specs/.
type LivingSpecEntry struct {
	Domain         string            `json:"domain"`
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	FilePath       string            `json:"file_path"`
	Requirements   []RequirementMeta `json:"requirements"`
	TotalScenarios int               `json:"total_scenarios"`
	LastModified   time.Time         `json:"last_modified"`
	// Path es la ruta de spec.md relativa a la carpeta maestra del workspace, con la misma forma
	// que la de los documentos tipados: en un multirepo empieza por el repositorio de specs
	// (H-179). Vacía cuando el indexador no conoce la carpeta maestra.
	Path string `json:"path,omitempty"`
	// Documents son los documentos tipados activados (sdd.spec_documents) de la capacidad.
	Documents []SpecDocument `json:"documents,omitempty"`
	// Warnings son los avisos de lectura del detalle (GetSpecDetail): los de los documentos
	// tipados de la capacidad y el del patrón inaccesible (H-142, RF-LDO-14). El catálogo
	// no lo rellena: sus avisos van en LivingCatalog.Warnings.
	Warnings []string `json:"warnings,omitempty"`
}

// LivingCatalog agrupa todas las especificaciones vivas consolidadas en el workspace.
type LivingCatalog struct {
	Specs             []LivingSpecEntry `json:"specs"`
	TotalRequirements int               `json:"total_requirements"`
	TotalScenarios    int               `json:"total_scenarios"`
	LastSync          time.Time         `json:"last_sync"`
	// Warnings reúne los avisos de lectura del catálogo: los del escaneo
	// (RF-LDO-03) y el de la ubicación antigua divergente (Q14, RF-PLH-10).
	Warnings []string `json:"warnings,omitempty"`
}
