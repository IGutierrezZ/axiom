// Pruebas de core/projectform.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  splitList, roleKeyFor, repoPathProblem, buildRoles, specsRepositoryProblem,
  validateProjectForm, violationsFromError, adapterOptions, adapterWarning, adoptionPanel,
  joinSummary, joinRequest, topologyLabel, normalizeRepoPath, repoLabel, buildRepositories
} from '../assets/js/core/projectform.js';

test('splitList limpia espacios y entradas vacías', () => {
  assert.deepEqual(splitList('a, b ,, c'), ['a', 'b', 'c']);
  assert.deepEqual(splitList(''), []);
  assert.deepEqual(splitList(undefined), []);
});

test('roleKeyFor usa la clave tecleada o la deriva del nombre', () => {
  assert.equal(roleKeyFor({ key: ' api ' }), 'api');
  assert.equal(roleKeyFor({ name: 'Front  End' }), 'front-end');
  assert.equal(roleKeyFor({}), '');
});

test('repoPathProblem exige rutas relativas que no salgan del proyecto', () => {
  assert.equal(repoPathProblem(''), '');
  assert.equal(repoPathProblem('src/api'), '');
  assert.equal(repoPathProblem('a/../b'), '');
  assert.match(repoPathProblem('/srv/repo'), /ruta absoluta/);
  assert.match(repoPathProblem('\\\\servidor\\repo'), /ruta absoluta/);
  assert.match(repoPathProblem('C:repo'), /ruta absoluta/);
  assert.match(repoPathProblem('../fuera'), /sale de la carpeta/);
  assert.match(repoPathProblem('src/../../fuera'), /sale de la carpeta/);
});

test('buildRoles normaliza las tarjetas, ignora las vacías y usa «.» sin repositorios', () => {
  const { roles, violations } = buildRoles([
    { key: '', name: 'Back End', repos: 'api, worker', tech: 'go', nonBlocking: true },
    { key: '', name: '', repos: '', tech: '' },
    { key: 'web', name: '', repos: '', tech: '' }
  ]);
  assert.deepEqual(violations, []);
  assert.deepEqual(roles, [
    { key: 'back-end', name: 'Back End', repositories: ['api', 'worker'], non_blocking: true, tech: ['go'] },
    { key: 'web', name: 'web', repositories: ['.'], non_blocking: false }
  ]);
});

test('buildRoles avisa de roles sin identificador, repetidos o con repositorios fuera', () => {
  const { roles, violations } = buildRoles([
    { repos: 'api' },
    { key: 'api' },
    { key: 'api' },
    { key: 'API' },
    { key: 'web', repos: '../fuera' }
  ]);
  assert.equal(roles.length, 2);
  assert.deepEqual(violations, [
    'Hay un rol sin identificador ni nombre: rellena al menos uno de los dos o quítalo.',
    'El identificador de rol «api» está repetido.',
    'Los identificadores «api» y «API» solo se distinguen por las mayúsculas.',
    'El repositorio «../fuera» del rol «web» sale de la carpeta del proyecto: debe quedar dentro de ella.'
  ]);
});

test('specsRepositoryProblem: obligatorio, distinto de la raíz y dentro del proyecto', () => {
  assert.match(specsRepositoryProblem(''), /obligatorio/);
  assert.match(specsRepositoryProblem('./'), /propia carpeta del proyecto/);
  assert.match(specsRepositoryProblem('../specs'), /sale de la carpeta/);
  assert.equal(specsRepositoryProblem('specs'), '');
});

test('validateProjectForm según la topología', () => {
  const embedded = validateProjectForm({ path: '/p', cards: [{ key: 'x', repos: '/abs' }], topology: 'monorepo-embedded' });
  assert.deepEqual(embedded, { roles: [], specsRepository: '', violations: [], warnings: [] });

  const multi = validateProjectForm({ path: ' ', cards: [{ key: 'api' }], topology: 'multirepo', specsRepository: ' specs ' });
  assert.equal(multi.specsRepository, 'specs');
  assert.deepEqual(multi.violations, ['Debes indicar la ruta del proyecto en disco.']);
  assert.equal(multi.roles[0].key, 'api');

  const missingSpecs = validateProjectForm({ path: '/p', cards: [], topology: 'multirepo', specsRepository: '' });
  assert.equal(missingSpecs.specsRepository, '');
  assert.equal(missingSpecs.violations.length, 1);
});

test('normalizeRepoPath y repoLabel: rutas con «/» y la carpeta como etiqueta', () => {
  assert.equal(normalizeRepoPath(' .\\repos\\api\\ '), 'repos/api');
  assert.equal(normalizeRepoPath('./'), '.');
  assert.equal(normalizeRepoPath('  '), '');
  assert.equal(repoLabel('repos/api'), 'api');
  assert.equal(repoLabel('C:\\repos\\proj'), 'proj');
  assert.equal(repoLabel('.'), '.');
});

test('buildRepositories ignora las filas vacías y rechaza rutas fuera o repetidas', () => {
  const { repositories, violations } = buildRepositories(['api', '', ' web/ ', 'API', '/abs', '../fuera']);
  assert.deepEqual(repositories, [{ path: 'api', label: 'api' }, { path: 'web', label: 'web' }]);
  assert.deepEqual(violations, [
    'El repositorio «API» está repetido.',
    'El repositorio «/abs» es una ruta absoluta: debe ser relativa a la carpeta del proyecto.',
    'El repositorio «../fuera» sale de la carpeta del proyecto: debe quedar dentro de ella.'
  ]);
});

test('alta multirepo con repositorios: fullstack por defecto, roles con varios y avisos', () => {
  const base = { path: 'C:\\repos\\proj', topology: 'multirepo', specsRepository: 'specs', repositories: ['api', 'worker', 'web'] };

  const noRoles = validateProjectForm({ ...base, cards: [] });
  assert.deepEqual(noRoles.violations, []);
  assert.deepEqual(noRoles.roles, [{ key: 'fullstack', name: 'proj Fullstack', repositories: ['api', 'worker', 'web'], non_blocking: false }]);
  assert.deepEqual(noRoles.warnings, []);
  assert.equal(validateProjectForm({ ...base, name: 'Ludeka', cards: [] }).roles[0].name, 'Ludeka Fullstack');

  const roles = validateProjectForm({ ...base, cards: [{ key: 'back', repos: ['api', 'Worker'] }, { key: 'qa', repos: ['api'] }] });
  assert.deepEqual(roles.violations, []);
  assert.deepEqual(roles.roles.map(r => [r.key, r.repositories]), [['back', ['api', 'worker']], ['qa', ['api']]]);
  assert.deepEqual(roles.warnings, ['El repositorio «web» no está en ningún rol: Axiom no lo gestionará.']);
  const nested = validateProjectForm({ ...base, repositories: ['repos/api', 'repos/web'], cards: [{ key: 'back', repos: ['repos/api'] }] });
  assert.deepEqual(nested.warnings, ['El repositorio «web» (repos/web) no está en ningún rol: Axiom no lo gestionará.']);

  const empty = validateProjectForm({ ...base, cards: [{ key: 'back', repos: ['api', 'worker', 'web'] }, { key: 'front', repos: [] }] });
  assert.deepEqual(empty.violations, ['El rol «front» no tiene repositorios: marca al menos uno de la lista.']);

  const noList = validateProjectForm({ ...base, repositories: [], cards: [] });
  assert.deepEqual(noList.roles, []);
  assert.deepEqual(validateProjectForm({ ...base, repositories: undefined, cards: [{ key: 'web' }] }).roles[0].repositories, ['.']);
});

test('violationsFromError prefiere las violaciones del servidor', () => {
  assert.deepEqual(violationsFromError({ data: { violations: ['a', 2] } }), ['a', '2']);
  assert.deepEqual(violationsFromError({ message: 'caído', data: { violations: [] } }), ['Error: caído']);
  assert.deepEqual(violationsFromError(undefined), ['Error: fallo desconocido']);
});

test('adapterOptions deshabilita los adaptadores sin modo workspace', () => {
  assert.deepEqual(adapterOptions([
    { id: 'claude-code', name: 'Claude Code', workspace: true },
    { id: 'trae-ide', workspace: false },
    { id: 'kiro', workspace: false, reason: 'solo global' }
  ]), [
    { id: 'claude-code', name: 'Claude Code', disabled: false, reason: '' },
    { id: 'trae-ide', name: 'trae-ide', disabled: true, reason: 'no admite el modo workspace' },
    { id: 'kiro', name: 'kiro', disabled: true, reason: 'solo global' }
  ]);
  assert.deepEqual(adapterOptions(null), []);
});

test('adapterWarning solo avisa del fallo parcial de adaptadores', () => {
  assert.equal(adapterWarning({}), '');
  assert.equal(adapterWarning({ adapters: { error: '' } }), '');
  assert.match(adapterWarning({ adapters: { error: 'sin permisos' } }), /\(sin permisos\)/);
});

test('adoptionPanel resume el informe y solo ofrece la instrucción con orígenes', () => {
  assert.equal(adoptionPanel({}), null);
  assert.equal(adoptionPanel({ adoption: { sources: [], context_candidates: [] } }), null);

  const withSources = adoptionPanel({
    adoption: { sources: [{ path: 'docs/req.md', units: '3' }, { path: 'b.md', units: 2 }], warnings: ['ojo'] },
    adoption_instruction: 'axiom adopt'
  });
  assert.equal(withSources.sourceCount, 2);
  assert.equal(withSources.unitCount, 5);
  assert.deepEqual(withSources.warnings, ['ojo']);
  assert.equal(withSources.instruction, 'axiom adopt');

  const onlyContext = adoptionPanel({
    adoption: { unit_count: 9, context_candidates: [{ path: 'docs', mode: 'maintained' }, { path: 'x', mode: 'raro' }] },
    adoption_instruction: 'axiom adopt'
  });
  assert.equal(onlyContext.unitCount, 9);
  assert.equal(onlyContext.instruction, '');
  assert.deepEqual(onlyContext.candidates.map(c => c.modeLabel), ['mantenida', 'raro']);
  assert.deepEqual(onlyContext.documents, []);
});

test('adoptionPanel agrupa las áreas propuestas por documento (H-32)', () => {
  const panel = adoptionPanel({
    adoption: { sources: [{ path: 'specs/01.md', units: 3 }, { path: 'specs/00.md', units: 1 }] },
    adoption_areas: [
      { source: 'specs/01.md#usuarios', document: 'specs/01.md', title: 'Usuarios', units: 2, change: 'adopcion-usuarios' },
      { source: 'specs/00.md', document: 'specs/00.md', title: '00.md', units: '1', change: 'adopcion-00' },
      { source: 'specs/01.md#informes', document: 'specs/01.md', title: 'Informes', units: 1, change: 'adopcion-informes' }
    ],
    adoption_instruction: 'axiom adopt'
  });
  assert.deepEqual(panel.documents.map(doc => [doc.path, doc.areas.map(area => area.change)]), [
    ['specs/01.md', ['adopcion-usuarios', 'adopcion-informes']],
    ['specs/00.md', ['adopcion-00']]
  ]);
  assert.deepEqual(panel.documents[1].areas[0], { source: 'specs/00.md', title: '00.md', units: 1, change: 'adopcion-00' });
});

test('joinSummary describe lo compartido de una carpeta configurada', () => {
  assert.equal(joinSummary(null), null);
  assert.equal(joinSummary({ configured: false }), null);
  const summary = joinSummary({
    configured: true, name: 'Ludeka', topology: 'multirepo', specs_repository: 'repo-specs',
    roles: ['api', 'web'], integrations: ['azure-devops'], registered: true, config_path: '/p/repo-specs/axiom.yaml'
  });
  assert.equal(summary.name, 'Ludeka');
  assert.equal(summary.registered, true);
  assert.deepEqual(summary.integrations, ['azure-devops']);
  assert.deepEqual(summary.rows, [
    ['Topología', 'Multirepo'],
    ['Repositorio de specs', 'repo-specs'],
    ['Roles', 'api, web'],
    ['Integraciones', 'azure-devops']
  ]);
  assert.deepEqual(joinSummary({ configured: true, roles: [] }).rows, [['Topología', 'Monorepo'], ['Roles', 'fullstack']]);
});

test('topologyLabel muestra «Monorepo» sin cambiar el valor de axiom.yaml', () => {
  assert.equal(topologyLabel('monorepo-embedded'), 'Monorepo');
  assert.equal(topologyLabel('multirepo'), 'Multirepo');
  assert.equal(topologyLabel('otra'), 'otra');
  assert.equal(topologyLabel(undefined), '');
});

test('joinRequest envía solo lo personal, sin topología', () => {
  assert.deepEqual(
    joinRequest({ path: ' /p ', name: ' Mío ', prefs: { worktree_mode: 'in_place' }, autofetch: true, adapters: ['claude-code', ''] }),
    { path: '/p', worktree_mode: 'in_place', autofetch: true, name: 'Mío', adapters: ['claude-code'] }
  );
  assert.deepEqual(joinRequest({ path: '/p' }), { path: '/p', autofetch: false });
});
