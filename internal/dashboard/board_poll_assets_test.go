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
	if !strings.Contains(mainJS, "onPoll: pollViews") || !strings.Contains(between(t, mainJS, "function pollViews()", "\n}\n"), "loadIncrements({ poll: true });") {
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

// between devuelve el trozo de src que va de start a la primera aparición de end tras él.
func between(t *testing.T, src, start, end string) string {
	t.Helper()
	i := strings.Index(src, start)
	if i < 0 {
		t.Fatalf("no se encuentra %q", start)
	}
	rest := src[i:]
	j := strings.Index(rest, end)
	if j < 0 {
		t.Fatalf("no se encuentra %q tras %q", end, start)
	}
	return rest[:j]
}

// H-199: un cambio hecho por la CLI (p. ej. `gate record --gate integration`) se ve sin recargar la
// página. El sondeo de 60 s y el regreso a la pestaña refrescan también el detalle abierto, y volver
// al detalle o al tablero desde otra vista los refresca; el detalle se refresca en silencio: solo
// repinta si cambió, no mientras se escribe en él, y un fallo conserva lo que se veía. Las insignias
// no se refrescan al cambiar de ruta (TestSidebarBadgesAreAccessibleAndCached).
func TestPanelPicksUpCLIChangesWithoutReload(t *testing.T) {
	t.Parallel()
	mainJS := readAsset(t, "js/main.js")
	poll := between(t, mainJS, "function pollViews()", "\n}\n")
	if !strings.Contains(poll, "if (currentRoute && currentRoute.name === 'incremento') pollDetail();") {
		t.Errorf("el sondeo debe refrescar el detalle abierto:\n%s", poll)
	}
	show := between(t, mainJS, "function showView(", "\n}\n")
	for _, marker := range []string{
		"const entering = !initial && key !== shownKey;",
		"enterDetail(route, { refresh: entering });",
		"if (entering && route.name === 'incrementos' && !isSessionLost()) loadIncrements({ poll: true });",
	} {
		if !strings.Contains(show, marker) {
			t.Errorf("showView no contiene %q", marker)
		}
	}

	detail := readAsset(t, "js/screens/detalle.js")
	enter := between(t, detail, "export async function enterDetail(", "\n}\n")
	if !strings.Contains(enter, "{ refresh = false } = {}") || !strings.Contains(enter, "} else if (refresh && await pollDetail()) {") {
		t.Errorf("enterDetail debe refrescar el detalle guardado al volver a él:\n%s", enter)
	}
	pollDetail := between(t, detail, "export async function pollDetail()", "\n}\n")
	for _, marker := range []string{
		"} catch (_) {\n    return false;",
		"if (token !== ctx.token || change !== ctx.change) return false;",
		"JSON.stringify(detail) === JSON.stringify(ctx.detail) || editingDetail()",
		"paintDetail();",
	} {
		if !strings.Contains(pollDetail, marker) {
			t.Errorf("pollDetail no contiene %q", marker)
		}
	}
	editing := between(t, detail, "function editingDetail()", "\n}\n")
	for _, marker := range []string{"document.activeElement", "field.value !== field.defaultValue"} {
		if !strings.Contains(editing, marker) {
			t.Errorf("editingDetail no contiene %q", marker)
		}
	}
}
