package workspace

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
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

// ConfigTracking es el seguimiento git de un axiom.yaml: la raíz del repositorio que lo
// contiene, su ruta relativa a ella (con `/`) y si está sin seguimiento.
type ConfigTracking struct {
	ConfigPath string
	GitRoot    string
	Rel        string
	Untracked  bool
}

// TrackConfig lee si configPath está sin seguimiento en el repositorio git que lo contiene (H-22),
// leyendo el índice de git sin lanzar procesos (el status no debe depender de un binario git). ok
// es false fuera de git o si el índice no se puede interpretar: entonces no hay nada que avisar.
func TrackConfig(configPath string) (ConfigTracking, bool) {
	root, found := gitcommon.GitRootFromFiles(filepath.Dir(configPath))
	if !found {
		return ConfigTracking{}, false
	}
	rel, err := filepath.Rel(root, configPath)
	if err != nil {
		return ConfigTracking{}, false
	}
	rel = filepath.ToSlash(rel)
	tracked, err := gitcommon.TrackedFromFiles(root, rel)
	if err != nil {
		return ConfigTracking{}, false
	}
	return ConfigTracking{ConfigPath: configPath, GitRoot: root, Rel: rel, Untracked: !tracked}, true
}

// UntrackedConfigWarning es el aviso de un axiom.yaml sin seguimiento (H-22), que comparten
// `axiom sdd status` y `axiom doctor`: lo que se publique depende de él y nadie más lo tiene.
func UntrackedConfigWarning(tracking ConfigTracking) string {
	root := pathquote.Quote(tracking.GitRoot)
	return fmt.Sprintf("%s no está versionado en %s: lo que publique `axiom sdd publish` depende de él y nadie más lo tiene. Confírmalo y súbelo: `git -C %s add %s`, `git -C %s commit -m \"chore(axiom): versionar axiom.yaml\" -- %s` y `git -C %s push`.",
		tracking.Rel, root, root, tracking.Rel, root, tracking.Rel, root)
}
