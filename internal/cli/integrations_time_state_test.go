package cli

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-222: el texto de `time propose` y `time record` dice el estado actual de la Task cuando el verbo
// ha leído el tracker; el JSON no cambia (ya llevaba `tracker.state`).

const timeStateLine = "  Estado de la Task: To Do\n"

func (e *timeEnv) timeText(t *testing.T, verb string, args ...string) (int, string, string) {
	t.Helper()
	full := append([]string{"time", verb, "--change", "x", "--role", "fullstack"}, args...)
	full = append(full, "--cwd", e.root)
	return runIntegrationsCLI(t, "", full...)
}

func TestTimeProposeTextPrintsTheTaskState(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionCheckpointed, "")

	code, text, errOut := e.timeText(t, "propose")

	if code != 0 || !strings.Contains(text, timeStateLine) {
		t.Fatalf("código %d, stdout %q, stderr %q: falta %q", code, text, errOut, timeStateLine)
	}
	if strings.Index(text, "Tracker (rev") > strings.Index(text, "Estado de la Task") {
		t.Errorf("el estado sale tras la línea del tracker:\n%s", text)
	}
}

func TestTimeRecordTextPrintsTheTaskState(t *testing.T) {
	for name, args := range map[string][]string{
		"registro":   {"--hours", "2"},
		"simulación": {"--hours", "2", "--dry-run"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newTimeEnv(t, kickoff.ExecutionCheckpointed, "")

			code, text, errOut := e.timeText(t, "record", args...)

			if code != 0 || !strings.Contains(text, timeStateLine) {
				t.Fatalf("código %d, stdout %q, stderr %q: falta %q", code, text, errOut, timeStateLine)
			}
		})
	}
}

// El JSON no cambia: el estado sigue en tracker.state y no aparece ningún texto nuevo.
func TestTimeJSONKeepsTheStateOnlyInTrackerState(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionCheckpointed, "")

	code, got, out, errOut := e.propose(t)

	if code != 0 || got.Tracker == nil || got.Tracker.State != "To Do" {
		t.Fatalf("código %d, tracker %+v, stderr %q", code, got.Tracker, errOut)
	}
	if strings.Contains(out, "Estado de la Task") {
		t.Errorf("el JSON no lleva el texto del estado: %s", out)
	}
	if n := strings.Count(out, `"state"`); n != 1 {
		t.Errorf("el JSON lleva `state` una sola vez (tracker.state): %d veces en %s", n, out)
	}
}

// Sin lectura del tracker (`--close-only` no valida la Task) la salida no cambia.
func TestTimeTextWithoutTrackerReadHasNoStateLine(t *testing.T) {
	e := newTimeEnv(t, kickoff.ExecutionContinuous, closeToDone)

	code, text, errOut := e.timeText(t, "record", "--close-only")

	if code != 0 || !strings.Contains(text, "Estado de cierre:") {
		t.Fatalf("código %d, stdout %q, stderr %q", code, text, errOut)
	}
	if strings.Contains(text, "Estado de la Task") {
		t.Errorf("sin lectura del tracker no hay línea de estado:\n%s", text)
	}
}
