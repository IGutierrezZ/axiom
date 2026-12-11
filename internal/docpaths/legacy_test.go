package docpaths

import (
	"reflect"
	"testing"
)

// H-144: lo que cae bajo `sdd.legacy_sources` es documentación al publicar. El marcado del original
// como migrado (su `metadata.yml`, el registro maestro) se publica con el cambio y nunca cuenta como
// código. Una ruta declarada como referencia sigue sin ser documentación, aunque caiga bajo el legado.
func TestLegacySourcesAreDocumentation(t *testing.T) {
	set, err := New("openspec", "x", Declared{
		Legacy:    []string{"specs", "docs/REGISTRO.md"},
		Reference: []string{"specs/congelado"},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for rel, want := range map[string]string{
		"specs/increments/0042/metadata.yml": "specs",
		"specs/REGISTRO_INCREMENTOS.md":      "specs",
		"docs/REGISTRO.md":                   "docs/REGISTRO.md",
	} {
		if root, ok := set.Root(rel); !ok || root != want {
			t.Errorf("Root(%q) = (%q, %v), se esperaba (%q, true)", rel, root, ok, want)
		}
		if _, foreign := set.Foreign(rel); foreign {
			t.Errorf("Foreign(%q) = true: el legado es documentación del cambio, no ajeno", rel)
		}
	}
	for _, rel := range []string{"specs/congelado/a.md", "specsx/a.md", "docs/REGISTRO.md.bak", "docs/otro.md", "src/a.go"} {
		if set.Contains(rel) {
			t.Errorf("Contains(%q) = true, se esperaba código", rel)
		}
	}
	want := []string{"openspec/changes/x", "openspec/changes/archive", "openspec/specs", "specs", "docs/REGISTRO.md"}
	if got := set.Candidates(); !reflect.DeepEqual(got, want) {
		t.Errorf("Candidates() = %v, se esperaba %v", got, want)
	}
}

// FromWorkspace rebasa el legado como el contexto técnico: relativo al workspaceRoot y descartando lo
// que cae fuera de la raíz git.
func TestFromWorkspaceRebasesLegacySources(t *testing.T) {
	set, err := FromWorkspace("sub/openspec", "x", Declared{Legacy: []string{"specs", "../fuera"}})
	if err != nil {
		t.Fatalf("FromWorkspace: %v", err)
	}
	if !set.Contains("sub/specs/increments/a/metadata.yml") {
		t.Error("el legado del workspace en un subdirectorio debe ser documentación")
	}
	if set.Contains("specs/increments/a/metadata.yml") || set.Contains("fuera/a.md") {
		t.Error("lo que no cae bajo el legado rebasado es código")
	}
}
