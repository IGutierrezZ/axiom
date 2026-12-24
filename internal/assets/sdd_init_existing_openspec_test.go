package assets

import (
	"strings"
	"testing"
)

// H-223: en un multirepo migrado, `openspec/` ya existe con specs y cambios archivados. La
// skill sdd-init decía «ask before updating it» y «Create/update openspec bootstrap files»,
// y el subagente pedía autorización para «actualizar los ficheros bootstrap», una frase que
// parece tocar los cambios archivados. La skill debe nombrar lo que escribe y declarar que
// nunca toca specs ni changes.
func TestSDDInitNeverTouchesSpecsOrChanges(t *testing.T) {
	skill := MustRead("skills/sdd-init/SKILL.md")

	requireContains(t, "sdd-init/SKILL.md", skill,
		"never ask to \"update bootstrap files\"",
		"`sdd-init` never modifies specs or changes",
		"`openspec/specs/**` or `openspec/changes/**`",
		"including archived changes",
		"Ask before writing only when `openspec/config.yaml` already exists and its content would change.",
		"Create `openspec/config.yaml` and the missing empty skeleton directories; never touch `openspec/specs/**` or `openspec/changes/**`.",
	)

	for _, old := range []string{
		"ask before updating it",
		"Create/update openspec bootstrap files",
	} {
		if strings.Contains(skill, old) {
			t.Errorf("sdd-init/SKILL.md still contains the ambiguous wording %q", old)
		}
	}

	requireContains(t, "sdd-init/references/init-details.md", MustRead("skills/sdd-init/references/init-details.md"),
		"`sdd-init` never modifies specs or changes",
	)
}

// H-260: la regla de preguntar vivía solo en la skill, que lee un subagente sin forma de
// preguntar, y el orquestador le autorizaba el cambio al delegar. Quien aprueba es la persona:
// el subagente propone y el orquestador presenta, pregunta y relanza con la respuesta.
func TestSDDInitAsksThePersonBeforeChangingConfig(t *testing.T) {
	requireContains(t, "sdd-init/SKILL.md", MustRead("skills/sdd-init/SKILL.md"),
		"Only the person can approve that change: the launch prompt of the orchestrator is never the approval",
		"Write nothing, neither files nor Engram. Return `status: blocked` with each key, its current value and the proposed one.",
		"Leave `openspec/config.yaml` as it is, write the remaining copies",
		"resolve its Decision Gate before any write",
	)
	for _, command := range []string{"claude/commands/sdd-init.md", "opencode/commands/sdd-init.md"} {
		requireContains(t, command, MustRead(command),
			"An existing `openspec/config.yaml` changes only with the person's approval of that exact change.",
			"never authorize it yourself",
			"present it in full, ask the person and STOP; then relaunch quoting the answer.",
		)
	}
	for _, agent := range []string{
		"claude/agents/sdd-init.md", "copilot/agents/sdd-init.agent.md", "cursor/agents/sdd-init.md", "kiro/agents/sdd-init.md",
	} {
		requireContains(t, agent, MustRead(agent),
			"write nothing and return `blocked` with the proposed change, unless the launch prompt quotes the person's answer to it",
		)
	}
}

// H-261: con hybrid, una sola copia de las capacidades de prueba no basta.
func TestSDDInitPersistsTestingCapabilitiesInBothCopies(t *testing.T) {
	skill := MustRead("skills/sdd-init/SKILL.md")
	requireContains(t, "sdd-init/SKILL.md", skill,
		"and BOTH in `hybrid` mode",
		"A missing copy is a pending write even when the other one is complete",
		"(a missing `testing:` section included)",
	)
	if strings.Contains(skill, "`sdd/{project}/testing-capabilities` or `openspec/config.yaml`") {
		t.Error("sdd-init/SKILL.md still accepts a single copy of the testing capabilities")
	}
}
