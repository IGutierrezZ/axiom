package pathsafe

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestComponent(t *testing.T) {
	valid := []string{"inc-01", "2026-09-14-inc-01-algo", "local-web-dashboard", "frontend", "skill_v2", "a.b", "Ñandú"}
	for _, name := range valid {
		if err := Component(name); err != nil {
			t.Errorf("Component(%q) = %v; quería nil", name, err)
		}
	}
	invalid := []string{
		"", " ", " inc", "inc ", ".", "..", "../etc", `..\..\x`, "a/b", `a\b`, "C:", `C:\x`, "/abs",
		"a\x00b", "a\nb", "inc.", "con", "CON.txt", "nul ", "lpt1.md", strings.Repeat("a", MaxComponentLength+1),
	}
	for _, name := range invalid {
		err := Component(name)
		if err == nil {
			t.Errorf("Component(%q) = nil; quería un rechazo", name)
			continue
		}
		if !errors.Is(err, ErrInvalidComponent) {
			t.Errorf("Component(%q) = %v; no envuelve ErrInvalidComponent", name, err)
		}
	}
}

func TestJoin(t *testing.T) {
	base := t.TempDir()
	got, err := Join(base, "inc-01")
	if err != nil || got != filepath.Join(base, "inc-01") {
		t.Fatalf("Join válido = %q, %v", got, err)
	}
	for _, name := range []string{"..", "../x", `..\x`, "a/../../x"} {
		if _, err := Join(base, name); err == nil {
			t.Errorf("Join(%q) = nil; quería un rechazo", name)
		}
	}
}

func TestName(t *testing.T) {
	if got, err := Name("inc-01"); err != nil || got != "inc-01" {
		t.Fatalf("Name válido = %q, %v", got, err)
	}
	for _, name := range []string{"", "..", "a/b", `a\b`, "con"} {
		got, err := Name(name)
		if err == nil || got != "" || !errors.Is(err, ErrInvalidComponent) {
			t.Errorf("Name(%q) = %q, %v; quería rechazo con ErrInvalidComponent", name, got, err)
		}
	}
}

func TestLocalPath(t *testing.T) {
	base := t.TempDir()
	sep := string(filepath.Separator)
	got, err := LocalPath(base + sep + "a" + sep + ".." + sep + "b")
	if err != nil || got != filepath.Join(base, "b") {
		t.Fatalf("LocalPath válido = %q, %v; quería %q", got, err, filepath.Join(base, "b"))
	}
	for _, p := range []string{"", "  ", "relativa", filepath.Join("a", "b"), base + "\x00x"} {
		got, err := LocalPath(p)
		if err == nil || got != "" || !errors.Is(err, ErrInvalidLocalPath) {
			t.Errorf("LocalPath(%q) = %q, %v; quería rechazo con ErrInvalidLocalPath", p, got, err)
		}
	}
}

func TestWithin(t *testing.T) {
	base := filepath.Join(t.TempDir(), "specs")
	cases := []struct {
		target string
		want   bool
	}{
		{base, true},
		{filepath.Join(base, "a", "spec.md"), true},
		{filepath.Join(base, "..", "x"), false},
		{filepath.Join(base, "..", "specs-otro"), false},
		{filepath.Join(base, "..dominio"), true},
	}
	for _, c := range cases {
		if got := Within(base, c.target); got != c.want {
			t.Errorf("Within(%q, %q) = %v; quería %v", base, c.target, got, c.want)
		}
	}
}
