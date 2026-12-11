# Notas de cambio: el archivo ya no cambia estados en el tracker

Versión: **pendiente: primera versión posterior a v4.1.0** (v4.1.0 no incluye el cambio). Política de versionado: [versionado.md](../versionado.md#notas-de-cambio-de-comportamiento).

## Qué cambia

Antes, el evento `archive` de los plugins de integración (el que lanza `axiom sdd publish --archive`) cambiaba el estado del work item y de sus Tasks en el tracker. Ahora no escribe nada: solo deja el aviso `archive_close_manual`. Los estados se cambian a mano con `axiom integrations archive close --change <cambio>`, que tiene vista previa con `--dry-run`.

## A quién afecta

A quien actualiza desde una versión en la que `archive` cambiaba estados y tiene un evento `archive` todavía en cola (`.integrations-outbox.yaml` del cambio), por ejemplo porque su entrega había fallado. Con la versión nueva ese evento se entrega sin escribir nada en el tracker: la entrega cuenta como hecha y deja el aviso `archive_close_manual` (por ejemplo, en `axiom integrations sync`). El work item y las Tasks de ese cambio se quedan en el estado que tenían.

## Qué hacer

Después de actualizar, por cada cambio que muestre el aviso `archive_close_manual`:

1. Revisa qué cambiaría: `axiom integrations archive close --change <cambio> --dry-run`.
2. Si estás de acuerdo, aplícalo: `axiom integrations archive close --change <cambio>`.

Si no tenías eventos `archive` en cola, no hay nada que hacer. El detalle está en el [manual de inicio](../manual-de-inicio.md) (eventos y estado local de las integraciones).

## Texto para las notas de la release

> **Integraciones: el archivo ya no cambia estados en el tracker.** El evento `archive` solo avisa (`archive_close_manual`); los estados cambian con `axiom integrations archive close --change <cambio>`, con vista previa `--dry-run`. Un `archive` que quedó encolado con una versión anterior se entrega sin escribir nada y deja ese aviso: revisa esos cambios con `--dry-run` y aplica el cierre si procede.
