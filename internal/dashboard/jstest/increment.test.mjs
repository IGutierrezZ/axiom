// Pruebas de core/increment.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  PHASES, phaseIndex, isArchived, typeInfo, typeChip, statusFlag, flagBadge, formatDate, progressBar,
  miniStepper, nextCommand, detailSteps, needsAttention, attentionItems, incrementStats, matchesQuery
} from '../assets/js/core/increment.js';
import { barrierHtml } from '../assets/js/screens/detalle-roles.js';

test('la barrera muestra el estado de las diferidas con marcador y no etiqueta las migrables', () => {
  const html = barrierHtml({
    satisfied: true,
    roles: [{ role: 'web', gate_policy: 'deferred', tasks_found: true, tasks: { pending: 1 } }],
    deferred_tasks: [
      { task_text: 'Humo', reason: 'Tras <despliegue>', state: 'pending', change_dir_ref: 'tasks.web.md:2' },
      { task_text: 'Validación', reason: 'Tras despliegue', state: 'closed', change_dir_ref: 'tasks.web.md:3' },
      { task_text: 'Trabajo por migrar', spec_ref: 'spec.md' }
    ]
  });
  assert.match(html, /Diferida pendiente: Tras &lt;despliegue&gt;/);
  assert.match(html, /Diferida cerrada: Tras despliegue/);
  assert.match(html, /Trabajo por migrar<\/span><code class="dim">spec.md<\/code><\/li>/);
  assert.match(html, /data-migrate="web" data-pending="1"/);
});

test('phaseIndex e isArchived', () => {
  assert.equal(PHASES.length, 7);
  assert.equal(phaseIndex('design'), 2);
  assert.equal(phaseIndex('desconocida'), 0);
  assert.equal(isArchived({ type: 'archived' }), true);
  assert.equal(isArchived(null), false);
});

test('typeInfo prioriza el bug y cae en feature', () => {
  assert.equal(typeInfo({ change_type: 'feature', is_bug: true }).id, 'bug');
  assert.equal(typeInfo({ change_type: 'fix' }).id, 'bug');
  assert.equal(typeInfo({ change_type: 'refactor' }).label, 'Refactor');
  assert.equal(typeInfo({ change_type: 'architecture' }).label, 'Arquitectura');
  assert.equal(typeInfo({ change_type: 'odd' }).id, 'odd');
  assert.equal(typeInfo({}).id, 'feature');
  assert.match(typeChip({ change_type: 'odd' }), /^<span class="type-chip type-odd"><svg .*<\/svg>ODD<\/span>$/);
});

test('statusFlag devuelve una sola bandera por prioridad', () => {
  const all = { ready_for_global_verify: true, waiting_roles: true, ready_for_archive: true, pending_spec: true, ready_for_design: true };
  assert.equal(statusFlag(all).id, 'gverify');
  assert.equal(statusFlag({ ...all, ready_for_global_verify: false, pending_roles: ['api', 'web'] }).label, 'Esperando a: api, web');
  assert.equal(statusFlag({ waiting_roles: true }).label, 'Esperando a roles');
  assert.equal(statusFlag({ ready_for_archive: true, pending_spec: true }).id, 'archive');
  assert.equal(statusFlag({ pending_spec: true, ready_for_design: true }).id, 'spec');
  assert.equal(statusFlag({ ready_for_design: true }).id, 'design');
  assert.equal(statusFlag({}), null);
  assert.equal(statusFlag({ ...all, type: 'archived' }), null);
  assert.equal(flagBadge({}), '');
  assert.match(flagBadge({ ready_for_archive: true }), /^<span class="badge badge-ok">.*Listo para archivar<\/span>$/);
});

test('formatDate solo acepta fechas AAAA-MM-DD', () => {
  assert.equal(formatDate('2026-10-09'), '9 oct 2026');
  assert.equal(formatDate('2026-10-09T00:00:00Z'), '');
  assert.equal(formatDate(''), '');
});

test('progressBar acota y redondea el porcentaje', () => {
  assert.match(progressBar(150), /class="progress is-done".*aria-valuenow="100"/);
  assert.match(progressBar(-5), /aria-valuenow="0"/);
  assert.match(progressBar(33.6, '<x>'), /aria-valuenow="34" aria-label="&lt;x&gt;"/);
  assert.match(progressBar('nada'), /aria-valuenow="0"/);
});

test('miniStepper marca la fase actual y el archivado completo', () => {
  const design = miniStepper({ phase: 'design' });
  assert.match(design, /aria-label="Fase Design, paso 3 de 7"/);
  assert.equal((design.match(/is-done/g) || []).length, 2);
  assert.equal((design.match(/is-current/g) || []).length, 1);
  const archived = miniStepper({ type: 'archived' });
  assert.match(archived, /Archivado, 7 de 7 fases/);
  assert.equal((archived.match(/is-done/g) || []).length, 7);
});

test('nextCommand elige la orden de agente que toca', () => {
  assert.equal(nextCommand({ name: 'c', phase: 'apply', ready_for_global_verify: true }), '/sdd-verify c');
  assert.equal(nextCommand({ name: 'c', phase: 'spec', waiting_roles: true }), '/sdd-continue c');
  assert.equal(nextCommand({ name: 'c', phase: 'apply', waiting_roles: true, ready_for_archive: true }), '/sdd-apply c');
  assert.equal(nextCommand({ name: 'c', phase: 'verify', ready_for_archive: true }), '/sdd-archive c');
  assert.equal(nextCommand({ name: 'c', phase: 'verify' }), '/sdd-apply c');
  assert.equal(nextCommand({ name: 'c', phase: 'archive' }), '');
  assert.equal(nextCommand({ name: 'c', type: 'archived' }), '');
  assert.equal(nextCommand(null), '');
});

// H-178: manda el nextRecommended del status nativo; las banderas de ficheros solo
// deciden cuando el status no se pudo leer.
test('nextCommand sigue el nextRecommended del status', () => {
  const applied = { name: 'c', phase: 'apply', ready_for_global_verify: true };
  assert.equal(nextCommand({ ...applied, nextRecommended: 'await-gate', pendingGate: 'integration' }), '');
  assert.equal(nextCommand({ ...applied, nextRecommended: 'archive' }), '/sdd-archive c');
  assert.equal(nextCommand({ ...applied, nextRecommended: 'verify' }), '/sdd-verify c');
  assert.equal(nextCommand({ ...applied, nextRecommended: 'apply' }), '/sdd-apply c');
  assert.equal(nextCommand({ ...applied, nextRecommended: 'resolve-blockers' }), '');
  for (const route of ['propose', 'spec', 'design', 'tasks']) {
    assert.equal(nextCommand({ ...applied, nextRecommended: route }), '/sdd-continue c');
  }
  assert.equal(nextCommand({ ...applied, nextRecommended: 'ruta-futura' }), '/sdd-verify c');
  assert.equal(nextCommand({ name: 'c', type: 'archived', nextRecommended: 'archive' }), '');
});

test('detailSteps deriva el paso actual de los artefactos y de la fase', () => {
  const steps = detailSteps({
    summary: { phase: 'tasks', tasks_total: 0 },
    has_proposal: true,
    has_spec: false
  });
  assert.deepEqual(steps.map(s => s.state), ['done', 'done', 'done', 'current', 'todo', 'todo', 'todo']);

  const archived = detailSteps({ summary: { phase: 'explore' }, has_archive: true });
  assert.ok(archived.every(s => s.state === 'done'));
});

test('detailSteps desglosa el Apply multirol y la barrera cerrada', () => {
  const steps = detailSteps({
    summary: { phase: 'apply', tasks_total: 4, tasks_completed: 1, progress_pct: 25 },
    has_proposal: true, has_spec: true, has_design: true, has_tasks: true,
    barrier_report: {
      satisfied: false,
      blockers: ['falta web'],
      roles: [
        { role: 'api', name: 'API', tasks_found: true, tasks: { total: 2, completed: 2 } },
        { role: 'web', tasks_found: false },
        { role: 'qa', verify_done: true, tasks: { total: 3, completed: 1 } }
      ]
    }
  });
  const apply = steps[4];
  assert.equal(apply.state, 'current');
  assert.equal(apply.detail, '1/4 tareas');
  assert.equal(apply.pct, 25);
  assert.equal(apply.waiting, true);
  assert.equal(apply.blocker, 'falta web');
  assert.deepEqual(apply.roles, [
    { id: 'api', label: 'API', pct: 100, status: { tone: 'ok', text: '2/2' } },
    { id: 'web', label: 'web', pct: 0, status: { tone: 'muted', text: 'sin tasks' } },
    { id: 'qa', label: 'qa', pct: 33, status: { tone: 'ok', text: 'verificado' } }
  ]);
});

test('attentionItems ordena por rango y luego por nombre', () => {
  const items = attentionItems([
    { name: 'b', ready_for_design: true },
    { name: 'a', pending_spec: true },
    { name: 'z', ready_for_global_verify: true },
    { name: 'tranquilo' },
    { name: 'w', waiting_roles: true }
  ]);
  assert.deepEqual(items.map(i => i.inc.name), ['z', 'w', 'a', 'b']);
  assert.equal(needsAttention({ name: 'tranquilo' }), false);
  assert.deepEqual(attentionItems(null), []);
});

test('incrementStats resume el flujo SDD sin las features ODD', () => {
  const stats = incrementStats([
    { name: 'a', phase: 'spec', tasks_total: 4, tasks_completed: 1 },
    { name: 'b', phase: 'verify', change_type: 'fix', ready_for_archive: true, tasks_total: 2, tasks_completed: 2 },
    { name: 'c', phase: 'archive' },
    { name: 'd', type: 'archived' },
    { name: 'e', phase: 'apply', change_type: 'odd', tasks_total: 10 }
  ]);
  assert.equal(stats.active, 3);
  assert.equal(stats.bugs, 1);
  assert.equal(stats.archived, 2);
  assert.equal(stats.tasksDone, 3);
  assert.equal(stats.tasksTotal, 6);
  assert.equal(stats.pct, 50);
  assert.equal(stats.verifying, 1);
  assert.equal(stats.readyForArchive, 1);
  assert.deepEqual(stats.byPhase.map(p => [p.id, p.count, p.bugs]), [
    ['explore', 0, 0], ['spec', 1, 0], ['design', 0, 0], ['tasks', 0, 0], ['apply', 0, 0], ['verify', 1, 1]
  ]);
  assert.equal(incrementStats([]).pct, 0);
});

test('matchesQuery busca por nombre, título y external_ref sin mayúsculas ni tildes', () => {
  const odd = { name: 'f2-escala', title: 'Búsqueda de incrementos', external_ref: 'ado:1234' };
  assert.equal(matchesQuery(odd, ''), true);
  assert.equal(matchesQuery(odd, '   '), true);
  assert.equal(matchesQuery(odd, 'ESCALA'), true);
  assert.equal(matchesQuery(odd, 'busqueda INCREMENTOS'), true);
  assert.equal(matchesQuery(odd, 'ado:1234'), true);
  assert.equal(matchesQuery(odd, '1234 escala'), true);
  assert.equal(matchesQuery(odd, 'escala otra'), false);
  assert.equal(matchesQuery({ name: 'inc-01', title: 'Ñandú' }, 'nandu'), true);
  assert.equal(matchesQuery({ name: '2026-01-02-inc-02-panel' }, 'panel'), true);
  assert.equal(matchesQuery({ name: 'inc-03' }, 'ado'), false);
  assert.equal(matchesQuery(null, 'x'), false);
  assert.equal(matchesQuery(null, ''), true);
});
