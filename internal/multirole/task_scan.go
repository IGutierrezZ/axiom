package multirole

import (
	"regexp"
	"strings"
)

// TaskCheckbox es la gramática única de una casilla de tarea (H-85): viñeta `-`, `*` o numerada
// (`1.` o `1)`), espacio y `[ ]`, `[x]` o `[X]`. El grupo 1 es la marca.
var TaskCheckbox = regexp.MustCompile(`^\s*(?:[-*]|\d+[.)])\s+\[([ xX])\]`)

// TaskLine es una casilla de un plan de tareas: su línea (desde 1), el texto tras la casilla, si
// está marcada y, cuando es una diferida (DeferredReason), su motivo.
type TaskLine struct {
	Line           int
	Text           string
	Checked        bool
	DeferredReason string
}

// Deferred indica si la casilla es una tarea diferida: sin marcar y con `[diferida: <motivo>]`.
func (t TaskLine) Deferred() bool { return t.DeferredReason != "" }

// Pending indica si la casilla es una tarea pendiente corriente: sin marcar y sin diferir.
func (t TaskLine) Pending() bool { return !t.Checked && !t.Deferred() }

// ScanTaskLines es el analizador único de los planes de tareas (H-85): lo usan la barrera multirol,
// el panel (CountTasks) y `axiom sdd status`, para que todos cuenten igual. Devuelve las casillas
// en orden; una casilla dentro de un bloque de código (``` o ~~~) es un ejemplo y no cuenta (#2480).
func ScanTaskLines(content string) []TaskLine {
	var tasks []TaskLine
	lines := strings.Split(content, "\n")
	fenced := FencedLines(lines)
	for index, line := range lines {
		if fenced[index] {
			continue
		}
		matches := TaskCheckbox.FindStringSubmatch(line)
		if len(matches) == 0 {
			continue
		}
		task := TaskLine{Line: index + 1, Text: strings.TrimSpace(line[len(matches[0]):])}
		if matches[1] == "x" || matches[1] == "X" {
			task.Checked = true
		} else if reason, ok := DeferredReason(line); ok {
			task.DeferredReason = reason
		}
		tasks = append(tasks, task)
	}
	return tasks
}

// FencedLines dice, línea a línea, si pertenece a un bloque de código vallado (``` o ~~~), con
// sus vallas de apertura y de cierre. Un bloque se cierra con una tira del mismo carácter, al
// menos tan larga como la de apertura y sola en la línea. Lo comparten ScanTaskLines y el listado
// ODD del panel, para que ninguno cuente como tarea una casilla de ejemplo (H-154).
func FencedLines(lines []string) []bool {
	fenced := make([]bool, len(lines))
	fence := ""
	for index, line := range lines {
		if run := fencedCodeRun(line); run != "" {
			switch {
			case fence == "":
				fence = run
			case run[0] == fence[0] && len(run) >= len(fence) && strings.TrimSpace(line) == run:
				fence = ""
			}
			fenced[index] = true
			continue
		}
		fenced[index] = fence != ""
	}
	return fenced
}

// fencedCodeRun devuelve la tira inicial de tres o más acentos graves o virgulillas que abre o
// cierra un bloque de código, o "" cuando la línea no lo es.
func fencedCodeRun(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	if trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return ""
	}
	run := strings.TrimLeft(trimmed, string(trimmed[0]))
	if len(trimmed)-len(run) < 3 {
		return ""
	}
	return trimmed[:len(trimmed)-len(run)]
}
