# ODD: detalles de instalación y estado (instalacion-estado)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/instalacion-estado.md`. Espejo Engram: `odd/instalacion-estado/tasks`, proyecto `axiom`.
> Rama: `fix/instalacion-estado` · worktree `C:\repos\axiom-wt\instalacion-estado\axiom`.

Tipo: bug

## Objetivo

Que `setup` deje en el estado del proyecto la versión del binario que lo ejecutó, que no instale skills de stack ajenas a `roles.*.tech` y avise de las carpetas de skills del proyecto sin declarar en `skill_roots`, y que `axiom sdd status` acepte `--change` como el resto de comandos. Hallazgos H-10, H-09 y H-43 de la prueba de migración (unidad U10 del triaje, sesión S10).

## Problema y porqué

- **H-10.** Tras `setup` con el binario 4.0.0, `.axiom/state.json` guarda `installed_binary_version: "v3.9.0"`; `doctor` compara ese campo con el binario y avisa de recursos desfasados que no lo están.
- **H-09.** `setup` instala `go-testing` en un proyecto .NET, Angular y Cypress aunque `roles.*.tech` ya dice el stack, y no ofrece declarar `skill_roots` hacia las skills que el proyecto ya tiene.
- **H-43.** `sdd status` recibe el cambio como argumento posicional mientras `gate record`, `publish`, `kickoff seal` y `branch ensure` usan `--change`; el agente lo intentó con `--change` y falló. Con dos cambios activos no elige ninguno.

## Exploración (código de `main` `881ed7e2e`)

- **H-10 confirmado (causa localizada).** `RunInstall` construye el estado nuevo con `InstalledBinaryVersion: AppVersion` (`internal/cli/run.go:325`), pero `persistInstallState` (`run.go:360-378`) lo sustituye por una fusión con el estado existente que nunca copia la versión: `mergeFullInstallState` parte de `merged := existing` (`run.go:381`) y `mergeExplicitAgentInstallState` usa `state.MergeAgents`, que conserva `existing.InstalledBinaryVersion` (`internal/state/state.go:334`). En `setup` (ámbito workspace) el almacén es el del proyecto, y mientras el proyecto no tiene `state.json` su lectura devuelve el estado **global** como semilla (`internal/state/store.go:31-36`): un proyecto nuevo hereda la versión con la que se instaló el global (p. ej. v3.9.0), que es justo lo observado.
- **H-10, ¿dónde más?** `sync` ya sella la versión (`internal/cli/sync.go:1833-1836`, #2685), por eso un `sync` posterior la corrige. `MergeAgents` es una fusión pura y conservar la versión ahí es correcto: la responsabilidad es del que escribe tras instalar. `ManagedAssetDigest` ya se fija después de la fusión (`run.go:375`); la versión debe seguir el mismo camino.
- **H-43 confirmado.** `sddstatus.ParseCommandArgs` (`internal/sddstatus/status.go:332-375`) solo admite el cambio posicional y rechaza `--change` como `unknown sdd-status argument`. Lo usan `sdd status` y `sdd continue` (`internal/cli/sdd_status.go:14,47`); la ayuda los anuncia como `sdd-status [change]` (`internal/app/help.go:24-26`). Ningún otro analizador toma el cambio posicional (búsqueda de `ChangeName = arg` en `internal/`).
- **H-43, «con dos cambios activos no elige».** Ya los lista: `Resolve` devuelve `select-change` con `ambiguousChangeSelectionReasons` (`status.go:656`, `status.go:1462-1473`), un motivo con la lista y un comando por candidato en `blockedReasons`. Lo que falta es una lista estructurada en el JSON: el consumidor tiene que extraer los nombres del texto. Elegir uno por su cuenta sería un error (no hay criterio), así que la decisión del triaje se concreta en proyectar los candidatos en un campo propio.
- **H-09.** Pendiente del mapa del explorador (ver más abajo).

## Decisiones

- H-10: `persistInstallState` sella la versión del estado nuevo tras la fusión, igual que el digest. Sin cambio en `MergeAgents`.
- H-43: `--change <c>` y `--change=<c>` equivalen al posicional; los dos a la vez con valores distintos es un error. El JSON v2 de `select-change` añade `candidateChanges` con los nombres; los motivos no cambian.

## Spec viva

### Capacidad: axiom-sdd-cli-integration

```openspec
## ADDED Requirements

### Requirement: `sdd status` y `sdd continue` Aceptan `--change` y Proyectan los Candidatos (prov:CLI:1)

`axiom sdd status` y `axiom sdd continue` DEBEN aceptar el cambio como argumento posicional, como `--change <cambio>` o como `--change=<cambio>`, con el mismo efecto, igual que `gate record`, `publish`, `kickoff seal` y `branch ensure`. `--change` sin valor, con un valor vacío o seguido de otra opción DEBE rechazarse con un error que lo diga. Dos selectores con valores distintos DEBEN rechazarse sin resolver nada. Cuando no se indica cambio y hay varios candidatos, `status` NO DEBE elegir ninguno: además de los motivos de `select-change`, con un comando por candidato, el JSON v2 DEBE proyectar el campo aditivo `candidateChanges` con sus nombres. El campo NO DEBE aparecer cuando hay un cambio seleccionado.

#### Scenario: `--change` equivale al posicional

- **DADO** un workspace con el cambio `mi-cambio` activo
- **CUANDO** se ejecuta `axiom sdd status --change mi-cambio --json`
- **ENTONCES** la salida es la misma que con `axiom sdd status mi-cambio --json`

#### Scenario: Dos cambios activos se listan sin elegir

- **DADO** un workspace con los cambios activos `first` y `second`
- **CUANDO** se ejecuta `axiom sdd status --json` sin cambio
- **ENTONCES** `nextRecommended` es `select-change` y `candidateChanges` es `["first", "second"]`

#### Scenario: Selectores contradictorios

- **CUANDO** se ejecuta `axiom sdd status uno --change otro`
- **ENTONCES** el comando falla nombrando los dos selectores y no resuelve el estado
```

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con cada prueba nueva vista en rojo antes del arreglo (requisito del plan coordinado). Ejecutor: `go test` de los paquetes tocados y, en `internal/cli`, `-run` con las pruebas afectadas; `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas de producción, sin disparadores de escritura delegada). La exploración de H-09 se delegó a un explorador de solo lectura (disparador de mapeo: el camino de selección de skills supera el presupuesto en línea).

- [x] **T1 (H-10).** `persistInstallState` (movida a `internal/cli/install_state_persist.go` para no crecer `run.go`, que baja de 3016 a 2994 líneas en `.size-baseline.txt`) sella `InstalledBinaryVersion` del estado nuevo tras la fusión, igual que el digest. Prueba nueva: `TestPersistInstallStateStampsTheInstallingBinaryVersion` (`internal/cli/install_state_version_test.go`), con estado global v3.9.0 como semilla de un proyecto nuevo, en instalación completa y con `--agent`.
- [x] **T2 (H-43).** `ParseCommandArgs` (movido con `CommandArgs` y `validateStatusContract` a `internal/sddstatus/command_args.go`; `status.go` baja en `.size-baseline.txt`) acepta `--change <c>` y `--change=<c>`, rechaza `--change` sin valor y dos selectores distintos (`conflicting change selectors`). `select-change` (OpenSpec y Engram) proyecta `candidateChanges` vía `withCandidateChanges`, en `Status` y en el JSON v2. Ayuda de `sdd-status` y `sdd-continue` actualizada (`internal/app/help.go`). Pruebas nuevas: `TestParseCommandArgsAcceptsTheChangeFlag`, `TestParseCommandArgsRejectsAmbiguousChangeSelectors` y `TestAmbiguousSelectionProjectsTheCandidateChanges` (`internal/sddstatus/change_flag_test.go`). Commit de T1: `f3b4d98d8`.
- [ ] **T3 (H-09).** Skills de stack filtradas por `roles.*.tech` y aviso de `skill_roots`.
- [ ] **T4.** Cierre: spec viva integrada con `axiom archive integrate --odd instalacion-estado`.

## Criterios de aceptación

- `setup` en un proyecto nuevo, con un estado global de otra versión, deja `installed_binary_version` igual al binario en ejecución; también con `--agent`.
- `axiom sdd status --change <c>` equivale a `axiom sdd status <c>`; con varios cambios activos el JSON lista los candidatos en `candidateChanges`.
- `setup` en un proyecto cuyos roles declaran `tech` sin Go no instala `go-testing`.
- Las pruebas existentes de los paquetes tocados siguen en verde.

## Verificación en F7

- Repetir `setup` en la maestra de KVP25 con el binario nuevo y comprobar `installed_binary_version` y la lista de skills instaladas.

## Candidatos a hallazgo

(ninguno todavía)

## Progreso

- 2026-12-09: worktree creado sobre `origin/main` `881ed7e2e`; exploración de H-10 y H-43 hecha; documento creado.
- 2026-12-09: T1. RED: los dos subcasos fallaban con `installed_binary_version = "v3.9.0"`. GREEN tras el arreglo. `go test ./internal/cli -run 'TestPersistInstallState|InstallState|Background.*State'` → `ok`; `go test ./internal/state ./internal/sizeratchet` → `ok`; `go vet ./internal/cli` limpio.
- 2026-12-09: T2. RED: `--change` y `--change=` fallaban con `unknown sdd-status argument`, y `candidateChanges` salía vacío con dos cambios activos. GREEN tras el arreglo. `go test ./internal/sddstatus ./internal/app ./internal/sizeratchet` → `ok`; `go test ./internal/cli -run 'SDDStatus|SDDContinue|Help'` → `ok`. Los textos de los assets (`axiom sdd status [change] --cwd ...`) siguen siendo válidos: el posicional no cambia.
