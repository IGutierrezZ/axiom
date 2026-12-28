package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

type projectCommandFunc func(args []string, stdout, stderr io.Writer) int

// projectHubCommands son los cuatro subcomandos sin opciones propias y los argumentos con los
// que cada uno haría su trabajo sobre el hub de hubWithOrphan.
var projectHubCommands = map[string]struct {
	run   projectCommandFunc
	valid []string
}{
	"list":   {projectListCommand, nil},
	"switch": {projectSwitchCommand, []string{"vivo"}},
	"remove": {projectRemoveCommand, []string{"vivo"}},
	"prune":  {projectPruneCommand, nil},
}

// hubWithOrphan deja en un hub temporal el proyecto `vivo` y el proyecto `huerfano`, activo y
// con la carpeta borrada: tanto `prune` como `switch vivo` y `remove vivo` cambiarían el fichero.
func hubWithOrphan(t *testing.T) *hub.Manager {
	t.Helper()
	manager, project := prefsHub(t)
	orphan := filepath.Join(t.TempDir(), "huerfano")
	if err := os.MkdirAll(orphan, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"vivo": project, "huerfano": orphan} {
		if _, err := manager.Register(path, name, "monorepo-embedded"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := manager.SetActive("huerfano"); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(orphan); err != nil {
		t.Fatal(err)
	}
	return manager
}

func readHub(t *testing.T, manager *hub.Manager) string {
	t.Helper()
	raw, err := os.ReadFile(manager.GetConfigPath())
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// H-258: una opción desconocida o un argumento sobrante sale con 2, lo nombra y no
// toca el hub. `prune --dry-run` purgaba.
func TestProjectCommandsRejectWhatTheyDoNotKnow(t *testing.T) {
	for name, command := range projectHubCommands {
		for _, extra := range []string{"--dry-run", "--json", "-x", "sobrante"} {
			t.Run(name+" "+extra, func(t *testing.T) {
				manager := hubWithOrphan(t)
				before := readHub(t, manager)

				var stdout, stderr bytes.Buffer
				code := command.run(append(append([]string{}, command.valid...), extra), &stdout, &stderr)

				if code != 2 {
					t.Errorf("código = %d, se esperaba 2", code)
				}
				if got := stderr.String(); !strings.Contains(got, "project "+name+":") || !strings.Contains(got, `"`+extra+`"`) {
					t.Errorf("el error debe nombrar el subcomando y %q: %q", extra, got)
				}
				if stdout.Len() > 0 {
					t.Errorf("no debe escribir en la salida estándar: %q", stdout.String())
				}
				if after := readHub(t, manager); after != before {
					t.Errorf("el hub ha cambiado:\nantes: %s\ndespués: %s", before, after)
				}
			})
		}
	}
}

// H-258: la ayuda sale con 0 y sin efectos, también detrás de un argumento válido.
func TestProjectCommandsHelpHasNoEffects(t *testing.T) {
	for name, command := range projectHubCommands {
		for _, help := range []string{"--help", "-h"} {
			t.Run(name+" "+help, func(t *testing.T) {
				manager := hubWithOrphan(t)
				before := readHub(t, manager)

				var stdout, stderr bytes.Buffer
				code := command.run(append(append([]string{}, command.valid...), help), &stdout, &stderr)

				if code != 0 || stderr.Len() > 0 {
					t.Errorf("código = %d, error = %q; se esperaba 0 sin errores", code, stderr.String())
				}
				if !strings.Contains(stdout.String(), "Uso: axiom project "+name) {
					t.Errorf("la ayuda no muestra el uso: %q", stdout.String())
				}
				if after := readHub(t, manager); after != before {
					t.Errorf("el hub ha cambiado:\nantes: %s\ndespués: %s", before, after)
				}
			})
		}
	}
}

// H-258: los argumentos se validan antes de leer el hub; con uno ilegible, leerlo saldría con 1.
func TestProjectCommandsValidateBeforeReadingTheHub(t *testing.T) {
	for name, command := range projectHubCommands {
		t.Run(name, func(t *testing.T) {
			manager, _ := prefsHub(t)
			if err := os.MkdirAll(filepath.Dir(manager.GetConfigPath()), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(manager.GetConfigPath(), []byte("{ilegible"), 0o644); err != nil {
				t.Fatal(err)
			}
			for arg, want := range map[string]int{"--dry-run": 2, "--help": 0} {
				if code := command.run([]string{arg}, io.Discard, io.Discard); code != want {
					t.Errorf("project %s %s salió con %d, se esperaba %d", name, arg, code, want)
				}
			}
			if code := command.run(command.valid, io.Discard, io.Discard); code != 1 {
				t.Errorf("con el hub ilegible, project %s salió con %d, se esperaba 1", name, code)
			}
		})
	}
}

// Sin nada que rechazar, los cuatro subcomandos siguen haciendo su trabajo.
func TestProjectCommandsStillWork(t *testing.T) {
	run := func(t *testing.T, command projectCommandFunc, args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := command(args, &stdout, &stderr); code != 0 {
			t.Fatalf("código = %d:\n%s%s", code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	ids := func(t *testing.T, manager *hub.Manager) string {
		t.Helper()
		cfg, err := manager.Load()
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, w := range cfg.Workspaces {
			names = append(names, w.Name)
		}
		return strings.Join(names, ",")
	}

	t.Run("list", func(t *testing.T) {
		hubWithOrphan(t)
		if out := run(t, projectListCommand); !strings.Contains(out, "vivo") || !strings.Contains(out, "huerfano") {
			t.Errorf("faltan proyectos en el listado:\n%s", out)
		}
	})
	t.Run("switch", func(t *testing.T) {
		manager := hubWithOrphan(t)
		run(t, projectSwitchCommand, "--", "vivo")
		if active, err := manager.GetActive(); err != nil || active == nil || active.Name != "vivo" {
			t.Errorf("proyecto activo = %+v, %v; se esperaba vivo", active, err)
		}
	})
	t.Run("remove", func(t *testing.T) {
		manager := hubWithOrphan(t)
		run(t, projectRemoveCommand, "vivo")
		if got := ids(t, manager); got != "huerfano" {
			t.Errorf("proyectos = %q, se esperaba solo huerfano", got)
		}
	})
	t.Run("prune", func(t *testing.T) {
		manager := hubWithOrphan(t)
		run(t, projectPruneCommand)
		if got := ids(t, manager); got != "vivo" {
			t.Errorf("proyectos = %q, se esperaba solo vivo", got)
		}
	})
	t.Run("sin destino", func(t *testing.T) {
		for name, command := range map[string]projectCommandFunc{"switch": projectSwitchCommand, "remove": projectRemoveCommand} {
			if code := command(nil, io.Discard, io.Discard); code != 1 {
				t.Errorf("project %s sin destino salió con %d, se esperaba 1", name, code)
			}
		}
	})
}
