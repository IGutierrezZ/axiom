// Pruebas de los generadores de HTML de core/components.js; las funciones que tocan el
// DOM (copyText, toast, diálogos) quedan fuera. Orden local:
// `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  button, iconButton, chip, badge, statusPill, stateLoading, stateEmpty, stateError, tableWrap, commandChip, setBusy, initials
} from '../assets/js/core/components.js';

test('button e iconButton componen las clases y escapan la etiqueta', () => {
  assert.equal(button({ label: '<Guardar>', variant: 'primary', size: 'sm', attrs: 'data-x' }),
    '<button type="button" class="btn btn-primary btn-sm" data-x>&lt;Guardar&gt;</button>');
  assert.match(button({ label: 'Ir', iconName: 'plus' }), /^<button type="button" class="btn btn-secondary" ><svg /);
  const only = iconButton({ iconName: 'x', label: 'Cerrar "panel"' });
  assert.match(only, /class="btn btn-secondary btn-icon" aria-label="Cerrar &quot;panel&quot;" title="Cerrar &quot;panel&quot;"/);
});

test('chip refleja aria-pressed y el contador opcional', () => {
  assert.equal(chip({ label: 'Bugs' }), '<button type="button" class="chip" aria-pressed="false" >Bugs</button>');
  assert.equal(chip({ label: 'Bugs', pressed: true, count: 0 }),
    '<button type="button" class="chip" aria-pressed="true" >Bugs<span class="chip-count">0</span></button>');
});

test('badge y statusPill nunca dependen solo del color', () => {
  assert.equal(badge('warn', 'Ojo'), '<span class="badge badge-warn">Ojo</span>');
  assert.match(statusPill('bad', 'Error'), /^<span class="badge badge-bad"><svg [^>]*><path d="M18 6 6 18M6 6l12 12"\/><\/svg>Error<\/span>$/);
  assert.match(statusPill('desconocido', 'x'), /<svg /);
});

test('estados de carga, vacío y error con su rol accesible', () => {
  assert.match(stateLoading(), /role="status".*Cargando…/);
  assert.equal(stateEmpty('Nada'), stateEmpty('Nada', ''));
  assert.match(stateEmpty('Nada', 'aún'), /<span class="state-title">Nada<\/span><span>aún<\/span>/);
  assert.match(stateError('<fallo>'), /role="alert".*No se pudo cargar.*&lt;fallo&gt;/);
});

test('tableWrap solo crea la región accesible con etiqueta', () => {
  assert.equal(tableWrap('<table></table>'), '<div class="table-wrap"><table></table></div>');
  assert.equal(tableWrap('<table></table>', 'Datos'), '<div class="table-wrap" role="region" aria-label="Datos" tabindex="0"><table></table></div>');
});

test('commandChip copia la orden escapada y calla sin orden', () => {
  assert.equal(commandChip(''), '');
  const html = commandChip('/sdd-apply "x"');
  assert.match(html, /data-copy="\/sdd-apply &quot;x&quot;" aria-label="Copiar la orden \/sdd-apply &quot;x&quot;"/);
  assert.match(html, /<code>\/sdd-apply &quot;x&quot;<\/code>/);
});

test('setBusy deshabilita el botón y la función devuelta lo restaura', () => {
  const attrs = new Map();
  const btn = {
    innerHTML: '<b>Guardar</b>', disabled: false, textContent: '',
    setAttribute: (k, v) => attrs.set(k, v), removeAttribute: k => attrs.delete(k)
  };
  const restore = setBusy(btn, 'Guardando…');
  assert.equal(btn.disabled, true);
  assert.equal(btn.textContent, 'Guardando…');
  assert.equal(attrs.get('aria-busy'), 'true');
  restore();
  assert.equal(btn.disabled, false);
  assert.equal(btn.innerHTML, '<b>Guardar</b>');
  assert.equal(attrs.has('aria-busy'), false);
  assert.equal(typeof setBusy(null, 'x'), 'function');
});

test('initials toma dos letras', () => {
  assert.equal(initials('axiom'), 'AX');
  assert.equal(initials('mi-proyecto web'), 'MP');
  assert.equal(initials('C:\\repos\\axiom'), 'CR');
  assert.equal(initials(''), '?');
  assert.equal(initials('---'), '?');
});
