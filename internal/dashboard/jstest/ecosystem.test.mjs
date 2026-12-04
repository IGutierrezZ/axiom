// Pruebas de core/ecosystem.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  doctorSections, statusView, categoryText, sortChecks, healthSummary, formatBytes,
  formatEcosystemUpgradeSequence, upgradeJobResult, presentUpgradeError, mainCheckView, visibleAgents,
  restartButtonView, failureParts, backupSourceLabel, operationOutcome
} from '../assets/js/core/ecosystem.js';

test('statusView y categoryText traducen y dejan pasar lo desconocido', () => {
  assert.deepEqual(statusView('warning'), { text: 'Aviso', tone: 'warn', icon: 'alert' });
  assert.deepEqual(statusView('raro'), { text: 'raro', tone: 'neutral', icon: 'info' });
  assert.equal(statusView(undefined).text, 'Desconocido');
  assert.equal(categoryText('agent'), 'agente');
  assert.equal(categoryText('otra'), 'otra');
  assert.equal(categoryText(null), '');
});

test('sortChecks ordena errores, avisos, desconocidos y correctos de forma estable', () => {
  const sorted = sortChecks([
    { id: 1, status: 'ok' }, { id: 2, status: 'warning' }, { id: 3, status: 'raro' },
    { id: 4, status: 'error' }, { id: 5, status: 'warning' }, { id: 6, status: 'error' }
  ]);
  assert.deepEqual(sorted.map(c => c.id), [4, 6, 2, 5, 3, 1]);
  assert.deepEqual(sortChecks(null), []);
});

test('doctorSections separa lo del proyecto de lo global', () => {
  const sections = doctorSections([{ id: 'a', category: 'project' }, { id: 'b', category: 'agent' }, { id: 'c' }]);
  assert.deepEqual(sections.map(s => [s.key, s.checks.map(c => c.id)]), [['global', ['b', 'c']], ['project', ['a']]]);
});

test('healthSummary decide el tono del banner', () => {
  assert.deepEqual(healthSummary({ healthy: true, checks: [{ status: 'ok' }] }), {
    total: 1, ok: 1, warnings: 0, errors: 0, other: 0, healthy: true, tone: 'ok', title: 'Ecosistema saludable'
  });
  assert.equal(healthSummary({ healthy: true, checks: [{ status: 'ok' }, { status: 'raro' }] }).tone, 'warn');
  assert.equal(healthSummary({ healthy: false, checks: [] }).tone, 'warn');
  assert.equal(healthSummary({ healthy: true, checks: [{ status: 'warning' }, { status: 'error' }] }).title, 'Ecosistema con errores');
  assert.equal(healthSummary(null).total, 0);
});

test('formatBytes usa la unidad adecuada y calla sin tamaño', () => {
  assert.equal(formatBytes(512), '512 B');
  assert.equal(formatBytes(1536), '1,5 KB');
  assert.equal(formatBytes(1024 * 1024 * 1.25), '1,3 MB');
  assert.equal(formatBytes(0), '');
  assert.equal(formatBytes('x'), '');
});

test('formatEcosystemUpgradeSequence presenta las dos fases', () => {
  assert.equal(formatEcosystemUpgradeSequence({ output: ['a', 'b'] }), 'a\nb');
  assert.equal(formatEcosystemUpgradeSequence({ message: 'solo mensaje' }), 'solo mensaje');
  assert.equal(formatEcosystemUpgradeSequence({
    phases: {
      upgrade: { status: 'updated', restart_required: true, output: ['descargado'] },
      sync: { executed: false, skipped_reason: 'restart-required' }
    }
  }), [
    'Fase upgrade: updated — binario axiom reemplazado',
    'descargado',
    'Fase sync: omitida — reinicia axiom para continuar; después ejecuta sync'
  ].join('\n'));
  assert.equal(formatEcosystemUpgradeSequence({
    phases: { upgrade: { manual_hint: 'go install', error: 'sin red' }, sync: { executed: true, success: false, error: 'falló' } }
  }), [
    'Fase upgrade: desconocido',
    'Actualización manual requerida: go install',
    'Error de upgrade: sin red',
    'Fase sync: ejecutada con errores',
    'Error de sync: falló'
  ].join('\n'));
  assert.match(formatEcosystemUpgradeSequence({ phases: { sync: { skipped_reason: 'otro' } } }), /Fase sync: omitida \(otro\)$/);
});

test('upgradeJobResult devuelve el resultado o lanza con los datos y la orden manual', () => {
  assert.deepEqual(upgradeJobResult({ phase: 'done', result: { success: true } }), { success: true });
  assert.deepEqual(upgradeJobResult({ phase: 'done', message: 'ok' }), { success: true, message: 'ok', output: [] });
  assert.throws(() => upgradeJobResult({ phase: 'failed', message: 'no', manual_hint: 'go install' }), err =>
    err.message === 'no' && err.manualHint === 'go install' && err.data.success === false);
  assert.throws(() => upgradeJobResult(null), /La actualización ha fallado\./);
});

test('presentUpgradeError añade la orden manual salvo que las fases ya la nombren', () => {
  assert.equal(presentUpgradeError({ message: 'caído', manualHint: 'go install' }), 'caído\nPuedes actualizar a mano con: go install');
  const named = { data: { phases: { upgrade: { status: 'failed', manual_hint: 'go install' }, sync: {} } }, manualHint: 'go install' };
  assert.doesNotMatch(presentUpgradeError(named), /Puedes actualizar a mano/);
  assert.equal(presentUpgradeError(null), '');
});

test('mainCheckView compara con la cabeza de main', () => {
  assert.equal(mainCheckView({ status: 'update_available', installed: 'main@a', latest: 'main@b' }).text,
    'main va por delante: main@a → main@b. Para instalarlo, elige el canal Main y pulsa Actualizar.');
  assert.equal(mainCheckView({ status: 'up_to_date', latest: 'main@b' }).tone, 'ok');
  assert.equal(mainCheckView({ status: 'dev_build' }).label, 'sin comparar');
  assert.match(mainCheckView({ current: 'v3.12.0', latest: 'main@c' }).text, /Tu Axiom \(v3\.12\.0\) no se compiló desde main/);
  assert.equal(mainCheckView(null).tone, 'bad');
});

test('visibleAgents deja los instalados y los admitidos con workspace', () => {
  const list = [
    { id: 'a', installed: true }, { id: 'b', supported: true, workspace: true },
    { id: 'c', supported: true }, { id: 'd', workspace: true }, null
  ];
  assert.deepEqual(visibleAgents(list).map(a => a.id), ['a', 'b']);
  assert.deepEqual(visibleAgents(undefined), []);
});

test('restartButtonView solo destaca con versión nueva o reinicio pendiente', () => {
  assert.equal(restartButtonView({ status: 'restart_required' }).emphasis, true);
  assert.equal(restartButtonView({ status: 'update_available', update_available: true, latest: 'v4.0.0' }).title,
    'Instala Axiom v4.0.0 y reinicia el dashboard.');
  assert.match(restartButtonView({ status: 'update_available', update_available: true }).title, /la versión nueva de Axiom/);
  assert.deepEqual(restartButtonView({ status: 'update_available', update_available: false }).label, 'Reiniciar');
  assert.equal(restartButtonView(null).emphasis, false);
});

test('failureParts, backupSourceLabel y operationOutcome', () => {
  assert.deepEqual(failureParts('\n  causa \n detalle\n'), { summary: 'causa', detail: 'causa \n detalle' });
  assert.deepEqual(failureParts('una línea'), { summary: 'una línea', detail: '' });
  assert.deepEqual(failureParts(null), { summary: '', detail: '' });
  assert.equal(backupSourceLabel('sync'), 'Antes de sync');
  assert.equal(backupSourceLabel('antiguo'), '');

  assert.deepEqual(operationOutcome('sync', { success: true }, true), { tone: 'bad', text: 'con errores' });
  assert.deepEqual(operationOutcome('upgrade', { success: false, phases: { upgrade: { restart_required: true } } }, false),
    { tone: 'warn', text: 'reinicio pendiente' });
  assert.deepEqual(operationOutcome('sync', { success: false }, false), { tone: 'bad', text: 'con errores' });
  assert.deepEqual(operationOutcome('upgrade', { phases: { upgrade: { status: 'skipped' } } }, false), { tone: 'warn', text: 'axiom sin actualizar' });
  assert.deepEqual(operationOutcome('backup', null, false), { tone: 'ok', text: 'correcta' });
});
