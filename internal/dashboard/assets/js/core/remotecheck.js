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
