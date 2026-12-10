// Pruebas de core/overview.js. La caché pide los datos con fetch; aquí se sustituye por un
// doble que responde según la ruta. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test, beforeEach } from 'node:test';
import assert from 'node:assert/strict';

import { state, set } from '../assets/js/core/state.js';
import {
  SOURCES, POLLED_SOURCES, activeProjectPath, isReportForProject, resetProjectData, onProjectReset, isCurrentProject, projectEpochNow, refreshOverview, sourceData, doctorSummary
} from '../assets/js/core/overview.js';

let routes;
let requests;

// Cada respuesta de `routes` es un valor JSON o una función que lo devuelve (para variar entre llamadas).
globalThis.fetch = async (path) => {
  requests.push(path);
  const route = routes[path];
  if (route === undefined) return new Response(JSON.stringify({ error: 'no existe' }), { status: 404 });
  const body = typeof route === 'function' ? route() : route;
  return new Response(JSON.stringify(body), { status: 200 });
};

beforeEach(() => {
  routes = {};
  requests = [];
  state.projects = null;
});

test('las fuentes arrancan en «cargando» y solo se sondean las de las insignias', () => {
  assert.deepEqual(Object.keys(SOURCES), ['increments', 'doctor', 'sync', 'inbox', 'specs']);
  assert.deepEqual(POLLED_SOURCES, ['increments', 'inbox']);
});

test('activeProjectPath busca el proyecto abierto por id o por ruta', () => {
  assert.equal(activeProjectPath(), '');
  state.projects = { active_workspace: 'p2', projects: [{ id: 'p1', path: '/a' }, { id: 'p2', path: '/b' }] };
  assert.equal(activeProjectPath(), '/b');
  state.projects = { active_workspace: '/a', projects: [{ id: 'p1', path: '/a' }] };
  assert.equal(activeProjectPath(), '/a');
  state.projects = { active_workspace: 'otro', projects: [{ id: 'p1', path: '/a' }] };
  assert.equal(activeProjectPath(), '');
});

test('isReportForProject compara rutas normalizadas y acepta lo que no se puede comparar', () => {
  assert.equal(isReportForProject({ project: 'C:\\Repos\\App\\' }, 'c:/repos/app'), true);
  assert.equal(isReportForProject({ project: '/a' }, '/b'), false);
  assert.equal(isReportForProject({}, '/b'), true);
  assert.equal(isReportForProject({ project: '/a' }, ''), true);
  assert.equal(isReportForProject(null, '/a'), true);
});

test('refreshOverview publica los datos y normaliza las listas nulas', async () => {
  routes['/api/increments'] = null;
  routes['/api/skills/inbox'] = [{ id: 1 }];
  await refreshOverview(['increments', 'inbox', 'desconocida']);
  assert.deepEqual(requests, ['/api/increments', '/api/skills/inbox']);
  assert.deepEqual(state.overview.increments, { status: 'ready', data: [], error: '' });
  assert.deepEqual(sourceData('inbox'), [{ id: 1 }]);
});

test('refreshOverview con force pide ?force=1 y un fallo conserva los datos previos', async () => {
  routes['/api/archive/specs?force=1'] = { domains: 3 };
  await refreshOverview(['specs'], { force: true });
  assert.deepEqual(sourceData('specs'), { domains: 3 });

  routes = {};
  await refreshOverview(['specs']);
  assert.equal(state.overview.specs.status, 'error');
  assert.deepEqual(state.overview.specs.data, { domains: 3 });
  assert.notEqual(state.overview.specs.error, '');
});

test('un informe del Doctor de otro proyecto se reintenta una vez y luego es un error', async () => {
  state.projects = { active_workspace: 'p', projects: [{ id: 'p', path: '/abierto' }] };
  routes['/api/ecosystem/doctor'] = { project: '/otro', checks: [] };
  await refreshOverview(['doctor']);
  assert.equal(requests.length, 2);
  assert.equal(state.overview.doctor.status, 'error');
  assert.match(state.overview.doctor.error, /no corresponde al proyecto abierto/);

  const answers = [{ project: '/otro' }, { project: '/abierto', healthy: true }];
  routes['/api/ecosystem/doctor'] = () => answers.shift();
  await refreshOverview(['doctor']);
  assert.equal(state.overview.doctor.status, 'ready');
  assert.equal(sourceData('doctor').healthy, true);
});

test('resetProjectData vuelve a «cargando» e ignora la respuesta que llega tarde', async () => {
  let release;
  routes['/api/ecosystem/doctor'] = { project: '/viejo' };
  const original = globalThis.fetch;
  globalThis.fetch = (path) => new Promise(resolve => { release = () => resolve(original(path)); });
  try {
    const pending = refreshOverview(['doctor']);
    resetProjectData();
    assert.deepEqual(state.overview.doctor, { status: 'loading', data: null, error: '' });
    release();
    await pending;
    assert.deepEqual(state.overview.doctor, { status: 'loading', data: null, error: '' });
  } finally {
    globalThis.fetch = original;
  }
});

test('la caché de incrementos se pone al día cuando otra pantalla publica la lista', () => {
  set('increments', [{ name: 'a' }]);
  assert.deepEqual(state.overview.increments, { status: 'ready', data: [{ name: 'a' }], error: '' });
  set('increments', null);
  assert.deepEqual(sourceData('increments'), []);
});

test('doctorSummary cuenta lo que no está correcto', () => {
  assert.deepEqual(doctorSummary({ healthy: false, checks: [{ status: 'ok' }, { status: 'warning', id: 'w' }, { status: 'error' }] }), {
    healthy: false, notOk: 2, errors: 1, warnings: 1, first: { status: 'warning', id: 'w' }
  });
  assert.deepEqual(doctorSummary(null), { healthy: false, notOk: 0, errors: 0, warnings: 0, first: null });
});

// H-101: lo que guarda otra pantalla del proyecto abierto (la barra de repositorios) se olvida al
// cambiar de proyecto, y una respuesta lanzada antes del cambio se reconoce como de otra época.
test('resetProjectData avisa a los oyentes y cambia la época del proyecto', () => {
  const calls = [];
  onProjectReset(() => calls.push('repos'));
  const before = projectEpochNow();
  assert.equal(isCurrentProject(before), true);
  resetProjectData();
  assert.deepEqual(calls, ['repos']);
  assert.equal(isCurrentProject(before), false);
  assert.equal(isCurrentProject(projectEpochNow()), true);
});
