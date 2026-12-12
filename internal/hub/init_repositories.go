package hub

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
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

// QuickInitProblem dice por qué la carpeta path no admite el alta de 1 clic del panel, que no
// pregunta la topología y registra un monorepo-embedded (H-174): tiene repositorios git en sus
// subdirectorios directos (es la carpeta maestra de un multirepo) o no está dentro de ningún
// repositorio git. Devuelve "" si la admite. Solo lee ficheros. La tarjeta de bienvenida lo usa para
// mandar a «Añadir proyecto…» y el servidor, para rechazar un alta sin topología.
func QuickInitProblem(path string) string {
	if repos := childGitRepositories(path); len(repos) > 0 {
		return fmt.Sprintf("La carpeta contiene repositorios git (%s): el alta de 1 clic la registraría como un monorepo. Usa «Añadir proyecto…» para elegir la topología y declarar sus repositorios.", strings.Join(repos, ", "))
	}
	if _, versioned := gitcommon.GitRootFromFiles(path); !versioned {
		return "La carpeta no está en ningún repositorio git: el alta de 1 clic la registraría como un monorepo sin control de versiones. Usa «Añadir proyecto…» para elegir la topología."
	}
	return ""
}

// gitRepositoriesNote es la nota del alta multirepo sin repositorio de specs o sin roles (H-02):
// lista los repositorios git que cuelgan de la carpeta maestra y propone la orden que los declara.
// Con repositorio de specs basta repetir el alta con --force y los roles; sin él, el axiom.yaml de
// la carpeta maestra impide indicarlo y hay que retirarlo antes. Sin repositorios git no hay nota.
// keptConfig es el axiom.yaml existente que el alta conserva ("" si lo escribió): con repositorio de
// specs, repetir el alta con --force lo regeneraría y perdería lo que declara, así que la nota pide
// editar su bloque roles: y desaparece si ya declara roles de código.
func gitRepositoriesNote(master, specsRepo, keptConfig string) string {
	specsRepo = strings.TrimSpace(specsRepo)
	if specsRepo != "" && keptConfig != "" && declaresCodeRoles(keptConfig) {
		return ""
	}
	repos := childGitRepositories(master)
	if len(repos) == 0 {
		return ""
	}
	found := fmt.Sprintf("Hay %d repositorios git encontrados bajo %s: %s.", len(repos), pathquote.Quote(master), strings.Join(repos, ", "))
	if specsRepo != "" && keptConfig != "" {
		return fmt.Sprintf("%s Declara los roles de los repositorios de código editando el bloque `roles:` de %s. No repitas el alta con --force: regeneraría ese axiom.yaml y perdería lo que declara.",
			found, pathquote.Quote(keptConfig))
	}
	if specsRepo != "" {
		return fmt.Sprintf("%s Declara los roles de los repositorios de código repitiendo el alta: `axiom init --path %s --topology multirepo --specs-repo %s --force --role <clave>=<repo>[,<repo>...]`.",
			found, pathquote.Quote(master), specsRepo)
	}
	return fmt.Sprintf("%s Si la spec debe vivir en uno de ellos y el resto son repositorios de rol, retira el axiom.yaml y openspec/ de la carpeta maestra y repite el alta declarándolos: `axiom init --path %s --topology multirepo --specs-repo <repo> --role <clave>=<repo>[,<repo>...]`.",
		found, pathquote.Quote(master))
}

// multirepoVersioningNotes son los avisos de un alta multirepo (H-02): la spec en una carpeta que no
// está en ningún repositorio git (la persona creería que ha terminado y la spec no viajaría por git) y,
// si faltan el repositorio de specs o los roles, los repositorios git de la carpeta maestra con la
// orden que los declara (con keptConfig, el axiom.yaml existente que el alta conserva; véase
// gitRepositoriesNote). Fuera de multirepo no hay avisos.
func multirepoVersioningNotes(opts InitOptions, master, home, keptConfig string) []string {
	if opts.Topology != string(workspace.TopologyMultirepo) {
		return nil
	}
	var notes []string
	if _, versioned := gitcommon.GitRootFromFiles(home); !versioned {
		notes = append(notes, workspace.UnversionedSpecWarning(home))
	}
	if strings.TrimSpace(opts.SpecsRepository) == "" || len(opts.Roles) == 0 {
		if note := gitRepositoriesNote(master, opts.SpecsRepository, keptConfig); note != "" {
			notes = append(notes, note)
		}
	}
	return notes
}

// keptConfigPath es el axiom.yaml existente que el alta conserva: configPath si no lo escribe, "" si sí.
func keptConfigPath(writeConfig bool, configPath string) string {
	if writeConfig {
		return ""
	}
	return configPath
}

// declaresCodeRoles dice si el axiom.yaml de configPath declara algún rol con un repositorio distinto
// de ".". Un fichero que no se puede cargar cuenta como declarado: sus violaciones ya se informan y no
// se propone nada sobre él.
func declaresCodeRoles(configPath string) bool {
	cfg, err := workspace.LoadConfig(configPath)
	if err != nil || cfg == nil {
		return true
	}
	for _, role := range cfg.Roles {
		for _, repo := range role.Repositories {
			if p := strings.TrimSpace(repo.Path); p != "" && p != "." {
				return true
			}
		}
	}
	return false
}

// createStandardDirs crea las carpetas canónicas del arnés SDD del perfil. Con un axiom.yaml ilegible
// (writeSpecs falso) se omite openspec/specs/ y se conserva el resto del andamiaje.
func createStandardDirs(profile, workspaceRoot, home string, writeSpecs bool) error {
	var dirs []string
	if profile != "knowledge" && profile != "spec-only" {
		dirs = append(dirs, filepath.Join(workspaceRoot, ".axiom", "inbox", "skills"))
	}
	if writeSpecs {
		dirs = append(dirs, filepath.Join(home, "specs"))
	}
	dirs = append(dirs, filepath.Join(home, "changes"))
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("error creando directorio estándar %s: %w", d, err)
		}
	}
	return nil
}
