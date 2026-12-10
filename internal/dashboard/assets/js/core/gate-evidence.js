// Evidencia de la compuerta `integration` (screens/detalle-puerta.js). Cada clase registra unos
// campos (RF-ARC-19): `pr_merged`, el commit fusionado y la rama base contra la que se comprueba;
// `deployment` y `attestation`, el texto. El núcleo rechaza un campo que la clase no registra, así
// que el formulario no lo muestra ni lo envía (H-113, H-114, H-115, RF-WEB-65).

export const EVIDENCE_KINDS = [['pr_merged', 'Pull request fusionada'], ['deployment', 'Despliegue'], ['attestation', 'Atestación']];

export const EVIDENCE_FIELDS = ['commit', 'baseRef', 'text'];

const DEFAULT_KIND = 'pr_merged';

const KIND_FIELDS = {
  pr_merged: ['commit', 'baseRef'],
  deployment: ['text'],
  attestation: ['text'],
};

// evidenceAccepts dice si la clase registra el campo (`commit`, `baseRef` o `text`).
export function evidenceAccepts(kind, field) {
  return (KIND_FIELDS[kind] || []).includes(field);
}

// evidencePayload compone la evidencia que se envía desde los valores del formulario: recorta los
// textos, omite los vacíos y descarta los campos que la clase no registra.
export function evidencePayload(values) {
  const val = name => String((values && values[name]) || '').trim();
  const evidence = { kind: val('kind') || DEFAULT_KIND };
  EVIDENCE_FIELDS.forEach(k => {
    if (evidenceAccepts(evidence.kind, k) && val(k)) evidence[k] = val(k);
  });
  return evidence;
}
