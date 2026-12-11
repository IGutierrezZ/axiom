// Incrementos: tablero por fase y vista lista, filtros con contador, filtro por rol
// y modal «Nuevo incremento». Los datos vienen de GET /api/increments; los roles del
// filtro, de /api/workspace (state.workspace.roles).
//
// Ramas y worktrees (INC-25): el listado trae además, en la cabecera X-Axiom-Notes,
// avisos informativos que se muestran sobre el tablero; cada cambio marca si está
// pendiente de archivar y en qué rama de worktree vive. Al crear un incremento, si el
// servidor pide decidir cómo trabajarlo, se presenta la decisión en un diálogo.

import { api, apiWithHeaders, escapeHtml } from '../core/api.js';
import { branchBadge, createWithDecision, parseNotes, pendingArchiveBadge, startFromWorkItem, WorkItemStartError } from '../core/branches.js';
import { workItemsApplicable } from '../core/integrations.js';
import { $, $all, openDialog, closeDialog, setBusy, confirmDialog, chip, button, stateEmpty, stateError, tableWrap } from '../core/components.js';
import { icon } from '../core/icons.js';
import { applyCssData } from '../core/cssvars.js';
import { PHASES, phaseIndex, typeInfo, typeChip, flagBadge, progressBar, miniStepper, formatDate, isArchived, matchesQuery } from '../core/increment.js';
import { hrefFor, navigate } from '../core/router.js';
import { state, set } from '../core/state.js';

// Los archivados se pintan de 20 en 20 (tablero y lista): con cientos de cambios no se vuelcan de golpe.
const ARCHIVED_PAGE = 20;

const FILTERS = [
  { id: 'all', label: 'Activos', test: () => true },
  { id: 'bug', label: 'Bugs', test: inc => typeInfo(inc).id === 'bug' },
  { id: 'odd', label: 'ODD', test: inc => typeInfo(inc).id === 'odd' },
  { id: 'spec', label: 'Pendiente spec', test: inc => inc.pending_spec },
  { id: 'design', label: 'Listo para design', test: inc => inc.ready_for_design },
  { id: 'waiting', label: 'Esperando roles', test: inc => inc.waiting_roles },
  { id: 'gverify', label: 'Verificación global', test: inc => inc.ready_for_global_verify },
  { id: 'archive', label: 'Listo para archivar', test: inc => inc.ready_for_archive },
  { id: 'archived', label: 'Archivados', test: isArchived }
];

// ---- Preferencias del visor (solo comodidad; sin almacenamiento no pasa nada) ---------

const PREF_KEYS = { view: 'axiom.inc.view', filter: 'axiom.inc.filter', role: 'axiom.inc.role', archived: 'axiom.inc.archived' };

function readPref(key, fallback, allowed) {
  try {
    const value = window.localStorage.getItem(key);
    if (value !== null && (!allowed || allowed.includes(value))) return value;
  } catch (_) {
    // Sin almacenamiento: se usa el valor por defecto.
  }
  return fallback;
}

function writePref(key, value) {
  try {
    window.localStorage.setItem(key, value);
  } catch (_) {
    // Nada que hacer: la preferencia solo dura esta sesión.
  }
}

const prefs = {
  view: readPref(PREF_KEYS.view, 'board', ['board', 'list']),
  filter: readPref(PREF_KEYS.filter, 'all', FILTERS.map(f => f.id)),
  role: readPref(PREF_KEYS.role, ''),
  archived: readPref(PREF_KEYS.archived, 'closed', ['open', 'closed'])
};

let loadState = 'loading'; // loading | ready | error
let loadError = '';
let notes = [];            // avisos del listado (cabecera X-Axiom-Notes)
let stale = [];            // worktrees desaparecidos con su acción (GET /api/branch/stale)
let staleOutcome = '';     // resultado de la última acción sobre un aviso; sobrevive a la recarga del listado
let staleBusy = false;     // hay una acción de aviso en curso
let archivedShown = ARCHIVED_PAGE; // cuántos archivados se ven (se reinicia al cambiar de vista o de filtro)
let archivedOverride = null;       // apertura elegida en esta vista de la sección de archivados (null: la por defecto)
let query = '';                    // búsqueda por texto; dura lo que la pantalla y no se guarda como preferencia

function setPref(name, value) {
  prefs[name] = value;
  writePref(PREF_KEYS[name], value);
}

// ---- Datos derivados --------------------------------------------------------------------

function workspaceRoles() {
  return state.workspace && state.workspace.roles ? Object.keys(state.workspace.roles) : [];
}

// effectiveRole ignora un rol recordado que ya no existe en el workspace.
function effectiveRole() {
  const found = workspaceRoles().find(r => r.toLowerCase() === prefs.role.toLowerCase());
  return found ? found.toLowerCase() : '';
}

function activeFilter() {
  return FILTERS.find(f => f.id === prefs.filter) || FILTERS[0];
}

function matches(filter, inc) {
  return filter.id === 'archived' ? isArchived(inc) : !isArchived(inc) && filter.test(inc);
}

// searched son los incrementos que coinciden con la búsqueda por texto; los filtros y sus contadores
// parten de ellos.
function searched() {
  return state.increments.filter(inc => matchesQuery(inc, query));
}

function visibleItems() {
  const role = effectiveRole();
  let items = searched().filter(inc => matches(activeFilter(), inc));
  if (role && prefs.filter !== 'archived') {
    items = items.filter(inc => (inc.pending_roles || []).some(r => r.toLowerCase() === role));
  }
  return items;
}

// ---- Controles: vista, filtros y roles -------------------------------------------------------

function renderControls() {
  $all('#inc-view-toggle [data-view]').forEach(btn => {
    btn.setAttribute('aria-pressed', String(btn.getAttribute('data-view') === prefs.view));
  });

  const found = searched();
  $('#inc-filters').innerHTML = FILTERS.map(f => chip({
    label: f.label,
    pressed: prefs.filter === f.id,
    count: found.filter(inc => matches(f, inc)).length,
    attrs: `data-filter="${f.id}"`
  })).join('');

  const roles = workspaceRoles();
  const roleBox = $('#inc-role-filters');
  roleBox.hidden = roles.length === 0;
  const role = effectiveRole();
  const disabled = prefs.filter === 'archived' ? ' disabled' : '';
  roleBox.innerHTML = roles.length === 0 ? '' :
    `<span class="ix-label">Rol con tareas pendientes</span>${roles.map(r =>
      `<button type="button" class="chip mono" aria-pressed="${role === r.toLowerCase()}" data-role="${escapeHtml(r)}"${disabled}>${escapeHtml(r)}</button>`
    ).join('')}`;
}

// ---- Tarjeta (tablero) y fila (lista) ----------------------------------------------------------

function dateHtml(inc) {
  const text = formatDate(inc.date);
  return text ? `<time class="ix-date" datetime="${escapeHtml(inc.date)}">${escapeHtml(text)}</time>` : '';
}

// nameHtml: el nombre de un cambio SDD enlaza a su detalle; una feature ODD no tiene detalle (no es
// un cambio de openspec/changes), así que se muestra como texto, con su título como ayuda.
function nameHtml(inc, link, cls) {
  if (inc.change_type === 'odd') {
    const title = inc.title ? ` title="${escapeHtml(inc.title)}"` : '';
    return `<span${cls ? ` class="${cls}"` : ''}${title}>${escapeHtml(inc.name)}</span>`;
  }
  return `<a${cls ? ` class="${cls}"` : ''} href="${link}">${escapeHtml(inc.name)}</a>`;
}

// Tarjeta compacta de un incremento archivado: nombre, tipo, tareas, fecha y la insignia «Archivado»,
// sin barra de progreso (un archivado está siempre al 100 %). Es la que se pinta por centenares.
function archivedCardHtml(inc) {
  const link = hrefFor('incremento', { change: inc.name });
  const tasks = inc.tasks_total > 0 ? `<span class="ix-note">${inc.tasks_completed}/${inc.tasks_total} tareas</span>` : '';
  const footer = [tasks, `<span class="badge badge-neutral">${icon('archive', 13)}Archivado</span>`, dateHtml(inc)].filter(Boolean).join('');
  return `<article class="ix-card is-archived is-compact">
    <div class="ix-card-top">${typeChip(inc)}</div>
    <h4 class="ix-name">${nameHtml(inc, link)}</h4>
    <div class="ix-card-foot">${footer}</div>
  </article>`;
}

function cardHtml(inc) {
  if (isArchived(inc)) return archivedCardHtml(inc);
  const link = hrefFor('incremento', { change: inc.name });
  const progress = inc.tasks_total > 0
    ? `<div class="ix-progress"><div class="ix-row"><span>${inc.tasks_completed}/${inc.tasks_total} tareas</span><span class="mono">${inc.progress_pct}%</span></div>${progressBar(inc.progress_pct, `Tareas de ${inc.name}`)}</div>`
    : '<span class="ix-note">Sin tareas todavía</span>';
  const footer = [flagBadge(inc), pendingArchiveBadge(inc), branchBadge(inc), dateHtml(inc)].filter(Boolean).join('');
  return `<article class="ix-card">
    <div class="ix-card-top">${typeChip(inc)}</div>
    <h4 class="ix-name">${nameHtml(inc, link)}</h4>
    ${progress}
    ${footer ? `<div class="ix-card-foot">${footer}</div>` : ''}
  </article>`;
}

// moreHtml es el botón «Mostrar N más» de una lista de archivados paginada (vacío si ya se ven todos).
function moreHtml(total) {
  if (total <= archivedShown) return '';
  const next = Math.min(ARCHIVED_PAGE, total - archivedShown);
  return `<p class="ix-more">${button({ label: `Mostrar ${next} más`, size: 'sm', variant: 'ghost', attrs: 'data-action="more-archived"' })}</p>`;
}

const ARCHIVED_LIST_ID = 'ix-archived-list';

// columnHtml pinta una fase del tablero. Todas son iguales; la de Archive lleva además el botón que
// despliega sus archivados, plegados por defecto, y los pagina de 20 en 20. Los cambios activos que
// esperan archivarse se ven siempre.
// archivedOpen dice si la sección de archivados está desplegada: lo que se eligió en esta vista; si no, abierta
// con el filtro «Archivados» o con una búsqueda escrita (se pidió verlos o encontrarlos) y, en los demás, lo
// recordado (plegada por defecto).
function archivedOpen() {
  if (archivedOverride !== null) return archivedOverride;
  return prefs.filter === 'archived' || query.trim() !== '' || prefs.archived === 'open';
}

function columnHtml(phase, i, list) {
  const isArchive = phase.id === 'archive';
  const active = isArchive ? list.filter(inc => !isArchived(inc)) : list;
  const archived = isArchive ? list.filter(isArchived) : [];
  const open = archived.length > 0 && archivedOpen();
  const head = `<div class="ix-col-head"><span class="ix-col-num">0${i + 1}</span><h3 class="ix-col-title" id="ix-h-${phase.id}">${escapeHtml(phase.label)}</h3><span class="ix-col-count">${list.length}<span class="sr-only"> ${list.length === 1 ? 'incremento' : 'incrementos'}</span></span></div>`;
  const toggle = archived.length === 0 ? '' :
    `<button type="button" class="btn btn-ghost btn-sm ix-col-toggle" data-action="toggle-archived" aria-expanded="${open}" aria-controls="${ARCHIVED_LIST_ID}">${icon('archive', 13)}${open ? 'Ocultar archivados' : 'Mostrar archivados'}</button>`;
  const activeList = active.length === 0 ? '' : `<ul class="ix-col-list">${active.map(inc => `<li>${cardHtml(inc)}</li>`).join('')}</ul>`;
  const archivedList = !open ? '' :
    `<ul class="ix-col-list" id="${ARCHIVED_LIST_ID}">${archived.slice(0, archivedShown).map(inc => `<li>${cardHtml(inc)}</li>`).join('')}</ul>${moreHtml(archived.length)}`;
  const empty = list.length === 0 ? '<p class="ix-col-empty">Sin incrementos en esta fase</p>' : '';
  return `<section class="ix-col" aria-labelledby="ix-h-${phase.id}">${head}${toggle}${activeList}${archivedList}${empty}</section>`;
}

function boardHtml(items) {
  const byPhase = PHASES.map(() => []);
  items.forEach(inc => byPhase[phaseIndex(inc.phase)].push(inc));
  const cols = PHASES.map((phase, i) => columnHtml(phase, i, byPhase[i]));
  return `<div class="ix-board-wrap" role="region" aria-label="Tablero de incrementos por fase" tabindex="0"><div class="ix-board">${cols.join('')}</div></div>`;
}

function listHtml(items) {
  const paged = prefs.filter === 'archived';
  const shown = paged ? items.slice(0, archivedShown) : items;
  const rows = shown.map(inc => {
    const progress = inc.tasks_total > 0 ? `${inc.tasks_completed}/${inc.tasks_total} · ${inc.progress_pct}%` : 'Sin tareas';
    return `<tr>
      <td>${nameHtml(inc, hrefFor('incremento', { change: inc.name }), 'ix-name-link')}</td>
      <td>${typeChip(inc)}</td>
      <td><span class="ix-phase-cell">${miniStepper(inc)}</span></td>
      <td class="mono">${escapeHtml(progress)}</td>
      <td><span class="ix-state-cell">${isArchived(inc) ? `<span class="badge badge-neutral">${icon('archive', 13)}Archivado</span>` : flagBadge(inc)}${pendingArchiveBadge(inc)}${branchBadge(inc)}</span>${dateHtml(inc)}</td>
    </tr>`;
  }).join('');
  return tableWrap(`<table class="data-table ix-table"><thead><tr><th scope="col">Incremento</th><th scope="col">Tipo</th><th scope="col">Fase</th><th scope="col">Progreso</th><th scope="col">Estado</th></tr></thead><tbody>${rows}</tbody></table>`, 'Lista de incrementos') + (paged ? moreHtml(items.length) : '');
}

// ---- Pintado ------------------------------------------------------------------------------------

// focusKey identifica el control enfocado dentro de la vista para recuperarlo
// después de repintar (los chips se regeneran y, si no, el teclado perdería el foco).
function focusKey() {
  const el = document.activeElement;
  const view = $('#view-incrementos');
  if (!el || !view || !view.contains(el)) return null;
  for (const attr of ['data-filter', 'data-role', 'data-action']) {
    if (el.hasAttribute(attr)) return { attr, value: el.getAttribute(attr) };
  }
  return null;
}

function restoreFocus(key) {
  if (!key) return;
  const view = $('#view-incrementos');
  let target = $all(`[${key.attr}]`, view).find(el => el.getAttribute(key.attr) === key.value && !el.disabled);
  if (!target && key.attr === 'data-action') target = $('.ix-more button', view);
  if (target) target.focus();
}

export function renderIncrements() {
  const key = focusKey();
  paint();
  restoreFocus(key);
}

// staleFor devuelve el registro estructurado de un aviso de worktree desaparecido: el servidor genera el
// aviso y el registro con la misma función, así que el texto coincide exactamente. Los demás avisos no
// tienen registro y se muestran como texto.
function staleFor(note) {
  return stale.find(entry => entry.warning === note) || null;
}

const STALE_LABELS = { done: 'Cerrar con done', ensure: 'Restaurar worktree' };

function staleLabel(entry) {
  return STALE_LABELS[entry.action] || STALE_LABELS.done;
}

// staleConfirmText dice exactamente qué ejecuta el botón: la misma orden que recomienda el aviso.
function staleConfirmText(entry) {
  if (entry.action !== 'done') {
    return `La rama ${entry.branch} del cambio ${entry.change} sigue existiendo, pero su worktree (${entry.worktree}) ya no. Se ejecutará «axiom branch ensure --change ${entry.change}» y se volverá a crear el worktree en modo worktree.`;
  }
  const lane = entry.lane === 'odd' ? ' --lane odd' : '';
  return `Se ejecutará «axiom branch done --change ${entry.change}${lane}», la orden que recomienda el aviso. La rama ${entry.branch} ya no existe, pero la orden procesa todas las ramas del cambio en todos sus repositorios: elimina, junto con su worktree, las ramas del cambio, de rol y de archivado cuya fusión esté confirmada; conserva las que no estén fusionadas (el resultado indica cuáles y por qué); y borra del registro local las entradas de las ramas que ya no existen. No toca nada en origin.`;
}

// renderNotes pinta los avisos del listado. Los redacta el servidor y pueden nombrar
// rutas: cada uno va como texto, nunca como HTML. Sin avisos la región se oculta. Los de worktree
// desaparecido llevan además el botón de la acción que los resuelve.
function renderNotes() {
  const box = $('#increments-notes');
  const list = $('#increments-notes-list');
  if (!box || !list) return;
  list.textContent = '';
  notes.forEach((note) => {
    const item = document.createElement('li');
    const text = document.createElement('span');
    text.textContent = note;
    item.appendChild(text);
    const entry = staleFor(note);
    if (entry) {
      const action = document.createElement('button');
      action.type = 'button';
      action.className = 'btn btn-secondary btn-sm ix-stale-action';
      action.setAttribute('data-stale-index', String(stale.indexOf(entry)));
      action.disabled = staleBusy;
      action.textContent = staleLabel(entry);
      item.append(' ', action);
    }
    list.appendChild(item);
  });
  if (staleOutcome) {
    const done = document.createElement('li');
    done.setAttribute('role', 'status');
    done.textContent = staleOutcome;
    list.appendChild(done);
  }
  box.hidden = notes.length === 0 && !staleOutcome;
}

// resolveStale confirma y ejecuta la acción de un aviso de worktree desaparecido. El cliente solo envía
// el cambio, el carril y la clase: el servidor decide la acción y la ejecuta. El progreso y el resultado
// (lo eliminado y lo conservado, o el rechazo) se muestran en la línea de estado de los avisos, que
// sobrevive a la recarga del listado.
async function resolveStale(button) {
  const entry = stale[Number(button.getAttribute('data-stale-index'))];
  if (!entry || staleBusy) return;
  const confirmed = await confirmDialog({ title: staleLabel(entry), message: staleConfirmText(entry), confirmLabel: staleLabel(entry) });
  if (!confirmed) return;
  staleBusy = true;
  staleOutcome = 'Ejecutando…';
  renderNotes();
  try {
    const res = await api('/api/branch/stale/resolve', { body: { change: entry.change, lane: entry.lane, kind: entry.kind } });
    staleOutcome = res && res.message ? res.message : 'Hecho.';
    staleBusy = false;
    await loadIncrements();
  } catch (err) {
    const continuation = err && err.data && err.data.continuation;
    staleOutcome = `No se completó: ${err.message}${continuation ? ` Continuación: ${continuation}` : ''}`;
    staleBusy = false;
    if (err && (err.status === 404 || err.status === 409)) await loadIncrements();
    else renderNotes();
  }
}

function paint() {
  const container = $('#increments-container');
  if (!container) return;
  renderControls();
  renderNotes();

  if (loadState === 'loading') return;
  if (loadState === 'error') {
    container.innerHTML = `${stateError(loadError, 'No se pudieron cargar los incrementos')}<p class="ix-more">${button({ label: 'Reintentar', iconName: 'refresh', size: 'sm', attrs: 'data-action="retry"' })}</p>`;
    announce('No se pudieron cargar los incrementos');
    return;
  }
  if (state.increments.length === 0) {
    container.innerHTML = stateEmpty('Aún no hay incrementos', 'Crea el primero con «Nuevo incremento» en la barra superior.', 'board');
    announce('No hay incrementos');
    return;
  }

  const items = visibleItems();
  const archivedAll = searched().filter(isArchived);
  const showArchived = prefs.filter === 'all' && !effectiveRole() && prefs.view === 'board';
  // En «Activos» el tablero suma a su columna Archive los archivados SDD (plegados y paginados); los
  // documentos ODD integrados, sin fecha, solo salen con el filtro «Archivados».
  const archivedExtra = showArchived ? archivedAll.filter(inc => inc.change_type !== 'odd') : [];

  let body;
  if (items.length === 0 && archivedExtra.length === 0) {
    body = `<div class="state">${icon('inbox', 24)}<span class="state-title">Ningún incremento coincide con este filtro</span>${button({ label: 'Quitar filtros', size: 'sm', attrs: 'data-action="reset"' })}</div>`;
  } else {
    body = prefs.view === 'list' ? listHtml(items) : boardHtml(items.concat(archivedExtra));
  }

  let more = '';
  if (prefs.filter === 'archived') {
    more = button({ label: 'Volver a los activos', iconName: 'arrowUp', size: 'sm', variant: 'ghost', attrs: 'data-action="active"' });
  } else if (archivedAll.length > 0) {
    more = button({ label: `Ver los ${archivedAll.length} archivados`, iconName: 'archive', size: 'sm', variant: 'ghost', attrs: 'data-action="archived"' });
  }
  container.innerHTML = body + (more ? `<p class="ix-more">${more}</p>` : '');
  applyCssData(container); // síncrono: evita el parpadeo hasta que actúe el observador

  const n = items.length;
  const search = query.trim() ? ` para «${query.trim()}»` : '';
  announce(`${n} ${n === 1 ? 'incremento' : 'incrementos'} en ${activeFilter().label}${search}`);
}

function announce(text) {
  const live = $('#inc-live');
  if (live) live.textContent = text;
}

// loadStale pide los worktrees desaparecidos con su acción. Es un complemento de los avisos: si falla,
// los avisos siguen saliendo como texto.
async function loadStale() {
  try {
    const list = await api('/api/branch/stale');
    return Array.isArray(list) ? list : [];
  } catch (_) {
    return [];
  }
}

// loadIncrements recarga el tablero. Con `poll` (el sondeo de 60 s y el regreso a la pestaña, H-147)
// no vuelve a pedir los worktrees desaparecidos, que se refrescan al cargar y con Actualizar, y un
// fallo no sustituye por un error el tablero que ya se veía.
export async function loadIncrements({ poll = false } = {}) {
  try {
    const { data, headers } = await apiWithHeaders('/api/increments');
    notes = parseNotes(headers.get('X-Axiom-Notes'));
    if (!poll) stale = await loadStale();
    set('increments', data || []);
    loadState = 'ready';
  } catch (err) {
    console.error(err);
    if (poll && loadState === 'ready') return;
    notes = [];
    stale = [];
    loadState = 'error';
    loadError = err.message;
  }
  renderIncrements();
}

// ---- Eventos ------------------------------------------------------------------------------------

function initControls() {
  $('#inc-search').addEventListener('input', (event) => {
    query = event.target.value;
    archivedShown = ARCHIVED_PAGE;
    archivedOverride = null;
    renderIncrements();
  });

  $('#inc-view-toggle').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-view]');
    if (!btn) return;
    setPref('view', btn.getAttribute('data-view'));
    archivedShown = ARCHIVED_PAGE;
    archivedOverride = null;
    renderIncrements();
  });

  $('#inc-filters').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-filter]');
    if (!btn) return;
    setPref('filter', btn.getAttribute('data-filter'));
    archivedShown = ARCHIVED_PAGE;
    archivedOverride = null;
    renderIncrements();
  });

  $('#inc-role-filters').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-role]');
    if (!btn || btn.disabled) return;
    const role = btn.getAttribute('data-role');
    setPref('role', effectiveRole() === role.toLowerCase() ? '' : role);
    renderIncrements();
  });

  $('#increments-notes-list').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-stale-index]');
    if (btn && !btn.disabled) resolveStale(btn);
  });

  $('#increments-container').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-action]');
    if (!btn) return;
    switch (btn.getAttribute('data-action')) {
      case 'retry':
        loadState = 'loading';
        renderIncrements();
        loadIncrements();
        return;
      case 'reset':
        setPref('filter', 'all');
        archivedShown = ARCHIVED_PAGE;
        archivedOverride = null;
        setPref('role', '');
        query = '';
        $('#inc-search').value = '';
        break;
      case 'toggle-archived': {
        const next = !archivedOpen();
        archivedOverride = next;
        if (prefs.filter !== 'archived') setPref('archived', next ? 'open' : 'closed');
        archivedShown = ARCHIVED_PAGE;
        break;
      }
      case 'more-archived':
        archivedShown += ARCHIVED_PAGE;
        break;
      case 'archived':
        setPref('filter', 'archived');
        archivedShown = ARCHIVED_PAGE;
        archivedOverride = null;
        break;
      case 'active':
        setPref('filter', 'all');
        archivedShown = ARCHIVED_PAGE;
        archivedOverride = null;
        break;
      default:
        return;
    }
    renderIncrements();
  });
}

// ---- Modal «Nuevo incremento» ------------------------------------------------------------------

// askIncrementDecision presenta la decisión del servidor (pregunta y respuestas posibles)
// en su propio diálogo y devuelve la respuesta elegida, o null si se cancela, se pulsa
// Escape o se pulsa fuera del diálogo. Elegir es un botón: el servidor ejecuta la creación con esa
// respuesta (D5). El texto viene del servidor: se pinta con textContent, nunca como HTML.
function askIncrementDecision(decision) {
  const dialog = $('#dlg-increment-decision');
  const choices = $('#inc-decision-choices');
  let answer = null;
  $('#inc-decision-question').textContent = decision.question;
  choices.textContent = '';
  decision.choices.forEach((choice) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'decision-choice';
    btn.dataset.answer = choice.answer;
    const label = document.createElement('strong');
    label.textContent = choice.label || choice.answer;
    btn.appendChild(label);
    if (choice.effect) {
      const effect = document.createElement('span');
      effect.textContent = choice.effect;
      btn.appendChild(effect);
    }
    btn.addEventListener('click', () => {
      answer = choice.answer;
      dialog.close();
    });
    choices.appendChild(btn);
  });
  return new Promise((resolve) => {
    dialog.addEventListener('close', () => resolve(answer), { once: true });
    openDialog(dialog, '.decision-choice');
  });
}

function initNewIncrement() {
  const dialog = $('#modal-new-increment');
  const name = $('#input-inc-name');
  const type = $('#select-inc-type');
  const intent = $('#input-inc-intent');
  const errorBox = $('#new-inc-error');
  const submit = $('#btn-submit-new-increment');
  const wiField = $('#field-inc-workitem');
  const wiInput = $('#input-inc-workitem');
  const notesBox = $('#new-inc-notes');
  const recovery = $('#new-inc-recovery');
  const retryBtn = $('#btn-wi-retry');
  const discardBtn = $('#btn-wi-discard');
  const submitLabel = submit.textContent;
  let staged = '';   // cambio con staging tras un fallo posterior a la fase 1
  let opened = '';   // cambio dado de alta con avisos, pendiente de abrir

  const clearInvalid = () => {
    name.removeAttribute('aria-invalid');
    intent.removeAttribute('aria-invalid');
  };
  const fail = (message, field) => {
    clearInvalid();
    errorBox.hidden = false;
    errorBox.textContent = message;
    if (field) {
      field.setAttribute('aria-invalid', 'true');
      field.focus();
    }
  };
  // showNotes pinta avisos como texto (pueden derivar del tracker); sin avisos oculta la región.
  const showNotes = (lines) => {
    notesBox.textContent = '';
    lines.forEach((line) => {
      const p = document.createElement('p');
      p.textContent = line;
      notesBox.appendChild(p);
    });
    notesBox.hidden = lines.length === 0;
  };
  const showRecovery = (change, actions) => {
    staged = change || '';
    recovery.hidden = !staged || actions.length === 0;
    retryBtn.hidden = !actions.includes('retry');
    discardBtn.hidden = !actions.includes('discard');
  };
  const reset = () => {
    staged = '';
    opened = '';
    errorBox.hidden = true;
    showNotes([]);
    showRecovery('', []);
    submit.textContent = submitLabel;
    clearInvalid();
  };
  const finish = async (change) => {
    closeDialog(dialog);
    await loadIncrements();
    navigate('incremento', { change });
  };
  const cleanWarnings = (done) => (done && Array.isArray(done.warnings) ? done.warnings.filter(w => typeof w === 'string' && w) : []);

  // runWorkItemStart da el alta (o la reanuda con `change`) y gestiona éxito, avisos y fallos.
  const runWorkItemStart = async (payload, busyButton, busyText) => {
    errorBox.hidden = true;
    showNotes([]);
    let created = null;
    const restore = setBusy(busyButton, busyText);
    try {
      created = await startFromWorkItem(
        body => api('/api/integrations/start', { body }),
        askIncrementDecision,
        payload
      );
    } catch (err) {
      if (err instanceof WorkItemStartError) {
        fail(err.message);
        showRecovery(err.change, err.actions);
      } else {
        fail(`Error: ${err.message}`);
      }
    } finally {
      restore();
    }
    if (!created) return;
    showRecovery('', []);
    const warnings = cleanWarnings(created);
    if (warnings.length > 0) {
      // Las advertencias no detienen el alta: se muestran y el cambio se abre al confirmarlo.
      opened = created.name;
      showNotes(warnings);
      submit.textContent = 'Abrir el cambio';
      return;
    }
    await finish(created.name);
  };

  $('#btn-new-increment').addEventListener('click', () => {
    name.value = '';
    intent.value = '';
    wiInput.value = '';
    type.value = 'feature';
    reset();
    // El campo del work item solo aparece con un plugin aplicable; si la consulta falla, el alta
    // manual funciona igual y el campo queda oculto.
    wiField.hidden = true;
    api('/api/integrations').then((data) => {
      wiField.hidden = !workItemsApplicable(data);
    }).catch(() => {
      wiField.hidden = true;
    });
    openDialog(dialog, '#input-inc-name');
  });

  retryBtn.addEventListener('click', () => {
    if (!staged) return;
    runWorkItemStart({ change: staged, intent: intent.value.trim(), type: type.value }, retryBtn, 'Reintentando…');
  });

  discardBtn.addEventListener('click', async () => {
    if (!staged) return;
    const change = staged;
    const sure = await confirmDialog({
      title: 'Descartar el alta',
      message: `Se retirará la preparación del alta del cambio «${change}». El work item no se modifica. ¿Descartar?`,
      confirmLabel: 'Descartar',
      danger: true
    });
    if (!sure) return;
    const restore = setBusy(discardBtn, 'Descartando…');
    try {
      const done = await api('/api/integrations/start/discard', { body: { change, confirm: true } });
      errorBox.hidden = true;
      showRecovery('', []);
      showNotes([`Alta descartada: ${change}.`, ...cleanWarnings(done)]);
    } catch (err) {
      fail(`Error: ${err.message}`);
    } finally {
      restore();
    }
  });

  submit.addEventListener('click', async () => {
    if (opened) {
      await finish(opened);
      return;
    }
    const nameVal = name.value.trim();
    const intentVal = intent.value.trim();
    const refVal = wiField.hidden ? '' : wiInput.value.trim();
    if (refVal) {
      // Con work item, el nombre se deriva de él: el campo de nombre no se valida ni se envía.
      await runWorkItemStart({ ref: refVal, intent: intentVal, type: type.value }, submit, 'Creando…');
      return;
    }
    if (!nameVal || !/^[a-z0-9]+(-[a-z0-9]+)*$/.test(nameVal)) {
      fail('El nombre del incremento debe seguir el formato kebab-case (ej. inc-16-metricas-rendimiento).', name);
      return;
    }
    if (!intentVal) {
      fail('Debes indicar la intención o el propósito técnico del incremento.', intent);
      return;
    }
    errorBox.hidden = true;
    clearInvalid();
    const restore = setBusy(submit, 'Creando…');
    try {
      await createWithDecision(
        payload => api('/api/increments', { body: payload }),
        askIncrementDecision,
        { name: nameVal, type: type.value, intent: intentVal }
      );
      closeDialog(dialog);
      await loadIncrements();
      navigate('incremento', { change: nameVal });
    } catch (err) {
      fail(`Error: ${err.message}`);
    } finally {
      restore();
    }
  });
}

export function initIncrements() {
  initControls();
  initNewIncrement();
  renderControls();
}
