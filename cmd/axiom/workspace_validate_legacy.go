package main

import (
	"github.com/IGutierrezZ/axiom/v4/internal/cli"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// validateDeclarations devuelve los errores y avisos de workspace.ValidateDeclarationPaths más
// los avisos de `sdd.legacy_sources` (carpeta de más de 2000 ficheros, binarios y rutas
// ausentes, H-96), que son solo avisos. Si Locate falla no añade nada: `validate` ya informa
// de la configuración.
func validateDeclarations(cfg *workspace.WorkspaceConfig, baseDir string) (errs, warnings []string) {
	errs, warnings = workspace.ValidateDeclarationPaths(cfg, baseDir)
	if loc, err := workspace.Locate(baseDir); err == nil {
		warnings = append(warnings, cli.LegacySourceWarnings(loc)...)
	}
	return errs, warnings
}
