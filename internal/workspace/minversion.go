package workspace

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// AxiomSection es el bloque `axiom:` de axiom.yaml: lo que el proyecto exige del
// binario de Axiom.
type AxiomSection struct {
	// MinVersion es la versión mínima de Axiom que exige el proyecto (X.Y.Z, con `v`
	// inicial opcional); vacía si no exige ninguna. La sube a mano quien mantiene el
	// proyecto: `axiom sync` nunca la escribe.
	MinVersion string `yaml:"min_version,omitempty"`
}

// minVersionPattern es la gramática de `axiom.min_version`: X.Y.Z sin ceros a la
// izquierda, con `v` opcional y sin sufijos.
var minVersionPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// DevVersion es la versión de un binario compilado sin versión inyectada. Como la
// autoactualización, la versión mínima no se compara con él.
const DevVersion = "dev"

// validateMinVersion exige que `axiom.min_version`, si se declara, sea una versión
// X.Y.Z. Un valor distinto es un error de configuración de la base.
func validateMinVersion(value string) error {
	if value == "" || minVersionPattern.MatchString(value) {
		return nil
	}
	return fmt.Errorf("el campo 'axiom.min_version' debe ser una versión X.Y.Z (por ejemplo, \"3.12.0\"); se leyó %q", value)
}

// MinVersionError dice que el binario es más antiguo que la versión mínima que
// exige el proyecto.
type MinVersionError struct {
	Required string // axiom.min_version tal como se declaró
	Current  string // versión del binario
}

func (e *MinVersionError) Error() string {
	return fmt.Sprintf("este proyecto exige Axiom ≥ %s; tienes %s; ejecuta `axiom upgrade`", e.Required, e.Current)
}

// CheckMinVersion compara la versión del binario con `axiom.min_version`. Devuelve
// nil si el proyecto no exige versión, si el binario es `dev` o si la cumple.
func (c *WorkspaceConfig) CheckMinVersion(binary string) *MinVersionError {
	if c == nil {
		return nil
	}
	required := strings.TrimSpace(c.Axiom.MinVersion)
	current := strings.TrimSpace(binary)
	if required == "" || current == DevVersion || system.VersionAtLeast(current, required) {
		return nil
	}
	return &MinVersionError{Required: required, Current: current}
}
