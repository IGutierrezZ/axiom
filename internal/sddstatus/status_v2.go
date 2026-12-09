package sddstatus

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

const (
	StatusContractV2      = "axiom.sdd-status/v2"
	AxiomStatusContractV1 = "axiom.sdd-status/v1"
	AxiomStatusContractV2 = "axiom.sdd-status/v2"
)

// StatusV2Projection is the complete public SDD status document. It projects
// only SDD planning, task, verification, action, and relationship truth; native
// runtime bookkeeping remains internal to Resolve.
type StatusV2Projection struct {
	SchemaName    string                       `json:"schemaName"`
	SchemaVersion int                          `json:"schemaVersion"`
	ChangeName    *string                      `json:"changeName"`
	ArtifactStore ArtifactStore                `json:"artifactStore"`
	PlanningHome  planningHomeV2               `json:"planningHome"`
	ChangeRoot    *string                      `json:"changeRoot"`
	ArtifactPaths artifactPathsV2              `json:"artifactPaths"`
	ContextFiles  artifactPathsV2              `json:"contextFiles"`
	Artifacts     map[string]ArtifactState     `json:"artifacts"`
	TaskProgress  taskProgressV2               `json:"taskProgress"`
	Dependencies  dependenciesV2               `json:"dependencies"`
	ApplyState    ApplyState                   `json:"applyState"`
	ActionContext actionContextV2              `json:"actionContext"`
	Relationships relationshipsV2              `json:"relationships"`
	Consent       *SDDIntegrationConsentResult `json:"consent,omitempty"`
	Archived      *ArchivedProjection          `json:"archived,omitempty"`
	// Governance is INC-21's per-change block-review view, present exactly
	// when Status.Governance is (design.md S4.3, D-05): a sealed,
	// non-continuous kickoff. This is an additive v2 field; no existing
	// value or field changes (task 14.3).
	Governance *governanceV2 `json:"governance,omitempty"`
	// TechnicalContext projects Status.TechnicalContext unchanged (inc-24):
	// additive optional v2 field, present only with a valid declaration. Like
	// Consent, the wire type already matches the public contract 1:1.
	TechnicalContext *TechnicalContextProjection `json:"technicalContext,omitempty"`
	// Workflow projects Status.Workflow unchanged (RF-CLI-08): the wire type
	// already matches the public contract 1:1.
	Workflow *WorkflowProjection `json:"workflow,omitempty"`
	// ISO projects Status.ISO unchanged (RF-ISO-02): additive and omitted when
	// axiom.yaml has no `sdd:` block and the change is not ISO.
	ISO *ISOProjection `json:"iso,omitempty"`
	// Requirements projects Status.Requirements unchanged (RF-CLI-14): additive and
	// omitted without readable deltas, for an archived change, with a store that keeps
	// no files or with an inaccessible ID pattern.
	Requirements *RequirementsProjection `json:"requirements,omitempty"`
	// Explainer projects Status.Explainer unchanged (C-06-b): additive and omitted unless axiom.yaml
	// has an `sdd:` block or the selected change is sealed with explainer_html yes.
	Explainer *ExplainerProjection `json:"explainer,omitempty"`
	// AcceptanceTests projects Status.AcceptanceTests unchanged (C-06-c): additive and omitted unless axiom.yaml
	// declares acceptance_tests or the selected change has pruebas.md; omitted equals active: false.
	AcceptanceTests *AcceptanceTestsProjection `json:"acceptanceTests,omitempty"`
	// GateQuestion projects Status.GateQuestion unchanged: like Consent, the
	// wire type already matches the public contract 1:1, so no *V2
	// translation type is needed (design.md S5.5 defines the wire shape
	// directly).
	GateQuestion *SDDGovernanceGateResult `json:"gateQuestion,omitempty"`
	// Publication projects Status.Publication unchanged (RF-PUB-11): additive and omitted when
	// there is nothing to commit or push.
	Publication       *PublicationProjection `json:"publication,omitempty"`
	PhaseInstructions *phaseInstructionsV2   `json:"phaseInstructions,omitempty"`
	NextRecommended   string                 `json:"nextRecommended"`
	// CandidateChanges projects Status.CandidateChanges: additive, only with select-change (H-43, RF-CLI-15).
	CandidateChanges []string `json:"candidateChanges,omitempty"`
	BlockedReasons   []string `json:"blockedReasons"`
	Notes            []string `json:"notes"`
}

type planningHomeV2 struct {
	Mode ActionMode `json:"mode"`
	Path string     `json:"path"`
}

type artifactPathsV2 struct {
	Proposal      []string `json:"proposal"`
	Specs         []string `json:"specs"`
	Design        []string `json:"design"`
	Tasks         []string `json:"tasks"`
	ApplyProgress []string `json:"applyProgress"`
	VerifyReport  []string `json:"verifyReport"`
}

type taskProgressV2 struct {
	Total         int            `json:"total"`
	Completed     int            `json:"completed"`
	Pending       int            `json:"pending"`
	Deferred      int            `json:"deferred,omitempty"`
	AllComplete   bool           `json:"allComplete"`
	DeferredTasks []DeferredTask `json:"deferredTasks,omitempty"`
}

type dependenciesV2 struct {
	Proposal DependencyState `json:"proposal"`
	Specs    DependencyState `json:"specs"`
	Design   DependencyState `json:"design"`
	Tasks    DependencyState `json:"tasks"`
	Apply    DependencyState `json:"apply"`
	Verify   DependencyState `json:"verify"`
	Archive  DependencyState `json:"archive"`
}

type actionContextV2 struct {
	Mode             ActionMode `json:"mode"`
	WorkspaceRoot    string     `json:"workspaceRoot"`
	AllowedEditRoots []string   `json:"allowedEditRoots"`
}

type relationshipsV2 struct {
	DependsOn               []string `json:"dependsOn"`
	Supersedes              []string `json:"supersedes"`
	Amends                  []string `json:"amends"`
	ConflictsWith           []string `json:"conflictsWith"`
	SameDomainActiveChanges []string `json:"sameDomainActiveChanges"`
}

type phaseInstructionsV2 struct {
	Apply   []string `json:"apply"`
	Verify  []string `json:"verify"`
	Archive []string `json:"archive"`
}

// governanceV2 is INC-21's public shape for one change's sealed kickoff and
// block-review gate ledger (design.md S5.4). It intentionally does not
// reuse the internal kickoff.Kickoff/kickoff.GateState types directly: the
// wire contract stays independent of that domain package's own evolution,
// the same discipline every other *V2 type in this file already applies to
// its internal counterpart.
type governanceV2 struct {
	Kickoff kickoffV2 `json:"kickoff"`
	Gates   []gateV2  `json:"gates"`
	Roster  rosterV2  `json:"roster"`
}

type kickoffV2 struct {
	Schema         string `json:"schema"`
	FlowMode       string `json:"flowMode"`
	ExecutionStyle string `json:"executionStyle"`
	// HandoffPolicy is deprecated (RF-PRE-03): it is projected only when an older
	// kickoff.yaml carries it, and never influences any projection.
	HandoffPolicy string `json:"handoffPolicy,omitempty"`
	SealedAt      string `json:"sealedAt"`
	SealedBy      string `json:"sealedBy"`
	// DocsPublication es la autorizacion sellada de publicar los documentos sin preguntar (RF-KOF-10);
	// ausente cuando el kickoff no la lleva.
	DocsPublication string `json:"docsPublication,omitempty"`
	// ExplainerHTML es la decision sellada del HTML explicativo (yes o no); ausente cuando el kickoff
	// no la lleva, que equivale a no.
	ExplainerHTML string `json:"explainerHtml,omitempty"`
	// LegacyRef es el origen legado sellado de un cambio convertido (H-05, H-23); ausente si no lo lleva.
	LegacyRef string `json:"legacyRef,omitempty"`
}

type gateV2 struct {
	Key      string `json:"key"`
	Status   string `json:"status"`
	Blocks   string `json:"blocks"`
	Reason   string `json:"reason,omitempty"`
	Reopened bool   `json:"reopened,omitempty"`
	// HandedOff marks a gate approved with exit 2 of the stop (RF-GAT-13);
	// HandedOffTo names the phase it handed over. Both are omitted for exits 1
	// and 3, so a change that never used exit 2 projects what it always did.
	HandedOff   bool   `json:"handedOff,omitempty"`
	HandedOffTo string `json:"handedOffTo,omitempty"`
	// CommitReview is the effective per-commit review mode of the approved tasks gate (RF-GAT-22):
	// the recorded mode, or notify when the record has none. Absent on any other gate, on a
	// pending tasks gate and in continuous, where there are no gates. Informative: it never
	// changes nextRecommended or the dependencies.
	CommitReview string `json:"commitReview,omitempty"`
	// EvidenceKind is the evidence of the approved integration gate (pr_merged, deployment or
	// attestation). With deployment the deferred tasks of the plan are closed (H-42). Absent on any
	// other gate and while integration is not approved.
	EvidenceKind string `json:"evidenceKind,omitempty"`
}

// rosterV2 projects GovernanceRoster. Conflict stays nil (omitempty) in
// this slice: D-06's multirole.ResolveRoster stratification, the only
// producer of a genuine kickoff/design conflict, is Phase 16's job. The
// field exists now so Phase 16 only has to populate it, not add it.
type rosterV2 struct {
	Source   string   `json:"source"`
	Roles    []string `json:"roles"`
	Conflict *string  `json:"conflict,omitempty"`
}

// projectGovernanceV2 translates the internal Governance view into its
// public wire shape, or reports nil when governance is nil -- exactly the
// D-05 structural absence Status.Governance and StatusV2Projection.Governance
// both document.
func projectGovernanceV2(governance *Governance) *governanceV2 {
	if governance == nil {
		return nil
	}
	gates := make([]gateV2, 0, len(governance.Gates))
	for _, gate := range governance.Gates {
		projected := gateV2{
			Key: string(gate.Key), Status: gate.Status, Blocks: gate.Blocks,
			Reason: gate.Reason, Reopened: gate.Reopened,
			HandedOff: gate.HandedOff, HandedOffTo: governanceHandedOffTo(governance, gate),
		}
		if gate.Key == kickoff.GateIntegration && gate.Status == "approved" {
			projected.EvidenceKind = string(gate.EvidenceKind)
		}
		if gate.Key == kickoff.GateTasks && gate.Status == "approved" {
			projected.CommitReview = string(kickoff.EffectiveCommitReview(gate.CommitReview))
		}
		gates = append(gates, projected)
	}
	sealedAt := ""
	if !governance.Kickoff.SealedAt.IsZero() {
		sealedAt = governance.Kickoff.SealedAt.Format(time.RFC3339)
	}
	return &governanceV2{
		Kickoff: kickoffV2{
			Schema:          governance.Kickoff.Schema,
			FlowMode:        string(governance.Kickoff.Config.FlowMode),
			ExecutionStyle:  string(governance.Kickoff.Config.ExecutionStyle),
			HandoffPolicy:   string(governance.Kickoff.Config.HandoffPolicy),
			DocsPublication: string(governance.Kickoff.Config.DocsPublication),
			ExplainerHTML:   string(governance.Kickoff.Config.ExplainerHTML),
			LegacyRef:       governance.Kickoff.LegacyRef,
			SealedAt:        sealedAt,
			SealedBy:        governance.Kickoff.SealedBy,
		},
		Gates:  gates,
		Roster: rosterV2{Source: governance.Roster.Source, Roles: governance.Roster.Roles},
	}
}

// ProjectStatusV2 rejects unsupported internal values rather than exposing
// internal runtime state or silently broadening the public document.
func ProjectStatusV2(status Status) (StatusV2Projection, error) {
	if (status.SchemaName != SchemaName && status.SchemaName != AxiomSchemaName) || status.SchemaVersion != SchemaVersion {
		return StatusV2Projection{}, fmt.Errorf("unsupported SDD status identity %q@%d", status.SchemaName, status.SchemaVersion)
	}
	if !statusV2ArtifactStore(status.ArtifactStore) {
		return StatusV2Projection{}, fmt.Errorf("unsupported SDD v2 artifact store %q", status.ArtifactStore) // refusal:by-design operator-knowledge: ProjectStatusV2 receives an internal aggregate, so the producer must use a supported store.
	}
	if !statusV2ApplyState(status.ApplyState) {
		return StatusV2Projection{}, fmt.Errorf("unsupported SDD v2 apply state %q", status.ApplyState) // refusal:by-design operator-knowledge: ProjectStatusV2 receives an internal aggregate, so the producer must use a supported apply state.
	}
	if !statusV2NextRecommended(status.NextRecommended) {
		return StatusV2Projection{}, fmt.Errorf("unsupported SDD v2 next action %q", status.NextRecommended) // refusal:by-design operator-knowledge: ProjectStatusV2 receives an internal aggregate, so the producer must use a supported route token.
	}

	artifacts, err := projectArtifactsV2(status.ArtifactStore, status.Artifacts)
	if err != nil {
		return StatusV2Projection{}, err
	}

	projected := StatusV2Projection{
		SchemaName:       status.SchemaName,
		SchemaVersion:    status.SchemaVersion,
		ChangeName:       status.ChangeName,
		ArtifactStore:    status.ArtifactStore,
		PlanningHome:     projectPlanningHomeV2(status.PlanningHome),
		ChangeRoot:       status.ChangeRoot,
		ArtifactPaths:    projectArtifactPathsV2(status.ArtifactPaths),
		ContextFiles:     projectArtifactPathsV2(status.ContextFiles),
		Artifacts:        artifacts,
		TaskProgress:     projectTaskProgressV2(status.TaskProgress, status.DeferredTasks),
		Dependencies:     projectDependenciesV2(status.Dependencies),
		ApplyState:       status.ApplyState,
		ActionContext:    projectActionContextV2(status.ActionContext),
		Relationships:    projectRelationshipsV2(status.Relationships),
		Consent:          status.Consent,
		Archived:         status.Archived,
		Governance:       projectGovernanceV2(status.Governance),
		GateQuestion:     status.GateQuestion,
		Publication:      status.Publication,
		NextRecommended:  status.NextRecommended,
		CandidateChanges: status.CandidateChanges,
		BlockedReasons:   status.BlockedReasons,
		Notes:            status.Notes,
	}
	projected.TechnicalContext = status.TechnicalContext
	projected.Workflow = status.Workflow
	projected.ISO = status.ISO
	projected.Requirements = status.Requirements
	projected.Explainer = status.Explainer
	projected.AcceptanceTests = status.AcceptanceTests
	if status.PhaseInstructions != nil {
		projected.PhaseInstructions = &phaseInstructionsV2{
			Apply: status.PhaseInstructions.Apply, Verify: status.PhaseInstructions.Verify,
			Archive: status.PhaseInstructions.Archive,
		}
	}
	return projected, nil
}

func marshalStatusV2Indent(status Status) ([]byte, error) {
	projected, err := ProjectStatusV2(status)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(projected, "", "  ")
}

func projectArtifactsV2(store ArtifactStore, source map[string]ArtifactState) (map[string]ArtifactState, error) {
	keys := artifactStateKeys(store)
	projected := make(map[string]ArtifactState, len(keys))
	for _, key := range keys {
		state, ok := source[key]
		if !ok || !statusV2ArtifactState(state) {
			return nil, fmt.Errorf("unsupported SDD v2 artifact %q state %q", key, state) // refusal:by-design operator-knowledge: ProjectStatusV2 receives an internal aggregate, so the producer must use a supported artifact state.
		}
		projected[key] = state
	}
	return projected, nil
}

func projectPlanningHomeV2(value PlanningHome) planningHomeV2 {
	return planningHomeV2{Mode: value.Mode, Path: value.Path}
}

func projectArtifactPathsV2(value ArtifactPaths) artifactPathsV2 {
	return artifactPathsV2{
		Proposal: value.Proposal, Specs: value.Specs, Design: value.Design, Tasks: value.Tasks,
		ApplyProgress: value.ApplyProgress, VerifyReport: value.VerifyReport,
	}
}

func projectTaskProgressV2(value TaskProgress, deferred []DeferredTask) taskProgressV2 {
	return taskProgressV2{
		Total: value.Total, Completed: value.Completed, Pending: value.Pending, Deferred: value.Deferred,
		AllComplete: value.AllComplete, DeferredTasks: deferred,
	}
}

func projectDependenciesV2(value Dependencies) dependenciesV2 {
	return dependenciesV2{
		Proposal: value.Proposal, Specs: value.Specs, Design: value.Design, Tasks: value.Tasks,
		Apply: value.Apply, Verify: value.Verify, Archive: value.Archive,
	}
}

func projectActionContextV2(value ActionContext) actionContextV2 {
	return actionContextV2{Mode: value.Mode, WorkspaceRoot: value.WorkspaceRoot, AllowedEditRoots: value.AllowedEditRoots}
}

func projectRelationshipsV2(value Relationships) relationshipsV2 {
	return relationshipsV2{
		DependsOn: value.DependsOn, Supersedes: value.Supersedes, Amends: value.Amends,
		ConflictsWith: value.ConflictsWith, SameDomainActiveChanges: value.SameDomainActiveChanges,
	}
}

func statusV2ArtifactStore(value ArtifactStore) bool {
	// #3636 asked for hybrid to reach the public document: a workspace that
	// declares it was reported as openspec, so its file writes were invisible
	// to a consumer that read the status as pure Engram. This is an additive
	// v2 enum value; no existing value or field changes.
	return value == ArtifactStoreOpenSpec || value == ArtifactStoreEngram ||
		value == ArtifactStoreHybrid || value == ArtifactStoreNone
}

func statusV2ArtifactState(value ArtifactState) bool {
	return value == ArtifactMissing || value == ArtifactPartial || value == ArtifactDone
}

func statusV2ApplyState(value ApplyState) bool {
	return value == ApplyBlocked || value == ApplyReady || value == ApplyAllDone
}

func statusV2NextRecommended(value string) bool {
	// "archived" is #4002's positive terminal route: the change is closed, no
	// phase remains, and the archived block carries the location fact. This is
	// an additive v2 enum value; no existing value or field changes.
	// "await-gate" is INC-21's own additive v2 enum value (D-09): a block
	// review gate is pending a decision. Same discipline: no existing value
	// or field changes (task 14.3).
	switch value {
	case "apply", "verify", "archive", "archived", "resolve-blockers", "sdd-new", "select-change", "propose", "spec", "design", "tasks", "await-gate":
		return true
	default:
		return false
	}
}
