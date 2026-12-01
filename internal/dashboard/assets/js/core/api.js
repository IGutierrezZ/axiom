// Cliente de la API del dashboard: fetch + JSON + normalización de errores.

// ApiError normaliza cualquier fallo (red, HTTP no 2xx, cuerpo ilegible).
// Conserva el estado HTTP y el cuerpo ya decodificado, porque algunos
// endpoints devuelven `output` o `message` útiles también cuando fallan.
export class ApiError extends Error {
  constructor(message, status, data) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.data = data;
  }
}

// Sesión del panel (F0-7): el servidor responde 401 `session_required` cuando falta la cookie de
// sesión o ha caducado. La cookie es HttpOnly y el secreto nunca llega al JS: lo único posible es
// avisar, de forma persistente, de que hay que abrir el panel de nuevo con `axiom ui`.
const SESSION_LOST_MESSAGE = 'La sesión del panel no es válida o ha caducado. Ábrelo con `axiom ui`.';
let sessionLost = false;

// isSessionLost dice si ya se detectó la sesión perdida; los sondeos lo consultan para parar.
export function isSessionLost() {
  return sessionLost;
}

function markSessionLost() {
  if (sessionLost) return;
  sessionLost = true;
  if (typeof document === 'undefined' || !document.body) return;
  const overlay = document.createElement('div');
  overlay.id = 'session-lost';
  overlay.className = 'session-lost';
  overlay.setAttribute('role', 'alertdialog');
  overlay.setAttribute('aria-modal', 'true');
  overlay.setAttribute('aria-labelledby', 'session-lost-title');
  const box = document.createElement('div');
  box.className = 'session-lost-box';
  const title = document.createElement('h2');
  title.id = 'session-lost-title';
  title.textContent = 'Sesión no válida';
  const text = document.createElement('p');
  text.textContent = SESSION_LOST_MESSAGE;
  box.append(title, text);
  overlay.append(box);
  document.body.append(overlay);
}

function errorMessage(data, status, statusText) {
  if (data && typeof data === 'object') {
    if (data.error) return String(data.error);
    if (data.message) return String(data.message);
    // Los 409 de «hace falta una decisión» solo traen la etiqueta del estado.
    if (data.statusLabel) return String(data.statusLabel);
  }
  return statusText || `Error HTTP ${status}`;
}

// Peticiones GET en vuelo, por ruta. Si dos pantallas piden lo mismo a la vez
// (Inicio, la barra lateral y la pantalla propia al pulsar Actualizar), comparten
// una sola petición; al terminar se olvida y la siguiente vuelve a consultar.
// Solo se comparte el GET sin cuerpo: las acciones (POST) nunca se agrupan.
const inflight = new Map();

// apiWithHeaders ejecuta la petición y devuelve { data, headers }: el JSON ya
// decodificado y las cabeceras de la respuesta, para los endpoints que avisan por
// ellas (los avisos del listado de incrementos viajan en X-Axiom-Notes).
export function apiWithHeaders(path, opts = {}) {
  const shared = !opts.method && opts.body === undefined;
  if (!shared) return request(path, opts);
  let pending = inflight.get(path);
  if (!pending) {
    pending = request(path, opts).finally(() => inflight.delete(path));
    inflight.set(path, pending);
  }
  return pending;
}

// api ejecuta la petición y devuelve el JSON decodificado (o null si no hay cuerpo).
// Con opts.body serializa JSON y usa POST por defecto.
export async function api(path, opts = {}) {
  const { data } = await apiWithHeaders(path, opts);
  return data;
}

async function request(path, opts) {
  const init = { method: opts.method || 'GET', headers: {} };
  if (opts.body !== undefined) {
    if (!opts.method) init.method = 'POST';
    init.headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(opts.body);
  }

  // Con la sesión perdida no se vuelve a llamar a la API (salvo la comprobación de vida): así
  // se detienen los sondeos y no se acumulan 401.
  if (sessionLost && path !== '/api/health') {
    throw new ApiError(SESSION_LOST_MESSAGE, 401, { code: 'session_required', error: SESSION_LOST_MESSAGE });
  }

  let res;
  try {
    res = await fetch(path, init);
  } catch (err) {
    throw new ApiError(`No se pudo contactar con el servidor: ${err.message}`, 0, null);
  }

  let data = null;
  const text = await res.text();
  if (text) {
    try {
      data = JSON.parse(text);
    } catch (_) {
      data = { message: text };
    }
  }
  if (res.status === 401 && data && data.code === 'session_required') {
    markSessionLost();
    throw new ApiError(SESSION_LOST_MESSAGE, 401, data);
  }
  if (!res.ok) {
    throw new ApiError(errorMessage(data, res.status, res.statusText), res.status, data);
  }
  return { data, headers: res.headers };
}

// escapeHtml escapa todo dato de la API antes de interpolarlo en HTML.
export function escapeHtml(value) {
  if (value === null || value === undefined) return '';
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;');
}
