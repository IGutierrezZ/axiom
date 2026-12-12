# rutas-multirepo — Rutas de código de las tareas en un multirepo (H-177)

Ronda 4 de correcciones (S48). Carril ODD, rama `inc/rutas-multirepo`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`.

## Objetivo

En un multirepo, las rutas de código de `tasks.md` y `tasks.<rol>.md` empiezan por el nombre del repositorio declarado en `axiom.yaml` (por ejemplo `Kvp.App/src/...`). La autoridad de edición las resuelve al worktree del rol (o del cambio, o al checkout del repositorio) y las rutas con `..` o absolutas se rechazan sin publicarse.

## Problema

En F7.3 (US-5693), `sdd-tasks` escribió `../Kvp.App/...` en `tasks.frontend.md` y `tasks.qa.md`. Desde el repositorio de specs esas rutas no llegan al worktree del rol, y `axiom sdd status` bloqueó con `blocked(edit_authority_missing)`. El agente las cambió por rutas absolutas del worktree local, que quedaron publicadas en la spec del equipo.

## Decisión del usuario (TRIAJE.md › «Ronda 4», 2026-12-12)

`mejorar` P2. En un multirepo, las rutas de código de `tasks` empiezan por el nombre del repositorio declarado en `axiom.yaml`; la skill `sdd-tasks` lo documenta, la autoridad de edición lo resuelve, y las rutas con `..` o absolutas se rechazan sin publicarse.

## Exploración

- **Causa en `main`.** `axiom sdd status` lleva un aviso propio (R30) que recomienda lo contrario de la decisión: `internal/sddstatus/workspace_declarations.go:287-337` (`siblingRepositoryPathNote`) avisa de las rutas `repo/...` y pide escribir «`../<repo>/...` o con ruta absoluta». Es el origen de las dos formas que aparecieron en F7.3. Lo fija `TestStatusWarnsAboutSiblingRepositoryPathsWithoutDotDot` (`internal/sddstatus/declarations_archive_block_test.go:401-447`).
- **Resolución actual.** Cada plan se resuelve contra `plan.baseOr(workspaceRoot)` (`internal/sddstatus/edit_authority.go:134-139`, `:549`). En multirepo `workspaceRoot` es el repositorio de specs (`internal/workspace/locate.go:459-470`), y `plansWithBases` solo da como base el worktree del cambio o de un rol del repositorio de specs (`internal/sddstatus/registered_roots.go:95-98`, `:118-136`). Un worktree de rol de un repositorio de código entra en las raíces permitidas (`registered_roots.go:91`) pero ninguna ruta de tarea llega a él: `../Kvp.App/...` cae en el checkout principal de `Kvp.App`, que en modo worktree no está autorizado, y `Kvp.App/...` cae dentro del repositorio de specs.
- **Rebase.** `relocate` (`registered_roots.go:143`) solo mueve el checkout principal de un repositorio registrado a su worktree de cambio (`KindChange`), nunca al de rol.
- **Guarda de ramas.** `touchedCodeRepositories` (`internal/sddstatus/branch_context.go:126-151`) reutiliza el detector con `q.workspaceRoot` e identidad: con `Kvp.App/...` no vería el repositorio de código.
- **Publicación.** `axiom sdd publish` confirma todo `changes/<c>/` sin mirar las tareas (`internal/sddpublish/publish.go:46-262`). `Publisher.Run` está en su tope del trinquete de tamaños (217 líneas, `.size-baseline.txt:42`).
- **Nombre del repositorio.** `axiom.yaml` no declara nombres: el nombre es el último segmento de `roles.<rol>.repositories[].path` (`branch.DeclaredRepositoryName`, `internal/branch/planner.go:600`), que es también la clave de `--branch <repo>=<rama>`. Las rutas son relativas a la maestra (`internal/branch/engine/engine.go:366-408`).
- **Mismo patrón en otros sitios.** La skill `sdd-tasks` usa `../service-b/...` como ejemplo de `(read-only)` (`internal/assets/skills/sdd-tasks/SKILL.md:138`); el contrato de status no dice cómo se nombran las rutas en multirepo (`internal/assets/skills/_shared/sdd-status-contract.md:259-262`). Ningún golden de `testdata/golden/` copia esas dos piezas (el de `sdd-tasks` es el envoltorio del agente). Las pruebas multirepo de la autoridad de edición usan `../repo-backend/...` (`edit_authority_registered_test.go:238-239`, `:308`; `branch_context_test.go:295`).
- **La decisión sigue siendo válida** con lo encontrado: el aviso R30 se retira porque contradice la decisión.

## Alcance

- `internal/sddstatus`: resolución por nombre de repositorio, rechazo de `..` y absolutas, retirada de R30, guarda de ramas. Sin tocar `status.go` ni `governance_handoff.go` (S43).
- `internal/sddpublish`: rechazo `task_paths_not_portable` antes de escribir nada.
- Skill `sdd-tasks` y contrato `sdd-status-contract.md`.
- Monorepo: sin cambios.

## Tareas

TDD: RED y GREEN en la CI de la PR (§8.1: sin `go test` local). Ruta: inline (unidades acotadas, sin disparadores de delegación; un explorador de solo lectura hizo el mapa inicial).

- [x] **T1 · H-177 status.** En multirepo, una ruta de tarea cuyo primer segmento es el nombre de un repositorio declarado se resuelve al worktree del rol de ese repositorio (o al checkout, que la reubicación de siempre lleva al worktree del cambio); una ruta con `..` o absoluta bloquea apply con `blocked(task_path_not_portable)` sin sobre de consentimiento; la guarda de ramas usa la misma resolución; se retira el aviso R30. Pruebas en `internal/sddstatus`. Skill `sdd-tasks` y contrato de status. Evidencia: commit `2e84e08ea`; `TestNonPortableTaskPathsFindsDotDotAndAbsolutePathsOnRealCheckboxes`, `TestRepositoryPrefixedTaskPathsResolveToTheRoleWorktree`, `TestDotDotAndAbsoluteTaskPathsBlockApplyInAMultirepo`, `TestRepositoryPrefixedTaskPathsNoLongerAskForDotDot`, `TestDotDotTaskPathsKeepTheirMeaningInAMonorepo`, `TestTouchedCodeRepositoriesFollowTheRepositoryPrefix`; las pruebas multirepo de RF-CLI-05 y RF-CLI-06 pasan a `repo-backend/...`; RED y GREEN, en la CI de la PR.
- [x] **T2 · H-177 publish.** `axiom sdd publish` de un cambio de un multirepo cuyas tareas nombran rutas con `..` o absolutas se niega con `task_paths_not_portable` y no escribe nada. Prueba en `internal/sddpublish`. Evidencia: commit `4aafee577` (rebasado sobre la PR #520 de S47, que añadió `--include-change`); `TestPublishMultirepoRefusesNonPortableTaskPaths`, `TestPublishMultirepoPublishesRepositoryPrefixedTaskPaths`, `TestPublishMonorepoKeepsDotDotTaskPaths`; `Publisher.Run` sigue en 217 líneas (ayudante `hookPresent`); ayuda del verbo y manual. RED y GREEN, en la CI de la PR.
- [x] **T3 · Cierre.** Delta en `## Spec viva`, `axiom archive integrate --odd rutas-multirepo`, `gofmt -l`, `go vet`, `deadcode-ratchet`, revisión de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Evidencia: commit `docs(odd): cierra rutas-multirepo`; la integración compone RF-CLI-16 en `openspec/specs/axiom-sdd-cli-integration/spec.md`; `gofmt -l` y `go vet` limpios en `sddstatus`, `sddpublish` y `cli`; `deadcode-ratchet` sin funciones nuevas inalcanzables; ninguna función tocada llega a 150 líneas ni ningún fichero a 800; sin identificadores heredados en lo añadido.

## Criterios de aceptación

- En multirepo, `tasks.frontend.md` con `repo-frontend/src/a.ts` y un worktree de rol registrado en `repo-frontend` no bloquea la autoridad de edición.
- `../repo-frontend/...` o una ruta absoluta en una casilla de un multirepo bloquea apply con `blocked(task_path_not_portable)`, sin `consent`, y `sdd publish` se niega sin commit.
- La guarda de ramas sigue viendo el repositorio de código con la forma nueva.
- En monorepo nada cambia.

## Verificación en F7.4

- `sdd-tasks` de US-5693 escribe `Kvp.App/...`, la autoridad de edición no bloquea y ninguna salida publica rutas absolutas.

## Candidatos a hallazgo

- **C1.** Con la forma nueva, un directorio sin extensión que aún no existe (`web-app/src/nuevo`) no cuenta como destino si no va en una línea `Files:`/`Edit:`/`Touch:`, igual que antes cualquier ruta relativa sin extensión (`pathLikeToken`, `internal/sddstatus/edit_authority.go:256-276`); con `../web-app/src/nuevo` contaba si existía su carpeta padre. No bloquea nada de más, pero la guarda de ramas puede no ver el repositorio en esa unidad.
- **C2.** El detector, la reubicación y el motivo de `edit_authority_missing` siguen nombrando raíces absolutas de la máquina en la salida local de `axiom sdd status` (`editAuthorityBlockedReason`, `edit_authority.go:396-406`). No se publican; queda por decidir si la salida local debe citarlas relativas a la maestra.

## Progreso

- 2026-12-12: worktree creado, exploración hecha, documento creado.
- 2026-12-12: T1 hecha (resolución por nombre, `task_path_not_portable`, guarda de ramas, retirada de R30, skill y contrato).
- 2026-12-12: T2 hecha (`task_paths_not_portable` en `sdd publish`); rebase sobre `origin/main` con la PR #520 (S47) resuelto en `result.go`, la ayuda del verbo y el manual.
- 2026-12-12: T3 hecha (integración de la spec viva y comprobaciones de entrega).

## Siguiente paso

PR, `wait`, merge y `done`.

## Spec viva

H-177: en un multirepo las rutas de código de las tareas empiezan por el nombre del repositorio declarado; las de `..` y las absolutas se rechazan sin publicarse.

### Capacidad: axiom-sdd-cli-integration

```openspec
## ADDED Requirements

### Requirement: Rutas de Código de las Tareas en un Multirepo (RF-CLI-16)

En un workspace `multirepo`, una ruta de código entre comillas invertidas en una casilla de `tasks.md` o `tasks.<rol>.md` DEBE empezar por el nombre de un repositorio declarado en `axiom.yaml` (el último segmento de `roles.<rol>.repositories[].path` o de `workspace.specs_repository`), por ejemplo `Kvp.App/src/app.ts`. La autoridad de edición (RF-CLI-06) y la guarda de ramas (RF-CLI-05) DEBEN resolver esa ruta en ese repositorio: en el worktree de la rama del rol que es dueño del plan cuando `axiom branch ensure` lo registró, y en otro caso en el checkout del repositorio, que la reubicación de RF-CLI-06 lleva al worktree del cambio. Una ruta con un segmento `..`, una ruta absoluta (letra de unidad, UNC, `~/` o `/` con extensión) en una casilla de un multirepo NO DEBE resolverse ni autorizarse, aunque lleve `(read-only)`: `axiom sdd status` DEBE bloquear apply con `blocked(task_path_not_portable)`, que nombra el fichero, las rutas y los repositorios declarados, sin sobre de consentimiento; y `axiom sdd publish` DEBE negarse con `task_paths_not_portable` sin crear ningún commit ni subir nada. En `monorepo-embedded` las rutas se resuelven como antes.

#### Scenario: La ruta con el nombre del repositorio cae en el worktree del rol
- **DADO** un multirepo con `repo-frontend` declarado, el rol `frontend` con su worktree registrado en `repo-frontend` y un `tasks.frontend.md` que edita `repo-frontend/src/a.ts`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** la ruta se resuelve en el worktree del rol
- **Y** no se proyecta `blocked(edit_authority_missing)`

#### Scenario: Una ruta con `..` o absoluta se rechaza
- **DADO** un multirepo y una casilla que nombra `../repo-frontend/src/a.ts` o una ruta absoluta
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** `applyState` es `blocked` con `blocked(task_path_not_portable)` y sin `consent`

#### Scenario: La publicación no sube rutas no portables
- **DADO** un multirepo con una casilla que nombra una ruta absoluta
- **CUANDO** se ejecuta `axiom sdd publish`
- **ENTONCES** se niega con `task_paths_not_portable` y no crea ningún commit
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:CLI:1
    definitive: RF-CLI-16
    capability: axiom-sdd-cli-integration
    requirement: Rutas de Código de las Tareas en un Multirepo (RF-CLI-16)
```
