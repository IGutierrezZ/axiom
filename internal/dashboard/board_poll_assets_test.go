package dashboard

import (
	"strings"
	"testing"
)

// H-147 (parte 2): el sondeo de 60 s y el regreso a la pestaña refrescan también el tablero de
// Incrementos, que lee state.increments y no la caché de Inicio. El refresco del sondeo no vuelve a
// pedir los worktrees desaparecidos y, si falla, conserva el tablero que ya se veía.
func TestPollRefreshesTheIncrementsBoard(t *testing.T) {
	t.Parallel()
	shell := readAsset(t, "js/shell.js")
	start := strings.Index(shell, "export function initShell(")
	if start < 0 {
		t.Fatal("shell.js no declara initShell")
	}
	body := shell[start:]
	if !strings.Contains(body, "onPoll = () => {}") {
		t.Errorf("initShell debe aceptar onPoll")
	}
	interval := body[strings.Index(body, "setInterval("):]
	interval = interval[:strings.Index(interval, "}, 60000);")]
	if !strings.Contains(interval, "onPoll();") {
		t.Errorf("el sondeo de 60 s debe refrescar el tablero (onPoll)")
	}
	visible := body[strings.Index(body, "'visibilitychange'"):]
	if !strings.Contains(visible, "onPoll();") {
		t.Errorf("volver a la pestaña debe refrescar el tablero (onPoll)")
	}

	mainJS := readAsset(t, "js/main.js")
	if !strings.Contains(mainJS, "onPoll: () => loadIncrements({ poll: true })") {
		t.Errorf("main.js debe pasar a initShell el refresco del tablero en modo sondeo")
	}

	board := readAsset(t, "js/screens/incrementos.js")
	for _, marker := range []string{
		"export async function loadIncrements({ poll = false } = {})",
		"if (!poll) stale = await loadStale();",
		"if (poll && loadState === 'ready') return;",
	} {
		if !strings.Contains(board, marker) {
			t.Errorf("incrementos.js no contiene %q", marker)
		}
	}
}
