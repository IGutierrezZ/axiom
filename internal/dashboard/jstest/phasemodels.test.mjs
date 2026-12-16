// Pruebas de core/phasemodels.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  ADAPTER_CLAUDE, ADAPTER_OPENCODE, ADAPTER_COPILOT, ADAPTER_KIRO, NO_CHANGES_MESSAGE,
  splitModelSpec, hasCatalog, assignedSummary, modelInput, effortInput, defaultLabel, rowsFor, phaseGroups,
  validateRows, buildPatch, savedMessage, withSavedAssignments
} from '../assets/js/core/phasemodels.js';

const claude = {
  id: ADAPTER_CLAUDE,
  phases: ['sdd-apply', 'sdd-spec'],
  assignments: { 'sdd-apply': { model: 'sonnet', effort: 'high' } },
  defaults: { 'sdd-spec': { model: 'opus' } },
  options: { models: [{ id: 'sonnet', efforts: ['low', 'high'] }, { id: 'haiku', efforts: [] }] }
};

const opencode = {
  id: ADAPTER_OPENCODE,
  phases: ['sdd-apply'],
  assignments: {},
  options: { providers: [{ id: 'anthropic', name: 'Anthropic', models: [{ id: 'claude-x', name: 'Claude X', variants: ['max'] }, { id: 'plain' }] }] }
};

const copilot = { id: ADAPTER_COPILOT, phases: ['sdd-apply'], options: { suggestions: ['gpt-x'] } };

const kiro = { id: ADAPTER_KIRO, phases: ['sdd-apply'], options: { free_text: true } };

test('splitModelSpec separa por la primera barra o dos puntos', () => {
  assert.deepEqual(splitModelSpec('anthropic/claude/x'), { provider: 'anthropic', model: 'claude/x' });
  assert.deepEqual(splitModelSpec(' openai:gpt '), { provider: 'openai', model: 'gpt' });
  assert.equal(splitModelSpec('sin-proveedor'), null);
  assert.equal(splitModelSpec('/modelo'), null);
  assert.equal(splitModelSpec('proveedor/'), null);
});

test('modelInput elige el control según el adaptador y el catálogo', () => {
  assert.deepEqual(modelInput(claude), { kind: 'select', options: [{ value: 'sonnet', label: 'sonnet' }, { value: 'haiku', label: 'haiku' }] });
  assert.deepEqual(modelInput(opencode), {
    kind: 'grouped',
    groups: [{ label: 'Anthropic', options: [{ value: 'anthropic/claude-x', label: 'Claude X' }, { value: 'anthropic/plain', label: 'plain' }] }]
  });
  assert.equal(hasCatalog({ id: ADAPTER_OPENCODE, options: { providers: [] } }), false);
  assert.deepEqual(modelInput({ id: ADAPTER_OPENCODE }), { kind: 'text', suggestions: [] });
  assert.deepEqual(modelInput(copilot), { kind: 'text', suggestions: ['gpt-x'] });
});

test('effortInput ofrece los esfuerzos o variantes válidos del modelo elegido', () => {
  assert.deepEqual(effortInput(claude, ''), { kind: 'none' });
  assert.deepEqual(effortInput(claude, 'sonnet'), { kind: 'select', values: ['low', 'high'] });
  assert.deepEqual(effortInput(claude, 'desconocido'), { kind: 'select', values: [] });
  assert.deepEqual(effortInput(opencode, 'anthropic/claude-x'), { kind: 'select', values: ['max'] });
  assert.deepEqual(effortInput(copilot, 'gpt-x'), { kind: 'text' });
});

test('defaultLabel explica qué pasa sin asignación', () => {
  assert.equal(defaultLabel(claude, 'sdd-spec'), 'por defecto de Axiom (opus)');
  assert.equal(defaultLabel(claude, 'sdd-apply'), 'sin asignar (hereda)');
  assert.equal(defaultLabel(copilot, 'sdd-apply'), 'hereda el modelo de la conversación');
  assert.equal(defaultLabel(kiro, 'sdd-apply'), 'modelo por defecto de Kiro');
});

test('assignedSummary cuenta las fases con modelo propio', () => {
  assert.equal(assignedSummary(claude), '1 de 2 fases con modelo propio');
  assert.equal(assignedSummary(opencode), 'sin modelos propios: todas las fases heredan');
  assert.equal(assignedSummary({ phases: ['a'], assignments: { a: { model: 'x' }, otra: { model: 'y' } } }), '1 de 1 fase con modelo propio');
});

test('Kiro es texto libre sin esfuerzo por agente', () => {
  assert.deepEqual(modelInput(kiro), { kind: 'text', suggestions: [] });
  assert.deepEqual(effortInput(kiro, ''), { kind: 'none' });
  assert.deepEqual(effortInput(kiro, 'claude-sonnet-4.6'), { kind: 'select', values: [] });
});

test('rowsFor y phaseGroups ordenan las filas por etapa y omiten grupos vacíos', () => {
  assert.deepEqual(rowsFor(claude), [
    { phase: 'sdd-apply', model: 'sonnet', effort: 'high' },
    { phase: 'sdd-spec', model: '', effort: '' }
  ]);
  const groups = phaseGroups([{ phase: 'sdd-apply' }, { phase: 'default' }, { phase: 'sdd-spec' }, { phase: 'jd-judge-a' }]);
  assert.deepEqual(groups.map(g => [g.id, g.rows.map(r => r.phase)]), [
    ['planificacion', ['sdd-spec']],
    ['implementacion', ['sdd-apply']],
    ['revision', ['jd-judge-a']],
    ['otros', ['default']]
  ]);
});

test('validateRows adelanta las reglas del servidor', () => {
  assert.deepEqual(validateRows(claude, [
    { phase: 'a', model: '', effort: '' },
    { phase: 'b', model: '', effort: 'high' },
    { phase: 'c', model: 'opus', effort: '' },
    { phase: 'd', model: 'sonnet', effort: 'max' },
    { phase: 'e', model: 'haiku', effort: 'low' },
    { phase: 'f', model: 'sonnet\n', effort: '' },
    { phase: 'g', model: 'son\u0007net', effort: '' }
  ]), [
    'b: elige un modelo antes de indicar el esfuerzo',
    'c: el modelo «opus» no es válido (opciones: sonnet, haiku)',
    'd: el esfuerzo «max» no es válido para sonnet (opciones: low, high)',
    'e: haiku no admite esfuerzo',
    'g: el modelo y el esfuerzo no pueden llevar saltos de línea ni caracteres de control'
  ]);
  assert.deepEqual(validateRows(opencode, [
    { phase: 'a', model: 'sin-barra' },
    { phase: 'b', model: 'anthropic/otro' },
    { phase: 'c', model: 'anthropic/claude-x', effort: 'min' },
    { phase: 'd', model: 'anthropic/plain', effort: 'max' },
    { phase: 'e', model: 'anthropic/claude-x', effort: 'max' }
  ]), [
    'a: el modelo «sin-barra» debe tener el formato proveedor/modelo',
    'b: el modelo «anthropic/otro» no está en el catálogo de OpenCode',
    'c: la variante «min» no es válida para anthropic/claude-x (opciones: max)',
    'd: anthropic/plain no admite variantes'
  ]);
  assert.deepEqual(validateRows(copilot, [{ phase: 'a', model: 'cualquiera', effort: 'libre' }]), []);
});

test('buildPatch envía solo las fases que cambian y quita las vaciadas', () => {
  const unchanged = buildPatch(claude, rowsFor(claude));
  assert.deepEqual(unchanged.changed, []);
  assert.deepEqual(unchanged.body, { adapter: ADAPTER_CLAUDE, assignments: {} });

  const patch = buildPatch(claude, [
    { phase: 'sdd-apply', model: '', effort: 'high' },
    { phase: 'sdd-spec', model: ' haiku ', effort: '' }
  ]);
  assert.deepEqual(patch.changed, ['sdd-apply', 'sdd-spec']);
  assert.deepEqual(patch.body.assignments, { 'sdd-apply': { model: '' }, 'sdd-spec': { model: 'haiku', effort: '' } });
  assert.deepEqual(patch.violations, ['sdd-apply: elige un modelo antes de indicar el esfuerzo']);

  const effortOnly = buildPatch(claude, [{ phase: 'sdd-apply', model: 'sonnet', effort: 'low' }]);
  assert.deepEqual(effortOnly.body.assignments, { 'sdd-apply': { model: 'sonnet', effort: 'low' } });
});

test('savedMessage resume los ficheros regenerados', () => {
  assert.match(savedMessage({}), /No se ha regenerado ningún fichero/);
  assert.equal(savedMessage({ regenerated: ['a.md'] }), 'Guardado. 1 fichero regenerado: a.md.');
  assert.equal(savedMessage({ regenerated: ['a', 'b', 'c', 'd', 'e', 'f'] }), 'Guardado. 6 ficheros regenerados: a, b, c, d y 2 más.');
  assert.equal(NO_CHANGES_MESSAGE, 'No hay cambios que guardar.');
});

test('withSavedAssignments sustituye las asignaciones sin mutar el bloque', () => {
  const next = withSavedAssignments(claude, { assignments: { x: { model: 'm' } } });
  assert.deepEqual(next.assignments, { x: { model: 'm' } });
  assert.equal(next.options, claude.options);
  assert.deepEqual(claude.assignments, { 'sdd-apply': { model: 'sonnet', effort: 'high' } });
  assert.deepEqual(withSavedAssignments(claude, null).assignments, {});
});
