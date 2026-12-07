package assets

import (
	"strings"
	"testing"
)

// TestSkillResolverMatchesPathsToTheTaskAndSkipsRereads fija dos reglas del resolvedor
// de skills (gentle-ai 746f9a91 y 2d324391): las rutas que recibe un sub-agente se
// ajustan a los ficheros y acciones de su tarea, nunca a un conjunto fijo, y un
// sub-agente reanudado no relee lo que ya leyó salvo cambio, detalle perdido por
// compactación o petición del delegador.
func TestSkillResolverMatchesPathsToTheTaskAndSkipsRereads(t *testing.T) {
	t.Parallel()

	content := MustRead("skills/_shared/skill-resolver.md")
	step2 := content[strings.Index(content, "### Step 2"):strings.Index(content, "### Step 3")]
	step3 := content[strings.Index(content, "### Step 3"):strings.Index(content, "### Step 4")]

	if want := "Match the delegated task's own files and actions, never a fixed set: a sub-agent that will not commit gets no commit skill, and one that writes no docs gets no docs skill."; !strings.Contains(step2, want) {
		t.Errorf("el paso 2 del resolvedor no ajusta las rutas a la tarea: falta %q", want)
	}
	if want := "A sub-agent resumed in the same child session does not re-read skill files or spec sections it already read there unless they changed, needed details were lost through compaction, or the delegator says so; it reads anything it has not read yet as usual."; !strings.Contains(step3, want) {
		t.Errorf("el paso 3 del resolvedor no evita las relecturas al reanudar: falta %q", want)
	}
}
