package assets

import "testing"

// H-148 (prov:ARC:1): la guía de adopción, la fase spec y la de archivo dicen lo mismo sobre
// una capacidad nueva: la adopción la escribe como delta solo ADDED y el archivado la promueve
// a spec completa con su título real y `## Requirements`.
func TestSkillsAgreeOnTheNewCapabilityPromotion(t *testing.T) {
	requireContains(t, "openspec-adoption.md", MustRead("skills/sdd-spec/references/openspec-adoption.md"),
		"promotes such a new capability to a full spec",
		"becomes `## Requirements`",
	)
	requireContains(t, "sdd-spec/SKILL.md", MustRead("skills/sdd-spec/SKILL.md"),
		"so both shapes reach the living spec as a full spec",
	)
	requireContains(t, "sdd-archive/SKILL.md", MustRead("skills/sdd-archive/SKILL.md"),
		"the adoption shape, is promoted to a full spec",
	)
}
