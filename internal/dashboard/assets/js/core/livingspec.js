// Lógica de presentación pura (sin DOM) de las Specs vivas: documentos tipados de cada
// capacidad y avance de la adopción del legado. Lo pendiente de adoptar se presenta como
// progreso (tono `progress`), nunca como un fallo.

import { formatNumber, plural } from './format.js';

export const ADOPTION_STATE_LABELS = Object.freeze({
  adopted: 'Adoptada',
  discarded: 'Descartada',
  pending: 'Por adoptar'
});

const ADOPTION_STATE_TONES = Object.freeze({
  adopted: 'ok',
  discarded: 'muted',
  pending: 'progress'
});

export const ADOPTION_EMPTY_TITLE = 'Sin documentos del legado';
export const ADOPTION_EMPTY_TEXT = 'No hay documentos del legado: ni `sdd.legacy_sources` los declara, ni los cambios archivados citan ninguno.';
export const ADOPTION_NOTE = 'Lo pendiente es avance por hacer, no un fallo. Este panel solo muestra; la adopción se hace con `axiom archive adopt`.';

const WHOLE_FILE = 'fichero entero';

function asArray(v) {
  return Array.isArray(v) ? v : [];
}

// specDocuments normaliza `entry.documents` del detalle o del catálogo.
export function specDocuments(entry) {
  return asArray(entry && entry.documents).map((d) => ({
    type: String((d && d.type) || ''),
    title: String((d && (d.title || d.type)) || ''),
    path: String((d && d.path) || ''),
    entries: asArray(d && d.entries).map((e) => ({ title: String((e && e.title) || ''), line: Number(e && e.line_number) || 0 })),
    content: String((d && d.content) || '')
  }));
}

// specFilePath es la ruta de spec.md que muestra el visor, con la misma forma que la de los
// documentos tipados (H-179): `path`, relativa a la carpeta maestra (en un multirepo empieza por
// el repositorio de specs). Sin ella, `file_path` recortada a partir de `openspec/`.
export function specFilePath(entry) {
  if (entry && entry.path) return String(entry.path);
  const norm = String((entry && entry.file_path) || '').split('\\').join('/');
  const i = norm.lastIndexOf('/openspec/');
  return i >= 0 ? norm.slice(i + 1) : norm;
}

// catalogDocumentTotals suma documentos y entradas de todas las capacidades del catálogo.
export function catalogDocumentTotals(catalog) {
  let documents = 0;
  let entries = 0;
  for (const spec of asArray(catalog && catalog.specs)) {
    for (const doc of specDocuments(spec)) {
      documents += 1;
      entries += doc.entries.length;
    }
  }
  return { documents, entries };
}

// domainMetaParts da las piezas de la línea de una capacidad; los documentos solo se nombran si existen.
export function domainMetaParts(spec) {
  const reqs = asArray(spec && spec.requirements).length;
  const parts = [
    plural(reqs, 'requisito', 'requisitos'),
    plural((spec && spec.total_scenarios) || 0, 'escenario', 'escenarios')
  ];
  const docs = specDocuments(spec);
  if (docs.length > 0) {
    const entries = docs.reduce((n, d) => n + d.entries.length, 0);
    parts.push(plural(docs.length, 'documento', 'documentos'));
    parts.push(plural(entries, 'entrada', 'entradas'));
  }
  return parts;
}

function adoptionDetail(unit) {
  const lines = [];
  for (const a of asArray(unit.adoptions)) {
    const where = a.change ? `en el cambio ${a.change}` : 'en la spec viva';
    const target = a.document
      ? `la entrada «${a.requirement}» del documento ${a.document} de ${a.capability}`
      : `el requisito «${a.requirement}» de ${a.capability}`;
    lines.push(`Adoptada ${where}: ${target}.`);
  }
  if (unit.discard) {
    const why = unit.discard.reason ? `: ${unit.discard.reason}` : ' (sin motivo indicado)';
    lines.push(`Descartada en el cambio ${unit.discard.change}${why}.`);
  }
  if (lines.length === 0 && unit.state === 'pending') lines.push('Todavía sin adoptar.');
  return lines.join(' ');
}

function unitView(unit) {
  const state = String((unit && unit.state) || '');
  const known = Object.prototype.hasOwnProperty.call(ADOPTION_STATE_LABELS, state);
  const anchor = String((unit && unit.anchor) || '');
  const title = String((unit && unit.title) || '');
  return {
    ref: anchor || WHOLE_FILE,
    title: title || anchor || WHOLE_FILE,
    state,
    label: known ? ADOPTION_STATE_LABELS[state] : (state || 'Sin estado'),
    tone: known ? ADOPTION_STATE_TONES[state] : 'muted',
    detail: adoptionDetail(unit || {})
  };
}

function countsText(adopted, discarded, pending) {
  return [
    plural(adopted, 'adoptada', 'adoptadas'),
    plural(discarded, 'descartada', 'descartadas'),
    plural(pending, 'por adoptar', 'por adoptar')
  ].join(' · ');
}

// adoptionView convierte `axiom.openspec-adoption-status/v1` en lo que pinta el panel.
export function adoptionView(status) {
  const docs = asArray(status && status.documents);
  const totals = { adopted: 0, discarded: 0, pending: 0 };
  const documents = docs.map((d) => {
    const adopted = Number(d.adopted) || 0;
    const discarded = Number(d.discarded) || 0;
    const pending = Number(d.pending) || 0;
    totals.adopted += adopted;
    totals.discarded += discarded;
    totals.pending += pending;
    const exists = d.exists !== false;
    return {
      path: String(d.path || ''),
      exists,
      note: exists ? '' : 'El documento ya no está en el proyecto; solo se listan las unidades que alguien reclama.',
      adopted,
      discarded,
      pending,
      summary: countsText(adopted, discarded, pending),
      units: asArray(d.units).map(unitView)
    };
  });
  return {
    empty: documents.length === 0,
    totals: { ...totals, summary: countsText(totals.adopted, totals.discarded, totals.pending), documents: formatNumber(documents.length) },
    documents,
    warnings: asArray(status && status.warnings).map(String)
  };
}
