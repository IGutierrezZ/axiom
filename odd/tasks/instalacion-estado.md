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
- **H-09 confirmado.** Sin `--skills`, la selección de `setup` (`NormalizeInstallFlags`, `internal/cli/validate.go:44-48`) y la de `sync` (`BuildSyncSelection` + `RestorePersistedSelection`, `internal/cli/sync.go:373,439`) llegan con `Skills` vacío, y el único punto de caída es `selectedSkillIDs` (`internal/cli/run.go:1913-1923`), que devuelve `skills.DefaultSkills()` con `go-testing` (`internal/components/skills/presets.go:34,66`) sin mirar el proyecto. `setup` persiste `Skills` vacío (`state.go:290-295`), así que `sync` vuelve a caer en el conjunto por defecto: el filtro tiene que estar en `selectedSkillIDs`, que también usan la copia de seguridad y la verificación (`run.go:1644,2078,2318`; `sync.go:867,1356`). Ni install ni sync cargan `axiom.yaml` (`roles.*.tech`, `internal/workspace/types.go:39`).
- **H-09, `skill_roots`.** Existe (`internal/workspace/types.go:27`, `skillroots.go`); solo lo lee el registro de skills (`internal/skillregistry/registry.go:87-95`), que en los repositorios de rol y de specs solo indexa `<repo>/skills` (`registry.go:116-137`): las carpetas de agente dentro de un repositorio de rol (como `Kvp.Sdd/.github/skills`) quedan fuera. Ningún comando lo propone. La salida informativa de install y sync es `Execution.ManualActions` (`run.go:280-285`, `sync.go:1726-1728`).
- **H-09, ¿dónde más?** Ninguna otra skill del conjunto por defecto es de stack (`presets.go:33-44`: el resto son de flujo de trabajo). Los valores de `tech` son texto libre en minúsculas en ejemplos y fixtures (`axiom.example.yaml:274-295`, `internal/workspace/loader_test.go:31-36`): la comparación no distingue mayúsculas y acepta `golang`.
- **Spec ya escrita con `--change`.** `openspec/specs/sdd-block-review-gates/spec.md:1091` y `openspec/specs/sdd-docs-publication/spec.md:494` usan `axiom sdd status --change <x> --json` en sus escenarios: H-43 es un desajuste entre la spec y el binario.

## Decisiones

- H-10: `persistInstallState` sella la versión del estado nuevo tras la fusión, igual que el digest. Sin cambio en `MergeAgents`.
- H-43: `--change <c>` y `--change=<c>` equivalen al posicional; los dos a la vez con valores distintos es un error. El JSON v2 de `select-change` añade `candidateChanges` con los nombres; los motivos no cambian.
- H-09: la selección lleva `StackTech` (no persistido), que install y sync rellenan desde `roles.*.tech` en ámbito workspace; `selectedSkillIDs` cae en `skills.DefaultSkillsForStack`. Una lista `--skills` explícita, o persistida, no se filtra. «Ofrecer `skill_roots`» se concreta en una nota en `ManualActions` (nunca se escribe `axiom.yaml`) con las carpetas de agente de los repositorios de rol y de specs que tienen skills y no están declaradas.

## Spec viva

### Capacidad: axiom-sdd-cli-integration

```openspec
## ADDED Requirements

### Requirement: `sdd status` y `sdd continue` Aceptan `--change` y Proyectan los Candidatos (RF-CLI-15)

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

### Capacidad: axiom-skills-index-governance

```openspec
## ADDED Requirements

### Requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)

En ámbito workspace, cuando la selección no nombra skills (`--skills` ni una lista persistida), `setup` y `sync` DEBEN leer `roles.*.tech` de `axiom.yaml` y omitir del conjunto por defecto las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` o `golang`, sin distinguir mayúsculas. Sin tecnologías declaradas, o sin `axiom.yaml` legible, DEBE instalarse el conjunto por defecto completo. Una lista de skills explícita NO DEBE filtrarse. Además, si un repositorio de rol o el de specs tiene skills (`<carpeta>/<skill>/SKILL.md`) en una carpeta de agente (`.github/skills`, `.claude/skills`, `.agents/skills`, `.opencode/skills`, `.cursor/skills`, `.gemini/skills`, `.codex/skills`) que `workspace.skill_roots` no declara, la salida de `setup` y `sync` DEBE proponer esas rutas para `skill_roots`. La propuesta es informativa: NO DEBE modificar `axiom.yaml`.

#### Scenario: Proyecto sin Go

- **DADO** un `axiom.yaml` cuyos roles declaran `tech: ["angular", "typescript"]` y `tech: ["dotnet"]`
- **CUANDO** se ejecuta `axiom setup` sin `--skills`
- **ENTONCES** no se instala `go-testing` y sí el resto del conjunto por defecto
- **Y** un `axiom sync` posterior tampoco lo instala

#### Scenario: Skills propias sin declarar

- **DADO** el mismo proyecto con `Front/.github/skills/front-tests/SKILL.md` y sin `skill_roots`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone declarar `Front/.github/skills` en `workspace.skill_roots`
- **Y** con la ruta ya declarada no hay propuesta
```

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con cada prueba nueva vista en rojo antes del arreglo (requisito del plan coordinado). Ejecutor: `go test` de los paquetes tocados y, en `internal/cli`, `-run` con las pruebas afectadas; `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas de producción, sin disparadores de escritura delegada). La exploración de H-09 se delegó a un explorador de solo lectura (disparador de mapeo: el camino de selección de skills supera el presupuesto en línea).

- [x] **T1 (H-10).** `persistInstallState` (movida a `internal/cli/install_state_persist.go` para no crecer `run.go`, que baja de 3016 a 2994 líneas en `.size-baseline.txt`) sella `InstalledBinaryVersion` del estado nuevo tras la fusión, igual que el digest. Prueba nueva: `TestPersistInstallStateStampsTheInstallingBinaryVersion` (`internal/cli/install_state_version_test.go`), con estado global v3.9.0 como semilla de un proyecto nuevo, en instalación completa y con `--agent`.
- [x] **T2 (H-43).** `ParseCommandArgs` (movido con `CommandArgs` y `validateStatusContract` a `internal/sddstatus/command_args.go`; `status.go` baja en `.size-baseline.txt`) acepta `--change <c>` y `--change=<c>`, rechaza `--change` sin valor y dos selectores distintos (`conflicting change selectors`). `select-change` (OpenSpec y Engram) proyecta `candidateChanges` vía `withCandidateChanges`, en `Status` y en el JSON v2. Ayuda de `sdd-status` y `sdd-continue` actualizada (`internal/app/help.go`). Pruebas nuevas: `TestParseCommandArgsAcceptsTheChangeFlag`, `TestParseCommandArgsRejectsAmbiguousChangeSelectors` y `TestAmbiguousSelectionProjectsTheCandidateChanges` (`internal/sddstatus/change_flag_test.go`). Commit de T1: `f3b4d98d8`.
- [x] **T3 (H-09).** `skills.DefaultSkillsForStack` (`internal/components/skills/stack.go`) y `model.Selection.StackTech`. `internal/cli/project_skill_hints.go`: `selectedSkillIDs` (movida desde `run.go`) cae en el conjunto filtrado; `runProjectInstall` y `restoreProjectSelection` rellenan `StackTech` desde `axiom.yaml` en install y sync, y `runProjectInstall`/`runProjectSync` añaden la nota de `skill_roots` (`projectSkillRootsNotes`). Las llamadas sustituyen línea por línea a las anteriores, así que `runInstall` y `runSyncResolved` no crecen; `run.go` baja en `.size-baseline.txt`. Documentación en `docs/manual-de-inicio.md`. Pruebas nuevas: `TestDefaultSkillsForStackFiltersStackSkillsByDeclaredTech` (`internal/components/skills/stack_test.go`), `TestSetupSkipsStackSkillsAndOffersSkillRoots` y `TestSetupDoesNotOfferDeclaredSkillRoots` (`internal/cli/project_skill_hints_test.go`). Commit de T2: `e0c7b6821`.
- [x] **T4.** Cierre: rama al día con `origin/main` `881ed7e2e` (sin commits nuevos); `axiom archive integrate --odd instalacion-estado` asigna RF-CLI-15 (`axiom-sdd-cli-integration`) y RF-SKI-08 (`axiom-skills-index-governance`), y el código cita los definitivos. Commit de T3: `fac0cafbe`. La PR, los checks obligatorios, el merge commit y `done` quedan fuera de este commit.

## Criterios de aceptación

- `setup` en un proyecto nuevo, con un estado global de otra versión, deja `installed_binary_version` igual al binario en ejecución; también con `--agent`.
- `axiom sdd status --change <c>` equivale a `axiom sdd status <c>`; con varios cambios activos el JSON lista los candidatos en `candidateChanges`.
- `setup` en un proyecto cuyos roles declaran `tech` sin Go no instala `go-testing`.
- Las pruebas existentes de los paquetes tocados siguen en verde.

## Verificación en F7

- Repetir `setup` en la maestra de KVP25 con el binario nuevo y comprobar `installed_binary_version` y la lista de skills instaladas.

## Candidatos a hallazgo

- **El registro no indexa las carpetas de agente de los repositorios de rol.** `internal/skillregistry/registry.go:116-137` solo añade `<repo>/skills` para los repositorios de rol y de specs; las skills que un equipo guarda en `<repo>/.github/skills` (el caso de KVP25) solo se ven si se declaran en `skill_roots`. Esta sesión propone la declaración; indexarlas directamente sería una decisión de producto (afecta a la precedencia y a los duplicados del índice).
- **Skills de stack fuera del conjunto por defecto.** El filtro solo actúa sobre el conjunto por defecto; una lista explícita persistida antes de este cambio (p. ej. `--skills go-testing` en un `setup` antiguo) sigue instalando la skill aunque el stack no la pida. Es coherente con «lo explícito gana», pero `doctor` podría avisar de la incoherencia.

## Progreso

- 2026-12-09: worktree creado sobre `origin/main` `881ed7e2e`; exploración de H-10 y H-43 hecha; documento creado.
- 2026-12-09: T1. RED: los dos subcasos fallaban con `installed_binary_version = "v3.9.0"`. GREEN tras el arreglo. `go test ./internal/cli -run 'TestPersistInstallState|InstallState|Background.*State'` → `ok`; `go test ./internal/state ./internal/sizeratchet` → `ok`; `go vet ./internal/cli` limpio.
- 2026-12-09: T2. RED: `--change` y `--change=` fallaban con `unknown sdd-status argument`, y `candidateChanges` salía vacío con dos cambios activos. GREEN tras el arreglo. `go test ./internal/sddstatus ./internal/app ./internal/sizeratchet` → `ok`; `go test ./internal/cli -run 'SDDStatus|SDDContinue|Help'` → `ok`. Los textos de los assets (`axiom sdd status [change] --cwd ...`) siguen siendo válidos: el posicional no cambia.
- 2026-12-09: T3. RED: `TestSetupSkipsStackSkillsAndOffersSkillRoots` fallaba con `go-testing no debe instalarse` (el control positivo, `skill-creator`, sí estaba); la prueba unitaria del filtro no compilaba sin `DefaultSkillsForStack`. GREEN tras el arreglo. `go test ./internal/cli -run 'TestSetup.*SkillRoots|TestSetupSkipsStack|SelectedSkill|WorkspaceShared|Workspace.*Skills|MachineFootprint|RunInstallWorkspace|Compatibility|TestRunSync|Sync.*Selection|Restore'` → `ok`; `go test ./internal/components/... ./internal/model ./internal/sizeratchet` → `ok`; `go vet` limpio.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:CLI:1
    definitive: RF-CLI-15
    capability: axiom-sdd-cli-integration
    requirement: '`sdd status` y `sdd continue` Aceptan `--change` y Proyectan los Candidatos (RF-CLI-15)'
  - provisional: prov:SKI:1
    definitive: RF-SKI-08
    capability: axiom-skills-index-governance
    requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)
```
