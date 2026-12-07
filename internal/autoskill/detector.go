package autoskill

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Detector analiza el sistema de archivos del workspace y de los repositorios asignados a cada rol.
type Detector struct {
	skillsMap []Technology
}

// NewDetector inicializa un detector con el mapa de tecnologías provisto o el mapa por defecto.
func NewDetector(customMap []Technology) *Detector {
	if len(customMap) == 0 {
		customMap = SKILLS_MAP
	}
	return &Detector{skillsMap: customMap}
}

// Detect escanea todos los repositorios del proyecto y retorna las tecnologías detectadas asociadas a sus roles.
// Las rutas relativas de axiom.yaml parten de la carpeta maestra, como en axiom doctor, y cada repositorio se
// analiza una sola vez aunque lo declaren varios roles (se atribuye al primero por orden alfabético).
func (d *Detector) Detect(workspaceRoot string, targetRole string) ([]DetectedTech, error) {
	var results []DetectedTech
	seen := make(map[string]bool)

	// 1. Cargar axiom.yaml para conocer los roles y sus repositorios
	cfg, err := workspace.LoadConfig(filepath.Join(workspaceRoot, "axiom.yaml"))

	type target struct {
		role string
		path string
	}
	var targets []target
	if err == nil && cfg != nil && len(cfg.Roles) > 0 {
		master := workspaceRoot
		if loc, locErr := workspace.LocateAt(workspaceRoot); locErr == nil && loc.Master != "" {
			master = loc.Master
		}
		roleIDs := make([]string, 0, len(cfg.Roles))
		for roleID := range cfg.Roles {
			roleIDs = append(roleIDs, roleID)
		}
		sort.Strings(roleIDs)
		for _, roleID := range roleIDs {
			if targetRole != "" && roleID != targetRole {
				continue
			}
			roleDef := cfg.Roles[roleID]
			for _, repo := range roleDef.Repositories {
				targets = append(targets, target{roleID, repoPath(master, repo.Path)})
			}
			// Si no tiene repositorios explícitos, usar la carpeta maestra
			if len(roleDef.Repositories) == 0 {
				targets = append(targets, target{roleID, filepath.Clean(master)})
			}
		}
	} else {
		// Fallback: usar workspaceRoot con rol default "core"
		roleName := "core"
		if targetRole != "" {
			roleName = targetRole
		}
		targets = []target{{roleName, filepath.Clean(workspaceRoot)}}
	}

	// 2. Evaluar cada repositorio una sola vez
	scanned := make(map[string]bool)
	for _, t := range targets {
		if scanned[t.path] {
			continue
		}
		scanned[t.path] = true
		if _, statErr := os.Stat(t.path); statErr != nil {
			continue
		}
		for _, tech := range d.scanDirectory(t.path) {
			key := t.role + ":" + tech.ID
			if !seen[key] {
				seen[key] = true
				results = append(results, DetectedTech{Tech: tech, Role: t.role, Path: t.path})
			}
		}
	}

	return results, nil
}

// repoPath resuelve la ruta de un repositorio declarado: las relativas parten de la carpeta maestra.
func repoPath(master, declared string) string {
	clean := filepath.Clean(strings.TrimSpace(declared))
	if filepath.IsAbs(clean) {
		return clean
	}
	return filepath.Join(master, clean)
}

func (d *Detector) scanDirectory(dir string) []Technology {
	var matched []Technology

	packages := extractPackageJSONDependencies(dir)
	hasGoMod := fileExists(filepath.Join(dir, "go.mod"))
	hasCargoToml := fileExists(filepath.Join(dir, "Cargo.toml"))

	for _, tech := range d.skillsMap {
		if d.matchesTech(dir, tech, packages, hasGoMod, hasCargoToml) {
			matched = append(matched, tech)
		}
	}

	return matched
}

func (d *Detector) matchesTech(dir string, tech Technology, packages map[string]bool, hasGoMod, hasCargoToml bool) bool {
	// 1. Reglas por Paquetes en package.json
	for _, pkg := range tech.Detect.Packages {
		if packages[pkg] {
			return true
		}
	}

	// 2. Reglas por Archivos de Configuración
	for _, cfg := range tech.Detect.ConfigFiles {
		if fileExists(filepath.Join(dir, cfg)) {
			return true
		}
	}

	// 3. Reglas especiales para Go / Rust
	if tech.ID == "go" && hasGoMod {
		return true
	}
	if tech.ID == "rust" && hasCargoToml {
		return true
	}

	// 4. Reglas por Extensiones de Archivo en la raíz y primer nivel
	if len(tech.Detect.FileExtensions) > 0 {
		if hasAnyExtension(dir, tech.Detect.FileExtensions) {
			return true
		}
	}

	return false
}

func extractPackageJSONDependencies(dir string) map[string]bool {
	deps := make(map[string]bool)
	pkgPath := filepath.Join(dir, "package.json")
	data, err := os.ReadFile(pkgPath)
	if err != nil {
		return deps
	}

	var parsed struct {
		Dependencies         map[string]string `json:"dependencies"`
		DevDependencies      map[string]string `json:"devDependencies"`
		PeerDependencies     map[string]string `json:"peerDependencies"`
		OptionalDependencies map[string]string `json:"optionalDependencies"`
	}

	if err := json.Unmarshal(data, &parsed); err != nil {
		return deps
	}

	for k := range parsed.Dependencies {
		deps[k] = true
	}
	for k := range parsed.DevDependencies {
		deps[k] = true
	}
	for k := range parsed.PeerDependencies {
		deps[k] = true
	}
	for k := range parsed.OptionalDependencies {
		deps[k] = true
	}

	return deps
}

func hasAnyExtension(dir string, extensions []string) bool {
	extMap := make(map[string]bool)
	for _, ext := range extensions {
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		extMap[strings.ToLower(ext)] = true
	}

	found := false
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || found {
			return filepath.SkipDir
		}

		if info.IsDir() {
			name := info.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" || name == ".axiom" {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if extMap[ext] {
			found = true
			return filepath.SkipDir
		}

		return nil
	})

	return found
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
