package hub

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// childGitRepositories devuelve, ordenados, los subdirectorios directos de master que son la
// raíz de un repositorio git (tienen una entrada `.git`, directorio o fichero de worktree). Omite
// los ocultos. Solo lee ficheros.
func childGitRepositories(master string) []string {
	entries, err := os.ReadDir(master)
	if err != nil {
		return nil
	}
	var repos []string
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if _, err := os.Lstat(filepath.Join(master, entry.Name(), ".git")); err == nil {
			repos = append(repos, entry.Name())
		}
	}
	sort.Strings(repos)
	return repos
}

// gitRepositoriesNote es la nota del alta multirepo sin repositorio de specs o sin roles (H-02):
// lista los repositorios git que cuelgan de la carpeta maestra y propone la orden que los declara.
// Con repositorio de specs basta repetir el alta con --force y los roles; sin él, el axiom.yaml de
// la carpeta maestra impide indicarlo y hay que retirarlo antes. Sin repositorios git no hay nota.
func gitRepositoriesNote(master, specsRepo string) string {
	repos := childGitRepositories(master)
	if len(repos) == 0 {
		return ""
	}
	found := fmt.Sprintf("Hay %d repositorios git encontrados bajo %s: %s.", len(repos), pathquote.Quote(master), strings.Join(repos, ", "))
	if specsRepo = strings.TrimSpace(specsRepo); specsRepo != "" {
		return fmt.Sprintf("%s Declara los roles de los repositorios de código repitiendo el alta: `axiom init --path %s --topology multirepo --specs-repo %s --force --role <clave>=<repo>[,<repo>...]`.",
			found, pathquote.Quote(master), specsRepo)
	}
	return fmt.Sprintf("%s Si la spec debe vivir en uno de ellos y el resto son repositorios de rol, retira el axiom.yaml y openspec/ de la carpeta maestra y repite el alta declarándolos: `axiom init --path %s --topology multirepo --specs-repo <repo> --role <clave>=<repo>[,<repo>...]`.",
		found, pathquote.Quote(master))
}
