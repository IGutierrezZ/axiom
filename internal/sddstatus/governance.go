package sddstatus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/consentenvelope"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// SDDGovernanceGateSchema identifies INC-21's block-review gate question.
// It is a schema OF ITS OWN, distinct from SDDIntegrationConsentSchema: a
// gate approval is a quality decision about a planning artifact or a role's
// implementation, never edit-authority escalation and never the RDD outcome
// document reviewed code carries (design.md S1.3, rule 4 — the schema must
// never be confused with axiom.sdd-integration.consent/v1, or a relay
// would route a quality decision toward sdd-attempt grant).
const SDDGovernanceGateSchema = "axiom.sdd-governance.gate/v1"

// SDDGovernanceContractV1 names the sdd-governance contract the envelope
// belongs to.
const SDDGovernanceContractV1 = "axiom.sdd-governance/v1"

const (
	// gateOperation and gateActionRequired are this envelope's identity
	// fields, mirroring SDDIntegrationConsentResult's own
	// sddConsentOperation/sddConsentActionRequired pair.
	gateOperation      = "sdd-gate.record"
	gateActionRequired = "gate_decision_required"

	// gateAnswerApproved and gateAnswerRejected are the machine answer
	// tokens: the SDD gate vocabulary (design.md S1.3), never the RDD
	// "granted"/"declined" pair.
	gateAnswerApproved = "approved"
	gateAnswerRejected = "rejected"
	// gateAnswerHandOff is the third exit of a planning gate (RF-GAT-07): approve,
	// push and stop. It is a token of this question only, never a decision the
	// ledger records: the record is `approved` plus --hand-off.
	gateAnswerHandOff = "hand_off"

	// gateRecordInvocationPrefix is the ONLY prefix a gate choice's
	// invocation may start with. Both choices share it (unlike the
	// edit-authority envelope's grant/decline pair, which name two
	// different verbs): approving and rejecting the same gate are both
	// `axiom sdd gate record ...`, differing only in --decision. T-9 names
	// the adversarial case this guards: an invocation beginning with
	// "sdd-attempt" must never validate here, or a relay would treat a
	// quality decision as edit-authority escalation.
	gateRecordInvocationPrefix = "axiom sdd gate record "

	// gateStatusInvocationPrefix is the off-path re-entry: declaring no
	// decision yet always re-enters through native SDD status, never
	// through a review or edit-authority command.
	gateStatusInvocationPrefix = "axiom sdd status "

	// gateShowInvocationPrefix names the read-only inspection verb for one
	// gate's current state and history, distinct from the decision-recording
	// gateRecordInvocationPrefix. Both prefixes share the single "axiom sdd
	// gate" root so a caller building either invocation never invents a
	// third spelling of the same verb family.
	gateShowInvocationPrefix = "axiom sdd gate show "
)

// SDDGovernanceGateResult is the typed blocking question one open block
// review gate raises (design.md S5.5). Like SDDIntegrationConsentResult it
// is a Lossless Blocking Prompt: WHY a decision is needed, the COMPLETE
// choice set, and the EXACT runnable way to answer, scoped to one gate of
// one change. It never authorizes delivery (design.md S1.3): the only way
// to approve a gate is `axiom sdd gate record --decision approved`.
type SDDGovernanceGateResult struct {
	Schema    string `json:"schema"`
	Contract  string `json:"contract"`
	Operation string `json:"operation"`
	Action    string `json:"action"`
	// Blocking marks this envelope as a decision the caller must relay
	// before the gated phase or role-apply can proceed; nothing has been
	// recorded yet.
	Blocking bool `json:"blocking"`
	// Change and Gate are the identity block: which change is blocked and
	// which gate key is awaiting a decision.
	Change string `json:"change"`
	Gate   string `json:"gate"`
	// Criteria are design.md S5.5's objective lenses for this gate key, the
	// propuesta's REQ-3 "review lenses" made concrete per gate.
	Criteria []string `json:"criteria"`
	Headline string   `json:"headline"`
	Reason   string   `json:"reason"`
	Value    string   `json:"value"`
	Evidence []string `json:"evidence"`
	// Choices carries the tokens expectedGateAnswers derives for the gate:
	// [rejected, hand_off, approved] for a planning gate, [rejected, approved]
	// when HandOffUnavailable explains the missing exit, and [approved,
	// rejected] for integration. Every invocation shares the
	// gateRecordInvocationPrefix verb.
	Choices []consentenvelope.Choice `json:"choices"`
	// HandOffUnavailable names the declared artifact store (engram or none)
	// that rules the hand-off exit out (RF-GAT-12). Empty means the exit is
	// available, or the gate is integration, which never offers it.
	HandOffUnavailable string `json:"handOffUnavailable,omitempty"`
	// Publication is where approving this gate publishes the change documents (RF-GAT-15): the
	// remote and the branch the choices name, and the exact `axiom sdd publish` invocation bound to
	// that branch. It is present on a planning gate whose store keeps files when the publication
	// target resolves; it is a calculation, never an execution.
	Publication *GatePublication `json:"publication,omitempty"`
	// PublicationUnavailable carries the refusal code of the publication target (for example
	// wrong_branch) when it cannot resolve; the choices stay the gate record ones.
	PublicationUnavailable string `json:"publicationUnavailable,omitempty"`
	// OffPath documents the deliberate alternative outside the choice set:
	// inspect the change without deciding yet, then re-enter through
	// native status.
	OffPath consentenvelope.OffPath `json:"off_path"`
}

// GatePublication is the publication data of a planning gate question (RF-GAT-15, DD-11). Remote
// is always "origin"; PRTarget is informative (the pull request stays a human decision) and empty
// in the in-place integration of a multirepo specs repository.
type GatePublication struct {
	Remote     string `json:"remote"`
	Branch     string `json:"branch"`
	PRTarget   string `json:"prTarget,omitempty"`
	Invocation string `json:"invocation"`
}

// gatePublishInvocationPrefix is the ONLY prefix a publication invocation may start with.
const gatePublishInvocationPrefix = "axiom sdd publish "

// Validate enforces the envelope's SDD governance identity and delegates
// the generic completeness half to the shared consent-envelope core
// (internal/consentenvelope), exactly as SDDIntegrationConsentResult does
// for its own sibling schema.
func (r SDDGovernanceGateResult) Validate() error {
	validSchema := r.Schema == SDDGovernanceGateSchema
	validContract := r.Contract == SDDGovernanceContractV1
	if !validSchema || !validContract ||
		r.Operation != gateOperation || r.Action != gateActionRequired || !r.Blocking {
		return errors.New("invalid SDD governance gate question identity") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}
	if strings.TrimSpace(r.Change) == "" {
		return errors.New("SDD governance gate question requires the blocked change name") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}
	if strings.TrimSpace(r.Gate) == "" {
		return errors.New("SDD governance gate question requires the gate key") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}
	if len(r.Criteria) == 0 {
		return errors.New("SDD governance gate question requires at least one review criterion") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}

	core := consentenvelope.Core{
		Headline: r.Headline, Reason: r.Reason, Value: r.Value,
		Evidence: r.Evidence, Choices: r.Choices, OffPath: r.OffPath,
	}
	answers, err := expectedGateAnswers(r.Gate, r.HandOffUnavailable)
	if err != nil {
		return err
	}
	if err := core.ValidateCompleteness(answers...); err != nil {
		return err
	}

	for _, choice := range r.Choices {
		if !strings.HasPrefix(choice.Invocation, gateRecordInvocationPrefix) {
			return fmt.Errorf("SDD governance gate choice %q does not start with the gate record invocation: %q", choice.Answer, choice.Invocation) // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
		}
	}
	if err := validateGateChoiceInvocations(r.Choices); err != nil {
		return err
	}
	if !strings.HasPrefix(r.OffPath.Command, gateStatusInvocationPrefix) {
		return errors.New("SDD governance gate off path must re-enter through native status") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}
	if r.Publication != nil {
		if r.Gate == string(kickoff.GateIntegration) || r.HandOffUnavailable != "" {
			return fmt.Errorf("SDD governance gate %q carries no publication", r.Gate) // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
		}
		if !strings.HasPrefix(r.Publication.Invocation, gatePublishInvocationPrefix) ||
			!strings.Contains(r.Publication.Invocation, " --branch "+r.Publication.Branch) {
			return fmt.Errorf("SDD governance gate publication invocation must be a publish invocation bound to its branch with --branch: %q", r.Publication.Invocation) // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
		}
		if r.PublicationUnavailable != "" {
			return errors.New("SDD governance gate cannot carry both publication and publicationUnavailable") // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
		}
	}
	return nil
}

// gateCriteriaFixed holds design.md S5.5's review lenses for the four fixed
// gate keys. role-apply:<role> is handled separately by gateCriteria below,
// since its key varies by role and can never be a map literal.
var gateCriteriaFixed = map[kickoff.GateKey][]string{
	kickoff.GateSpec: {
		"¿Cubre la intención original?",
		"¿Cubre casos borde y escenarios funcionales?",
		"¿Qué huecos o dudas abiertas quedan?",
	},
	kickoff.GateDesign: {
		"¿Satisface todos los requerimientos de la spec?",
		"¿Respeta las tecnologías de axiom.yaml y los patrones del repositorio?",
		"¿Qué desviación arquitectónica introduce?",
	},
	kickoff.GateTasks: {
		"¿Es coherente el reparto entre roles?",
		"¿Son las tareas suficientemente atómicas y verificables?",
	},
	kickoff.GateIntegration: {
		"¿Hay evidencia de integración o despliegue?",
		"¿De qué clase y verificable?",
	},
}

// roleApplyGateCriteria are design.md S5.5's lenses for every role-apply:<role>
// gate: the same three questions regardless of which role closed.
var roleApplyGateCriteria = []string{
	"¿Conforme al diseño de su rol?",
	"¿Cumple la spec asignada?",
	"¿Compila limpio, pasan sus pruebas, cobertura y estilo?",
}

// gateCriteria resolves design.md S5.5's review lenses for one evaluated
// gate. It recognises a role-apply gate by reconstructing its key from
// state.Blocks (kickoff.RoleApplyGate(state.Blocks) — machine.go sets
// Blocks to the bare role name for exactly this shape), the same technique
// Phase 10's gateKeyInRoster already uses, rather than re-deriving the
// "role-apply:" literal a second time in this package.
func gateCriteria(state kickoff.GateState) []string {
	if criteria, ok := gateCriteriaFixed[state.Key]; ok {
		return criteria
	}
	if state.Key == kickoff.RoleApplyGate(state.Blocks) {
		return roleApplyGateCriteria
	}
	return nil
}

// gateEvidence names the artifact locations this gate's decision should
// weigh (design.md S5.5: "rutas del artefacto"). It recognises the gate key
// exactly the way gateCriteria does, so the two functions can never disagree
// about which gate a given kickoff.GateState represents. Evidence stops at
// LOCATIONS on purpose: detecting concrete gaps inside an artifact's
// content is the human reviewer's own judgment call, never something this
// envelope fabricates on their behalf. The returned slice is never nil
// (consentenvelope.Core.ValidateCompleteness treats nil as a construction
// bug), only possibly empty.
func gateEvidence(state kickoff.GateState, artifactPaths ArtifactPaths) []string {
	switch state.Key {
	case kickoff.GateSpec:
		return append([]string{}, artifactPaths.Specs...)
	case kickoff.GateDesign:
		return append([]string{}, artifactPaths.Design...)
	case kickoff.GateTasks:
		return append([]string{}, artifactPaths.Tasks...)
	}
	if state.Key == kickoff.RoleApplyGate(state.Blocks) {
		// A per-role change judges this gate against that role's own plan; the
		// default tasks.<role>.md naming picks it, and any other layout falls
		// back to every tasks locator rather than naming none.
		own := "tasks." + strings.ToLower(state.Blocks) + ".md"
		for _, path := range artifactPaths.Tasks {
			if filepath.Base(path) == own {
				return []string{path}
			}
		}
		return append([]string{}, artifactPaths.Tasks...)
	}
	return []string{}
}

// newGovernanceGateQuestion builds the typed blocking question for one open
// block review gate (design.md S5.5): design.md S5.5's review lenses for
// the gate key become Criteria via the existing gateCriteria, every choice
// shares gateRecordInvocationPrefix and differs only by --decision and
// --hand-off, and the off path re-enters through native status without
// deciding (gateStatusInvocationPrefix) -- the same shape
// newEditAuthorityConsent already established for its own sibling schema.
// A planning gate offers three exits, or two plus HandOffUnavailable when
// the artifact store keeps no files (store, RF-GAT-12); integration keeps its
// two. Unlike that sibling, Criteria depends on gateCriteria recognising the
// gate key, so this constructor validates its own output and returns an error
// rather than ever handing a malformed envelope to a caller: there is no
// human input left to sanity-check once Validate() has run.
func newGovernanceGateQuestion(change, workspaceRoot string, gate kickoff.GateState, artifactPaths ArtifactPaths, store ArtifactStore) (SDDGovernanceGateResult, error) {
	criteria := gateCriteria(gate)
	if len(criteria) == 0 {
		return SDDGovernanceGateResult{}, fmt.Errorf("no design.md S5.5 review criteria recognised for gate %q", gate.Key) // refusal:by-design world-action: this envelope is built and validated by the same package; the exit is a code fix, not a command
	}

	gateKey := string(gate.Key)
	cwd := pathquote.Quote(workspaceRoot)
	showInvocation := fmt.Sprintf("%s--cwd %s --change %s --gate %s", gateShowInvocationPrefix, cwd, change, gateKey)
	statusInvocation := fmt.Sprintf("%s--cwd %s --change %s", gateStatusInvocationPrefix, cwd, change)

	handOffUnavailable := ""
	if gateKey != string(kickoff.GateIntegration) {
		handOffUnavailable = handOffUnavailableFor(store)
	}
	answers, err := expectedGateAnswers(gateKey, handOffUnavailable)
	if err != nil {
		return SDDGovernanceGateResult{}, err
	}
	var gatePublication *GatePublication
	publicationUnavailable := ""
	if gateKey != string(kickoff.GateIntegration) && handOffUnavailable == "" {
		gatePublication, publicationUnavailable = resolveGatePublication(change, workspaceRoot)
	}
	headline, reason, value := gateQuestionNarrative(change, gateKey, handOffUnavailable, gatePublication)

	result := SDDGovernanceGateResult{
		Schema:                 SDDGovernanceGateSchema,
		Contract:               SDDGovernanceContractV1,
		Operation:              gateOperation,
		Action:                 gateActionRequired,
		Blocking:               true,
		Change:                 change,
		Gate:                   gateKey,
		Criteria:               criteria,
		Headline:               headline,
		Reason:                 reason,
		Value:                  value,
		Evidence:               gateEvidence(gate, artifactPaths),
		Choices:                gateQuestionChoices(cwd, change, gateKey, answers, gatePublication),
		HandOffUnavailable:     handOffUnavailable,
		Publication:            gatePublication,
		PublicationUnavailable: publicationUnavailable,
		OffPath: consentenvelope.OffPath{
			Note:    fmt.Sprintf("To inspect this gate without deciding yet, run '%s', then re-enter through '%s'.", showInvocation, statusInvocation),
			Command: statusInvocation,
		},
	}
	if err := result.Validate(); err != nil {
		return SDDGovernanceGateResult{}, fmt.Errorf("build governance gate question for %q: %w", gateKey, err)
	}
	return result, nil
}

// Governance is the per-status view of one change's sealed kickoff
// configuration, role roster and block-review gate ledger (design.md S4.3).
// Status carries a non-nil Governance exactly when the change has a sealed
// kickoff.yaml; an unsealed change costs nothing extra and stays byte
// identical to before INC-21.
//
// D-05 is narrowed here. It originally extended the continuous-mode
// absence to the whole block so continuous output stayed byte-identical to
// pre-INC-21, but RF-GAT-01 only forbids GATES under execution_style:
// continuous. A multi-role multirepo change sealed as continuous still needs
// its role roster projected, so a continuous seal now carries Kickoff and
// Roster with an empty Gates slice. Everything that consumes the gates
// (routing, blocked reasons, the gate question, the verify handoff
// dependency and the archive integration dependency) must go through
// governanceGated, never through "Governance != nil".
type Governance struct {
	Kickoff kickoff.Kickoff
	Gates   []kickoff.GateState
	Roster  GovernanceRoster
}

// GovernanceRoster is this slice's minimal roster view: which roles the
// sealed kickoff names, in the order it names them. Source is always
// "kickoff" here: D-06's multirole.ResolveRoster stratification (kickoff |
// design | fallback) is Phase 16's job, and a Governance value never exists
// without a sealed kickoff to source its roster from.
type GovernanceRoster struct {
	Source string
	Roles  []string
}

// governanceRosterSourceKickoff is the only GovernanceRoster.Source value
// this slice ever produces.
const governanceRosterSourceKickoff = "kickoff"

// governanceGated reports whether block-review gates apply to this
// governance view: it is non-nil AND its seal is not continuous. It is the
// single explicit execution-style check every gate consumer shares (D-05
// narrowed, RF-GAT-01), so a continuous change that merely projects its roster
// can never stop at, route to, or be blocked by a gate or by the handoff and
// integration preconditions that only exist because gates do.
func governanceGated(governance *Governance) bool {
	return governance != nil && governance.Kickoff.Config.ExecutionStyle != kickoff.ExecutionContinuous
}

// firstOpenGate returns the first gate in governance.Gates whose decision
// is not yet "approved" -- pending or genuinely rejected -- in the fixed
// evaluation order kickoff.EvaluateGates already returns them in (machine.go:
// spec -> design -> tasks -> role-apply:<role...> -> integration). Every
// governance-aware routing and reporting function in this package
// (resolveNextRecommended, artifactBlockedReasons,
// nonPhaseRoutingInstructions) shares this single lookup, so none of them
// can ever name a different gate than the others are reporting on.
func firstOpenGate(governance *Governance) (kickoff.GateState, bool) {
	if !governanceGated(governance) {
		return kickoff.GateState{}, false
	}
	for _, gate := range governance.Gates {
		if gate.Status != "approved" {
			return gate, true
		}
	}
	return kickoff.GateState{}, false
}

// loadGovernance reads the sealed kickoff and its gate ledger for
// changeRoot and evaluates the current state of every governed gate. It
// returns (nil, nil) when the change has no sealed kickoff.yaml: exactly
// kickoff.Load's own "not sealed yet" contract, forwarded unchanged. A
// corrupt kickoff.yaml or gates.yaml is a named error, never degraded to
// "no governance" (T-10).
//
// A continuous seal projects the roster with an empty Gates slice and
// performs no gate evaluation at all: no ledger read, no artifact digest
// (D-05 narrowed, see Governance). Consumers must still check
// governanceGated rather than rely on Gates being empty.
func loadGovernance(changeRoot string) (*Governance, error) {
	sealed, err := kickoff.Load(changeRoot)
	if err != nil {
		return nil, err
	}
	if sealed == nil {
		return nil, nil
	}

	roleNames := make([]string, 0, len(sealed.Config.Roles))
	for _, role := range sealed.Config.Roles {
		roleNames = append(roleNames, role.Role)
	}
	roster := GovernanceRoster{Source: governanceRosterSourceKickoff, Roles: roleNames}

	if sealed.Config.ExecutionStyle == kickoff.ExecutionContinuous {
		return &Governance{Kickoff: *sealed, Gates: []kickoff.GateState{}, Roster: roster}, nil
	}

	inputs, err := governanceInputs(changeRoot, *sealed)
	if err != nil {
		return nil, err
	}
	gates, err := kickoff.EvaluateGates(inputs)
	if err != nil {
		return nil, err
	}

	return &Governance{
		Kickoff: *sealed,
		Gates:   gates,
		Roster:  roster,
	}, nil
}

// governanceInputs reads the ledger, the artifact digests and the pending
// tasks of a sealed, gated change: the inputs kickoff.EvaluateGates judges.
// It is the single source both for this status and for `gate record`'s
// opening check (GateOpeningFor, prov:GAT:1), so the two never disagree.
func governanceInputs(changeRoot string, sealed kickoff.Kickoff) (kickoff.Inputs, error) {
	ledger, err := kickoff.LoadGates(changeRoot)
	if err != nil {
		return kickoff.Inputs{}, err
	}
	artifacts, rolePending, err := governanceArtifactInputs(changeRoot, sealed.Config.Roles)
	if err != nil {
		return kickoff.Inputs{}, err
	}
	roles := make([]multirole.RoleAssignment, 0, len(sealed.Config.Roles))
	for _, role := range sealed.Config.Roles {
		roles = append(roles, multirole.RoleAssignment{Role: role.Role, GatePolicy: role.GatePolicy})
	}
	return kickoff.Inputs{
		Execution:      sealed.Config.ExecutionStyle,
		Roles:          roles,
		Artifacts:      artifacts,
		RolePending:    rolePending,
		VerifyFound:    hasContent(filepath.Join(changeRoot, "verify-report.md")),
		VerifyRequired: sealed.IsISO(),
		Ledger:         ledger,
	}, nil
}

// governanceArtifactInputs gathers the digest and pending-task inputs
// kickoff.EvaluateGates needs: the shared "spec"/"design"/"tasks" digests
// (each set only once resolveArtifactPaths reports that artifact as
// present and non-empty -- an artifact that has not reached "done" yet
// stays absent from Artifacts, per Inputs' own contract), each role's own
// "tasks.<role>" digest, and each role's current pending-task count from
// its own tasks file.
func governanceArtifactInputs(changeRoot string, roles []kickoff.KickoffRole) (map[string]string, map[string]int, error) {
	artifactPaths, err := resolveArtifactPaths(changeRoot)
	if err != nil {
		return nil, nil, err
	}

	// A per-role change's shared "tasks" digest covers every role file, and only
	// once ALL of them exist: a subset is not the artifact the gate judges, and
	// internal/cli's gate-record digest applies the same all-or-nothing rule.
	// The set is computed once by TasksGateArtifactPaths (shared with gate record);
	// setGovernanceArtifactDigest applies the all-present-and-non-empty rule.
	tasksPaths := TasksGateArtifactPaths(changeRoot, roles)

	// D20: en un bug sin delta la compuerta `spec` juzga proposal.md, que lleva el
	// informe de bug y, en su caso, la marca de «sin impacto». Con delta juzga las
	// specs como siempre. internal/cli/sdd_gate_digest.go aplica el mismo criterio
	// para que `gate record` y este cálculo coincidan.
	specPaths := artifactPaths.Specs
	if bugDeclaredWithoutDelta(artifactPaths.Specs, artifactPaths.Proposal) {
		specPaths = artifactPaths.Proposal
	}

	artifacts := make(map[string]string, 3+len(roles))
	for _, entry := range []struct {
		key   string
		paths []string
	}{
		{key: "spec", paths: specPaths},
		{key: "design", paths: artifactPaths.Design},
		{key: "tasks", paths: tasksPaths},
	} {
		if err := setGovernanceArtifactDigest(entry.key, entry.paths, artifacts); err != nil {
			return nil, nil, err
		}
	}

	rolePending := make(map[string]int, len(roles))
	for _, role := range roles {
		roleTasksPath := filepath.Join(changeRoot, role.TasksFile)
		if hasContent(roleTasksPath) {
			roleKey := "tasks." + strings.ToLower(role.Role)
			if err := setGovernanceArtifactDigest(roleKey, []string{roleTasksPath}, artifacts); err != nil {
				return nil, nil, err
			}
		}
		progress, err := countTaskProgress(roleTasksPath)
		if err != nil {
			if os.IsNotExist(err) {
				// RolePending intentionally leaves this role untracked: a
				// role whose tasks file was never found is "unknown", never
				// "0 pending" (machine.go's own documented contract for
				// roleApplyGateOpen).
				continue
			}
			return nil, nil, err
		}
		rolePending[role.Role] = progress.Pending
	}
	return artifacts, rolePending, nil
}

// setGovernanceArtifactDigest sets artifacts[key] to paths' stable digest,
// but only when every one of paths already exists and is non-empty; an
// artifact that has not reached "done" yet is left absent from the map
// entirely, matching kickoff.Inputs.Artifacts' documented meaning.
func setGovernanceArtifactDigest(key string, paths []string, artifacts map[string]string) error {
	if len(paths) == 0 {
		return nil
	}
	for _, path := range paths {
		if !hasContent(path) {
			return nil
		}
	}
	digest, err := kickoff.ArtifactDigest(paths)
	if err != nil {
		return err
	}
	artifacts[key] = digest
	return nil
}

// archiveDependencyFromGovernance is D-13's rule: RF-ARC-01 forbids
// archiving a change before its "integration" gate is approved, no matter
// how favorable verify-report.md already is. It only ever NARROWS
// baseline, from ready to blocked, and only when governanceGated holds (a
// sealed, non-continuous kickoff): an unsealed or continuous-mode change
// keeps resolveDependencies' existing dependencies.Archive computation
// exactly as it was before this increment (D-13's own documented zero-cost
// boundary). It never upgrades an already-blocked baseline to ready: a
// change whose core artifacts or apply are not done is not archive-ready
// regardless of any integration evidence, so governance never needs to add
// a second, redundant reason for the same outcome.
func archiveDependencyFromGovernance(governance *Governance, changeName string, baseline DependencyState) (DependencyState, string) {
	if !governanceGated(governance) || baseline != DependencyReady {
		return baseline, ""
	}
	for _, gate := range governance.Gates {
		if gate.Key == kickoff.GateIntegration && gate.Status == "approved" {
			return DependencyReady, ""
		}
	}
	return DependencyBlocked, fmt.Sprintf(
		"El cambio %q no puede archivarse todavia: la compuerta \"integration\" no esta aprobada; ejecuta `axiom sdd gate record --gate integration --decision approved --evidence-kind pr_merged --commit <sha>` (o --evidence-kind deployment|attestation) para registrar la evidencia de integracion o despliegue (RF-ARC-01).",
		changeName,
	)
}

// lastRoleClosedForGovernance reuses kickoff.LastBlockingRoleClosed against the
// governance snapshot's own roster (with the gate policy of each role) and
// already-evaluated gate states, rather than re-deriving "every blocking
// role-apply gate approved" a second way (RF-RCL-03).
func lastRoleClosedForGovernance(governance *Governance) bool {
	return kickoff.LastBlockingRoleClosed(governanceRoleAssignments(governance), governance.Gates)
}
