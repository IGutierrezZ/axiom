package dashboard

import (
	"encoding/json"
	"strings"
	"testing"
)

// F0-7: un 401 `session_required` marca la sesión como perdida, muestra el aviso persistente y
// detiene las siguientes llamadas a la API (salvo la comprobación de vida).
func TestAPIClientStopsOnSessionRequired(t *testing.T) {
	t.Parallel()
	out := runNodeModules(t, []string{"api"},
		"import { api, ApiError, isSessionLost } from './api.mjs';\n"+
			"const added = [];\n"+
			"globalThis.document = { body: { append: (el) => added.push(el) }, createElement: (tag) => ({ tag, children: [], attrs: {}, setAttribute(k, v) { this.attrs[k] = v; }, append(...c) { this.children.push(...c); } }) };\n"+
			"let calls = 0;\n"+
			"globalThis.fetch = async (path) => {\n"+
			"  calls++;\n"+
			"  if (path === '/api/health') return new Response(JSON.stringify({ service: 'axiom-dashboard' }), { status: 200 });\n"+
			"  return new Response(JSON.stringify({ code: 'session_required', error: 'x' }), { status: 401 });\n"+
			"};\n"+
			"const before = isSessionLost();\n"+
			"let first = null; try { await api('/api/workspace'); } catch (e) { first = { isApiError: e instanceof ApiError, status: e.status, message: e.message }; }\n"+
			"const callsAfterFirst = calls;\n"+
			"let second = null; try { await api('/api/projects'); } catch (e) { second = { status: e.status }; }\n"+
			"const health = await api('/api/health');\n"+
			"console.log(JSON.stringify({ before, first, second, lost: isSessionLost(), callsAfterFirst, calls, overlays: added.length, health }));\n")
	var res struct {
		Before bool `json:"before"`
		First  struct {
			IsAPIError bool   `json:"isApiError"`
			Status     int    `json:"status"`
			Message    string `json:"message"`
		} `json:"first"`
		Second          struct{ Status int } `json:"second"`
		Lost            bool                 `json:"lost"`
		CallsAfterFirst int                  `json:"callsAfterFirst"`
		Calls           int                  `json:"calls"`
		Overlays        int                  `json:"overlays"`
		Health          struct {
			Service string `json:"service"`
		} `json:"health"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, out)
	}
	if res.Before || !res.Lost {
		t.Errorf("la sesión pasa de válida a perdida tras el 401: antes=%v, después=%v", res.Before, res.Lost)
	}
	if !res.First.IsAPIError || res.First.Status != 401 || !strings.Contains(res.First.Message, "axiom ui") {
		t.Errorf("el 401 llega como ApiError con la indicación de abrir `axiom ui`: %+v", res.First)
	}
	if res.Second.Status != 401 || res.Calls != res.CallsAfterFirst+1 {
		t.Errorf("con la sesión perdida no se vuelve a llamar a la API (salvo /api/health): %+v, llamadas %d/%d", res.Second, res.CallsAfterFirst, res.Calls)
	}
	if res.Overlays != 1 {
		t.Errorf("el aviso persistente se añade una sola vez: %d", res.Overlays)
	}
	if res.Health.Service != "axiom-dashboard" {
		t.Errorf("la comprobación de vida sigue funcionando: %+v", res.Health)
	}
}

// La CSS del aviso y la pausa del sondeo de la barra existen.
func TestSessionLostAssetsPresent(t *testing.T) {
	t.Parallel()
	if css := readAsset(t, "style.css"); !strings.Contains(css, ".session-lost") {
		t.Error("style.css no define .session-lost")
	}
	if shell := readAsset(t, "js/shell.js"); !strings.Contains(shell, "isSessionLost()") {
		t.Error("shell.js no detiene el sondeo con la sesión perdida")
	}
}
