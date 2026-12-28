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
// in file order, with their line, text and reason; File is left to the caller. The checkboxes come
// from multirole.ScanTaskLines, the single task analyzer the role barrier and the dashboard share
// (H-85), so every view counts a plan the same way.
func scanTaskPlan(content string) (TaskProgress, []DeferredTask) {
	var progress TaskProgress
	var deferred []DeferredTask
	for _, task := range multirole.ScanTaskLines(content) {
		progress.Total++
		switch {
		case task.Checked:
			progress.Completed++
		case task.Deferred():
			progress.Deferred++
			deferred = append(deferred, DeferredTask{Line: task.Line, Text: task.Text, Reason: task.DeferredReason, State: DeferredPending})
		default:
			progress.Pending++
		}
	}
	progress.AllComplete = progress.Total > 0 && progress.Pending == 0
	return progress, deferred
}

// decorateDeferredTasks lists the deferred tasks of the change's task files (H-42/H-45) with the
// state the integration gate gives them. A change resolved from Engram has no task files:
// resolveEngramStatus lists them from the tasks observation's text (H-87), and this decorator keeps
// that list. The change root tells where it was resolved from; the store does not, because a declared
// hybrid is reported as such also for a change that only exists in Engram (H-254).
func decorateDeferredTasks(status *Status) {
	if status.ChangeRoot != nil && strings.HasPrefix(*status.ChangeRoot, "engram:") {
		return
	}
	status.DeferredTasks = deferredTasksOf(roleTaskPlans(status.ArtifactPaths.Tasks), status.Governance)
}

// ChangeDeferredTasks proyecta las tareas con marcador y su estado sin resolver todo el status.
func ChangeDeferredTasks(changeRoot string) ([]DeferredTask, error) {
	paths, err := ChangeArtifactPaths(changeRoot)
	if err != nil || len(paths.Tasks) == 0 {
		return nil, err
	}
	governance, err := loadGovernance(changeRoot)
	if err != nil {
		return nil, err
	}
	return deferredTasksOf(roleTaskPlans(paths.Tasks), governance), nil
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
