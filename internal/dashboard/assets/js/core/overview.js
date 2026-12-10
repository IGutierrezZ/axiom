// Datos de Inicio y de la barra lateral: una sola caché en state.overview con una
// entrada por fuente ({status: loading | ready | error, data, error}).
//
// - Se refresca al cargar, con «Actualizar», con el sondeo de 60 s y al volver a la
//   pestaña; nunca al cambiar de ruta, así que navegar no dispara peticiones (salvo el
//   Doctor al entrar en Ecosistema, que el servidor sirve de su caché de 5 minutos).
// - Las peticiones GET simultáneas se comparten en api() (ver core/api.js): las
//   pantallas que ya consultan la misma ruta no duplican la llamada.
// - Cada fuente falla por separado: una que falle no vacía el resto de Inicio.
// - Con datos previos, un refresco no vuelve a «cargando»: se muestran los
//   anteriores hasta que llega la respuesta (sin parpadeo).

import { api } from './api.js';
import { state, set, on } from './state.js';

export const SOURCES = {
  increments: '/api/increments',
  doctor: '/api/ecosystem/doctor',
  sync: '/api/workspace/specs/sync-status',
  inbox: '/api/skills/inbox',
  specs: '/api/archive/specs'
};

// Estas fuentes devuelven una lista; un `null` (lista vacía en Go) se normaliza a [].
const LIST_SOURCES = new Set(['increments', 'inbox']);

// El sondeo de 60 s solo repite lo que alimenta las insignias. El estado de sincronización de
// specs ('sync') no se sondea: se refresca al cargar, con Actualizar y tras cada comprobación del
// remoto (shell.js); el catálogo de specs, al cargar y con Actualizar. El Doctor tampoco (F1-2):
// arranca el MCP de Engram, así que se pide al cargar, al entrar en Ecosistema y tras una
// operación, y el servidor reutiliza su resultado 5 minutos salvo con `force`.
export const POLLED_SOURCES = ['increments', 'inbox'];

state.overview = Object.fromEntries(Object.keys(SOURCES).map(key => [key, { status: 'loading', data: null, error: '' }]));

function publish(key, entry) {
  set('overview', { ...state.overview, [key]: entry });
}

// ---- Fuentes que dependen del proyecto abierto -------------------------------------------
//
// El Doctor mira el proyecto abierto. Al cambiar de proyecto el informe anterior se
// invalida (resetProjectData) y lo que llegue de una petición lanzada antes del cambio
// no se publica: la época sube con cada cambio, y el informe lleva además la raíz que
// examinó (`project`), que debe ser la del proyecto abierto.

const PROJECT_SOURCES = ['doctor'];
let projectEpoch = 0;

function normalizePath(path) {
  return String(path || '').split('\\').join('/').replace(/\/+$/, '').toLowerCase();
}

// activeProjectPath devuelve la ruta del proyecto abierto según la lista de proyectos, o ''.
export function activeProjectPath() {
  const data = state.projects;
  if (!data || !Array.isArray(data.projects)) return '';
  const project = data.projects.find(p => p && (p.id === data.active_workspace || p.path === data.active_workspace));
  return project && project.path ? String(project.path) : '';
}

// isReportForProject: un informe sin `project`, o sin proyecto abierto conocido con el
// que compararlo, se acepta; si ambos existen, tienen que ser el mismo.
export function isReportForProject(report, expected) {
  if (!report || !report.project || !expected) return true;
  return normalizePath(report.project) === normalizePath(expected);
}

// Oyentes de otras pantallas que guardan datos del proyecto abierto fuera de esta caché, como
// la barra de repositorios (H-101): resetProjectData los avisa para que los olviden.
const projectResetListeners = new Set();

// onProjectReset registra fn para que se llame en cada cambio de proyecto.
export function onProjectReset(fn) {
  projectResetListeners.add(fn);
}

// projectEpochNow devuelve la época del proyecto abierto: se guarda al lanzar una petición y
// isCurrentProject dice si su respuesta sigue siendo del proyecto abierto.
export function projectEpochNow() {
  return projectEpoch;
}

export function isCurrentProject(epoch) {
  return epoch === projectEpoch;
}

// resetProjectData olvida lo que se sabía del proyecto anterior (el Doctor vuelve a
// «cargando», y los oyentes de onProjectReset olvidan lo suyo) e ignora las respuestas
// que sigan en vuelo.
export function resetProjectData() {
  projectEpoch += 1;
  for (const key of PROJECT_SOURCES) publish(key, { status: 'loading', data: null, error: '' });
  projectResetListeners.forEach(fn => fn());
}

async function refreshSource(key, retry = true, force = false) {
  const epoch = projectEpoch;
  const expected = PROJECT_SOURCES.includes(key) ? activeProjectPath() : '';
  try {
    const data = await api(force ? `${SOURCES[key]}?force=1` : SOURCES[key]);
    if (epoch !== projectEpoch) return; // llegó tarde: el proyecto cambió y otra petición publicará
    if (!isReportForProject(data, expected)) {
      // Pudo compartirse una petición lanzada antes del cambio: se repite una vez.
      if (retry) return refreshSource(key, false, force);
      publish(key, { status: 'error', data: state.overview[key].data, error: 'El diagnóstico recibido no corresponde al proyecto abierto.' });
      return;
    }
    publish(key, { status: 'ready', data: LIST_SOURCES.has(key) ? data || [] : data, error: '' });
  } catch (err) {
    console.debug(`Error cargando ${SOURCES[key]}:`, err);
    if (epoch !== projectEpoch) return;
    publish(key, { status: 'error', data: state.overview[key].data, error: err.message });
  }
}

// refreshOverview vuelve a consultar las fuentes indicadas (todas por defecto). Con `force`
// pide `?force=1`, que el servidor usa para saltarse el diagnóstico guardado del Doctor.
export function refreshOverview(keys = Object.keys(SOURCES), { force = false } = {}) {
  return Promise.all(keys.filter(key => SOURCES[key]).map(key => refreshSource(key, true, force)));
}

// Cuando la pantalla de Incrementos recarga la lista (Continuar, Nuevo incremento…),
// la caché se pone al día sin otra petición.
on('increments', (list) => publish('increments', { status: 'ready', data: list || [], error: '' }));

// sourceData devuelve los datos de una fuente o null si aún no hay.
export function sourceData(key) {
  const entry = state.overview[key];
  return entry && entry.data !== null && entry.data !== undefined ? entry.data : null;
}

// doctorSummary resume el informe de salud: comprobaciones con status != "ok".
export function doctorSummary(report) {
  const checks = report && Array.isArray(report.checks) ? report.checks : [];
  const notOk = checks.filter(c => c.status !== 'ok');
  const errors = notOk.filter(c => c.status === 'error').length;
  return { healthy: !!(report && report.healthy), notOk: notOk.length, errors, warnings: notOk.length - errors, first: notOk[0] || null };
}
