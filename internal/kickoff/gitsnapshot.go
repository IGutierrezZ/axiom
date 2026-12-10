package kickoff

import (
	"fmt"
	"path"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch/nametemplate"
	"github.com/IGutierrezZ/axiom/v4/internal/gitref"
)

// La instantánea de política git (RF-KOF-06, design D-12 y §4.5) es el bloque `git:` de
// `kickoff.yaml`: lo que `kickoff seal` escribe, una sola vez y en la misma escritura que el
// resto de la configuración sellada, con la política que regía al sellar. Contiene entradas
// de política —la integración y el prefijo resueltos, las excepciones por cambio de `ensure`
// y, por repositorio, la base (un nombre de rama) y los nombres de rama derivados del cambio—,
// nunca resultados: ni SHAs, ni rutas absolutas, ni rutas de worktree, que son personales o
// cambian.
//
// El bloque es aditivo: la lectura de `kickoff.yaml` no es estricta, así que un binario
// anterior lo ignora sin error, y su ausencia (un cambio preexistente, un retro-sellado con
// `--infer`) deja el cambio exento de las guardas de rama (RF-KOF-07).

// GitSnapshot es la instantánea de política git de un cambio.
type GitSnapshot struct {
	// IntegrationBranch y BranchPrefix son los del workspace, resueltos al sellar.
	IntegrationBranch string `yaml:"integration_branch"`
	BranchPrefix      string `yaml:"branch_prefix"`
	// MainBranch es `git.main_branch` declarada al sellar; vacía si no la había. Es el marcador
	// con el que la resolución de la promoción distingue una instantánea anterior a la promoción
	// de una sellada con ella (RF-KOF-06, RF-BRA-28).
	MainBranch string `yaml:"main_branch,omitempty"`
	// Exceptions son las excepciones por cambio de `ensure` que regían al sellar; nil si no había.
	Exceptions *GitExceptions `yaml:"exceptions,omitempty"`
	// ChangeBranch es la rama del cambio. Vacía si ningún repositorio la tiene (un multirepo
	// cuyo único repositorio sellado es el de specs, que se trabaja in situ).
	ChangeBranch string            `yaml:"change_branch"`
	Repositories []GitSnapshotRepo `yaml:"repositories"`
	// TemplateValues son los valores de `{kind}` y `{ref}` congelados al sellar cuando alguna
	// plantilla interviene (D-06); nil sin plantilla. Un binario anterior lo ignora.
	TemplateValues *GitTemplateValues `yaml:"template_values,omitempty"`
}

// GitTemplateValues son los valores de las variables de plantilla que no se derivan del nombre del
// cambio. Kind es `feature` o `fix`; Ref se congela solo si se conoce al sellar.
type GitTemplateValues struct {
	Kind string `yaml:"kind"`
	Ref  string `yaml:"ref,omitempty"`
}

// GitExceptions son las excepciones por cambio de `ensure` (`--prefix`, `--branch`, `--base` y
// `--kind`).
type GitExceptions struct {
	Prefix string `yaml:"prefix,omitempty"`
	Branch string `yaml:"branch,omitempty"`
	Base   string `yaml:"base,omitempty"`
	Kind   string `yaml:"kind,omitempty"`
	// Branches son los `--branch <repo>=<rama>` del sellado (H-79), por nombre de repositorio.
	Branches map[string]string `yaml:"branches,omitempty"`
}

// GitSnapshotRepo es la política de un repositorio del cambio.
type GitSnapshotRepo struct {
	// Path es la ruta del repositorio relativa a la carpeta maestra, con «/».
	Path string `yaml:"path"`
	Name string `yaml:"name"`
	// Role es el papel del repositorio: change_branch, specs_in_place o code.
	Role              string `yaml:"role"`
	IntegrationBranch string `yaml:"integration_branch"`
	// Base es el nombre de la referencia de la que salen las ramas, nunca un SHA.
	Base string `yaml:"base"`
	// Promotion es el modo de promoción (`branch` o `release`) que el repositorio ya tenía
	// materializado al sellar; vacío si la rama del cambio aún no existía.
	Promotion string              `yaml:"promotion,omitempty"`
	Branches  []GitSnapshotBranch `yaml:"branches,omitempty"`
	// PendingBranches son las ramas cuya plantilla usa `{task_ref}`: aún no tienen nombre. Van en
	// una lista aparte (sin `name`) para que el `Validate()` de un binario anterior, que exige un
	// nombre en `branches`, no falle al cargar el kickoff (D-06).
	PendingBranches []GitSnapshotPendingBranch `yaml:"pending_branches,omitempty"`
}

// GitSnapshotPendingBranch es una rama del cambio pendiente de nombre: la plantilla cruda y el
// `{prefix}` efectivo del repositorio al sellar.
type GitSnapshotPendingBranch struct {
	// Kind es el tipo de rama: change o role.
	Kind string `yaml:"kind"`
	// Role es el rol al que pertenece la rama; obligatorio.
	Role     string `yaml:"role"`
	Template string `yaml:"template"`
	Prefix   string `yaml:"prefix"`
}

// GitSnapshotBranch es una rama derivada del cambio.
type GitSnapshotBranch struct {
	Name string `yaml:"name"`
	// Kind es el tipo de rama: change, role o archive.
	Kind string `yaml:"kind"`
	// Role es el rol de una rama de rol; vacío en las demás.
	Role string `yaml:"role,omitempty"`
	// Template es la plantilla cruda con la que se nombró la rama: informativa y auditable, el
	// nombre sigue mandando. Vacía sin plantilla.
	Template string `yaml:"template,omitempty"`
}

// Papeles de repositorio y tipos de rama de la instantánea: los tokens de internal/branch
// (RepoRole y BranchKind), repetidos aquí porque `kickoff` no puede importar `branch`.
var (
	validSnapshotRoles = map[string]bool{"change_branch": true, "specs_in_place": true, "code": true}
	validSnapshotKinds = map[string]bool{"change": true, "role": true, "archive": true}
	// validSnapshotPromotions son los modos de promoción que la instantánea puede congelar: `ask` es
	// una pregunta pendiente, nunca un modo materializado.
	validSnapshotPromotions = map[string]bool{"branch": true, "release": true}
	// validPendingKinds son los tipos de una rama pendiente: la de archivo nunca lleva plantilla.
	validPendingKinds = map[string]bool{"change": true, "role": true}
	// validTemplateKinds son los valores congelables de `{kind}`.
	validTemplateKinds = map[string]bool{"feature": true, "fix": true}
)

// Validate comprueba la forma de la instantánea con las reglas de gitref (ramas y prefijos),
// los vocabularios cerrados de papeles y tipos de rama y que no lleve SHAs ni rutas absolutas.
// Nunca coacciona un valor: lo que no encaja se rechaza nombrando el campo.
func (g GitSnapshot) Validate() error {
	if err := gitref.ValidRefName(g.IntegrationBranch); err != nil {
		return fmt.Errorf("kickoff: git.integration_branch %q no es válido: %w", g.IntegrationBranch, err)
	}
	if err := gitref.ValidPrefix(g.BranchPrefix); err != nil {
		return fmt.Errorf("kickoff: git.branch_prefix %q no es válido: %w", g.BranchPrefix, err)
	}
	if g.MainBranch != "" {
		if err := gitref.ValidRefName(g.MainBranch); err != nil {
			return fmt.Errorf("kickoff: git.main_branch %q no es válido: %w", g.MainBranch, err)
		}
	}
	if g.ChangeBranch != "" {
		if err := gitref.ValidRefName(g.ChangeBranch); err != nil {
			return fmt.Errorf("kickoff: git.change_branch %q no es válido: %w", g.ChangeBranch, err)
		}
	}
	if e := g.Exceptions; e != nil {
		if e.Prefix != "" {
			if err := gitref.ValidPrefix(e.Prefix); err != nil {
				return fmt.Errorf("kickoff: git.exceptions.prefix %q no es válido: %w", e.Prefix, err)
			}
		}
		if e.Branch != "" {
			if err := gitref.ValidRefName(e.Branch); err != nil {
				return fmt.Errorf("kickoff: git.exceptions.branch %q no es válido: %w", e.Branch, err)
			}
		}
		for repository, name := range e.Branches {
			if err := gitref.ValidRefName(name); err != nil {
				return fmt.Errorf("kickoff: git.exceptions.branches[%s] %q no es válido: %w", repository, name, err)
			}
		}
		if e.Base != "" {
			if err := validBase(e.Base); err != nil {
				return fmt.Errorf("kickoff: git.exceptions.base %q no es válido: %w", e.Base, err)
			}
		}
	}
	for i, repo := range g.Repositories {
		if err := repo.validate(); err != nil {
			return fmt.Errorf("kickoff: git.repositories[%d]: %w", i, err)
		}
	}
	if v := g.TemplateValues; v != nil {
		if !validTemplateKinds[v.Kind] {
			return fmt.Errorf("kickoff: git.template_values.kind %q no es válido: debe ser `feature` o `fix`", v.Kind)
		}
		if v.Ref != "" {
			if err := gitref.ValidBranchComponent(v.Ref); err != nil {
				return fmt.Errorf("kickoff: git.template_values.ref %q no es válido: %w", v.Ref, err)
			}
		}
	}
	return nil
}

// validTemplate analiza una plantilla congelada y exige una variable distintiva.
func validTemplate(raw string) (nametemplate.Template, error) {
	t, err := nametemplate.Parse(raw)
	if err != nil {
		return nametemplate.Template{}, err
	}
	if err := nametemplate.CheckDistinguishing(t); err != nil {
		return nametemplate.Template{}, err
	}
	return t, nil
}

func (r GitSnapshotRepo) validate() error {
	if err := validRelativePath(r.Path); err != nil {
		return fmt.Errorf("path %q no es válido: %w", r.Path, err)
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("el repositorio %q no tiene nombre", r.Path)
	}
	if !validSnapshotRoles[r.Role] {
		return fmt.Errorf("role desconocido %q para el repositorio %q", r.Role, r.Path)
	}
	if err := gitref.ValidRefName(r.IntegrationBranch); err != nil {
		return fmt.Errorf("integration_branch %q no es válido: %w", r.IntegrationBranch, err)
	}
	if err := validBase(r.Base); err != nil {
		return fmt.Errorf("base %q no es válida: %w", r.Base, err)
	}
	if r.Promotion != "" && !validSnapshotPromotions[r.Promotion] {
		return fmt.Errorf("promotion desconocido %q para el repositorio %q: debe ser `branch` o `release`", r.Promotion, r.Path)
	}
	for _, branch := range r.Branches {
		if !validSnapshotKinds[branch.Kind] {
			return fmt.Errorf("kind desconocido %q para la rama %q", branch.Kind, branch.Name)
		}
		if err := gitref.ValidRefName(branch.Name); err != nil {
			return fmt.Errorf("la rama %q no es válida: %w", branch.Name, err)
		}
		if (branch.Kind == "role") != (branch.Role != "") {
			return fmt.Errorf("la rama %q de tipo %s debe llevar role si y solo si es de rol", branch.Name, branch.Kind)
		}
		if branch.Template != "" {
			if _, err := validTemplate(branch.Template); err != nil {
				return fmt.Errorf("la plantilla %q de la rama %q no es válida: %w", branch.Template, branch.Name, err)
			}
		}
	}
	for i, pending := range r.PendingBranches {
		if err := pending.validate(); err != nil {
			return fmt.Errorf("pending_branches[%d]: %w", i, err)
		}
	}
	return nil
}

func (p GitSnapshotPendingBranch) validate() error {
	if !validPendingKinds[p.Kind] {
		return fmt.Errorf("kind desconocido %q: debe ser `change` o `role`", p.Kind)
	}
	if strings.TrimSpace(p.Role) == "" {
		return fmt.Errorf("la rama pendiente de plantilla %q debe llevar role", p.Template)
	}
	t, err := validTemplate(p.Template)
	if err != nil {
		return fmt.Errorf("la plantilla %q no es válida: %w", p.Template, err)
	}
	if !t.Uses(nametemplate.VarTaskRef) {
		return fmt.Errorf("la plantilla %q de una rama pendiente debe usar {task_ref}", p.Template)
	}
	if err := gitref.ValidPrefix(p.Prefix); err != nil {
		return fmt.Errorf("prefix %q no es válido: %w", p.Prefix, err)
	}
	return nil
}

// validRelativePath rechaza una ruta vacía o absoluta, en la grafía de POSIX (`/x`) o de Windows
// (`C:\x`, `C:/x`, `\\servidor`): la instantánea no lleva rutas absolutas.
func validRelativePath(value string) error {
	switch {
	case strings.TrimSpace(value) == "":
		return fmt.Errorf("no puede estar vacía")
	case isAbsolutePath(value):
		return fmt.Errorf("no puede ser absoluta: la instantánea lleva rutas relativas a la carpeta maestra")
	}
	return nil
}

func isAbsolutePath(value string) bool {
	value = strings.ReplaceAll(value, `\`, "/")
	if path.IsAbs(value) {
		return true
	}
	return len(value) >= 2 && value[1] == ':' && (value[0]|0x20 >= 'a' && value[0]|0x20 <= 'z')
}

// validBase comprueba que una base es el nombre de una referencia: no vacía, sin espacios ni
// caracteres de control, y ni un SHA ni una ruta absoluta (la instantánea es política, no
// resultados). Es más laxa que un nombre de rama porque `--base` admite cualquier referencia
// que git resuelva (`origin/main`, `HEAD~1`).
func validBase(value string) error {
	switch {
	case value == "":
		return fmt.Errorf("no puede estar vacía")
	case isObjectID(value):
		return fmt.Errorf("es un identificador de objeto: la base se guarda como nombre de referencia, nunca como SHA")
	case isAbsolutePath(value):
		return fmt.Errorf("es una ruta absoluta: la base se guarda como nombre de referencia")
	}
	for _, char := range value {
		if char <= ' ' || char == 0x7f {
			return fmt.Errorf("no puede contener espacios ni caracteres de control")
		}
	}
	return nil
}

// isObjectID dice si value es un identificador de objeto completo de git: 40 hexadecimales
// (SHA-1) o 64 (SHA-256).
func isObjectID(value string) bool {
	if len(value) != 40 && len(value) != 64 {
		return false
	}
	for _, char := range value {
		switch {
		case char >= '0' && char <= '9', char >= 'a' && char <= 'f', char >= 'A' && char <= 'F':
		default:
			return false
		}
	}
	return true
}
