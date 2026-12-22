# ODD: los comandos SDD de Claude usan el almacén del estado nativo (comandos-sdd-almacen)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/comandos-sdd-almacen.md`. Espejo Engram: `odd/comandos-sdd-almacen/tasks`, proyecto `axiom`.
> Rama: `fix/comandos-sdd-almacen` · worktree `C:\repos\axiom-wt\comandos-sdd-almacen\axiom`.

Tipo: bug

## Objetivo

Que ningún comando SDD de Claude fije un almacén de artefactos: los seis que lo hacían toman el `artifactStore` de `axiom sdd status` y siguen el contrato de persistencia (H-246, P2).

## Problema y porqué (verificado en `main` `8c14aa07b`)

- `internal/assets/claude/commands/sdd-{init,apply,archive,explore,onboard,verify}.md` llevan «Artifact store mode: engram» en `CONTEXT` y un bloque «ENGRAM PERSISTENCE (artifact store mode: engram)».
- En F7.9 (KVP25), `/sdd-init` lanzó el subagente en modo `engram`: el contexto quedó solo en Engram, sin `openspec/config.yaml`.
- RF-PRE-12 (`openspec/specs/sdd-preflight-configuration/spec.md`) manda que las fases usen el almacén que devuelve `axiom sdd status`. En Axiom los artefactos se guardan siempre en Engram y en OpenSpec.
- `sdd-explore.md` añade «do NOT create any files», que con `hybrid` impide escribir `exploration.md`.
- Los agentes `sdd-init` de Claude, Copilot, Cursor y Kiro dicen «per user preference»: el almacén no es una preferencia de la persona.

## Alcance

- Los seis comandos y sus golden (`testdata/golden/sdd-claude-cmd-sdd-*.golden`).
- El paso 2 de los cuatro agentes `sdd-init` con ese texto.
- Una prueba de contrato en `internal/assets`.

**Fuera de alcance (S73):** `internal/assets/skills/_shared/**`, `internal/assets/claude/sdd-orchestrator-workflow.md`, `internal/sddstatus/**` y las specs de almacén.

## Decisiones

- El almacén se lee del estado nativo. Si el estado no se puede resolver, el comando lo dice y para: no elige uno por defecto, como pide `persistence-contract.md`.
- Las lecturas van al localizador de `artifactPaths` (fichero o `topic_key`), no a Engram primero: es lo que fija el contrato para `hybrid`.
- Las instrucciones de Engram (`topic_key`, `capture_prompt: false`, `mem_get_observation` tras `mem_search`) se conservan como «copia de Engram», junto a la de ficheros.
- Una exploración sin cambio con nombre no tiene fichero en `openspec/`: así lo define la skill `sdd-explore`, que no se toca.

## Impacto en la spec

Sin impacto en la spec
Motivo: RF-PRE-12 ya exige que las fases usen el almacén de `axiom sdd status`; esta corrección hace que los comandos lo cumplan.

## Modo TDD

Rojo observado antes del arreglo, por regla de la ronda 10. Ejecutor: `go test` acotado con `-count=1` y `-run` en `internal/assets` y `internal/components`. No se compilan binarios (Cortex); la batería completa, en la CI.

## Tareas

Ruta de todas: directa en línea (textos y una prueba, sin disparadores de delegación). Previsión: unas 150 líneas, una PR.

- [x] **T1.** Prueba de contrato, los seis comandos y sus golden.
- [x] **T2.** Paso 2 de los agentes `sdd-init` de Claude, Copilot, Cursor y Kiro, con su prueba.
- [x] **T3.** Cierre local: comprobaciones, `axiom archive integrate --odd` y diff listo para revisar.

## Criterios de aceptación

- Ningún comando SDD de Claude ni de OpenCode fija un almacén.
- Los seis comandos nombran `artifactStore`, `axiom sdd status` y `persistence-contract.md`, y con `hybrid` mandan escribir las dos copias.
- Se conservan `topic_key` y `capture_prompt: false`.
- Ningún agente `sdd-init` presenta el almacén como preferencia de la persona.

## Progreso

- 2026-12-22: worktree creado sobre `main` `8c14aa07b`; documento creado.
- 2026-12-22: T1. Rojo observado con `go test ./internal/assets -count=1 -run 'TestSDDCommandsDoNotFixAnArtifactStore|TestClaudePersistingSDDCommandsFollowTheReportedStore'`: los seis comandos de Claude con «fija un almacén: "Artifact store mode: engram"» y los seis sin `artifactStore`, `axiom sdd status`, `persistence-contract.md` ni la orden de escribir las dos copias. Los de OpenCode ya cumplían. Verde después, y golden regenerados con `go test ./internal/components -run '^TestGoldenSDD_Claude$' -update`: solo cambian los seis `sdd-claude-cmd-sdd-*.golden` de estos comandos.
- 2026-12-22: T1 en el commit `9177b0b95`.
- 2026-12-22: T2. Rojo observado con `go test ./internal/assets -count=1 -run TestSDDInitAgentsDoNot`: los agentes de Claude, Copilot, Cursor y Kiro. Verde después. Ningún golden incrusta ese texto.
- 2026-12-22: T2 en el commit `907052746`.
- 2026-12-22: T3. `go test ./internal/assets -count=1` → `ok`; `go test ./internal/components -count=1 -run '^TestGolden'` → `ok`; `go test ./internal/components/sdd -count=1 -run 'Agent|Command|Claude|Copilot|Cursor|Kiro'` → `ok`; `gofmt -l` y `go vet ./internal/assets` limpios. `axiom archive integrate --odd comandos-sdd-almacen` → «No había nada que integrar: la spec viva no cambia». Sin ejecutar: `scripts/pre-pr-check.sh` (lo lanza el script `pr`), la batería completa (CI) y la prueba con Claude Code real (F7.10).

## Siguiente paso

La rama ya integra S73, que no toca ninguno de estos ficheros: los golden no cambian. La PR se abre a mano, sin `go test` en local (regla del equipo por Cortex XDR), y la CI valida las dos correcciones juntas. Tras el merge, `scripts/axiom-worktree.ps1 done comandos-sdd-almacen -Lane odd`.
