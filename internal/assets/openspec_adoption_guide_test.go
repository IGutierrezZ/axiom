package assets

import (
	"strings"
	"testing"
)

// H-95 (adopción a documentos tipados): la guía de adopción ya no manda descartar el
// glosario; lo migra como entradas `## ADDED Entries` de un documento tipado.
func TestOpenSpecAdoptionGuideMigratesGlossary(t *testing.T) {
	guide := MustRead("skills/sdd-spec/references/openspec-adoption.md")
	requireContains(t, "openspec-adoption.md", guide,
		"## ADDED Entries",
		"`sdd.spec_documents`",
		"proposed `kind`",
		"`documents[]`",
	)

	const discardClause = "discard only what migrates to no spec document"
	index := strings.Index(guide, discardClause)
	if index < 0 {
		t.Fatalf("openspec-adoption.md must carry the discard clause %q", discardClause)
	}
	sentence := guide[index:]
	if end := strings.Index(sentence, ". "); end >= 0 {
		sentence = sentence[:end]
	}
	if strings.Contains(strings.ToLower(sentence), "a glossary") {
		t.Errorf("the discard sentence must not name a glossary: %q", sentence)
	}
	if strings.Contains(guide, "(a title, a glossary, an introduction)") {
		t.Error("openspec-adoption.md still tells the agent to discard a glossary")
	}
}
