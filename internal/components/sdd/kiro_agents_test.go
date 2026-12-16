package sdd

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

func TestInjectKiroModelFrontmatter(t *testing.T) {
	template := "---\nname: sdd-apply\ndescription: x\n---\nCuerpo\n"
	for _, tt := range []struct {
		name, content, model, want string
	}{
		{"sin asignación queda igual", template, " ", template},
		{"modelo como primera clave", template, "claude-sonnet-4.6", "---\nmodel: claude-sonnet-4.6\nname: sdd-apply\ndescription: x\n---\nCuerpo\n"},
		{"CRLF conserva el salto", "---\r\nname: a\r\n---\r\n", "auto", "---\r\nmodel: auto\r\nname: a\r\n---\r\n"},
		{"valor raro entre comillas", template, `a: "b"`, "---\nmodel: \"a: \\\"b\\\"\"\nname: sdd-apply\ndescription: x\n---\nCuerpo\n"},
		{"sin front matter no se toca", "Cuerpo\n", "claude-sonnet-4.6", "Cuerpo\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := injectKiroModelFrontmatter(tt.content, tt.model); got != tt.want {
				t.Errorf("injectKiroModelFrontmatter() =\n%q\nquiero\n%q", got, tt.want)
			}
		})
	}
}

// TestInjectFreeTextPhaseModelOnlyTouchesKiroAgents fija que el modelo de Kiro solo
// llega a los agentes del adaptador de Kiro, aunque otra plantilla tenga front matter.
func TestInjectFreeTextPhaseModelOnlyTouchesKiroAgents(t *testing.T) {
	opts := InjectOptions{KiroPhaseAssignments: map[string]string{"sdd-apply": "claude-sonnet-4.6"}}
	content := "---\nname: sdd-apply\n---\n"
	if got := injectFreeTextPhaseModel(content, model.AgentKiro, "sdd-apply.md", opts); got != "---\nmodel: claude-sonnet-4.6\nname: sdd-apply\n---\n" {
		t.Errorf("Kiro: %q", got)
	}
	if got := injectFreeTextPhaseModel(content, model.AgentKiro, "sdd-spec.md", opts); got != content {
		t.Errorf("Kiro sin asignación de la fase: %q", got)
	}
	if got := injectFreeTextPhaseModel(content, model.AgentCursor, "sdd-apply.md", opts); got != content {
		t.Errorf("otro adaptador no debe recibir el modelo de Kiro: %q", got)
	}
}
