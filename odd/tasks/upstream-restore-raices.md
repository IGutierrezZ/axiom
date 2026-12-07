# upstream-restore-raices

Tipo: bug

## Objetivo

Que `axiom restore` (CLI y botón de restaurar del panel) y el rollback de un `install` o `sync` fallido admitan las raíces legítimas que quedan fuera de home: la raíz del proyecto de un respaldo de ámbito workspace y las carpetas de configuración de producto que el entorno saca de home (`%APPDATA%` redirigido, `XDG_CONFIG_HOME`, `COPILOT_HOME`). Re-derivado (sin cherry-pick) de la serie de gentle-ai `41d6c2bb`, `cfa4e639`, `55240afb`, `81dd493b` y la lección de pruebas de `95fe9784`.

## Problema y porqué

- `axiom restore` usa `backup.RestoreService{}` (`internal/cli/restore.go:250-253`), cuyas raíces por defecto son home y `MachineRoots` (`internal/backup/restore.go:138-147`). El panel llega al mismo sitio: `RestoreBackup` (`internal/dashboard/service.go:1641`) → `runRestore` (`internal/dashboard/commands.go:88`) → `cli.RunRestore` → `defaultRestorer`.
- Los respaldos de ámbito workspace guardan ficheros del proyecto: `install`/`sync` (`prepareBackupStep`, `internal/cli/run.go:777-790`, `internal/cli/sync.go:583-595`), `uninstall --scope workspace` (`internal/components/uninstall/service.go:540-551`) y el respaldo manual del panel (`internal/dashboard/service.go:1592-1606`, incluye `<proyecto>/axiom.yaml`). Si el proyecto no cuelga de home (en Windows, `C:\repos\…` frente a `C:\Users\…`) el restore rechaza el manifiesto entero. El ámbito por defecto de Axiom es workspace (`docs/platforms.md:68`).
- El panel no corre en el cwd del proyecto, así que la heurística de upstream (cwd como raíz) no basta: la raíz del proyecto se guarda en el `Manifest` al crear el respaldo (decisión del coordinador).
- Con `%APPDATA%` redirigido fuera del perfil, las carpetas User de VS Code y Trae (`internal/agents/vscode/adapter.go:197-216`, `internal/agents/trae/adapter.go:126-145`) quedan fuera de home; con `XDG_CONFIG_HOME` fuera de home pasa lo mismo en Linux, y con `COPILOT_HOME` (`internal/copilotconfig/root.go:23-28`) en cualquier sistema. Restore y rollback (`rollbackRoots`, `internal/cli/run.go:1312-1318`) las rechazan.

## Alcance

- `backup.Manifest.ProjectRoot`, registrado por `install`, `sync`, `uninstall` y el respaldo manual del panel; autorizado al restaurar tras validarlo. Manifiestos antiguos sin el campo: cwd como raíz solo si una entrada cae estrictamente dentro y es distinto de home (lógica de upstream).
- `backup.WithConfigRoots`: carpetas exactas de producto, solo con un destino estrictamente dentro y nunca si una raíz admitida ya las cubre (léxica o canónicamente).
- `vscode.UserDir` y `trae.UserDir` exportados con `goos` inyectable.
- `rollbackRoots` recibe los destinos del snapshot y llama a `WithConfigRoots`; conserva `MachineRoots` y la raíz de OpenCode.
- `COPILOT_HOME` y la carpeta global de OpenCode bajo `XDG_CONFIG_HOME` como candidatas.

Fuera de alcance:

- gga (retirado de Axiom), `tuiRestore` (Axiom no tiene ese TUI de restore), `CODEX_HOME` (descartado por el coordinador).
- Kiro: escribe todo bajo `~/.kiro` (no hay carpeta bajo `%APPDATA%`). Windsurf: Axiom no tiene adaptador (`internal/agents/`).
- El respaldo previo a `upgrade` (`internal/update/upgrade/executor.go:452-456`): sus rutas (`configPathsForBackup(homeDir, …)`) no incluyen el proyecto, así que no registra raíz de proyecto.

## Restricciones

- Cortex XDR borra ejecutables Go sueltos: sin `go build -o`, `go run`, ni la batería completa. Pruebas solo de los paquetes tocados; `internal/cli` siempre con `-run`.
- Toda función de producción nueva entra con un llamante de producción (trinquete de deadcode).
- Pruebas nuevas: aislar `APPDATA`/`XDG_CONFIG_HOME`/`COPILOT_HOME` y comparar rutas canónicas (`filepath.EvalSymlinks`), lección de `95fe9784`.

## Decisiones

- **Raíz del proyecto en el manifiesto (T1).** Campo `project_root` (opcional, `omitempty`). `backup.ProjectRootFor(home, workspace, targets)` lo rellena solo si el workspace es absoluto, distinto de home y algún destino cae estrictamente dentro (como `restoreRootsForPlan` de upstream). Al restaurar con las raíces por defecto, el valor del manifiesto se valida antes de admitirlo, porque el manifiesto es un fichero editable: absoluto, no es una raíz de volumen, no contiene a home (ni léxica ni canónicamente), existe como directorio y alguna entrada cae estrictamente dentro. Si no supera la validación, no se admite (falla cerrado) y no se recurre al cwd. Solo los manifiestos sin el campo usan el cwd.
- **Ámbito de `WithConfigRoots` (T2-T4).** Upstream lo limita a Windows porque supone que fuera de Windows todo cuelga de home. En Axiom no es así: los resolutores de VS Code, Trae y OpenCode respetan `XDG_CONFIG_HOME` en Linux y `COPILOT_HOME` vale en cualquier sistema. Se aplica en todos los sistemas: cada candidata sale del mismo resolutor que construye los destinos (entorno del proceso, nunca el manifiesto), y la regla «cubierta por una raíz admitida → no se añade» la anula cuando cae dentro de home. `ConfigRootsGOOS` solo existe para que las pruebas cubran cada sistema.
- **Sin ciclo de imports.** `go list -deps ./internal/agents/vscode ./internal/agents/trae ./internal/agents/opencode ./internal/copilotconfig` no incluye `internal/backup`; `internal/backup` ya importaba `internal/copilotconfig` a través de `internal/system`.

## TDD

Modo: desactivado (sin configuración en `axiom.yaml` ni petición). Cada tarea escribe primero la prueba que reproduce el caso y se observa en rojo antes del arreglo. Ejecutor: `go test` por paquete, `-count=1`.

## Tareas

- [x] T1. Raíz del proyecto en el `Manifest` y en el restore por defecto (CLI y panel). Ruta: inline (unidad acotada, causa localizada).
  - RED observado: `TestRestoreDefaultRootsAdmitTheWorkingDirOfALegacyProjectBackup` rechazaba la entrada del proyecto desde el propio proyecto (`must be an absolute path under an allowed root (<home>)`).
  - Arreglo: `Manifest.ProjectRoot` (`internal/backup/manifest.go`), `ProjectRootFor` y `projectRestoreRoot` (`internal/backup/restore_roots.go`); `RestoreService.allowedRoots(manifest)` la añade a home y `MachineRoots` cuando no la cubren ya. La registran `prepareBackupStep` (install y sync, `internal/cli/run.go`, `internal/cli/sync.go`), `executePlan` de uninstall y `CreateBackup` del panel. El panel no cambia de camino: `RestoreBackup` → `cli.RunRestore` → `RestoreService{}`.
  - Pruebas: `internal/backup/restore_roots_test.go` (raíz registrada, cwd heredado, raíz manipulada: contiene home, raíz de volumen, relativa, no existe, sin entradas, es home), `TestRestoreOfAWorkspaceBackupOutsideHomeFromAnotherDirectory` (`RunRestore <id> --yes` desde otro directorio), `TestWorkspaceUninstallRecordsTheProjectRootInItsBackup`, `TestCreateBackupRecordsTheProjectRoot`.
  - Evidencia: `go test ./internal/backup/ ./internal/components/uninstall/ -count=1` → `ok`; `go test ./internal/cli/ -run 'TestRestoreOfAWorkspaceBackupOutsideHome|TestPrepareBackupStepRecords|TestPrepareBackupStep_|TestRunRestore|TestRollback'` → `ok`; `go test ./internal/dashboard/ -run 'Backup|Restore'` → `ok`.
  - Commit: `b08d7541f`.
- [x] T2. `backup.WithConfigRoots` y `UserDir` de VS Code y Trae como candidatas del restore por defecto. Ruta: inline.
  - RED observado: `TestRestoreDefaultRootsAdmitEditorUserFoldersUnderARedirectedAppData` rechazaba `<APPDATA redirigido>\Code\User\settings.json` (`must be an absolute path under an allowed root (<home>)`).
  - Arreglo: `vscode.UserDir(homeDir, goos)` y `trae.UserDir(homeDir, goos)` exportados (los métodos privados los llaman con `runtime.GOOS`, sin cambio de comportamiento); `backup.WithConfigRoots`, `productConfigDirs` y `ConfigRootsGOOS` (`internal/backup/restore_roots.go`); `allowedRoots` deriva las raíces por defecto con `WithConfigRoots`.
  - Pruebas: `TestWithConfigRoots` (Windows con `APPDATA` redirigido, solo la carpeta con destino, la propia carpeta no cuenta, vecinas rechazadas, cubierta por una raíz, home no real, Linux con `XDG_CONFIG_HOME`, macOS, sin destinos), `TestWithConfigRootsSkipsACandidateCoveredCanonically` (se salta en Windows sin privilegio de enlaces; corre en la CI de Linux y macOS), `TestProductConfigDirsMatchAdapterResolvers`, `TestUserDirPerGOOS` en `vscode` y `trae`.
  - Evidencia: `go test ./internal/backup/ ./internal/agents/vscode/ ./internal/agents/trae/ -count=1` → `ok`.
  - Commit: `f839f7684`.
- [x] T3. Rollback de `install`/`sync` con los destinos del snapshot y `WithConfigRoots`. Ruta: inline.
  - RED observado: `TestRollbackRestoresAnEditorUserFolderUnderARedirectedAppData` rechazaba `<APPDATA redirigido>\Code\User\settings.json` (raíces: home y workspace).
  - Arreglo: `rollbackRoots(homeDir, workspaceDir, targets)` conserva home, workspace y `MachineRoots` y deriva el resto con `backup.WithConfigRoots`; `rollbackRestoreStep.Rollback` le pasa `manifest.OriginalPaths()` (nuevo, también usado por la restauración por defecto) y sigue añadiendo la carpeta de OpenCode. `TestRollbackRootsAddTheAxiomLauncherDirOnlyWhenStateDirIsOutsideHome` adaptada a la nueva firma.
  - Evidencia: `go test ./internal/cli/ -run 'TestRollback|TestRestoreOfAWorkspaceBackup|TestRunRestore'` → `ok`; `go test ./internal/backup/` → `ok`.
  - Commit: `7db22372f`.
- [x] T4. `COPILOT_HOME` y OpenCode bajo `XDG_CONFIG_HOME` como candidatas. Ruta: inline.
  - Comprobación: sí rompía. `COPILOT_HOME` mueve `copilotconfig.Root` (`internal/copilotconfig/root.go:23-28`), donde escriben Copilot CLI (`internal/agents/copilotcli/adapter.go:88-123`) y el `mcp-config.json` de VS Code (`internal/agents/vscode/adapter.go:184`), y ese fichero entra en los destinos del respaldo (`internal/cli/run.go:2392,2400`). La carpeta global de OpenCode con `XDG_CONFIG_HOME` (`internal/agents/opencode/paths.go:9-17`) ya era raíz del rollback (`openCodeConfigDir`), pero no de `axiom restore`.
  - RED observado: `TestRestoreDefaultRootsAdmitCopilotHomeAndOpenCodeConfigOutsideHome` rechazaba `<COPILOT_HOME>\mcp-config.json`.
  - Arreglo: `productConfigDirs` añade `copilotconfig.Root(home)` y `opencode.ConfigPath(home)` (sin ciclo: ninguno importa `internal/backup`). `rollbackRestoreStep.roots` (nuevo, lo usa `Rollback`) no repite la carpeta de OpenCode si `WithConfigRoots` ya la admitió.
  - Pruebas: `TestRestoreDefaultRootsAdmitCopilotHomeAndOpenCodeConfigOutsideHome`, `TestRollbackRestoresTheCopilotHomeOutsideHome`, `TestRollbackRootsDoNotRepeatTheOpenCodeConfigDir`, paridad de `productConfigDirs` ampliada; las pruebas de `internal/backup` aíslan `APPDATA`, `XDG_CONFIG_HOME` y `COPILOT_HOME` (`useRealUserHome`).
  - Evidencia: `go test ./internal/backup/ ./internal/agents/vscode/ ./internal/agents/trae/ ./internal/copilotconfig/ -count=1` → `ok`; `go test ./internal/cli/ -run 'TestRollback|Restore|Backup|Dedup|Prune|Snapshot' -count=1` → `ok`.
  - Commit: `0c9524eb6`.
- [x] T5. Trocear lo tocado para el trinquete de tamaños. Ruta: inline. Añadida al ejecutar `pr`: `TestProductionSizesDoNotGrow` rechazó que crecieran `internal/cli/run.go` (+25), `internal/cli/sync.go` (+2), `internal/components/uninstall/service.go` (+1) e `internal/dashboard/service.go` (+1).
  - Arreglo (movimientos sin cambio de comportamiento): `prepareBackupStep` y el nuevo constructor `newPrepareBackupStep`, que sustituye los dos literales idénticos de install y sync, a `internal/cli/backup_step.go`; `rollbackRestoreStep` y `rollbackRoots` a `internal/cli/rollback_roots.go`; la creación del respaldo de `executePlan` a `Service.snapshotPlan` (`internal/components/uninstall/snapshot.go`); los métodos de respaldos del panel a `internal/dashboard/backups.go`. Línea base bajada con `AXIOM_SIZE_BASELINE=update` (run.go 3016, sync.go 2377, uninstall/service.go 2007, dashboard/service.go 1742).
  - Evidencia: `go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow` → `ok`; `go test ./internal/components/uninstall/` → `ok`; `go test ./internal/dashboard/ -run 'Backup|Restore|PathSafe|Pathsafe'` → `ok`; `go test ./internal/cli/ -run 'TestRollback|Restore|Backup|Dedup|Prune|Snapshot|Compatibility|LegacyPrompt'` → `ok`.

## Criterios de aceptación

- Prueba que reproduce cada caso (rojo antes, verde después).
- `go test -count=1` en verde para `./internal/backup/`, `./internal/agents/vscode/`, `./internal/agents/trae/`, `./internal/components/uninstall/` (con `-run`) y `./internal/cli/` troceado con `-run`.
- Un commit por tarea; una sola PR.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe las raíces que admite una restauración; `tui-ui-parity` (RF-UIP-03) ya exige restaurar un respaldo desde el panel, y este cambio lo cumple también para los respaldos de proyecto fuera de home.

## Progreso

- Worktree `C:\repos\axiom-wt\upstream-restore-raices\axiom`, rama `fix/upstream-restore-raices` desde `origin/main` (`984f3d901`).
- T1-T5 cerradas, un commit por tarea (`b08d7541f` T1, `f839f7684` T2, `7db22372f` T3, `0c9524eb6` T4; T5 en el commit que cierra este documento).
- Comprobaciones: `go test -count=1` de `./internal/backup/`, `./internal/agents/vscode/`, `./internal/agents/trae/`, `./internal/copilotconfig/` y `./internal/components/uninstall/` en `ok`; `./internal/cli/` troceado con `-run` y `./internal/dashboard/` con `-run 'Backup|Restore'` en `ok`. No se ha lanzado la batería completa (la pasa la CI).
- Saltada en local: `TestWithConfigRootsSkipsACandidateCoveredCanonically` (Windows sin privilegio para crear enlaces); corre en la CI de Linux y macOS.
- No verificado en real: no se puede compilar `axiom` en local (EDR); el comportamiento se ha comprobado con pruebas en proceso, incluido `RunRestore <id> --yes`, el camino del botón del panel.

## Siguiente paso

PR con `scripts/axiom-worktree.sh pr upstream-restore-raices --lane odd`.
