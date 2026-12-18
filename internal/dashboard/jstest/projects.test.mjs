// Pruebas de core/projects.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { shortPath, projectEntries, projectListHtml } from '../assets/js/core/projects.js';

test('una ruta de Windows corta se muestra entera y con barras normales', () => {
  assert.equal(shortPath('C:\\repos\\KVP25 Axiom Prueba F78'), 'C:/repos/KVP25 Axiom Prueba F78');
});

test('una ruta de Windows larga se abrevia a las dos últimas carpetas', () => {
  assert.equal(shortPath('C:\\Users\\ana\\work\\clientes\\KVP25 Axiom Prueba F78'), '…/clientes/KVP25 Axiom Prueba F78');
});

test('una ruta POSIX corta se muestra entera y una larga se abrevia', () => {
  assert.equal(shortPath('/home/ana/axiom'), '/home/ana/axiom');
  assert.equal(shortPath('/home/ana/work/proyecto/axiom'), '…/proyecto/axiom');
});

test('las barras finales y repetidas no cambian la etiqueta', () => {
  assert.equal(shortPath('C:\\repos\\\\axiom\\'), 'C:/repos/axiom');
  assert.equal(shortPath('/home/ana/work/proyecto/axiom/'), '…/proyecto/axiom');
});

test('una ruta de red (UNC) conserva el prefijo cuando es corta', () => {
  assert.equal(shortPath('\\\\srv\\share\\axiom'), '//srv/share/axiom');
  assert.equal(shortPath('\\\\srv\\share\\equipo\\axiom'), '…/equipo/axiom');
});

test('una ruta ausente o vacía da una etiqueta vacía', () => {
  assert.equal(shortPath(''), '');
  assert.equal(shortPath('   '), '');
  assert.equal(shortPath(undefined), '');
  assert.equal(shortPath(null), '');
  assert.equal(shortPath('/'), '/');
});

test('dos proyectos con el mismo nombre y distinta ruta quedan marcados y con etiquetas distintas', () => {
  const out = projectEntries([
    { id: 'a', name: 'KVP25', path: 'C:\\repos\\KVP25 Axiom Prueba F77' },
    { id: 'b', name: 'kvp25', path: 'C:\\repos\\KVP25 Axiom Prueba F78' },
    { id: 'c', name: 'otro', path: 'C:\\repos\\otro' }
  ]);
  assert.equal(out[0].duplicate, true);
  assert.equal(out[1].duplicate, true);
  assert.equal(out[2].duplicate, false);
  assert.notEqual(out[0].pathLabel, out[1].pathLabel);
  assert.equal(out[0].title, 'C:\\repos\\KVP25 Axiom Prueba F77');
});

test('un nombre único muestra también su ruta pero sin marca de duplicado', () => {
  const [one] = projectEntries([{ id: 'a', name: 'axiom', path: '/home/ana/axiom' }]);
  assert.equal(one.pathLabel, '/home/ana/axiom');
  assert.equal(one.duplicate, false);
});

test('el orden de entrada se conserva y una lista vacía o ausente no falla', () => {
  const out = projectEntries([{ id: 'z', name: 'Z', path: '/z' }, { id: 'a', name: 'A', path: '/a' }]);
  assert.deepEqual(out.map(p => p.id), ['z', 'a']);
  assert.deepEqual(projectEntries(undefined), []);
  assert.deepEqual(projectEntries([]), []);
});

test('el HTML del selector escapa nombre y ruta y conserva id, aria-current e insignia', () => {
  const html = projectListHtml({
    active_workspace: 'b',
    projects: [
      { id: 'a', name: '<b>x</b>', path: 'C:\\repos\\<script>', is_configured: false },
      { id: 'b', name: '<b>x</b>', path: 'C:\\repos\\otro "dos"', is_configured: true }
    ]
  });
  assert.doesNotMatch(html, /<script/i);
  assert.doesNotMatch(html, /<b>x/);
  assert.match(html, /data-project-id="a"[^>]*aria-current="false"/);
  assert.match(html, /data-project-id="b"[^>]*aria-current="true"/);
  assert.equal((html.match(/data-duplicate="true"/g) || []).length, 2);
  assert.equal((html.match(/Sin configurar/g) || []).length, 1);
  assert.match(html, /title="C:\\repos\\&lt;script&gt;"/);
  assert.match(html, /class="project-item-path dim"/);
});

test('un proyecto sin ruta no pinta la línea secundaria ni el title', () => {
  const html = projectListHtml({ active_workspace: '', projects: [{ id: 'a', name: 'solo', is_configured: true }] });
  assert.doesNotMatch(html, /project-item-path/);
  assert.doesNotMatch(html, /title=/);
  assert.doesNotMatch(html, /data-duplicate/);
});

test('el activo también se reconoce por su ruta', () => {
  const html = projectListHtml({ active_workspace: '/p/a', projects: [{ id: 'a', name: 'a', path: '/p/a', is_configured: true }] });
  assert.match(html, /aria-current="true"/);
});

test('sin proyectos el HTML avisa de que no hay ninguno', () => {
  assert.match(projectListHtml({ projects: [] }), /No hay proyectos registrados\./);
  assert.match(projectListHtml(null), /No hay proyectos registrados\./);
});
