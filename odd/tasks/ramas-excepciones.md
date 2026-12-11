# ramas-excepciones

## Objetivo

Que `--branch <repo>=<rama>` sirva en el primer `ensure`, antes de sellar, para los repositorios de código que
declaran los roles en `axiom.yaml`, y que se conserve hasta la instantánea del kickoff (H-145). Que la ayuda, la
guía y el manual digan que la clave es el nombre base, que las ramas de rol derivan de la de seguimiento (H-126)
y qué hace `ensure --role` con la Task del rol (H-153c).

## Problema y porqué

- **H-145 (mejorar P2).** En F7.2, antes de sellar, `ensure --branch Kvp.Api=<rama>` se rechazó con `invalid_name`
  («los repositorios del plan son Kvp.Spec»), aunque la guía (§7, paso 3) pide adoptar la rama de código en el
  primer `ensure`. Tras sellar la clave es el nombre base y la ruta de `axiom.yaml` se rechaza, y la ayuda no lo
  dice. La guía (§5 y «Límites conocidos») sigue diciendo que `--branch` da el mismo nombre en todos los
  repositorios y que `ensure` no comprueba la base, aunque existen `--branch <repo>=<rama>` (H-79) y
  `branch_not_from_base` (H-80).
- **H-126 (documentar P3).** En un repositorio con dos o más roles, `--branch <repo>=<rama>` nombra la rama de
  seguimiento y las de rol derivan como `<rama>-<rol>` (D-05): no hay `--branch` por rol. El manual no lo dice.
- **H-153c (documentar P3).** `branch ensure --role` escribe en la Task del rol (`started_at` y el evento
  `role.start`) sin decirlo en su salida.

## Decisiones

Del triaje (`TRIAJE.md` › «Ronda 3»), vinculantes: H-145 `mejorar` P2 (aceptar `<repo>=` antes de sellar y
guardarlo hasta la instantánea) con su parte de ayuda y guía como `documentar` P3; H-126 y H-153c `documentar` P3.

De implementación:

- Antes del sellado (carril SDD, sin `kickoff.yaml`), `--branch <repo>=<rama>` admite, además de los repositorios
  del plan, los de código que declara cualquier rol de `axiom.yaml`, por el nombre base de su ruta
  (`branch.DeclaredRepositoryName`, el mismo que usa el plan). No se admite la ruta: el triaje solo pide
  documentar que la clave es el nombre base.
- La excepción ya se registraba (`mergeExceptions` sustituye mientras no hay ramas materializadas) y la
  instantánea ya copia `Exceptions.Branches` (`snapshot.go:46-47`): solo sobraba el rechazo.
- El carril ODD no cambia: no se sella, y sus repositorios entran con `--repo`.

## Alcance autorizado

`internal/branch/planner.go` (nombre base), `internal/branch/engine/ensure_repos.go` y su prueba,
`internal/cli/branch.go` y `internal/cli/sdd_gate.go` (ayuda), `docs/migracion-sdd-propio.md` (§5, §7 y «Límites conocidos»),
`docs/manual-de-inicio.md` y la spec viva `change-branch-lifecycle` (RF-BRA-12).

## Modo TDD

Desactivado por decisión del usuario del 2026-12-10 (Cortex XDR): sin `go test`, `go build` ni `go run` en
local. RED y GREEN se comprueban en la CI de la PR. En local: `gofmt -l`, `go vet` de los paquetes tocados y
`bash scripts/deadcode-ratchet.sh`.

## Exploración

- **H-145, causa en `main`.** `planEnsure` (`internal/branch/engine/ensure_repos.go:277-284`) llama a
  `unknownBranchRepository` (`ensure_repos.go:262-273`), que solo admite `plan.Repositories`. Antes del sellado,
  `selectRepositories` (`internal/branch/planner.go:324-331`) devuelve solo el planning home porque no hay roles
  sellados, y `declaredPaths` (`internal/branch/engine/engine.go:411-414`) no da repositorios de código sin roles.
- **H-145, lo demás ya funciona.** `mergeExceptions` (`ensure_repos.go:39-84`) registra `Branches` mientras no
  hay ramas materializadas; `Engine.Snapshot` (`internal/branch/engine/snapshot.go:46-47`) copia
  `Exceptions.Branches` a la instantánea; el plan nombra la rama con `Exceptions.BranchFor(<nombre base>)`
  (`internal/branch/planner_template.go:69-75`, `repoName` en `planner.go:590-596`). La prueba
  `TestEnsureExceptionIsReplacedWhileNothingIsMaterializedYet` ya cubre el `--branch` sin cualificar antes de sellar.
- **H-145, RED.** `TestEnsureExceptionBranchPerRepositoryBeforeSealing` en
  `internal/branch/engine/ensure_exception_test.go`: hoy el primer `ensure` da `invalid_name`.
- **H-145, ayuda y guía.** La ayuda (`internal/cli/branch.go:96-102`) no dice que `<repo>` es el nombre base.
  La guía: `docs/migracion-sdd-propio.md:179` («`--branch` vale para todos los repositorios») y `:302`
  («Límites conocidos»: mismo nombre en todos y sin comprobar la base) están desfasadas; `:249` no menciona
  `<repo>=`. El manual (`docs/manual-de-inicio.md:260`) no dice que la clave es el nombre base ni que vale antes
  de sellar.
- **H-126.** `roleBranch` (`internal/branch/planner_template.go:92-106`): sin plantilla de rol, la rama de rol es
  `<seguimiento>-<rol>`. Con `--branch <repo>=<rama>` en un repositorio de varios roles, `<rama>` es la de
  seguimiento. El manual (`docs/manual-de-inicio.md:258`) explica la derivación sin `--branch`, pero no con él.
- **H-153c.** `runBranchEnsure` (`internal/cli/branch.go:359-363`) llama a `recordEnsureRoleStarted` y
  `emitEnsureRoleStart` (`internal/cli/branch_role.go:119-168`) tras escribir el resultado; el despacho
  (`internal/cli/integrations_events.go:89-117`) solo avisa de fallos, nunca de lo entregado. La ayuda
  (`internal/cli/branch.go:175-189`) dice que emite `role.start`, pero no que puede cambiar el estado de la Task
  ni que la salida no lo muestra.
- **¿Dónde más pasa?** `--promotion <repo>=<modo>` usa la misma comprobación contra el plan
  (`UnknownPromotionRepository`, `internal/branch/promotion_refusal.go`), y antes del sellado tampoco admite los
  repositorios de código; no es del triaje: va a candidatos. `gate record --gate role-apply` despacha
  `role.apply.approved` con el mismo despacho mudo (H-153c lo cita, la ficha solo pide `ensure --role`).
- **¿Sigue valiendo el triaje?** Sí: la corrección es local al rechazo y no cambia el registro ni la instantánea.

## Tareas

- [x] **T1 · H-145** — `--branch <repo>=<rama>` antes de sellar: admitir los repositorios de código que declaran
  los roles; prueba de motor (registro + instantánea + rama tras sellar + `repo-nope`); delta de RF-BRA-12.
  Ruta: inline (unidad < 100 líneas).
- [x] **T2 · H-145 (documentar) y H-126** — ayuda de `branch ensure`, guía (§5, §7 paso 3, «Límites conocidos»)
  y manual: clave = nombre base, vale antes de sellar, ramas de rol derivadas de la de seguimiento.
  Ruta: inline.
- [x] **T3 · H-153c** — documentar (triaje): la ayuda de `branch ensure --role` y el manual dicen que una entrega correcta de `role.start` (y de `role.apply.approved` en `gate record`) no sale en la salida, y cómo ensayarla con `integrations emit --dry-run`. Ruta: inline. La coordinadora confirmó «documentar» (no cambiar la salida); también la ayuda de `sdd gate record` (`role-apply`).
- [ ] **T4 · Cierre** — `axiom archive integrate --odd ramas-excepciones`, PR, `wait`, merge y `done`.

## Criterios de aceptación

- `ensure --change x --branch repo-backend=fix/5978` antes de sellar termina bien y lo registra; la instantánea
  del sellado lo lleva; tras sellar, `repo-backend` tiene `fix/5978`.
- `--branch repo-nope=…` antes de sellar sigue siendo `invalid_name` sin efectos.
- La ayuda, la guía y el manual dicen que la clave es el nombre base y explican la derivación de las ramas de rol.

## Verificación en F7

- F7.3: el bug en vuelo con `axiom branch ensure --change <bug> --branch Kvp.Api=<rama>` antes de sellar, y tras
  sellar la rama de `Kvp.Api` es esa.

## Candidatos a hallazgo

- `--promotion <repo>=<modo>` antes del sellado tampoco admite los repositorios de código declarados
  (`UnknownPromotionRepository`): probablemente el mismo patrón que H-145 (sin comprobar).
- `branch ensure --role` y `sdd gate record --gate role-apply` no muestran en su salida las entregas correctas a las integraciones (estado de la Task): H-153c solo lo documenta; mostrarlo queda fuera de la ronda 3.

## Progreso

- 2026-12-11: exploración hecha; documento creado.
- 2026-12-11: T1 `3174e1c87`, T2 `5af8d6fc6`, T3 `789cb1702`; delta integrada con `axiom archive integrate --odd ramas-excepciones` en el commit de cierre. PR #508; RED/GREEN de T1 en la CI.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Excepciones por Cambio `--prefix`, `--branch` y `--base` (RF-BRA-12)

`ensure` DEBE admitir `--prefix`, `--branch` y `--base` como excepciones por cambio a la política del proyecto. `--prefix` sustituye el prefijo; `--branch` sustituye el nombre completo de la rama del cambio (la rama de seguimiento si hay ramas de rol, y las ramas de rol derivan como `<--branch>-<rol>`) y se aplica a todos los repositorios del plan, que `--repo` PUEDE acotar; `--branch <repo>=<rama>`, repetible y con la gramática de `--promotion` (H-79), sustituye solo el de la rama del cambio del repositorio del plan con ese nombre y gana en él al `--branch` sin cualificar, que solo se admite una vez; un valor con «=» siempre se lee como `<repo>=<rama>`, un repositorio repetido o un valor sin repositorio o sin rama es un error de uso, y un repositorio que no es del plan se rechaza con `invalid_name` sin crear nada. `<repo>` es el nombre base de la ruta que declara `axiom.yaml` (`repo-backend` para `apps/repo-backend`), nunca la ruta. Antes del sellado el plan solo tiene el repositorio del planning home, así que `<repo>` admite además cualquier repositorio de código que declaren los roles en `axiom.yaml`: la excepción queda registrada y pasa a la instantánea del kickoff al sellar (H-145). En un repositorio que tocan dos o más roles, `<rama>` nombra su rama de seguimiento y sus ramas de rol derivan como `<rama>-<rol>`; no hay `--branch` por rol (D-05). `--base` sustituye la base de todos los repositorios del plan. `--kind`, que solo admite `feature` o `fix` (otro valor es un error de uso), fija el valor de `{kind}` de la plantilla (RF-BRA-42) cuando el cambio no tiene work item de origen; con work item manda su tipo y un `--kind` que lo contradice se rechaza con `plan_conflict` (RF-BRA-43). Las excepciones DEBEN registrarse en el registro local y, cuando el cambio se selle, reflejarse en la instantánea del `kickoff.yaml` (RF-KOF-06) para que ejecuciones posteriores y las guardas usen los mismos nombres. Una invocación posterior cuyas excepciones contradigan las ya materializadas DEBE rechazarse con `plan_conflict`. Con `--archive` (RF-BRA-13) solo se admite `--prefix`, que fija el prefijo de la rama de archivado sin contradecir el del cambio; `--branch`, `--base` y `--kind` se rechazan con `plan_conflict` (supuesto S-16). Sin `--prefix`, la rama de archivado deriva de la rama del cambio registrada como `<rama del cambio>-archive`.
(Previously: antes del sellado, `--branch <repo>=<rama>` solo admitía el repositorio del planning home y rechazaba los de código)

#### Scenario: `--branch` fija el nombre de la rama del cambio
- **DADO** un monorepo con un rol
- **CUANDO** se ejecuta `ensure --change x --branch inc/inc-25-x`
- **ENTONCES** la rama del cambio es `inc/inc-25-x` y no `feat/x`

#### Scenario: `--branch <repo>=<rama>` nombra la rama de un solo repositorio

- **DADO** un `multirepo` con los repositorios de código `repo-backend` y `repo-frontend`
- **CUANDO** se ejecuta `axiom branch ensure --change x --branch repo-backend=fix/5978`
- **ENTONCES** la rama del cambio de `repo-backend` es `fix/5978` y la de `repo-frontend` es la de la política
- **Y** la excepción queda registrada para `repo-backend` y las invocaciones de las continuaciones la repiten
- **Y** con `--branch repo-nope=fix/a`, cuyo repositorio no es del plan, se rechaza con `invalid_name`, nombra los repositorios del plan y no se crea ninguna rama

#### Scenario: `--branch <repo>=<rama>` antes del sellado

- **DADO** un `multirepo` con el repositorio de código `repo-backend`, declarado por el rol `backend` en `axiom.yaml`, y un cambio `x` aún sin sellar
- **CUANDO** se ejecuta `axiom branch ensure --change x --branch repo-backend=fix/5978`
- **ENTONCES** la orden termina bien y la excepción queda registrada para `repo-backend`
- **Y** la instantánea que calcula el sellado con el rol `backend` lleva `exceptions.branches` con `repo-backend: fix/5978`, y tras sellar la rama del cambio de `repo-backend` es `fix/5978`
- **Y** con `--branch repo-nope=fix/a`, que ningún rol declara, se rechaza con `invalid_name` y no se crea nada

#### Scenario: `--branch` con ramas de rol deriva los nombres
- **DADO** un cambio con los roles `core` y `qa` sobre el mismo repositorio
- **CUANDO** se ejecuta `ensure --change x --branch inc/x`
- **ENTONCES** la rama de seguimiento es `inc/x` y las ramas de rol son `inc/x-core` e `inc/x-qa`

#### Scenario: `--base` fija la base
- **DADO** un repositorio con una rama `release/2`
- **CUANDO** se ejecuta `ensure --change x --base release/2`
- **ENTONCES** `base.ref` es `release/2` en el JSON

#### Scenario: Una excepción posterior contradictoria se rechaza
- **DADO** un cambio materializado con `--branch inc/x`
- **CUANDO** se ejecuta `ensure --change x --branch feat/x`
- **ENTONCES** se rechaza con `plan_conflict`
- **Y** no se crea ninguna rama nueva

#### Scenario: Una repetición idéntica de la excepción es idempotente
- **DADO** un cambio materializado con `--branch inc/x`
- **CUANDO** se repite `ensure --change x --branch inc/x`
- **ENTONCES** la orden termina con código `0` sin modificar nada

#### Scenario: `--prefix` fija el prefijo de la rama de archivado
- **DADO** un cambio `x` materializado con la rama `feat/x` y fusionado
- **CUANDO** se ejecuta `ensure --change x --archive --prefix doc`
- **ENTONCES** la rama de archivado es `doc/x-archive`
- **Y** la rama del cambio sigue siendo `feat/x` sin `plan_conflict`

#### Scenario: La rama de archivado deriva de la rama del cambio registrada
- **DADO** un cambio materializado con `--branch inc/inc-25-x` y fusionado
- **CUANDO** se ejecuta `ensure --change x --archive`
- **ENTONCES** la rama de archivado es `inc/inc-25-x-archive`

#### Scenario: `--branch` y `--base` no se admiten con `--archive`
- **DADO** un cambio fusionado
- **CUANDO** se ejecuta `ensure --change x --archive --branch doc/x` o `ensure --change x --archive --base release/2`
- **ENTONCES** se rechaza con `plan_conflict`
- **Y** no se crea ninguna rama ni worktree

#### Scenario: `--kind fix` nombra un bug sin work item
- **DADO** `git.branch_template: "{kind}/{change}"` y un cambio `x` sin work item de origen
- **CUANDO** se ejecuta `ensure --change x --kind fix`
- **ENTONCES** la rama del cambio es `fix/x`
- **Y** el registro guarda `kind: fix` entre las excepciones y, al sellar, la instantánea congela `exceptions.kind: fix` y `template_values.kind: fix`

#### Scenario: Un `--kind` posterior distinto se rechaza
- **DADO** un cambio materializado con `--kind fix`
- **CUANDO** se ejecuta `ensure --change x --kind feature`
- **ENTONCES** se rechaza con `plan_conflict` que nombra `--kind`
- **Y** no se crea ninguna rama nueva

#### Scenario: `--kind` admite solo `feature` o `fix`
- **DADO** cualquier cambio
- **CUANDO** se ejecuta `ensure --change x --kind bug`
- **ENTONCES** la orden termina con código `2` y un error que nombra `--kind` y sus valores, sin efectos
```
