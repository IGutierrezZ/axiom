# ODD: el panel y el actualizador sin dependencia directa de `internal/cli`

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-dependencias.md`, en la rama `inc/f2-dependencias` (worktree `C:\repos\axiom-wt\f2-dependencias\axiom`, creado desde `origin/main` `b4271e6ab` el 2026-12-04).
> Espejo de recuperación en Engram: topic `odd/f2-dependencias/tasks`, proyecto `axiom`.
> **Estado:** T1–T4 hechas; PR en curso.

## Objetivo

Que `internal/dashboard` y `internal/update/upgrade` dejen de importar `internal/cli`. Los tipos y errores puros que comparten pasan a su paquete de dominio; las funciones que ejecutan órdenes de la CLI se inyectan desde `cmd/axiom`. Una regla de `TestImportsDirection` impide volver a importar `cli` desde esos dos paquetes. Para el usuario no cambia nada.

## Problema y porqué

- `cli` es el paquete más grande. El panel y el actualizador lo importan directamente, así que cualquier cambio en `cli` los recompila y puede romperlos, y nada impide que la dependencia crezca.
- Decisión del usuario (2026-12-03): cada tipo a su paquete de dominio existente; paquete nuevo solo si no encaja en ninguno. Sin paquete cajón `ports`. Sin alias de compatibilidad en `cli`.

## Revalidación contra `main` (`b4271e6ab`, 2026-12-04)

- `internal/dashboard` importa `cli` en **13 ficheros de producción** (`gates_port.go`, `integrations_port.go`, `marks_port.go`, `service.go`, `service_adapters.go`, `service_agents.go`, `service_branch.go`, `service_doctor_actions.go`, `service_gates.go`, `service_integrations.go`, `service_marks.go`, `service_models.go`, `service_workitem.go`) y en 7 de prueba. `update/upgrade` solo en `strategy.go:750-753` (`ResolveInstallChannel`, `ChannelStable`).
- Además de lo que listaba el diseño, el panel usa de `cli`: `MarksPublishRequest`/`Result`/`Refusal`, `IntegrationConnectOutcome`, `WorkItemApplicability`, `WorkItemRefusal`, `WorkspaceUnsupportedReason`, `PhaseModelOverrides`, `ReadProjectPhaseModels`, `SaveProjectPhaseModels` y `RunSkillCheck` (acción de remedio del doctor, añadida después del diseño).
- **Desvío del diseño: los tipos de publicación no van a `sddpublish`.** RF-PUB-07 (`TestIsolationOnlyTheCLIVerbImportsSddpublish`, `internal/sddpublish/isolation_test.go:204`) exige que el único importador de `sddpublish` sea `internal/cli/sdd_publish.go`, y el panel no ejecuta git (prov:WEB:3). `ChangePublish*` va con las puertas (lleva `[]GateNotice` y es la publicación que sigue a una aprobación) y `MarksPublish*` a `acceptancetests/marks`, el dominio de las marcas.
- `internal/dashboard` también importa `internal/app`, que importa `cli`: la dependencia **transitiva** se mantiene. El diseño ya descartaba `app` como destino y la regla nueva vigila importaciones directas, como el resto de `TestImportsDirection`. Queda fuera de alcance.
- Los cinco `ErrIntegration*` llevan marcas `refusal:by-design`; el trinquete de rechazos (`internal/cli/refusal_resolution_ratchet_test.go`) solo recorre `internal/cli` e `internal/sddstatus`, así que al moverlos salen de su cobertura (los mensajes no cambian).

## Destinos

| Símbolos | Paquete |
|---|---|
| `InstallChannel`, `ChannelStable`, `ChannelBeta`, `ChannelAxiomEnvVar`, `ResolveInstallChannel` | `internal/channel` (hoja nueva) |
| `GateRecordInput`, `GateCode*`, `GateRecordError`, `GateNotice`, `GateRecordOutcome`, `GatePublishTarget`, `GateStop`, `ChangePublishRequest`/`Refusal`/`Result` | `internal/sddgate` (nuevo: las puertas no encajan en `kickoff`, que importan `sddstatus` y `branch`) |
| `ErrIntegration*`, `IntegrationConnectOutcome` | `internal/integrations` |
| `WorkItemApplicability`, `WorkItem*Outcome`, `WorkItemRefusal` | `internal/changestart` |
| `MarksPublishRequest`/`Refusal`/`Result` | `internal/acceptancetests/marks` |
| `ProjectPhaseModels`, `PhaseModelOverrides` | `internal/state` (las asignaciones viven en `.axiom/state.json`, no en `axiom.yaml`) |
| `AgentSupportsWorkspace`, `WorkspaceUnsupportedReason` | `internal/catalog` (junto a `IsSelectableAgent`) |
| `RunRestore`, `InstallInWorkspace`, `BuildDoctorChecks`, `GuardChangeWriter`, `RunSkillCheck`, `ReadProjectPhaseModels`, `SaveProjectPhaseModels` | se quedan en `cli`; `cmd/axiom` las inyecta en el panel |

## Alcance autorizado

- Mover los símbolos de la tabla y actualizar sus usos en `cli`, `dashboard`, `update`, `cmd/axiom` y las pruebas.
- Inyección de las órdenes en `internal/dashboard` desde `cmd/axiom`.
- Regla nueva en `TestImportsDirection`.
- **Fuera de alcance:** la dependencia transitiva por `internal/app`; trocear `cli`.

## Tareas

| ID | Tarea | Ruta | Comprobación |
|---|---|---|---|
| T1 | [x] Canal de instalación a `internal/channel` | inline | `go build ./...`; `go test ./internal/channel ./internal/update/upgrade -run Channel\|Engram`; `go test ./internal/cli -run Channel` |
| T2 | [x] Tipos del panel a sus paquetes de dominio | inline | `go build ./...`; `go vet` de los paquetes tocados; pruebas acotadas de `dashboard` y `cli` |
| T3 | [x] Órdenes de la CLI inyectadas en el panel desde `cmd/axiom` | inline | `go build ./...`; pruebas acotadas de `dashboard` (doctor, restaurar, adaptadores, modelos, incrementos) y `cmd/axiom` |
| T4 | [x] Regla de imports: ni `dashboard` ni `update/upgrade` importan `internal/cli` | inline | `go test ./internal/integrations -run TestImports` |

Ruta: todas inline. Es un movimiento mecánico ya entendido; ningún disparador de delegación aplica (sin paralelismo útil: T2 y T3 tocan los mismos ficheros del panel).

TDD: desactivado (sin configuración de proyecto ni de sesión). Refactor sin cambio de comportamiento: comprobaciones funcionales por tarea con `go test` acotado.

## Criterios de aceptación

- `go list -deps` directo: ningún fichero de producción de `internal/dashboard` ni de `internal/update/upgrade` importa `internal/cli`.
- La regla nueva de `TestImportsDirection` pasa y fallaría con una importación de `cli`.
- Sin alias ni envoltorios sin uso en `cli`; el trinquete de código muerto pasa (`scripts/pre-pr-check.sh`).

## Progreso y evidencias

- T1 `986829e7f`: `go build ./...`; `go test ./internal/channel ./internal/update/upgrade -run "Channel|Engram"` y `go test ./internal/cli -run "InstallChannel|NormalizeInstallFlags|CommunityTool|ComponentPaths"` en verde.
- T2 `6261d82f8`: `go test` de `sddgate`, `changestart`, `integrations`, `acceptancetests/marks` (incluida `TestPackageImports`), `state`, `catalog` y `sddpublish` (incluido RF-PUB-07) en verde; `go test ./internal/cli -run "Gate|Publish|IntegrationsGateway|WorkItem|PhaseModel|Workspace|Refusal|ByDesign|Integration(Verb|Connect|Discover)"` y `go test ./internal/dashboard -run "Gate|Marks|Integration|WorkItem|Models|Adapter|Agent|Secret"` en verde. La instantánea del commit se compiló aparte (`go build` y `go vet`).
- T3 `7c4f963d6`: `dashboard.Commands` y `SetCommands` (inyección por proceso: varias funciones del panel que las usan no tienen `*Service`, y `cmd/axiom` crea servicios en tres sitios); `cmd/axiom` las inyecta al arrancar y en su `TestMain`, y el `TestMain` del panel inyecta las reales. Sin inyectar, cada orden devuelve error y la guarda falla en cerrado (`TestCommandsMissingFailClosed`). `go test ./internal/dashboard -run "Commands|Doctor|Restore|Adapter|Agent|Models|Increment|Branch|Handoff|Cumulative|WorkItem|SkillCheck"` y `go test ./cmd/axiom -run "Change|Increment|HandoffBranchGuard|UI"` en verde.
- T4 `4a190de13`: `go test ./internal/integrations -run TestImports` en verde; con un fichero de prueba que importa `cli` en `internal/dashboard`, la regla falla y lo nombra.

- Guarda de tamaño (`TestProductionSizesDoNotGrow`, entró en `main` con #431): en lugar de subir límites, T1 saca de `run.go` la instalación de engram del canal beta (`engram_beta.go`, y su entrada de `.refusal-ratchet-baseline.txt` pasa al fichero nuevo con el mismo mensaje), T2 añade `GateRecordOutcome.AddNotice` para que `gofmt` no parta el literal de `RecordGate`, y T3 inyecta las órdenes en un `init` de `cmd/axiom` (sin alargar `main`) y saca `diagnose` a `service_doctor.go`. La línea base baja: `run.go` 3230 → 3194 y `service.go` 1953 → 1921.
- Rebase sobre `origin/main` `05a75f097` (con #431, #432 y #433) sin conflictos.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr f2-dependencias -Lane odd`.
