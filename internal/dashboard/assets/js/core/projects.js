// Lista del selector de proyecto, sin DOM: etiqueta de ruta abreviada para
// distinguir dos proyectos con el mismo nombre (el hub deduplica solo por ruta)
// y HTML de cada fila. Es una función pura de /api/projects, así que se prueba
// con `node --test` (internal/dashboard/jstest/projects.test.mjs).
import { escapeHtml } from './api.js';
import { icon } from './icons.js';

// Con más carpetas que estas, la ruta se abrevia a las dos últimas.
const MAX_FULL_SEGMENTS = 3;

// shortPath devuelve la ruta para mostrar: barras normales, sin barras repetidas
// ni final, entera si es corta y «…/» más las dos últimas carpetas si es larga.
// Una ruta ausente o en blanco da una cadena vacía.
export function shortPath(path) {
  const raw = String(path ?? '').trim().replace(/\\/g, '/');
  if (!raw) return '';
  const lead = /^\/\/(?!\/)/.test(raw) ? '//' : raw.startsWith('/') ? '/' : '';
  const parts = raw.split('/').filter(Boolean);
  if (parts.length === 0) return lead ? '/' : '';
  if (parts.length <= MAX_FULL_SEGMENTS) return lead + parts.join('/');
  return `…/${parts.slice(-2).join('/')}`;
}

const nameKey = (p) => String(p.name ?? '').trim().toLowerCase();

// projectEntries mantiene el orden de entrada y añade a cada proyecto su
// etiqueta de ruta, la ruta completa (title) y si comparte nombre con otro
// (sin distinguir mayúsculas).
export function projectEntries(projects) {
  const list = Array.isArray(projects) ? projects : [];
  const counts = new Map();
  for (const p of list) counts.set(nameKey(p), (counts.get(nameKey(p)) || 0) + 1);
  return list.map(p => ({
    id: p.id,
    name: p.name,
    path: p.path,
    configured: p.is_configured,
    pathLabel: shortPath(p.path),
    title: String(p.path ?? '').trim(),
    duplicate: counts.get(nameKey(p)) > 1
  }));
}

// projectListHtml pinta las filas del selector. El proyecto activo se reconoce
// por id o por ruta, como hace /api/projects.
export function projectListHtml(data) {
  const entries = projectEntries(data && data.projects);
  if (entries.length === 0) {
    return '<span class="popover-label popover-label--plain">No hay proyectos registrados.</span>';
  }
  const activeKey = data.active_workspace;
  return entries.map(p => {
    const active = p.id === activeKey || p.path === activeKey;
    const title = p.title ? ` title="${escapeHtml(p.title)}"` : '';
    const duplicate = p.duplicate ? ' data-duplicate="true"' : '';
    const sub = p.pathLabel ? `<span class="project-item-path dim">${escapeHtml(p.pathLabel)}</span>` : '';
    return `<button type="button" class="popover-item" data-project-id="${escapeHtml(p.id)}" aria-current="${active ? 'true' : 'false'}"${duplicate}${title}>
      ${icon('folder', 16)}<span class="grow project-item-text"><span class="project-item-name">${escapeHtml(p.name)}</span>${sub}</span>${p.configured ? '' : '<span class="badge badge-warn">Sin configurar</span>'}${active ? icon('check', 16) : ''}
    </button>`;
  }).join('');
}
