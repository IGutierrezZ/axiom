package assets

import "testing"

// tareas-diferidas (H-42/H-45): pins de texto de la doctrina de la marca de tarea diferida. Diferir
// es marcar, nunca quitar la casilla; verify y archive la listan con su estado; el contrato de
// status nombra los campos.

func TestDeferredTaskDoctrine(t *testing.T) {
	requireContains(t, "sdd-tasks", MustRead("skills/sdd-tasks/SKILL.md"),
		"`[diferida: <motivo>]`",
		"never remove the checkbox",
		"`--evidence-kind deployment`",
	)
	requireContains(t, "sdd-apply", MustRead("skills/sdd-apply/SKILL.md"),
		"`[diferida: <motivo>]`",
		"leave it unchecked",
		"never remove its checkbox",
	)
	requireContains(t, "sdd-verify", MustRead("skills/sdd-verify/SKILL.md"),
		"`deferredTasks`",
	)
	requireContains(t, "sdd-verify report format", MustRead("skills/sdd-verify/references/report-format.md"),
		"deferred tasks",
	)
	requireContains(t, "sdd-archive", MustRead("skills/sdd-archive/SKILL.md"),
		"`deferredTasks`",
		"## Tareas Diferidas",
		"never as completed",
	)
	requireContains(t, "sdd-status-contract", MustRead("skills/_shared/sdd-status-contract.md"),
		"deferred: 0",
		"deferredTasks",
		"evidenceKind?",
		"`[diferida: <motivo>]`",
	)
}
