// Pruebas de core/livingspec.js (documentos tipados y avance de la adopción).
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { ADOPTION_STATE_LABELS, adoptionView, catalogDocumentTotals, domainMetaParts, specDocuments, specFilePath } from '../assets/js/core/livingspec.js';

const status = {
  schema: 'axiom.openspec-adoption-status/v1',
  warnings: ['aviso uno'],
  documents: [
    {
      path: 'docs/req.md', exists: true, adopted: 3, discarded: 1, pending: 2,
      units: [
        { anchor: 'area-a', title: 'Área A', state: 'adopted', adoptions: [{ capability: 'proyecto', requirement: 'Alta' }] },
        { anchor: 'area-b', title: 'Área B', state: 'adopted', adoptions: [{ change: 'c-1', capability: 'proyecto', document: 'glosario', requirement: 'Cliente' }] },
        { anchor: 'area-c', title: 'Área C', state: 'discarded', discard: { change: 'c-2', reason: 'obsoleto' } },
        { anchor: 'area-d', title: 'Área D', state: 'pending' },
        { anchor: '', title: '', state: 'raro' }
      ]
    }
  ]
};

test('adoptionView: sin documentos es un estado vacío', () => {
  const v = adoptionView({ schema: 's', documents: [], warnings: [] });
  assert.equal(v.empty, true);
  assert.deepEqual(v.documents, []);
  assert.equal(adoptionView(null).empty, true);
});

test('adoptionView: recuentos por documento y totales', () => {
  const v = adoptionView(status);
  assert.equal(v.empty, false);
  const d = v.documents[0];
  assert.deepEqual([d.adopted, d.discarded, d.pending], [3, 1, 2]);
  assert.equal(d.summary, '3 adoptadas · 1 descartada · 2 por adoptar');
  assert.deepEqual([v.totals.adopted, v.totals.discarded, v.totals.pending], [3, 1, 2]);
  assert.deepEqual(v.warnings, ['aviso uno']);
});

test('adoptionView: lo pendiente nunca es un error', () => {
  const v = adoptionView(status);
  const units = v.documents[0].units;
  assert.deepEqual(units.map(u => u.tone), ['ok', 'ok', 'muted', 'progress', 'muted']);
  for (const u of units) assert.ok(['ok', 'muted', 'progress'].includes(u.tone));
  for (const label of Object.values(ADOPTION_STATE_LABELS)) assert.doesNotMatch(label.toLowerCase(), /error|fallo|alerta/);
  assert.equal(units[3].label, ADOPTION_STATE_LABELS.pending);
  assert.doesNotMatch(units[3].detail.toLowerCase(), /error|fallo|alerta/);
});

test('adoptionView: el detalle nombra tipo, spec viva, descarte y fichero entero', () => {
  const units = adoptionView(status).documents[0].units;
  assert.match(units[0].detail, /en la spec viva/);
  assert.doesNotMatch(units[0].detail, /cambio/);
  assert.match(units[1].detail, /documento glosario/);
  assert.match(units[1].detail, /cambio c-1/);
  assert.match(units[2].detail, /cambio c-2: obsoleto/);
  const noReason = adoptionView({ documents: [{ path: 'a.md', units: [{ anchor: 'x', title: 'X', state: 'discarded', discard: { change: 'c' } }] }] });
  assert.match(noReason.documents[0].units[0].detail, /sin motivo/);
  assert.equal(units[4].ref, 'fichero entero');
  assert.equal(units[4].label, 'raro');
});

test('specDocuments: sin documents da [] y normaliza las entradas', () => {
  assert.deepEqual(specDocuments({}), []);
  assert.deepEqual(specDocuments(null), []);
  const docs = specDocuments({ documents: [{ type: 'glosario', title: 'Glosario', path: 'openspec/specs/p/glosario.md', entries: [{ title: 'Cliente', line_number: 3 }], content: '# x' }] });
  assert.deepEqual(docs, [{ type: 'glosario', title: 'Glosario', path: 'openspec/specs/p/glosario.md', entries: [{ title: 'Cliente', line: 3 }], content: '# x' }]);
});

test('domainMetaParts: dos piezas sin documentos; con documentos añade documentos y entradas', () => {
  const base = { requirements: [{}, {}], total_scenarios: 3 };
  assert.deepEqual(domainMetaParts(base), ['2 requisitos', '3 escenarios']);
  const withDocs = { ...base, documents: [{ type: 'glosario', entries: [{ title: 'A', line_number: 1 }, { title: 'B', line_number: 5 }] }] };
  assert.deepEqual(domainMetaParts(withDocs), ['2 requisitos', '3 escenarios', '1 documento', '2 entradas']);
});

test('catalogDocumentTotals suma documentos y entradas', () => {
  assert.deepEqual(catalogDocumentTotals({ specs: [{}] }), { documents: 0, entries: 0 });
  assert.deepEqual(catalogDocumentTotals(null), { documents: 0, entries: 0 });
  const catalog = { specs: [
    { documents: [{ entries: [{ title: 'A' }] }, { entries: [] }] },
    { documents: [{ entries: [{ title: 'B' }, { title: 'C' }] }] },
    {}
  ] };
  assert.deepEqual(catalogDocumentTotals(catalog), { documents: 3, entries: 3 });
});

// H-179: la ruta de spec.md tiene la forma de la de los tipados (`path`, relativa a la carpeta
// maestra); sin ella se recorta `file_path` a partir de `openspec/`, como antes.
test('specFilePath usa path y, sin ella, recorta file_path', () => {
  assert.equal(specFilePath({ path: 'Kvp.Spec/openspec/specs/datos/spec.md', file_path: 'C:/w/Kvp.Spec/openspec/specs/datos/spec.md' }), 'Kvp.Spec/openspec/specs/datos/spec.md');
  assert.equal(specFilePath({ file_path: 'C:\\w\\Kvp.Spec\\openspec\\specs\\datos\\spec.md' }), 'openspec/specs/datos/spec.md');
  assert.equal(specFilePath({ file_path: 'specs/datos/spec.md' }), 'specs/datos/spec.md');
  assert.equal(specFilePath({}), '');
  assert.equal(specFilePath(null), '');
});
