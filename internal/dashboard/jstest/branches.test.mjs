// Pruebas de core/branches.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  parseNotes, pendingArchiveBadge, branchBadge, defaultWorktreeRoot, registrationPrefs, effectivePrefsText,
  decisionOf, createWithDecision, WorkItemStartError, workItemFailure, startFromWorkItem
} from '../assets/js/core/branches.js';

// apiError imita el ApiError de core/api.js: mensaje, estado HTTP y cuerpo decodificado.
function apiError(message, status, data) {
  return Object.assign(new Error(message), { status, data });
}

const DECISION = { code: 'decision_required', decision: { question: '¿Cómo?', choices: [{ answer: 'worktree' }, { answer: '' }, null] } };

test('parseNotes solo acepta un array JSON de textos no vacíos', () => {
  assert.deepEqual(parseNotes('["a", " ", 3, "b"]'), ['a', 'b']);
  assert.deepEqual(parseNotes('{"a":1}'), []);
  assert.deepEqual(parseNotes('no json'), []);
  assert.deepEqual(parseNotes(null), []);
});

test('las insignias escapan los datos del servidor', () => {
  assert.equal(pendingArchiveBadge({}), '');
  assert.match(pendingArchiveBadge({ pendingArchive: true, name: '<c>' }), /--change &lt;c&gt; --archive/);
  assert.equal(branchBadge({}), '');
  const badge = branchBadge({ branch: 'inc/<x>', worktreePath: 'C:\\wt\\"x"' });
  assert.match(badge, /title="Worktree: C:\\wt\\&quot;x&quot;"/);
  assert.match(badge, /inc\/&lt;x&gt;<\/span>$/);
  assert.match(branchBadge({ branch: 'b' }), /title="Rama del cambio"/);
});

test('defaultWorktreeRoot añade -wt a una ruta con carpeta', () => {
  assert.equal(defaultWorktreeRoot('C:\\repos\\axiom\\'), 'C:\\repos\\axiom-wt');
  assert.equal(defaultWorktreeRoot('/srv/app'), '/srv/app-wt');
  assert.equal(defaultWorktreeRoot('axiom'), '');
  assert.equal(defaultWorktreeRoot('C:\\'), '');
  assert.equal(defaultWorktreeRoot(''), '');
});

test('registrationPrefs no envía el modo por defecto ni la raíz vacía', () => {
  assert.deepEqual(registrationPrefs('worktree', ''), {});
  assert.deepEqual(registrationPrefs(' in-place ', ' /wt '), { worktree_mode: 'in-place', worktree_root: '/wt' });
  assert.equal(effectivePrefsText({ mode: 'worktree', root: '/wt' }), 'Vigentes: modo worktree, raíz /wt');
  assert.equal(effectivePrefsText({ mode: 'worktree' }), '');
});

test('decisionOf solo reconoce un 409 decision_required con respuestas', () => {
  assert.deepEqual(decisionOf(apiError('x', 409, DECISION)), { question: '¿Cómo?', choices: [{ answer: 'worktree' }] });
  assert.equal(decisionOf(apiError('x', 400, DECISION)), null);
  assert.equal(decisionOf(apiError('x', 409, { code: 'decision_required', decision: { choices: [] } })), null);
  assert.equal(decisionOf(apiError('x', 409, { code: 'otro' })), null);
  assert.equal(decisionOf(null), null);
});

test('createWithDecision repite una vez con la respuesta elegida', async () => {
  const calls = [];
  const post = async payload => {
    calls.push(payload);
    if (!payload.mode) throw apiError('decide', 409, DECISION);
    return { success: true, name: payload.name };
  };
  const asked = [];
  const result = await createWithDecision(post, async d => { asked.push(d.question); return 'worktree'; }, { name: 'c' });
  assert.deepEqual(result, { success: true, name: 'c' });
  assert.deepEqual(calls, [{ name: 'c' }, { name: 'c', mode: 'worktree' }]);
  assert.deepEqual(asked, ['¿Cómo?']);
});

test('createWithDecision: cancelar, decisión repetida, rechazos y success false', async () => {
  const alwaysDecide = async () => { throw apiError('decide', 409, DECISION); };
  await assert.rejects(createWithDecision(alwaysDecide, async () => null, {}), /Creación cancelada/);
  await assert.rejects(createWithDecision(alwaysDecide, async () => 'worktree', {}), /volvió a pedir la decisión/);

  const refused = async () => { throw apiError('Rama ocupada.', 409, { code: 'busy', continuation: 'axiom branch done' }); };
  await assert.rejects(createWithDecision(refused, async () => 'x', {}), { message: 'Rama ocupada. Continuación: axiom branch done' });

  const plain = apiError('caído', 500, null);
  await assert.rejects(createWithDecision(async () => { throw plain; }, async () => 'x', {}), err => err === plain);

  await assert.rejects(createWithDecision(async () => ({ success: false, error: 'nombre inválido' }), async () => 'x', {}), /nombre inválido/);
});

test('workItemFailure reúne motivo, continuación y acciones permitidas', () => {
  const err = workItemFailure(apiError('No se pudo.', 409, {
    reason: 'sin acceso', continuation: 'revisa el PAT', envVar: 'AZURE_PAT', change: 'wi-1', actions: ['retry', 'borrar', 'discard']
  }));
  assert.ok(err instanceof WorkItemStartError);
  assert.equal(err.message, 'No se pudo. Motivo: sin acceso Continuación: revisa el PAT Variable de entorno: AZURE_PAT');
  assert.equal(err.change, 'wi-1');
  assert.deepEqual(err.actions, ['retry', 'discard']);

  const noChange = workItemFailure({ data: { actions: ['retry'] } });
  assert.equal(noChange.message, 'El alta desde el work item ha fallado.');
  assert.deepEqual(noChange.actions, []);
});

test('startFromWorkItem repite con {change, mode} sin repetir la fase 1', async () => {
  const calls = [];
  const post = async payload => {
    calls.push(payload);
    if (!payload.mode) throw apiError('decide', 409, { ...DECISION, change: 'wi-1' });
    return { ok: true };
  };
  const result = await startFromWorkItem(post, async () => 'worktree', { from: 'AB#1', intent: 'i', type: 'feature' });
  assert.deepEqual(result, { ok: true });
  assert.deepEqual(calls[1], { change: 'wi-1', mode: 'worktree', intent: 'i', type: 'feature' });
});

test('startFromWorkItem deja el staging ofrecible al cancelar o fallar después', async () => {
  const decide = async () => { throw apiError('decide', 409, { ...DECISION, change: 'wi-1' }); };
  await assert.rejects(startFromWorkItem(decide, async () => null, {}), err =>
    err instanceof WorkItemStartError && err.change === 'wi-1' && err.actions.join() === 'retry,discard' && /Alta cancelada/.test(err.message));
  await assert.rejects(startFromWorkItem(decide, async () => 'worktree', {}), err =>
    err.change === 'wi-1' && /volvió a pedir la decisión/.test(err.message));

  // Sin `change` la decisión no puede repetirse: es un fallo de la fase 1.
  const noStaging = async () => { throw apiError('decide', 409, DECISION); };
  await assert.rejects(startFromWorkItem(noStaging, async () => 'x', {}), err => err instanceof WorkItemStartError && err.change === '');
});
