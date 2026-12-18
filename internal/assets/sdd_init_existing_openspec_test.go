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
