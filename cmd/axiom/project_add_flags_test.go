package main

import (
	"flag"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// H-175: `axiom project add <ruta> --name …` aplicaba solo lo que iba antes de la ruta, porque
// flag.Parse se detiene en el primer posicional, y lo demás se perdía sin aviso.
func TestProjectAddAppliesTheOptionsAfterThePath(t *testing.T) {
	manager, project := prefsHub(t)
	registrationConsole(t, false, nil)
	root := filepath.Join(t.TempDir(), "wt-propio")

	code, out := projectAdd(t, project, "--name", "Mi proyecto", "--worktree-mode", "in_place", "--worktree-root", root)

	if code != 0 {
		t.Fatalf("project add salió con %d:\n%s", code, out)
	}
	rec, err := manager.FindWorkspace(project)
	if err != nil {
		t.Fatalf("el proyecto no quedó registrado: %v", err)
	}
	if rec.Name != "Mi proyecto" {
		t.Errorf("nombre = %q, se esperaba el de --name detrás de la ruta", rec.Name)
	}
	prefs, stored := mustLookup(t, manager, project)
	if !stored || prefs.Mode != hub.WorktreeModeInPlace || prefs.Root != root {
		t.Errorf("preferencias = (%+v, guardadas %v), se esperaba (in_place, %q)", prefs, stored, root)
	}
}

// Una segunda ruta no se ignora: es un uso incorrecto (código 2) y no registra nada.
func TestProjectAddRejectsASecondPath(t *testing.T) {
	manager, project := prefsHub(t)
	registrationConsole(t, false, nil)
	other := filepath.Join(t.TempDir(), "otro")

	code, out := projectAdd(t, project, "--name", "x", other)

	if code != 2 {
		t.Fatalf("project add con dos rutas salió con %d, se esperaba 2:\n%s", code, out)
	}
	if !strings.Contains(out, "admite una sola ruta") || !strings.Contains(out, "otro") {
		t.Errorf("el error debe decir que sobra la segunda ruta:\n%s", out)
	}
	if _, err := manager.FindWorkspace(project); err == nil {
		t.Error("con dos rutas no debe registrarse nada")
	}
}

// Tras `--`, lo que queda es posicional aunque empiece por guion.
func TestParseFlagsAroundPositionalsStopsAtTheTerminator(t *testing.T) {
	fs := flag.NewFlagSet("prueba", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	name := fs.String("name", "", "")
	got, err := parseFlagsAroundPositionals(fs, []string{"a", "--name", "n", "--", "-b", "--name"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, " ") != "a -b --name" || *name != "n" {
		t.Errorf("posicionales = %q, name = %q; se esperaba [a -b --name] y n", got, *name)
	}
}
