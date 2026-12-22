// Estructura de la aplicación: barra lateral, barra superior (miga, actualizar,
// nuevo incremento), menú plegable en anchos estrechos y aviso de specs.

import { api, escapeHtml, isSessionLost } from './core/api.js';
import { $, toast, setBusy } from './core/components.js';
import { isArchived } from './core/increment.js';
import { doctorSummary, sourceData, refreshOverview, POLLED_SOURCES, onProjectReset, projectEpochNow, isCurrentProject } from './core/overview.js';
import { hrefFor } from './core/router.js';
import { state, on } from './core/state.js';
import { topologyLabel } from './core/projectform.js';
import { projectTrigger } from './core/projects.js';
import { isAutoCheckEnabled, setAutoCheckEnabled, describeRemoteCheck, describeRepo, oldestLastFetch } from './core/remotecheck.js';

const ROUTE_LABELS = {
  inicio: 'Inicio',
  incrementos: 'Incrementos',
  incremento: 'Incrementos',
  specs: 'Specs vivas',
  skills: 'Skills',
  ecosistema: 'Ecosistema',
  integraciones: 'Integraciones',
  ajustes: 'Ajustes del proyecto'
};

export function routeLabel(route) {
  return ROUTE_LABELS[route.name] || 'Axiom';
}

// setActiveNav marca la entrada activa con aria-current="page".
export function setActiveNav(route) {
  const active = route.name === 'incremento' ? 'incrementos' : route.name;
  document.querySelectorAll('.nav-item[data-nav]').forEach(link => {
    if (link.getAttribute('data-nav') === active) link.setAttribute('aria-current', 'page');
    else link.removeAttribute('aria-current');
  });
}

// renderBreadcrumb pinta la miga: proyecto / sección [/ incremento].
export function renderBreadcrumb(route) {
  const list = document.getElementById('breadcrumb');
  if (!list) return;
  const project = (state.workspace && state.workspace.name) || 'Proyecto';
  const items = [`<li>${escapeHtml(project)}</li>`];
  if (route.name === 'incremento') {
    items.push(`<li><a href="${hrefFor('incrementos')}">Incrementos</a></li>`);
    items.push(`<li aria-current="page">${escapeHtml(route.change)}</li>`);
  } else if (route.name === 'specs' && route.domain) {
    items.push(`<li><a href="${hrefFor('specs')}">Specs vivas</a></li>`);
    items.push(`<li aria-current="page">${escapeHtml(route.domain)}</li>`);
  } else {
    items.push(`<li aria-current="page">${escapeHtml(routeLabel(route))}</li>`);
  }
  list.innerHTML = items.join('');
}

// ---- Menú plegable (≤ 859 px) ----------------------------------------------

function setMenu(open) {
  const sidebar = document.getElementById('sidebar');
  const toggle = document.getElementById('menu-toggle');
  if (!sidebar || !toggle) return;
  sidebar.setAttribute('data-open', String(open));
  toggle.setAttribute('aria-expanded', String(open));
  toggle.setAttribute('aria-label', open ? 'Cerrar el menú' : 'Abrir el menú');
}

export function closeMenu() {
  setMenu(false);
}

function initMenu() {
  const toggle = document.getElementById('menu-toggle');
  if (!toggle) return;
  toggle.addEventListener('click', () => {
    setMenu(toggle.getAttribute('aria-expanded') !== 'true');
  });
  document.getElementById('sidebar-body').addEventListener('click', (event) => {
    if (event.target.closest('a.nav-item')) closeMenu();
  });
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && toggle.getAttribute('aria-expanded') === 'true' && !document.querySelector('dialog[open]')) {
      setMenu(false);
      toggle.focus();
    }
  });
}

// ---- Aviso de specs por detrás del remoto (ODD-5.4) -------------------------

// El estado sale de la caché de Inicio (state.overview.sync): una sola consulta
// alimenta el aviso de la barra lateral y el de Inicio.
export function renderSyncBanner() {
  const banner = $('#specs-sync-banner');
  const textEl = $('#specs-sync-text');
  if (!banner) return;
  const status = sourceData('sync');
  if (!status || !status.is_git_repo || !(status.behind > 0)) {
    banner.hidden = true;
    return;
  }
  banner.hidden = false;
  const behind = status.behind;
  textEl.innerHTML = `Specs: <span class="mono">${escapeHtml(status.branch || 'main')}</span> · ${behind} por detrás`;
  banner.title = `El repositorio de especificaciones está ${behind} commit(s) por detrás del remoto (${status.branch} @ ${status.remote}). Haz pull antes de operar.`;
}

export function checkSpecsSync() {
  return refreshOverview(['sync']);
}

// ---- Comprobación del remoto de specs ---------------------------------------
// El sondeo de 60 s ya no consulta el remoto: el panel lo comprueba al cargarse y al volver a
// primer plano (POST sin force; el servidor lo limita a una vez cada 5 minutos), y a demanda con
// «Comprobar ahora» (force). La preferencia «Auto» vive en localStorage.

function localStore() {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

let remoteChecking = false;
let remoteFetchError = '';
// Estado de todos los repositorios del proyecto (GET/POST /api/workspace/repos/*).
let reposStatus = null;

export function renderRemoteCheck() {
  const row = $('#specs-check');
  if (!row) return;
  const repos = (reposStatus && reposStatus.repos) || [];
  if (repos.length === 0) {
    row.hidden = true;
    return;
  }
  row.hidden = false;
  const view = describeRemoteCheck({ last_fetch: oldestLastFetch(repos) }, remoteFetchError);
  const text = $('#specs-check-text');
  text.textContent = `Repositorios: ${view.text}`;
  text.classList.toggle('is-warn', view.tone === 'warn');
  const list = $('#repo-sync-list');
  if (list) list.innerHTML = repos.map(repoRowHtml).join('');
  const auto = $('#specs-auto-check');
  if (auto) auto.checked = isAutoCheckEnabled(localStore());
}

function repoRowHtml(repo) {
  const view = describeRepo(repo);
  const tone = view.tone === 'warn' ? ' is-warn' : '';
  const pull = view.canPull
    ? `<button type="button" class="link-btn" data-repo-pull="${escapeHtml(repo.id)}" title="Hacer pull de ${escapeHtml(view.label)}">Pull</button>`
    : '';
  const reason = view.reason ? `<span class="repo-reason${tone}">${escapeHtml(view.reason)}</span>` : '';
  return `<li class="repo-row"><span class="repo-name">${escapeHtml(view.label)}</span>` +
    `<span class="repo-state mono${tone}">${escapeHtml(view.summary)}</span>${pull}${reason}</li>`;
}

// forgetRepos olvida los repositorios del proyecto anterior al cambiar de proyecto (H-101): la
// barra se vacía y vuelve a pedirse para el proyecto abierto.
function forgetRepos() {
  reposStatus = null;
  remoteFetchError = '';
  renderRemoteCheck();
  loadRepos();
}

async function loadRepos() {
  const epoch = projectEpochNow();
  try {
    const res = await api('/api/workspace/repos/sync-status');
    // Una respuesta lanzada antes de cambiar de proyecto no se publica.
    if (!isCurrentProject(epoch)) return;
    reposStatus = res;
  } catch {
    // Sin estado el widget queda como estaba; el siguiente refresco lo reintenta.
  }
  renderRemoteCheck();
}

// checkRemote pide al servidor que compare con el remoto de todos los repositorios. Sin force es la
// comprobación automática: se omite con la pestaña oculta o con la preferencia desactivada.
export async function checkRemote({ force = false } = {}) {
  if (remoteChecking) return;
  if (!force && (document.hidden || !isAutoCheckEnabled(localStore()))) return;
  remoteChecking = true;
  const btn = $('#btn-specs-check');
  if (btn) btn.disabled = true;
  const epoch = projectEpochNow();
  try {
    const res = await api('/api/workspace/repos/fetch', { method: 'POST', body: { force } });
    if (isCurrentProject(epoch)) {
      if (res && res.repos) reposStatus = res;
      remoteFetchError = ((res && res.repos) || []).map((repo) => repo.fetch_error).find(Boolean) || '';
    }
  } catch (err) {
    if (isCurrentProject(epoch)) remoteFetchError = err.message || 'error';
    await loadRepos();
  } finally {
    remoteChecking = false;
    if (btn) btn.disabled = false;
  }
  await refreshOverview(['sync']);
  renderRemoteCheck();
}

function initRemoteCheck() {
  on('overview', renderRemoteCheck);
  onProjectReset(forgetRepos);
  const btn = $('#btn-specs-check');
  if (btn) btn.addEventListener('click', () => checkRemote({ force: true }));
  const auto = $('#specs-auto-check');
  if (auto) {
    auto.addEventListener('change', () => {
      setAutoCheckEnabled(localStore(), auto.checked);
      if (auto.checked) checkRemote();
    });
  }
  const list = $('#repo-sync-list');
  if (list) {
    list.addEventListener('click', (event) => {
      const pull = event.target.closest('[data-repo-pull]');
      if (pull && !pull.disabled) pullRepo(pull, pull.getAttribute('data-repo-pull'));
    });
  }
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) checkRemote();
  });
  window.addEventListener('focus', () => checkRemote());
  loadRepos();
  checkRemote();
}

let reloadWorkspaceFn = async () => {};

// pullRepo hace pull del repositorio `id` (el servidor vuelve a comprobar que es seguro), refresca
// el estado y recarga el espacio de trabajo. Lo usan la lista de la barra lateral, su aviso y Inicio.
export async function pullRepo(btn, id) {
  const restore = setBusy(btn, 'Sincronizando…');
  try {
    const res = await api('/api/workspace/repos/pull', { method: 'POST', body: { id } });
    toast((res && res.message) || 'Repositorio sincronizado con éxito.', 'ok');
    await Promise.all([loadRepos(), checkSpecsSync()]);
    await reloadWorkspaceFn();
  } catch (err) {
    const data = err && err.data;
    const detail = (data && data.message) || err.message;
    const output = data && data.output ? ` ${String(data.output).trim().slice(0, 200)}` : '';
    toast(`Error haciendo pull: ${detail}${output}`, 'bad');
    await loadRepos();
  } finally {
    restore();
  }
}

// pullSpecs hace pull del repositorio de specs. Lo usan el aviso de la barra lateral y el de Inicio.
export async function pullSpecs(btn) {
  if (!reposStatus) await loadRepos();
  const specs = ((reposStatus && reposStatus.repos) || []).find((repo) => repo.kind === 'specs');
  if (!specs) {
    toast('No se encontró el repositorio de especificaciones.', 'bad');
    return;
  }
  return pullRepo(btn, specs.id);
}

function initSpecsPull(reloadWorkspace) {
  reloadWorkspaceFn = reloadWorkspace;
  const btn = $('#btn-specs-pull');
  if (!btn) return;
  btn.addEventListener('click', () => pullSpecs(btn));
}

// ---- Insignias de la barra lateral -------------------------------------------
// Incrementos (activos), Skills (propuestas pendientes) y Ecosistema (punto de
// aviso). Salen de la misma caché: se repintan cuando llegan datos, no al navegar.

function setBadge(id, text, hiddenText) {
  const el = document.getElementById(id);
  if (!el) return;
  el.hidden = !text;
  if (!text) return;
  el.innerHTML = `<span aria-hidden="true">${escapeHtml(text)}</span><span class="sr-only">${escapeHtml(hiddenText)}</span>`;
}

export function renderNavBadges() {
  const increments = sourceData('increments');
  const active = increments ? increments.filter(inc => !isArchived(inc)).length : 0;
  setBadge('badge-incrementos', active > 0 ? String(active) : '', ` ${active === 1 ? 'incremento activo' : 'incrementos activos'}`);

  const inbox = sourceData('inbox');
  const pending = Array.isArray(inbox) ? inbox.length : 0;
  setBadge('badge-skills', pending > 0 ? String(pending) : '', ` ${pending === 1 ? 'propuesta pendiente' : 'propuestas pendientes'}`);

  const eco = document.getElementById('badge-ecosistema');
  if (!eco) return;
  const report = sourceData('doctor');
  const sum = doctorSummary(report);
  eco.hidden = !report || sum.notOk === 0;
  if (eco.hidden) return;
  const parts = [];
  if (sum.errors > 0) parts.push(`${sum.errors} ${sum.errors === 1 ? 'error' : 'errores'}`);
  if (sum.warnings > 0) parts.push(`${sum.warnings} ${sum.warnings === 1 ? 'aviso' : 'avisos'}`);
  const text = parts.join(' y ');
  eco.innerHTML = `<span class="nav-dot${sum.errors > 0 ? ' is-bad' : ''}" aria-hidden="true"></span><span class="sr-only">${escapeHtml(text)}</span>`;
  eco.title = text;
}

// ---- Cabecera del selector de proyecto --------------------------------------

export function renderProjectBlock() {
  const ws = state.workspace;
  const nameEl = $('#ws-name');
  const subEl = $('#ws-topology');
  const initialsEl = $('#project-initials');
  const trigger = $('#project-trigger');
  if (!nameEl) return;
  if (!ws) return;
  const roles = ws.roles ? Object.keys(ws.roles).length : 0;
  nameEl.textContent = ws.name || 'Workspace';
  subEl.textContent = `${topologyLabel(ws.topology) || 'Monorepo'} ·${roles} ${roles === 1 ? 'rol' : 'roles'}`;
  const words = String(ws.name || '?').split(/[\s_\-./\\]+/).filter(Boolean);
  initialsEl.textContent = (words.length > 1 ? words[0][0] + words[1][0] : (words[0] || '?').slice(0, 2)).toUpperCase();
  // La ruta solo se ve cuando hay proyectos con el mismo nombre (H-237).
  const { pathLabel, title, label } = projectTrigger(ws, state.projects);
  const pathEl = $('#ws-path');
  pathEl.textContent = pathLabel;
  pathEl.title = title;
  pathEl.hidden = !pathLabel;
  trigger.setAttribute('aria-label', label);
}

// initShell enlaza lo propio de la estructura. Las acciones que dependen de
// datos (refrescar, nuevo incremento) las registra main.js. onPoll refresca lo
// que el sondeo debe tener al día fuera de la caché de Inicio (el tablero de
// Incrementos, H-147).
export function initShell({ onRefresh, reloadWorkspace, onPoll = () => {} }) {
  initMenu();
  initSpecsPull(reloadWorkspace);
  initRemoteCheck();
  on('workspace', renderProjectBlock);
  on('projects', renderProjectBlock);
  on('overview', renderSyncBanner);
  on('overview', renderNavBadges);

  const refresh = $('#btn-refresh');
  refresh.addEventListener('click', async () => {
    refresh.disabled = true;
    refresh.setAttribute('aria-busy', 'true');
    try {
      await onRefresh();
    } finally {
      refresh.disabled = false;
      refresh.removeAttribute('aria-busy');
    }
  });

  // Sondeo cada 60 s (solo con la pestaña visible): insignias y tablero; no toca el remoto. No se
  // repite al cambiar de ruta. El tablero pide la misma ruta que la caché en el mismo instante, así
  // que api() comparte la petición.
  setInterval(() => {
    if (document.hidden || isSessionLost()) return;
    refreshOverview(POLLED_SOURCES);
    onPoll();
    renderRemoteCheck(); // actualiza el «hace N min»
  }, 60000);

  // Al volver a la pestaña o a la PWA las insignias y el tablero se refrescan sin esperar al
  // siguiente ciclo: es el mismo disparador que la comprobación del remoto (F0-5). El servidor
  // comparte las peticiones simultáneas y sirve de su caché lo que no cambió (F1-2).
  document.addEventListener('visibilitychange', () => {
    if (document.hidden || isSessionLost()) return;
    refreshOverview(POLLED_SOURCES);
    onPoll();
  });
}

