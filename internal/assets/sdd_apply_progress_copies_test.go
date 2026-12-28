package assets

import (
	"strings"
	"testing"
)

// H-263: tras un ciclo `/sdd-new`, el progreso de `sdd-apply` solo estaba en Engram. La skill,
// que siguen todos los agentes, nombra los dos destinos y relee cada copia, en sus dos niveles
// de modelo.
func TestSDDApplySkillSavesProgressInEveryCopy(t *testing.T) {
	const path = "skills/sdd-apply/SKILL.md"
	content := MustRead(path)
	capable := extractModelSectionForTest(content, "capable")
	small := extractModelSectionForTest(content, "small")
	if capable == content || small == content {
		t.Fatalf("%s: faltan los marcadores de los niveles de modelo", path)
	}
	requireContains(t, path+" (capable)", capable,
		"`mem_save` the cumulative `apply-progress` under `sdd/{change-name}/apply-progress`",
		"write the cumulative `apply-progress` to `openspec/changes/{change-name}/apply-progress.md`",
		"A single copy of `apply-progress` is an incomplete save.",
		"and BOTH, with the same content, with `hybrid`. With `none`, write neither",
		"one per change, also with several roles",
		"Read back each copy you wrote. If one fails, keep the other, name the pending copy in `risks`, and continue",
	)
	requireContains(t, path+" (small)", small,
		"`mem_save` the cumulative `apply-progress` under `sdd/{change-name}/apply-progress`",
		"write the cumulative `apply-progress` to `openspec/changes/{change-name}/apply-progress.md`",
		"`hybrid`: both, for `tasks` and for `apply-progress`",
		"`none`: write nothing and return the progress inline",
		"Read back each `apply-progress` copy too; if one fails, keep the other",
	)
	requireContains(t, "sdd-apply/strict-tdd.md", MustRead("skills/sdd-apply/strict-tdd.md"),
		"and so MUST the cumulative `apply-progress`, in every copy the reported store keeps",
	)
}

// H-263: el progreso anterior se buscaba solo con `mem_search`. Sin Engram, una segunda tanda
// no veía el fichero y perdía las tareas de la primera.
func TestSDDApplySkillResumesFromAnyCopy(t *testing.T) {
	const path = "skills/sdd-apply/SKILL.md"
	content := MustRead(path)
	requireContains(t, path+" (capable)", extractModelSectionForTest(content, "capable"),
		"`openspec` or `hybrid`: the file at `artifactPaths.applyProgress`",
		"`engram` or `hybrid`: `mem_search(query: \"sdd/{change-name}/apply-progress\", project: \"{project}\")`",
		"the other one is valid, and Step 6 completes the missing one",
		"An empty or failed Engram search never means there is no progress while the file exists",
		"MERGE: include all previously completed tasks PLUS your newly completed tasks",
	)
	requireContains(t, path+" (small)", extractModelSectionForTest(content, "small"),
		"the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`",
		"In `hybrid` one copy is enough to resume",
	)
	if strings.Contains(content, "read it via mem_search + mem_get_observation and MERGE") {
		t.Errorf("%s: todavía lee el progreso anterior solo de Engram", path)
	}
}

// Los agentes y los comandos resumen la skill: no pueden pedir una sola copia.
func TestSDDApplyAgentsAndCommandsUseEveryProgressCopy(t *testing.T) {
	for _, agent := range []string{
		"claude/agents/sdd-apply.md", "copilot/agents/sdd-apply.agent.md", "cursor/agents/sdd-apply.md", "kiro/agents/sdd-apply.md",
	} {
		content := MustRead(agent)
		requireContains(t, agent, content,
			"read the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`",
			"in `hybrid` one copy is enough when the other is missing",
			"the file with `openspec`, the Engram observation with `engram`, BOTH with `hybrid`, and neither with `none`.",
			"File: `openspec/changes/{change-name}/apply-progress.md`.",
			"topic_key: `\"sdd/{change-name}/apply-progress\"`",
			"Read back each copy. If one fails, keep the other, name the pending copy in `risks`, and continue",
		)
		if strings.Contains(content, "## Engram Save (mandatory)") {
			t.Errorf("%s: todavía pide guardar el progreso solo en Engram", agent)
		}
	}
	requireContains(t, "claude/commands/sdd-apply.md", MustRead("claude/commands/sdd-apply.md"),
		"the file at `artifactPaths.applyProgress` and the topic key `sdd/{change-name}/apply-progress`",
		"save the cumulative progress report as `openspec/changes/{change-name}/apply-progress.md`",
	)
	requireContains(t, "opencode/commands/sdd-apply.md", MustRead("opencode/commands/sdd-apply.md"),
		"the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`",
		"save the cumulative apply-progress in every copy the reported store keeps, BOTH with `hybrid`",
	)
}

// Las convenciones compartidas nombran el fichero y recogen la única excepción a no sustituir
// la copia de un almacén por la de otro.
func TestSharedConventionsDescribeBothProgressCopies(t *testing.T) {
	requireContains(t, "openspec-convention.md", MustRead("skills/_shared/openspec-convention.md"),
		"├── apply-progress.md <- from sdd-apply",
		"| sdd-apply | Creates, then merges every batch",
		"Progress:   openspec/changes/{change-name}/apply-progress.md",
	)
	requireContains(t, "persistence-contract.md", MustRead("skills/_shared/persistence-contract.md"),
		"The only exception is `apply-progress`",
		"`apply-progress` is one artifact per change, also with several roles",
		"the next save completes the missing copy",
		"reported as pending and never stops the phase",
	)
	requireContains(t, "sdd-phase-common.md", MustRead("skills/_shared/sdd-phase-common.md"),
		"**The only exception is `apply-progress` in `hybrid`**",
	)
}
