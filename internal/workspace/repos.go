package workspace

import (
	"path/filepath"
	"sort"
	"strings"
)

// Tipos de repositorio del proyecto.
const (
	RepoKindSpecs = "specs"
	RepoKindRole  = "role"
)

// ProjectRepo es un repositorio git del proyecto: el de specs o uno declarado por un rol.
type ProjectRepo struct {
	Kind     string // RepoKindSpecs o RepoKindRole
	Role     string // nombre del rol; vacío en el de specs
	Declared string // ruta tal como figura en axiom.yaml
	Dir      string // ruta absoluta resuelta contra la carpeta maestra
}

// ResolveRepoPath resuelve la ruta de un repositorio declarado: las relativas parten de la
// carpeta maestra, como en Validate.
func ResolveRepoPath(master, declared string) string {
	clean := filepath.Clean(strings.TrimSpace(declared))
	if filepath.IsAbs(clean) {
		return clean
	}
	return filepath.Join(master, clean)
}

// ProjectRepositories devuelve los repositorios del proyecto: primero el de specs (en multirepo,
// su carpeta propia; en monorepo-embedded y sin configuración, la carpeta maestra) y después los
// de cada rol, ordenados por rol y ruta declarada. No elimina duplicados: varios roles pueden
// declarar la misma carpeta, y quien necesite repositorios distintos los reduce por su raíz git.
func ProjectRepositories(loc Location) []ProjectRepo {
	specs := ProjectRepo{Kind: RepoKindSpecs, Dir: loc.Master}
	if loc.Config == nil {
		return []ProjectRepo{specs}
	}
	if declared := strings.TrimSpace(loc.Config.Workspace.SpecsRepository); declared != "" && declared != "." {
		specs.Declared = declared
		specs.Dir = ResolveRepoPath(loc.Master, declared)
	}
	repos := []ProjectRepo{specs}
	var roles []ProjectRepo
	for role, cfg := range loc.Config.Roles {
		for _, repo := range cfg.Repositories {
			roles = append(roles, ProjectRepo{Kind: RepoKindRole, Role: role, Declared: repo.Path, Dir: ResolveRepoPath(loc.Master, repo.Path)})
		}
	}
	sort.Slice(roles, func(i, j int) bool {
		if roles[i].Role != roles[j].Role {
			return roles[i].Role < roles[j].Role
		}
		return roles[i].Declared < roles[j].Declared
	})
	return append(repos, roles...)
}
