package dashboard

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Las pruebas de este fichero cubren la pantalla de Ecosistema (T6) y la
// retirada del CSS heredado (T7). La lógica pura (traducción al castellano,
// orden del Doctor, tamaños y cadena upgrade -> sync) se ejecuta con Node; lo
// demás es estructural, porque `go test` no trae un motor de DOM.

func TestPlatformAssetsAreServed(t *testing.T) {
	t.Parallel()
	h := assetServer(t)
	for _, target := range []string{"/js/core/ecosystem.js", "/js/screens/ecosystem.js"} {
		rr := getAsset(t, h, target)
		if rr.Code != 200 {
			t.Errorf("GET %s = %d, se esperaba 200", target, rr.Code)
			continue
		}
		if got := rr.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
			t.Errorf("GET %s: Content-Type = %q, un módulo ES exige text/javascript", target, got)
		}
	}
}

// Todo id que consulta el JavaScript existe en el HTML (o lo genera el propio módulo), y las
// clases del bloque de Ecosistema están definidas en style.css.
func TestEcosystemMarkupMatchesTheScreen(t *testing.T) {
	t.Parallel()
	html := readAsset(t, "index.html")
	js := readAsset(t, "js/screens/ecosystem.js")
	start, end := strings.Index(html, `id="view-ecosistema"`), strings.Index(html, "</main>")
	if start < 0 || end < start {
		t.Fatalf("index.html: no se localiza la vista de Ecosistema")
	}
	view := html[start:end]
	for _, m := range regexp.MustCompile(`\$\('#([\w-]+)'\)`).FindAllStringSubmatch(js, -1) {
		if !strings.Contains(view, `id="`+m[1]+`"`) && !strings.Contains(js, `id="`+m[1]+`"`) {
			t.Errorf("ecosystem.js consulta #%s, que no existe en el marcado", m[1])
		}
	}
	css := readAsset(t, "style.css")
	for _, class := range regexp.MustCompile(`class="(eco-[\w-]+)`).FindAllStringSubmatch(view+js, -1) {
		if !strings.Contains(css, "."+class[1]) {
			t.Errorf("la clase %s se usa pero style.css no la define", class[1])
		}
	}
	for _, marker := range []string{
		"btn-eco-sync", "btn-eco-upgrade", "btn-eco-create-backup", "select-eco-channel", "eco-last", "eco-health",
		"eco-doctor-body", "eco-topology-body", "eco-models-body", "eco-backups-body", "eco-persona",
	} {
		if !strings.Contains(view, `id="`+marker+`"`) {
			t.Errorf("la vista de Ecosistema no contiene #%s", marker)
		}
	}
	// Los botones de operación y la última operación son nativos y accesibles.
	for _, marker := range []string{"<details id=\"eco-last\"", "role=\"status\" aria-live=\"polite\"", "data-eco-lock"} {
		if !strings.Contains(view, marker) {
			t.Errorf("la vista de Ecosistema no contiene %q", marker)
		}
	}
}

// El Doctor se lee de la caché compartida; la pantalla no lo consulta por su cuenta.
func TestEcosystemUsesTheSharedDoctorCache(t *testing.T) {
	t.Parallel()
	js := readAsset(t, "js/screens/ecosystem.js")
	if strings.Contains(js, "api('/api/ecosystem/doctor')") {
		t.Errorf("ecosystem.js consulta el Doctor directamente; debe usar la caché de overview.js")
	}
	for _, marker := range []string{"state.overview.doctor", "refreshOverview(['doctor'])", "on('overview'", "sortChecks(", "statusView(", "doctorSections("} {
		if !strings.Contains(js, marker) {
			t.Errorf("ecosystem.js no contiene %q", marker)
		}
	}
	// Las rutas de los demás bloques y de las operaciones siguen siendo las del servidor. La de
	// actualizar la lanza startEcosystemUpgrade de update.js, dueño del trabajo en segundo plano
	// (TestEcosystemUpgradeUIFollowsTheBackgroundJob).
	for _, route := range []string{"/api/workspace", "/api/ecosystem/models", "/api/ecosystem/backups", "/api/ecosystem/sync", "/api/ecosystem/backups/create", "/api/ecosystem/backups/restore", "/api/ecosystem/backups/pin"} {
		if !strings.Contains(js, "'"+route+"'") {
			t.Errorf("ecosystem.js no usa %s", route)
		}
	}
	// Un bloque que falla muestra su error y no vacía el resto: cada carga captura el suyo.
	for _, fn := range []string{"loadTopology", "loadModels", "loadBackups"} {
		body := functionBody(t, js, "async function "+fn+"(")
		if !strings.Contains(body, "catch (err)") || !strings.Contains(body, "stateError(") {
			t.Errorf("%s debe capturar su error y mostrarlo con stateError", fn)
		}
	}
}

// Restaurar un respaldo pide confirmación explícita, con las consecuencias, antes de llamar a la API.
func TestRestoreBackupAsksForConfirmationBeforeCallingTheAPI(t *testing.T) {
	t.Parallel()
	js := readAsset(t, "js/screens/ecosystem.js")
	body := functionBody(t, js, "async function restoreBackup(")
	confirm := strings.Index(body, "confirmDialog(")
	call := strings.Index(body, "'/api/ecosystem/backups/restore'")
	if confirm < 0 || call < 0 || confirm > call {
		t.Fatalf("restoreBackup debe llamar a confirmDialog antes que a la API (confirm=%d, api=%d)", confirm, call)
	}
	if !strings.Contains(body, "if (!ok) return;") || strings.Index(body, "if (!ok) return;") > call {
		t.Errorf("cancelar la confirmación debe salir antes de llamar a la API")
	}
	if !strings.Contains(body, "danger: true") {
		t.Errorf("la confirmación de restaurar debe ser un diálogo de acción peligrosa")
	}
	msg := functionBody(t, js, "function restoreMessage(")
	for _, want := range []string{"sustituirán", "se perderán", "no se deshace"} {
		if !strings.Contains(msg, want) {
			t.Errorf("el mensaje de confirmación debe explicar las consecuencias (%q)", want)
		}
	}
	// El botón no llama a la API por sí mismo: solo la delegación abre la confirmación.
	if strings.Count(js, "'/api/ecosystem/backups/restore'") != 1 {
		t.Errorf("la ruta de restaurar debe usarse en un único punto")
	}
	// Mientras corre una operación, el resto de botones quedan deshabilitados.
	for _, marker := range []string{"setLocked(true)", "setLocked(false)", "setBusy(button, busyLabel)", "data-eco-lock"} {
		if !strings.Contains(js, marker) {
			t.Errorf("ecosystem.js no contiene %q", marker)
		}
	}
}

// RF-UIP-05: Ecosistema tiene una franja de salud fija y cinco pestañas con su ruta, y cada
// acción deja su resultado donde se lanzó.
func TestEcosystemTabsAndResultsInPlace(t *testing.T) {
	t.Parallel()
	html := readAsset(t, "index.html")
	start, end := strings.Index(html, `id="view-ecosistema"`), strings.Index(html, `id="view-integraciones"`)
	if start < 0 || end < start {
		t.Fatalf("index.html: no se localiza la vista de Ecosistema")
	}
	view := html[start:end]
	panel := func(tab string) string {
		i := strings.Index(view, `data-eco-panel="`+tab+`"`)
		if i < 0 {
			t.Fatalf("falta el panel %s", tab)
		}
		rest := view[i+1:]
		if j := strings.Index(rest, `data-eco-panel="`); j >= 0 {
			return rest[:j]
		}
		return rest
	}
	contents := map[string][]string{
		"estado":      {`id="btn-eco-sync"`, `id="btn-eco-upgrade"`, `id="btn-eco-check-main"`, `<details id="eco-last"`, `id="eco-topology-body"`},
		"agentes":     {`id="btn-eco-agents-detect"`, `id="eco-agents-body"`},
		"modelos":     {`id="eco-models-body"`},
		"respaldos":   {`id="btn-eco-create-backup"`, `<details id="eco-backups-last"`, `id="eco-backups-body"`},
		"diagnostico": {`id="eco-doctor-body"`, `<details id="eco-doctor-last"`},
	}
	hrefs := map[string]string{"estado": "#/ecosistema", "agentes": "#/ecosistema/agentes", "modelos": "#/ecosistema/modelos", "respaldos": "#/ecosistema/respaldos", "diagnostico": "#/ecosistema/diagnostico"}
	for tab, markers := range contents {
		if !strings.Contains(view, `href="`+hrefs[tab]+`" data-eco-tab="`+tab+`"`) {
			t.Errorf("falta la pestaña %s con la ruta %s", tab, hrefs[tab])
		}
		body := panel(tab)
		for _, m := range markers {
			if !strings.Contains(body, m) {
				t.Errorf("el panel %s no contiene %s", tab, m)
			}
		}
	}
	if strings.Count(view, `data-eco-panel="`) != 5 || strings.Count(view, `data-eco-panel="estado">`) != 1 || strings.Count(view, "hidden>") < 4 {
		t.Errorf("deben existir cinco paneles y solo Estado visible al cargar")
	}
	// La franja de salud está fuera de los paneles: se ve en todas las pestañas.
	if h, tabs, first := strings.Index(view, `id="eco-health"`), strings.Index(view, `id="eco-tabs"`), strings.Index(view, `data-eco-panel="`); h < 0 || h > tabs || h > first {
		t.Errorf("#eco-health debe ir antes de las pestañas y fuera de los paneles")
	}
	if !strings.Contains(view, `id="eco-tab-diag-pill"`) {
		t.Errorf("la pestaña Diagnóstico debe llevar la marca de avisos")
	}

	if main := readAsset(t, "js/main.js"); !strings.Contains(main, "if (route.name === 'ecosistema') enterEcosystem(route);") {
		t.Errorf("main.js debe aplicar la pestaña de la ruta con enterEcosystem")
	}
	js := readAsset(t, "js/screens/ecosystem.js")
	if body := functionBody(t, js, "export function enterEcosystem("); !strings.Contains(body, "aria-current") || !strings.Contains(body, "data-eco-panel") || strings.Contains(body, "api(") {
		t.Errorf("enterEcosystem debe marcar la pestaña y mostrar su panel sin recargar datos")
	}
	if !strings.Contains(functionBody(t, js, "function renderDiagnosisPill("), "healthSummary(") {
		t.Errorf("la marca de Diagnóstico debe salir del resumen del Doctor")
	}
	// Resultados en su sitio: sincronizar y actualizar en «Última operación» de Estado (la caja
	// por defecto), los respaldos en su tarjeta y la instalación en la fila del agente.
	if !strings.Contains(js, "box = $('#eco-last')") {
		t.Errorf("runOperation debe informar por defecto en #eco-last")
	}
	for _, fn := range []string{"async function runBackup(", "async function restoreBackup(", "async function toggleBackupPin("} {
		if !strings.Contains(functionBody(t, js, fn), "box: $('#eco-backups-last')") {
			t.Errorf("%s debe dejar su resultado en la tarjeta Respaldos", fn)
		}
	}
	install := functionBody(t, js, "async function installAgent(")
	if !strings.Contains(install, "box: null") || !strings.Contains(install, "agentFailures.set(") || !strings.Contains(install, "agentFailures.delete(") {
		t.Errorf("installAgent debe dejar el fallo en la fila del agente y limpiarlo al instalar bien")
	}
	if !strings.Contains(functionBody(t, js, "function agentRows("), "agentFailureRow(a)") || !strings.Contains(functionBody(t, js, "function agentFailureRow("), "failureParts(") {
		t.Errorf("la tabla de agentes debe pintar el fallo bajo su fila, con la causa y el detalle")
	}
	if pin := functionBody(t, js, "async function toggleBackupPin("); !strings.Contains(pin, "'/api/ecosystem/backups/pin'") || !strings.Contains(pin, "{ name, pinned }") {
		t.Errorf("toggleBackupPin debe enviar name y pinned a /api/ecosystem/backups/pin")
	}
	if item := functionBody(t, js, "function backupItem("); !strings.Contains(item, "data-pin=") || !strings.Contains(item, "data-eco-lock") || !strings.Contains(item, "backupSourceLabel(") {
		t.Errorf("cada respaldo debe ofrecer Fijar o Soltar, bloqueable, y mostrar su origen")
	}

	// El router se ejecuta con Node: pestaña por ruta, normalización y vuelta a la ruta.
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node no está disponible: se omite la ejecución del router")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "router.mjs"), []byte(readAsset(t, "js/core/router.js")), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `import { parseHash, hrefFor } from './router.mjs';
const out = ['#/ecosistema', '#/ecosistema/agentes', '#/ecosistema/diagnostico', '#/ecosistema/estado', '#/ecosistema/otra', '#/ecosistema/agentes/x']
  .map(h => { const r = parseHash(h); return [r.name, r.tab, r.canonical, hrefFor(r.name, r)].join('|'); });
console.log(JSON.stringify(out));
`
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "run.mjs")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node falló: %v\n%s", err, raw)
	}
	var got []string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, raw)
	}
	want := []string{
		"ecosistema|estado|true|#/ecosistema",
		"ecosistema|agentes|true|#/ecosistema/agentes",
		"ecosistema|diagnostico|true|#/ecosistema/diagnostico",
		"ecosistema|estado|false|#/ecosistema",
		"ecosistema|estado|false|#/ecosistema",
		"ecosistema|agentes|false|#/ecosistema/agentes",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rutas de Ecosistema:\n%s\nse esperaba:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// functionBody devuelve el texto de una función desde su cabecera hasta la siguiente declaración de primer nivel.
func functionBody(t *testing.T, src, header string) string {
	t.Helper()
	start := strings.Index(src, header)
	if start < 0 {
		t.Fatalf("no se encuentra %q", header)
	}
	rest := src[start:]
	if end := strings.Index(rest, "\n}\n"); end >= 0 {
		return rest[:end]
	}
	return rest
}

// La lógica pura de Ecosistema se ejecuta de verdad con Node.
func TestEcosystemLogicRuntime(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node no está disponible: se omite la prueba de ejecución de la lógica de Ecosistema")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ecosystem.mjs"), []byte(readAsset(t, "js/core/ecosystem.js")), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `import * as eco from './ecosystem.mjs';
const checks = [
  { name: 'ok-1', status: 'ok', category: 'agent' },
  { name: 'warn-1', status: 'warning', category: 'tool' },
  { name: 'odd', status: 'degraded', category: 'cloud' },
  { name: 'err-1', status: 'error', category: 'environment' },
  { name: 'warn-2', status: 'warning', category: 'agent' },
  { name: 'ok-2', status: 'ok', category: 'tool' },
];
const out = {};
out.status = ['ok', 'warning', 'error', 'degraded', '', undefined].map(s => eco.statusView(s));
out.category = ['agent', 'tool', 'environment', 'cloud', undefined].map(c => eco.categoryText(c));
out.order = eco.sortChecks(checks).map(c => c.name);
out.orderIsStable = eco.sortChecks(checks).filter(c => c.status === 'warning').map(c => c.name);
out.empty = [eco.sortChecks(null), eco.sortChecks(undefined)];
out.summaryOk = eco.healthSummary({ healthy: true, checks: [{ status: 'ok' }, { status: 'ok' }] });
out.summaryWarn = eco.healthSummary({ healthy: true, checks: [{ status: 'ok' }, { status: 'warning' }] });
out.summaryUnhealthy = eco.healthSummary({ healthy: false, checks: [{ status: 'ok' }] });
out.summaryErr = eco.healthSummary({ healthy: false, checks });
out.summaryNone = eco.healthSummary(null);
out.bytes = [0, undefined, -4, 512, 2048, 1258291, 1073741824].map(b => eco.formatBytes(b));
out.noPhases = [eco.formatEcosystemUpgradeSequence(null), eco.formatEcosystemUpgradeSequence({ output: ['a', 'b'] }), eco.formatEcosystemUpgradeSequence({ message: 'listo' })];
out.restart = eco.formatEcosystemUpgradeSequence({ phases: { upgrade: { status: 'updated', restart_required: true, manual_hint: '' }, sync: { executed: false, skipped_reason: 'restart-required' } } });
out.failed = eco.formatEcosystemUpgradeSequence({ phases: { upgrade: { status: 'failed', error: 'sin red', manual_hint: 'descarga el binario' }, sync: { executed: false, skipped_reason: 'upgrade-failed' } } });
out.both = eco.formatEcosystemUpgradeSequence({ phases: { upgrade: { status: 'up-to-date', output: ['ya está al día'] }, sync: { executed: true, success: true, output: ['4 ficheros'] } } });
out.syncFailed = eco.formatEcosystemUpgradeSequence({ phases: { upgrade: { status: 'ok' }, sync: { executed: true, success: false, error: 'boom' } } });
out.unknownSkip = eco.formatEcosystemUpgradeSequence({ phases: { upgrade: {}, sync: { executed: false, skipped_reason: 'otro' } } });
out.outcome = [
  eco.operationOutcome('sync', { success: true }, false),
  eco.operationOutcome('sync', { success: false }, false),
  eco.operationOutcome('upgrade', { success: true, phases: { upgrade: { restart_required: true } } }, false),
  eco.operationOutcome('upgrade', {}, true),
  eco.operationOutcome('backup', { name: 'x' }, false),
  eco.operationOutcome('upgrade', { success: true, phases: { upgrade: { status: 'skipped', manual_hint: 'go install …' }, sync: { executed: true, success: true } } }, false),
  eco.operationOutcome('upgrade', { success: false, phases: { upgrade: { status: 'skipped' }, sync: { executed: true, success: false } } }, false),
  eco.operationOutcome('upgrade', { success: true, phases: { upgrade: { status: 'succeeded' }, sync: { executed: true, success: true } } }, false),
];
out.labels = eco.OPERATION_LABEL;
const phased = { success: true, phases: { upgrade: { status: 'succeeded' }, sync: { executed: true, success: true } } };
out.jobDone = eco.upgradeJobResult({ phase: 'done', running: false, result: phased }) === phased;
out.jobRestarting = eco.upgradeJobResult({ phase: 'restarting', running: true, result: phased }) === phased;
out.jobNoResult = eco.upgradeJobResult({ phase: 'done', message: 'hecho' });
const failedJob = (job) => { try { eco.upgradeJobResult(job); return null; } catch (err) { return { message: err.message, hint: err.manualHint, phases: !!(err.data && err.data.phases), present: eco.presentUpgradeError(err) }; } };
out.jobFailedPhased = failedJob({ phase: 'failed', message: 'sin red', manual_hint: 'go install …@main', result: { success: false, phases: { upgrade: { status: 'failed', error: 'sin red', manual_hint: '' }, sync: { executed: false, skipped_reason: 'upgrade-failed' } } } });
out.jobFailedSameHint = failedJob({ phase: 'failed', message: 'x', manual_hint: 'descarga', result: { success: false, phases: { upgrade: { status: 'skipped', manual_hint: 'descarga' }, sync: { executed: true, success: false } } } });
out.jobFailedBare = failedJob({ phase: 'failed', message: 'Se perdió la conexión', manual_hint: '' });
out.mainView = [
  eco.mainCheckView({ status: 'update_available', installed: 'v3.9.1-0.x-aaa', latest: 'main@bbb' }),
  eco.mainCheckView({ status: 'up_to_date', current: 'v3.9.1-0.x-bbb', latest: 'main@bbb' }),
  eco.mainCheckView({ status: 'dev_build', current: 'dev' }),
  eco.mainCheckView({ status: 'check_failed', current: 'v3.9.0', latest: 'main@bbb' }),
  eco.mainCheckView({ status: 'check_failed', current: 'v3.9.0' }),
  eco.mainCheckView(null),
].map(v => v.tone + '|' + v.text);
out.visibleAgents = eco.visibleAgents([
  { id: 'claude-code', supported: true, workspace: true, installed: true },
  { id: 'cursor', supported: true, workspace: true, installed: false },
  { id: 'qwen-code', supported: false, workspace: false, installed: false },
  { id: 'github-copilot-cli', supported: true, workspace: false, installed: false },
  { id: 'trae-ide', supported: true, workspace: false, installed: true },
  null,
]).map(a => a.id);
out.visibleAgentsEmpty = [eco.visibleAgents(null), eco.visibleAgents(undefined)].map(l => l.length);
out.failure = [
  eco.failureParts('\n  opencode --version no respondió en 3s\nsalida: x\n'),
  eco.failureParts('una sola línea'),
  eco.failureParts(''),
  eco.failureParts(undefined),
];
out.sources = ['manual', 'install', 'sync', 'upgrade', 'uninstall', '', undefined, 'otro'].map(s => eco.backupSourceLabel(s));
out.restartButton = [
  eco.restartButtonView({ status: 'update_available', update_available: true, latest: 'v3.10.0' }),
  eco.restartButtonView({ status: 'restart_required', installed: 'v3.10.0', current: 'v3.9.1' }),
  eco.restartButtonView({ status: 'update_available', update_available: false }),
  eco.restartButtonView({ status: 'up_to_date' }),
  eco.restartButtonView({ status: 'dev_build' }),
  eco.restartButtonView({ status: 'check_failed' }),
  eco.restartButtonView(null),
].map(v => (v.emphasis ? 'destacado' : 'discreto') + '|' + v.label + '|' + v.title);
console.log(JSON.stringify(out));
`
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "run.mjs")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node falló: %v\n%s", err, raw)
	}
	type view struct {
		Text string `json:"text"`
		Tone string `json:"tone"`
		Icon string `json:"icon"`
	}
	type summary struct {
		Total    int    `json:"total"`
		OK       int    `json:"ok"`
		Warnings int    `json:"warnings"`
		Errors   int    `json:"errors"`
		Other    int    `json:"other"`
		Tone     string `json:"tone"`
		Title    string `json:"title"`
	}
	type outcome struct {
		Tone string `json:"tone"`
		Text string `json:"text"`
	}
	var res struct {
		Status           []view            `json:"status"`
		Category         []string          `json:"category"`
		Order            []string          `json:"order"`
		OrderIsStable    []string          `json:"orderIsStable"`
		Empty            [][]any           `json:"empty"`
		SummaryOK        summary           `json:"summaryOk"`
		SummaryWarn      summary           `json:"summaryWarn"`
		SummaryUnhealthy summary           `json:"summaryUnhealthy"`
		SummaryErr       summary           `json:"summaryErr"`
		SummaryNone      summary           `json:"summaryNone"`
		Bytes            []string          `json:"bytes"`
		NoPhases         []string          `json:"noPhases"`
		Restart          string            `json:"restart"`
		Failed           string            `json:"failed"`
		Both             string            `json:"both"`
		SyncFailed       string            `json:"syncFailed"`
		UnknownSkip      string            `json:"unknownSkip"`
		Outcome          []outcome         `json:"outcome"`
		Labels           map[string]string `json:"labels"`
		JobDone          bool              `json:"jobDone"`
		JobRestarting    bool              `json:"jobRestarting"`
		JobNoResult      struct {
			Success bool   `json:"success"`
			Message string `json:"message"`
		} `json:"jobNoResult"`
		JobFailedPhased   *failedJobView `json:"jobFailedPhased"`
		JobFailedSameHint *failedJobView `json:"jobFailedSameHint"`
		JobFailedBare     *failedJobView `json:"jobFailedBare"`
		MainView          []string       `json:"mainView"`
		VisibleAgents     []string       `json:"visibleAgents"`
		VisibleEmpty      []int          `json:"visibleAgentsEmpty"`
		Failure           []struct {
			Summary string `json:"summary"`
			Detail  string `json:"detail"`
		} `json:"failure"`
		Sources       []string `json:"sources"`
		RestartButton []string `json:"restartButton"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, raw)
	}

	// Traducción al castellano: los valores de la API se mapean y lo desconocido sale tal cual.
	wantStatus := []view{{"Correcto", "ok", "check"}, {"Aviso", "warn", "alert"}, {"Error", "bad", "x"}, {"degraded", "neutral", "info"}, {"Desconocido", "neutral", "info"}, {"Desconocido", "neutral", "info"}}
	for i, w := range wantStatus {
		if res.Status[i] != w {
			t.Errorf("statusView #%d = %+v, se esperaba %+v", i, res.Status[i], w)
		}
	}
	wantCat := []string{"agente", "herramienta", "entorno", "cloud", ""}
	for i, w := range wantCat {
		if res.Category[i] != w {
			t.Errorf("categoryText #%d = %q, se esperaba %q", i, res.Category[i], w)
		}
	}

	// Errores primero, luego avisos, luego lo desconocido y al final lo correcto; estable.
	if got := strings.Join(res.Order, ","); got != "err-1,warn-1,warn-2,odd,ok-1,ok-2" {
		t.Errorf("sortChecks = %s", got)
	}
	if got := strings.Join(res.OrderIsStable, ","); got != "warn-1,warn-2" {
		t.Errorf("sortChecks no es estable: %s", got)
	}
	if len(res.Empty[0]) != 0 || len(res.Empty[1]) != 0 {
		t.Errorf("sortChecks sin lista debe devolver []: %+v", res.Empty)
	}

	// Tono y titular del banner de salud.
	if s := res.SummaryOK; s.Tone != "ok" || s.Title != "Ecosistema saludable" || s.OK != 2 || s.Total != 2 {
		t.Errorf("salud correcta = %+v", s)
	}
	if s := res.SummaryWarn; s.Tone != "warn" || s.Warnings != 1 || s.Errors != 0 {
		t.Errorf("salud con avisos = %+v", s)
	}
	if s := res.SummaryUnhealthy; s.Tone != "warn" {
		t.Errorf("healthy=false sin errores debe avisar, no ser correcto: %+v", s)
	}
	if s := res.SummaryErr; s.Tone != "bad" || s.Title != "Ecosistema con errores" || s.Errors != 1 || s.Warnings != 2 || s.Other != 1 || s.OK != 2 || s.Total != 6 {
		t.Errorf("salud con errores = %+v", s)
	}
	if s := res.SummaryNone; s.Total != 0 || s.Tone != "warn" {
		t.Errorf("sin informe el banner no puede ser «saludable»: %+v", s)
	}

	// Tamaños legibles; sin tamaño del servidor no se inventa ninguno.
	wantBytes := []string{"", "", "", "512 B", "2,0 KB", "1,2 MB", "1,0 GB"}
	for i, w := range wantBytes {
		if res.Bytes[i] != w {
			t.Errorf("formatBytes #%d = %q, se esperaba %q", i, res.Bytes[i], w)
		}
	}

	// Cadena upgrade -> sync: mismos literales que la interfaz anterior.
	if res.NoPhases[0] != "" || res.NoPhases[1] != "a\nb" || res.NoPhases[2] != "listo" {
		t.Errorf("sin fases: %q", res.NoPhases)
	}
	for _, want := range []string{"Fase upgrade: updated — binario axiom reemplazado", "Fase sync: omitida — reinicia axiom para continuar; después ejecuta sync"} {
		if !strings.Contains(res.Restart, want) {
			t.Errorf("restart-required: falta %q en %q", want, res.Restart)
		}
	}
	for _, want := range []string{"Actualización manual requerida: descarga el binario", "Error de upgrade: sin red", "Fase sync: omitida — la fase upgrade falló"} {
		if !strings.Contains(res.Failed, want) {
			t.Errorf("upgrade-failed: falta %q en %q", want, res.Failed)
		}
	}
	for _, want := range []string{"Fase upgrade: up-to-date", "ya está al día", "Fase sync: ejecutada con éxito", "4 ficheros"} {
		if !strings.Contains(res.Both, want) {
			t.Errorf("ambas fases: falta %q en %q", want, res.Both)
		}
	}
	if !strings.Contains(res.SyncFailed, "Fase sync: ejecutada con errores") || !strings.Contains(res.SyncFailed, "Error de sync: boom") {
		t.Errorf("sync fallida: %q", res.SyncFailed)
	}
	if !strings.Contains(res.UnknownSkip, "Fase upgrade: desconocido") || !strings.Contains(res.UnknownSkip, "Fase sync: omitida (otro)") {
		t.Errorf("motivo de omisión desconocido: %q", res.UnknownSkip)
	}

	// Estado de «Última operación». Un upgrade «skipped» no reemplazó axiom: nunca es
	// «correcta»; si además falló sync, manda el error.
	wantOutcome := []outcome{{"ok", "correcta"}, {"bad", "con errores"}, {"warn", "reinicio pendiente"}, {"bad", "con errores"}, {"ok", "correcta"},
		{"warn", "axiom sin actualizar"}, {"bad", "con errores"}, {"ok", "correcta"}}
	if len(res.Outcome) != len(wantOutcome) {
		t.Fatalf("operationOutcome devolvió %d resultados, se esperaban %d", len(res.Outcome), len(wantOutcome))
	}
	for i, w := range wantOutcome {
		if res.Outcome[i] != w {
			t.Errorf("operationOutcome #%d = %+v, se esperaba %+v", i, res.Outcome[i], w)
		}
	}
	if res.Labels["upgrade"] != "upgrade → sync" {
		t.Errorf("la etiqueta del upgrade debe mostrar la cadena upgrade → sync: %q", res.Labels["upgrade"])
	}

	// «Actualizar» en segundo plano: el resultado sale de job.result; un trabajo
	// fallido conserva las fases y la orden manual, sin repetirla si ya la nombran.
	if !res.JobDone || !res.JobRestarting {
		t.Errorf("upgradeJobResult debe devolver job.result al terminar o al reiniciar: done=%v restarting=%v", res.JobDone, res.JobRestarting)
	}
	if !res.JobNoResult.Success || res.JobNoResult.Message != "hecho" {
		t.Errorf("sin result, upgradeJobResult debe construir el DTO con el mensaje: %+v", res.JobNoResult)
	}
	if v := res.JobFailedPhased; v == nil || !v.Phases || v.Hint != "go install …@main" ||
		!strings.Contains(v.Present, "Error de upgrade: sin red") || !strings.Contains(v.Present, "Puedes actualizar a mano con: go install …@main") {
		t.Errorf("trabajo fallido con fases: %+v", v)
	}
	if v := res.JobFailedSameHint; v == nil || strings.Contains(v.Present, "Puedes actualizar a mano") {
		t.Errorf("la orden manual que ya nombran las fases no se repite: %+v", v)
	}
	if v := res.JobFailedBare; v == nil || v.Phases || v.Present != "Se perdió la conexión" {
		t.Errorf("trabajo fallido sin fases: %+v", v)
	}

	// «Buscar en main»: por delante, al día, sin comparar (desarrollo o release) y sin respuesta.
	wantMain := []string{
		"warn|main va por delante: v3.9.1-0.x-aaa → main@bbb. Para instalarlo, elige el canal Main y pulsa Actualizar.",
		"ok|Tu Axiom ya está en la cabeza de main (main@bbb).",
		"neutral|Es una compilación de desarrollo: no se compara con main.",
		"neutral|La cabeza de main es main@bbb. Tu Axiom (v3.9.0) no se compiló desde main y no se puede comparar.",
		"bad|No se pudo consultar main. Inténtalo más tarde.",
		"bad|No se pudo consultar main. Inténtalo más tarde.",
	}
	if len(res.MainView) != len(wantMain) {
		t.Fatalf("mainCheckView devolvió %d resultados, se esperaban %d", len(res.MainView), len(wantMain))
	}
	for i, w := range wantMain {
		if res.MainView[i] != w {
			t.Errorf("mainCheckView #%d = %q, se esperaba %q", i, res.MainView[i], w)
		}
	}

	// Agentes (RF-WEB-14): fuera los no admitidos y los solo globales, salvo que ya estén
	// instalados en el proyecto; sin lista, ninguno.
	if got := strings.Join(res.VisibleAgents, ","); got != "claude-code,cursor,trae-ide" {
		t.Errorf("visibleAgents = %s, se esperaba claude-code,cursor,trae-ide", got)
	}
	if len(res.VisibleEmpty) != 2 || res.VisibleEmpty[0] != 0 || res.VisibleEmpty[1] != 0 {
		t.Errorf("visibleAgents sin lista debe devolver []: %v", res.VisibleEmpty)
	}

	// RF-UIP-05: el fallo en la fila muestra la primera línea y ofrece el detalle solo si
	// hay más.
	if len(res.Failure) != 4 {
		t.Fatalf("failureParts devolvió %d resultados, se esperaban 4", len(res.Failure))
	}
	if f := res.Failure[0]; f.Summary != "opencode --version no respondió en 3s" || f.Detail != "opencode --version no respondió en 3s\nsalida: x" {
		t.Errorf("failureParts con varias líneas = %+v", f)
	}
	if f := res.Failure[1]; f.Summary != "una sola línea" || f.Detail != "" {
		t.Errorf("failureParts con una línea = %+v", f)
	}
	for i, f := range res.Failure[2:] {
		if f.Summary != "" || f.Detail != "" {
			t.Errorf("failureParts vacío #%d = %+v", i, f)
		}
	}
	// RF-UIP-03: el origen de cada respaldo, en castellano; lo desconocido no se inventa.
	if got := strings.Join(res.Sources, ","); got != "Manual,Antes de install,Antes de sync,Antes de upgrade,Antes de uninstall,,," {
		t.Errorf("backupSourceLabel = %s", got)
	}
	if res.Labels["pin"] == "" || res.Labels["unpin"] == "" {
		t.Errorf("fijar y soltar necesitan su etiqueta de operación: %v", res.Labels)
	}

	// RF-UPD-10: el botón de reinicio solo se destaca con una versión nueva o un reinicio
	// pendiente; en el resto de casos, también sin versión conocida, queda discreto.
	if len(res.RestartButton) != 7 {
		t.Fatalf("restartButtonView devolvió %d resultados, se esperaban 7", len(res.RestartButton))
	}
	for i, prefix := range []string{
		"destacado|Reiniciar con la última versión|Instala Axiom v3.10.0",
		"destacado|Reiniciar con la última versión|Axiom ya está instalado en otra versión",
		"discreto|Reiniciar|", "discreto|Reiniciar|", "discreto|Reiniciar|", "discreto|Reiniciar|", "discreto|Reiniciar|",
	} {
		if !strings.HasPrefix(res.RestartButton[i], prefix) {
			t.Errorf("restartButtonView #%d = %q, se esperaba que empezara por %q", i, res.RestartButton[i], prefix)
		}
	}
}

// failedJobView es lo que devuelve el arnés de Node para un trabajo de «Actualizar» fallido.
type failedJobView struct {
	Message string `json:"message"`
	Hint    string `json:"hint"`
	Phases  bool   `json:"phases"`
	Present string `json:"present"`
}

// La comprobación del remoto de specs no se sondea: se dispara al cargar y al volver a primer plano.
func TestRemoteCheckWiring(t *testing.T) {
	t.Parallel()
	over := readAsset(t, "js/core/overview.js")
	if regexp.MustCompile(`POLLED_SOURCES = \[[^\]]*'sync'`).MatchString(over) {
		t.Errorf("'sync' no debe estar en POLLED_SOURCES: el sondeo no consulta el remoto")
	}
	shell := readAsset(t, "js/shell.js")
	for _, marker := range []string{
		"/api/workspace/repos/fetch", "visibilitychange", "addEventListener('focus'", "document.hidden",
		"{ force: true }", "btn-specs-check", "isAutoCheckEnabled",
		"/api/workspace/repos/pull", "/api/workspace/repos/sync-status", "data-repo-pull", "repo-sync-list", "view.canPull",
	} {
		if !strings.Contains(shell, marker) {
			t.Errorf("shell.js no contiene %q", marker)
		}
	}
	html := readAsset(t, "index.html")
	for _, id := range []string{`id="btn-specs-check"`, `id="specs-auto-check"`, `id="specs-check-text"`, `id="repo-sync-list"`} {
		if !strings.Contains(html, id) {
			t.Errorf("index.html no contiene %s", id)
		}
	}
}

// El formato «hace N min» y la preferencia se ejecutan de verdad con Node.
func TestRemoteCheckLogicRuntime(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node no está disponible")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "remotecheck.mjs"), []byte(readAsset(t, "js/core/remotecheck.js")), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `import * as rc from './remotecheck.mjs';
const now = Date.parse('2026-01-01T12:00:00Z');
const ago = (ms) => new Date(now - ms).toISOString();
const out = [
  rc.formatLastFetch('', now), rc.formatLastFetch(undefined, now), rc.formatLastFetch('basura', now),
  rc.formatLastFetch(ago(20000), now), rc.formatLastFetch(ago(7 * 60000), now),
  rc.formatLastFetch(ago(3 * 3600000), now), rc.formatLastFetch(ago(50 * 3600000), now),
  rc.describeRemoteCheck({ last_fetch: ago(60000) }, '', now).text,
  rc.describeRemoteCheck({ last_fetch: ago(60000) }, 'timeout', now).text,
];
const mem = { v: null, getItem() { return this.v; }, setItem(k, v) { this.v = v; } };
out.push(String(rc.isAutoCheckEnabled(mem)));
rc.setAutoCheckEnabled(mem, false); out.push(String(rc.isAutoCheckEnabled(mem)));
rc.setAutoCheckEnabled(mem, true); out.push(String(rc.isAutoCheckEnabled(mem)));
const broken = { getItem() { throw new Error('bloqueado'); }, setItem() { throw new Error('bloqueado'); } };
out.push(String(rc.isAutoCheckEnabled(broken))); rc.setAutoCheckEnabled(broken, false);
const d = (o) => rc.describeRepo(o);
out.push(d({ is_git_repo: true, has_upstream: true }).summary);
const behind = d({ is_git_repo: true, has_upstream: true, behind: 2, ahead: 0, can_pull: true });
out.push(behind.summary + '|' + behind.canPull + '|' + behind.tone);
const noUp = d({ is_git_repo: true, has_upstream: false, blocked_reason: 'La rama no tiene rama remota asociada' });
out.push(noUp.summary + '|' + noUp.reason + '|' + noUp.canPull);
const dirty = d({ is_git_repo: true, has_upstream: true, behind: 1, dirty: true, blocked_reason: 'Hay cambios locales sin confirmar' });
out.push(dirty.summary + '|' + dirty.reason + '|' + dirty.canPull);
out.push(rc.oldestLastFetch([{ has_upstream: true, last_fetch: '2026-01-01T11:00:00Z' }, { has_upstream: true, last_fetch: '2026-01-01T10:00:00Z' }, { has_upstream: false }]));
out.push('[' + rc.oldestLastFetch([{ has_upstream: true, last_fetch: '2026-01-01T11:00:00Z' }, { has_upstream: true }]) + ']');
console.log(JSON.stringify(out));
`
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "run.mjs")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node falló: %v\n%s", err, raw)
	}
	var got []string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, raw)
	}
	want := []string{
		"nunca comprobado", "nunca comprobado", "nunca comprobado",
		"comparado con el remoto hace menos de un minuto", "comparado con el remoto hace 7 min",
		"comparado con el remoto hace 3 h", "comparado con el remoto hace 2 d",
		"comparado con el remoto hace 1 min", "no se pudo comprobar",
		"true", "false", "true", "true",
		"al día", "↓2 ↑0|true|warn", "sin comparar|La rama no tiene rama remota asociada|false",
		"↓1 ↑0|Hay cambios locales sin confirmar|false", "2026-01-01T10:00:00Z", "[]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("remotecheck:\n%s\nse esperaba:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Los remedios del Doctor con acción se ejecutan desde un botón: las que escriben piden
// confirmación, el resultado va a su caja «Resultado» bajo la tabla y se vuelve a diagnosticar.
func TestDoctorRemedyActionsUI(t *testing.T) {
	t.Parallel()
	js := readAsset(t, "js/screens/ecosystem.js")
	html := readAsset(t, "index.html")
	if !strings.Contains(html, `<details id="eco-doctor-last"`) {
		t.Errorf("falta la caja de resultado del Doctor")
	}
	if !strings.Contains(js, "data-doctor-action=") || !strings.Contains(js, "c.actions") {
		t.Errorf("la tabla del Doctor debe pintar un botón por cada acción que ofrece el servidor")
	}
	run := functionBody(t, js, "async function runDoctorAction(")
	for _, marker := range []string{"data-doctor-confirm", "confirmDialog(", "/api/ecosystem/doctor/action", "box: $('#eco-doctor-last')", "title: 'Resultado'", "refreshOverview(['doctor'], { force: true })"} {
		if !strings.Contains(run, marker) {
			t.Errorf("runDoctorAction no contiene %q", marker)
		}
	}
	if !strings.Contains(js, "'#eco-doctor-body').addEventListener('click'") {
		t.Errorf("los botones del Doctor deben engancharse por delegación en #eco-doctor-body")
	}
	label := readAsset(t, "js/core/ecosystem.js")
	if !strings.Contains(label, "'skill-check'") || !strings.Contains(label, "'skill-index-refresh'") {
		t.Errorf("OPERATION_LABEL debe nombrar las acciones del Doctor")
	}
}

// F1-2: el Doctor no se sondea cada 60 s (arranca el MCP de Engram); se pide al entrar en Ecosistema
// y se fuerza al volver a diagnosticar y tras una operación. Al volver a la pestaña se refrescan las
// fuentes del sondeo sin esperar al siguiente ciclo.
func TestDoctorLeavesThePollingAndTheTabRefreshes(t *testing.T) {
	t.Parallel()
	over := readAsset(t, "js/core/overview.js")
	if regexp.MustCompile(`POLLED_SOURCES = \[[^\]]*'doctor'`).MatchString(over) {
		t.Errorf("'doctor' no debe estar en POLLED_SOURCES")
	}
	if !strings.Contains(over, "?force=1") || !strings.Contains(over, "{ force = false } = {}") {
		t.Errorf("refreshOverview debe aceptar { force } y pedir ?force=1")
	}
	shell := readAsset(t, "js/shell.js")
	if !regexp.MustCompile(`addEventListener\('visibilitychange', \(\) => \{\s*if \(document\.hidden \|\| isSessionLost\(\)\) return;\s*refreshOverview\(POLLED_SOURCES\);`).MatchString(shell) {
		t.Errorf("shell.js debe refrescar POLLED_SOURCES al volver a la pestaña")
	}
	eco := readAsset(t, "js/screens/ecosystem.js")
	if !strings.Contains(functionBody(t, eco, "export function enterEcosystem("), "refreshOverview(['doctor'])") {
		t.Errorf("enterEcosystem debe pedir el Doctor al entrar")
	}
	if !strings.Contains(functionBody(t, eco, "async function diagnose("), "refreshOverview(['doctor'], { force: true })") {
		t.Errorf("«Volver a diagnosticar» debe forzar el Doctor")
	}
	if !strings.Contains(eco, "const refreshAfterChange = () => Promise.all([loadBackups(), refreshOverview(['doctor'], { force: true })]);") {
		t.Errorf("tras una operación el Doctor debe forzarse")
	}
}
