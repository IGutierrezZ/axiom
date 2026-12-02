// Lógica pura de la comprobación del remoto del repositorio de specs. Sin dependencias para
// poder ejecutarla tal cual con Node en las pruebas.

// Clave de localStorage de la preferencia «comprobar el remoto automáticamente».
export const AUTO_CHECK_KEY = 'axiom.autoRemoteCheck';

// isAutoCheckEnabled: activada salvo que el usuario la haya desactivado. Si el almacenamiento
// no está disponible (modo privado, datos bloqueados) se asume activada.
export function isAutoCheckEnabled(storage) {
  try {
    return !storage || storage.getItem(AUTO_CHECK_KEY) !== 'off';
  } catch {
    return true;
  }
}

export function setAutoCheckEnabled(storage, enabled) {
  try {
    if (storage) storage.setItem(AUTO_CHECK_KEY, enabled ? 'on' : 'off');
  } catch {
    // Sin almacenamiento la preferencia solo vale para esta sesión.
  }
}

// formatLastFetch dice cuándo se comparó por última vez con el remoto.
export function formatLastFetch(iso, nowMs = Date.now()) {
  const at = Date.parse(iso || '');
  if (!iso || Number.isNaN(at)) return 'nunca comprobado';
  const minutes = Math.max(0, Math.floor((nowMs - at) / 60000));
  if (minutes < 1) return 'comparado con el remoto hace menos de un minuto';
  if (minutes < 60) return `comparado con el remoto hace ${minutes} min`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `comparado con el remoto hace ${hours} h`;
  return `comparado con el remoto hace ${Math.floor(hours / 24)} d`;
}

// describeRemoteCheck devuelve el texto de la fila de comprobación y su tono. `fetchError` es el
// último fallo conocido (de la respuesta del POST), que prevalece sobre la antigüedad.
export function describeRemoteCheck(status, fetchError = '', nowMs = Date.now()) {
  if (fetchError) return { text: 'no se pudo comprobar', tone: 'warn' };
  return { text: formatLastFetch(status && status.last_fetch, nowMs), tone: '' };
}

// oldestLastFetch devuelve el last_fetch más antiguo de los repositorios con rama remota: la
// comprobación global solo es tan reciente como la del repositorio que más tiempo lleva sin
// comprobarse. Si alguno nunca se comprobó, devuelve '' («nunca comprobado»).
export function oldestLastFetch(repos) {
  const tracked = (repos || []).filter((repo) => repo && repo.has_upstream);
  if (tracked.length === 0 || tracked.some((repo) => !repo.last_fetch)) return '';
  return tracked.map((repo) => repo.last_fetch).sort()[0];
}

// describeRepo resume una fila de repositorio: «↓N ↑M» si hay commits de diferencia o «al día»,
// y el motivo en texto (nunca solo con color) cuando no se puede comparar o actualizar.
export function describeRepo(repo) {
  const behind = repo.behind || 0;
  const ahead = repo.ahead || 0;
  const reason = repo.blocked_reason || '';
  let summary;
  if (!repo.is_git_repo || !repo.has_upstream) summary = 'sin comparar';
  else if (behind > 0 || ahead > 0) summary = `↓${behind} ↑${ahead}`;
  else summary = 'al día';
  return {
    label: repo.label || repo.id,
    summary,
    reason,
    canPull: repo.can_pull === true,
    tone: reason || behind > 0 ? 'warn' : '',
  };
}
