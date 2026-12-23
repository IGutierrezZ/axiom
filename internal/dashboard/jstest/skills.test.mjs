// Pruebas de core/skills.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { scanView } from '../assets/js/core/skills.js';

test('scanView ofrece el escaneo con autoskills encendido', () => {
  const view = scanView({ scan_enabled: true });
  assert.equal(view.canScan, true);
  assert.equal(view.reason, '');
  assert.match(view.inboxHint, /Analiza el stack/);
});

test('scanView retira el escaneo y explica el motivo del servidor', () => {
  const view = scanView({ scan_enabled: false, reason: 'autoskills está desactivado' });
  assert.equal(view.canScan, false);
  assert.equal(view.reason, 'autoskills está desactivado');
  assert.doesNotMatch(view.inboxHint, /Analiza el stack/);
  assert.doesNotMatch(view.activeHint, /Escanear/);
});

test('scanView siempre da un motivo cuando el escaneo está apagado', () => {
  assert.match(scanView({ scan_enabled: false }).reason, /autoskills desactivado/);
});

test('sin respuesta del servidor, scanView no retira el escaneo', () => {
  for (const status of [null, undefined, {}]) assert.equal(scanView(status).canScan, true);
});
