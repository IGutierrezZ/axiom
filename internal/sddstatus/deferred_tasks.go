package sddstatus

import "github.com/IGutierrezZ/axiom/v4/internal/kickoff"

// deferredTasksOf lists the deferred tasks of the task plans (H-42/H-45), plan by plan and in file
// order, naming each one's tasks file. A task is pending until the integration gate is approved
// with deployment evidence (deploymentClosesDeferred), and closed afterwards. It returns nil when
// there is none, so the omitempty projection keeps a plan without deferred tasks byte-identical.
func deferredTasksOf(plans []planText, governance *Governance) []DeferredTask {
	state := DeferredPending
	if deploymentClosesDeferred(governance) {
		state = DeferredClosed
	}
	var deferred []DeferredTask
	for _, plan := range plans {
		_, tasks := scanTaskPlan(plan.text)
		for _, task := range tasks {
			task.File, task.State = plan.name, state
			deferred = append(deferred, task)
		}
	}
	return deferred
}

// deploymentClosesDeferred reports whether the integration gate is approved with deployment
// evidence: the deployment the deferred tasks were waiting for has happened.
func deploymentClosesDeferred(governance *Governance) bool {
	if governance == nil {
		return false
	}
	for _, gate := range governance.Gates {
		if gate.Key == kickoff.GateIntegration {
			return gate.Status == "approved" && gate.EvidenceKind == kickoff.EvidenceDeployment
		}
	}
	return false
}
