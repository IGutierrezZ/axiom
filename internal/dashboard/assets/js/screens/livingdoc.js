// Specs vivas: catálogo de dominios (con filtro y métricas) y visor de requisitos y
// escenarios. Cada dominio es una ruta (#/specs/<dominio>), así que atrás y adelante
// funcionan. Según D3 no se pintan versiones del dominio ni deltas de incrementos: el
// servidor no los expone.

import { api, escapeHtml } from '../core/api.js';
import { $, stateEmpty, stateError, stateLoading } from '../core/components.js';
import { formatDateTime, formatDay, formatNumber, plural } from '../core/format.js';
import { icon } from '../core/icons.js';
import { ADOPTION_EMPTY_TEXT, ADOPTION_EMPTY_TITLE, ADOPTION_NOTE, adoptionView, catalogDocumentTotals, domainMetaParts, specDocuments } from '../core/livingspec.js';
import { renderMarkdown } from '../core/markdown.js';
import { hrefFor } from '../core/router.js';
import { renderSpec } from '../core/spec.js';

const adoption = { token: 0 };  // descarta respuestas del avance obsoletas

const ctx = {
  catalog: null,
  catalogError: '',
  filter: '',
  domain: null,            // dominio de la ruta activa
  detail: { domain: null, status: 'idle', data: null, error: '' },
  raw: false,
  token: 0,                // descarta respuestas de detalle obsoletas
  focusViewer: false       // mover el foco al visor tras elegir un dominio
};

// ---- Resumen, avisos y lista ------------------------------------------------------------

function renderSummary() {
  const el = $('#specs-summary');
  const c = ctx.catalog;
  if (!c) {
    el.textContent = ctx.catalogError ? 'No se pudo leer el catálogo.' : 'Cargando el catálogo…';
    return;
  }
  const parts = [
    plural((c.specs || []).length, 'dominio', 'dominios'),
    plural(c.total_requirements || 0, 'requisito', 'requisitos'),
    plural(c.total_scenarios || 0, 'escenario', 'escenarios')
  ];
  const typed = catalogDocumentTotals(c).documents;
  if (typed > 0) parts.push(plural(typed, 'documento tipado', 'documentos tipados'));
  const read = formatDateTime(c.last_sync);
  if (read) parts.push(`leído el ${read}`);
  el.textContent = parts.join(' · ');
}

function renderNotice() {
  const el = $('#specs-notice');
  const out = [];
  const c = ctx.catalog;
  if (c && Array.isArray(c.warnings) && c.warnings.length) {
    out.push(`<div class="alert alert-warn">${icon('alert', 18)}<div class="grow"><strong>Avisos del catálogo</strong><ul class="kn-notice-list">${c.warnings.map(w => `<li>${escapeHtml(w)}</li>`).join('')}</ul></div></div>`);
  }
  el.innerHTML = out.join('');
}

function visibleDomains() {
  const specs = ((ctx.catalog && ctx.catalog.specs) || []).slice().sort((a, b) => String(a.domain).localeCompare(String(b.domain), 'es'));
  const q = ctx.filter.trim().toLowerCase();
  if (!q) return specs;
  return specs.filter(d => [d.domain, d.title, d.description].some(v => String(v || '').toLowerCase().includes(q)));
}

function renderList() {
  const list = $('#livingdoc-domains-list');
  const count = $('#specs-count');
  if (ctx.catalogError && !ctx.catalog) {
    count.textContent = '';
    list.innerHTML = stateError(ctx.catalogError, 'Error cargando el catálogo');
    return;
  }
  if (!ctx.catalog) {
    list.innerHTML = stateLoading('Cargando catálogo…');
    return;
  }
  const total = (ctx.catalog.specs || []).length;
  if (total === 0) {
    count.textContent = '';
    list.innerHTML = stateEmpty('No hay especificaciones vivas', 'No hay ningún spec en openspec/specs/. Usa «Sincronizar catálogo» o la CLI para generarlas.', 'book');
    return;
  }
  const domains = visibleDomains();
  count.textContent = ctx.filter.trim() ? `${formatNumber(domains.length)} de ${plural(total, 'dominio', 'dominios')}` : plural(total, 'dominio', 'dominios');
  if (domains.length === 0) {
    list.innerHTML = stateEmpty('Ningún dominio coincide', `No hay dominios que coincidan con «${ctx.filter.trim()}».`, 'search');
    return;
  }
  list.innerHTML = `<ul class="kn-domains">${domains.map((d) => {
    const reqs = d.requirements ? d.requirements.length : 0;
    const meta = domainMetaParts(d).join(' · ');
    const showTitle = d.title && d.title !== d.domain;
    return `<li><a class="kn-domain" href="${escapeHtml(hrefFor('specs', { domain: d.domain }))}" data-domain="${escapeHtml(d.domain)}"${d.domain === ctx.domain ? ' aria-current="page"' : ''}>
      <span class="kn-domain-top"><span class="mono kn-domain-name">${escapeHtml(d.domain)}</span><span class="mono kn-domain-count" aria-label="${escapeHtml(plural(reqs, 'requisito', 'requisitos'))}">${formatNumber(reqs)}</span></span>
      ${showTitle ? `<span class="kn-domain-title">${escapeHtml(d.title)}</span>` : ''}
      <span class="kn-domain-meta">${escapeHtml(meta)}</span>
    </a></li>`;
  }).join('')}</ul>`;
}

// markCurrent actualiza aria-current sin repintar la lista (conserva el foco del teclado).
function markCurrent() {
  document.querySelectorAll('#livingdoc-domains-list a[data-domain]').forEach((a) => {
    if (a.getAttribute('data-domain') === ctx.domain) a.setAttribute('aria-current', 'page');
    else a.removeAttribute('aria-current');
  });
}

export async function loadLivingDocs() {
  try {
    // Los rechazos de la API (p. ej. 409 con un `baseline:` retirado) llegan en
    // err.message: api() extrae el campo `error` que nombra el bloque retirado y la migración.
    ctx.catalog = await api('/api/archive/specs');
    ctx.catalogError = '';
  } catch (err) {
    ctx.catalogError = err.message;
    if (!ctx.catalog) ctx.catalog = null;
  }
  renderSummary();
  renderNotice();
  renderList();
  // «Actualizar» con un dominio ya abierto: se vuelve a leer su contenido.
  if (ctx.domain && ctx.detail.domain === ctx.domain && ctx.detail.status === 'ready') loadDetail(ctx.domain);
}

// ---- Visor -----------------------------------------------------------------------------------

// shortPath deja la ruta relativa a openspec/ cuando el servidor la devuelve absoluta.
function shortPath(p) {
  const norm = String(p).split('\\').join('/');
  const i = norm.lastIndexOf('/openspec/');
  return i >= 0 ? norm.slice(i + 1) : norm;
}

function viewerShell(title, inner) {
  return `<div class="kn-viewer-head"><h2 id="livingdoc-detail-title" class="kn-viewer-title mono" tabindex="-1">${escapeHtml(title)}</h2></div>${inner}`;
}

// typedDocumentHtml pinta un documento tipado tras spec.md: título, ruta, entradas y contenido.
function typedDocumentHtml(doc) {
  const entries = doc.entries.length
    ? `<ul class="kn-typed-entries">${doc.entries.map(e => `<li>${escapeHtml(e.title)} <span class="kn-typed-line mono">línea ${formatNumber(e.line)}</span></li>`).join('')}</ul>`
    : '';
  let content = '';
  if (doc.content.trim()) {
    content = ctx.raw
      ? `<pre class="md-raw" tabindex="0" aria-label="${escapeHtml(doc.title)} en Markdown">${escapeHtml(doc.content)}</pre>`
      : `<div class="md" tabindex="0" aria-label="${escapeHtml(doc.title)} renderizado">${renderMarkdown(doc.content)}</div>`;
  }
  return `<section class="kn-typed" aria-label="${escapeHtml(doc.title)}">
      <div class="kn-typed-head"><h3 class="kn-typed-title">${escapeHtml(doc.title)}</h3><span class="kn-path mono">${escapeHtml(doc.path)}</span></div>
      ${entries}${content}
    </section>`;
}

function renderViewer() {
  const el = $('#livingdoc-viewer');
  const d = ctx.detail;
  el.removeAttribute('aria-busy');
  if (!ctx.domain) {
    el.innerHTML = `<div class="state"><span class="state-icon">${icon('book', 24)}</span><h2 class="state-title" id="livingdoc-detail-title">Visor de especificación viva</h2><span>Elige un dominio de la lista para ver sus requisitos y escenarios.</span></div>`;
    return;
  }
  if (d.status === 'loading') {
    el.setAttribute('aria-busy', 'true');
    el.innerHTML = viewerShell(ctx.domain, `<div class="kn-pad">${stateLoading('Cargando especificación…')}</div>`);
    return;
  }
  if (d.status === 'error') {
    const body = stateError(d.error, 'No se pudo cargar la especificación');
    el.innerHTML = viewerShell(ctx.domain, `<div class="kn-pad">${body}<p class="kn-hint"><a href="${escapeHtml(hrefFor('specs'))}">Volver a la lista de dominios</a></p></div>`);
    return;
  }
  const entry = d.data.entry || {};
  const content = d.data.content || '';
  const reqs = entry.requirements ? entry.requirements.length : 0;
  const modified = formatDay(entry.last_modified);
  const meta = [plural(reqs, 'requisito', 'requisitos'), plural(entry.total_scenarios || 0, 'escenario', 'escenarios')];
  if (modified) meta.push(`actualizado el ${modified}`);
  const docs = specDocuments(entry);
  let body;
  if (!content.trim()) body = docs.length ? '' : stateEmpty('Especificación vacía', 'El documento existe, pero no tiene contenido.', 'file');
  else if (ctx.raw) body = `<pre class="md-raw" tabindex="0" aria-label="Especificación en Markdown">${escapeHtml(content)}</pre>`;
  else body = `<div class="spec-doc">${renderSpec(content)}</div>`;
  body += docs.map(typedDocumentHtml).join('');
  // Avisos de lectura del detalle (H-142, RF-LDO-14): informan, no bloquean.
  const entryWarnings = Array.isArray(entry.warnings) ? entry.warnings : [];
  if (entryWarnings.length) {
    body = `<div class="alert alert-warn">${icon('alert', 18)}<div class="grow"><strong>Avisos de la especificación</strong><ul class="kn-notice-list">${entryWarnings.map(w => `<li>${escapeHtml(w)}</li>`).join('')}</ul></div></div>${body}`;
  }
  el.innerHTML = `<div class="kn-viewer-head">
      <h2 id="livingdoc-detail-title" class="kn-viewer-title mono" tabindex="-1">${escapeHtml(entry.domain || ctx.domain)}</h2>
      <span class="kn-meta">${escapeHtml(meta.join(' · '))}</span>
      <span class="grow"></span>
      <div class="seg-group seg-inline" role="group" aria-label="Formato del documento">
        <button type="button" class="seg seg-wide" data-format="view" aria-pressed="${!ctx.raw}">Vista</button>
        <button type="button" class="seg seg-wide" data-format="raw" aria-pressed="${ctx.raw}">Markdown</button>
      </div>
    </div>
    ${entry.title && entry.title !== entry.domain ? `<p class="kn-viewer-sub">${escapeHtml(entry.title)}</p>` : ''}
    ${entry.file_path ? `<p class="kn-path mono">${escapeHtml(shortPath(entry.file_path))}</p>` : ''}
    <div class="kn-viewer-body">${body}</div>`;
}

async function loadDetail(domain) {
  const token = ++ctx.token;
  const refresh = ctx.detail.domain === domain && ctx.detail.status === 'ready';
  if (!refresh) {
    ctx.detail = { domain, status: 'loading', data: null, error: '' };
    renderViewer();
  }
  try {
    const data = await api(`/api/archive/specs/${encodeURIComponent(domain)}`);
    if (token !== ctx.token) return;
    ctx.detail = { domain, status: 'ready', data: data || {}, error: '' };
  } catch (err) {
    if (token !== ctx.token) return;
    ctx.detail = { domain, status: 'error', data: null, error: err.message };
  }
  renderViewer();
  applyFocus();
}

// applyFocus pasa el foco al título del visor tras elegir un dominio con el teclado o el ratón.
function applyFocus() {
  if (!ctx.focusViewer) return;
  ctx.focusViewer = false;
  const heading = $('#livingdoc-detail-title');
  if (heading) heading.focus();
}

// enterSpecs se llama al entrar en #/specs y en #/specs/<dominio>, también con atrás y adelante.
export function enterSpecs(route) {
  const domain = route && route.domain ? route.domain : null;
  const changed = domain !== ctx.domain;
  ctx.domain = domain;
  markCurrent();
  if (!domain) {
    ctx.token += 1;
    ctx.detail = { domain: null, status: 'idle', data: null, error: '' };
    renderViewer();
    return;
  }
  if (changed) ctx.raw = false;
  if (ctx.detail.domain !== domain || ctx.detail.status === 'error') {
    loadDetail(domain);
  } else {
    renderViewer();
    applyFocus();
  }
}

// ---- Avance de la adopción ----------------------------------------------------------------------

function adoptionHtml(view) {
  const warnings = view.warnings.length
    ? `<ul class="kn-notice-list">${view.warnings.map(w => `<li>${escapeHtml(w)}</li>`).join('')}</ul>`
    : '';
  const note = `<p class="kn-hint">${escapeHtml(ADOPTION_NOTE)}</p>`;
  if (view.empty) return `${stateEmpty(ADOPTION_EMPTY_TITLE, ADOPTION_EMPTY_TEXT, 'book')}${warnings}${note}`;
  const docs = view.documents.map(d => `<section class="kn-adoption-doc" aria-label="${escapeHtml(d.path)}">
      <div class="kn-typed-head"><span class="kn-path mono">${escapeHtml(d.path)}</span><span class="kn-meta">${escapeHtml(d.summary)}</span></div>
      ${d.note ? `<p class="kn-hint">${escapeHtml(d.note)}</p>` : ''}
      <ul class="kn-adoption-units">${d.units.map(u => `<li class="kn-adoption-unit" data-tone="${escapeHtml(u.tone)}">
        <span class="kn-adoption-label">${escapeHtml(u.label)}</span>
        <span>${escapeHtml(u.title)} <span class="kn-typed-line mono">${escapeHtml(u.ref)}</span></span>
        ${u.detail ? `<span class="kn-hint">${escapeHtml(u.detail)}</span>` : ''}
      </li>`).join('')}</ul>
    </section>`).join('');
  return `<p class="kn-meta">${escapeHtml(view.totals.summary)}</p>${warnings}${docs}${note}`;
}

// loadAdoption pide el avance en cada apertura del panel: nunca al cargar el catálogo ni en el sondeo.
async function loadAdoption() {
  const body = $('#specs-adoption-body');
  const token = ++adoption.token;
  body.innerHTML = stateLoading('Leyendo el avance de la adopción…');
  try {
    const status = await api('/api/archive/adoption');
    if (token !== adoption.token) return;
    body.innerHTML = adoptionHtml(adoptionView(status));
  } catch (err) {
    if (token !== adoption.token) return;
    body.innerHTML = stateError(err.message, 'No se pudo leer el avance de la adopción');
  }
}

// ---- Montaje -----------------------------------------------------------------------------------

export function initLivingDocs() {
  renderViewer();

  $('#specs-adoption').addEventListener('toggle', (event) => {
    if (event.target.open) loadAdoption();
    else adoption.token += 1;
  });

  $('#specs-filter').addEventListener('input', (event) => {
    ctx.filter = event.target.value;
    renderList();
  });

  $('#livingdoc-domains-list').addEventListener('click', (event) => {
    const link = event.target.closest('a[data-domain]');
    // Un clic normal navega por hash; el foco pasa al visor cuando termine de cargar.
    if (link && link.getAttribute('data-domain') !== ctx.domain && !event.ctrlKey && !event.metaKey && !event.shiftKey) ctx.focusViewer = true;
  });

  $('#livingdoc-viewer').addEventListener('click', (event) => {
    const format = event.target.closest('[data-format]');
    if (!format) return;
    ctx.raw = format.getAttribute('data-format') === 'raw';
    renderViewer();
    const again = $(`#livingdoc-viewer [data-format="${format.getAttribute('data-format')}"]`);
    if (again) again.focus();
  });
}
