package kickoff

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// integrationInputs es un cambio de un rol blocking terminado; approved dice si su role-apply está
// aprobado en el ledger.
func integrationInputs(approved bool) Inputs {
	in := Inputs{
		Execution:   ExecutionCheckpointed,
		Roles:       []multirole.RoleAssignment{{Role: "fullstack", GatePolicy: multirole.PolicyBlocking}},
		Artifacts:   map[string]string{"spec": "d1", "design": "d2", "tasks": "d3", "tasks.fullstack": "d3"},
		RolePending: map[string]int{"fullstack": 0},
	}
	if approved {
		in.Ledger.Records = []GateRecord{{Gate: RoleApplyGate("fullstack"), Decision: DecisionApproved}}
	}
	return in
}

func hasGate(states []GateState, key GateKey) bool {
	for _, state := range states {
		if state.Key == key {
			return true
		}
	}
	return false
}

// prov:GAT:1 (H-54): fuera de ISO, integration se abre sin verify-report.md en cuanto todos los
// roles blocking tienen su role-apply aprobado; en ISO sigue exigiendo el verify.
func TestEvaluateGatesIntegrationOpensWithoutVerifyOnceBlockingRolesClose(t *testing.T) {
	cases := []struct {
		name     string
		approved bool
		iso      bool
		verify   bool
		want     bool
	}{
		{"no ISO, rol aprobado, sin verify", true, false, false, true},
		{"no ISO, rol sin aprobar, sin verify", false, false, false, false},
		{"no ISO, rol sin aprobar, con verify", false, false, true, true},
		{"ISO, rol aprobado, sin verify", true, true, false, false},
		{"ISO, rol aprobado, con verify", true, true, true, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := integrationInputs(c.approved)
			in.VerifyRequired, in.VerifyFound = c.iso, c.verify
			states, err := EvaluateGates(in)
			if err != nil {
				t.Fatal(err)
			}
			if got := hasGate(states, GateIntegration); got != c.want {
				t.Fatalf("integration abierta = %v, se esperaba %v (states %+v)", got, c.want, states)
			}
		})
	}
}
