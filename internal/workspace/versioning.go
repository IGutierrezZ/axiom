package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
)

// UnversionedSpecWarning es el aviso de un planning home que no está en ningún repositorio
// git (H-02): las specs y los cambios quedarían fuera de git y nadie más los vería. Lo comparten
// `axiom init` y `axiom workspace validate`.
func UnversionedSpecWarning(planningHome string) string {
	return fmt.Sprintf("la spec (%s) no está en ningún repositorio git: los cambios y las specs quedarían sin versionar y nadie más los vería; en multirepo indica un repositorio de especificaciones git con `axiom init --specs-repo <repo>` o versiona esa carpeta", planningHome)
}

// VersioningWarnings son los avisos de un multirepo cuyo contenido no viaja por git (H-02): el
// planning home fuera de todo repositorio git y cada repositorio de rol que existe pero no
// pertenece a ninguno. Un repositorio de rol inexistente no se avisa aquí: Validate ya lo
// reporta. Fuera de multirepo no hay avisos: en monorepo-embedded la carpeta del proyecto es su
// repositorio. Trabaja solo sobre ficheros, sin lanzar procesos.
func VersioningWarnings(cfg *WorkspaceConfig, master string) []string {
	if cfg == nil || cfg.Workspace.Topology != TopologyMultirepo {
		return nil
	}
	master = filepath.Clean(master)
	var warnings []string
	if _, home := Roots(cfg, master); !inGitRepository(home) {
		warnings = append(warnings, UnversionedSpecWarning(home))
	}
	roles := make([]string, 0, len(cfg.Roles))
	for role := range cfg.Roles {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	for _, role := range roles {
		for _, repo := range cfg.Roles[role].Repositories {
			dir := ResolveRepoPath(master, repo.Path)
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				continue
			}
			if !inGitRepository(dir) {
				warnings = append(warnings, fmt.Sprintf("el repositorio '%s' del rol '%s' no pertenece a ningún repositorio git (ruta: '%s'): sus cambios no tendrían rama ni PR; clónalo o corrige la ruta en axiom.yaml", repo.Path, role, dir))
			}
		}
	}
	return warnings
}

func inGitRepository(dir string) bool {
	_, ok := gitcommon.GitRootFromFiles(dir)
	return ok
}
