# ODD: `sync` excluye de git lo que regenera en la raíz del proyecto (S49)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/sync-exclusiones.md`, en la rama `fix/sync-exclusiones` (worktree `C:\repos\axiom-wt\sync-exclusiones\axiom`, creado desde `origin/main` `7916e301a` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/sync-exclusiones/tasks`, proyecto `axiom`.
> Sesión hija S49 de la ronda 4 de correcciones tras la prueba de migración. Hallazgo: H-159 (P2).
> **Estado: CERRADO el 2026-12-12** (PR #523).

Tipo: bug

## Objetivo

En un proyecto que no es Axiom, tras `axiom sync` (ámbito de proyecto), `git status` no muestra lo que `sync` regenera en la raíz: `.agents/`, `.claude/`, `.opencode/`, `opencode.json`, `.axiom-default-agent.json`, `.mcp.json`, `.atl/`… Lo que git ya versiona (por ejemplo, un `opencode.json` del equipo) no se excluye.

## Problema y porqué

- `sync` solo excluye el estado de proyecto (`.axiom/state.json` y su cerrojo). Todo lo demás que escribe en la raíz queda como cambios sin versionar en el proyecto del usuario (H-159). H-133 solo lo resolvió en el `.gitignore` de Axiom.
- Además, el índice de skills que `sync` refresca al terminar añade `.atl/` al `.gitignore` del proyecto (y lo crea si no existe): un fichero del equipo que queda modificado o sin versionar.

## Alcance autorizado

- `internal/state` (exclusión en `.git/info/exclude` y su retirada al desinstalar), `internal/gitcommon/index.go` (lectura del índice sin lanzar git), `internal/cli` (enganche en `sync` y en el `sync` de solo agentes de Copilot CLI), `internal/skillregistry` (exclusión de `.atl/`) y sus pruebas.
- Este documento.
- Fuera de alcance: qué escribe cada agente en el proyecto (no cambia), el `.gitignore` de Axiom y los ficheros de la carpeta de la migración.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. RED y GREEN se ven en la CI de la PR.
- `internal/cli/sync.go` está en su tope del trinquete de tamaños (2375 líneas; `runSyncWithSelectionScoped` 159): no crece.
- Ningún dato real del proyecto migrado. Un commit por tarea, Conventional Commits, sin atribución de IA. Sin identificadores heredados numéricos nuevos.

## Modo de trabajo

- TDD: desactivado en local (fuente: regla del EDR; sin ejecutor local). Las pruebas que reproducen el hallazgo van en el commit de su tarea y su resultado se lee en la CI. Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: exploración delegada a un explorador de solo lectura (el inventario de rutas por agente superaba el presupuesto de evidencia en línea); escritura en línea (unidades entendidas, sin motivo para delegar).
- Entrega: `single-pr`. Previsión ~450 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `7916e301a`.

- **H-159 sigue.** La única exclusión de proyecto es `EnsureProjectStateIgnored` (`internal/state/project_ignore.go:28`), que añade `/.axiom/state.json` y su cerrojo; la llama `Store.Prepare` (`internal/state/store.go:124`) solo cuando se escribe el estado, y `persistSyncManagedAssetStateWithBackground` no lo escribe si nada cambió (`internal/cli/sync.go:1852-1854`).
- **Qué escribe `sync` en la raíz.** No hay un manifiesto central: el estado (`internal/state/state.go:97-157`) no guarda ficheros y la desinstalación de proyecto reconstruye las rutas desde los adaptadores (`internal/components/uninstall/workspace.go`). El conjunto más completo es `rt.managedPaths` (`internal/cli/sync.go:580`), que sale de `syncBackupTargetsScoped` (`sync.go:707-844`): incluye los ficheros que no cambian (sirve para un `sync` idempotente) y también rutas heredadas que solo se borran, de ahí que se filtre por existencia. Por agente: `.claude/…` y `.mcp.json` (`internal/agents/claude/adapter.go:230-302`, `internal/cli/run.go:2059`), `opencode.json`, `.opencode/…`, `.agents/skills/` y `.axiom-default-agent.json` (`internal/agents/opencode/workspace.go:43-77`, `internal/components/opencodedefault/ownership.go:51-53`, que `run.go:2117` añade a las rutas), `.codex/…`, `.gemini/…`, `.cursor/…`, `.kiro/…`, `.github/{instructions,agents,hooks}/…` (VS Code Copilot).
- **`.atl/`.** `PostSyncSkillRegenerator` (`internal/app/skill_index.go:19-23`) refresca el índice con `ensureGitignore: true`, y `EnsureATLIgnored` (`internal/skillregistry/registry.go:343-370`) añade `.atl/` al `.gitignore` del proyecto o lo crea.
- **`setup` no pasa por `sync`.** `axiom setup` es `install --scope workspace` (`internal/app/app.go:273-276`) y escribe lo mismo por `runInstall` (`internal/cli/run.go:173`), que persiste con `persistInstallState` (`run.go:348`); sus rutas salen de `backupTargets` (`run.go:1790`). La verificación de F7.4 es tras `setup`, así que el enganche va en los dos. `run.go` también está en su tope (2881 líneas; `runInstall` 186).
- **Camino aparte.** Con Copilot CLI y sin agentes con modo de proyecto, `syncCopilotProjectAgentsOnly` (`internal/cli/workspace_copilot_agents.go:63-75`) escribe `.github/agents/` sin pasar por el flujo principal.
- **Qué versiona git.** `gitcommon.TrackedFromFiles` (`internal/gitcommon/index.go:38`) lee el índice sin lanzar procesos, pero solo responde por una ruta exacta y relee el índice en cada llamada: hace falta la lista de rutas del índice para preguntar «¿sigue git algo bajo `.claude/`?».
- **Desinstalación.** Al quitar el último agente del proyecto, `updateState` (`internal/components/uninstall/scope.go:42-104`) llama a `RemoveProjectIgnored` (`project_ignore.go:165`), que solo retira las líneas que sabe recalcular. Las nuevas exclusiones no se pueden recalcular al desinstalar: van en un bloque delimitado por proyecto, que la retirada quita entero.
- **Granularidad.** Una carpeta de la raíz que solo escribe Axiom y en la que git no sigue nada se excluye entera (`/.agents/`); si git sigue algo dentro, se excluyen uno a uno los ficheros regenerados que no sigue. `.github/` y `.vscode/` son del equipo: siempre fichero a fichero, para no ocultar un fichero nuevo del equipo. Los ficheros de la raíz (`opencode.json`, `.mcp.json`…) se excluyen solos, salvo que git los siga. Con un índice que no se puede interpretar, nada se da por seguido en ficheros (excluir un fichero seguido no tiene efecto en git) y las carpetas pasan a fichero a fichero.
- **¿Dónde más?** Los otros escritores de `info/exclude` (`EnsureChangeContextIgnored`, `EnsureGatesLockIgnored`) ya excluyen lo suyo; `kickoff`, `changestart` y `sddpublish` no escriben en la raíz fuera de `openspec/` y `odd/`. El único otro fichero del equipo que `sync` modifica es el `.gitignore` (`.atl/`), que entra en T2. `AGENTS.md` solo se toca si ya existe (sección gestionada) y no está entre las rutas de `managedPaths`.
- **Decisión del triaje válida** («Decisiones del usuario (ronda 4)», H-159): `sync` añade a `.git/info/exclude` todo lo que regenera en la raíz, salvo lo que git ya versiona. Llevar `.atl/` a `info/exclude` en lugar del `.gitignore` es la misma decisión aplicada al índice de skills que `sync` regenera.

## Tareas

- [x] **T1 · H-159.** `state.EnsureRegeneratedIgnored` escribe en `info/exclude` un bloque por proyecto con lo que Axiom regenera en la raíz, salvo lo que git sigue; `RemoveProjectIgnored` retira el bloque; `gitcommon.TrackedPathsFromFiles` da las rutas del índice. `install`/`setup` (que no pasa por `sync`) y `sync` en ámbito de proyecto lo llaman tras persistir el estado, con las rutas que existen (envoltorios `persistInstallStateAndExclusions` y `persistSyncStateAndExclusions`: `run.go` y `sync.go` no crecen), y también el `sync` de solo agentes de Copilot CLI. Docs: `docs/usage.md`, `docs/migracion-sdd-propio.md`, nota de copias de agente en `docs/skill-registry.md`. Evidencia: commit de T1; pruebas `internal/state/regenerated_ignore_test.go` (status limpio, ficheros versionados fuera, carpeta con algo versionado fichero a fichero, `.github/` fichero a fichero, idempotencia y bloque por proyecto, retirada al desinstalar, fuera de git), `TestTrackedPathsFromFilesListsEveryTrackedPath` e `internal/cli/workspace_exclusions_test.go` (`setup` y `sync` reales sin `??` en `git status`; ámbito global y HOME sin efecto). RED y GREEN, en la CI.
- [x] **T2 · H-159 (`.atl/`).** `EnsureATLIgnored` excluye `.atl/` en `info/exclude` cuando el proyecto está en un repositorio git, sin tocar el `.gitignore`; si el `.gitignore` ya lo cubre no hace nada y fuera de git conserva el comportamiento. Docs: `docs/skill-registry.md`. Evidencia: commit de T2; pruebas `internal/skillregistry/atl_ignore_test.go`. RED y GREEN, en la CI.
- [x] **T3 · Cierre.** `axiom archive integrate --odd sync-exclusiones` (bug sin impacto en la spec: nada que integrar) y comprobaciones de entrega. Evidencia: commit de cierre; `gofmt -l` limpio, `go vet` de los paquetes tocados limpio, `bash scripts/deadcode-ratchet.sh` sin funciones nuevas inalcanzables; tamaños revisados a mano (`run.go` 2881 y `sync.go` 2375 sin cambios, `runInstall` y `runSyncWithSelectionScoped` sin crecer; ficheros y funciones nuevos por debajo de 800 y 150 líneas); sin identificadores heredados en lo añadido. Commits: T1 `219ff8cd3`, T2 `31e357b79`.

## Criterios de aceptación

- En un repositorio git sin nada de Axiom versionado, tras `sync` en ámbito de proyecto, `git status --porcelain` no muestra lo que `sync` ha escrito, y el `.gitignore` no cambia.
- Un fichero que git ya sigue (`opencode.json` del equipo) no aparece en `info/exclude`; una carpeta con algo seguido dentro no se excluye entera.
- La exclusión es idempotente (un segundo `sync` no reescribe `info/exclude`) y conserva las líneas ajenas y las de otros proyectos del repositorio.
- Al quitar el último agente del proyecto, el bloque desaparece de `info/exclude`.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs` describe qué excluye `sync` de git en el proyecto (la exclusión del estado tampoco está especificada); el cambio corrige un efecto lateral no especificado.

## Candidatos a hallazgo

- **Efecto en el `AGENTS.md` versionado (para F7.4, no es un defecto nuevo).** El índice de skills cuenta como versionado lo que `git check-ignore` no ignora (`internal/skillregistry/versioned.go:112-150`). Con `.agents/` y las demás carpetas excluidas, las copias que regenera Axiom pasan a ser locales y dejan de listarse como filas relativas en la sección `## Skills` de un `AGENTS.md` existente: es lo que pedía la nota de `docs/skill-registry.md` («the index changes with whoever ran setup last»), pero ese `AGENTS.md` cambiará una vez en el primer `sync` tras la corrección.
- **Bloque que no encoge.** El bloque de `info/exclude` no retira las entradas de un agente desinstalado mientras quede otro agente en el proyecto (solo se retira entero con el último). No oculta nada versionado; si se quiere que encoja, haría falta guardar en el estado qué entradas puso cada agente.

## Progreso

- 2026-12-12: exploración hecha; documento creado.
- 2026-12-12: T1 (`219ff8cd3`, con la documentación ya fusionada) y T2 (`31e357b79`) hechos. Comprobaciones locales: `gofmt -l` limpio, `go vet ./internal/state ./internal/gitcommon ./internal/cli ./internal/skillregistry ./internal/app` limpio, `bash scripts/deadcode-ratchet.sh` sin funciones nuevas inalcanzables.
- 2026-12-12: la CI de la PR #523 falló solo en `TestEnsureRegeneratedIgnoredDropsWhatGitStartsTracking`: el arnés hacía `git add` de un fichero bajo `/.claude/`, ya excluida entera, y git lo rechaza. El arnés usa ahora `add -f`, como haría el equipo; el código no cambia. Commit correctivo aparte (la PR ya estaba publicada).
