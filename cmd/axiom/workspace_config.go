package main

import (
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

// hasWorkspaceConfig indica si dir lleva la configuración de un espacio de
// trabajo: un axiom.yaml propio o un puntero .axiom-workspace que resuelve a uno,
// que es el caso de la carpeta maestra del espacio canónico (RF-PLH-10). Un
// puntero roto no cuenta (H-110, RF-WEB-62).
func hasWorkspaceConfig(dir string) bool {
	if fileExists(filepath.Join(dir, "axiom.yaml")) {
		return true
	}
	pointer := filepath.Join(dir, workspace.WorkspacePointerFilename)
	if !fileExists(pointer) {
		return false
	}
	_, err := workspace.ResolveConfigFile(pointer)
	return err == nil
}
