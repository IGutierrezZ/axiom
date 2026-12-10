package kickoff

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

// RF-GAT-35 (H-138): un roster sin ningún rol blocking no abre integration por la regla de los
// roles, aunque todos sus role-apply estén aprobados; solo verify-report.md la abre.
func TestEvaluateGatesIntegrationWithoutBlockingRolesNeedsTheVerify(t *testing.T) {
	for _, verify := range []bool{false, true} {
		in := Inputs{
			Execution: ExecutionCheckpointed,
			Roles: []multirole.RoleAssignment{
				{Role: "e2e", GatePolicy: multirole.PolicyDeferred},
				{Role: "docs", GatePolicy: multirole.PolicyOptional},
			},
			Artifacts:   map[string]string{"spec": "d1", "design": "d2", "tasks": "d3", "tasks.e2e": "d4", "tasks.docs": "d5"},
			RolePending: map[string]int{"e2e": 0, "docs": 0},
			VerifyFound: verify,
		}
		in.Ledger.Records = []GateRecord{
			{Gate: RoleApplyGate("e2e"), Decision: DecisionApproved},
			{Gate: RoleApplyGate("docs"), Decision: DecisionApproved},
		}
		states, err := EvaluateGates(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := hasGate(states, GateIntegration); got != verify {
			t.Fatalf("con verify=%v, integration abierta = %v (states %+v)", verify, got, states)
		}
	}
}
