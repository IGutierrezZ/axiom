package sddstatus

// deferredTasksOf lists the deferred tasks of the task plans (H-42/H-45), plan by plan and in file
// order, naming each one's tasks file. Every task starts pending; nil when there is none, so the
// omitempty projection keeps a plan without deferred tasks byte-identical.
func deferredTasksOf(plans []planText) []DeferredTask {
	var deferred []DeferredTask
	for _, plan := range plans {
		_, tasks := scanTaskPlan(plan.text)
		for _, task := range tasks {
			task.File = plan.name
			deferred = append(deferred, task)
		}
	}
	return deferred
}
