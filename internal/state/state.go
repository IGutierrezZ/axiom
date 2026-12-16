package state

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

const stateDir = ".axiom"
const stateFile = "state.json"

// DefaultUpstreamVersion is the upstream release this fork is reconciled
// against: upstream tag v5.1.0 / commit d64b1c1b. The 2026-12-07 absorption
// round reviewed upstream up to origin/main 413c4f92, past that tag; the
// previous reference was the frozen v3.4.0 ceiling of INC-20 (decision D4,
// docs/upstream-absorption-ledger.md). Audit-only metadata: no update, upgrade
// or sync path may read it to trigger anything (RF-UPD-08).
const DefaultUpstreamVersion = "5.1.0"

// NewInstallState returns the state for a freshly established ecosystem. It is
// the only place the initial upstream_version is set: writes stay lossless and
// never invent a field the caller did not set (RF-UPD-08 records the "valor
// inicial"; it does not authorize mutating every later write).
func NewInstallState() InstallState {
	return InstallState{UpstreamVersion: DefaultUpstreamVersion}
}

// ModelAssignmentState is the JSON-serialisable form of a provider+model pair
// used by OpenCode-style model assignments. It mirrors model.ModelAssignment
// but lives in the state package to avoid an import cycle.
// Effort is the reasoning effort level ("" | "low" | "medium" | "high");
// omitempty ensures backward-compatibility with existing state files.
type ModelAssignmentState struct {
	ProviderID string `json:"provider_id"`
	ModelID    string `json:"model_id"`
	Effort     string `json:"effort,omitempty"`
}

// CodexOrchestratorAssignmentState is the persisted main-session assignment.
type CodexOrchestratorAssignmentState struct {
	Model  string `json:"model"`
	Effort string `json:"effort"`
}

// ClaudePhaseAssignmentState is the JSON-serialisable form of a Claude
// subagent model+effort assignment. Empty Effort means Claude Code default.
type ClaudePhaseAssignmentState struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

// CopilotPhaseAssignmentState es la forma serializable de la asignación de
// modelo y esfuerzo de un agente de Copilot. Model es texto libre en formato de
// nombre de VS Code ("Claude Sonnet 4.6 (copilot)"); Effort vacío significa que
// el agente hereda el de la conversación.
type CopilotPhaseAssignmentState struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

// CopilotAssignmentsToState convierte las asignaciones de la selección a su forma
// persistida. Devuelve nil si no hay ninguna, para que omitempty no escriba la clave.
func CopilotAssignmentsToState(assignments map[string]model.CopilotPhaseAssignment) map[string]CopilotPhaseAssignmentState {
	if len(assignments) == 0 {
		return nil
	}
	converted := make(map[string]CopilotPhaseAssignmentState, len(assignments))
	for phase, assignment := range assignments {
		converted[phase] = CopilotPhaseAssignmentState{Model: assignment.Model, Effort: assignment.Effort}
	}
	return converted
}

// CopilotAssignments devuelve las asignaciones persistidas como las usa la
// selección, o nil si no hay ninguna. No valida: quien las aplica lo hace con
// model.ValidateCopilotPhaseAssignments.
func (s InstallState) CopilotAssignments() map[string]model.CopilotPhaseAssignment {
	if len(s.CopilotPhaseAssignments) == 0 {
		return nil
	}
	converted := make(map[string]model.CopilotPhaseAssignment, len(s.CopilotPhaseAssignments))
	for phase, assignment := range s.CopilotPhaseAssignments {
		converted[phase] = model.CopilotPhaseAssignment{Model: assignment.Model, Effort: assignment.Effort}
	}
	return converted
}

// InstallState holds the persisted user selections from the last install run.
type InstallState struct {
	InstalledAgents        []string            `json:"installed_agents"`
	InstalledBinaryVersion string              `json:"installed_binary_version,omitempty"`
	ManagedAssetDigest     string              `json:"managed_asset_digest,omitempty"`
	SelectionConfigured    bool                `json:"selection_configured,omitempty"`
	Components             []model.ComponentID `json:"components,omitempty"`
	Skills                 []model.SkillID     `json:"skills,omitempty"`
	SDDMode                model.SDDModeID     `json:"sdd_mode,omitempty"`
	StrictTDD              bool                `json:"strict_tdd,omitempty"`
	// CommunityTools records optional tools explicitly selected in the Axiom
	// installer. Configured distinguishes a completed empty selection from legacy
	// state files that predate persistence of this choice.
	CommunityTools           []string `json:"community_tools,omitempty"`
	CommunityToolsConfigured bool     `json:"community_tools_configured,omitempty"`

	// ClaudeModelAssignments maps SDD phase names (e.g. "sdd-explore") to a
	// Claude model alias ("fable", "opus", "sonnet", "haiku"). Persisted so that
	// `axiom sync` preserves the user's model choices instead of falling
	// back to the "balanced" preset every time.
	ClaudeModelAssignments map[string]string `json:"claude_model_assignments,omitempty"`

	// ClaudePhaseAssignments maps SDD phase names to Claude model+effort assignments.
	// It supersedes ClaudeModelAssignments while preserving backward compatibility.
	ClaudePhaseAssignments map[string]ClaudePhaseAssignmentState `json:"claude_phase_assignments,omitempty"`

	// CopilotPhaseAssignments maps SDD phase names to the model and reasoning
	// effort of the GitHub Copilot agent for that phase. Absent = the agents are
	// generated without `model` and inherit the conversation's.
	CopilotPhaseAssignments map[string]CopilotPhaseAssignmentState `json:"copilot_phase_assignments,omitempty"`

	// KiroPhaseAssignments maps SDD phase names to the Kiro model id of the agent
	// for that phase (`model:` in .kiro/agents/<phase>.md). Absent = the agents
	// are generated without `model` and use Kiro's default model.
	KiroPhaseAssignments map[string]string `json:"kiro_phase_assignments,omitempty"`

	// CodexModelAssignments maps SDD phase names to a Codex reasoning_effort value
	// (low|medium|high|xhigh). Persisted so that `axiom sync` preserves the
	// user's per-phase effort preset instead of falling back to Recommended.
	CodexModelAssignments map[string]string `json:"codexModelAssignments,omitempty"`

	// CodexOrchestratorAssignment is optional so legacy state preserves the user's top-level Codex configuration.
	CodexOrchestratorAssignment *CodexOrchestratorAssignmentState `json:"codexOrchestratorAssignment,omitempty"`

	// CodexCarrilModelAssignments maps the three carril profile names
	// (sdd-strong|sdd-mid|sdd-cheap) to OpenAI subscription model IDs
	// (e.g. "gpt-5.6-sol", "gpt-5.6-luna"). Persisted so that `axiom sync`
	// regenerates profile files with the user's chosen model per tier.
	// Absent/empty = resolve to DefaultCarrilModels at runtime (backward-compat).
	CodexCarrilModelAssignments map[string]string `json:"codexCarrilModelAssignments,omitempty"`

	// CodexPhaseModelAssignments maps each of the 13 SDD phase names to the
	// model id the user assigned in the Custom per-phase picker (e.g. "gpt-5.6-sol").
	// When non-nil, overrides the carril-level model selection for that phase.
	// Absent/nil = not using custom per-phase assignments (preset/carril behavior
	// unchanged for backward-compatibility).
	CodexPhaseModelAssignments map[string]string `json:"codexPhaseModelAssignments,omitempty"`

	// ModelAssignments maps sub-agent names to provider/model pairs (OpenCode).
	ModelAssignments map[string]ModelAssignmentState `json:"model_assignments,omitempty"`

	// IgnoredPersona es la persona guardada por una versión anterior ("gentleman",
	// "neutral", "custom"…) que Axiom ya no admite: solo existe la persona de
	// Axiom. Se descarta al leer el estado, quien lo lee puede avisar y no se
	// persiste, así que la siguiente escritura ya no incluye la clave.
	IgnoredPersona string `json:"-"`

	// IgnoredPreset es el preset guardado por una versión anterior
	// ("full-gentleman", "ecosystem-only", "minimal", "custom") que Axiom ya no
	// admite: instala el conjunto de componentes por defecto o los que se elijan.
	// Igual que IgnoredPersona: se descarta al leer, quien lo lee puede avisar y no
	// se persiste.
	IgnoredPreset string `json:"-"`

	// IgnoredAgents son los agentes de installed_agents que el catálogo ya no conoce
	// (agentes retirados). El estado los descarta al leerse, para que una instalación
	// anterior siga cargando y sincronizando el resto, y quien lo lee puede avisar.
	// No se persiste: la siguiente escritura del estado ya no los incluye.
	IgnoredAgents []string `json:"-"`

	// IgnoredComponents son los componentes de components que Axiom ya no admite
	// (por ejemplo, GGA). Igual que IgnoredAgents: se descartan al leer el estado
	// para que siga cargando, quien lo lee puede avisar y no se persisten.
	IgnoredComponents []model.ComponentID `json:"-"`

	// LastUpdateCheck records the last time a successful remote update check was
	// performed. Used by the cooldown gate (UpdateCheckTTL = 6h) to avoid
	// hitting the GitHub API on every launch. Nil = never checked, so the
	// check will always run on first launch (safe back-compat for existing
	// state files that lack the field entirely).
	LastUpdateCheck *time.Time `json:"last_update_check,omitempty"`

	// PendingSync is set to true when a axiom self-upgrade succeeded and
	// the process is about to exit (restart required). The next launch reads
	// this flag and runs sync automatically before entering the normal flow,
	// then clears the flag on success. On sync failure the flag is left set
	// so the following launch retries idempotently.
	// False (zero value) = no deferred sync pending. Omitted from JSON when
	// false for backward-compatibility with existing state files.
	PendingSync bool `json:"pending_sync,omitempty"`

	BackgroundIntent model.OpenCodeBackgroundIntent `json:"opencode_background_subagents,omitempty"`

	// PiBackgroundIntent is the managed Pi background-subagent choice. It is
	// persisted separately from the OpenCode field because each key is part of
	// an independent state contract.
	PiBackgroundIntent model.PiBackgroundIntent `json:"pi_background_subagents,omitempty"`

	// UpstreamVersion records the upstream version this fork is reconciled
	// against. Only NewInstallState sets it, to DefaultUpstreamVersion: Write
	// and WriteReconciled never invent the field and never overwrite a value
	// already present, so an ecosystem established by an older version keeps
	// its original reference. Audit-only metadata: no update, upgrade or sync
	// path may read it to trigger anything (RF-UPD-08).
	UpstreamVersion string `json:"upstream_version,omitempty"`
}

// UnmarshalJSON descarta los agentes, los componentes, la persona y el preset
// retirados y los deja en los campos Ignored*, para que el estado siga cargando.
func (s *InstallState) UnmarshalJSON(data []byte) error {
	type plainInstallState InstallState
	var decoded plainInstallState
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}

	*s = InstallState(decoded)
	s.IgnoredPersona = ignoredPersona(fields["persona"])
	s.IgnoredPreset = ignoredPreset(fields["preset"])
	s.InstalledAgents, s.IgnoredAgents = splitKnownAgents(s.InstalledAgents)
	s.Components, s.IgnoredComponents = splitKnownComponents(s.Components)
	return nil
}

// ignoredPersona devuelve la persona guardada en el estado cuando no es la de
// Axiom. La clave ausente, vacía o "axiom" se acepta en silencio.
func ignoredPersona(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	value = strings.TrimSpace(value)
	if value == "" || value == "axiom" {
		return ""
	}
	return value
}

// ignoredPreset devuelve el preset guardado en el estado cuando no está vacío:
// ninguno de los presets existe ya.
func ignoredPreset(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// Path returns the absolute path to the canonical Axiom state file for the given home directory.
func Path(homeDir string) string {
	return system.StatePath(homeDir)
}

// Bootstrap ensures that the canonical state directory exists.
func Bootstrap(homeDir string) error {
	canonicalPath := Path(homeDir)
	return os.MkdirAll(filepath.Dir(canonicalPath), 0o755)
}

// Read reads and unmarshals the state file from the given home directory.
// Returns an error if the file does not exist or cannot be decoded.
func Read(homeDir string) (InstallState, error) {
	return readStateFile(Path(homeDir))
}

// readStateFile lee y decodifica el documento de estado de una ruta concreta.
func readStateFile(path string) (InstallState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return InstallState{}, err
	}
	var s InstallState
	if err := json.Unmarshal(data, &s); err != nil {
		return InstallState{}, err
	}
	return s, nil
}

func (s *InstallState) SetSelection(selection model.Selection) {
	s.SelectionConfigured = true
	s.Components = append([]model.ComponentID(nil), selection.Components...)
	s.Skills = append([]model.SkillID(nil), selection.Skills...)
	s.SDDMode, s.StrictTDD = selection.SDDMode, selection.StrictTDD
}

func (s InstallState) RestoreSelection(selection *model.Selection) {
	if !s.SelectionConfigured {
		return
	}
	selection.Components = append([]model.ComponentID(nil), s.Components...)
	selection.Skills = append([]model.SkillID(nil), s.Skills...)
	selection.SDDMode, selection.StrictTDD = s.SDDMode, s.StrictTDD
}

// MergeAgents returns a new InstallState that combines existing with the
// provided newAgents. The new agents are appended to existing.InstalledAgents
// with deduplication. All other persisted selections, including community
// tools and model assignments, are preserved from existing.
//
// This is the correct operation for an incremental `--agent X` install: the
// caller loads the persisted state, calls MergeAgents, and writes the result
// back. A full TUI install should use Write directly so that the TUI selection
// is the source of truth.
func MergeAgents(existing InstallState, newAgents []string) InstallState {
	seen := make(map[string]struct{}, len(existing.InstalledAgents))
	merged := make([]string, 0, len(existing.InstalledAgents)+len(newAgents))

	for _, a := range existing.InstalledAgents {
		if _, ok := seen[a]; !ok {
			seen[a] = struct{}{}
			merged = append(merged, a)
		}
	}
	for _, a := range newAgents {
		if _, ok := seen[a]; !ok {
			seen[a] = struct{}{}
			merged = append(merged, a)
		}
	}

	return InstallState{
		InstalledAgents:             merged,
		InstalledBinaryVersion:      existing.InstalledBinaryVersion,
		ManagedAssetDigest:          existing.ManagedAssetDigest,
		SelectionConfigured:         existing.SelectionConfigured,
		Components:                  existing.Components,
		Skills:                      existing.Skills,
		SDDMode:                     existing.SDDMode,
		StrictTDD:                   existing.StrictTDD,
		CommunityTools:              existing.CommunityTools,
		CommunityToolsConfigured:    existing.CommunityToolsConfigured,
		ModelAssignments:            existing.ModelAssignments,
		ClaudeModelAssignments:      existing.ClaudeModelAssignments,
		ClaudePhaseAssignments:      existing.ClaudePhaseAssignments,
		CopilotPhaseAssignments:     existing.CopilotPhaseAssignments,
		KiroPhaseAssignments:        existing.KiroPhaseAssignments,
		CodexModelAssignments:       existing.CodexModelAssignments,
		CodexOrchestratorAssignment: existing.CodexOrchestratorAssignment,
		CodexCarrilModelAssignments: existing.CodexCarrilModelAssignments,
		CodexPhaseModelAssignments:  existing.CodexPhaseModelAssignments,
		LastUpdateCheck:             existing.LastUpdateCheck,
		PendingSync:                 existing.PendingSync,

		BackgroundIntent:   existing.BackgroundIntent,
		PiBackgroundIntent: existing.PiBackgroundIntent,
		UpstreamVersion:    existing.UpstreamVersion,
	}
}

// Write persists the full install state to disk under the given home directory.
// It creates the canonical state directory if it does not already exist.
func Write(homeDir string, s InstallState) error {
	return writeStateFile(Path(homeDir), s)
}

// writeStateFile persiste el documento de estado en una ruta concreta y crea su
// directorio si hace falta.
func writeStateFile(targetPath string, s InstallState) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := marshal(s)
	if err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomic(targetPath, data, 0o644)
	return err
}

// WriteReconciled persists install state and treats an atomic-write error as
// successful when the requested bytes are visible on disk after the error.
func WriteReconciled(homeDir string, s InstallState) error {
	return writeStateFileReconciled(Path(homeDir), s)
}

func writeStateFileReconciled(targetPath string, s InstallState) error {
	err := writeStateFile(targetPath, s)
	if err == nil {
		return nil
	}

	data, marshalErr := marshal(s)
	if marshalErr == nil {
		if visible, readErr := os.ReadFile(targetPath); readErr == nil && bytes.Equal(visible, data) {
			log.Printf("state: write returned %v but requested state is visible; treating persistence as successful", err)
			return nil
		}
	}
	return err
}

func marshal(s InstallState) ([]byte, error) {
	// Deliberately no write-side backfill (decision D-14 of INC-22): Write and
	// Read must stay a lossless round-trip, and the preservation contracts
	// (PreservesCompletePersistedState, OptionalAndLossless, …) require that a
	// write never invents a field the caller did not set. The initial value
	// comes from NewInstallState when the ecosystem state is established.
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// splitKnownComponents separa los componentes que Axiom admite de los retirados.
// Conserva el orden de los conocidos.
func splitKnownComponents(ids []model.ComponentID) (known, ignored []model.ComponentID) {
	if ids == nil {
		return nil, nil
	}
	known = make([]model.ComponentID, 0, len(ids))
	for _, id := range ids {
		if model.IsKnownComponentID(id) {
			known = append(known, id)
			continue
		}
		ignored = append(ignored, id)
	}
	return known, ignored
}

// splitKnownAgents separa los agentes que el catálogo conoce de los que no (por
// ejemplo, uno retirado de Axiom). Conserva el orden de los conocidos.
func splitKnownAgents(ids []string) (known, ignored []string) {
	if ids == nil {
		return nil, nil
	}
	known = make([]string, 0, len(ids))
	for _, id := range ids {
		if model.IsKnownAgentID(model.AgentID(id)) {
			known = append(known, id)
			continue
		}
		ignored = append(ignored, id)
	}
	return known, ignored
}
