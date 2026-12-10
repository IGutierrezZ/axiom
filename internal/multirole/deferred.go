package multirole

import (
	"regexp"
	"strings"
)

// deferredTag es la marca de tarea diferida: `[diferida: <motivo>]` o `[deferred: <motivo>]`.
var deferredTag = regexp.MustCompile(`(?i)\[(?:diferida|deferred):([^\]]*)\]`)

// DeferredReason devuelve el motivo de una tarea diferida (H-42/H-45): una casilla sin marcar que
// lleva la etiqueta `[diferida: <motivo>]` (o `[deferred: <motivo>]`) con un motivo no vacío. La
// tarea sigue en el plan, pero no cuenta como pendiente: espera a un entorno desplegado. Una casilla
// marcada con la etiqueta es una tarea completada y no es diferida.
func DeferredReason(line string) (string, bool) {
	if checkbox := TaskCheckbox.FindStringSubmatch(line); checkbox == nil || checkbox[1] != " " {
		return "", false
	}
	match := deferredTag.FindStringSubmatch(line)
	if match == nil {
		return "", false
	}
	reason := strings.Join(strings.Fields(match[1]), " ")
	return reason, reason != ""
}
