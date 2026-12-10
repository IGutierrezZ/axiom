// Evidencia de la compuerta `integration` (screens/detalle-puerta.js). Solo `pr_merged` registra un
// commit (RF-ARC-19): con otra clase el núcleo rechaza `commit`, así que el formulario no lo
// muestra ni lo envía (H-115, prov:WEB:2).

export const EVIDENCE_KINDS = [['pr_merged', 'Pull request fusionada'], ['deployment', 'Despliegue'], ['attestation', 'Atestación']];

const DEFAULT_KIND = 'pr_merged';

// evidenceAcceptsCommit dice si la clase registra el commit fusionado.
export function evidenceAcceptsCommit(kind) {
  return kind === 'pr_merged';
}

// evidencePayload compone la evidencia que se envía desde los valores del formulario: recorta los
// textos, omite los vacíos y descarta el commit con una clase que no lo registra.
export function evidencePayload(values) {
  const val = name => String((values && values[name]) || '').trim();
  const evidence = { kind: val('kind') || DEFAULT_KIND };
  ['commit', 'baseRef', 'text'].forEach(k => {
    if (k === 'commit' && !evidenceAcceptsCommit(evidence.kind)) return;
    if (val(k)) evidence[k] = val(k);
  });
  return evidence;
}
