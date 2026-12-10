// Pruebas de core/gate-evidence.js: el formulario de evidencia de la compuerta `integration`
// (H-113, H-114, H-115, RF-WEB-65). Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { EVIDENCE_KINDS, evidenceAccepts, evidencePayload } from '../assets/js/core/gate-evidence.js';

test('las clases de evidencia y su orden', () => {
  assert.deepEqual(EVIDENCE_KINDS.map(([kind]) => kind), ['pr_merged', 'deployment', 'attestation']);
});

test('solo pr_merged admite el commit y la rama base', () => {
  for (const field of ['commit', 'baseRef']) {
    assert.equal(evidenceAccepts('pr_merged', field), true, field);
    assert.equal(evidenceAccepts('deployment', field), false, field);
    assert.equal(evidenceAccepts('attestation', field), false, field);
    assert.equal(evidenceAccepts('', field), false, field);
  }
});

test('solo deployment y attestation admiten el texto', () => {
  assert.equal(evidenceAccepts('pr_merged', 'text'), false);
  assert.equal(evidenceAccepts('deployment', 'text'), true);
  assert.equal(evidenceAccepts('attestation', 'text'), true);
});

test('la evidencia de pr_merged lleva el commit y la rama base y recorta los valores', () => {
  assert.deepEqual(evidencePayload({ kind: 'pr_merged', commit: ' abc1234 ', baseRef: ' main ', text: '' }),
    { kind: 'pr_merged', commit: 'abc1234', baseRef: 'main' });
});

test('con pr_merged el texto escrito antes no se envía (H-113)', () => {
  assert.deepEqual(evidencePayload({ kind: 'pr_merged', commit: 'abc1234', text: 'merges locales' }),
    { kind: 'pr_merged', commit: 'abc1234' });
});

test('con otra clase el commit y la rama base escritos antes no se envían (H-114, H-115)', () => {
  assert.deepEqual(evidencePayload({ kind: 'attestation', commit: 'abc1234', baseRef: 'main', text: 'merges locales' }),
    { kind: 'attestation', text: 'merges locales' });
  assert.deepEqual(evidencePayload({ kind: 'deployment', commit: 'abc1234', baseRef: 'main', text: 'pre' }),
    { kind: 'deployment', text: 'pre' });
});

test('sin clase se toma pr_merged', () => {
  assert.deepEqual(evidencePayload({ commit: 'abc', text: 'x' }), { kind: 'pr_merged', commit: 'abc' });
});
