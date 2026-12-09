package sddstatus

import (
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
)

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

// decorateDeferredTasks lists the deferred tasks of the change's task files (H-42/H-45) with the
// state the integration gate gives them. A store without task files (Engram) lists none: its count
// still reaches taskProgress.deferred.
func decorateDeferredTasks(status *Status) {
	status.DeferredTasks = deferredTasksOf(roleTaskPlans(status.ArtifactPaths.Tasks), status.Governance)
}

// deferredTasksOf lists the deferred tasks of the task plans, plan by plan and in file order, naming
// each one's tasks file. A task is pending until the integration gate is approved with deployment
// evidence (deploymentClosesDeferred), and closed afterwards. It returns nil when there is none, so
// the omitempty projection keeps a plan without deferred tasks byte-identical.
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
