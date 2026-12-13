# ODD: CI, guarda de residuos y CLI (S56)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ci-y-cli.md`, en la rama `fix/ci-y-cli` (worktree `C:\repos\axiom-wt\ci-y-cli\axiom`, creado desde `origin/main` `791010a3b` el 2026-12-13).
> Espejo de recuperación en Engram: topic `odd/ci-y-cli/tasks`, proyecto `axiom`.
> Sesión hija S56 de la ronda 5 de correcciones tras la prueba de migración. Hallazgos: H-189 (P2), H-187, H-188 y H-190 (P3).

Tipo: bug

## Objetivo

Que Windows Full Suite vuelva a verde en `internal/update`, que ninguna PR omita las guardas transversales por tocar solo `openspec/` o `docs/plan/`, que `axiom archive show <dominio> --path x` respete `--path` y que quitar un agente de un proyecto retire de `.git/info/exclude` las rutas que ya no existen.

## Problema y porqué

- Las pruebas de `install.sh` en `internal/update` ponen un `curl` falso al principio de `PATH`, pero en Windows `workingBash` elige `Git/bin/bash.exe`, el lanzador de Git for Windows, que antepone `mingw64/bin` y `usr/bin` al `PATH`: el `curl` real tapa al falso y el script descarga la release real (H-189).
- `is_planning_artifact` de la CI cuenta `openspec/*` y `docs/plan/*` como artefactos de planificación: una PR solo de esas rutas omite `Go Format`, `Unit Tests` y sus jobs hijos, también `TestRepositoryLegacyIDResidues`, que recorre esas rutas (H-187).
- `archive show` y `archive list` hacen un único `flag.Parse`, que se detiene en el primer posicional: `archive show <dominio> --path x` lee el directorio actual (H-188, mismo fallo que H-175).
- `EnsureRegeneratedIgnored` conserva lo que el bloque ya tenía, y la desinstalación parcial de un proyecto no toca `.git/info/exclude`: las rutas del agente retirado siguen excluidas mientras quede otro agente (H-190).

## Alcance autorizado

- `internal/update` (solo pruebas).
- `.github/workflows/ci.yml` (atajo `artifacts_only` y sus comentarios) y las pruebas que lo fijan en `internal/assets`.
- `cmd/axiom/archive_living.go` y su prueba.
- `internal/state/regenerated_ignore.go`, `internal/components/uninstall/scope.go` y sus pruebas (`internal/state`, `internal/cli`).
- Este documento.
- No toca: `internal/dashboard`, `internal/sddstatus`, `internal/integrations`, `openspec/specs/`, ni la carpeta de la migración.

## Restricciones

- Sin `go test`, `go build`, `go run` ni `go install` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. RED y GREEN se ven en la CI de la PR.
- Ningún dato real del proyecto migrado. Un commit por tarea, Conventional Commits, sin atribución de IA. Sin identificadores heredados numéricos nuevos.
- Ninguna función de producción crece por encima de los umbrales de `internal/sizeratchet` (150 líneas por función, 800 por fichero).

## Modo de trabajo

- TDD: desactivado en local (fuente: regla del EDR; sin ejecutor local). La prueba que reproduce cada hallazgo va en el commit de su tarea y su resultado se lee en la CI. Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: todas las tareas en línea (unidades pequeñas y entendidas; sin disparador de delegación).
- Entrega: `single-pr`, PR a mano con la etiqueta `ci:windows` para que corra Windows Full Suite. Previsión ~300 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `791010a3b`.

- **H-189 sigue.** `fakeRelease.run` (`internal/update/install_script_signature_test.go:176-200`) antepone `<tmp>/bin` (y `<tmp>/signbin`) al `PATH` del entorno. `workingBash` (`internal/update/windows_distribution_policy_test.go:506-525`) prueba primero `<git>/../bin/bash.exe`: el lanzador de Git for Windows, que antepone `mingw64/bin` y `usr/bin` al `PATH` heredado, así que `curl` resuelve al de `mingw64/bin`. En la PR #521 (ejecución 48987244022, shard `rest`) fallan `TestInstallScriptVerifiesTheReleaseSignature`, `TestInstallScriptMatchesTheChecksumExactly` (`curl: (22) … 403`) y `TestInstallScriptInstallsTheRequestedVersion` (descarga de `v1.2.3` real). Corrección: el arnés antepone las carpetas falsas dentro de bash, con `cygpath -u` cuando existe.
- **¿Desde cuándo (H-189)?** Las pruebas afectadas nacieron el 2026-12-02 (`4746f7a29`, firma y checksum) y el 2026-12-04 (`30f30f35b`, versión concreta). La última ejecución con shards en `main` es la semanal del 2026-11-30 (46432848265, verde), anterior a ellas: fallan en Windows desde que existen. No hay ejecución semanal el 2026-12-07 (candidato).
- **¿Dónde más (H-189)?** `release_security_test.go:278` y `:597` anteponen un `fakeBin` con `gh` al `PATH` de `bash`; su shard está verde en la misma ejecución (en `mingw64/bin` ni `usr/bin` no hay `gh`), así que no se tocan.
- **H-187 sigue.** `is_planning_artifact` (`.github/workflows/ci.yml:227-232`) devuelve 0 para `openspec/* | docs/plan/*`; con todos los ficheros así, `artifacts_only=true` (`:302-326`) y se omiten `opencode-v2-contracts`, `go-format`, `go-tests`, `binary-smoke`, `deadcode-ratchet`, `govulncheck` y el agregador `unit-tests` (`:67`, `:95`, `:358`, `:501`, `:613`, `:640`, `:756`). La guarda de residuos (`internal/idmigration/repository_test.go:187`) recorre `git ls-files`. Decisión del usuario: quitar el atajo. Sin `openspec/*` ni `docs/plan/*` la función no reconoce nada, así que se retira entera la salida `artifacts_only` (función, salidas, condiciones de los jobs y comentarios); `up_to_date` y `!cancelled()` se quedan. `internal/assets/formatter_ordering_test.go:44-47` fija la condición de `unit-tests` y `ci_planning_artifacts_test.go` la función: se ajustan.
- **H-188 sigue.** `parseArchiveReadFlags` (`cmd/axiom/archive_living.go:34-43`) hace un único `fs.Parse`; `archiveShowCommand` toma `fs.Args()[0]` (`:131-133`) y lo de detrás se ignora. `archiveListCommand` (`:48-53`) tiene el mismo fallo con cualquier posicional. Corrección: `parseFlagsAroundPositionals` (`cmd/axiom/project_add.go`, de H-175); `show` admite un dominio y `list` ninguno, y un posicional de más es uso incorrecto (código 2), como en `project add`.
- **¿Dónde más (H-188)?** `fs.Args()`/`Arg(0)` tras un `Parse` en `cmd/axiom` e `internal/cli`: `trace` ya reanuda el análisis (`internal/cli/trace.go:46-57`); los demás (`integrations_*`, `archive adopt|context|integrate|check-ids`, `autofetch`, `branch *`) rechazan cualquier posicional con «argumento inesperado». Sin más casos.
- **H-190 sigue.** `EnsureRegeneratedIgnored` (`internal/state/regenerated_ignore.go:44-101`) conserva del bloque todo lo que git no sigue («un `sync` parcial no lo encoge»). `Service.updateState` (`internal/components/uninstall/scope.go:43-104`) solo llama a `RemoveProjectIgnored` cuando no queda ningún agente; con agentes restantes no toca `.git/info/exclude`. Corrección: el bloque conserva una entrada solo si git no la sigue y la ruta sigue existiendo en el proyecto (un `sync` parcial no borra lo de otros agentes, así que no lo encoge), y la desinstalación parcial lo poda con `PruneRegeneratedIgnored`.
- **Decisiones del triaje válidas** («Decisiones del usuario (ronda 5)», resto aceptado en bloque): H-189 `corregir` P2; H-187, H-188 y H-190 `corregir` P3.

## Tareas

- [x] **T1 · H-189.** El arnés de `install.sh` (`fakeRelease.run`) antepone `bin` y `signbin` falsos al `PATH` dentro de bash, con `cygpath -u` cuando existe. Evidencia: prueba manual con `C:\Program Files\Git\bin\bash.exe`: antes `command -v curl` = `/mingw64/bin/curl`; tras el prefijo del arnés, el `curl` falso. `go vet ./internal/update` limpio. GREEN de `TestInstallScriptVerifiesTheReleaseSignature`, `TestInstallScriptMatchesTheChecksumExactly` y `TestInstallScriptInstallsTheRequestedVersion`, en Windows Full Suite (`rest`) de la PR.
- [x] **T2 · H-187.** Fuera el atajo `artifacts_only` de `ci.yml`: función `is_planning_artifact`, salida del job `changes`, la variable `PR_HAS_WINDOWS_LABEL` que solo lo usaba y la condición de los siete jobs (`opencode-v2-contracts`, `go-format`, `go-tests`, `binary-smoke`, `deadcode-ratchet`, `govulncheck`, `unit-tests`), que quedan con `!cancelled() && up_to_date != 'true'`; comentarios al día. `TestCIPlanningArtifactsLeaveOutODDDocuments` pasa a `TestCIHasNoShortcutForDocumentOnlyPRs` (`internal/assets/ci_document_shortcut_test.go`), y `TestRequiredChecksFailClosedWhenFormatFails` exige `up_to_date` en lugar de `artifacts_only`. Evidencia: `go vet ./internal/assets` limpio; sin menciones del atajo en `AGENTS.md`, `CONTRIBUTING.md` ni `docs/` (salvo el plan histórico). GREEN, en la CI (`Go Format` y `Unit Tests` corren en la propia PR).
- [x] **T3 · H-188.** `parseArchiveReadFlags` usa `parseFlagsAroundPositionals` y devuelve los posicionales: `archive show` admite un dominio y `archive list` ninguno; uno de más termina con 2 y lo nombra. Evidencia: `TestArchiveShowAppliesThePathAfterTheDomain` (desde otro directorio, `show datos --path <proyecto>` muestra su glosario) y `TestArchiveReadCommandsRejectAnExtraArgument` (`cmd/axiom/archive_living_test.go`); `go vet ./cmd/axiom` limpio. RED y GREEN, en la CI.
- [x] **T4 · H-190.** El cuerpo de `EnsureRegeneratedIgnored` pasa a `rewriteRegeneratedBlock`, que conserva una entrada del bloque solo si git no la sigue y la ruta existe (`entryExists`; un error que no sea «no existe» la conserva). `PruneRegeneratedIgnored` lo aplica sin rutas nuevas y devuelve lo que quitó; `Service.updateState` lo llama cuando quedan agentes y apunta `info/exclude` en `ChangedFiles` si cambió. Evidencia: `TestPruneRegeneratedIgnoredDropsWhatNoLongerExists` (`internal/state/regenerated_ignore_test.go`) y `TestUninstallWorkspacePartialPrunesTheRemovedAgentFromGitExclude` (`internal/cli/uninstall_workspace_test.go`: instalar Codex y Claude Code, quitar Codex; sale `/.codex/` y se queda `/.claude/`). `go vet` de `internal/state`, `internal/components/uninstall` e `internal/cli` limpio. RED y GREEN, en la CI.
- [x] **T5 · Cierre.** `axiom archive integrate --odd ci-y-cli` y comprobaciones de entrega. Evidencia: la integración informa «sin impacto en la spec» y no escribe nada; `gofmt -l cmd internal` limpio; `bash scripts/deadcode-ratchet.sh`: «no new unreachable functions»; ninguna línea añadida con identificadores heredados; tamaños revisados a mano (`regenerated_ignore.go` 270 líneas, `rewriteRegeneratedBlock` 65; nada entra en `.size-baseline.txt`). Commits: T1 `2b0e4eea1`, T2 `62bc08c59`, T3 `b51db3ed2`, T4 `39431433e`.

## Criterios de aceptación

- Windows Full Suite pasa en `internal/update` con el `curl` y el `minisign` falsos.
- Una PR solo de `openspec/` o `docs/plan/` ejecuta `Go Format` y `Unit Tests`.
- `axiom archive show <dominio> --path x` muestra el dominio de `x`; `archive list a` termina con código 2.
- Tras `uninstall --agent codex` en un proyecto con más agentes, `.git/info/exclude` ya no excluye `.codex/` y sigue excluyendo lo de los demás.

## Impacto en la spec

Sin impacto en la spec
Motivo: la CI y las pruebas son del propio repositorio; RF-LDO-08 ya declara `archive show <dominio> [--path <dir>]` y la corrección lo cumple; el bloque de `.git/info/exclude` no está especificado.

## Verificación en F7

- La CI de la PR muestra Windows Full Suite verde.
- En F7.5, tras quitar un agente de un proyecto con dos, `.git/info/exclude` ya no excluye sus rutas.

## Candidatos a hallazgo

- **Windows Full Suite no tiene ejecución semanal el 2026-12-07.** `gh run list --workflow windows-full-suite.yml --event schedule` salta del 2026-11-30 (46432848265) a nada; `main` tenía commits nuevos esa semana y el workflow está activo. Sin la semanal, un fallo en Windows solo se ve en una PR con `ci:windows`.

## Progreso

- 2026-12-13: exploración hecha; documento creado con 5 tareas.
- 2026-12-13: T1–T5 hechas; pendiente la CI de la PR (con `ci:windows` para Windows Full Suite).

## Siguiente paso

Abrir la PR a mano con `ci:windows`, esperar con `wait`, fusionar y `done`.
