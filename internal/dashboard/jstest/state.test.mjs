// Pruebas de core/state.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { state, on, set } from '../assets/js/core/state.js';

test('set guarda el valor y avisa a todos los oyentes de esa clave, y solo a ellos', () => {
  const seen = [];
  on('workspace', value => seen.push(['a', value]));
  on('workspace', value => seen.push(['b', value]));
  on('projects', value => seen.push(['otra', value]));

  set('workspace', { name: 'demo' });

  assert.deepEqual(state.workspace, { name: 'demo' });
  assert.deepEqual(seen, [['a', { name: 'demo' }], ['b', { name: 'demo' }]]);
});

test('set sin oyentes solo guarda el valor', () => {
  set('increments', [1, 2]);
  assert.deepEqual(state.increments, [1, 2]);
});

test('un mismo oyente registrado dos veces recibe un único aviso', () => {
  let calls = 0;
  const fn = () => { calls += 1; };
  on('overview', fn);
  on('overview', fn);
  set('overview', {});
  assert.equal(calls, 1);
});
