package sddstatus

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// approveGatesForStatusTest anexa una aprobación por compuerta, como `gate record`.
func approveGatesForStatusTest(t *testing.T, changeRoot string, gates ...kickoff.GateKey) {
	t.Helper()
	for _, gate := range gates {
		if err := kickoff.AppendGate(changeRoot, kickoff.GateRecord{Gate: gate, Decision: kickoff.DecisionApproved, Actor: "maintainer"}); err != nil {
			t.Fatalf("AppendGate(%s): %v", gate, err)
		}
	}
}

// prov:GAT:1 (H-54, H-46): sin verify-report.md, un cambio no ISO con su rol aprobado ofrece la
// compuerta integration (await-gate, no resolve-blockers) y, aprobada, deja archive listo.
func TestResolveOpensIntegrationWithoutVerifyOnceTheRoleIsApproved(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	changeName := "integration-without-verify"
	changeRoot := seedReadyChange(t, root, changeName, "- [x] 1.1 Wire routes\n")
	sealFullstackKickoff(t, changeRoot, changeName, kickoff.ExecutionCheckpointed)
	approveGatesForStatusTest(t, changeRoot, kickoff.GateSpec, kickoff.GateDesign, kickoff.GateTasks, kickoff.RoleApplyGate("fullstack"))

	status, err := Resolve(ResolveOptions{CWD: root, ChangeName: changeName})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if status.NextRecommended != "await-gate" || status.GateQuestion == nil || status.GateQuestion.Gate != string(kickoff.GateIntegration) {
		t.Fatalf("nextRecommended = %q, gateQuestion = %+v: se esperaba la parada integration", status.NextRecommended, status.GateQuestion)
	}

	approveGatesForStatusTest(t, changeRoot, kickoff.GateIntegration)
	status, err = Resolve(ResolveOptions{CWD: root, ChangeName: changeName})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if status.Dependencies.Archive != DependencyReady || status.NextRecommended != "archive" {
		t.Fatalf("archive = %q, nextRecommended = %q: la aprobación de integration debe contar (blockedReasons %v)", status.Dependencies.Archive, status.NextRecommended, status.BlockedReasons)
	}
}
