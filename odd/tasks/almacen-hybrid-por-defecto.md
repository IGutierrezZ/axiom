# ODD: el almacén de las fases SDD es `hybrid` por defecto (S73)
> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/almacen-hybrid-por-defecto.md`, en la rama `fix/almacen-hybrid-por-defecto` (creada desde `main` `8c14aa07b`).
> Espejo de recuperación en Engram: topic `odd/almacen-hybrid-por-defecto/tasks`, proyecto `axiom`.
> Sesión S73 de la ronda 10 de correcciones tras la prueba de migración. Hallazgo: H-251.

Tipo: bug

## Objetivo

Que las fases SDD guarden siempre sus artefactos en OpenSpec y en Engram, también cuando el proyecto no declara `artifact_store` o declara `openspec`.

## Problema y porqué

- Decisión del usuario (2026-12-22): en Axiom los artefactos se guardan siempre en Engram y en OpenSpec.
- La sesión ya fijaba `hybrid` (RF-PRE-07, RF-TOP-13), pero las fases reciben el `artifactStore` de `axiom sdd status`, que sin declaración era `openspec` (RF-PRE-12). Con ese valor, el contrato de persistencia escribe solo ficheros.
- El bloque de instrucciones de fase (`--instructions`) se generaba antes de fijar el almacén, así que un `hybrid` declarado seguía diciendo `Artifact store: openspec`.

## Alcance autorizado

- `internal/sddstatus`: almacén que informa `status`.
- Textos de la doctrina y del contrato de persistencia, con sus golden, y `docs/openspec-config.md`.
- Spec viva: RF-PRE-12 y RF-TOP-13.
- Fuera: los comandos de Claude que fijan `engram` (S67) y el panel (S69).

## Restricciones

- **No cambia de dónde lee el estado.** Sin declaración, los ficheros mandan y `status` no exporta Engram.
- `engram` y `none` declarados se comportan como antes.
- Pruebas locales solo de los paquetes tocados. La batería completa, en la CI.

## Modo de trabajo

- TDD estricto (regla de la ronda): RED observado antes de GREEN; ejecutor `go test <paquete> -count=1 -run <pruebas>`.
- Ruta: todas las tareas en línea (unidades pequeñas, sin disparador de delegación).
- Entrega: `single-pr`, un commit por tarea. Previsión: unas 150 líneas sin contar golden.

## Tareas

- [x] **T1 · `status` informa `hybrid`.** Sin declaración o con `openspec` declarado, en estados normales, bloqueados y archivados, y también en las instrucciones de fase. `resolveStatus` aplica `reportedArtifactStore` en un único punto y vuelve a generar las instrucciones si el almacén cambia; `shouldTryEngram` no se toca. Ruta: inline.
  - RED (`go test ./internal/sddstatus -count=1 -run 'TestFileBackedStatusReportsHybrid|TestDeclaredHybridInstructionsNameHybrid|TestDeclaredNoneIsNotReportedAsHybrid'`): fallan los diez casos de la primera (`ArtifactStore = "openspec", want hybrid`) y la segunda (`Artifact store: openspec` con `hybrid` declarado). La tercera pasa ya: protege lo que no debe cambiar.
  - GREEN: `go test ./internal/sddstatus -count=1`: `ok` salvo las tres pruebas que fijaban el valor antiguo, actualizadas (`TestDeclaredOpenSpecStoreBeatsEngramDataPresence` comprueba ahora además que las rutas son las del disco; el golden de `TestKickoffAbsence…` cambia solo en el almacén).
  - Consumidores: `internal/branch/engine` y `internal/cli` (`-run 'SDDStatus|SDDContinue|SDDGate|SDDPublish|ArchiveContext|Consent|SDDArchive'`): `ok`. En `internal/dashboard` falló `TestIncrementsListingStatusHasATimeBudgetPerRound` con el equipo cargado; repetida doce veces con el cambio y doce sin él, 0 fallos en ambos casos.
- [ ] **T2 · Textos y golden.** Doctrina del orquestador, contratos compartidos y `docs/openspec-config.md`.
- [ ] **T3 · Spec viva y cierre.** RF-PRE-12 y RF-TOP-13, integración y comprobaciones de entrega.

## Decisiones

- **`openspec` declarado se informa como `hybrid`.** El usuario pidió «siempre». Sigue impidiendo que el estado lea Engram.
- **Un cambio que solo existe en Engram se sigue informando como `engram`** cuando no hay declaración (carpeta `.engram` o `AXIOM_SDD_STATUS_ENGRAM`). No tiene carpeta en `openspec/changes`, así que no se puede presentar como `hybrid` sin inventar rutas.

## Criterios de aceptación

- Un proyecto sin `openspec/config.yaml` obtiene `artifactStore: hybrid`, y ese `status` no llama a la exportación de Engram.
- Las instrucciones de fase nombran el mismo almacén que el estado.
- La CI de la PR pasa los checks obligatorios.
