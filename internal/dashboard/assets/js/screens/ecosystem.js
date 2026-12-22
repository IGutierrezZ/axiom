// Ecosistema (#/ecosistema): una franja fija con la salud de Axiom y cinco pestañas, cada una
// con su ruta (#/ecosistema/<pestaña>): Estado (sincronizar, actualizar y topología), Agentes,
// Modelos, Respaldos y Diagnóstico (Axiom Doctor).
//
// - El Doctor sale de la caché de Inicio (overview.js): no se consulta dos veces y
//   «Volver a diagnosticar» la actualiza, igual que la insignia de la barra lateral. La
//   pestaña Diagnóstico lleva la cuenta de avisos y errores.
// - Cada bloque carga y falla por separado: uno que falle no vacía la página. Cambiar de
//   pestaña no recarga nada.
// - Las operaciones deshabilitan sus botones mientras corren y dejan su resultado donde se
//   lanzaron (solo las hechas en esta sesión de la página): sincronizar y actualizar en
//   «Última operación» de Estado; crear, restaurar, fijar y soltar respaldos en la tarjeta
//   Respaldos; un fallo al instalar un agente, en una fila bajo ese agente.
// - Restaurar un respaldo pide confirmación explícita antes de llamar a la API. Los
//   respaldos creados aquí nacen fijados (la rotación no los borra); «Soltar» los devuelve a
//   la rotación y «Fijar» protege cualquier otro.
// - «Actualizar» admite una versión vX.Y.Z: lleva Axiom a ella, también a una anterior, como
//   `axiom upgrade --to`, tras confirmar con el aviso de los proyectos registrados cuya
//   axiom.min_version queda por encima.
// - Ramas y worktrees (INC-25, C-06-e): la política de ramas y las preferencias personales de
//   worktree ya no se pintan aquí: se ven y se editan en Ajustes del proyecto (#/ajustes), a la
//   que enlaza la tarjeta Topología.
// - Agentes (C-06-g): los agentes que se pueden usar en el proyecto, con dos marcas
//   (detectado en el equipo e instalado en el proyecto) y un botón «Instalar» en los que
//   faltan; los no admitidos y los que solo tienen configuración global no se listan.
//   «Detectar de nuevo» vuelve a consultarlos. Instalar pide confirmación (escribe en el
//   repositorio y, según el agente, en la carpeta de usuario).

import { api, escapeHtml } from '../core/api.js';
import { $, $all, badge, confirmDialog, promptDialog, setBusy, stateEmpty, stateError, stateLoading, statusPill, tableWrap, toast } from '../core/components.js';
import {
  OPERATION_LABEL, backupSourceLabel, doctorSections, failureParts, formatBytes, formatEcosystemUpgradeSequence, healthSummary,
  mainCheckView, operationOutcome, presentUpgradeError, sortChecks, statusView, upgradeJobResult, upgradeVersionConfirm, upgradeVersionInput,
  visibleAgents
} from '../core/ecosystem.js';
import { formatDateTime, plural } from '../core/format.js';
import { icon } from '../core/icons.js';
import { bindModelsEditor, modelsHtml } from './ecosystem-models.js';
import { refreshOverview } from '../core/overview.js';
import { topologyLabel } from '../core/projectform.js';
import { on, state } from '../core/state.js';
import { startEcosystemUpgrade } from '../update.js';

let busy = false;        // una operación (o restauración) en curso: bloquea las demás
let diagnosing = false;  // «Volver a diagnosticar» en curso
let shownDoctor = null;  // última entrada de la caché pintada, para no repintar sin cambios
let backups = [];

const lockable = () => document.querySelectorAll('#view-ecosistema [data-eco-lock]');

function setLocked(locked) {
  busy = locked;
  lockable().forEach(el => { el.disabled = locked; });
}

// ---- Salud y Doctor (desde la caché) -------------------------------------------------------

const BANNER_ICON = { ok: 'shield', warn: 'alert', bad: 'x' };

function bannerButton() {
  return `<button type="button" class="btn" id="btn-eco-diagnose"${diagnosing ? ' disabled aria-busy="true"' : ''}>${icon('refresh', 16)}${diagnosing ? 'Diagnosticando…' : 'Volver a diagnosticar'}</button>`;
}

function banner(entry) {
  if (!entry.data) {
    if (entry.status === 'error') {
      return `<div class="eco-banner is-bad" role="alert"><span class="eco-banner-icon" aria-hidden="true">${icon('x', 20)}</span><div class="eco-banner-text"><span class="eco-banner-title">No se pudo ejecutar el diagnóstico</span><span class="eco-banner-sub">${escapeHtml(entry.error)}</span></div>${bannerButton()}</div>`;
    }
    return `<div class="eco-banner" role="status"><span class="eco-banner-icon" aria-hidden="true"><span class="spinner"></span></span><div class="eco-banner-text"><span class="eco-banner-title">Comprobando el ecosistema…</span><span class="eco-banner-sub">Axiom Doctor está revisando agentes, herramientas y entorno.</span></div></div>`;
  }
  const sum = healthSummary(entry.data);
  const parts = [sum.total === 0 ? 'Sin comprobaciones' : `${sum.ok} de ${sum.total} comprobaciones correctas`];
  if (sum.warnings > 0) parts.push(plural(sum.warnings, 'aviso', 'avisos'));
  if (sum.errors > 0) parts.push(plural(sum.errors, 'error', 'errores'));
  if (sum.other > 0) parts.push(plural(sum.other, 'estado desconocido', 'estados desconocidos'));
  const when = formatDateTime(entry.data.timestamp);
  if (when) parts.push(`diagnóstico: ${when}`);
  const stale = entry.status === 'error' ? `<span class="eco-banner-sub text-bad" role="alert">No se pudo actualizar el diagnóstico: ${escapeHtml(entry.error)}</span>` : '';
  return `<div class="eco-banner is-${sum.tone}" role="status"><span class="eco-banner-icon" aria-hidden="true">${icon(BANNER_ICON[sum.tone], 20)}</span><div class="eco-banner-text"><span class="eco-banner-title">${escapeHtml(sum.title)}</span><span class="eco-banner-sub">${escapeHtml(parts.join(' · '))}</span>${stale}</div>${bannerButton()}</div>`;
}

// doctorRecommendation pinta el remedio del check y, si el servidor ofrece acciones para él, un
// botón por acción (lista cerrada del servidor; sin acciones el remedio es manual y no hay botón).
function doctorRecommendation(c) {
  if (!c.recommendation) return '<span class="dim">—</span>';
  const actions = Array.isArray(c.actions) ? c.actions : [];
  const buttons = actions.map(a => `<button type="button" class="btn btn-sm" data-eco-lock data-doctor-action="${escapeHtml(a.id)}" data-doctor-label="${escapeHtml(a.label)}" data-doctor-confirm="${a.needs_confirmation ? '1' : '0'}">${escapeHtml(a.label)}</button>`).join(' ');
  return `${escapeHtml(c.recommendation)}${buttons ? `<div class="eco-doctor-actions">${buttons}</div>` : ''}`;
}

function doctorRows(checks) {
  return checks.map(c => {
    const view = statusView(c.status);
    return `<tr class="${c.status === 'warning' ? 'is-warn' : c.status === 'error' ? 'is-bad' : ''}">
      <th scope="row" class="mono eco-name">${escapeHtml(c.name)}</th>
      <td>${statusPill(view.tone, view.text)}</td>
      <td class="eco-details">${escapeHtml(c.details)}</td>
      <td>${doctorRecommendation(c)}</td>
    </tr>`;
  }).join('');
}

function doctorBody(entry) {
  if (!entry.data) {
    return entry.status === 'error' ? stateError(entry.error, 'No se pudo cargar el diagnóstico') : stateLoading('Cargando el diagnóstico del sistema…');
  }
  const checks = sortChecks(entry.data.checks);
  if (checks.length === 0) return stateEmpty('Sin diagnósticos', 'Axiom Doctor no devolvió ninguna comprobación.', 'pulse');
  return doctorSections(checks).map(section => {
    const where = section.key === 'project' && entry.data.project ? ` · ${escapeHtml(entry.data.project)}` : '';
    const head = `<h3 class="eco-doctor-section">${escapeHtml(section.title)}${where}</h3>`;
    if (section.checks.length === 0) return head + stateEmpty('Sin comprobaciones', section.hint, 'pulse');
    return head + tableWrap(`<table class="data-table eco-doctor"><thead><tr><th>Componente</th><th>Estado</th><th>Detalle</th><th>Recomendación</th></tr></thead><tbody>${doctorRows(section.checks)}</tbody></table>`, section.title);
  }).join('');
}

function renderDoctor(force = false) {
  const entry = state.overview.doctor;
  if (!entry || (entry === shownDoctor && force !== true)) return;
  shownDoctor = entry;
  $('#eco-health').innerHTML = banner(entry);
  $('#eco-doctor-body').innerHTML = doctorBody(entry);
  const total = entry.data && Array.isArray(entry.data.checks) ? entry.data.checks.length : 0;
  $('#eco-doctor-count').textContent = entry.data ? plural(total, 'comprobación', 'comprobaciones') : '';
  renderDiagnosisPill(entry);
}

// renderDiagnosisPill marca la pestaña Diagnóstico con los avisos y errores del Doctor, para
// que se vean sin abrirla.
function renderDiagnosisPill(entry) {
  const pill = $('#eco-tab-diag-pill');
  const sum = entry.data ? healthSummary(entry.data) : null;
  const issues = sum ? sum.warnings + sum.errors : 0;
  pill.hidden = issues === 0;
  if (issues === 0) return;
  pill.className = `tab-pill tab-pill-${sum.errors > 0 ? 'bad' : 'warn'}`;
  pill.textContent = String(issues);
  pill.title = [sum.errors ? plural(sum.errors, 'error', 'errores') : '', sum.warnings ? plural(sum.warnings, 'aviso', 'avisos') : ''].filter(Boolean).join(' y ');
}

// ---- Pestañas ------------------------------------------------------------------------------

// enterEcosystem muestra la pestaña de la ruta (#/ecosistema/<pestaña>; sin pestaña, Estado).
// Solo cambia lo visible: los datos ya están cargados, salvo el Doctor, que no se sondea (F1-2) y se
// pide al entrar; el servidor lo sirve de su diagnóstico de los últimos 5 minutos.
export function enterEcosystem(route) {
  refreshOverview(['doctor']);
  const tab = (route && route.tab) || 'estado';
  $all('#eco-tabs .tab-link').forEach(link => {
    if (link.getAttribute('data-eco-tab') === tab) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  });
  $all('#view-ecosistema [data-eco-panel]').forEach(panel => {
    panel.hidden = panel.getAttribute('data-eco-panel') !== tab;
  });
}

async function diagnose() {
  if (diagnosing) return;
  diagnosing = true;
  renderDoctor(true);
  try {
    await refreshOverview(['doctor'], { force: true });
  } finally {
    diagnosing = false;
    renderDoctor(true);
  }
}

// ---- Topología ---------------------------------------------------------------------------

function roleItem(id, role) {
  const policy = role.gate_policy || 'blocking';
  const tech = (role.tech || []).join(', ');
  const repos = (role.repositories || []).join(', ') || '.';
  const name = role.name && role.name !== id ? `<span class="eco-role-name">${escapeHtml(role.name)}</span>` : '';
  return `<li class="eco-role">
    <div class="eco-role-head"><span class="mono eco-role-id">${escapeHtml(id)}</span>${name}<span class="eco-policy is-${escapeHtml(policy)}">${escapeHtml(policy)}</span></div>
    <div class="eco-role-meta"><span class="dim">Repositorios</span><code>${escapeHtml(repos)}</code>${tech ? `<span class="dim">Tecnologías</span><span>${escapeHtml(tech)}</span>` : ''}</div>
  </li>`;
}

function topologyHtml(ws) {
  const status = ws.compliant ? statusPill('ok', 'Conforme') : statusPill('warn', ws.is_configured ? 'No conforme' : 'Sin configurar');
  const note = !ws.compliant && ws.message ? `<p class="eco-note">${escapeHtml(ws.message)}</p>` : '';
  const roles = ws.roles ? Object.entries(ws.roles).sort(([a], [b]) => a.localeCompare(b)) : [];
  const list = roles.length === 0
    ? stateEmpty('No hay roles declarados', 'Declara roles en axiom.yaml para ver aquí su política y sus repositorios.', 'users')
    : `<ul class="eco-roles" aria-label="Roles y repositorios">${roles.map(([id, r]) => roleItem(id, r)).join('')}</ul>`;
  return `<div class="eco-pad">
    <dl class="eco-dl">
      <dt>Workspace</dt><dd class="mono">${escapeHtml(ws.name || '—')}</dd>
      <dt>Topología</dt><dd>${escapeHtml(topologyLabel(ws.topology) || '—')}</dd>
      <dt>Repo de specs</dt><dd class="mono">${escapeHtml(ws.specs_repository || 'openspec/')}</dd>
      <dt>Estado</dt><dd>${status}</dd>
    </dl>${note}
    <p class="eco-note">La política de ramas y los ajustes por repositorio se ven y se editan en <a class="link-btn" href="#/ajustes">Ajustes del proyecto</a>.</p>
    <h3 class="eco-sub">Roles</h3>${list}
  </div>`;
}

async function loadTopology() {
  const body = $('#eco-topology-body');
  try {
    body.innerHTML = topologyHtml(await api('/api/workspace'));
  } catch (err) {
    console.error(err);
    body.innerHTML = `<div class="eco-pad">${stateError(err.message, 'No se pudo cargar la topología')}</div>`;
  }
}

// ---- Modelos -----------------------------------------------------------------------------

async function loadModels() {
  const body = $('#eco-models-body');
  try {
    const data = (await api('/api/ecosystem/models')) || {};
    $('#eco-persona').textContent = data.active_persona || '—';
    if (data.adapters_error) {
      body.innerHTML = `<div class="eco-pad">${stateError(data.adapters_error, 'No se pudo leer el estado del proyecto')}</div>`;
      return;
    }
    body.innerHTML = modelsHtml(data.adapters);
  } catch (err) {
    console.error(err);
    body.innerHTML = `<div class="eco-pad">${stateError(err.message, 'No se pudieron cargar los modelos')}</div>`;
  }
}

// ---- Agentes del proyecto ----------------------------------------------------------------

let agentsView = null;   // última respuesta de /api/agents, para la confirmación de instalar

const AGENTS_INTRO = 'Solo se listan los agentes que se pueden instalar en el proyecto. Detectado: el agente está en este equipo (su programa o su configuración de usuario); Axiom solo configura agentes detectados. En el proyecto: figura en .axiom/state.json del proyecto activo, que es lo que sincroniza axiom sync.';

function agentMark(on) {
  return on ? statusPill('ok', 'sí') : '<span class="dim">no</span>';
}

// agentAction decide qué ofrece cada fila: nada si ya está instalado, el motivo si no está
// en el equipo y el botón en el resto. La tabla solo lista agentes que se pueden instalar en el proyecto (visibleAgents).
function agentAction(a, project) {
  if (a.installed) return '<span class="dim">—</span>';
  if (!project) return '<span class="eco-note">Abre un proyecto de Axiom para instalarlo.</span>';
  if (!a.detected) return '<span class="eco-note">Instala antes el agente en este equipo.</span>';
  return `<button type="button" class="btn btn-sm" data-install-agent="${escapeHtml(a.id)}" data-eco-lock${busy ? ' disabled' : ''} aria-label="Instalar ${escapeHtml(a.name)} en el proyecto">${icon('download', 14)}Instalar</button>`;
}

// agentFailures guarda, por agente, el último intento de instalar que no acabó bien en esta
// página, para pintarlo bajo su fila hasta que se instale bien o se recargue la página.
const agentFailures = new Map();

function agentFailureRow(a) {
  const failure = agentFailures.get(a.id);
  if (!failure) return '';
  const { summary, detail } = failureParts(failure.text);
  const lead = failure.tone === 'bad' ? 'No se pudo instalar' : 'Instalado con avisos';
  const more = detail ? `<details><summary>Ver detalle</summary><pre>${escapeHtml(detail)}</pre></details>` : '';
  return `<tr class="eco-row-error${failure.tone === 'bad' ? '' : ' is-warn'}" data-agent-failure="${escapeHtml(a.id)}">
      <td colspan="4"><p class="eco-error-line" role="alert">${escapeHtml(lead)}${summary ? `: ${escapeHtml(summary)}` : ''}</p>${more}</td>
    </tr>`;
}

function agentRows(list, project) {
  return list.map(a => `<tr>
      <th scope="row">${escapeHtml(a.name)} <code class="dim">${escapeHtml(a.id)}</code></th>
      <td>${agentMark(a.detected)}</td>
      <td>${agentMark(a.installed)}</td>
      <td>${agentAction(a, project)}</td>
    </tr>${agentFailureRow(a)}`).join('');
}

// agentsNotice explica lo que condiciona la lista: el estado ilegible, una carpeta que
// no es un proyecto o un proyecto que aún no registra sus agentes.
function agentsNotice(view) {
  if (view.state_error) return `<p class="eco-note text-bad" role="alert">${escapeHtml(view.state_error)}</p>`;
  if (!view.project) return '<p class="eco-note">La carpeta activa no es un proyecto de Axiom: abre o da de alta uno para instalar agentes en él.</p>';
  if (!view.recorded) {
    return '<p class="eco-note">El proyecto aún no registra sus agentes: axiom sync trabaja con los que detecta en tu carpeta de usuario sin guardarlos, y axiom doctor avisa en state:json. Instala aquí los que uses para registrarlos en el proyecto.</p>';
  }
  return '';
}

async function loadAgents() {
  const body = $('#eco-agents-body');
  try {
    agentsView = (await api('/api/agents')) || {};
    const list = visibleAgents(agentsView.agents);
    const installed = list.filter(a => a.installed).length;
    $('#eco-agents-count').textContent = agentsView.recorded ? `${plural(installed, 'instalado', 'instalados')} en el proyecto` : 'sin registrar en el proyecto';
    const table = `<table class="data-table eco-agents"><thead><tr><th>Agente</th><th>Detectado</th><th>En el proyecto</th><th>Acción</th></tr></thead><tbody>${agentRows(list, agentsView.project)}</tbody></table>`;
    body.innerHTML = `<div class="eco-pad"><p class="eco-note">${escapeHtml(AGENTS_INTRO)}</p>${agentsNotice(agentsView)}</div>${tableWrap(table, 'Agentes del proyecto')}`;
  } catch (err) {
    console.error(err);
    $('#eco-agents-count').textContent = '';
    body.innerHTML = `<div class="eco-pad">${stateError(err.message, 'No se pudieron cargar los agentes')}</div>`;
  }
}

// redetectAgents responde a «Detectar de nuevo»: GET /api/agents detecta en cada consulta,
// así que basta con volver a pedirla; solo se repinta el bloque de Agentes.
async function redetectAgents(button) {
  const restore = setBusy(button, 'Detectando…');
  try {
    await loadAgents();
  } finally {
    restore();
  }
}

// installMessage avisa, antes de ejecutar, de dónde escribe la instalación.
function installMessage(a, root) {
  return `Vas a instalar ${a.name} en el proyecto ${root || 'activo'}, igual que «axiom install --scope workspace --agent ${a.id}». Se escriben su configuración y sus reglas en el repositorio y se añade a .axiom/state.json del proyecto, sin quitar los agentes ya registrados. Según el agente, también se escribe en tu carpeta de usuario (la huella de máquina que declara axiom install). Revisa los cambios con git antes de confirmarlos.`;
}

async function installAgent(button) {
  const id = button.getAttribute('data-install-agent');
  const list = (agentsView && Array.isArray(agentsView.agents)) ? agentsView.agents : [];
  const a = list.find(item => item.id === id) || { id, name: id };
  const ok = await confirmDialog({ title: 'Instalar agente', message: installMessage(a, agentsView && agentsView.project_root), confirmLabel: `Instalar ${a.name}` });
  if (!ok) return;
  const outcome = await runOperation({
    kind: 'install', button, busyLabel: 'Instalando…', progress: `Ejecutando axiom install --scope workspace --agent ${id}…`,
    run: () => api('/api/agents/install', { body: { agent: id } }),
    present: data => data.message || `${a.name} instalado en el proyecto.`,
    presentError: err => [err.data && err.data.message, err.message].filter(Boolean).join('\n'),
    // El resultado va a la fila del agente, no a «Última operación» de Estado.
    box: null,
    onDone: (result, text) => {
      if (result.tone === 'ok') agentFailures.delete(id);
      else agentFailures.set(id, { tone: result.tone, text });
    },
    refresh: () => Promise.all([loadAgents(), loadModels(), refreshAfterChange()])
  });
  if (outcome) toast(outcome.tone === 'bad' ? `No se pudo instalar ${a.name}` : `${a.name} instalado en el proyecto`, outcome.tone === 'bad' ? 'bad' : 'ok');
}

// ---- Respaldos ---------------------------------------------------------------------------

function backupItem(b) {
  const when = formatDateTime(b.created);
  const size = formatBytes(b.size_bytes);
  const files = Array.isArray(b.files) && b.files.length > 0 ? plural(b.files.length, 'archivo', 'archivos') : '';
  const meta = [backupSourceLabel(b.source), when, size, files].filter(Boolean).map(escapeHtml);
  const disabled = busy ? ' disabled' : '';
  const pin = b.pinned
    ? `<button type="button" class="btn btn-sm btn-ghost" data-pin="${escapeHtml(b.name)}" data-pinned="false" data-eco-lock${disabled} title="Lo devuelve a la rotación: se borrará cuando haya 5 respaldos sin fijar más recientes." aria-label="Soltar el respaldo ${escapeHtml(b.name)}">${icon('pin', 14)}Soltar</button>`
    : `<button type="button" class="btn btn-sm btn-ghost" data-pin="${escapeHtml(b.name)}" data-pinned="true" data-eco-lock${disabled} title="Lo saca de la rotación: no se borrará hasta que lo sueltes." aria-label="Fijar el respaldo ${escapeHtml(b.name)}">${icon('pin', 14)}Fijar</button>`;
  return `<li class="eco-backup">
    <div class="eco-backup-main">
      <span class="eco-backup-title">${escapeHtml(b.description || 'Sin descripción')}${b.pinned ? ` ${badge('accent', 'Fijado', 'pin')}` : ''}</span>
      <span class="eco-backup-meta">${meta.join(' · ')}${meta.length ? ' · ' : ''}<code title="Identificador del respaldo">${escapeHtml(b.name)}</code></span>
    </div>
    <div class="eco-backup-actions">
      ${pin}
      <button type="button" class="btn btn-sm" data-restore="${escapeHtml(b.name)}" data-eco-lock${disabled} aria-label="Restaurar el respaldo ${escapeHtml(b.name)}">Restaurar</button>
    </div>
  </li>`;
}

async function loadBackups() {
  const body = $('#eco-backups-body');
  try {
    backups = ((await api('/api/ecosystem/backups')) || []).slice();
    backups.sort((a, b) => String(b.created).localeCompare(String(a.created)));
    $('#eco-backups-count').textContent = plural(backups.length, 'respaldo', 'respaldos');
    body.innerHTML = backups.length === 0
      ? `<div class="eco-pad">${stateEmpty('Sin respaldos', 'Aún no hay respaldos en ~/.axiom/backups. Crea uno antes de hacer cambios grandes.', 'archive')}</div>`
      : `<ul class="eco-backups" aria-label="Respaldos disponibles">${backups.map(backupItem).join('')}</ul>`;
  } catch (err) {
    console.error(err);
    $('#eco-backups-count').textContent = '';
    body.innerHTML = `<div class="eco-pad">${stateError(err.message, 'No se pudieron cargar los respaldos')}</div>`;
  }
}

export async function loadEcosystem() {
  // El Doctor lo refresca la caché (overview.js) junto con Actualizar.
  await Promise.all([loadTopology(), loadAgents(), loadModels(), loadBackups()]);
}

// ---- Última operación ----------------------------------------------------------------------

// renderLast pinta el resultado de una operación en su caja (<details> con resumen y salida):
// la de Estado para sincronizar y actualizar, la de Respaldos para crear, restaurar, fijar y
// soltar.
function renderLast(box, { kind, at, running = false, outcome = null, text = '', title = 'Última operación' }) {
  box.hidden = false;
  const pill = running ? statusPill('neutral', 'en curso') : statusPill(outcome.tone, outcome.text);
  const tone = running ? '' : outcome.tone === 'ok' ? 'ok' : outcome.tone === 'bad' ? 'error' : '';
  box.querySelector('[data-role="summary"]').innerHTML = `<span class="eco-last-title">${escapeHtml(title)}</span><code>${escapeHtml(OPERATION_LABEL[kind])}</code>${pill}<span class="eco-last-time">${escapeHtml(formatDateTime(at))}</span>`;
  const out = box.querySelector('[data-role="out"]');
  out.textContent = text;
  if (tone) out.setAttribute('data-state', tone);
  else out.removeAttribute('data-state');
  box.open = true;
}

function announce(text) {
  const live = $('#eco-announce');
  if (live) live.textContent = text;
}

// runOperation ejecuta una operación del servidor: bloquea el resto, muestra el progreso,
// deja el resultado donde se lanzó y refresca lo que pudo cambiar. box es la caja de
// resultado (por defecto «Última operación» de Estado; null si el resultado va en otro
// sitio) y onDone recibe el resultado para pintarlo fuera de una caja (la fila de un agente).
async function runOperation({ kind, button, busyLabel, progress, run, present, presentError, refresh, box = $('#eco-last'), title, onDone = null }) {
  if (busy) return;
  setLocked(true);
  const restore = setBusy(button, busyLabel);
  const at = new Date().toISOString();
  if (box) renderLast(box, { kind, at, running: true, text: progress, title });
  announce(`${busyLabel} ${progress}`);
  let outcome;
  let text;
  try {
    const data = await run();
    outcome = operationOutcome(kind, data, false);
    text = present(data);
  } catch (err) {
    outcome = operationOutcome(kind, err.data, true);
    text = presentError(err);
  }
  restore();
  setLocked(false);
  if (box) renderLast(box, { kind, at, outcome, text, title });
  if (onDone) onDone(outcome, text);
  announce(`Operación ${OPERATION_LABEL[kind]} terminada: ${outcome.text}.`);
  await refresh();
  return outcome;
}

// Tras una operación el estado cambió: el Doctor se vuelve a ejecutar, sin su diagnóstico guardado.
const refreshAfterChange = () => Promise.all([loadBackups(), refreshOverview(['doctor'], { force: true })]);

function runSync(button) {
  return runOperation({
    kind: 'sync', button, busyLabel: 'Sincronizando…', progress: 'Ejecutando axiom sync --scope=workspace…',
    run: () => api('/api/ecosystem/sync', { body: { scope: 'workspace' } }),
    present: data => (data.output || []).join('\n') || data.message || 'Sincronización terminada.',
    presentError: err => [((err.data && err.data.output) || []).join('\n'), err.message].filter(Boolean).join('\n'),
    refresh: refreshAfterChange
  });
}

// DOCTOR_ACTION_CONFIRM dice qué cambia cada acción de remedio que pide confirmación.
const DOCTOR_ACTION_CONFIRM = {
  'skill-index-refresh': 'Regenerará el índice derivado de skills (axiom skill index refresh). No modifica el contenido de ninguna skill.',
  sync: 'Sincronizará las configuraciones y reglas de los agentes del proyecto abierto (axiom sync --scope workspace): reescribe ficheros gestionados por Axiom en el repositorio.'
};

// runDoctorAction lanza una acción de remedio del Doctor; el servidor solo acepta su lista cerrada.
// El resultado va a la caja «Resultado» bajo la tabla y, al terminar, se vuelve a diagnosticar
// para refrescar la tabla.
async function runDoctorAction(button) {
  const id = button.getAttribute('data-doctor-action');
  const label = button.getAttribute('data-doctor-label') || id;
  if (button.getAttribute('data-doctor-confirm') === '1') {
    const ok = await confirmDialog({ title: label, message: DOCTOR_ACTION_CONFIRM[id] || `Se ejecutará: ${label}.`, confirmLabel: label });
    if (!ok) return;
  }
  await runOperation({
    kind: id, button, busyLabel: 'Ejecutando…', progress: `Ejecutando ${OPERATION_LABEL[id] || id}…`,
    run: () => api('/api/ecosystem/doctor/action', { body: { action: id } }),
    present: data => (data.output || []).join('\n') || data.message || 'Acción terminada.',
    presentError: err => [((err.data && err.data.output) || []).join('\n'), err.message].filter(Boolean).join('\n'),
    box: $('#eco-doctor-last'), title: 'Resultado',
    refresh: () => refreshOverview(['doctor'], { force: true })
  });
}

// runUpgrade responde a «Actualizar». Con el campo «Versión» vacío actualiza a la última
// del canal; con una versión vX.Y.Z lleva Axiom a ella (como `axiom upgrade --to`), antes
// pide confirmación con el aviso de los proyectos cuya axiom.min_version queda por encima.
async function runUpgrade(button) {
  if (busy) return;
  const channel = $('#select-eco-channel').value || 'stable';
  const field = $('#input-eco-version');
  const target = upgradeVersionInput(field && field.value);
  if (target.error) {
    toast(target.error, 'bad');
    field.focus();
    return;
  }
  if (target.version) {
    let check;
    try {
      check = await api(`/api/ecosystem/upgrade/min-version?version=${encodeURIComponent(target.version)}`);
    } catch (err) {
      check = { error: err.message };
    }
    if (!(await confirmDialog(upgradeVersionConfirm(target.version, check)))) return;
  }
  return runOperation({
    kind: 'upgrade', button, busyLabel: 'Actualizando…',
    progress: target.version ? `Llevando Axiom a ${target.version}…` : `Comprobando y actualizando herramientas en el canal ${channel}…`,
    // La cadena corre en el trabajo en segundo plano del servidor, como «Reiniciar con
    // la última versión»: la petición no espera a que termine. Si Axiom se sustituye,
    // el dashboard se relanza y la página se recarga sola.
    run: () => startEcosystemUpgrade(channel, target.version).then(upgradeJobResult),
    present: data => formatEcosystemUpgradeSequence(data),
    // Un trabajo fallido conserva las fases en err.data: se presentan igualmente.
    presentError: presentUpgradeError,
    refresh: refreshAfterChange
  });
}

// checkMain responde a «Buscar en main»: la cabeza de main solo se consulta aquí, bajo
// demanda; el aviso de versión nueva solo anuncia releases.
async function checkMain(button) {
  const box = $('#eco-main-status');
  const restore = setBusy(button, 'Buscando…');
  try {
    const info = await api('/api/system/version/main');
    const view = mainCheckView(info);
    const compare = view.tone === 'warn' && typeof info.release_url === 'string' && /^https:\/\//i.test(info.release_url)
      ? ` <a class="link-btn" href="${escapeHtml(info.release_url)}" target="_blank" rel="noopener noreferrer">Ver los cambios</a>`
      : '';
    box.innerHTML = `${statusPill(view.tone, view.label)} ${escapeHtml(view.text)}${compare}`;
  } catch (err) {
    box.innerHTML = `${statusPill('bad', 'sin respuesta')} ${escapeHtml(`No se pudo consultar main: ${err.message}`)}`;
  } finally {
    restore();
  }
}

async function runBackup(button) {
  if (busy) return;
  const description = await promptDialog({
    title: 'Crear respaldo',
    message: 'Se guardará un snapshot de la configuración de Axiom en ~/.axiom/backups. Descripción (opcional):',
    confirmLabel: 'Crear respaldo',
    placeholder: 'Antes de actualizar las herramientas'
  });
  if (description === null) return;
  const outcome = await runOperation({
    kind: 'backup', button, busyLabel: 'Creando…', progress: 'Creando el respaldo…',
    run: () => api('/api/ecosystem/backups/create', { body: { description: description.trim() } }),
    present: data => `Respaldo creado y fijado con el identificador ${data.name}${data.description ? `\nDescripción: ${data.description}` : ''}\nNo entra en la rotación hasta que lo sueltes.`,
    presentError: err => `No se pudo crear el respaldo: ${err.message}`,
    box: $('#eco-backups-last'),
    refresh: loadBackups
  });
  if (outcome) toast(outcome.tone === 'bad' ? 'No se pudo crear el respaldo' : 'Respaldo creado', outcome.tone === 'bad' ? 'bad' : 'ok');
}

// restoreMessage dice qué pasará: se sustituyen archivos y lo posterior se pierde.
function restoreMessage(b) {
  const when = formatDateTime(b.created);
  const files = Array.isArray(b.files) && b.files.length > 0 ? ` (${plural(b.files.length, 'archivo', 'archivos')})` : '';
  return `Vas a restaurar el respaldo ${b.name}${when ? `, creado el ${when}` : ''}. Los archivos actuales que cubre${files} se sustituirán por los guardados en él y se perderán los cambios hechos en ellos desde entonces. Esta acción no se deshace desde aquí: si quieres conservar el estado actual, crea antes un respaldo.`;
}

async function restoreBackup(button) {
  const name = button.getAttribute('data-restore');
  const b = backups.find(item => item.name === name) || { name };
  const ok = await confirmDialog({ title: 'Restaurar respaldo', message: restoreMessage(b), confirmLabel: 'Restaurar respaldo', danger: true });
  if (!ok) return;
  const outcome = await runOperation({
    kind: 'restore', button, busyLabel: 'Restaurando…', progress: `Restaurando el respaldo ${name}…`,
    run: () => api('/api/ecosystem/backups/restore', { body: { name } }),
    present: data => (data.output || []).join('\n') || data.message || `Respaldo ${name} restaurado.`,
    presentError: err => `No se pudo restaurar el respaldo ${name}: ${err.message}`,
    box: $('#eco-backups-last'),
    refresh: refreshAfterChange
  });
  if (outcome) toast(outcome.tone === 'bad' ? 'No se pudo restaurar el respaldo' : 'Respaldo restaurado', outcome.tone === 'bad' ? 'bad' : 'ok');
}

// toggleBackupPin fija o suelta un respaldo. Fijado, la rotación no lo borra; suelto, vuelve a
// contar entre los respaldos que se conservan.
async function toggleBackupPin(button) {
  const name = button.getAttribute('data-pin');
  const pinned = button.getAttribute('data-pinned') === 'true';
  const outcome = await runOperation({
    kind: pinned ? 'pin' : 'unpin', button, busyLabel: pinned ? 'Fijando…' : 'Soltando…',
    progress: `${pinned ? 'Fijando' : 'Soltando'} el respaldo ${name}…`,
    run: () => api('/api/ecosystem/backups/pin', { body: { name, pinned } }),
    present: () => pinned
      ? `Respaldo ${name} fijado: no se borrará hasta que lo sueltes.`
      : `Respaldo ${name} suelto: vuelve a la rotación y se borrará cuando haya 5 respaldos sin fijar más recientes.`,
    presentError: err => `No se pudo ${pinned ? 'fijar' : 'soltar'} el respaldo ${name}: ${err.message}`,
    box: $('#eco-backups-last'),
    refresh: loadBackups
  });
  if (outcome && outcome.tone === 'bad') toast(`No se pudo ${pinned ? 'fijar' : 'soltar'} el respaldo`, 'bad');
}

export function initEcosystem() {
  $('#btn-eco-sync').addEventListener('click', event => runSync(event.currentTarget));
  $('#btn-eco-upgrade').addEventListener('click', event => runUpgrade(event.currentTarget));
  $('#btn-eco-check-main').addEventListener('click', event => checkMain(event.currentTarget));
  $('#btn-eco-create-backup').addEventListener('click', event => runBackup(event.currentTarget));
  bindModelsEditor($('#eco-models-body'));
  $('#btn-eco-agents-detect').addEventListener('click', event => {
    if (!busy) redetectAgents(event.currentTarget);
  });
  $('#eco-agents-body').addEventListener('click', event => {
    const button = event.target.closest('[data-install-agent]');
    if (button && !busy) installAgent(button);
  });
  $('#eco-backups-body').addEventListener('click', event => {
    if (busy) return;
    const restore = event.target.closest('[data-restore]');
    if (restore) restoreBackup(restore);
    const pin = event.target.closest('[data-pin]');
    if (pin) toggleBackupPin(pin);
  });
  $('#eco-doctor-body').addEventListener('click', event => {
    const button = event.target.closest('[data-doctor-action]');
    if (button && !busy) runDoctorAction(button);
  });
  $('#eco-health').addEventListener('click', event => {
    if (event.target.closest('#btn-eco-diagnose')) diagnose();
  });
  on('overview', () => renderDoctor());
  renderDoctor();
}
