# ODD: el panel sin dependencia de `internal/cli`, ni directa ni transitiva

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-panel-sin-cli.md`, en la rama `refactor/f2-panel-sin-cli` (worktree `C:\repos\axiom-wt\f2-panel-sin-cli\axiom`, creado desde `origin/main` `1ccbd6f9e` el 2026-12-07).
> Espejo de recuperación en Engram: topic `odd/f2-panel-sin-cli/tasks`, proyecto `axiom`.
> **Estado:** PR #439 abierta (https://github.com/IGutierrezZ/axiom/pull/439); T1 en `303002986` y T2 en `b64dec0ec`.

Tipo: refactor

## Objetivo

Que `internal/dashboard` no dependa de `internal/cli` en el código de producción, ni directa ni transitivamente, y que una guarda lo impida a partir de ahora.

## Problema y porqué

- La PR #434 quitó la importación directa de `internal/cli` en el panel e inyectó sus órdenes con `dashboard.SetCommands`. El panel sigue importando `internal/app`, y `app` importa `cli` (`app.go`, `skill_index.go`, `upgrade_report.go`): el acoplamiento sigue ahí por la vía transitiva.
- `TestImportsDirection` (`internal/integrations/imports_test.go`) solo mira las importaciones directas, así que no lo detecta.

## Inventario (`origin/main` `1ccbd6f9e`)

`go list -deps ./internal/dashboard` incluye `internal/cli` e `internal/app`. Lo que el panel usa de `internal/app` en producción:

| Uso | Fichero del panel | Destino |
|---|---|---|
| `app.Version` | `min_version.go`, `version_check.go` | `dashboard.AppVersion`, que fija `cmd/axiom` al arrancar, como `cli.AppVersion` y `app.Version` |
| `app.UpgradeRunReport`, `app.UpgradeToolOutcome`, `app.UpgradeStatus*`, `app.ResolveSyncSkip` | `service.go`, `update_job.go` | paquete hoja nuevo `internal/upgradereport` (`Report`, `ToolOutcome`, `Status*`, `ResolveSyncSkip`) |
| `app.ListBackups` | `service.go` | `backup.ListManifests` en `internal/backup` (solo usa ese paquete) |
| `app.RunArgsFrom` | `service.go` | `Commands.RunArgsFrom`, inyectada |
| `app.RunUpgradeReportWithChannel` | `service.go` | `Commands.RunUpgradeReport`, inyectada |
| `app.RegenerateSkillsIndex` | `service.go` | `Commands.RegenerateSkillsIndex`, inyectada |
| `app.RunSkillIndex` | `service_doctor_actions.go` | `Commands.RunSkillIndex`, inyectada |

Ningún otro paquete de producción del panel arrastra `cli`: al quitar `app`, `go list -deps` deja de listarlo.

`app.ResolveVersion` no lo usa el panel (solo sus pruebas; figura en `.deadcode-baseline.txt`): se queda donde está.

## Alcance autorizado

- Mover los tipos del informe de upgrade a `internal/upgradereport` y `ListBackups` a `internal/backup`, con sus pruebas, sin dejar alias ni funciones huérfanas.
- Inyectar en `dashboard.Commands` las órdenes de `internal/app` que el panel ejecuta, y fijar `dashboard.AppVersion` en `cmd/axiom`.
- Endurecer `TestImportsDirection` para que falle si `internal/dashboard` depende de `internal/cli` por cualquier vía en producción. Las pruebas `_test.go` del panel pueden seguir importando `cli` y `app`.
- **Fuera de alcance:** unificar `backup.ListManifests` con `listBackupsFromDir` de `internal/cli/restore.go` (difieren en `Origin` y en la deduplicación) y reunir en un solo paquete las copias `AppVersion` de cada paquete.

## Decisiones

- **Paquete hoja para el informe.** El panel tiene variables locales llamadas `upgrade`; importar `internal/update/upgrade` las sombrearía. Un paquete propio mantiene además la intención original de D-06: quien solo lee el informe no importa el ejecutor.
- **Versión.** Se sigue el patrón vigente de `cli.AppVersion` y `upgrade.AppVersion`: el panel tiene su `AppVersion` y `cmd/axiom` la fija en `main` junto a las otras. Sin fijar vale `dev`, como antes `app.Version` en las pruebas.
- **Órdenes de `app`.** Se inyectan por `Commands` como las de `cli` (PR #434); sin inyectar responden `errCommandMissing`.

## Tareas

TDD: desactivado (sin configuración de proyecto ni petición); comprobaciones funcionales con `go test` en proceso, por paquete y con `-run`.

- [x] **T1 · Cortar la dependencia** (ruta: inline; unidad mecánica ya entendida).
  - `internal/upgradereport` con el informe y `ResolveSyncSkip`; `backup.ListManifests`; nuevas órdenes en `Commands`; `dashboard.AppVersion`; cableado en `cmd/axiom/dashboard_commands.go`, `main.go` y `cliCommands()`.
  - Comprobación: `go build ./...`, `go vet` de los paquetes tocados, `go list -deps ./internal/dashboard` sin `internal/cli`, pruebas con `-run` de `upgradereport`, `backup`, `app` y `dashboard`.
- [x] **T2 · Guarda transitiva** (ruta: inline).
  - `TestImportsDirection` recorre el grafo de importaciones de producción del panel y de `internal/update/upgrade` (que hoy tampoco depende de `cli`) y falla si alcanza `internal/cli`, nombrando la cadena. `TestImportChainDetectsTransitiveDependency` fija que no es vacua.
  - Comprobación: la prueba pasa y falla si se reintroduce la dependencia.

## Impacto en la spec

Sin impacto en la spec
Motivo: reorganiza dependencias internas entre paquetes Go sin cambiar ningún comportamiento observable del panel ni de la CLI.

## Criterios de aceptación

- `go list -deps ./internal/dashboard` no incluye `internal/cli`.
- `TestImportsDirection` falla si vuelve la dependencia transitiva.
- Las pruebas afectadas del panel, `app` y `backup` pasan.

## Progreso y evidencia

- 2026-12-07: inventario hecho; documento creado.
- 2026-12-07 T1: `go build ./...` y `go vet` de `app`, `dashboard`, `backup`, `upgradereport`, `cli` y `cmd/axiom` limpios; `go list -deps ./internal/dashboard` ya no lista `internal/cli` ni `internal/app`; `go test -run` focalizado en `upgradereport`, `backup`, `app`, `dashboard` y `cmd/axiom`: ok; trinquete de código muerto sin funciones nuevas inalcanzables. `runBackup` pasa de `cmd/axiom/main.go` a `cmd/axiom/backup_cmd.go` para no hacer crecer `main.go` al importar `backup`; la línea base de tamaños baja de 2114 a 2094.
- 2026-12-07 T2: `go test ./internal/integrations -run "TestImportsDirection|TestImportChainDetectsTransitiveDependency|TestImportsCheckerDetectsViolations"`: ok. Con un fichero temporal en el panel que importa `internal/app`, la guarda falla con «internal/dashboard → internal/app → internal/cli»; retirado el fichero, vuelve a pasar.
- 2026-12-07 PR: `scripts/pre-pr-check.sh` detectó que una cita heredada de un requisito retirado se movió con el informe a `internal/upgradereport/report.go`; la entrada de `internal/idmigration/residues.yaml` pasa a esa ruta (ajuste unido a T1 con `--fixup` antes de publicar). Rama rebasada sobre `origin/main` `1ccbd6f9e`, sin cambios nuevos en `main`.
- 2026-12-07 CI: `Go Tests (rest)` falló en `TestRepositoryLegacyIDResidues` porque la línea anterior citaba el identificador heredado; se reescribe sin él (commit correctivo, la rama ya estaba publicada).

## Siguiente paso

Esperar los checks obligatorios de la PR #439, fusionar con merge commit y ejecutar `done`.
