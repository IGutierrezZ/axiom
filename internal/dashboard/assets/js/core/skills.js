// Lógica de presentación pura (sin DOM) de la pantalla de skills: si se puede escanear el
// registro de autoskills y los textos que dependen de ello.

const SCAN_OFF_REASON = 'Esta versión de Axiom se compiló con autoskills desactivado.';

// scanView traduce GET /api/skills/status. Solo un `scan_enabled: false` explícito retira el
// escaneo: sin respuesta, la pantalla lo ofrece y decide el servidor, que lo rechaza si está apagado.
export function scanView(status) {
  if (status && status.scan_enabled === false) {
    return {
      canScan: false,
      reason: String(status.reason || SCAN_OFF_REASON),
      inboxHint: 'No hay propuestas pendientes. Esta versión de Axiom no propone skills nuevas.',
      activeHint: 'Aún no hay skills instaladas en skills/.'
    };
  }
  return {
    canScan: true,
    reason: '',
    inboxHint: 'No hay propuestas pendientes. Analiza el stack para que Axiom proponga skills del catálogo de autoskills.',
    activeHint: 'Aún no hay skills instaladas en skills/. Aprueba alguna propuesta del buzón o usa «Escanear».'
  };
}
