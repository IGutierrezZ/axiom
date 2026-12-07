package opencodedefault

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/components/mutationjournal"
	"github.com/IGutierrezZ/axiom/v4/internal/legacyhome"
)

const (
	ManagedAgent       = "axiom-orchestrator"
	LegacyManagedAgent = "gentle-orchestrator"
	schema             = "axiom.opencode-default-agent"
	// legacySchema es el nombre de los ficheros de propiedad ya escritos en disco;
	// se acepta al leer y se reescribe con schema cuando se vuelva a escribir.
	legacySchema = "gentle-ai.opencode-default-agent"
	version      = 1
)

type ownership struct {
	Schema          string `json:"schema"`
	Version         int    `json:"version"`
	State           string `json:"state"`
	PreviousState   string `json:"previous_state"`
	PreviousDefault string `json:"previous_default,omitempty"`
}
type fieldValue struct {
	present bool
	value   string
}
type InstallPlan struct {
	settingsPath  string
	owned         *ownership
	recapture     bool
	preserveJSONC bool
}
type UninstallPlan struct {
	settingsPath  string
	settingsExist bool
	current       fieldValue
	owned         *ownership
}

func OwnershipPath(settingsPath string) string {
	return filepath.Join(filepath.Dir(settingsPath), ".axiom-default-agent.json")
}

// migrateLegacyOwnership renombra el marcador heredado
// `.gentle-ai-default-agent.json` a `.axiom-default-agent.json` si el nuevo no
// existe. Existe solo para retirar el nombre heredado; nunca pisa.
func migrateLegacyOwnership(settingsPath string) error {
	legacy := filepath.Join(filepath.Dir(settingsPath), ".gentle-ai-default-agent.json")
	if _, err := legacyhome.MoveIfAbsent(legacy, OwnershipPath(settingsPath)); err != nil {
		return fmt.Errorf("migrate legacy default-agent ownership: %w", err)
	}
	return nil
}

// PrepareInstall prepara la escritura de default_agent en la configuración global:
// el documento se vuelve a codificar entero, con su BOM y el orden de sus reglas
// de permission.
func PrepareInstall(settingsPath string) (*InstallPlan, error) {
	return prepareInstall(settingsPath, false)
}

// PrepareInstallPreservingJSONC es PrepareInstall para la configuración de un
// proyecto: si es un .jsonc con contenido, conserva sus comentarios y su formato
// y solo reescribe default_agent.
func PrepareInstallPreservingJSONC(settingsPath string) (*InstallPlan, error) {
	return prepareInstall(settingsPath, true)
}

func prepareInstall(settingsPath string, preserveJSONC bool) (*InstallPlan, error) {
	if err := migrateLegacyOwnership(settingsPath); err != nil {
		return nil, err
	}
	root, _, exists, _, err := readSettings(settingsPath)
	if err != nil {
		return nil, err
	}
	owned, err := readOwnership(OwnershipPath(settingsPath))
	if err != nil {
		return nil, err
	}
	agents, _ := root["agent"].(map[string]any)
	_, managedAgentPresent := agents[ManagedAgent]
	if !managedAgentPresent {
		_, managedAgentPresent = agents[LegacyManagedAgent]
	}
	return &InstallPlan{settingsPath: settingsPath, owned: owned, recapture: !exists || !managedAgentPresent, preserveJSONC: preserveJSONC}, nil
}
func (p *InstallPlan) Apply() (bool, error) {
	_, raw, _, current, err := readSettings(p.settingsPath)
	if err != nil {
		return false, err
	}
	owned := p.owned
	if owned == nil || p.recapture || !current.present || (current.value != ManagedAgent && current.value != LegacyManagedAgent) {
		owned = newOwnership(current)
	}
	// La fusión conserva el BOM del fichero y el orden de las reglas de permission
	// del usuario: OpenCode las resuelve por última coincidencia, y ordenarlas
	// cambiaría su política. Un opencode.jsonc de proyecto con contenido conserva
	// además sus comentarios y su formato: solo se reescribe default_agent.
	merge := filemerge.MergeJSONObjects
	if p.preserveJSONC && strings.HasSuffix(p.settingsPath, ".jsonc") && len(bytes.TrimSpace(raw)) > 0 {
		merge = filemerge.MergeJSONObjectsPreserveJSONC
	}
	settings, err := merge(raw, encode(map[string]any{"default_agent": ManagedAgent}))
	if err != nil {
		return false, fmt.Errorf("set default_agent in %q: %w", p.settingsPath, err)
	}
	metadata := encode(owned)
	ownerPath := OwnershipPath(p.settingsPath)
	ownerRaw, _ := os.ReadFile(ownerPath)
	changed := !bytes.Equal(raw, settings) || !bytes.Equal(ownerRaw, metadata)
	if err := writePair(p.settingsPath, settings, true, ownerPath, metadata, true); err != nil {
		return false, err
	}
	return changed, nil
}
func PrepareUninstall(settingsPath string) (*UninstallPlan, error) {
	if err := migrateLegacyOwnership(settingsPath); err != nil {
		return nil, err
	}
	_, _, exists, current, err := readSettings(settingsPath)
	if err != nil {
		return nil, err
	}
	owned, err := readOwnership(OwnershipPath(settingsPath))
	if err != nil {
		return nil, err
	}
	return &UninstallPlan{settingsPath: settingsPath, settingsExist: exists, current: current, owned: owned}, nil
}

// HasWork indica si la desinstalación tiene algo propio que hacer: devolver o
// quitar el default_agent que puso Axiom, o borrar su fichero de propiedad. Sin
// nada de eso, Apply no tiene por qué reescribir un documento que no cambió.
func (p *UninstallPlan) HasWork() bool {
	if p.owned != nil {
		return true
	}
	return p.settingsExist && p.current.present && (p.current.value == ManagedAgent || p.current.value == LegacyManagedAgent)
}

func (p *UninstallPlan) Apply(cleaned []byte, settingsExist bool) (changed, removed bool, err error) {
	root := map[string]any{}
	if settingsExist {
		if root, err = filemerge.UnmarshalJSONObject(cleaned); err != nil {
			return false, false, fmt.Errorf("parse cleaned OpenCode settings: %w", err)
		}
	}
	// El documento limpiado se edita en vez de volver a codificarse: así conserva
	// su BOM y el orden de las reglas de permission del usuario.
	settings := cleaned
	if p.settingsExist && p.current.present && (p.current.value == ManagedAgent || p.current.value == LegacyManagedAgent) {
		if p.owned == nil || p.owned.PreviousState == "absent" {
			delete(root, "default_agent")
			// Retira todas las apariciones: con la clave repetida, OpenCode leería la última.
			for {
				next := filemerge.RemoveTopLevelJSONCValue(settings, "default_agent")
				if bytes.Equal(next, settings) {
					break
				}
				settings = next
			}
		} else {
			root["default_agent"] = p.owned.PreviousDefault
			if settings, err = filemerge.MergeJSONObjects(cleaned, encode(map[string]any{"default_agent": p.owned.PreviousDefault})); err != nil {
				return false, false, fmt.Errorf("restore default_agent in %q: %w", p.settingsPath, err)
			}
		}
	}
	settingsExist = settingsExist && len(root) > 0
	if !settingsExist {
		settings = nil
	}
	currentRaw, readErr := os.ReadFile(p.settingsPath)
	currentExists := readErr == nil
	if readErr != nil && !os.IsNotExist(readErr) {
		return false, false, readErr
	}
	changed = currentExists != settingsExist || (settingsExist && !bytes.Equal(currentRaw, settings)) || p.owned != nil
	if err := writePair(p.settingsPath, settings, settingsExist, OwnershipPath(p.settingsPath), nil, false); err != nil {
		return false, false, err
	}
	return changed, currentExists && !settingsExist, nil
}
func readSettings(path string) (map[string]any, []byte, bool, fieldValue, error) {
	raw, err := readRegular(path)
	if os.IsNotExist(err) {
		return map[string]any{}, nil, false, fieldValue{}, nil
	}
	if err != nil {
		return nil, nil, false, fieldValue{}, fmt.Errorf("read OpenCode settings %q: %w", path, err)
	}
	root, err := filemerge.UnmarshalJSONObject(raw)
	if err != nil {
		return nil, nil, false, fieldValue{}, fmt.Errorf("parse OpenCode settings %q: %w", path, err)
	}
	current, err := defaultField(root)
	if err != nil {
		return nil, nil, false, fieldValue{}, err
	}
	return root, raw, true, current, nil
}
func readOwnership(path string) (*ownership, error) {
	raw, err := readRegular(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read OpenCode default ownership %q: %w", path, err)
	}
	var owned ownership
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&owned); err != nil {
		return nil, fmt.Errorf("decode OpenCode default ownership %q: %w", path, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("decode OpenCode default ownership %q: trailing data", path)
	}
	validPrevious := owned.PreviousState == "absent" && owned.PreviousDefault == "" || owned.PreviousState == "value"
	if (owned.Schema != schema && owned.Schema != legacySchema) || owned.Version != version || owned.State != "managed" || !validPrevious {
		return nil, fmt.Errorf("invalid OpenCode default ownership %q", path)
	}
	return &owned, nil
}
func readRegular(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file")
	}
	return os.ReadFile(path)
}
func defaultField(root map[string]any) (fieldValue, error) {
	value, exists := root["default_agent"]
	if !exists {
		return fieldValue{}, nil
	}
	text, ok := value.(string)
	if !ok {
		return fieldValue{}, fmt.Errorf("OpenCode default_agent must be a string")
	}
	return fieldValue{present: true, value: text}, nil
}
func newOwnership(previous fieldValue) *ownership {
	owned := &ownership{Schema: schema, Version: version, State: "managed", PreviousState: "absent"}
	if previous.present {
		owned.PreviousState = "value"
		owned.PreviousDefault = previous.value
	}
	return owned
}
func encode(value any) []byte {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err) // Values are either decoded JSON or the fixed ownership struct.
	}
	return append(raw, '\n')
}
func writePair(settingsPath string, settings []byte, keepSettings bool, ownerPath string, owner []byte, keepOwner bool) error {
	journal := mutationjournal.New(filepath.Dir(settingsPath))
	if err := journal.Capture(settingsPath); err != nil {
		return err
	}
	if err := journal.Capture(ownerPath); err != nil {
		return err
	}
	mutate := func(path string, data []byte, keep bool) error {
		if keep {
			_, err := journal.WriteWithMode(path, data, 0o644)
			return err
		}
		_, err := journal.Remove(path)
		return err
	}
	if err := mutate(settingsPath, settings, keepSettings); err != nil {
		return fmt.Errorf("update OpenCode settings: %w (rollback: %v)", err, journal.Restore())
	}
	if err := mutate(ownerPath, owner, keepOwner); err != nil {
		return fmt.Errorf("update OpenCode default ownership: %w (rollback: %v)", err, journal.Restore())
	}
	return nil
}
