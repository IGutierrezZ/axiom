package workspace

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

// EngramProjectConfigPath es el fichero con el que Engram fija el proyecto de una
// carpeta (`engram init`): `project_name` manda sobre la detección por carpeta.
var EngramProjectConfigPath = filepath.Join(".engram", "config.json")

// EngramProjectConfig es el `<maestra>/.engram/config.json` de un multirepo
// (RF-ENG-08): el proyecto de Engram que recibe la entrada MCP con `--project`.
type EngramProjectConfig struct {
	Master string // carpeta maestra
	Path   string // ruta absoluta del fichero
	Exists bool   // el fichero existe, aunque no sea legible
	Name   string // project_name sin espacios; "" si falta, es ilegible o está vacío
}

// LocateEngramProjectConfig localiza la maestra desde start (también desde un
// repositorio o un worktree de rol o de specs) y lee su `.engram/config.json`.
// ok es false fuera de un multirepo o sin axiom.yaml cargable: entonces no hay
// proyecto fijado que leer. err solo informa de un fichero que existe y no se
// puede leer; un contenido que no es JSON deja Name vacío, sin error.
func LocateEngramProjectConfig(start string) (cfg EngramProjectConfig, ok bool, err error) {
	loc, locErr := Locate(start)
	if locErr != nil || loc.Config == nil || loc.Config.Workspace.Topology != TopologyMultirepo {
		return EngramProjectConfig{}, false, nil
	}
	cfg = EngramProjectConfig{Master: loc.Master, Path: filepath.Join(loc.Master, EngramProjectConfigPath)}
	raw, readErr := os.ReadFile(cfg.Path)
	switch {
	case os.IsNotExist(readErr):
		return cfg, true, nil
	case readErr != nil:
		return cfg, true, fmt.Errorf("leer %s: %w", cfg.Path, readErr)
	}
	cfg.Exists = true
	var doc struct {
		ProjectName string `json:"project_name"`
	}
	if json.Unmarshal(raw, &doc) == nil {
		cfg.Name = strings.TrimSpace(doc.ProjectName)
	}
	return cfg, true, nil
}

// EngramProjectName devuelve el proyecto de Engram fijado en la maestra del
// multirepo que contiene start, o "" si no hay ninguno utilizable.
func EngramProjectName(start string) string {
	cfg, ok, err := LocateEngramProjectConfig(start)
	if !ok || err != nil {
		return ""
	}
	return cfg.Name
}
