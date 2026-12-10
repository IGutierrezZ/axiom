// Pruebas de core/settings.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import {
  groupBySection, settingId, controlHtml, editorHref, pathActionsHtml, readOnlyHtml, collectChanges, errorView,
  relativeFolder, withFolder
} from '../assets/js/core/settings.js';

test('groupBySection respeta el orden de secciones y deja al final las nuevas', () => {
  const groups = groupBySection([
    { section: 'nueva', key: 'n' }, { section: 'git', key: 'g1' }, { section: 'workspace', key: 'w' }, { section: 'git', key: 'g2' }
  ]);
  assert.deepEqual(groups.map(g => [g.section, g.label, g.entries.map(e => e.key)]), [
    ['workspace', 'Proyecto', ['w']],
    ['git', 'Política de ramas', ['g1', 'g2']],
    ['nueva', 'nueva', ['n']]
  ]);
  assert.deepEqual(groupBySection(null), []);
});

test('settingId deriva un id de DOM válido', () => {
  assert.equal(settingId('repositories[api].branch'), 'set-repositories_api__branch');
});

test('controlHtml: el vocabulario cerrado ofrece solo los valores permitidos', () => {
  const html = controlHtml({ key: 'workflow.lane', type: 'enum', allowed: ['odd', 'sdd'], value: 'ask', editable: true, default: 'odd' });
  assert.match(html, /<option value="">Por defecto \(odd\)<\/option>/);
  assert.match(html, /<option value="odd">odd<\/option><option value="sdd">sdd<\/option>/);
  assert.match(html, /<option value="ask" selected>ask \(no válido\)<\/option>/);

  const required = controlHtml({ key: 'k', type: 'enum', allowed: ['a'], value: 'a', required: true, editable: true });
  assert.doesNotMatch(required, /Por defecto/);
  assert.match(required, /<option value="a" selected>a<\/option>/);
});

test('controlHtml pinta booleanos, enteros, listas y texto, y deshabilita lo no editable', () => {
  assert.match(controlHtml({ key: 'b', type: 'bool', value: false, editable: true }), /<option value="false" selected>No<\/option>/);
  const int = controlHtml({ key: 'n', type: 'int', value: 400, min: 0, max: 900, editable: true, default: '400' });
  assert.match(int, /type="number" min="0" max="900" step="1"/);
  assert.match(int, /Por defecto: <code>400<\/code>/);
  assert.match(controlHtml({ key: 'l', type: 'stringList', value: ['a', 'b'], editable: true }), /<textarea [^>]*>a\nb<\/textarea>.*Un elemento por línea/s);
  const text = controlHtml({ key: 't', type: 'string', value: '"><script>', editable: false, description: '<i>d</i>' });
  assert.match(text, / disabled/);
  assert.match(text, /value="&quot;&gt;&lt;script&gt;"/);
  assert.match(text, /&lt;i&gt;d&lt;\/i&gt;/);
  assert.match(controlHtml({ key: 't', type: 'string', editable: true }, 'x', { disabled: true }), /id="x".* disabled/);
});

test('editorHref codifica cada segmento y conserva la unidad de Windows', () => {
  assert.equal(editorHref('C:\\Users\\Íñigo\\mi #repo\\axiom.yaml', 16), 'vscode://file/C:/Users/%C3%8D%C3%B1igo/mi%20%23repo/axiom.yaml:16');
  assert.equal(editorHref('/home/u/a?b&c.yaml', 0), 'vscode://file/home/u/a%3Fb%26c.yaml');
  assert.equal(editorHref('', 1), '');
  assert.equal(editorHref(42), '');
  assert.equal(pathActionsHtml(''), '');
  assert.match(pathActionsHtml('/p/axiom.yaml', 3), /href="vscode:\/\/file\/p\/axiom\.yaml:3".*data-copy-path="\/p\/axiom\.yaml"/);
});

test('readOnlyHtml muestra el valor según su tipo y el motivo', () => {
  assert.match(readOnlyHtml({ key: 'k', value: null }, '/p/axiom.yaml'), /sin declarar/);
  assert.match(readOnlyHtml({ key: 'k', value: [] }, ''), /<span class="dim">vacío<\/span>/);
  assert.match(readOnlyHtml({ key: 'k', value: ['a', 'b'] }, ''), /<code>a, b<\/code>/);
  assert.match(readOnlyHtml({ key: 'k', type: 'yaml', value: 'a: <b>' }, ''), /<pre class="console-out" tabindex="0">a: &lt;b&gt;<\/pre>/);
  assert.match(readOnlyHtml({ key: 'k', value: 1, readOnlyReason: 'se edita a mano', line: 7 }, '/p/axiom.yaml'), /se edita a mano.*axiom\.yaml:7/);
});

test('collectChanges devuelve solo lo cambiado, con su tipo', () => {
  const entries = [
    { key: 'lane', type: 'enum', value: 'odd', editable: true, declared: true },
    { key: 'flag', type: 'bool', value: null, editable: true },
    { key: 'lines', type: 'int', value: 400, editable: true, declared: true },
    { key: 'list', type: 'stringList', value: ['a', 'b'], editable: true },
    { key: 'ro', type: 'string', value: 'x', editable: false },
    { key: 'undeclared', type: 'string', value: null, editable: true, declared: false },
    { key: 'untouched', type: 'string', value: 'y', editable: true }
  ];
  assert.deepEqual(collectChanges(entries, {
    lane: ' odd ', flag: 'true', lines: '', list: 'a\r\n\n b ', ro: 'cambiado', undeclared: ''
  }), { flag: true, lines: null });
  assert.deepEqual(collectChanges(entries, {
    lane: 'sdd', flag: 'false', lines: '12', list: '', undeclared: 'nuevo'
  }), { lane: 'sdd', flag: false, lines: 12, list: null, undeclared: 'nuevo' });
  assert.deepEqual(collectChanges(entries, { lines: '1.5', flag: 'quizá', list: 'c' }), { lines: '1.5', flag: 'quizá', list: ['c'] });
});

test('errorView presenta violaciones y ofrece recargar ante revision_mismatch', () => {
  const html = errorView({ message: 'No válido', data: { violations: ['<a>'], code: 'revision_mismatch' } });
  assert.match(html, /^<div class="alert alert-bad" role="alert"><p>No válido <button [^>]*data-settings-reload>Recargar<\/button><\/p>/);
  assert.match(html, /<li>&lt;a&gt;<\/li>/);
  assert.equal(errorView(null), '<div class="alert alert-bad" role="alert"><p>No se pudieron guardar los ajustes</p></div>');
});

test('controlHtml añade el explorador a una ruta de carpeta editable', () => {
  const entry = { key: 'workspace.specs_repository', label: 'Repositorio de specs', type: 'string', editable: true, value: 'specs', folderBase: 'master' };
  const html = controlHtml(entry, 'k-1');
  assert.match(html, /data-browse-for="k-1"/);
  assert.match(html, /data-folder-base="master"/);
  assert.doesNotMatch(controlHtml(entry, 'k-1', { disabled: true }), /data-browse-for/);
  assert.doesNotMatch(controlHtml({ ...entry, folderBase: '' }, 'k-1'), /data-browse-for/);
});

test('relativeFolder relativiza dentro de la base y deja tal cual lo de fuera', () => {
  assert.equal(relativeFolder('C:\\repos\\p', 'C:\\repos\\p\\specs'), 'specs');
  assert.equal(relativeFolder('C:\\repos\\p\\', 'c:\\Repos\\P\\docs\\legado'), 'docs/legado');
  assert.equal(relativeFolder('C:\\repos\\p', 'C:\\repos\\p'), '.');
  assert.equal(relativeFolder('C:\\repos\\p', 'C:\\repos\\pq'), 'C:\\repos\\pq');
  assert.equal(relativeFolder('/home/u/p', '/home/u/p/specs'), 'specs');
  assert.equal(relativeFolder('/home/u/p', '/home/u/P/specs'), '/home/u/P/specs');
  assert.equal(relativeFolder('', '/x'), '/x');
});

test('withFolder sustituye una ruta y añade a una lista sin repetir', () => {
  assert.equal(withFolder('viejo', 'nuevo', false), 'nuevo');
  assert.equal(withFolder('a\n\nb', 'c', true), 'a\nb\nc');
  assert.equal(withFolder('a\nb', 'a', true), 'a\nb');
  assert.equal(withFolder('', 'a', true), 'a');
});
