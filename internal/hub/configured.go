package hub

import (
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// declaredIdentity aplica al alta lo que declara el axiom.yaml efectivo de la carpeta (directo o
// tras el puntero .axiom-workspace): su topología manda sobre la propuesta por quien registra y,
// sin nombre explícito, workspace.name da el nombre. Sin configuración efectiva devuelve los
// valores recibidos. Evalúa solo esa carpeta, sin ascender.
func declaredIdentity(path, name, topology string) (string, string) {
	loc, err := workspace.LocateAt(path)
	if err != nil || loc.ConfigPath == "" {
		return name, topology
	}
	if declared, ok := loc.GoverningTopology(); ok && declared != "" {
		topology = string(declared)
	}
	if name == "" && loc.Config != nil {
		name = strings.TrimSpace(loc.Config.Workspace.Name)
	}
	return name, topology
}

// isConfiguredAt dice si la carpeta registrada es un proyecto configurado: tiene un axiom.yaml
// propio o un puntero .axiom-workspace que resuelve a uno, como la carpeta maestra de un multirepo
// (H-31). Un puntero roto no cuenta. Evalúa solo esa carpeta, sin ascender.
func isConfiguredAt(path string) bool {
	return IsConfiguredAt(path)
}

// IsConfiguredAt es isConfiguredAt para la CLI: `axiom project list` decide con la misma regla
// que el catálogo del hub si una carpeta registrada está configurada (H-98).
func IsConfiguredAt(path string) bool {
	loc, err := workspace.LocateAt(path)
	return err == nil && loc.ConfigPath != ""
}
