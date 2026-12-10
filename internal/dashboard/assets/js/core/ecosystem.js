// Lógica pura de Ecosistema (sin DOM): traducción de los valores de la API,
// orden del Doctor, resumen de salud, tamaños y la presentación de la cadena
// upgrade -> sync. Se prueba con Node (ver platform_assets_test.go).

// ---- Traducción al castellano ------------------------------------------------------------

// Los valores que la API declara; cualquier otro se muestra tal cual llega.
export const STATUS_TEXT = { ok: 'Correcto', warning: 'Aviso', error: 'Error' };
export const CATEGORY_TEXT = { agent: 'agente', tool: 'herramienta', environment: 'entorno', global: 'global', project: 'proyecto' };

// Secciones del Doctor: las comprobaciones de la máquina y las del proyecto abierto.
export const DOCTOR_SECTIONS = [
  { key: 'global', title: 'Comprobaciones globales', hint: 'Herramientas, Engram, disco y estado de usuario.' },
  { key: 'project', title: 'Comprobaciones del proyecto', hint: 'Lo que depende del proyecto abierto.' }
];

// doctorSections reparte las comprobaciones (ya ordenadas) por sección; lo que no
// declara categoría de proyecto se cuenta como global.
export function doctorSections(checks) {
  const list = Array.isArray(checks) ? checks : [];
  return DOCTOR_SECTIONS.map(section => ({
    ...section,
    checks: list.filter(c => (c && c.category === 'project' ? 'project' : 'global') === section.key)
  }));
}

// statusView devuelve el texto, el tono (ok | warn | bad | neutral) y el icono de un estado.
export function statusView(status) {
  switch (status) {
    case 'ok': return { text: STATUS_TEXT.ok, tone: 'ok', icon: 'check' };
    case 'warning': return { text: STATUS_TEXT.warning, tone: 'warn', icon: 'alert' };
    case 'error': return { text: STATUS_TEXT.error, tone: 'bad', icon: 'x' };
    default: return { text: String(status || 'Desconocido'), tone: 'neutral', icon: 'info' };
  }
}

export function categoryText(category) {
  return CATEGORY_TEXT[category] || String(category || '');
}

// ---- Doctor ------------------------------------------------------------------------------

const RANK = { error: 0, warning: 1, ok: 3 };

// sortChecks pone primero los errores, luego los avisos, después los estados que
// la interfaz no conoce y al final los correctos. Es estable: respeta el orden original.
export function sortChecks(checks) {
  const list = Array.isArray(checks) ? checks : [];
  return list
    .map((check, index) => ({ check, index, rank: RANK[check && check.status] === undefined ? 2 : RANK[check.status] }))
    .sort((a, b) => a.rank - b.rank || a.index - b.index)
    .map(item => item.check);
}

// healthSummary: cuenta correctos, avisos, errores y otros, y decide el tono del banner.
export function healthSummary(report) {
  const checks = report && Array.isArray(report.checks) ? report.checks : [];
  const count = status => checks.filter(c => c.status === status).length;
  const ok = count('ok');
  const warnings = count('warning');
  const errors = count('error');
  const other = checks.length - ok - warnings - errors;
  const healthy = !!(report && report.healthy);
  let tone = 'ok';
  let title = 'Ecosistema saludable';
  if (errors > 0) {
    tone = 'bad';
    title = 'Ecosistema con errores';
  } else if (!healthy || warnings > 0 || other > 0) {
    tone = 'warn';
    title = 'Ecosistema con avisos';
  }
  return { total: checks.length, ok, warnings, errors, other, healthy, tone, title };
}

// ---- Tamaños ---------------------------------------------------------------------------

// formatBytes: «1,2 MB». Devuelve '' si el servidor no informa del tamaño (0 o ausente).
export function formatBytes(bytes) {
  const n = Number(bytes);
  if (!Number.isFinite(n) || n <= 0) return '';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let value = n;
  let unit = 0;
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024;
    unit += 1;
  }
  const digits = unit === 0 ? 0 : 1;
  let text;
  try {
    text = value.toLocaleString('es-ES', { minimumFractionDigits: digits, maximumFractionDigits: digits });
  } catch (_) {
    text = value.toFixed(digits);
  }
  return `${text} ${units[unit]}`;
}

// ---- Cadena upgrade -> sync ------------------------------------------------------------

// Presenta el resultado de ambas fases de la cadena upgrade->sync (RF-UPD-04),
// incluida la omisión de sync con su motivo y la instrucción de reinicio
// cuando el binario en ejecución fue reemplazado. No inventa estados que el
// DTO no declara: lee exactamente phases.upgrade y phases.sync.
export function formatEcosystemUpgradeSequence(data) {
  if (!data || !data.phases) {
    return ((data && data.output) || []).join('\n') || (data && data.message) || '';
  }
  const upgrade = data.phases.upgrade || {};
  const sync = data.phases.sync || {};
  const lines = [];

  let upgradeLine = 'Fase upgrade: ' + (upgrade.status || 'desconocido');
  if (upgrade.restart_required) upgradeLine += ' — binario axiom reemplazado';
  lines.push(upgradeLine);
  if (upgrade.manual_hint) lines.push('Actualización manual requerida: ' + upgrade.manual_hint);
  if (upgrade.error) lines.push('Error de upgrade: ' + upgrade.error);
  if (upgrade.output && upgrade.output.length) lines.push(...upgrade.output);

  if (sync.executed) {
    lines.push('Fase sync: ejecutada ' + (sync.success ? 'con éxito' : 'con errores'));
    if (sync.output && sync.output.length) lines.push(...sync.output);
    if (sync.error) lines.push('Error de sync: ' + sync.error);
  } else {
    const skipReasons = {
      'restart-required': 'omitida — reinicia axiom para continuar; después ejecuta sync',
      'upgrade-failed': 'omitida — la fase upgrade falló'
    };
    lines.push('Fase sync: ' + (skipReasons[sync.skipped_reason] || ('omitida (' + (sync.skipped_reason || '') + ')')));
  }
  return lines.join('\n');
}

// upgradeJobResult traduce el estado final del trabajo de «Actualizar» (GET
// /api/system/update/status) al DTO de la cadena upgrade->sync que presenta la
// tarjeta (job.result). Un trabajo fallido lanza un error con ese DTO en err.data y
// la orden manual en err.manualHint.
export function upgradeJobResult(job) {
  const data = (job && job.result) || { success: !!job && job.phase !== 'failed', message: (job && job.message) || '', output: [] };
  if (!job || job.phase === 'failed') {
    const err = new Error((job && job.message) || 'La actualización ha fallado.');
    err.data = data;
    err.manualHint = (job && job.manual_hint) || '';
    throw err;
  }
  return data;
}

// presentUpgradeError presenta un «Actualizar» fallido: las fases si las hay (o el
// mensaje) y la orden manual, salvo que las fases ya la nombren.
export function presentUpgradeError(err) {
  const phases = err && err.data && err.data.phases;
  const lines = [phases ? formatEcosystemUpgradeSequence(err.data) : (err && err.message) || ''];
  const hint = err && err.manualHint;
  if (hint && !(phases && phases.upgrade && phases.upgrade.manual_hint === hint)) {
    lines.push('Puedes actualizar a mano con: ' + hint);
  }
  return lines.filter(Boolean).join('\n');
}

// mainCheckView presenta «Buscar en main» (GET /api/system/version/main): si la cabeza
// de main va por delante del Axiom instalado. Un binario de release no lleva commit
// y no se puede comparar; aun así se dice cuál es la cabeza de main.
export function mainCheckView(info) {
  const mine = (info && (info.installed || info.current)) || '';
  const latest = (info && info.latest) || '';
  switch (info && info.status) {
    case 'update_available':
      return { tone: 'warn', label: 'commits nuevos', text: `main va por delante: ${mine} → ${latest}. Para instalarlo, elige el canal Main y pulsa Actualizar.` };
    case 'up_to_date':
      return { tone: 'ok', label: 'al día', text: `Tu Axiom ya está en la cabeza de main (${latest}).` };
    case 'dev_build':
      return { tone: 'neutral', label: 'sin comparar', text: 'Es una compilación de desarrollo: no se compara con main.' };
    default:
      if (latest.startsWith('main@')) {
        return { tone: 'neutral', label: 'sin comparar', text: `La cabeza de main es ${latest}. Tu Axiom (${mine}) no se compiló desde main y no se puede comparar.` };
      }
      return { tone: 'bad', label: 'sin respuesta', text: 'No se pudo consultar main. Inténtalo más tarde.' };
  }
}

// ---- Agentes -----------------------------------------------------------------------------

// visibleAgents deja en la tabla de Agentes los que se pueden usar en el proyecto: los
// admitidos con modo workspace y, aunque ya no lo cumplan, los que están instalados en él.
// Los no admitidos y los que solo tienen configuración global no tendrían nunca botón.
export function visibleAgents(list) {
  return (Array.isArray(list) ? list : []).filter(a => a && (a.installed || (a.supported && a.workspace)));
}

// ---- Botón de reinicio de la barra lateral ---------------------------------------------

const RESTART_LATEST = 'Reiniciar con la última versión';

// brandVersionTag devuelve la versión mayor que muestra la marca de la barra lateral («v4») a partir
// de la versión que sirve el dashboard. Si no se conoce o no empieza por un número (una
// compilación «dev»), devuelve '' y la marca no muestra versión: nunca una fija que mienta.
export function brandVersionTag(current) {
  const match = /^v?(\d+)\./.exec(String(current || '').trim());
  return match ? `v${match[1]}` : '';
}

// restartButtonView decide el aspecto del botón de reinicio (RF-UPD-10). Solo se destaca, con
// «Reiniciar con la última versión», si hay una versión nueva o un reinicio pendiente. En
// cualquier otro caso, también mientras no se conoce la versión, queda discreto con «Reiniciar»
// como salida de emergencia. La acción es la misma en los dos casos.
export function restartButtonView(info) {
  const status = info && info.status;
  if (status === 'restart_required') {
    return { emphasis: true, label: RESTART_LATEST, title: 'Axiom ya está instalado en otra versión: reinicia el dashboard para usarla.' };
  }
  if (status === 'update_available' && info.update_available) {
    const latest = typeof info.latest === 'string' && info.latest ? `Axiom ${info.latest}` : 'la versión nueva de Axiom';
    return { emphasis: true, label: RESTART_LATEST, title: `Instala ${latest} y reinicia el dashboard.` };
  }
  return { emphasis: false, label: 'Reiniciar', title: 'Reinicia el dashboard con el Axiom instalado. Si hay una versión publicada más reciente, la instala antes.' };
}

// servedVersionChanged dice si el servidor sirve ya otra versión de Axiom que la que había al
// cargar la página: pasa cuando el dashboard se reinicia desde fuera (otro `axiom ui`, otro
// binario instalado) y la página sigue con el HTML y el JS anteriores. Sin las dos versiones
// no se afirma nada.
export function servedVersionChanged(loaded, served) {
  return typeof loaded === 'string' && typeof served === 'string' && loaded !== '' && served !== '' && loaded !== served;
}

// ---- Última operación ------------------------------------------------------------------

export const OPERATION_LABEL = {
  sync: 'sync', upgrade: 'upgrade → sync', backup: 'respaldo', restore: 'restauración', install: 'install',
  pin: 'fijar respaldo', unpin: 'soltar respaldo',
  'skill-check': 'axiom skill check', 'skill-index-refresh': 'axiom skill index refresh'
};

// failureParts separa el resultado de una acción fallida en la causa (su primera línea no
// vacía), que se ve en la fila que la lanzó, y el detalle completo, que solo se ofrece cuando
// hay más de una línea.
export function failureParts(text) {
  const full = String(text ?? '').trim();
  const lines = full.split('\n').map(line => line.trim()).filter(Boolean);
  return { summary: lines[0] || '', detail: lines.length > 1 ? full : '' };
}

// backupSourceLabel nombra la operación que creó un respaldo; los manifiestos antiguos no la
// guardan y devuelven ''.
const BACKUP_SOURCE_LABEL = {
  manual: 'Manual', install: 'Antes de install', sync: 'Antes de sync', upgrade: 'Antes de upgrade', uninstall: 'Antes de uninstall'
};

export function backupSourceLabel(source) {
  return BACKUP_SOURCE_LABEL[source] || '';
}

// operationOutcome decide el estado visible de una operación terminada. Un upgrade que
// dejó el binario reemplazado acabó bien, pero queda pendiente reiniciar axiom. Uno cuya
// fase upgrade quedó «skipped» no reemplazó axiom (relevo manual): nunca es «correcta».
export function operationOutcome(kind, data, failed) {
  if (failed) return { tone: 'bad', text: 'con errores' };
  const upgrade = kind === 'upgrade' && data && data.phases && data.phases.upgrade;
  if (upgrade && upgrade.restart_required) return { tone: 'warn', text: 'reinicio pendiente' };
  if (data && data.success === false) return { tone: 'bad', text: 'con errores' };
  if (upgrade && upgrade.status === 'skipped') return { tone: 'warn', text: 'axiom sin actualizar' };
  return { tone: 'ok', text: 'correcta' };
}

// STABLE_RELEASE_TAG es la etiqueta estable exacta que acepta `axiom upgrade --to` (y el
// servidor en POST /api/ecosystem/upgrade): vX.Y.Z sin ceros a la izquierda ni sufijos.
export const STABLE_RELEASE_TAG = /^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/;

// upgradeVersionInput lee el campo «Versión» de «Actualizar herramientas»: vacío es la
// última versión del canal; si no, la versión a la que se lleva Axiom o el motivo por el
// que no vale, con el mismo texto que el servidor.
export function upgradeVersionInput(raw) {
  const version = String(raw ?? '').trim();
  if (!version || STABLE_RELEASE_TAG.test(version)) return { version, error: '' };
  return { version, error: `"${version}" no es una etiqueta estable exacta; usa el formato vX.Y.Z, por ejemplo v3.10.0` };
}

// upgradeVersionConfirm arma la confirmación de llevar Axiom a una versión concreta. Con
// la respuesta de GET /api/ecosystem/upgrade/min-version repite el aviso de `axiom upgrade
// --to`: los proyectos registrados cuya axiom.min_version queda por encima, o que el
// registro no se pudo leer. El aviso no impide seguir.
export function upgradeVersionConfirm(version, check) {
  const bare = String(version).replace(/^v/, '');
  const projects = (check && Array.isArray(check.projects)) ? check.projects : [];
  const unread = !!(check && check.error);
  const lines = [`Axiom pasará a ${version}, también si es anterior a la instalada. Solo cambia Axiom, en el canal estable, con la misma verificación de firma y checksum que una actualización.`];
  if (unread) {
    lines.push(`Aviso: no se pudo leer el registro de proyectos (${check.error}); no se comprueba su axiom.min_version.`);
  } else if (projects.length) {
    lines.push(`Aviso: con Axiom v${bare}, estos proyectos registrados exigen una versión mayor y sus órdenes que escriben fallarán hasta que vuelvas a actualizar:`);
    for (const p of projects) lines.push(`  - ${p.name} (${p.path}): axiom.min_version ${p.required}`);
  }
  lines.push('Si es anterior a la última, define AXIOM_NO_SELF_UPDATE=1 para que las órdenes no te propongan actualizar.');
  const warn = unread || projects.length > 0;
  return { title: `Llevar Axiom a ${version}`, message: lines.join('\n'), confirmLabel: warn ? 'Cambiar igualmente' : 'Cambiar de versión', danger: warn };
}
