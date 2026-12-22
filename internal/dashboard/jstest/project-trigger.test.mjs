// Pruebas del botón del selector de proyecto (H-237): core/projects.js y su pintado en shell.js.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { projectTrigger } from '../assets/js/core/projects.js';
import { state } from '../assets/js/core/state.js';
import { renderProjectBlock } from '../assets/js/shell.js';

const UNO = 'C:\\bancos\\kvp25\\uno\\Demo App';
const DOS = 'C:\\bancos\\kvp25\\dos\\Demo App';
const homonyms = {
  active_workspace: 'demo-app',
  projects: [{ id: 'demo-app', name: 'Demo App', path: UNO }, { id: 'demo-app-2', name: 'demo app', path: DOS }]
};

test('con dos proyectos homónimos el botón lleva la ruta abreviada del que se sirve', () => {
  assert.deepEqual(projectTrigger({ name: 'Demo App', root: UNO }, homonyms), {
    pathLabel: '…/uno/Demo App',
    title: UNO,
    label: 'Cambiar de proyecto: Demo App (…/uno/Demo App)'
  });
});

test('sin nombres repetidos el botón no lleva ruta', () => {
  const data = { active_workspace: 'a', projects: [{ id: 'a', name: 'axiom', path: '/a' }, { id: 'b', name: 'otro', path: '/b' }] };
  assert.deepEqual(projectTrigger({ name: 'axiom', root: '/a' }, data), { pathLabel: '', title: '', label: 'Cambiar de proyecto: axiom' });
});

test('cuenta como repetido otro proyecto registrado con el nombre que muestra el botón', () => {
  // El nombre de axiom.yaml puede diferir del guardado en el hub, y la carpeta servida puede no estar en él.
  const other = { id: 'b', name: 'Demo App', path: '/b' };
  const renamed = { active_workspace: 'a', projects: [{ id: 'a', name: 'carpeta', path: '/a' }, other] };
  assert.equal(projectTrigger({ name: 'Demo App', root: '/a' }, renamed).pathLabel, '/a');
  assert.equal(projectTrigger({ name: 'Demo App', root: '/a' }, { active_workspace: '', projects: [other] }).pathLabel, '/a');
});

test('sin lista de proyectos o sin nombre el botón conserva su texto', () => {
  assert.equal(projectTrigger({ name: 'axiom', root: '/a' }, null).label, 'Cambiar de proyecto: axiom');
  assert.equal(projectTrigger({ root: '/a' }, null).label, 'Cambiar de proyecto: Workspace');
});

test('renderProjectBlock pinta la ruta en el botón y la oculta cuando deja de hacer falta', () => {
  const nodes = {};
  const node = (sel) => (nodes[sel] ??= {
    textContent: '', title: '', hidden: true, attrs: {},
    setAttribute(name, value) { this.attrs[name] = value; }
  });
  globalThis.document = { querySelector: node };

  state.workspace = { name: 'Demo App', root: UNO, topology: 'monorepo-embedded', roles: {} };
  state.projects = homonyms;
  renderProjectBlock();
  assert.equal(nodes['#ws-name'].textContent, 'Demo App');
  assert.equal(nodes['#ws-path'].hidden, false);
  assert.equal(nodes['#ws-path'].textContent, '…/uno/Demo App');
  assert.equal(nodes['#ws-path'].title, UNO);
  assert.match(nodes['#project-trigger'].attrs['aria-label'], /…\/uno\/Demo App/);

  state.projects = { active_workspace: 'demo-app', projects: homonyms.projects.slice(0, 1) };
  renderProjectBlock();
  assert.equal(nodes['#ws-path'].hidden, true);
  assert.equal(nodes['#ws-path'].textContent, '');
});
