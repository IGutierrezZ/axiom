package kickoff

import (
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// maxChangeNameLength bounds a --change value to a plausible single path
// component. 300 characters, the adversarial vector task 8.1 names
// explicitly, sits comfortably above this bound.
const maxChangeNameLength = 255

// reservedWindowsNames is the closed set of device names Windows refuses as
// a file or directory name, regardless of extension (T-7).
var reservedWindowsNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// validateChangeName rejects a --change value that could escape
// openspec/changes/ once joined into a path, before any path is
// constructed (T-2, T-7). It is pure string validation over the raw flag
// value: it never touches the filesystem, and it is the single containment
// check ParseSealArgs, ParseGateRecordArgs, and ParseShowArgs all share, so
// a future flag never gets a second, driftable copy of the same rule
// (task 8.3).
func validateChangeName(name string) error {
	if name == "" {
		return fmt.Errorf("--change no puede estar vacio")
	}
	if len(name) > maxChangeNameLength {
		return fmt.Errorf("--change supera la longitud maxima de %d caracteres", maxChangeNameLength)
	}
	if strings.ContainsAny(name, "/\\:") {
		return fmt.Errorf("--change no puede contener separadores de ruta ni ':': %q", name)
	}
	if name == ".." || name == "." {
		return fmt.Errorf("--change no puede ser un segmento de navegacion: %q", name)
	}
	if filepath.IsAbs(name) {
		return fmt.Errorf("--change no puede ser una ruta absoluta: %q", name)
	}
	base := name
	if idx := strings.Index(name, "."); idx >= 0 {
		base = name[:idx]
	}
	// Windows strips trailing spaces from a file name before comparing it
	// against a reserved device name, so a bare first-dot split alone lets
	// "con " (trailing space, no extension) slip past this check even though
	// Windows treats it as the same reserved name as "con" (remediation,
	// post Phase 8: an independent validator found this gap).
	base = strings.TrimRight(base, " ")
	if reservedWindowsNames[strings.ToLower(base)] {
		return fmt.Errorf("--change no puede usar el nombre reservado de Windows %q", name)
	}
	return nil
}

// requireFlagValue returns args[i+1] as the value for a flag named name,
// and the index the caller's for-loop should resume from. It mirrors
// sddstatus.ParseCommandArgs' own --cwd handling (status.go:225): a missing
// value, or one that looks like another flag, is rejected before it is
// ever assigned.
func requireFlagValue(args []string, i int, name string) (string, int, error) {
	if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
		return "", i, fmt.Errorf("%s requiere un valor", name)
	}
	return args[i+1], i + 1, nil
}

// RoleFlag is one parsed --role <id>[:blocking|deferred|optional] value.
type RoleFlag struct {
	Role       string
	GatePolicy multirole.GatePolicy
}

// parseRoleFlag splits a --role value on its first ':' into a role
// identifier and an optional gate policy, defaulting to blocking when the
// policy segment is absent (design.md S5.7: "por defecto: fullstack:blocking"
// generalises to every --role value with no explicit policy).
func parseRoleFlag(value string) (RoleFlag, error) {
	role := value
	policy := multirole.PolicyBlocking
	if idx := strings.Index(value, ":"); idx >= 0 {
		role = value[:idx]
		policyValue := multirole.GatePolicy(value[idx+1:])
		if !validGatePolicies[policyValue] {
			return RoleFlag{}, fmt.Errorf("--role %q tiene una politica de compuerta desconocida %q", value, string(policyValue))
		}
		policy = policyValue
	}
	if role == "" {
		return RoleFlag{}, fmt.Errorf("--role %q no declara un identificador de rol", value)
	}
	return RoleFlag{Role: role, GatePolicy: policy}, nil
}

// SealArgs is the parsed, validated result of `axiom sdd kickoff seal`.
// Parsing is pure: it never touches the filesystem, and it never resolves
// --change against openspec/changes/ — that resolution belongs to the CLI
// adapter, which never uses it to create a new directory (task 8.2).
type SealArgs struct {
	CWD    string
	Change string
	Infer  bool

	FlowMode FlowMode

	ExecutionStyle       ExecutionStyle
	ExecutionStyleSource string // "explicit" | "session_pace" | "topology"
	// ExecutionStyleOverride is true when both --execution-style and
	// --from-session-pace were given: the explicit flag wins, and this
	// records that as a deliberate override rather than a silent one
	// (D-03).
	ExecutionStyleOverride bool

	// HandoffPolicy is the parsed --handoff-policy value.
	//
	// Deprecated: the flag is accepted, validated and ignored (RF-PRE-03);
	// ToKickoff never copies it, so a sealed kickoff always carries HandoffNone.
	HandoffPolicy    HandoffPolicy
	Roles            []RoleFlag
	DeploymentTarget string
	// DocsPublication es el valor de --docs-publication (RF-KOF-10): solo `auto`, solo con
	// continuous y nunca con --infer.
	DocsPublication DocsPublication
	// ExplainerHTML es el valor de --explainer-html: yes o no; nunca con --infer.
	ExplainerHTML ExplainerHTML
	// LegacyRef es el valor de --legacy-ref: el origen legado de un cambio convertido; también
	// con --infer, porque es un dato y no una decisión.
	LegacyRef string
	JSON      bool
}

// ParseSealArgs parses and validates `axiom sdd kickoff seal` arguments
// (design.md S5.7). With --infer, none of execution-style or role is
// required: InferKickoff derives both from the existing tree (RF-KOF-04,
// S8.1). --handoff-policy is deprecated and never required (RF-PRE-03).
func ParseSealArgs(args []string) (SealArgs, error) {
	parsed := SealArgs{FlowMode: FlowSDD}
	var executionStyleExplicit, sessionPaceGiven bool
	var sessionPaceValue string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			parsed.JSON = true
		case "--infer":
			parsed.Infer = true
		case "--cwd":
			value, next, err := requireFlagValue(args, i, "--cwd")
			if err != nil {
				return SealArgs{}, err
			}
			parsed.CWD = value
			i = next
		case "--change":
			value, next, err := requireFlagValue(args, i, "--change")
			if err != nil {
				return SealArgs{}, err
			}
			if err := validateChangeName(value); err != nil {
				return SealArgs{}, err
			}
			parsed.Change = value
			i = next
		case "--flow-mode":
			value, next, err := requireFlagValue(args, i, "--flow-mode")
			if err != nil {
				return SealArgs{}, err
			}
			mode := FlowMode(value)
			if !validFlowModes[mode] {
				return SealArgs{}, fmt.Errorf("--flow-mode desconocido %q", value)
			}
			parsed.FlowMode = mode
			i = next
		case "--execution-style":
			value, next, err := requireFlagValue(args, i, "--execution-style")
			if err != nil {
				return SealArgs{}, err
			}
			style := ExecutionStyle(value)
			if !validExecutionStyles[style] {
				return SealArgs{}, fmt.Errorf("--execution-style desconocido %q", value)
			}
			parsed.ExecutionStyle = style
			parsed.ExecutionStyleSource = "explicit"
			executionStyleExplicit = true
			i = next
		case "--from-session-pace":
			value, next, err := requireFlagValue(args, i, "--from-session-pace")
			if err != nil {
				return SealArgs{}, err
			}
			if value != "interactive" && value != "auto" {
				return SealArgs{}, fmt.Errorf("--from-session-pace desconocido %q; opciones: interactive, auto", value)
			}
			sessionPaceGiven = true
			sessionPaceValue = value
			i = next
		case "--handoff-policy":
			value, next, err := requireFlagValue(args, i, "--handoff-policy")
			if err != nil {
				return SealArgs{}, err
			}
			policy := HandoffPolicy(value)
			if !validHandoffPolicies[policy] {
				return SealArgs{}, fmt.Errorf("--handoff-policy desconocido %q", value)
			}
			parsed.HandoffPolicy = policy
			i = next
		case "--role":
			value, next, err := requireFlagValue(args, i, "--role")
			if err != nil {
				return SealArgs{}, err
			}
			roleFlag, err := parseRoleFlag(value)
			if err != nil {
				return SealArgs{}, err
			}
			parsed.Roles = append(parsed.Roles, roleFlag)
			i = next
		default:
			next, err := parseSealValueFlag(&parsed, args, i)
			if err != nil {
				return SealArgs{}, err
			}
			i = next
		}
	}

	if parsed.Change == "" {
		return SealArgs{}, fmt.Errorf("kickoff seal requiere --change")
	}

	if parsed.Infer {
		if parsed.DocsPublication != "" {
			return SealArgs{}, fmt.Errorf("--docs-publication no se puede combinar con --infer: la autorización de publicar nunca se infiere")
		}
		if parsed.ExplainerHTML != "" {
			return SealArgs{}, fmt.Errorf("--explainer-html no se puede combinar con --infer: la decisión del HTML explicativo nunca se infiere")
		}
		return parsed, nil
	}

	if sessionPaceGiven {
		derived := ExecutionCheckpointed
		if sessionPaceValue == "auto" {
			derived = ExecutionContinuous
		}
		if executionStyleExplicit {
			parsed.ExecutionStyleOverride = true
		} else {
			parsed.ExecutionStyle = derived
			parsed.ExecutionStyleSource = "session_pace"
		}
	}
	if parsed.DocsPublication != "" && parsed.ExecutionStyle != ExecutionContinuous {
		return SealArgs{}, fmt.Errorf("--docs-publication solo acompaña a --execution-style continuous")
	}
	if len(parsed.Roles) == 0 {
		parsed.Roles = []RoleFlag{{Role: "fullstack", GatePolicy: multirole.PolicyBlocking}}
	}
	// El estilo obligatorio (RF-PRE-01), la regla de continuous (RF-PRE-04,
	// RF-PRE-05) y las reglas de topología (RF-PRE-11) las aplica ApplyTopology,
	// que necesita la topología que gobierna el cambio.
	if parsed.DeploymentTarget == "" {
		parsed.DeploymentTarget = "local"
	}

	return parsed, nil
}

// ErrTopologyForbidsContinuous identifica el rechazo de continuous en la
// topología multirepo, que sella siempre checkpointed (RF-PRE-11).
var ErrTopologyForbidsContinuous = errors.New("la topología multirepo sella siempre checkpointed")

// ErrTopologyRequiresFullstack identifica el rechazo de un rol distinto de
// fullstack en la topología monorepo-embedded (RF-PRE-11, RF-PRE-02).
var ErrTopologyRequiresFullstack = errors.New("la topología monorepo-embedded solo admite el rol fullstack")

// ApplyTopology resuelve el estilo y valida el roster del sellado explícito
// para la topología que gobierna el cambio ("" sin axiom.yaml). Es pura. Orden:
// reglas de topología (con mensaje que nombra la topología), estilo obligatorio
// (RF-PRE-01) y, como red de seguridad, la regla de continuous (RF-PRE-04,
// RF-PRE-05). El sellado con --infer no pasa por aquí.
//
//   - multirepo: continuous (explícito o derivado de --from-session-pace auto)
//     se rechaza; sin estilo se deriva checkpointed con origen "topology".
//   - monorepo-embedded: cualquier rol distinto de fullstack se rechaza; la
//     política de compuerta de fullstack no se comprueba.
func (a *SealArgs) ApplyTopology(topology workspace.TopologyType) error {
	if err := a.checkSpecOnly(topology); err != nil {
		return err
	}
	switch topology {
	case workspace.TopologyMultirepo:
		if a.ExecutionStyle == ExecutionContinuous {
			origin := "--execution-style continuous"
			if a.ExecutionStyleSource == "session_pace" {
				origin = "--from-session-pace auto"
			}
			return fmt.Errorf("kickoff seal: la topología `multirepo` sella siempre `checkpointed`: %s no se admite (%w); quita la bandera o sella con `--execution-style checkpointed`",
				origin, ErrTopologyForbidsContinuous)
		}
		if a.ExecutionStyle == "" {
			a.ExecutionStyle = ExecutionCheckpointed
			a.ExecutionStyleSource = "topology"
		}
	case workspace.TopologyMonorepoEmbedded:
		var specialized []string
		for _, r := range a.Roles {
			if r.Role != "fullstack" {
				specialized = append(specialized, r.Role)
			}
		}
		if len(specialized) > 0 {
			received := make([]string, 0, len(a.Roles))
			for _, r := range a.Roles {
				received = append(received, r.Role)
			}
			sort.Strings(received)
			return fmt.Errorf("kickoff seal: la topología `monorepo-embedded` solo admite el rol `fullstack` (roles recibidos: %s): %w; quita las banderas `--role` para sellar con fullstack, o declara `workspace.topology: multirepo` en axiom.yaml si el trabajo necesita roles especializados",
				strings.Join(received, ", "), ErrTopologyRequiresFullstack)
		}
	}
	if a.ExecutionStyle == "" {
		return fmt.Errorf("kickoff seal requiere --execution-style o --from-session-pace (RF-PRE-01: no se asume un valor por defecto; solo la topología multirepo deriva checkpointed)")
	}
	roleNames := make([]string, 0, len(a.Roles))
	for _, r := range a.Roles {
		roleNames = append(roleNames, r.Role)
	}
	return checkContinuousRoster(a.ExecutionStyle, roleNames, a.ExecutionStyleSource == "session_pace")
}

// ToKickoff assembles the sealed document body an explicit (non --infer)
// `axiom sdd kickoff seal` invocation requests. Role file naming reuses
// defaultRoleArtifactFiles, the exact same convention InferKickoff's
// retro-seal already applies (types.go), so an explicit seal and an
// inferred one can never name a role's tasks/verify files differently.
// change is assigned separately from the parsed flags because ParseSealArgs
// never resolves it against the filesystem (task 8.2).
func (a SealArgs) ToKickoff(change string) Kickoff {
	roles := make([]KickoffRole, 0, len(a.Roles))
	for _, r := range a.Roles {
		tasksFile, verifyFile := defaultRoleArtifactFiles(r.Role)
		roles = append(roles, KickoffRole{
			Role:       r.Role,
			GatePolicy: r.GatePolicy,
			TasksFile:  tasksFile,
			VerifyFile: verifyFile,
		})
	}
	return Kickoff{
		Schema: KickoffSchemaV1,
		Change: change,
		// FallbackActor es el valor puro: el adaptador CLI lo sustituye por la identidad git
		// del operador cuando está completa (capacidad change-actor-identity).
		SealedBy: FallbackActor,
		Config: FlowConfig{
			FlowMode:             a.FlowMode,
			ExecutionStyle:       a.ExecutionStyle,
			ExecutionStyleSource: a.ExecutionStyleSource,
			HandoffPolicy:        HandoffNone, // compatibility value, never the deprecated flag (RF-PRE-03)
			Roles:                roles,
			DocsPublication:      a.DocsPublication,
			ExplainerHTML:        a.ExplainerHTML,
		},
		Lifecycle: Lifecycle{DeploymentTarget: a.DeploymentTarget, PostArchivePolicy: "bug_only"},
		LegacyRef: a.LegacyRef,
	}
}

// GateRecordArgs is the parsed, validated result of `axiom sdd gate
// record`. The four evidence-related fields (EvidenceKind, Commit, BaseRef,
// Evidence) are only ever populated together with a non-empty EvidenceKind
// (design.md S5.7); a gate approval that declares none of them behaves
// exactly as it did before Phase 21.
type GateRecordArgs struct {
	CWD      string
	Change   string
	Gate     GateKey
	Decision GateDecision
	Reason   string
	Actor    string
	JSON     bool
	// HandOff is exit 2 of a stop ("approve, push and stop", RF-GAT-07): the approval hands the
	// next phase to another person. It only goes with an approval, never with integration or
	// evidence, and --reason stays optional with it (RF-GAT-09).
	HandOff bool

	// EvidenceKind classifies the integration evidence this decision
	// attaches, when any. Commit feeds the local ancestry check for
	// EvidencePRMerged (the only kind Axiom can verify); BaseRef is the
	// branch it must be an ancestor of, left empty here when omitted (the CLI fills in the
	// project's resolved integration branch, design D-22);
	// Evidence is the free-text reference an operator supplies for
	// EvidenceDeployment/EvidenceAttestation, neither of which Axiom can
	// check locally (D-13, T-11).
	EvidenceKind EvidenceKind
	Commit       string
	BaseRef      string
	Evidence     string
}

// validateGateKey checks --gate against the closed vocabulary: the four
// fixed keys, or a role-apply:<rol> key with a non-empty role segment.
// Whether that role actually belongs to the sealed roster is a stateful
// check the CLI adapter makes after loading kickoff.yaml (Phase 10); this
// function only checks shape.
func validateGateKey(value string) (GateKey, error) {
	key := GateKey(value)
	if fixedGateKeys[key] {
		return key, nil
	}
	if strings.HasPrefix(value, roleApplyGatePrefix) {
		if strings.TrimPrefix(value, roleApplyGatePrefix) == "" {
			return "", fmt.Errorf("--gate %q no declara un nombre de rol tras %q", value, roleApplyGatePrefix)
		}
		return key, nil
	}
	return "", fmt.Errorf("--gate %q desconocido; opciones: spec, design, tasks, role-apply:<rol>, integration", value)
}

// ParseGateRecordArgs parses and validates `axiom sdd gate record`
// arguments (design.md S5.7).
func ParseGateRecordArgs(args []string) (GateRecordArgs, error) {
	var parsed GateRecordArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			parsed.JSON = true
		case "--hand-off":
			parsed.HandOff = true
		case "--cwd":
			value, next, err := requireFlagValue(args, i, "--cwd")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.CWD = value
			i = next
		case "--change":
			value, next, err := requireFlagValue(args, i, "--change")
			if err != nil {
				return GateRecordArgs{}, err
			}
			if err := validateChangeName(value); err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Change = value
			i = next
		case "--gate":
			value, next, err := requireFlagValue(args, i, "--gate")
			if err != nil {
				return GateRecordArgs{}, err
			}
			key, err := validateGateKey(value)
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Gate = key
			i = next
		case "--decision":
			value, next, err := requireFlagValue(args, i, "--decision")
			if err != nil {
				return GateRecordArgs{}, err
			}
			decision := GateDecision(value)
			if !validGateDecisions[decision] {
				return GateRecordArgs{}, fmt.Errorf("--decision desconocida %q; opciones: approved, rejected", value)
			}
			parsed.Decision = decision
			i = next
		case "--reason":
			value, next, err := requireFlagValue(args, i, "--reason")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Reason = value
			i = next
		case "--actor":
			value, next, err := requireFlagValue(args, i, "--actor")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Actor = value
			i = next
		case "--evidence-kind":
			value, next, err := requireFlagValue(args, i, "--evidence-kind")
			if err != nil {
				return GateRecordArgs{}, err
			}
			kind := EvidenceKind(value)
			if !validEvidenceKinds[kind] {
				return GateRecordArgs{}, fmt.Errorf("--evidence-kind desconocido %q; opciones: pr_merged, deployment, attestation", value)
			}
			parsed.EvidenceKind = kind
			i = next
		case "--commit":
			value, next, err := requireFlagValue(args, i, "--commit")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Commit = value
			i = next
		case "--base-ref":
			value, next, err := requireFlagValue(args, i, "--base-ref")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.BaseRef = value
			i = next
		case "--evidence":
			value, next, err := requireFlagValue(args, i, "--evidence")
			if err != nil {
				return GateRecordArgs{}, err
			}
			parsed.Evidence = value
			i = next
		default:
			return GateRecordArgs{}, fmt.Errorf("bandera desconocida %q para gate record", arg)
		}
	}

	if err := ValidateGateRecordArgs(parsed); err != nil {
		return GateRecordArgs{}, err
	}
	return parsed, nil
}

// ValidateGateRecordArgs is the shared typed validation of a `gate record` order: the same checks
// and messages the CLI applies after parsing its flags, so another caller (the dashboard) that
// builds a GateRecordArgs directly is refused exactly as the CLI would. It only checks shape and
// vocabulary; stateful checks (kickoff, roster, ledger) stay with the recorder.
func ValidateGateRecordArgs(parsed GateRecordArgs) error {
	if parsed.Change != "" {
		if err := validateChangeName(parsed.Change); err != nil {
			return err
		}
	}
	if parsed.Gate != "" {
		if _, err := validateGateKey(string(parsed.Gate)); err != nil {
			return err
		}
	}
	if parsed.Decision != "" && !validGateDecisions[parsed.Decision] {
		return fmt.Errorf("--decision desconocida %q; opciones: approved, rejected", string(parsed.Decision))
	}
	if parsed.EvidenceKind != "" && !validEvidenceKinds[parsed.EvidenceKind] {
		return fmt.Errorf("--evidence-kind desconocido %q; opciones: pr_merged, deployment, attestation", string(parsed.EvidenceKind))
	}

	if parsed.Change == "" {
		return fmt.Errorf("gate record requiere --change")
	}
	if parsed.Gate == "" {
		return fmt.Errorf("gate record requiere --gate")
	}
	if parsed.Decision == "" {
		return fmt.Errorf("gate record requiere --decision")
	}
	if parsed.HandOff {
		if err := validateHandOffShape(parsed); err != nil {
			return err
		}
	}
	if parsed.EvidenceKind != "" && parsed.Gate != GateIntegration {
		// La clase de evidencia solo la usa integration: en otra compuerta se guardaba sin efecto (H-155).
		return fmt.Errorf("la compuerta %s no admite `--evidence-kind`: la evidencia de fusión es solo de la compuerta integration y aquí se guardaría sin efecto; repite `axiom sdd gate record --change %s --gate %s --decision %s` sin `--evidence-kind`, `--evidence`, `--commit` ni `--base-ref`", parsed.Gate, parsed.Change, parsed.Gate, parsed.Decision)
	}
	if parsed.Decision == DecisionRejected && strings.TrimSpace(parsed.Reason) == "" {
		return fmt.Errorf("gate record --decision rejected requiere --reason (RF-GAT-06 exige registrar el motivo)")
	}
	if parsed.EvidenceKind == EvidenceAttestation && strings.TrimSpace(parsed.Evidence) == "" {
		// Axiom no comprueba una atestación (VerifyIntegrationEvidence): sin texto no queda evidencia (H-57).
		return fmt.Errorf("gate record --evidence-kind attestation requiere --evidence \"<texto>\" con lo que se comprobó: Axiom no puede verificar una atestación y el texto es la única evidencia que queda registrada")
	}
	if parsed.EvidenceKind == EvidenceDeployment && strings.TrimSpace(parsed.Evidence) == "" {
		// Tampoco un despliegue se comprueba, y su aprobación cierra las tareas diferidas (H-81).
		return fmt.Errorf("gate record --evidence-kind deployment requiere --evidence \"<entorno o URL>\" con el despliegue comprobado: Axiom no puede verificar un despliegue, el texto es la única evidencia que queda registrada y esta aprobación cierra las tareas diferidas")
	}
	if parsed.Commit != "" && parsed.EvidenceKind != EvidencePRMerged {
		// Solo pr_merged lee --commit (cli.evidenceRefFromArgs): con otra clase el SHA se perdía
		// sin aviso (H-102). Se rechaza, como --commit-review fuera de su compuerta.
		return fmt.Errorf("`--commit` solo acompaña a `--evidence-kind pr_merged`, la única evidencia que comprueba un commit, y %s se perdería sin registrarse; repite `axiom sdd gate record` sin `--commit` y nombra los commits en `--evidence`, o usa `--evidence-kind pr_merged --commit <sha>`", evidenceKindPhrase(parsed.EvidenceKind))
	}
	if strings.TrimSpace(parsed.BaseRef) != "" && parsed.EvidenceKind != EvidencePRMerged {
		// --base-ref es la rama contra la que se comprueba el commit de pr_merged: con otra clase se
		// guardaba en evidence_base_ref sin significado, y sin clase se perdía (H-114).
		return fmt.Errorf("`--base-ref` solo acompaña a `--evidence-kind pr_merged`: es la rama contra la que se comprueba su commit, y %s no significaría nada; repite `axiom sdd gate record` sin `--base-ref`", evidenceKindPhrase(parsed.EvidenceKind))
	}
	if strings.TrimSpace(parsed.Evidence) != "" && parsed.EvidenceKind == EvidencePRMerged {
		// pr_merged registra el commit (cli.evidenceRefFromArgs): el texto se perdía sin aviso (H-113).
		return fmt.Errorf("`--evidence` no acompaña a `--evidence-kind pr_merged`: su referencia es el commit de `--commit` y el texto se perdería sin registrarse; repite `axiom sdd gate record` sin `--evidence`, o usa `--evidence-kind attestation --evidence \"<texto>\"` si lo que acreditas es una comprobación")
	}
	if strings.TrimSpace(parsed.Evidence) != "" && parsed.EvidenceKind == "" {
		// Sin clase no se registra ninguna evidencia: el texto se perdía sin aviso (H-113).
		return fmt.Errorf("`--evidence` solo acompaña a `--evidence-kind deployment` o `attestation`, y sin `--evidence-kind` se perdería sin registrarse; repite `axiom sdd gate record` sin `--evidence`, o añade `--evidence-kind deployment|attestation`")
	}
	if parsed.EvidenceKind == EvidencePRMerged {
		if strings.TrimSpace(parsed.Commit) == "" {
			return fmt.Errorf("gate record --evidence-kind pr_merged requiere --commit")
		}
		// Sin --base-ref el campo queda vacío: la rama de integración depende del repositorio y la
		// completa quien lo conoce (design D-22; cli.completeGateBaseRef).
	}
	return nil
}

// evidenceKindPhrase nombra la clase de evidencia de una orden en los rechazos de una bandera que
// esa clase no registra.
func evidenceKindPhrase(kind EvidenceKind) string {
	if kind == "" {
		return "sin `--evidence-kind`"
	}
	return fmt.Sprintf("con `--evidence-kind %s`", kind)
}

// validateHandOffShape is the pure, shape-only validation of --hand-off (DD-01): it runs before
// anything touches the disk. Every refusal names the executable way out, so the caller can
// repeat the order without guessing. Whether the change is checkpointed, the store has files
// or the gate is still open are stateful checks the CLI adapter makes afterwards.
func validateHandOffShape(parsed GateRecordArgs) error {
	if parsed.Decision != DecisionApproved {
		return fmt.Errorf("`--hand-off` solo acompaña a `--decision approved`; para iterar usa `axiom sdd gate record --change %s --gate %s --decision rejected --reason <motivo>` sin `--hand-off`", parsed.Change, parsed.Gate)
	}
	if parsed.Gate == GateIntegration {
		return fmt.Errorf("`--hand-off` no está disponible para la compuerta integration: su aprobación lleva evidencia y cierra el cambio; usa `axiom sdd gate record --change %s --gate integration --decision approved --evidence-kind <pr_merged|deployment|attestation>` sin `--hand-off`", parsed.Change)
	}
	if parsed.EvidenceKind != "" {
		return fmt.Errorf("`--hand-off` no admite `--evidence-kind`: la evidencia de fusión es solo de la compuerta integration; repite `axiom sdd gate record --change %s --gate %s --decision approved --hand-off` sin evidencia", parsed.Change, parsed.Gate)
	}
	return nil
}

// ShowArgs is the parsed, validated result shared by `axiom sdd kickoff
// show` and `axiom sdd gate show`: both only ever need to locate a change
// and pick an output format.
type ShowArgs struct {
	CWD    string
	Change string
	JSON   bool
}

// ParseShowArgs parses and validates a `show` subcommand's arguments.
func ParseShowArgs(args []string) (ShowArgs, error) {
	var parsed ShowArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--json":
			parsed.JSON = true
		case "--cwd":
			value, next, err := requireFlagValue(args, i, "--cwd")
			if err != nil {
				return ShowArgs{}, err
			}
			parsed.CWD = value
			i = next
		case "--change":
			value, next, err := requireFlagValue(args, i, "--change")
			if err != nil {
				return ShowArgs{}, err
			}
			if err := validateChangeName(value); err != nil {
				return ShowArgs{}, err
			}
			parsed.Change = value
			i = next
		default:
			return ShowArgs{}, fmt.Errorf("bandera desconocida %q para show", arg)
		}
	}
	if parsed.Change == "" {
		return ShowArgs{}, fmt.Errorf("show requiere --change")
	}
	return parsed, nil
}

// ErrSpecOnlyRoster identifica el rechazo de un roster con el rol reservado `spec-only`
// combinado con otro rol o fuera de la topología multirepo (H-20).
var ErrSpecOnlyRoster = errors.New("el rol spec-only solo se sella como único rol y en multirepo")

// checkSpecOnly aplica la regla del rol reservado `spec-only`: único rol del roster y solo en
// multirepo, donde el repositorio de specs se trabaja in situ y el cambio no toca código. En
// monorepo-embedded el repositorio de specs es el de código, y la regla de topología ya
// admite solo `fullstack`.
func (a *SealArgs) checkSpecOnly(topology workspace.TopologyType) error {
	specOnly := false
	for _, r := range a.Roles {
		if strings.EqualFold(r.Role, multirole.RoleSpecOnly) {
			specOnly = true
		}
	}
	if !specOnly {
		return nil
	}
	if len(a.Roles) > 1 {
		return fmt.Errorf("kickoff seal: `spec-only` debe ser el único rol del cambio (%w); quita las demás banderas `--role` o sella sin `spec-only` si el cambio toca código", ErrSpecOnlyRoster)
	}
	if topology == workspace.TopologyMonorepoEmbedded {
		return nil
	}
	if topology != workspace.TopologyMultirepo {
		return fmt.Errorf("kickoff seal: `spec-only` solo se admite en la topología `multirepo` (%w); sin repositorios de código separados, sella con `fullstack`", ErrSpecOnlyRoster)
	}
	return nil
}

// parseSealValueFlag analiza en args[i] una bandera de valor de `seal` sin regla de
// combinación propia en el bucle (publicación, HTML explicativo, origen legado y destino de
// despliegue) y devuelve el índice del valor consumido; cualquier otra es desconocida.
func parseSealValueFlag(parsed *SealArgs, args []string, i int) (int, error) {
	arg := args[i]
	switch arg {
	case "--docs-publication", "--explainer-html", "--legacy-ref", "--deployment-target":
	default:
		return i, fmt.Errorf("bandera desconocida %q para kickoff seal", arg)
	}
	value, next, err := requireFlagValue(args, i, arg)
	if err != nil {
		return i, err
	}
	switch arg {
	case "--docs-publication":
		if !validDocsPublications[DocsPublication(value)] {
			return i, fmt.Errorf("--docs-publication desconocido %q; opciones: auto", value)
		}
		parsed.DocsPublication = DocsPublication(value)
	case "--explainer-html":
		if !validExplainerHTMLs[ExplainerHTML(value)] {
			return i, fmt.Errorf("--explainer-html desconocido %q; opciones: yes, no", value)
		}
		parsed.ExplainerHTML = ExplainerHTML(value)
	case "--legacy-ref":
		if strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n") {
			return i, fmt.Errorf("--legacy-ref %q no es válido: indica una referencia de una sola línea al original legado, por ejemplo `--legacy-ref legacy:US-1234`", value)
		}
		parsed.LegacyRef = strings.TrimSpace(value)
	case "--deployment-target":
		if !validDeploymentTargets[value] {
			return i, fmt.Errorf("--deployment-target desconocido %q", value)
		}
		parsed.DeploymentTarget = value
	}
	return next, nil
}
