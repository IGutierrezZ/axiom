// Pruebas de core/markdown.js. Orden local: `node --test "internal/dashboard/jstest/*.test.mjs"` (AGENTS.md).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { safeHref, renderInline, renderMarkdown, plainText, firstParagraph } from '../assets/js/core/markdown.js';

test('safeHref solo admite http(s) y mailto', () => {
  assert.equal(safeHref(' https://example.com/a?b=1 '), 'https://example.com/a?b=1');
  assert.equal(safeHref('mailto:equipo@example.com'), 'mailto:equipo@example.com');
  for (const bad of ['javascript:alert(1)', '#ancla', 'docs/a.md', 'data:text/html,x', 'https://a b', '']) {
    assert.equal(safeHref(bad), '', bad);
  }
});

test('renderInline escapa el HTML crudo y aplica el formato en línea', () => {
  assert.equal(renderInline('<script>alert(1)</script>'), '&lt;script&gt;alert(1)&lt;/script&gt;');
  assert.equal(renderInline('**negrita** y *cursiva* y ~~tachado~~'), '<strong>negrita</strong> y <em>cursiva</em> y <del>tachado</del>');
  assert.equal(renderInline('`<b>` en código **no**'), '<code>&lt;b&gt;</code> en código <strong>no</strong>');
  assert.equal(renderInline('snake_case_name'), 'snake_case_name');
  assert.equal(renderInline(null), '');
});

test('renderInline solo enlaza esquemas seguros y nunca carga imágenes', () => {
  assert.equal(
    renderInline('[web](https://example.com)'),
    '<a href="https://example.com" target="_blank" rel="noopener noreferrer">web</a>'
  );
  assert.equal(renderInline('[malo](javascript:alert(1))'), 'malo');
  assert.equal(renderInline('![logo](https://example.com/logo.png)'), 'logo');
  assert.equal(
    renderInline('[q](https://example.com/?a=1&b=2)'),
    '<a href="https://example.com/?a=1&amp;b=2" target="_blank" rel="noopener noreferrer">q</a>'
  );
});

test('renderMarkdown convierte bloques y baja los encabezados dos niveles', () => {
  const html = renderMarkdown([
    '# Título',
    '',
    'Un párrafo',
    'que sigue.',
    '',
    '> cita',
    '',
    '---',
    '',
    '```go',
    'x := "<y>"',
    '```'
  ].join('\n'));
  assert.equal(html, [
    '<h3 class="md-h">Título</h3>',
    '<p>Un párrafo que sigue.</p>',
    '<blockquote class="md-quote">cita</blockquote>',
    '<hr class="md-hr">',
    '<pre class="md-code"><code>x := &quot;&lt;y&gt;&quot;</code></pre>'
  ].join(''));
});

test('renderMarkdown aparta los metadatos YAML y pinta tablas', () => {
  const html = renderMarkdown('---\ntitle: <x>\n---\n| a | b |\n|---|---|\n| 1 |\n');
  assert.ok(html.startsWith('<details class="md-front"><summary>Metadatos</summary><pre class="md-code">title: &lt;x&gt;</pre></details>'));
  assert.match(html, /<th scope="col">a<\/th><th scope="col">b<\/th>/);
  assert.match(html, /<tr><td>1<\/td><td><\/td><\/tr>/);
});

test('renderMarkdown anida listas y marca las casillas', () => {
  const html = renderMarkdown('- uno\n  - dos\n- [x] hecha\n- [ ] pendiente\n\n1. primero');
  // La clase de la lista la decide su primer elemento.
  assert.match(html, /^<ul><li>uno<ul><li>dos<\/li><\/ul><\/li>/);
  assert.match(renderMarkdown('- [ ] a\n- b'), /^<ul class="md-tasks"><li class="md-task">/);
  assert.match(html, /<li class="md-task is-done">.*aria-label="Hecha".*<span class="md-task-text">hecha<\/span>/);
  assert.match(html, /<li class="md-task"><span class="md-check" role="img" aria-label="Pendiente">/);
  assert.match(html, /<ol><li>primero<\/li><\/ol>$/);
});

test('renderMarkdown con sectionStats cuenta las casillas de cada sección e ignora el código', () => {
  const src = [
    '## Fase 1',
    '- [x] a',
    '- [ ] b',
    '### Sub',
    '- [x] c',
    '```',
    '- [ ] dentro de código',
    '```',
    '## Fase 2',
    '- [x] d'
  ].join('\n');
  const html = renderMarkdown(src, { sectionStats: true });
  assert.match(html, /Fase 1<span class="md-count">2\/3 hechas<\/span>/);
  assert.match(html, /Sub<span class="md-count is-done">1\/1 hechas<\/span>/);
  assert.match(html, /Fase 2<span class="md-count is-done">1\/1 hechas<\/span>/);
  assert.doesNotMatch(renderMarkdown(src), /md-count/);
});

test('plainText y firstParagraph extraen texto legible y acotado', () => {
  assert.equal(plainText('**Hola** [mundo](https://x) `ya`'), 'Hola mundo ya');
  const doc = '---\na: b\n---\n# Título\n\n- lista\n\nEl *primer* párrafo\ncontinúa.\n\nOtro.';
  assert.equal(firstParagraph(doc), 'El primer párrafo continúa.');
  assert.equal(firstParagraph('abcdefghij', 6), 'abcde…');
  assert.equal(firstParagraph('```\ncódigo\n```\n'), '');
});
