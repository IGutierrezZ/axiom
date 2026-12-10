package docpaths

import "testing"

// H-106: los documentos de otro cambio y la configuración versionada no son documentación del
// cambio ni código: son «documento ajeno». Contains no cambia.
func TestForeignClassifiesOtherChangesAndConfig(t *testing.T) {
	set := mustNew(t, "openspec", "x", []string{"docs/contexto"}, []string{"openspec/changes/ref"})
	cases := []struct {
		rel    string
		change string
		want   bool
	}{
		{"openspec/changes/y/design.md", "y", true},
		{"openspec/changes/y/tasks.backend.md", "y", true},
		{"openspec/changes/archive/2026-01-02-y/proposal.md", "y", true},
		{"axiom.yaml", "", true},
		// Del propio cambio: documentación, no ajena.
		{"openspec/changes/x/design.md", "", false},
		{"openspec/changes/archive/2026-01-02-x/proposal.md", "", false},
		{"openspec/specs/a/spec.md", "", false},
		{"docs/contexto/a.md", "", false},
		// Código.
		{"internal/a.go", "", false},
		{"openspec/axiom.yaml", "", false},
		{"sub/axiom.yaml", "", false},
		{"openspec/changes/y", "", false},
		{"openspec/changes/archive/README.md", "", false},
		{"openspec/changes/archive/sin-fecha/a.md", "", false},
		{"openspec/config.yaml", "", false},
		// Lo declarado como referencia nunca es documentación.
		{"openspec/changes/ref/a.md", "", false},
	}
	for _, c := range cases {
		change, ok := set.Foreign(c.rel)
		if ok != c.want || change != c.change {
			t.Errorf("Foreign(%q) = (%q, %v), se esperaba (%q, %v)", c.rel, change, ok, c.change, c.want)
		}
		if ok && set.Contains(c.rel) {
			t.Errorf("Contains(%q) debe seguir siendo falso para lo ajeno", c.rel)
		}
	}
}

func TestForeignConfigFollowsTheWorkspaceRoot(t *testing.T) {
	for _, c := range []struct {
		planning, config string
	}{
		{"", "axiom.yaml"},
		{"openspec", "axiom.yaml"},
		{"proyecto/openspec", "proyecto/axiom.yaml"},
	} {
		set := mustNew(t, c.planning, "x", nil, nil)
		if change, ok := set.Foreign(c.config); !ok || change != "" {
			t.Errorf("planning %q: Foreign(%q) = (%q, %v), se esperaba configuración", c.planning, c.config, change, ok)
		}
	}
	if _, ok := (Set{}).Foreign("axiom.yaml"); ok {
		t.Error("el valor cero no reconoce nada")
	}
	if change, ok := mustNew(t, "", "x", nil, nil).Foreign("changes/y/a.md"); !ok || change != "y" {
		t.Errorf("planning vacío: Foreign = (%q, %v)", change, ok)
	}
}
