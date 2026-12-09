package sddstatus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// EnvSDDStatusEngramAxiom opts a workspace into the Engram artifact store.
const EnvSDDStatusEngramAxiom = "AXIOM_SDD_STATUS_ENGRAM"

const (
	SchemaName      = "axiom.sdd-status"
	AxiomSchemaName = "axiom.sdd-status"
	SchemaVersion   = 2
)

type ArtifactStore string

const (
	ArtifactStoreOpenSpec ArtifactStore = "openspec"
	ArtifactStoreEngram   ArtifactStore = "engram"
	// ArtifactStoreHybrid used to exist only in prompt prose. #3636 reported
	// the consequence: a workspace declaring it was reported as openspec, and
	// its file writes were invisible to a status that read it as pure Engram.
	ArtifactStoreHybrid ArtifactStore = "hybrid"
	ArtifactStoreNone   ArtifactStore = "none"
)

type ArtifactState string

const (
	ArtifactMissing ArtifactState = "missing"
	ArtifactPartial ArtifactState = "partial"
	ArtifactDone    ArtifactState = "done"
)

type DependencyState string

const (
	DependencyBlocked DependencyState = "blocked"
	DependencyReady   DependencyState = "ready"
	DependencyAllDone DependencyState = "all_done"
)

type ApplyState string

const (
	ApplyBlocked ApplyState = "blocked"
	ApplyReady   ApplyState = "ready"
	ApplyAllDone ApplyState = "all_done"
)

type ActionMode string

const (
	ActionModeRepoLocal ActionMode = "repo-local"
)

type Phase string

const (
	PhasePropose Phase = "propose"
	PhaseSpec    Phase = "spec"
	PhaseDesign  Phase = "design"
	PhaseTasks   Phase = "tasks"
	PhaseApply   Phase = "apply"
	PhaseVerify  Phase = "verify"
	PhaseArchive Phase = "archive"
)

type ArtifactPaths struct {
	Proposal      []string `json:"proposal"`
	Specs         []string `json:"specs"`
	Design        []string `json:"design"`
	Tasks         []string `json:"tasks"`
	ApplyProgress []string `json:"applyProgress"`
	VerifyReport  []string `json:"verifyReport"`
}

type PlanningHome struct {
	Mode ActionMode `json:"mode"`
	Path string     `json:"path"`
}

// TaskProgress counts the task checkboxes of the plan. A deferred task (H-42/H-45,
// multirole.DeferredReason) stays in Total, never in Pending, and Status.DeferredTasks lists it: it
// waits for a deployed environment, so it neither keeps role-apply closed nor blocks verify and
// archive, and it is never confused with loose text.
type TaskProgress struct {
	Total       int  `json:"total"`
	Completed   int  `json:"completed"`
	Pending     int  `json:"pending"`
	Deferred    int  `json:"deferred,omitempty"`
	AllComplete bool `json:"allComplete"`
}

// DeferredState is the state of a deferred task: pending until the integration gate is approved
// with deployment evidence, closed afterwards.
type DeferredState string

const (
	DeferredPending DeferredState = "pending"
	DeferredClosed  DeferredState = "closed"
)

// DeferredTask is one deferred task of the plan: its tasks file, its 1-based line, the text after
// the checkbox, the reason of its marker and its state.
type DeferredTask struct {
	File   string        `json:"file"`
	Line   int           `json:"line"`
	Text   string        `json:"text"`
	Reason string        `json:"reason"`
	State  DeferredState `json:"state"`
}

type blockerReasons struct {
	expectedPlanning []string
	genuine          []string
	// notes carries informational diagnostics that must never gate a phase. It
	// is deliberately a separate channel: the public `blockedReasons` is a gate
	// (every consumer contract forbids apply, archive, and terminal work on a
	// non-empty value), so routing a note that says "this does not block the
	// current work unit" through it made the producer contradict itself
	// (#4372). Notes are route-independent and never pass through finalize.
	notes []string
}

func (reasons blockerReasons) forRoute(nextRecommended string) []string {
	return reasons.finalize(nextRecommended, reasons.genuine)
}

func (reasons blockerReasons) finalize(nextRecommended string, accumulated []string) []string {
	switch Phase(nextRecommended) {
	case PhasePropose, PhaseSpec, PhaseDesign, PhaseTasks:
		return append([]string{}, accumulated...)
	default:
		return append(append([]string{}, reasons.expectedPlanning...), accumulated...)
	}
}

type Dependencies struct {
	Proposal DependencyState `json:"proposal"`
	Specs    DependencyState `json:"specs"`
	Design   DependencyState `json:"design"`
	Tasks    DependencyState `json:"tasks"`
	Apply    DependencyState `json:"apply"`
	Verify   DependencyState `json:"verify"`
	Archive  DependencyState `json:"archive"`
}

type ActionContext struct {
	Mode             ActionMode `json:"mode"`
	WorkspaceRoot    string     `json:"workspaceRoot"`
	AllowedEditRoots []string   `json:"allowedEditRoots"`
}

type Relationships struct {
	DependsOn               []string `json:"dependsOn"`
	Supersedes              []string `json:"supersedes"`
	Amends                  []string `json:"amends"`
	ConflictsWith           []string `json:"conflictsWith"`
	SameDomainActiveChanges []string `json:"sameDomainActiveChanges"`
}

type PhaseInstructions struct {
	Apply   []string `json:"apply"`
	Verify  []string `json:"verify"`
	Archive []string `json:"archive"`
}

type Status struct {
	SchemaName    string                   `json:"schemaName"`
	SchemaVersion int                      `json:"schemaVersion"`
	ChangeName    *string                  `json:"changeName"`
	ArtifactStore ArtifactStore            `json:"artifactStore"`
	PlanningHome  PlanningHome             `json:"planningHome"`
	ChangeRoot    *string                  `json:"changeRoot"`
	ArtifactPaths ArtifactPaths            `json:"artifactPaths"`
	ContextFiles  ArtifactPaths            `json:"contextFiles"`
	Artifacts     map[string]ArtifactState `json:"artifacts"`
	TaskProgress  TaskProgress             `json:"taskProgress"`
	Dependencies  Dependencies             `json:"dependencies"`
	ApplyState    ApplyState               `json:"applyState"`
	ActionContext ActionContext            `json:"actionContext"`
	Relationships Relationships            `json:"relationships"`
	// Consent is #2563's (S4b of #2540) edit-authority consent question:
	// present exactly when the status reports blocked(edit_authority_missing),
	// carrying the typed axiom.sdd-integration.consent/v1 envelope whose
	// granted choice names the exact runnable grant invocation. Structural
	// absence (nil, omitempty) everywhere else.
	Consent *SDDIntegrationConsentResult `json:"consent,omitempty"`
	// Archived is #4002's positive terminal projection: present exactly when
	// the named change is already archived, so closure stops answering through
	// the blocked channel. Structural absence (nil, omitempty) everywhere else.
	Archived *ArchivedProjection `json:"archived,omitempty"`
	// Governance is INC-21's per-change block-review view: present exactly
	// when the change has a sealed kickoff.yaml AND its execution style is
	// not continuous (D-05). Structural absence (nil, omitempty) everywhere
	// else, including every change that was already active before this
	// increment shipped -- the byte-for-byte regression this increment's own
	// control gate guards (kickoff_absence_regression_test.go).
	Governance *Governance `json:"governance,omitempty"`
	// TechnicalContext is inc-24's additive projection of the valid
	// `technical_context:` declaration of axiom.yaml. Structural absence (nil,
	// omitempty) when the declaration is absent or invalid: an invalid block is
	// never projected, not even partially. The retired `baseline:` block is never
	// projected (RF-TOP-12): it blocks archiving through a typed cause instead.
	TechnicalContext *TechnicalContextProjection `json:"technicalContext,omitempty"`
	// Workflow is the project lane declared in the `workflow:` block of axiom.yaml
	// (RF-CLI-08): always filled by decorateWorkspaceDeclarations, with or without a
	// selected change. `omitempty` only protects hand-built statuses in tests.
	Workflow *WorkflowProjection `json:"workflow,omitempty"`
	// ISO is the additive projection of RF-ISO-02: the project's `sdd:` declaration
	// and the selected change's ISO snapshot. Structural absence (nil, omitempty)
	// when axiom.yaml has no `sdd:` block and the change is not ISO, so a consumer
	// that predates it sees no difference (decorateISO).
	ISO *ISOProjection `json:"iso,omitempty"`
	// Requirements is C-03-b's additive projection of what the change's deltas
	// create and modify (RF-CLI-14). Structural absence (nil, omitempty) when there
	// are no readable deltas, the change is archived, the store keeps no files or
	// the ID pattern is inaccessible (decorateRequirements).
	Requirements *RequirementsProjection `json:"requirements,omitempty"`
	// GateQuestion is the typed blocking question for the one gate
	// firstOpenGate names when NextRecommended is "await-gate" (design.md
	// S5.5): the same Lossless Blocking Prompt shape as Consent, scoped to
	// a block-review decision instead of edit-authority escalation.
	// Structural absence (nil, omitempty) everywhere else, including every
	// change this increment leaves unsealed -- the same D-05 identity
	// kickoff_absence_regression_test.go already guards for Governance.
	GateQuestion *SDDGovernanceGateResult `json:"gateQuestion,omitempty"`
	// Publication is C-05-c's additive projection of the publication pending for the selected
	// change (RF-PUB-11): structural absence (nil, omitempty) when there is nothing to commit or
	// push, so a status without it is byte-identical to the one that predates it
	// (decoratePublication).
	Publication *PublicationProjection `json:"publication,omitempty"`
	// Explainer es C-06-b's additive projection of sdd.explainer_html and the freshness of the
	// explanatory HTML (decorateExplainer). Informational only: it never changes NextRecommended,
	// Dependencies, BlockedReasons, ISO or a gate. Structural absence (nil, omitempty) unless axiom.yaml
	// has an `sdd:` block or the selected change is sealed with explainer_html yes.
	Explainer *ExplainerProjection `json:"explainer,omitempty"`
	// DeferredTasks lists the deferred tasks of the plan with their state (H-42/H-45): pending
	// until `integration` is approved with deployment evidence (decorateDeferredTasks). The v2
	// projection carries it inside taskProgress; omitempty keeps a plan without them unchanged.
	DeferredTasks []DeferredTask `json:"deferredTasks,omitempty"`
	// AcceptanceTests es la proyección aditiva de acceptance_tests y de pruebas.md (decorateAcceptanceTests,
	// RF-KOF-22). Informativa: nunca cambia NextRecommended, Dependencies, BlockedReasons, las puertas ni sus
	// digests. Se omite salvo que axiom.yaml declare el bloque o el cambio seleccionado, no archivado, tenga pruebas.md.
	AcceptanceTests   *AcceptanceTestsProjection `json:"acceptanceTests,omitempty"`
	PhaseInstructions *PhaseInstructions         `json:"phaseInstructions,omitempty"`
	NextRecommended   string                     `json:"nextRecommended"`
	// CandidateChanges lista los cambios entre los que elegir cuando NextRecommended es select-change (H-43, RF-CLI-15).
	CandidateChanges []string `json:"candidateChanges,omitempty"`
	BlockedReasons   []string `json:"blockedReasons"`
	// Notes carries non-blocking diagnostics for a consumer to report, never to
	// gate on: a non-empty Notes never withholds apply, sync, archive, or a
	// terminal route. Always serialized as an array — `[]` when there is nothing
	// to report — so a consumer never special-cases a missing or null field.
	Notes []string `json:"notes"`
	// consentPreparationRoots carries resolver facts for the existing explicit
	// continuation command. It is deliberately internal: status reports why
	// preparation is needed but never gains authority to perform it.
	consentPreparationRoots []string
	// isoMatrix is the verification-matrix result the OpenSpec resolver computed
	// for an ISO change with apply finished; decorateISO copies it into ISO.Matrix.
	// It is internal: it never reaches the wire on its own.
	isoMatrix *ISOMatrixProjection
}

// WorkflowProjection is the effective project lane (RF-CLI-08). Lane is odd, sdd
// or ask; Source says where it comes from: declared (the block sets `lane`),
// default (a valid axiom.yaml without `workflow.lane`), no_workspace (there is
// no axiom.yaml) or invalid (axiom.yaml or its `workflow:` block cannot be
// read). no_workspace and invalid always project ask: the rule fails closed
// toward asking.
type WorkflowProjection struct {
	Lane   string `json:"lane"`
	Source string `json:"source"`
}

// TechnicalContextProjection carries, per declared mode, the absolute paths
// and, when declared, the absolute entry file. An undeclared mode is absent.
type TechnicalContextProjection struct {
	Maintained *ContextModeProjection `json:"maintained,omitempty"`
	Reference  *ContextModeProjection `json:"reference,omitempty"`
}

type ContextModeProjection struct {
	Paths []string `json:"paths"`
	Entry string   `json:"entry,omitempty"`
}

// ArchivedProjection is the positive terminal projection for a change that is
// already archived. Path names the location fact the resolving store can
// expose: the repo-relative archive folder for OpenSpec
// (openspec/changes/archive/YYYY-MM-DD-<change>), the archive report topic key
// for Engram (sdd/<change>/archive-report). When present, NextRecommended is
// "archived", no phase remains, and nothing is blocked (#4002; gentle-pi#538
// ships the same contract).
type ArchivedProjection struct {
	Path string `json:"path"`
}

type ResolveOptions struct {
	CWD                 string
	WorkspaceRoot       string
	ChangeName          string
	IncludeInstructions bool

	// worktreeCandidates son los cambios activos de los worktrees registrados (RF-CLI-07): sin nombre,
	// se unen a los del checkout actual para el `select-change`. Solo los rellena Resolve.
	worktreeCandidates []string

	// master es la carpeta maestra de la ubicación resuelta: la raíz del árbol contra
	// la que resuelven las referencias de prueba de la matriz ISO (design D11). Solo la
	// rellena Resolve; vacía, se usa la raíz del workspace.
	master string

	// declarations son las declaraciones de axiom.yaml de la ubicación resuelta: de ellas sale
	// el patrón de identificadores de requisito, que las reglas ISO leen en vivo (RF-RID-01).
	// Solo las rellena Resolve; vacías equivalen a «sin declaraciones» (patrón por defecto).
	declarations workspace.Declarations
}

// resolvedMaster es la carpeta maestra de las opciones, o la raíz del workspace si no hay.
func resolvedMaster(options ResolveOptions, workspaceRoot string) string {
	if options.master != "" {
		return options.master
	}
	return workspaceRoot
}

type engramObservation struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Project string `json:"project"`
	Scope   string `json:"scope"`
}

var engramExport = exportEngramObservations

func listActiveOpenSpecChanges(workspaceRoot string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(workspaceRoot, "openspec", "changes"))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	changes := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() && entry.Name() != "archive" && entry.Name() != "active" &&
			!openSpecChangeContainer(filepath.Join(workspaceRoot, "openspec", "changes", entry.Name())) {
			changes = append(changes, entry.Name())
		}
	}
	sort.Strings(changes)
	return changes, nil
}

// archiveDatePrefixPattern matches the 11-character YYYY-MM-DD- prefix the
// archive phase stamps on every openspec/changes/archive/ entry.
var archiveDatePrefixPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-$`)

// newestArchivedOpenSpecEntry returns the newest archive entry for a change.
// Archive folders are named YYYY-MM-DD-<change>; only an exact <change> suffix
// after a full date prefix matches (change "foo-bar" never matches
// "2026-01-01-foo-bar-baz"). Date prefixes sort lexicographically, so the
// greatest match is the newest one.
func newestArchivedOpenSpecEntry(workspaceRoot, changeName string) (string, bool) {
	entries, err := os.ReadDir(filepath.Join(workspaceRoot, "openspec", "changes", "archive"))
	if err != nil {
		return "", false
	}
	newest := ""
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || len(name) != 11+len(changeName) ||
			!archiveDatePrefixPattern.MatchString(name[:11]) || name[11:] != changeName {
			continue
		}
		if name > newest {
			newest = name
		}
	}
	return newest, newest != ""
}

// archivedOpenSpecStatus is the positive terminal projection for a change
// whose folder moved into openspec/changes/archive/ (#4002): every phase is
// all_done, nothing is blocked, and the repo-relative archive folder is the
// location fact on the wire.
func archivedOpenSpecStatus(workspaceRoot, changeName, archiveEntry string, includeInstructions bool) Status {
	status := baseStatus(ArtifactStoreOpenSpec, workspaceRoot, nil, &changeName, nil, "archived", nil)
	status.Dependencies = allDoneDependencies()
	status.ApplyState = ApplyAllDone
	status.Archived = &ArchivedProjection{Path: filepath.Join("openspec", "changes", "archive", archiveEntry)}
	if includeInstructions {
		instructions := renderPhaseInstructions(status)
		status.PhaseInstructions = &instructions
	}
	return status
}

// allDoneDependencies is the terminal dependency vector an archived change
// reports: no phase remains, so every phase answers all_done. This records
// lifecycle closure, not passing verification or completed implementation.
func allDoneDependencies() Dependencies {
	return Dependencies{
		Proposal: DependencyAllDone,
		Specs:    DependencyAllDone,
		Design:   DependencyAllDone,
		Tasks:    DependencyAllDone,
		Apply:    DependencyAllDone,
		Verify:   DependencyAllDone,
		Archive:  DependencyAllDone,
	}
}

// openSpecChangeContainer reports whether a directory under openspec/changes
// is a container of changes rather than a change (#2317): it holds no SDD
// artifact itself while a subdirectory does, the legacy `active/` layout. An
// empty scaffold keeps its historical standing as a candidate, and a marker
// that fails to stat for any reason other than not existing counts as present.
func openSpecChangeContainer(changeRoot string) bool {
	holdsArtifact := func(dir string) bool {
		for _, marker := range []string{"proposal.md", "design.md", "tasks.md", "specs", "spec.md", "verify-report.md", "state.yaml", "exploration.md"} {
			if _, err := os.Stat(filepath.Join(dir, marker)); !errors.Is(err, os.ErrNotExist) {
				return true
			}
		}
		return false
	}
	entries, err := os.ReadDir(changeRoot)
	if err != nil || holdsArtifact(changeRoot) {
		return false
	}
	for _, entry := range entries {
		if entry.IsDir() && holdsArtifact(filepath.Join(changeRoot, entry.Name())) {
			return true
		}
	}
	return false
}

// selectableOpenSpecChanges filters exploration-only directories out of the
// auto-selection candidates (#3278 claim C). A stale sdd-explore directory
// holding only exploration.md is not an active change: counting it made
// selection ambiguous beside the one genuinely active change, and the SDD
// task-failure continuation (which carries no selector) could never resolve
// that ambiguity. Exploration-only directories stay addressable when
// explicitly named — listActiveOpenSpecChanges still returns them — and
// directories with no SDD artifacts at all keep their historical behavior as
// candidates.
func selectableOpenSpecChanges(changesDir string, changes []string) []string {
	selectable := make([]string, 0, len(changes))
	for _, change := range changes {
		if explorationOnlyChangeDir(filepath.Join(changesDir, change)) {
			continue
		}
		selectable = append(selectable, change)
	}
	return selectable
}

// explorationOnlyChangeDir reports whether the change directory's only SDD
// artifact is an exploration artifact: exploration.md is present and none of
// proposal.md, design.md, tasks.md, or specs/ exist. Only os.ErrNotExist
// proves a marker absent; any other stat error makes the classification
// unprovable, so the directory stays an active-change candidate (failing
// toward visibility, never toward silent exclusion from selection).
func explorationOnlyChangeDir(changeRoot string) bool {
	if _, err := os.Stat(filepath.Join(changeRoot, "exploration.md")); err != nil {
		return false
	}
	for _, marker := range []string{"proposal.md", "design.md", "tasks.md", "specs"} {
		if _, err := os.Stat(filepath.Join(changeRoot, marker)); !errors.Is(err, os.ErrNotExist) {
			return false
		}
	}
	return true
}

// Resolve reports SDD status for a workspace. A workspace that DECLARES an
// artifact store gets that store: the declaration selects the resolver instead
// of decorating whatever the OpenSpec-first preference order happened to find.
//
// #3636 / #3814: before this, Engram was consulted only as a fallback when
// OpenSpec held nothing, so `sdd.artifact_store` could not change the outcome
// whenever OpenSpec data existed. The enum, the config key, and the documented
// "choose your store" vocabulary were decoration over a hardcoded order.
//
// The workspace is resolved once, here, with workspace.Locate (inc-24, D-01):
// the resolved root is then handed down as an explicit WorkspaceRoot so no
// later step resolves it a second time, and the location's non-blocking notes
// are projected onto the status afterwards.
func Resolve(options ResolveOptions) (Status, error) {
	explicitRoot := strings.TrimSpace(options.WorkspaceRoot) != ""
	workspaceRoot, location, err := resolveWorkspaceLocation(options)
	if err != nil {
		return Status{}, err
	}
	options.WorkspaceRoot = workspaceRoot
	if !explicitRoot {
		// RF-CLI-07 (design D-16): los cambios que viven en worktrees registrados se resuelven en ellos.
		// Una raíz explícita es la de una llamada interna que ya sabe dónde está su cambio y no se mueve.
		options, location = rerootOnRegisteredWorktrees(options, location)
		workspaceRoot = options.WorkspaceRoot
	}
	options.master = location.Master
	options.declarations = location.Declarations
	status, err := resolveStatus(options, workspaceRoot)
	if err != nil {
		return status, err
	}
	decorateWorkspaceDeclarations(&status, location)
	decorateISO(&status, location)
	decorateRequirements(&status, location)
	decoratePublication(&status, location)
	decorateExplainer(&status, location)
	decorateAcceptanceTests(&status, location)
	return status, nil
}

func resolveStatus(options ResolveOptions, workspaceRoot string) (Status, error) {
	declared, declaredOK := declaredArtifactStore(workspaceRoot)

	if declaredOK && declared == ArtifactStoreEngram {
		status, resolved, err := resolveEngramStatus(workspaceRoot, strings.TrimSpace(options.ChangeName), options.IncludeInstructions)
		if err != nil {
			return Status{}, err
		}
		if resolved {
			return status, nil
		}
		// An empty declared store is an empty declared store. Serving the
		// OpenSpec artifacts that happen to sit on disk would report a store
		// the workspace did not declare.
		//
		// But an empty Engram resolution is not only the genuinely-empty case:
		// inferEngramProject falls back to the directory name, so a project
		// mismatch or an unpopulated store also returns zero changes. Saying
		// "start a new change" then, while OpenSpec work sits on disk, invites
		// an orchestrator that routes on nextRecommended to open a duplicate on
		// top of live work. That disagreement is a human decision.
		active, activeErr := listActiveOpenSpecChanges(workspaceRoot)
		if activeErr != nil {
			return Status{}, activeErr
		}
		if len(active) > 0 {
			return blockedStatus(ArtifactStoreEngram, workspaceRoot, nil, nil, "resolve-blockers", []string{
				"The workspace declares the engram artifact store, but it resolved no changes for the inferred project.",
				fmt.Sprintf("These openspec changes are on disk and were not served because they are not the declared store: %s.", strings.Join(active, ", ")),
				"Populate the declared store, correct the inferred project, or change sdd.artifact_store to match where the work lives.",
			}, options.IncludeInstructions), nil
		}
		return blockedEngramStatus(workspaceRoot, nil, "sdd-new", []string{
			"No SDD changes found in the declared Engram artifact store.",
		}, options.IncludeInstructions), nil
	}

	status, err := resolveByPreferenceOrder(options)
	if err != nil {
		return status, err
	}
	// A hybrid workspace is ONE declared store. Reporting engram for the change
	// that happened to resolve from the Engram half, and openspec for the one
	// that resolved from disk, is the same inference-over-declaration defect in
	// a different direction.
	if declaredOK && declared == ArtifactStoreHybrid && status.ArtifactStore != ArtifactStoreNone {
		status.ArtifactStore = ArtifactStoreHybrid
	}
	return status, nil
}

func resolveByPreferenceOrder(options ResolveOptions) (Status, error) {
	workspaceRoot, err := resolveWorkspaceRoot(options)
	if err != nil {
		return Status{}, err
	}
	planningHome := filepath.Join(workspaceRoot, "openspec")
	changesDir := filepath.Join(planningHome, "changes")
	activeChanges, err := listActiveOpenSpecChanges(workspaceRoot)
	if err != nil {
		return Status{}, err
	}

	changeName := strings.TrimSpace(options.ChangeName)
	if changeName == "" {
		candidates := unionNames(selectableOpenSpecChanges(changesDir, activeChanges), options.worktreeCandidates)
		switch len(candidates) {
		case 0:
			if len(activeChanges) > 0 {
				// Every directory is exploration-only. This is an OpenSpec
				// workspace mid-exploration, not an empty one, so do not fall
				// through to Engram: report it honestly and keep the
				// directories addressable by explicit name.
				return blockedStatus(ArtifactStoreOpenSpec, workspaceRoot, nil, nil, "sdd-new", []string{
					"No active OpenSpec changes found under openspec/changes.",
					fmt.Sprintf(
						"Exploration-only directories are not active changes: %s. Run `axiom sdd status <change-name> --cwd %s` to inspect one explicitly.",
						strings.Join(activeChanges, ", "), pathquote.Quote(workspaceRoot),
					),
				}, options.IncludeInstructions), nil
			}
			if status, ok, err := resolveEngramStatus(workspaceRoot, changeName, options.IncludeInstructions); ok || err != nil {
				return status, err
			}
			return blockedStatus(ArtifactStoreOpenSpec, workspaceRoot, nil, nil, "sdd-new", []string{"No active OpenSpec changes found under openspec/changes."}, options.IncludeInstructions), nil
		case 1:
			changeName = candidates[0]
		default:
			return withCandidateChanges(blockedStatus(ArtifactStoreOpenSpec, workspaceRoot, nil, nil, "select-change", ambiguousChangeSelectionReasons("Change", workspaceRoot, candidates), options.IncludeInstructions), candidates), nil
		}
	}

	if !contains(activeChanges, changeName) {
		if status, ok, err := resolveEngramStatus(workspaceRoot, changeName, options.IncludeInstructions); ok || err != nil {
			return status, err
		}
		// #4002: an absent active folder may mean the change was archived, and
		// closure is a positive terminal fact, not a not-found block.
		if archiveEntry, ok := newestArchivedOpenSpecEntry(workspaceRoot, changeName); ok {
			return archivedOpenSpecStatus(workspaceRoot, changeName, archiveEntry, options.IncludeInstructions), nil
		}
		return blockedStatus(ArtifactStoreOpenSpec, workspaceRoot, &changeName, nil, "sdd-new", []string{fmt.Sprintf("Active OpenSpec change not found: %s.", changeName)}, options.IncludeInstructions), nil
	}

	changeRoot := filepath.Join(changesDir, changeName)
	artifactPaths, err := resolveArtifactPaths(changeRoot)
	if err != nil {
		return Status{}, err
	}
	roleTaskFiles, err := resolveRoleTaskFiles(changeRoot)
	if err != nil {
		return Status{}, err
	}
	tasksState := singleArtifactState(artifactPaths.Tasks)
	var perRoleTasks *roleTasks
	if roleTaskFiles != nil {
		resolved, err := resolveRoleTasks(roleTaskFiles)
		if err != nil {
			return Status{}, err
		}
		perRoleTasks = &resolved
		tasksState = resolved.state
	}
	artifacts := artifactStates{
		Proposal:      singleArtifactState(artifactPaths.Proposal),
		Specs:         multiArtifactState(artifactPaths.Specs, filepath.Join(changeRoot, "specs")),
		Design:        singleArtifactState(artifactPaths.Design),
		Tasks:         tasksState,
		ApplyProgress: singleArtifactState(artifactPaths.ApplyProgress),
		VerifyReport:  singleArtifactState(artifactPaths.VerifyReport),
	}.statesFor(ArtifactStoreOpenSpec)
	// RF-CLI-10 (design D9): sin delta, un bug declarado en proposal.md cumple el
	// artefacto de specs; una declaración incompleta lo deja `missing` con un
	// motivo por cada falta. Vale en todo proyecto, sea o no ISO.
	bug := evaluateBugProfile(artifacts["specs"], artifactPaths.Proposal)
	if bug.satisfiesSpecs() {
		artifacts["specs"] = ArtifactDone
	}
	var taskProgress TaskProgress
	editPlans := []planText{{name: "tasks.md", text: readText(firstPath(artifactPaths.Tasks))}}
	if perRoleTasks != nil {
		taskProgress = perRoleTasks.progress
		editPlans = roleTaskPlans(roleTaskFiles)
	} else {
		taskProgress, err = countTaskProgress(firstPath(artifactPaths.Tasks))
		if err != nil {
			return Status{}, err
		}
	}

	// INC-21 (D-05, narrowed): loadGovernance reports structural absence (nil,
	// nil) only for a change with no sealed kickoff.yaml. A continuous seal
	// projects its roster with no gates, and every gate consumer below is
	// guarded by governanceGated. A corrupt kickoff.yaml or gates.yaml is a named error here,
	// exactly like every other resolver read in this function: it is never
	// swallowed into "no governance" (T-10).
	governance, err := loadGovernance(changeRoot)
	if err != nil {
		return Status{}, err
	}

	// RF-ISO-03 a RF-ISO-05 y RF-ISO-10 (design D6): las reglas de un cambio ISO se
	// leen de su instantánea de kickoff.yaml, nunca de axiom.yaml en vivo. Un
	// cambio sin instantánea, o con iso falso, no evalúa nada.
	var iso *isoEvaluation
	if governance != nil && governance.Kickoff.IsISO() {
		iso = evaluateISOChange(planningHome, changeRoot, artifactPaths, artifacts, options.declarations, resolvedMaster(options, workspaceRoot))
	}

	// The change-instance identity (#2563, S4b of #2540) binds the runtime
	// read so persisted grants project only for THIS instance of the change
	// name; without a marker the replay conservatively projects no granted
	// roots at all (#2557's containment).
	instance, err := readChangeInstanceMarker(changeRoot)
	if err != nil {
		return Status{}, err
	}
	runtimeStatus, err := loadNativeEditGrants(context.Background(), workspaceRoot, changeName, instance)
	if err != nil {
		return Status{}, err
	}
	var grantedRoots []string
	if runtimeStatus != nil {
		grantedRoots = runtimeStatus.GrantedRoots
	}
	coreReady := artifacts["proposal"] == ArtifactDone && artifacts["specs"] == ArtifactDone && artifacts["design"] == ArtifactDone && artifacts["tasks"] == ArtifactDone && taskProgress.Total > 0 && (perRoleTasks == nil || len(perRoleTasks.noCheckboxes) == 0) && !iso.blocksCore()
	applyState := resolveApplyState(coreReady, taskProgress)
	blockedReasons := artifactBlockedReasonsForRoleTasks(artifacts, taskProgress, changeName, governance, perRoleTasks)
	if artifacts["specs"] == ArtifactPartial {
		blockedReasons.genuine = append(blockedReasons.genuine, openSpecSpecsLayoutReason(changeName))
	}
	blockedReasons.genuine = append(blockedReasons.genuine, findingReasons(bug.findings)...)
	// Guarda B (RF-CLI-05, design D-13): un único punto, después de resolveApplyState y loadGovernance
	// y antes de la autoridad de edición. Con la rama equivocada esta no se evalúa (S-9): sin sobre de
	// consentimiento ni marcador pendiente; tras corregir la rama aparece edit_authority_missing.
	bctx := resolveBranchContext(branchQuery{
		workspaceRoot: workspaceRoot,
		changeRoot:    changeRoot,
		change:        changeName,
		archivePhase:  applyState == ApplyAllDone && artifacts["verifyReport"] == ArtifactDone,
		apply:         applyState == ApplyReady,
		plans:         editPlans,
	})
	var unauthorizedRoots []string
	if bctx.wrongBranch != nil {
		applyState = ApplyBlocked
	} else {
		allowed := append(append([]string{workspaceRoot}, grantedRoots...), bctx.registeredRoots...)
		applyState, unauthorizedRoots = applyEditAuthorityBlock(applyState, &blockedReasons, bctx.plans, workspaceRoot, allowed, bctx.rebase)
	}
	blockedReasons.notes = append(blockedReasons.notes, bctx.notes...)
	var consent *SDDIntegrationConsentResult
	if len(unauthorizedRoots) != 0 {
		if instance == "" {
			blockedReasons.genuine = append(blockedReasons.genuine, fmt.Sprintf(
				"Run `axiom sdd continue %s --cwd %s` with authorized change-directory writes to prepare the required marker; this grants no edit roots.",
				pathquote.Quote(changeName), pathquote.Quote(workspaceRoot),
			))
		} else {
			expectedRevision := ""
			if runtimeStatus != nil {
				expectedRevision = runtimeStatus.Revision
			}
			envelope := newEditAuthorityConsent(changeName, workspaceRoot, unauthorizedRoots, instance, expectedRevision)
			consent = &envelope
		}
	}
	dependencies := resolveDependencies(artifacts, applyState, coreReady)
	iso.narrow(&dependencies)
	// D12: la etapa archive se evalúa siempre que resolveDependencies dejaría el
	// archivado disponible, antes de que lo estreche la compuerta `integration`,
	// y también con tareas pendientes (el archivado explícito de trabajo incompleto).
	archiveAvailable := dependencies.Archive == DependencyReady
	verifyState, verifyReason := verifyDependencyFromRoleGates(governance, dependencies.Verify)
	dependencies.Verify = verifyState
	if verifyReason != "" {
		blockedReasons.genuine = append(blockedReasons.genuine, verifyReason)
	}
	archiveState, archiveReason := archiveDependencyFromGovernance(governance, changeName, dependencies.Archive)
	dependencies.Archive = archiveState
	if archiveReason != "" {
		blockedReasons.genuine = append(blockedReasons.genuine, archiveReason)
	}
	// Los motivos de las etapas specs y tasks van después de los existentes
	// (artefactos, gobierno, autoridad de edición, verify y archivado); wrong_branch
	// se antepone al final, como siempre.
	blockedReasons.genuine = append(blockedReasons.genuine, iso.planningReasons()...)
	var isoMatrix *ISOMatrixProjection
	if iso != nil && archiveAvailable {
		master := options.master
		if master == "" {
			master = workspaceRoot
		}
		iso.evaluateArchive(artifactPaths.VerifyReport, master)
		dependencies.Archive = archiveDependencyFromISO(dependencies.Archive, iso)
		// Los motivos de la etapa archive van siempre a notes y, con apply terminado
		// (la ruta sería archive), también a blockedReasons: el contrato de los
		// consumidores prohíbe apply con blockedReasons no vacío (design D6).
		blockedReasons.notes = append(blockedReasons.notes, findingReasons(iso.archive)...)
		if applyState == ApplyAllDone {
			blockedReasons.genuine = append(blockedReasons.genuine, findingReasons(iso.archive)...)
			isoMatrix = iso.matrixProjection()
		}
	}
	nextRecommended := resolveNextRecommended(dependencies, applyState, governance)
	// D19: en un cambio ISO el verify es obligatorio y el status ruta a él.
	nextRecommended = iso.verifyRoute(nextRecommended, applyState, governance)
	if bctx.wrongBranch != nil {
		// Ninguna fase ni compuerta se autoriza con la rama equivocada (RF-CLI-05): tampoco hay
		// pregunta de compuerta, que se construye solo para await-gate.
		nextRecommended = "resolve-blockers"
	}
	// INC-21 (design.md S5.5): the gate-decision envelope is built only for
	// the exact gate "await-gate" already names, so it can never disagree
	// with the route it accompanies -- a rejected gate with a recognised
	// owning phase routes there instead (governanceNextRecommended), and
	// carries no fresh approve/reject question of its own.
	var gateQuestion *SDDGovernanceGateResult
	if nextRecommended == "await-gate" {
		if gate, ok := firstOpenGate(governance); ok {
			envelope, err := newGovernanceGateQuestion(changeName, workspaceRoot, gate, artifactPaths, gateQuestionStore(workspaceRoot, ArtifactStoreOpenSpec))
			if err != nil {
				return Status{}, err
			}
			gateQuestion = &envelope
		}
	}
	status := baseStatus(ArtifactStoreOpenSpec, workspaceRoot, append(append([]string{}, grantedRoots...), bctx.registeredRoots...), &changeName, &changeRoot, nextRecommended, append([]string{}, blockedReasons.genuine...))
	status.Consent = consent
	status.Governance = governance
	status.GateQuestion = gateQuestion
	status.ArtifactPaths = artifactPaths
	status.ContextFiles = artifactPaths
	status.Artifacts = artifacts
	status.TaskProgress = taskProgress
	status.DeferredTasks = deferredTasksOf(editPlans, governance)
	status.Dependencies = dependencies
	status.ApplyState = applyState
	status.consentPreparationRoots = append([]string{}, unauthorizedRoots...)
	status.isoMatrix = isoMatrix
	status.BlockedReasons = blockedReasons.finalize(status.NextRecommended, status.BlockedReasons)
	if bctx.wrongBranch != nil {
		// El motivo de la guarda B va siempre primero, también delante de los motivos de planificación
		// que finalize antepone con la ruta resolve-blockers.
		status.BlockedReasons = append([]string{wrongBranchReason(*bctx.wrongBranch)}, status.BlockedReasons...)
	}
	status.Notes = append(status.Notes, blockedReasons.notes...)
	status.Notes = append(status.Notes, handedOffNotes(governance)...)
	status.Notes = append(status.Notes, nonBlockingRoleNotes(governance)...)
	if options.IncludeInstructions {
		instructions := renderPhaseInstructions(status)
		status.PhaseInstructions = &instructions
	}
	return status, nil
}

func workspaceHasGitMetadata(workspaceRoot string) bool {
	current := filepath.Clean(workspaceRoot)
	for {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil || !os.IsNotExist(err) {
			return true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false
		}
		current = parent
	}
}

func resolveEngramStatus(workspaceRoot string, requestedChange string, includeInstructions bool) (Status, bool, error) {
	if !shouldTryEngram(workspaceRoot) {
		return Status{}, false, nil
	}
	observations, err := engramExport(workspaceRoot)
	if err != nil {
		return Status{}, false, err
	}
	project := inferEngramProject(workspaceRoot)
	changes := collectEngramChanges(observations, project)
	changeName := strings.TrimSpace(requestedChange)
	if changeName == "" {
		switch len(changes) {
		case 0:
			return Status{}, false, nil
		case 1:
			changeName = changes[0]
		default:
			return withCandidateChanges(blockedEngramStatus(workspaceRoot, nil, "select-change", ambiguousChangeSelectionReasons("Engram change", workspaceRoot, changes), includeInstructions), changes), true, nil
		}
	}

	artifactsByType := engramArtifactsForChange(observations, project, changeName)
	if len(artifactsByType) == 0 {
		return Status{}, false, nil
	}

	artifactPaths := engramArtifactPaths(changeName, artifactsByType)
	artifacts := artifactStates{
		Proposal:      engramArtifactState(artifactsByType["proposal"]),
		Specs:         engramArtifactState(artifactsByType["spec"]),
		Design:        engramArtifactState(artifactsByType["design"]),
		Tasks:         engramArtifactState(artifactsByType["tasks"]),
		ApplyProgress: engramArtifactState(artifactsByType["apply-progress"]),
		VerifyReport:  engramArtifactState(artifactsByType["verify-report"]),
	}.statesFor(ArtifactStoreEngram)
	taskProgress := countTaskProgressText(artifactsByType["tasks"].Content)
	// The Engram store keeps the change's SDD state in Engram, not in a
	// change directory the archive flow moves, so the status layer has no
	// archive-coupled home for a change-instance marker there: persisting one
	// anywhere keyed by change name alone would recreate the #2557
	// resurrection hazard. The Engram path therefore keeps S1's honest block
	// (naming both exits) without a consent envelope, and its runtime read
	// stays instance-less, projecting no granted roots (#2563).

	coreReady := artifacts["proposal"] == ArtifactDone && artifacts["specs"] == ArtifactDone && artifacts["design"] == ArtifactDone && artifacts["tasks"] == ArtifactDone && taskProgress.Total > 0
	applyState := resolveApplyState(coreReady, taskProgress)
	// INC-21's governance is an OpenSpec/hybrid-only concern (design.md S4.3):
	// kickoff.yaml is sealed under a change's filesystem directory (D-01), and
	// the Engram store keeps no such directory for this resolver to read
	// (see the comment above on the change-instance marker for the same
	// reason). This path passes nil unconditionally rather than resolving a
	// synthetic changeRoot that loadGovernance was never meant to read.
	blockedReasons := artifactBlockedReasons(artifacts, taskProgress, changeName, nil)
	applyState, _ = applyEditAuthorityBlock(applyState, &blockedReasons, []planText{{name: "tasks.md", text: artifactsByType["tasks"].Content}}, workspaceRoot, []string{workspaceRoot}, identityRebase)
	dependencies := resolveDependencies(artifacts, applyState, coreReady)
	nextRecommended := resolveNextRecommended(dependencies, applyState, nil)
	changeRoot := fmt.Sprintf("engram:sdd/%s", changeName)
	status := baseStatus(ArtifactStoreEngram, workspaceRoot, nil, &changeName, &changeRoot, nextRecommended, append([]string{}, blockedReasons.genuine...))
	status.PlanningHome = PlanningHome{Mode: ActionModeRepoLocal, Path: "engram:sdd"}
	status.ArtifactPaths = artifactPaths
	status.ContextFiles = artifactPaths
	status.Artifacts = artifacts
	status.TaskProgress = taskProgress
	status.DeferredTasks = deferredTasksOf([]planText{{name: "tasks.md", text: artifactsByType["tasks"].Content}}, nil)
	status.Dependencies = dependencies
	status.ApplyState = applyState
	if _, archived := artifactsByType["archive-report"]; archived {
		// The archive phase wrote the archive report, so the change is closed.
		// Discovery already skips it (#3008); naming it must not send an
		// orchestrator back to archive (#3480). #4002: closure is a positive
		// terminal fact, not a blocker — project it the way OpenSpec projects an
		// archived folder. The location fact this store can expose is the
		// archive report topic key, and a closed change has nothing left to
		// block or remediate.
		status.Dependencies = allDoneDependencies()
		status.ApplyState = ApplyAllDone
		status.NextRecommended = "archived"
		status.Archived = &ArchivedProjection{Path: fmt.Sprintf("sdd/%s/archive-report", changeName)}
		status.BlockedReasons = []string{}
		status.Notes = []string{}
	} else {
		status.BlockedReasons = blockedReasons.finalize(status.NextRecommended, status.BlockedReasons)
		status.Notes = append(status.Notes, blockedReasons.notes...)
	}
	if includeInstructions {
		instructions := renderPhaseInstructions(status)
		status.PhaseInstructions = &instructions
	}
	return status, true, nil
}

func blockedEngramStatus(workspaceRoot string, changeName *string, next string, reasons []string, includeInstructions bool) Status {
	status := blockedStatus(ArtifactStoreEngram, workspaceRoot, changeName, nil, next, reasons, includeInstructions)
	status.PlanningHome = PlanningHome{Mode: ActionModeRepoLocal, Path: "engram:sdd"}
	return status
}

func shouldTryEngram(workspaceRoot string) bool {
	// A declaration is authoritative in both directions: it opts a workspace
	// in, and it also opts one out even when a .engram directory is present.
	if declared, ok := declaredArtifactStore(workspaceRoot); ok {
		return declared == ArtifactStoreEngram || declared == ArtifactStoreHybrid
	}
	if system.Getenv(EnvSDDStatusEngramAxiom) != "" {
		return true
	}
	if _, err := os.Stat(filepath.Join(workspaceRoot, ".engram")); err == nil {
		return true
	}
	return false
}

// declaredArtifactStore reads the store a workspace declares in
// openspec/config.yaml. It replaces the previous substring probe, which could
// only answer the binary question "does this mention engram or hybrid" and so
// could never distinguish the two or honour a declared openspec.
func declaredArtifactStore(workspaceRoot string) (ArtifactStore, bool) {
	for _, path := range []string{filepath.Join(workspaceRoot, "openspec", "config.yaml"), filepath.Join(workspaceRoot, "openspec", "config.yml")} {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(content), "\n") {
			trimmed := strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
			if !strings.HasPrefix(trimmed, "artifact_store:") && !strings.HasPrefix(trimmed, "artifactStore:") {
				continue
			}
			value := strings.ToLower(strings.Trim(strings.TrimSpace(strings.SplitN(trimmed, ":", 2)[1]), `"'`))
			switch ArtifactStore(value) {
			case ArtifactStoreEngram, ArtifactStoreOpenSpec, ArtifactStoreHybrid, ArtifactStoreNone:
				return ArtifactStore(value), true
			}
			return "", false
		}
	}
	return "", false
}

func exportEngramObservations(workspaceRoot string) ([]engramObservation, error) {
	tmp, err := os.CreateTemp("", "axiom-sdd-engram-*.json")
	if err != nil {
		return nil, err
	}
	path := tmp.Name()
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	defer os.Remove(path)

	cmd := exec.Command("engram", "export", path)
	cmd.Dir = workspaceRoot
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("engram export failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Observations []engramObservation `json:"observations"`
	}
	if err := json.Unmarshal(content, &payload); err != nil {
		return nil, err
	}
	return payload.Observations, nil
}

func inferEngramProject(workspaceRoot string) string {
	if project := strings.TrimSpace(os.Getenv("ENGRAM_PROJECT")); project != "" {
		return strings.ToLower(project)
	}
	if path := gitConfigPathFor(workspaceRoot); path != "" {
		config, err := os.ReadFile(path)
		if err == nil {
			if project := projectFromGitConfig(string(config)); project != "" {
				return project
			}
		}
	}
	return strings.ToLower(filepath.Base(workspaceRoot))
}

// gitConfigPathFor resolves the `config` file that governs workspaceRoot. The
// `.git` entry is a directory for an ordinary checkout but a file holding a
// `gitdir:` pointer for a linked worktree, and a linked worktree keeps `config`
// in the shared common dir rather than under its own gitdir. Reading
// `<root>/.git/config` blindly therefore fails for every worktree. An empty
// result means workspaceRoot has no readable Git configuration.
func gitConfigPathFor(workspaceRoot string) string {
	gitEntry := filepath.Join(workspaceRoot, ".git")
	info, err := os.Stat(gitEntry)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return filepath.Join(gitEntry, "config")
	}

	pointer, err := os.ReadFile(gitEntry)
	if err != nil {
		return ""
	}
	gitDir := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(pointer)), "gitdir:"))
	if gitDir == "" {
		return ""
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(workspaceRoot, gitDir)
	}

	// A linked worktree records the shared directory in `commondir`, relative
	// to its own gitdir. Without it the gitdir already is the common dir.
	commonDir := gitDir
	if content, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		if trimmed := strings.TrimSpace(string(content)); trimmed != "" {
			commonDir = trimmed
			if !filepath.IsAbs(commonDir) {
				commonDir = filepath.Join(gitDir, commonDir)
			}
		}
	}
	return filepath.Join(commonDir, "config")
}

func projectFromGitConfig(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "url =") {
			continue
		}
		url := strings.TrimSpace(strings.TrimPrefix(line, "url ="))
		url = strings.TrimSuffix(url, ".git")
		if idx := strings.LastIndexAny(url, "/:"); idx >= 0 && idx+1 < len(url) {
			return strings.ToLower(url[idx+1:])
		}
	}
	return ""
}

// INC-21 (design.md S5.8): "kickoff" and "gates" are the Engram mirror
// topic-key suffixes for axiom sdd kickoff seal's payload and axiom sdd
// gate record's ledger entries, respectively. Recognising them here is
// purely additive: neither suffix branches specially in
// collectEngramChanges (it falls into the same "seen" default every other
// artifact suffix already does) or in engramArtifactsForChange (it is
// simply keyed into the returned map like any other artifact type).
var engramTitlePattern = regexp.MustCompile(`^sdd/([^/]+)/(proposal|spec|design|tasks|apply-progress|verify-report|state|archive-report|kickoff|gates)$`)

func collectEngramChanges(observations []engramObservation, project string) []string {
	// An Engram-backed change has no directory to move, so nothing about the
	// store itself says a change is finished. OpenSpec derives "active" from
	// what stays out of openspec/changes/archive/; Engram has no equivalent, so
	// before this every change that ever persisted an artifact was reported
	// active forever — thirty of them on one real project, seven of those
	// archived weeks earlier (#3008).
	//
	// The archive phase already writes sdd/{change}/archive-report and calls it
	// the audit trail. That report is the closure signal; it was simply not in
	// the title pattern, so the one artifact proving a change is done was the
	// one this never read.
	archived := map[string]bool{}
	seen := map[string]bool{}
	for _, observation := range observations {
		if !engramObservationMatchesProject(observation, project) {
			continue
		}
		matches := engramTitlePattern.FindStringSubmatch(strings.TrimSpace(observation.Title))
		if len(matches) != 3 {
			continue
		}
		switch matches[2] {
		case "archive-report":
			archived[matches[1]] = true
		case "state":
			// Progress metadata, not evidence that work exists.
		default:
			seen[matches[1]] = true
		}
	}
	changes := make([]string, 0, len(seen))
	for change := range seen {
		// Excluded from DISCOVERY only. Naming an archived change still
		// resolves it through engramArtifactsForChange, because "which changes
		// are in flight" and "show me this change" are different questions and
		// the artifacts remain the audit trail.
		if archived[change] {
			continue
		}
		changes = append(changes, change)
	}
	sort.Strings(changes)
	return changes
}

func engramArtifactsForChange(observations []engramObservation, project string, changeName string) map[string]engramObservation {
	artifacts := map[string]engramObservation{}
	for _, observation := range observations {
		if !engramObservationMatchesProject(observation, project) {
			continue
		}
		matches := engramTitlePattern.FindStringSubmatch(strings.TrimSpace(observation.Title))
		if len(matches) != 3 || matches[1] != changeName {
			continue
		}
		artifacts[matches[2]] = observation
	}
	return artifacts
}

func engramObservationMatchesProject(observation engramObservation, project string) bool {
	return strings.EqualFold(strings.TrimSpace(observation.Project), project) && strings.TrimSpace(observation.Scope) != "personal"
}

func engramArtifactPaths(changeName string, artifacts map[string]engramObservation) ArtifactPaths {
	paths := emptyArtifactPaths()
	if _, ok := artifacts["proposal"]; ok {
		paths.Proposal = []string{fmt.Sprintf("sdd/%s/proposal", changeName)}
	}
	if _, ok := artifacts["spec"]; ok {
		paths.Specs = []string{fmt.Sprintf("sdd/%s/spec", changeName)}
	}
	if _, ok := artifacts["design"]; ok {
		paths.Design = []string{fmt.Sprintf("sdd/%s/design", changeName)}
	}
	if _, ok := artifacts["tasks"]; ok {
		paths.Tasks = []string{fmt.Sprintf("sdd/%s/tasks", changeName)}
	}
	if _, ok := artifacts["apply-progress"]; ok {
		paths.ApplyProgress = []string{fmt.Sprintf("sdd/%s/apply-progress", changeName)}
	}
	if _, ok := artifacts["verify-report"]; ok {
		paths.VerifyReport = []string{fmt.Sprintf("sdd/%s/verify-report", changeName)}
	}
	return paths
}

func engramArtifactState(observation engramObservation) ArtifactState {
	if observation.Title == "" {
		return ArtifactMissing
	}
	if strings.TrimSpace(observation.Content) == "" {
		return ArtifactPartial
	}
	return ArtifactDone
}

func RenderMarkdown(status Status) string {
	changeName := "unresolved"
	if status.ChangeName != nil {
		changeName = *status.ChangeName
	}

	jsonBytes, err := marshalStatusV2Indent(status)
	if err != nil {
		jsonBytes = []byte("{}")
	}

	lines := []string{
		fmt.Sprintf("## SDD Status: %s", changeName),
		"",
		fmt.Sprintf("schema: %s@%d", status.SchemaName, status.SchemaVersion),
		fmt.Sprintf("store: %s", status.ArtifactStore),
		fmt.Sprintf("planning_home: %s", status.PlanningHome.Path),
		fmt.Sprintf("next: %s", status.NextRecommended),
		"",
		"### Summary",
		fmt.Sprintf("- apply: %s", status.Dependencies.Apply),
		fmt.Sprintf("- verify: %s", status.Dependencies.Verify),
		fmt.Sprintf("- archive: %s", status.Dependencies.Archive),
		"- tasks: " + taskProgressSummary(status.TaskProgress),
	}
	if len(status.BlockedReasons) > 0 {
		lines = append(lines, "", "### Blocked Reasons")
		for _, reason := range status.BlockedReasons {
			lines = append(lines, fmt.Sprintf("- %s", reason))
		}
	}
	if len(status.Notes) > 0 {
		lines = append(lines, "", "### Notes", "Informational only. These do not block the route reported above.")
		for _, note := range status.Notes {
			lines = append(lines, fmt.Sprintf("- %s", note))
		}
	}
	lines = append(lines, "", "### JSON", "```json", string(jsonBytes), "```")
	return strings.Join(lines, "\n")
}

func RenderDispatcherMarkdown(status Status) string {
	changeName := "unresolved"
	if status.ChangeName != nil {
		changeName = *status.ChangeName
	}

	jsonBytes, err := marshalStatusV2Indent(status)
	if err != nil {
		jsonBytes = []byte("{}")
	}

	lines := []string{
		fmt.Sprintf("## Native SDD Dispatcher: %s", changeName),
		"",
		"Native status is authoritative. Route by next_recommended and dependency state, not by prompt inference.",
		"",
		fmt.Sprintf("next_recommended: %s", status.NextRecommended),
		"",
		"### Dependency States",
		fmt.Sprintf("- proposal: %s", status.Dependencies.Proposal),
		fmt.Sprintf("- specs: %s", status.Dependencies.Specs),
		fmt.Sprintf("- design: %s", status.Dependencies.Design),
		fmt.Sprintf("- tasks: %s", status.Dependencies.Tasks),
		fmt.Sprintf("- apply: %s", status.Dependencies.Apply),
		fmt.Sprintf("- verify: %s", status.Dependencies.Verify),
		fmt.Sprintf("- archive: %s", status.Dependencies.Archive),
		"- task_progress: " + taskProgressSummary(status.TaskProgress),
	}

	if len(status.BlockedReasons) > 0 {
		lines = append(lines, "", "### Blocked Reasons")
		for _, reason := range status.BlockedReasons {
			lines = append(lines, fmt.Sprintf("- %s", reason))
		}
	}
	if len(status.Notes) > 0 {
		lines = append(lines, "", "### Notes", "Informational only. These do not block the route reported above.")
		for _, note := range status.Notes {
			lines = append(lines, fmt.Sprintf("- %s", note))
		}
	}
	if extra, ok := nonPhaseRoutingInstructions(status); ok {
		lines = append(lines, extra...)
	} else if phase, ok := nextRecommendedPhase(status.NextRecommended); ok {
		lines = append(lines, "", fmt.Sprintf("### Next Phase Instructions: %s", phase))
		for _, instruction := range instructionsForPhase(status, phase) {
			lines = append(lines, fmt.Sprintf("- %s", instruction))
		}
	}

	lines = append(lines, "", "### JSON", "```json", string(jsonBytes), "```")
	return strings.Join(lines, "\n")
}

func RenderNativePhasePrompt(status Status, phase Phase) string {
	changeName := "unresolved"
	if status.ChangeName != nil {
		changeName = *status.ChangeName
	}

	jsonBytes, err := marshalStatusV2Indent(status)
	if err != nil {
		jsonBytes = []byte("{}")
	}

	lines := []string{
		fmt.Sprintf("## Native SDD Phase Prompt: %s", phase),
		"",
		fmt.Sprintf("Change: %s", changeName),
		"Native status is authoritative over prompt inference. Do not infer phase readiness from instructions alone.",
		"If this phase is blocked, return the blockers instead of acting.",
		"",
		"### Phase State",
		fmt.Sprintf("- requested_phase: %s", phase),
		fmt.Sprintf("- dependency_state: %s", dependencyForPhase(status, phase)),
		fmt.Sprintf("- next_recommended: %s", status.NextRecommended),
	}

	if len(status.BlockedReasons) > 0 {
		lines = append(lines, "", "### Blocked Reasons")
		for _, reason := range status.BlockedReasons {
			lines = append(lines, fmt.Sprintf("- %s", reason))
		}
	}

	lines = append(lines, "", "### Phase Instructions")
	for _, instruction := range instructionsForPhase(status, phase) {
		lines = append(lines, fmt.Sprintf("- %s", instruction))
	}

	lines = append(lines, "", "### JSON", "```json", string(jsonBytes), "```")
	return strings.Join(lines, "\n")
}

// resolveWorkspaceRoot returns the workspace root: an explicit
// ResolveOptions.WorkspaceRoot keeps its previous behaviour (validated, never
// searched), and a CWD is resolved with workspace.Locate, which walks up to the
// nearest marker and roots the workspace by topology (inc-24, RF-PLH-02).
func resolveWorkspaceRoot(options ResolveOptions) (string, error) {
	if strings.TrimSpace(options.WorkspaceRoot) != "" {
		return resolveExplicitWorkspaceRoot(options.WorkspaceRoot)
	}
	location, err := workspace.Locate(options.CWD)
	if err != nil {
		return "", err
	}
	return location.WorkspaceRoot, nil
}

// resolveWorkspaceLocation is resolveWorkspaceRoot for Resolve, which also needs
// the location behind the root to project its notes. With an explicit root the
// location comes from workspace.LocateAt, which evaluates only that directory:
// internal calls that already know the root do not change behaviour, and a
// rejection there is not surfaced because the root was already accepted.
func resolveWorkspaceLocation(options ResolveOptions) (string, workspace.Location, error) {
	if strings.TrimSpace(options.WorkspaceRoot) != "" {
		root, err := resolveExplicitWorkspaceRoot(options.WorkspaceRoot)
		if err != nil {
			return "", workspace.Location{}, err
		}
		location, locateErr := workspace.LocateAt(root)
		if locateErr != nil {
			return root, workspace.Location{}, nil
		}
		return root, location, nil
	}
	location, err := workspace.Locate(options.CWD)
	if err != nil {
		return "", workspace.Location{}, err
	}
	return location.WorkspaceRoot, location, nil
}

func resolveExplicitWorkspaceRoot(workspaceRoot string) (string, error) {
	root, err := filepath.Abs(workspaceRoot)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(root)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("workspace root is not a directory: %s", root)
	}
	// A filesystem root is never a workspace, and answering as if it might be
	// is worse than refusing (#2790). A failure continuation that resolved its
	// working directory to the drive root used to get a successful, empty,
	// entirely plausible status back, so the operator read "SDD lost my
	// project" instead of "that command was pointed at the wrong directory".
	//
	// Nothing legitimate is rejected: no project lives at `/` or at `C:\`, so
	// there is no false positive to weigh against the confusion this prevents.
	if filepath.Dir(root) == root {
		return "", fmt.Errorf("workspace root %q is a filesystem root, which never holds an SDD project: whatever produced this call passed the wrong --cwd. Rerun it against the project: `axiom sdd status --cwd \"<project-directory>\" --json`. If the change is Engram-backed, this dispatcher is blind to it and should not be called at all", root)
	}
	return root, nil
}

// ambiguousChangeSelectionReasons names one runnable command per candidate
// change instead of listing names and stopping there.
//
// The markdown dispatcher already spelled these commands out, but --json never
// reaches it, and --json is what machine consumers read. #2117 step 5 is the
// cost: the SDD task-failure envelope hands back
// `axiom sdd-status --cwd <cwd> --json` as its continuation, which lands
// here whenever more than one change is active, and the caller found a reason
// that listed options and named no command. The list stays first because it is
// what a human scanning the refusal wants; the commands follow because that is
// what makes the refusal runnable.
//
// The selector is positional: ParseCommandArgs has no --change flag, so the
// emitted spelling must be `axiom sdd-status <change> --cwd <root>`. The
// first shipped spelling used `--change` and every emitted command was
// rejected by the very parser it targets (#3278, #2790), burning the
// operator's single sanctioned observation on a syntax error. The guard test
// in selection_continuation_test.go feeds every emitted continuation back
// through ParseCommandArgs so the spelling cannot drift from the parser again.
func ambiguousChangeSelectionReasons(subject, workspaceRoot string, changes []string) []string {
	reasons := make([]string, 0, len(changes)+1)
	reasons = append(reasons, fmt.Sprintf("%s selection is ambiguous: %s.", subject, strings.Join(changes, ", ")))
	for _, change := range changes {
		reasons = append(reasons, fmt.Sprintf(
			"Run `axiom sdd status %s --cwd %s` to continue with %s.",
			change, pathquote.Quote(workspaceRoot), change,
		))
	}
	return reasons
}

func blockedStatus(store ArtifactStore, workspaceRoot string, changeName *string, changeRoot *string, next string, reasons []string, includeInstructions bool) Status {
	status := baseStatus(store, workspaceRoot, nil, changeName, changeRoot, next, reasons)
	if includeInstructions {
		instructions := renderPhaseInstructions(status)
		status.PhaseInstructions = &instructions
	}
	return status
}

// baseStatus takes the artifact store as an input so the artifact map is built
// for the store the status actually reports. Issue #2346: it used to hardcode
// ArtifactStoreOpenSpec and leave callers to relabel the store afterwards,
// which produced an Engram status carrying an OpenSpec-shaped map.
// grantedRoots extends AllowedEditRoots with the per-change grants the caller
// projected for the current change instance (#2563, S4b of #2540); this is
// the single assignment site for edit authority, and it stays outside the
// #2515 readiness triple.
func baseStatus(store ArtifactStore, workspaceRoot string, grantedRoots []string, changeName *string, changeRoot *string, next string, reasons []string) Status {
	emptyPaths := emptyArtifactPaths()
	if reasons == nil {
		reasons = []string{}
	}
	return Status{
		SchemaName:    SchemaName,
		SchemaVersion: SchemaVersion,
		ChangeName:    changeName,
		ArtifactStore: store,
		PlanningHome: PlanningHome{
			Mode: ActionModeRepoLocal,
			Path: filepath.Join(workspaceRoot, "openspec"),
		},
		ChangeRoot:    changeRoot,
		ArtifactPaths: emptyPaths,
		ContextFiles:  emptyPaths,
		Artifacts:     artifactStates{}.statesFor(store),
		TaskProgress:  TaskProgress{},
		Dependencies: Dependencies{
			Proposal: DependencyBlocked,
			Specs:    DependencyBlocked,
			Design:   DependencyBlocked,
			Tasks:    DependencyBlocked,
			Apply:    DependencyBlocked,
			Verify:   DependencyBlocked,
			Archive:  DependencyBlocked,
		},
		ApplyState: ApplyBlocked,
		ActionContext: ActionContext{
			Mode:             ActionModeRepoLocal,
			WorkspaceRoot:    workspaceRoot,
			AllowedEditRoots: append([]string{workspaceRoot}, grantedRoots...),
		},
		Relationships: Relationships{
			DependsOn:               openSpecStateDependsOn(store, changeRoot),
			Supersedes:              []string{},
			Amends:                  []string{},
			ConflictsWith:           []string{},
			SameDomainActiveChanges: []string{},
		},
		NextRecommended: next,
		BlockedReasons:  reasons,
		Notes:           []string{},
	}
}

func resolveArtifactPaths(changeRoot string) (ArtifactPaths, error) {
	paths := emptyArtifactPaths()
	paths.Proposal = existingPath(filepath.Join(changeRoot, "proposal.md"))
	paths.Design = existingPath(filepath.Join(changeRoot, "design.md"))
	paths.Tasks = existingPath(filepath.Join(changeRoot, "tasks.md"))
	roleFiles, err := resolveRoleTaskFiles(changeRoot)
	if err != nil {
		return ArtifactPaths{}, err
	}
	if roleFiles != nil {
		// Per-role plans replace the shared tasks.md: only the role files that
		// exist are locators, in kickoff role order.
		paths.Tasks = []string{}
		for _, roleFile := range roleFiles {
			paths.Tasks = append(paths.Tasks, existingPath(roleFile)...)
		}
	}
	paths.ApplyProgress = existingPath(filepath.Join(changeRoot, "apply-progress.md"))
	paths.VerifyReport = existingPath(filepath.Join(changeRoot, "verify-report.md"))

	specFiles, err := findSpecFiles(filepath.Join(changeRoot, "specs"))
	if err != nil {
		return ArtifactPaths{}, err
	}
	if len(specFiles) == 0 {
		flatSpec := filepath.Join(changeRoot, "spec.md")
		if hasContent(flatSpec) {
			specFiles = []string{flatSpec}
		}
	}
	paths.Specs = specFiles
	return paths, nil
}

func emptyArtifactPaths() ArtifactPaths {
	return ArtifactPaths{
		Proposal:      []string{},
		Specs:         []string{},
		Design:        []string{},
		Tasks:         []string{},
		ApplyProgress: []string{},
		VerifyReport:  []string{},
	}
}

func existingPath(path string) []string {
	if _, err := os.Stat(path); err == nil {
		return []string{path}
	}
	return []string{}
}

func findSpecFiles(specsRoot string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(specsRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() == "spec.md" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func singleArtifactState(paths []string) ArtifactState {
	if len(paths) == 0 {
		return ArtifactMissing
	}
	if hasContent(paths[0]) {
		return ArtifactDone
	}
	return ArtifactPartial
}

func multiArtifactState(paths []string, root string) ArtifactState {
	if len(paths) == 0 {
		if entries, err := os.ReadDir(root); err == nil && len(entries) > 0 {
			return ArtifactPartial
		}
		return ArtifactMissing
	}
	for _, path := range paths {
		if !hasContent(path) {
			return ArtifactPartial
		}
	}
	return ArtifactDone
}

func hasContent(path string) bool {
	content, err := os.ReadFile(path)
	return err == nil && strings.TrimSpace(string(content)) != ""
}

var taskCheckbox = regexp.MustCompile(`^\s*(?:[-*]|\d+[.)])\s+\[([ xX])\]`)

func countTaskProgress(tasksPath string) (TaskProgress, error) {
	if tasksPath == "" {
		return TaskProgress{}, nil
	}
	content, err := os.ReadFile(tasksPath)
	if err != nil {
		return TaskProgress{}, err
	}
	return countTaskProgressText(string(content)), nil
}

func countTaskProgressText(content string) TaskProgress {
	progress, _ := scanTaskPlan(content)
	return progress
}

// scanTaskPlan counts the checkboxes of one task plan and returns its deferred tasks (H-42/H-45),
// in file order, with their line, text and reason; File is left to the caller.
func scanTaskPlan(content string) (TaskProgress, []DeferredTask) {
	var progress TaskProgress
	var deferred []DeferredTask
	fence := ""
	for index, line := range strings.Split(content, "\n") {
		// #2480: a checkbox row inside a ``` or ~~~ fence is an example. A fence
		// closes on a same-character run at least as long as the opener, alone.
		if run := fencedCodeRun(line); run != "" {
			switch {
			case fence == "":
				fence = run
			case run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(line) == run:
				fence = ""
			}
			continue
		}
		if fence != "" {
			continue
		}
		matches := taskCheckbox.FindStringSubmatch(line)
		if len(matches) == 0 {
			continue
		}
		progress.Total++
		if matches[1] == "x" || matches[1] == "X" {
			progress.Completed++
		} else if reason, ok := multirole.DeferredReason(line); ok {
			progress.Deferred++
			deferred = append(deferred, DeferredTask{
				Line: index + 1, Text: strings.TrimSpace(line[len(matches[0]):]), Reason: reason, State: DeferredPending,
			})
		} else {
			progress.Pending++
		}
	}
	progress.AllComplete = progress.Total > 0 && progress.Pending == 0
	return progress, deferred
}

// fencedCodeRun returns the leading run of three or more backticks or tildes
// that opens or closes a fenced code block, or "" when the line is not a fence.
func fencedCodeRun(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return ""
	}
	run := strings.TrimLeft(trimmed, string(trimmed[0]))
	if len(trimmed)-len(run) < 3 {
		return ""
	}
	return trimmed[:len(trimmed)-len(run)]
}

func artifactBlockedReasons(artifacts map[string]ArtifactState, taskProgress TaskProgress, changeName string, governance *Governance) blockerReasons {
	return artifactBlockedReasonsForRoleTasks(artifacts, taskProgress, changeName, governance, nil)
}

// artifactBlockedReasonsForRoleTasks is artifactBlockedReasons for a change
// that may keep one plan per role. A nil roleTasks is the shared tasks.md and
// emits the historical strings byte for byte; otherwise the tasks reasons name
// the role files that are missing, partial or without checkboxes.
func artifactBlockedReasonsForRoleTasks(artifacts map[string]ArtifactState, taskProgress TaskProgress, changeName string, governance *Governance, roleTasks *roleTasks) blockerReasons {
	var reasons blockerReasons
	if changeName == "" {
		changeName = "<change>"
	}
	specsDir := "openspec/changes/" + changeName + "/specs/"
	if artifacts["proposal"] != ArtifactDone {
		reasons.expectedPlanning = append(reasons.expectedPlanning, "proposal.md is missing or partial.")
	}
	if artifacts["specs"] != ArtifactDone {
		reasons.expectedPlanning = append(reasons.expectedPlanning, specsDir+"<domain>/spec.md is missing or partial.")
	}
	if artifacts["design"] != ArtifactDone {
		reasons.expectedPlanning = append(reasons.expectedPlanning, "design.md is missing or partial.")
	}
	switch {
	case roleTasks != nil:
		if artifacts["tasks"] != ArtifactDone {
			reasons.expectedPlanning = append(reasons.expectedPlanning, missingTasksReason(roleTasks.incomplete))
		}
		if artifacts["tasks"] == ArtifactDone && len(roleTasks.noCheckboxes) > 0 {
			reasons.genuine = append(reasons.genuine, fmt.Sprintf("%s has no markdown task checkboxes.", fileList(roleTasks.noCheckboxes)))
		}
	default:
		if artifacts["tasks"] != ArtifactDone {
			reasons.expectedPlanning = append(reasons.expectedPlanning, "tasks.md is missing or partial.")
		}
		if artifacts["tasks"] == ArtifactDone && taskProgress.Total == 0 {
			reasons.genuine = append(reasons.genuine, "tasks.md has no markdown task checkboxes.")
		}
	}
	// INC-21 (D-05, narrowed): an ungated governance (no sealed kickoff.yaml,
	// or one sealed in continuous mode) adds nothing here, unchanged from the
	// logic above (kickoff_absence_regression_test.go guards this exact
	// byte-for-byte identity for the unsealed case).
	if governanceGated(governance) {
		if reason, ok := governanceBlockedReason(governance); ok {
			reasons.genuine = append(reasons.genuine, reason)
		}
	}
	return reasons
}

// governanceBlockedReason names the same gate firstOpenGate would choose,
// so BlockedReasons never names a different gate than the one
// nextRecommended is waiting on. A rejected gate's reason is surfaced
// verbatim (D-09: "the exact registered rejection reason"), never
// paraphrased.
func governanceBlockedReason(governance *Governance) (string, bool) {
	gate, ok := firstOpenGate(governance)
	if !ok {
		return "", false
	}
	if gate.Status == "rejected" {
		return fmt.Sprintf("Block review gate %q was rejected: %s", gate.Key, gate.Reason), true
	}
	return fmt.Sprintf("Block review gate %q is pending a decision: run `axiom sdd gate record --gate %s --decision approved|rejected ...` to continue.", gate.Key, gate.Key), true
}

// openSpecSpecsLayoutReason names the change-local layout when the OpenSpec
// specs/ directory has entries but no <domain>/spec.md (#2212). That flat
// layout is what an actor produces after the shipped skill sent a new
// capability elsewhere, and the dispatcher can never read it. The spec route
// drops expected planning blockers, so this guidance is a genuine reason;
// otherwise the reporter sees nextRecommended: spec with no reason forever.
// The Engram store reports partial for an empty artifact, not a layout, so
// only the OpenSpec resolver appends it.
func openSpecSpecsLayoutReason(changeName string) string {
	specsDir := "openspec/changes/" + changeName + "/specs/"
	return specsDir + " has files but no non-empty <domain>/spec.md; the spec phase writes every capability (new ones as full specs) at " + specsDir + "<domain>/spec.md, and sdd-archive promotes new ones to openspec/specs/<domain>/spec.md"
}

func resolveApplyState(coreReady bool, taskProgress TaskProgress) ApplyState {
	if !coreReady {
		return ApplyBlocked
	}
	if taskProgress.AllComplete {
		return ApplyAllDone
	}
	return ApplyReady
}

func resolveDependencies(artifacts map[string]ArtifactState, applyState ApplyState, coreReady bool) Dependencies {
	dependencies := Dependencies{
		Proposal: artifactDependency(artifacts["proposal"]), Specs: artifactDependency(artifacts["specs"]),
		Design: artifactDependency(artifacts["design"]), Tasks: artifactDependency(artifacts["tasks"]),
		Apply: DependencyBlocked, Verify: DependencyBlocked, Archive: DependencyBlocked,
	}
	if applyState == ApplyReady {
		dependencies.Apply = DependencyReady
	} else if applyState == ApplyAllDone {
		dependencies.Apply = DependencyAllDone
	}
	// Verification is an optional diagnostic, not an archive certificate. Explicit
	// archive may record incomplete work, but neither phase grants edit authority.
	if coreReady {
		dependencies.Verify = DependencyReady
	}
	if coreReady && applyState != ApplyBlocked {
		dependencies.Archive = DependencyReady
	}
	return dependencies
}

func artifactDependency(state ArtifactState) DependencyState {
	if state == ArtifactDone {
		return DependencyAllDone
	}
	return DependencyBlocked
}

func resolveNextRecommended(dependencies Dependencies, applyState ApplyState, governance *Governance) string {
	// INC-21 (D-05, D-09): an ungated governance (no sealed kickoff.yaml, or
	// one sealed in continuous mode) leaves every branch below exactly
	// as it was before this increment (kickoff_absence_regression_test.go
	// guards that identity byte for byte). A pending or rejected gate takes
	// precedence over every other route: RF-GAT-02–RF-GAT-05 forbid starting the
	// NEXT phase (or the next role's apply) while its own gate is
	// undecided, even when that next phase would otherwise already look
	// ready by dependency state alone.
	if governanceGated(governance) {
		if next, ok := governanceNextRecommended(governance); ok {
			return next
		}
	}

	if dependencies.Apply == DependencyReady {
		return string(PhaseApply)
	}
	if applyState == ApplyAllDone && dependencies.Archive == DependencyReady {
		return string(PhaseArchive)
	}

	// Route toward the next missing planning artifact in dependency order.
	// Missing planning artifacts are the expected output of planning phases,
	// not genuine blockers. Reserve resolve-blockers for genuine anomalies.
	if dependencies.Proposal != DependencyAllDone {
		return string(PhasePropose)
	}
	if dependencies.Specs != DependencyAllDone {
		return string(PhaseSpec)
	}
	if dependencies.Design != DependencyAllDone {
		return string(PhaseDesign)
	}
	if dependencies.Tasks != DependencyAllDone {
		return string(PhaseTasks)
	}

	// Genuine anomaly: all planning artifacts are done but apply is still blocked.
	// This indicates a corrupted or ambiguous state that needs human intervention.
	return "resolve-blockers"
}

// governanceNextRecommended returns the route for firstOpenGate's result:
// "await-gate" for a pending decision (D-09), or that gate's owning phase
// for a rejection whose digest still matches the current artifact
// (remediation reopens it to pending automatically -- D-08 -- so a
// rejected entry here always means genuine, unremediated rejection). An
// all-approved or empty gate list reports no override, letting the
// caller's ordinary routing stand.
func governanceNextRecommended(governance *Governance) (string, bool) {
	gate, ok := firstOpenGate(governance)
	if !ok {
		return "", false
	}
	if gate.Status == "rejected" {
		if phase, ok := gateOwningPhase(gate); ok {
			return phase, true
		}
	}
	return "await-gate", true
}

// gateOwningPhase names the SDD phase (or role apply) whose artifact a gate
// judges, for redirecting a genuine rejection back to remediation (D-09).
// It recognises a role-apply gate the same way gateCriteria does --
// reconstructing its key from state.Blocks rather than re-deriving the
// "role-apply:" literal a second time in this package.
func gateOwningPhase(state kickoff.GateState) (string, bool) {
	switch state.Key {
	case kickoff.GateSpec:
		return string(PhaseSpec), true
	case kickoff.GateDesign:
		return string(PhaseDesign), true
	case kickoff.GateTasks:
		return string(PhaseTasks), true
	case kickoff.GateIntegration:
		return string(PhaseArchive), true
	}
	if state.Key == kickoff.RoleApplyGate(state.Blocks) {
		return string(PhaseApply), true
	}
	return "", false
}

// artifactLocator renders the locators the native surface already resolved
// for one artifact. #3814: phase instructions must name what Resolve produced
// for the ACTIVE artifact store -- an OpenSpec path or an Engram topic key --
// so a delegated actor never has to detect the store or guess a filename.
// Unresolved is explicit rather than silently omitted: a phase actor that
// cannot be told where its input lives must fail loudly, not read the wrong
// store.
func artifactLocator(locators []string) string {
	if len(locators) == 0 {
		return "<unresolved>"
	}
	return strings.Join(locators, ", ")
}

// artifactReadVerb names how the active store's locators are read. It is the
// second half of the locator contract: the brief carries WHERE the artifact
// lives and HOW to read it, which is exactly what the phase agent contracts
// used to hardcode per store.
func artifactReadVerb(store ArtifactStore) string {
	switch store {
	case ArtifactStoreEngram:
		return "read the Engram observation named by that locator"
	case ArtifactStoreHybrid:
		return "read the file at that path when the locator is a path, or the Engram observation when it is a topic key"
	default:
		return "read the file at that path"
	}
}

func renderPhaseInstructions(status Status) PhaseInstructions {
	change := "<unresolved>"
	if status.ChangeName != nil {
		change = *status.ChangeName
	}
	applyInstructions := []string{
		fmt.Sprintf("Change: %s", change),
		fmt.Sprintf("State: %s", status.Dependencies.Apply),
		"Read proposal, specs, design, and tasks before editing.",
		fmt.Sprintf("Artifact store: %s; %s.", status.ArtifactStore, artifactReadVerb(status.ArtifactStore)),
		fmt.Sprintf("Tasks locator: %s", artifactLocator(status.ArtifactPaths.Tasks)),
		fmt.Sprintf("Apply-progress locator: %s", artifactLocator(status.ArtifactPaths.ApplyProgress)),
		"Resume from the apply-progress locator when it resolves; implement only unchecked tasks and mark each complete at the tasks locator as work completes.",
	}
	verifyInstructions := []string{
		fmt.Sprintf("Change: %s", change), fmt.Sprintf("State: %s", status.Dependencies.Verify),
		"Verification is optional: when requested, inspect the implementation, including partial work, against the proposal, specs, design, and tasks.",
		"Run applicable practical checks; report actual results, unfinished tasks, findings, and unavailable checks without inventing a pass.",
		"A missing, stale, malformed, or failed report does not block archive. Verification grants no edit authority.",
	}
	return PhaseInstructions{
		Apply:  applyInstructions,
		Verify: verifyInstructions,
		Archive: []string{
			fmt.Sprintf("Change: %s", change),
			fmt.Sprintf("State: %s", status.Dependencies.Archive),
			fmt.Sprintf("Verify-report locator: %s", artifactLocator(status.ArtifactPaths.VerifyReport)),
			"Archive records the actual task state and any available verification findings; neither a report nor task completion is an admission requirement.",
			"Preserve historical report and task bytes. Retain edit permissions, safe copy/move and collision checks, and native delta-spec validation.",
		},
	}
}

// nonPhaseRoutingInstructions renders actionable continuations for
// next_recommended values that are routing states rather than SDD phases.
// nextRecommendedPhase() only recognizes real phases, so without this every
// routing-only next value (for example, "select-change") would render its
// blocked reason with no way out — the blocked reason is the entire guidance.
func nonPhaseRoutingInstructions(status Status) ([]string, bool) {
	switch status.NextRecommended {
	case "select-change":
		return []string{
			"",
			"### Next Selection Operation",
			fmt.Sprintf("- Rerun with an explicit change name from Blocked Reasons above: `axiom sdd status --cwd %s <change-name>` or `axiom sdd continue --cwd %s <change-name>`.", pathquote.Quote(status.ActionContext.WorkspaceRoot), pathquote.Quote(status.ActionContext.WorkspaceRoot)),
		}, true
	case "archived":
		location := ""
		if status.Archived != nil {
			location = fmt.Sprintf(" at %s", status.Archived.Path)
		}
		return []string{
			"",
			"### Archived Change",
			fmt.Sprintf("- This change is already archived%s; no phase remains and nothing is blocked.", location),
			fmt.Sprintf("- Start new work with a fresh change: `axiom sdd status --cwd %s` lists what is active.", pathquote.Quote(status.ActionContext.WorkspaceRoot)),
		}, true
	case "await-gate":
		return awaitGateRoutingInstructions(status), true
	default:
		return nil, false
	}
}

// awaitGateRoutingInstructions names the two exact executable invocations
// for the gate firstOpenGate identifies (design.md S4.3, task 14.2): one to
// inspect its current state, one to record a decision. Both name the real
// change and gate key; only --decision and --reason are left for the human
// to fill in, exactly as governanceBlockedReason's own guidance already
// does for the pending case.
func awaitGateRoutingInstructions(status Status) []string {
	change := ""
	if status.ChangeName != nil {
		change = *status.ChangeName
	}
	gateKey := ""
	if status.Governance != nil {
		if gate, ok := firstOpenGate(status.Governance); ok {
			gateKey = string(gate.Key)
		}
	}
	cwd := pathquote.Quote(status.ActionContext.WorkspaceRoot)
	return []string{
		"",
		"### Next Governance Gate Decision",
		fmt.Sprintf("- Inspect the pending gate: `%s--cwd %s --change %s`.", gateShowInvocationPrefix, cwd, change),
		fmt.Sprintf("- Record the decision: `%s--cwd %s --change %s --gate %s --decision approved|rejected --reason <your-reason>`.", gateRecordInvocationPrefix, cwd, change, gateKey),
	}
}

func nextRecommendedPhase(next string) (Phase, bool) {
	switch Phase(next) {
	case PhasePropose, PhaseSpec, PhaseDesign, PhaseTasks, PhaseApply, PhaseVerify, PhaseArchive:
		return Phase(next), true
	default:
		return "", false
	}
}

func dependencyForPhase(status Status, phase Phase) DependencyState {
	switch phase {
	case PhasePropose:
		return status.Dependencies.Proposal
	case PhaseSpec:
		return status.Dependencies.Specs
	case PhaseDesign:
		return status.Dependencies.Design
	case PhaseTasks:
		return status.Dependencies.Tasks
	case PhaseApply:
		return status.Dependencies.Apply
	case PhaseVerify:
		return status.Dependencies.Verify
	case PhaseArchive:
		return status.Dependencies.Archive
	default:
		return DependencyBlocked
	}
}

func instructionsForPhase(status Status, phase Phase) []string {
	instructions := status.PhaseInstructions
	if instructions == nil {
		rendered := renderPhaseInstructions(status)
		instructions = &rendered
	}

	switch phase {
	case PhasePropose, PhaseSpec, PhaseDesign, PhaseTasks:
		return planningInstructionsForPhase(status, phase)
	case PhaseApply:
		return instructions.Apply
	case PhaseVerify:
		return instructions.Verify
	case PhaseArchive:
		return instructions.Archive
	default:
		return []string{"Unknown native SDD phase; return blockers and request a valid phase."}
	}
}

func planningInstructionsForPhase(status Status, phase Phase) []string {
	change := "<unresolved>"
	if status.ChangeName != nil {
		change = *status.ChangeName
	}
	switch phase {
	case PhasePropose:
		return []string{
			fmt.Sprintf("Change: %s", change),
			"Write proposal.md in the change directory.",
			"Capture intent, scope, and approach before writing specs.",
		}
	case PhaseSpec:
		return []string{
			fmt.Sprintf("Change: %s", change),
			"Read proposal.md before writing specs.",
			"Create spec.md or specs/<domain>/spec.md with requirements and scenarios.",
		}
	case PhaseDesign:
		return []string{
			fmt.Sprintf("Change: %s", change),
			"Read proposal.md before writing design.",
			"Write design.md with architecture decisions and implementation approach.",
		}
	case PhaseTasks:
		return []string{
			fmt.Sprintf("Change: %s", change),
			"Read spec and design before writing tasks.",
			"Write tasks.md with an ordered checklist of implementation tasks.",
		}
	default:
		return []string{"Unknown planning phase."}
	}
}

func firstPath(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

// loadNativeEditGrants reads only instance-bound permission facts. Without a
// current instance no historical chain can grant authority, so attempts remain inert.
func loadNativeEditGrants(ctx context.Context, workspaceRoot, changeName, instance string) (*RuntimeStatus, error) {
	if instance == "" {
		return nil, nil
	}
	store, err := OpenRuntimeStore(ctx, workspaceRoot, changeName)
	if err != nil {
		var missing *RuntimeRepositoryRequiredError
		if errors.As(err, &missing) {
			return nil, nil
		}
		return nil, fmt.Errorf("open SDD edit authority: %w", err)
	}
	store, err = store.ForInstance(instance)
	if err != nil {
		return nil, err
	}
	granted, err := store.Status()
	if err != nil {
		return nil, fmt.Errorf("read SDD edit authority: %w", err)
	}
	return &granted, nil
}
