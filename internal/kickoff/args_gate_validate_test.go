package kickoff

import "testing"

// TestValidateGateRecordArgs fija que la validación tipada compartida rechaza con el mismo
// mensaje que la CLI (prov:GAT:1).
func TestValidateGateRecordArgs(t *testing.T) {
	ok := GateRecordArgs{Change: "inc-99-example", Gate: GateSpec, Decision: DecisionApproved}
	with := func(mutate func(*GateRecordArgs)) GateRecordArgs {
		a := ok
		mutate(&a)
		return a
	}
	tests := []struct {
		name string
		args GateRecordArgs
		want string // vacío: sin error
	}{
		{"válida", ok, ""},
		{"sin change", with(func(a *GateRecordArgs) { a.Change = "" }), "gate record requiere --change"},
		{"sin gate", with(func(a *GateRecordArgs) { a.Gate = "" }), "gate record requiere --gate"},
		{"sin decision", with(func(a *GateRecordArgs) { a.Decision = "" }), "gate record requiere --decision"},
		{"gate desconocida", with(func(a *GateRecordArgs) { a.Gate = "foo" }), `--gate "foo" desconocido; opciones: spec, design, tasks, role-apply:<rol>, integration`},
		{"role-apply sin rol", with(func(a *GateRecordArgs) { a.Gate = "role-apply:" }), `--gate "role-apply:" no declara un nombre de rol tras "role-apply:"`},
		{"decision desconocida", with(func(a *GateRecordArgs) { a.Decision = "maybe" }), `--decision desconocida "maybe"; opciones: approved, rejected`},
		{"evidencia desconocida", with(func(a *GateRecordArgs) { a.EvidenceKind = "x" }), `--evidence-kind desconocido "x"; opciones: pr_merged, deployment, attestation`},
		{"rejected sin motivo", with(func(a *GateRecordArgs) { a.Decision = DecisionRejected }), "gate record --decision rejected requiere --reason (RF-GAT-06 exige registrar el motivo)"},
		{"rejected con motivo", with(func(a *GateRecordArgs) { a.Decision = DecisionRejected; a.Reason = "falta" }), ""},
		{"pr_merged sin commit", with(func(a *GateRecordArgs) { a.Gate = GateIntegration; a.EvidenceKind = EvidencePRMerged }), "gate record --evidence-kind pr_merged requiere --commit"},
		{"pr_merged con commit", with(func(a *GateRecordArgs) { a.Gate = GateIntegration; a.EvidenceKind = EvidencePRMerged; a.Commit = "abc" }), ""},
		{"attestation sin evidencia", with(func(a *GateRecordArgs) { a.Gate = GateIntegration; a.EvidenceKind = EvidenceAttestation }), attestationNeedsEvidence},
		{"attestation con evidencia en blanco", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceAttestation
			a.Evidence = "  "
		}), attestationNeedsEvidence},
		{"attestation con evidencia", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceAttestation
			a.Evidence = "probado a mano en preproducción"
		}), ""},
		// H-81: deployment cierra las tareas diferidas; sin texto no quedaría rastro del entorno.
		{"deployment sin evidencia", with(func(a *GateRecordArgs) { a.Gate = GateIntegration; a.EvidenceKind = EvidenceDeployment }), deploymentNeedsEvidence},
		{"deployment con evidencia en blanco", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceDeployment
			a.Evidence = " \t"
		}), deploymentNeedsEvidence},
		{"deployment con evidencia", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceDeployment
			a.Evidence = "https://deploys.example/42"
		}), ""},
		// H-102: --commit solo lo usa pr_merged; con otra clase (o sin clase) el SHA se perdía.
		{"commit con attestation", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceAttestation
			a.Evidence = "merges locales"
			a.Commit = "abc"
		}), commitOnlyWithPRMerged("attestation")},
		{"commit con deployment", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceDeployment
			a.Evidence = "pre"
			a.Commit = "abc"
		}), commitOnlyWithPRMerged("deployment")},
		{"commit sin clase", with(func(a *GateRecordArgs) { a.Commit = "abc" }), commitOnlyWithPRMerged("")},
		// H-114: --base-ref solo lo usa pr_merged; con otra clase se guardaba sin significado.
		{"base-ref con pr_merged", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidencePRMerged
			a.Commit = "abc"
			a.BaseRef = "develop"
		}), ""},
		{"base-ref con deployment", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceDeployment
			a.Evidence = "pre"
			a.BaseRef = "main"
		}), baseRefOnlyWithPRMerged("deployment")},
		{"base-ref con attestation", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidenceAttestation
			a.Evidence = "merges locales"
			a.BaseRef = "main"
		}), baseRefOnlyWithPRMerged("attestation")},
		{"base-ref sin clase", with(func(a *GateRecordArgs) { a.BaseRef = "main" }), baseRefOnlyWithPRMerged("")},
		// H-113: pr_merged registra el commit; el texto de --evidence se perdía.
		{"evidence con pr_merged", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidencePRMerged
			a.Commit = "abc"
			a.Evidence = "PR 12"
		}), evidenceNotWithPRMerged},
		{"evidence en blanco con pr_merged", with(func(a *GateRecordArgs) {
			a.Gate = GateIntegration
			a.EvidenceKind = EvidencePRMerged
			a.Commit = "abc"
			a.Evidence = "  "
		}), ""},
		{"evidence sin clase", with(func(a *GateRecordArgs) { a.Evidence = "PR 12" }), evidenceWithoutKind},
		// H-155: la clase de evidencia solo la usa integration.
		{"evidencia fuera de integration", with(func(a *GateRecordArgs) {
			a.Gate = RoleApplyGate("backend")
			a.EvidenceKind = EvidenceAttestation
			a.Evidence = "validado a mano"
		}), "la compuerta role-apply:backend no admite `--evidence-kind`: la evidencia de fusión es solo de la compuerta integration y aquí se guardaría sin efecto; repite `axiom sdd gate record --change inc-99-example --gate role-apply:backend --decision approved` sin `--evidence-kind`, `--evidence`, `--commit` ni `--base-ref`"},
		{"pr_merged en spec", with(func(a *GateRecordArgs) { a.EvidenceKind = EvidencePRMerged; a.Commit = "abc" }), "la compuerta spec no admite `--evidence-kind`: la evidencia de fusión es solo de la compuerta integration y aquí se guardaría sin efecto; repite `axiom sdd gate record --change inc-99-example --gate spec --decision approved` sin `--evidence-kind`, `--evidence`, `--commit` ni `--base-ref`"},
		{"hand-off con rejected", with(func(a *GateRecordArgs) { a.HandOff = true; a.Decision = DecisionRejected; a.Reason = "x" }), "`--hand-off` solo acompaña a `--decision approved`; para iterar usa `axiom sdd gate record --change inc-99-example --gate spec --decision rejected --reason <motivo>` sin `--hand-off`"},
		{"hand-off en integration", with(func(a *GateRecordArgs) { a.HandOff = true; a.Gate = GateIntegration }), ""},
		{"hand-off válido", with(func(a *GateRecordArgs) { a.HandOff = true }), ""},
		{"change con barra", with(func(a *GateRecordArgs) { a.Change = "a/b" }), "?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGateRecordArgs(tt.args)
			switch {
			case tt.want == "" && tt.name != "hand-off en integration":
				if err != nil {
					t.Fatalf("error = %v, se esperaba nil", err)
				}
			case tt.want == "?" || tt.name == "hand-off en integration":
				if err == nil {
					t.Fatal("se esperaba un rechazo")
				}
			default:
				if err == nil || err.Error() != tt.want {
					t.Fatalf("error = %v, want %q", err, tt.want)
				}
			}
		})
	}
}

// attestationNeedsEvidence es el rechazo de una atestación sin texto (H-57): Axiom no la puede
// comprobar, así que el texto es lo único que queda registrado como evidencia.
func commitOnlyWithPRMerged(kind string) string {
	got := "sin `--evidence-kind`"
	if kind != "" {
		got = "con `--evidence-kind " + kind + "`"
	}
	return "`--commit` solo acompaña a `--evidence-kind pr_merged`, la única evidencia que comprueba un commit, y " + got + " se perdería sin registrarse; repite `axiom sdd gate record` sin `--commit` y nombra los commits en `--evidence`, o usa `--evidence-kind pr_merged --commit <sha>`"
}

func baseRefOnlyWithPRMerged(kind string) string {
	got := "sin `--evidence-kind`"
	if kind != "" {
		got = "con `--evidence-kind " + kind + "`"
	}
	return "`--base-ref` solo acompaña a `--evidence-kind pr_merged`: es la rama contra la que se comprueba su commit, y " + got + " no significaría nada; repite `axiom sdd gate record` sin `--base-ref`"
}

const evidenceNotWithPRMerged = "`--evidence` no acompaña a `--evidence-kind pr_merged`: su referencia es el commit de `--commit` y el texto se perdería sin registrarse; repite `axiom sdd gate record` sin `--evidence`, o usa `--evidence-kind attestation --evidence \"<texto>\"` si lo que acreditas es una comprobación"

const evidenceWithoutKind = "`--evidence` solo acompaña a `--evidence-kind deployment` o `attestation`, y sin `--evidence-kind` se perdería sin registrarse; repite `axiom sdd gate record` sin `--evidence`, o añade `--evidence-kind deployment|attestation`"

const deploymentNeedsEvidence = "gate record --evidence-kind deployment requiere --evidence \"<entorno o URL>\" con el despliegue comprobado: Axiom no puede verificar un despliegue, el texto es la única evidencia que queda registrada y esta aprobación cierra las tareas diferidas"

const attestationNeedsEvidence = "gate record --evidence-kind attestation requiere --evidence \"<texto>\" con lo que se comprobó: Axiom no puede verificar una atestación y el texto es la única evidencia que queda registrada"
