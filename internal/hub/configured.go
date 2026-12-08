package hub

import "github.com/IGutierrezZ/axiom/v4/internal/workspace"

// isConfiguredAt dice si la carpeta registrada es un proyecto configurado: tiene un axiom.yaml
// propio o un puntero .axiom-workspace que resuelve a uno, como la carpeta maestra de un multirepo
// (H-31). Un puntero roto no cuenta. Evalúa solo esa carpeta, sin ascender.
func isConfiguredAt(path string) bool {
	loc, err := workspace.LocateAt(path)
	return err == nil && loc.ConfigPath != ""
}
