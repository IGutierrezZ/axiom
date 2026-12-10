// Pruebas de core/gate-evidence.js: el formulario de evidencia de la compuerta `integration`
// (H-115, prov:WEB:2). Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { EVIDENCE_KINDS, evidenceAcceptsCommit, evidencePayload } from '../assets/js/core/gate-evidence.js';

test('las clases de evidencia y su orden', () => {
  assert.deepEqual(EVIDENCE_KINDS.map(([kind]) => kind), ['pr_merged', 'deployment', 'attestation']);
});

test('solo pr_merged admite el commit', () => {
  assert.equal(evidenceAcceptsCommit('pr_merged'), true);
  assert.equal(evidenceAcceptsCommit('deployment'), false);
  assert.equal(evidenceAcceptsCommit('attestation'), false);
  assert.equal(evidenceAcceptsCommit(''), false);
});

test('la evidencia de pr_merged lleva el commit y recorta los valores', () => {
  assert.deepEqual(evidencePayload({ kind: 'pr_merged', commit: ' abc1234 ', baseRef: ' main ', text: '' }),
    { kind: 'pr_merged', commit: 'abc1234', baseRef: 'main' });
});

test('con otra clase el commit escrito antes no se envía', () => {
  assert.deepEqual(evidencePayload({ kind: 'attestation', commit: 'abc1234', text: 'merges locales' }),
    { kind: 'attestation', text: 'merges locales' });
  assert.deepEqual(evidencePayload({ kind: 'deployment', commit: 'abc1234', text: 'pre' }),
    { kind: 'deployment', text: 'pre' });
});

test('sin clase se toma pr_merged', () => {
  assert.deepEqual(evidencePayload({ commit: 'abc' }), { kind: 'pr_merged', commit: 'abc' });
});
