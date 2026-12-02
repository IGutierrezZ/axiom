package workspace

// TopologyType define las topologías de espacio de trabajo admitidas en Axiom.
// La topología de repositorio de especificaciones separado que existió antes de
// INC-25 fue retirada (RF-TOP-08) y ya no tiene constante: el cargador la
// rechaza con un mensaje que nombra `multirepo` (loader.go).
type TopologyType string

const (
	// TopologyMonorepoEmbedded: código y especificaciones conviven en el mismo repositorio.
	TopologyMonorepoEmbedded TopologyType = "monorepo-embedded"

	// TopologyMultirepo: múltiples repositorios de código por roles y repositorio canónico de especificaciones obligatorio.
	TopologyMultirepo TopologyType = "multirepo"
)

// WorkspaceSection encapsula la identidad, topología y rutas base del espacio de trabajo.
type WorkspaceSection struct {
	Name            string       `yaml:"name"`
	Topology        TopologyType `yaml:"topology"`
	SpecsRepository string       `yaml:"specs_repository"`
	Root            string       `yaml:"root,omitempty"`

	// SkillRoots declara directorios versionados con skills canónicas fuera de
	// "skills/" (p. ej. "internal/assets/skills"). Las rutas son relativas al
	// proyecto; CleanSkillRoot define cuáles son válidas.
	SkillRoots []string `yaml:"skill_roots,omitempty"`
}

// RepositoryEntry define una ruta a un repositorio o componente local.
type RepositoryEntry struct {
	Path string `yaml:"path"`
}

// RoleConfig define las responsabilidades, tecnologías y repositorios asignados a un rol.
type RoleConfig struct {
	Name         string            `yaml:"name"`
	Repositories []RepositoryEntry `yaml:"repositories"`
	Tech         []string          `yaml:"tech,omitempty"`
	GatePolicy   string            `yaml:"gate_policy,omitempty"` // blocking, deferred u optional (vocabulario de multirole)
	// BranchTemplate es la plantilla de nombre de la rama de este rol (C-07-f); solo
	// rige en multirepo. Se valida en Declarations.BranchTemplatesErr.
	BranchTemplate string `yaml:"branch_template,omitempty"`
}

// GovernanceConfig define configuraciones transversales del proyecto.
type GovernanceConfig struct {
	Language     string `yaml:"language,omitempty"`
	SharedMemory string `yaml:"shared_memory,omitempty"`
	// SemanticAnalysis ya no tiene efecto: se lee solo para avisar (ObsoleteKeyWarnings).
	SemanticAnalysis string `yaml:"semantic_analysis,omitempty"`
	Context          string `yaml:"context,omitempty"`
}

// WorkspaceConfig es la raíz del archivo de configuración axiom.yaml.
//
// TechnicalContext, Git y Repositories se decodifican aparte y de forma
// estricta (D-04), por eso llevan yaml:"-": la decodificación base ignora esas
// claves y parseLayered las rellena solo cuando el bloque es válido.
//
// Git es la política de ramas ya resuelta (RF-TOP-09): tras una carga correcta
// nunca es nil, y lo que axiom.yaml no declara lleva su valor por defecto. Es nil
// solo en una configuración construida a mano o cuando el bloque `git:` es
// inválido (el motivo queda en Declarations.GitErr).
//
// Workflow es el carril de trabajo ya resuelto (RF-TOP-11): tras una carga correcta
// nunca es nil y Lane siempre está relleno (`sdd` sin declaración). Es nil solo en
// una configuración construida a mano o cuando el bloque `workflow:` es inválido
// (el motivo queda en Declarations.WorkflowErr).
//
// Delivery conserva lo declarado en `delivery:` (umbral del aviso de cambio
// grande): es nil sin bloque y también cuando el bloque es inválido (el motivo
// queda en Declarations.DeliveryErr).
//
// AcceptanceTests conserva lo declarado en `acceptance_tests:` (RF-TOP-19): es nil
// sin bloque y también cuando el bloque es inválido (el motivo queda en
// Declarations.AcceptanceTestsErr).
//
// Repositories, en cambio, conserva lo declarado en `repositories:` (RF-TOP-10),
// sin resolver la herencia de Git: es nil sin bloque o sin entradas, y también
// cuando el bloque es inválido (el motivo queda en Declarations.RepositoriesErr).
type WorkspaceConfig struct {
	Workspace        WorkspaceSection        `yaml:"workspace"`
	Axiom            AxiomSection            `yaml:"axiom,omitempty"`
	Engram           EngramSection           `yaml:"engram,omitempty"`
	Roles            map[string]RoleConfig   `yaml:"roles"`
	Governance       GovernanceConfig        `yaml:"governance,omitempty"`
	TechnicalContext *TechnicalContextConfig `yaml:"-"`
	Git              *GitConfig              `yaml:"-"`
	Workflow         *WorkflowConfig         `yaml:"-"`
	Delivery         *DeliveryConfig         `yaml:"-"`
	Repositories     []RepositoryPolicy      `yaml:"-"`
	Integrations     *IntegrationsConfig     `yaml:"-"`
	AcceptanceTests  *AcceptanceTestsConfig  `yaml:"-"`
}

// ValidationReport contiene el resultado determinista de la validación del espacio de trabajo.
type ValidationReport struct {
	Valid         bool         `json:"valid"`
	Topology      TopologyType `json:"topology"`
	WorkspaceRoot string       `json:"workspace_root"`
	CheckedPaths  []string     `json:"checked_paths"`
	Errors        []string     `json:"errors"`
	Warnings      []string     `json:"warnings"`
}
