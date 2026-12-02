package workspace

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// EngramSection es el bloque `engram:` de axiom.yaml: cómo deben usar los agentes
// la memoria de Engram en este proyecto.
type EngramSection struct {
	// CapturePrompts decide si el protocolo de Engram que inyecta `axiom sync` en el
	// proyecto deja que los guardados capturen el prompt literal de la persona. nil
	// (sin declarar) equivale a true, el comportamiento de siempre. Un valor que no
	// es booleano es un error de configuración de la base.
	CapturePrompts *bool `yaml:"capture_prompts,omitempty"`
}

// UnmarshalYAML decodifica el bloque y, si `capture_prompts` no es booleano,
// devuelve un error que nombra la clave en lugar del genérico de yaml.v3.
func (s *EngramSection) UnmarshalYAML(node *yaml.Node) error {
	type plain EngramSection
	var decoded plain
	if err := node.Decode(&decoded); err != nil {
		return fmt.Errorf("el campo 'engram.capture_prompts' debe ser true o false: %w", err)
	}
	*s = EngramSection(decoded)
	return nil
}

// PromptCaptureEnabled dice si el proyecto deja capturar prompts en Engram. Sin
// configuración, o sin la clave, la captura sigue activada.
func (c *WorkspaceConfig) PromptCaptureEnabled() bool {
	if c == nil || c.Engram.CapturePrompts == nil {
		return true
	}
	return *c.Engram.CapturePrompts
}
