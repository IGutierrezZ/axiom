package dashboard

import (
	"errors"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// errNoEffectiveConfig: la carpeta registrada no tiene un axiom.yaml propio ni un puntero
// `.axiom-workspace` que resuelva a uno.
var errNoEffectiveConfig = errors.New("el proyecto no tiene un axiom.yaml efectivo")

// effectiveConfig resuelve con workspace.Locate, desde la ruta registrada, el axiom.yaml efectivo del
// proyecto y lo carga (H-61, RF-WEB-62). Es la única regla del panel: en la carpeta maestra de un
// multirepo sigue el puntero hasta el axiom.yaml del repositorio de specs, igual que el hub
// (`hub.IsConfiguredAt`), y nunca adivina un axiom.yaml en una subcarpeta. La ubicación se devuelve
// también cuando falla la carga, para quien solo necesita la maestra.
func (s *Service) effectiveConfig() (workspace.Location, *workspace.WorkspaceConfig, error) {
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		return loc, nil, err
	}
	if loc.ConfigPath == "" {
		return loc, nil, errNoEffectiveConfig
	}
	cfg, err := workspace.LoadConfig(loc.ConfigPath)
	return loc, cfg, err
}

// specsRepoDir resuelve la carpeta del repositorio de especificaciones: la raíz del proyecto o el
// repositorio de specs declarado en el axiom.yaml efectivo, relativo a la carpeta maestra.
func (s *Service) specsRepoDir() (root, specsDir string) {
	root = s.getRootPath()
	specsDir = root
	if loc, cfg, err := s.effectiveConfig(); err == nil && cfg.Workspace.SpecsRepository != "" {
		if filepath.IsAbs(cfg.Workspace.SpecsRepository) {
			specsDir = cfg.Workspace.SpecsRepository
		} else {
			specsDir = filepath.Join(loc.Master, cfg.Workspace.SpecsRepository)
		}
	}
	return root, specsDir
}
