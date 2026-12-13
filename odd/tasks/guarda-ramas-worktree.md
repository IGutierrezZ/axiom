# guarda-ramas-worktree — La guarda de ramas consulta el worktree registrado del rol (H-196)

Tipo: bug

Ronda 4 de correcciones (S52, bloqueo de F7.4). Carril ODD, rama `fix/guarda-ramas-worktree`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`.

## Objetivo

En un multirepo con worktrees, `axiom sdd status` no bloquea `apply` con `blocked(wrong_branch)` cuando las tareas nombran `<repositorio>/...` y el worktree registrado del rol (o del cambio) está en su rama, aunque el checkout principal del repositorio siga en su rama principal. Con el worktree en otra rama, sí bloquea.

## Problema

En F7.4 (US-5693, tras aprobar `tasks`), `axiom sdd status` dio `apply: blocked` con `blocked(wrong_branch): el repositorio Kvp.App está en la rama «master»…`. El worktree del rol estaba en la rama del cambio y el checkout principal en `master`, como debe. `ensure` devolvía `ready` y el bloqueo seguía. Afecta también a BUG-5978 y al cambio de F6.

## Decisión del usuario (PLAN-CORRECCIONES.md §10.4, 2026-12-13)

Corregir P1 (opción b). F7.4 espera la fusión y retoma desde F5 sobre las mismas copias.

## Exploración

- **Causa en `main` (confirmada).** `touchedCodeRepositories` (`internal/sddstatus/branch_context.go:126-151`) monta su propia reubicación con `repositoryPrefixRebase([]string{q.workspaceRoot}, declaredRepositories(specs))` (`:133`), que lleva `<repo>/...` al checkout principal declarado, y llama al detector con `q.workspaceRoot` como base y sin la reubicación compartida (`:137`). Ni el worktree del rol (`roleWorktreeIn`) ni el del cambio (`relocate`) intervienen, así que el veredicto (`VerdictFor`, `internal/branch/engine/verdict.go:71-127`) lee el `HEAD` del checkout principal.
- **La resolución correcta ya existe.** `resolveRegisteredFacts` (`internal/sddstatus/registered_roots.go:45-50`) prepara cada plan con su base (`plansWithBases`, `:129-142`) y su reubicación por repositorio hacia el worktree del rol dueño del plan (`withRepositoryPrefixes`, `:161-178`, `roleWorktreeIn`, `:182-197`), y la reubicación compartida hacia el worktree del cambio (`:120-122`). La autoridad de edición los usa así: `detectUnauthorizedEditRootsForCurrentWorkUnit(plan.text, plan.baseOr(workspaceRoot), allowed, plan.rebaseThen(rebase))` (`internal/sddstatus/edit_authority.go:555`). `resolveBranchContext` ya los calcula (`branch_context.go:65-66`) pero no los pasa a la guarda.
- **¿Necesita saber qué rol es dueño de cada tarea?** Sí, y ya lo sabe: cada `planText` preparado lleva la reubicación del rol dueño (por `planRoles`, `registered_roots.go:146-155`). Basta con pasar a `touchedCodeRepositories` los planes y la reubicación de `resolveRegisteredFacts` en lugar de recalcularlos.
- **Veredicto en un worktree enlazado.** `VerdictFor` lee el `HEAD` de la raíz git de la ruta (el worktree) y localiza el workspace desde el checkout principal (`internal/workspace/locate_worktree.go:25-45`); el filtro de `touchedCodeRepositories` (`workspace.Locate(root)` con el mismo planning home) también resuelve un worktree enlazado por su checkout principal.
- **Mismo patrón en otros sitios.** `repositoryPrefixRebase` solo tiene dos llamantes de producción: la guarda (`branch_context.go:133`, el defecto) y `withRepositoryPrefixes` (`registered_roots.go:174`, correcto). `detectUnauthorizedEditRoots*` solo se llama desde la autoridad de edición (`edit_authority.go:555`, correcto) y la guarda. No hay más llamantes que resuelvan `<repo>/...` solo contra `q.workspaceRoot`.
- **Spec.** RF-CLI-16 (`openspec/specs/axiom-sdd-cli-integration/spec.md:640-648`) ya exige que la guarda de ramas (RF-CLI-05) resuelva la ruta en el worktree del rol dueño del plan; el código no lo cumplía.
- **Pruebas existentes.** `TestTouchedCodeRepositoriesFollowTheRepositoryPrefix` (`internal/sddstatus/task_paths_test.go:148-160`) llama a la función con planes sin preparar; se adapta a la firma nueva. Los fixtures de roles (`sealRolesKickoff`) no llevan instantánea git y quedan exentos de la guarda, y `linkedWorktreeDir` no es un worktree enlazado completo (sin `commondir`): las pruebas nuevas montan worktrees enlazados con ficheros (`.git` → `<repo>/.git/worktrees/<n>` con `commondir` y `HEAD`).
- **La decisión sigue siendo válida** con lo encontrado.

## Impacto en la spec

Sin impacto en la spec
Motivo: restaura RF-CLI-16 (la guarda de ramas resuelve `<repositorio>/...` en el worktree del rol dueño del plan), que ya lo exige; no cambia ningún requisito.

## Alcance

- `internal/sddstatus/branch_context.go`: `touchedCodeRepositories` usa los planes preparados y la reubicación compartida de `resolveRegisteredFacts`.
- Pruebas en `internal/sddstatus`.
- Fuera de alcance: `status.go`, el motor de veredicto, la autoridad de edición.

## TDD

Modo: desactivado (sin configuración ni petición). RED y GREEN en la CI de la PR (§8.1: sin `go test` local). Ruta: inline (unidad acotada, causa localizada; sin disparadores de delegación).

## Tareas

- [x] **T1 · H-196.** La guarda de ramas resuelve las rutas `<repo>/...` con los planes preparados (base y reubicación del rol dueño) y la reubicación al worktree del cambio. Pruebas: multirepo con el worktree del cambio registrado en su rama y el checkout principal en `main` → sin `wrong_branch` y apply listo; con el worktree en otra rama → `wrong_branch`; con el worktree de rol registrado, `touchedCodeRepositories` devuelve el worktree del rol.
  - Arreglo: `touchedCodeRepositories(q, plans, rebase)` recibe de `resolveBranchContext` los planes y la reubicación de `resolveRegisteredFacts` y llama al detector con `plan.baseOr(q.workspaceRoot)` y `plan.rebaseThen(rebase)`, como la autoridad de edición; desaparece su `repositoryPrefixRebase` propio. La función no crece (trinquete de tamaños).
  - Pruebas: `TestBranchGuardConsultsTheRegisteredWorktreeOfACodeRepository` (status completo con la guarda activa), `TestTouchedCodeRepositoriesFollowTheRoleWorktree`; `TestTouchedCodeRepositoriesFollowTheRepositoryPrefix` adaptada a la firma nueva (ayudante `touchedFrom`).
  - RED: no observado en local (§8.1, sin `go test`); con el código anterior la ruta caía en `ws.Backend` (en `main`), lo que da `wrong_branch` en la primera prueba y `[ws.Backend]` en la segunda. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/sddstatus` y `bash scripts/deadcode-ratchet.sh` limpios.
  - Commit: `401a2ed7d`.
- [x] **Cierre.** `axiom archive integrate --odd guarda-ramas-worktree`: «No había nada que integrar: la spec viva no cambia».

## Verificación en F7.4

- US-5693 pasa de `tasks` a `apply` sin `wrong_branch`; lo mismo BUG-5978 y F6.

## Candidatos a hallazgo

- Ninguno por ahora.
