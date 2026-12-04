// Pruebas de core/spec.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { parseSpec, emphasizeModals, renderSpec, specStats } from '../assets/js/core/spec.js';

const SPEC = [
  '# Capacidad',
  '',
  'Introducción.',
  '',
  '### Requirement: Publicar el cambio (RF-DIS-02)',
  '',
  'El sistema DEBE publicar.',
  '',
  '#### Scenario: Publicación correcta',
  '',
  '- **DADO** un cambio',
  '- **CUANDO** se aprueba',
  '  y se registra',
  '- **ENTONCES** se publica',
  '- **Y** se avisa',
  '',
  '#### Escenario: Sin rama',
  '- GIVEN nada',
  '- THEN falla',
  '',
  '### Requisito: Retirado (REQ-7) — RETIRADO',
  '',
  '```',
  '### Requirement: dentro de código (RF-X-1)',
  '```',
  '',
  '## Otra sección'
].join('\n');

test('parseSpec separa requisitos, IDs, escenarios y pasos', () => {
  const blocks = parseSpec(SPEC);
  assert.deepEqual(blocks.map(b => b.type), ['md', 'requirement', 'requirement', 'md']);

  const [, first, second, last] = blocks;
  assert.equal(first.id, 'RF-DIS-02');
  assert.equal(first.title, 'Publicar el cambio');
  assert.match(first.body, /El sistema DEBE publicar\./);
  assert.deepEqual(first.scenarios.map(s => s.title), ['Publicación correcta', 'Sin rama']);
  assert.deepEqual(first.scenarios[0].steps, [
    { kw: 'DADO', kind: 'given', text: 'un cambio' },
    { kw: 'CUANDO', kind: 'when', text: 'se aprueba y se registra' },
    { kw: 'ENTONCES', kind: 'then', text: 'se publica' },
    { kw: 'Y', kind: 'and', text: 'se avisa' }
  ]);
  assert.deepEqual(first.scenarios[1].steps.map(s => s.kind), ['given', 'then']);

  assert.equal(second.id, 'REQ-7');
  assert.equal(second.title, 'Retirado — RETIRADO');
  assert.match(second.body, /dentro de código/);
  assert.equal(second.scenarios.length, 0);

  assert.equal(last.text, '## Otra sección');
});

test('parseSpec no toma un paréntesis normal por un ID', () => {
  const [req] = parseSpec('### Requirement: Algo (opcional)');
  assert.equal(req.id, '');
  assert.equal(req.title, 'Algo (opcional)');
});

test('specStats cuenta requisitos y escenarios', () => {
  assert.deepEqual(specStats(SPEC), { requirements: 2, scenarios: 2 });
  assert.deepEqual(specStats(''), { requirements: 0, scenarios: 0 });
});

test('emphasizeModals resalta DEBE y MUST solo en texto', () => {
  assert.equal(emphasizeModals('Se DEBE hacer'), 'Se <strong class="spec-must">DEBE</strong> hacer');
  assert.equal(emphasizeModals('<code>MUST</code> y <a href="x">NO DEBE</a>'), '<code>MUST</code> y <a href="x">NO DEBE</a>');
  assert.equal(emphasizeModals('<strong>MUST NOT</strong>'), '<strong class="spec-must">MUST NOT</strong>');
  assert.equal(emphasizeModals('<span title="DEBE">x</span>'), '<span title="DEBE">x</span>');
});

test('renderSpec escapa los textos y estructura el requisito', () => {
  const html = renderSpec('### Requirement: <img src=x> (RF-A-1)\n#### Scenario: s\n- **DADO** <b>x</b>');
  assert.doesNotMatch(html, /<img|<b>/);
  assert.match(html, /<span class="spec-req-id mono">RF-A-1<\/span>/);
  assert.match(html, /<h3 class="spec-req-title">&lt;img src=x&gt;<\/h3>/);
  assert.match(html, /<li class="spec-step spec-step-given"><span class="spec-kw mono">DADO<\/span><span class="spec-step-text">&lt;b&gt;x&lt;\/b&gt;<\/span><\/li>/);
});
