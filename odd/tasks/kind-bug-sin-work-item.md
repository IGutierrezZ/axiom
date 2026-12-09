# ODD: `{kind}` de un bug sin work item (kind-bug-sin-work-item)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/kind-bug-sin-work-item.md`. Espejo Engram: `odd/kind-bug-sin-work-item/tasks`.
> Rama: `fix/kind-bug-sin-work-item` · worktree `C:\repos\axiom-wt\kind-bug-sin-work-item\axiom` · base `origin/main` `ea7b50b5d`, rebasada sobre `38fff285a` (tras #470 y #472).

Tipo: bug

## Objetivo

Hallazgo C4 de la sesión S13 (guía `docs/migracion-sdd-propio.md`, PR #468): sin work item de origen, `{kind}` de `git.branch_template` vale siempre `feature`, de modo que un bug acaba en una rama `feature/…` salvo que se pase `--branch` a mano, y nada lo avisa. Se añade una salida explícita para declarar el tipo de la rama sin work item.

## Exploración (en `ea7b50b5d`)

- Causa confirmada: `internal/branch/engine/template_values.go:71` inicializa `TemplateValues{Kind: "feature"}` y la única vía a `fix` es `template_values.go:91`, un work item de origen (staging o `work-item.json` adoptado) con perfil `bug` (`changestart.WorkItemFacts`, `internal/changestart/staging.go:228`). Sin work item no hay otra fuente.
- Dominio de `{kind}`: `feature` o `fix` (`internal/branch/planner.go:66`, `internal/kickoff/gitsnapshot.go:45`, RF-BRA-42). No hay valor `bug`: el flag admite exactamente `feature` y `fix`.
- Un work item siempre trae tipo: `profileFor` (`internal/changestart/validate.go:40`) da `bug` o `incremento`, nunca vacío.
- Congelado: en SDD, `kickoff seal` calcula la instantánea con `gatherWith(sealing)` (`internal/branch/engine/snapshot.go:32`), que toma las excepciones del registro (`engine.go:188`, `mergeExceptions`), y congela `{kind}` en `template_values` (`snapshot.go:91`). En ODD, el nombre se congela en el registro en el primer `ensure` (RF-BRA-14).
- Precedente de contradicciones: `mergeExceptions` (`internal/branch/engine/ensure_repos.go:37`) y `ExceptionConflict` (`internal/branch/ensure_exception.go:56`) rechazan con `plan_conflict` una excepción que contradice lo ya materializado, sin tocar nada; `ArchiveOptionsConflict` (`internal/branch/archive_refusal.go:38`) rechaza las excepciones que `--archive` no admite.
- Segunda vía ODD (`Tipo: bug` del documento): descartada. `ensure --lane odd` se ejecuta antes de la primera escritura de `odd/tasks/<feature>.md` (protocolo ODD y RF-BRA-14) y congela ahí el nombre; cuando el documento existe, la rama ya tiene nombre y leerlo después no lo cambiaría. No es una fuente fiable en el momento en que se decide.

## Decisiones

- **Flag `--kind feature|fix` en `ensure`**, como excepción por cambio junto a `--prefix`, `--branch` y `--base` (RF-BRA-12): se registra en el registro local, una repetición igual es idempotente, una distinta sobre un cambio materializado es `plan_conflict`, y al sellar se copia a `exceptions.kind` de la instantánea y congela `template_values.kind`. Un valor fuera de `feature`/`fix` es error de uso (código 2), como `--lane` y `--mode`.
- **Contradicción con el work item: se rechaza** con `plan_conflict` y un mensaje que nombra el work item, su perfil y el `--kind` pedido, sin crear nada. Precedente: `ExceptionConflict` no deja que una excepción cambie en silencio lo que ya está fijado. Un `--kind` igual al que da el work item se acepta.
- Cambio sellado: `{kind}` sigue saliendo de la instantánea; un `--kind` distinto del registrado ya lo rechaza `mergeExceptions`.
- `--archive` no admite `--kind` (`plan_conflict`, como `--branch` y `--base`): la rama de archivado deriva de la del cambio.
- Sin plantilla que use `{kind}`, `--kind` se registra pero no cambia ningún nombre.

## Alcance autorizado

- `internal/branch` (`types.go`, `ensure_exception.go`, `promotion_refusal.go`, `archive_refusal.go`, `planner_archive.go` y un rechazo nuevo de conflicto de tipo), `internal/branch/engine` (`ensure_repos.go`, `template_values.go`, `engine.go`, `snapshot.go`), `internal/kickoff/gitsnapshot.go`, `internal/cli/branch.go`, con sus pruebas.
- Documentación: `docs/migracion-sdd-propio.md` (límite C4) y `docs/usage.md` (referencia de `axiom branch ensure` y de `branch_template`).
- Spec viva por `axiom archive integrate --odd kind-bug-sin-work-item`: `change-branch-lifecycle` (RF-BRA-12, RF-BRA-14, RF-BRA-43).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; el encargo pide RED antes del arreglo, así que cada tarea de código empieza con una prueba que falla. Ejecutor: `go test ./internal/branch/... ./internal/cli/ -run '<pruebas>'`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas, sin escritor delegado). Previsión: ~300 líneas.

- [x] **T1 · Motor** `Exceptions.Kind` registrada y fusionada, `{kind}` de `--kind` sin work item, `plan_conflict` contra el work item, instantánea y `--archive`. RED observado: `feature/mi-bug` en lugar de `fix/mi-bug`, sin `plan_conflict` y `template_values.kind: feature`. GREEN: `go test ./internal/branch/engine/ -run 'TestEnsureKind|TestEnsureWithoutKind|TestSnapshot|TestResolveTemplateValues|TestEnsureOdd|Exception|Archive'`, `./internal/branch/` y `./internal/kickoff/` con `-run 'Exception|Archive|Snapshot|Invocation|Template'`, y `./internal/sizeratchet/`: ok. Commit `378afb853`.
- [x] **T2 · CLI** flag `--kind` con validación, ayuda e invocaciones de continuación. RED observado: `flag provided but not defined: -kind`. GREEN: `go test ./internal/cli/ -run TestBranchEnsure` y `./internal/sizeratchet/`: ok. Commit `7e7000288`.
- [x] **T3 · Documentación** guía de migración (C4 deja de ser límite), `docs/usage.md` y `docs/manual-de-inicio.md`. `go test ./internal/workspace/ -run Doc`: ok. Commit `f383ea2b4`.
- [x] **T4 · Cierre** `axiom archive integrate --odd kind-bug-sin-work-item`: `change-branch-lifecycle` compuesta (RF-BRA-12, RF-BRA-14, RF-BRA-43). El compositor quita el separador `---` que seguía a RF-BRA-12 (cosmético). Commit de cierre en esta misma rama.

## Criterios de aceptación

- Con `git.branch_template: "{kind}/{change}"` y sin work item, `ensure --change x --kind fix` crea `fix/x`; sin `--kind`, `feature/x` como antes.
- Con un work item de perfil `incremento`, `--kind fix` se rechaza con `plan_conflict` sin crear nada; con perfil `bug`, `--kind fix` se acepta.
- Al sellar tras `ensure --kind fix`, la instantánea congela `template_values.kind: fix` y `exceptions.kind: fix`.
- `--kind bug` es error de uso.

## Spec viva

RF-BRA-12 añade la excepción `--kind feature|fix`; RF-BRA-14 y RF-BRA-43 dicen de dónde sale `{kind}` sin work item y que un `--kind` que contradice el work item es `plan_conflict`.

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Excepciones por Cambio `--prefix`, `--branch` y `--base` (RF-BRA-12)

`ensure` DEBE admitir `--prefix`, `--branch` y `--base` como excepciones por cambio a la política del proyecto. `--prefix` sustituye el prefijo; `--branch` sustituye el nombre completo de la rama del cambio (la rama de seguimiento si hay ramas de rol, y las ramas de rol derivan como `<--branch>-<rol>`) y se aplica a todos los repositorios del plan, que `--repo` PUEDE acotar; `--base` sustituye la base de todos los repositorios del plan. `--kind`, que solo admite `feature` o `fix` (otro valor es un error de uso), fija el valor de `{kind}` de la plantilla (RF-BRA-42) cuando el cambio no tiene work item de origen; con work item manda su tipo y un `--kind` que lo contradice se rechaza con `plan_conflict` (RF-BRA-43). Las excepciones DEBEN registrarse en el registro local y, cuando el cambio se selle, reflejarse en la instantánea del `kickoff.yaml` (RF-KOF-06) para que ejecuciones posteriores y las guardas usen los mismos nombres. Una invocación posterior cuyas excepciones contradigan las ya materializadas DEBE rechazarse con `plan_conflict`. Con `--archive` (RF-BRA-13) solo se admite `--prefix`, que fija el prefijo de la rama de archivado sin contradecir el del cambio; `--branch`, `--base` y `--kind` se rechazan con `plan_conflict` (supuesto S-16). Sin `--prefix`, la rama de archivado deriva de la rama del cambio registrada como `<rama del cambio>-archive`.
(Previously: no había `--kind`, y sin work item `{kind}` valía siempre `feature`)

#### Scenario: `--branch` fija el nombre de la rama del cambio
- **DADO** un monorepo con un rol
- **CUANDO** se ejecuta `ensure --change x --branch inc/inc-25-x`
- **ENTONCES** la rama del cambio es `inc/inc-25-x` y no `feat/x`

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

### Requirement: Carril ODD con la Misma Política (RF-BRA-14)

`ensure --lane odd --change <feature>` DEBE aplicar la misma política que SDD, incluida la plantilla de nombre de rama: la rama de la feature se nombra con la plantilla efectiva (`git.branch_template`, o `repositories[].branch_template` en un repositorio de código incluido con `--repo`) y su nombre se congela en el registro local (RF-BRA-15) en el primer `ensure`. El carril ODD no tiene roles ni Tasks, por lo que `{role}` y `{task_ref}` NO resuelven y su uso se rechaza con el código tipado de RF-BRA-45; `roles.<id>.branch_template` no se aplica nunca. Como no hay `kickoff.yaml`, los valores salen así: `{ref}` del vínculo `work_item` de `integrations.yaml` (que ODD también escribe al adoptar) o, si aún no existe, del staging de `change start`; `{kind}` del perfil del staging o del documento adoptado y, si no hay work item, del `--kind` de la invocación (RF-BRA-12) o, sin él, `feature`; `{slug}` según RF-BRA-42. Una plantilla con `{ref}` y sin work item en ODD se rechaza con el código de variable sin valor de RF-BRA-45. Con estas particularidades: el documento ODD es `<workspaceRoot>/odd/tasks/<feature>.md`, en el repositorio del planning home. En `monorepo-embedded`, la rama es `<prefijo>/<feature>` con worktree según el modo; en `multirepo`, el repositorio de specs se trabaja in situ en su rama de integración (RF-BRA-05) y los repositorios de código se incluyen solo bajo demanda con `--repo <ruta>`, porque ODD no divide en roles y cada repositorio incluido recibe solo la rama `<prefijo>/<feature>`. En el carril ODD no existe `kickoff.yaml` ni instantánea ni rama de archivado: las únicas protecciones que se aplican son la propia política de `ensure` y la guarda D (RF-BRA-22), que bloquea las escrituras del agente en `odd/tasks/` fuera de la rama que corresponde, porque no hay escritor Go del documento ODD.
(Previously: sin work item, `{kind}` de la feature valía siempre `feature`)

#### Scenario: ODD en monorepo prepara rama y worktree
- **DADO** un monorepo `monorepo-embedded` en modo `worktree`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** se crea la rama `feat/mi-feature` y su worktree
- **Y** el JSON indica `<worktree>/odd/tasks/mi-feature.md` como ubicación del documento ODD

#### Scenario: ODD en multirepo trabaja in situ en el repositorio de specs
- **DADO** un multirepo con el repositorio de specs en su rama de integración
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** no se crea rama ni worktree en el repositorio de specs
- **Y** el JSON indica `<repositorio de specs>/odd/tasks/mi-feature.md`

#### Scenario: Un repositorio de código se incluye con `--repo`
- **DADO** un multirepo con `repo-backend`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature --repo repo-backend`
- **ENTONCES** `repo-backend` recibe solo la rama `feat/mi-feature`, sin rama de rol

#### Scenario: ODD no crea `kickoff.yaml`
- **DADO** un monorepo
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** no se crea ningún fichero bajo `openspec/changes/`


#### Scenario: ODD aplica la plantilla de `git:` y congela el nombre
- **DADO** un monorepo con `git.branch_template: "{kind}/{change}"`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** se crea la rama `feature/mi-feature`
- **Y** el registro guarda ese nombre y un `ensure` posterior lo reutiliza aunque cambie la plantilla

#### Scenario: ODD en un repositorio de código usa la plantilla del repositorio
- **DADO** un multirepo con `repositories[].branch_template: "feature/{change}"` para `repo-backend`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature --repo repo-backend`
- **ENTONCES** `repo-backend` recibe la rama `feature/mi-feature`

#### Scenario: ODD sin plantilla conserva el nombre actual
- **DADO** un `axiom.yaml` sin plantillas y el prefijo `feat`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** la rama es `feat/mi-feature`

#### Scenario: ODD toma `{ref}` y `{kind}` del staging
- **DADO** `git.branch_template: "{kind}/{ref}-{slug}"`, el staging de `change start` del cambio `us-2525-alta` con `id` `2525` y perfil bug, y sin vínculo `work_item` todavía
- **CUANDO** se ejecuta `ensure --lane odd --change us-2525-alta`
- **ENTONCES** la rama es `fix/2525-alta`
- **Y** el registro congela ese nombre

#### Scenario: ODD con `{kind}` sin perfil conocido vale `feature`
- **DADO** `git.branch_template: "{kind}/{change}"` y un cambio ODD sin staging ni perfil en el documento
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** la rama es `feature/mi-feature`

#### Scenario: ODD con `{ref}` sin work item se rechaza
- **DADO** `git.branch_template: "{prefix}/{ref}"` y un cambio ODD sin vínculo `work_item` ni staging
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** se rechaza con el código de variable sin valor que nombra `ref`
- **Y** no se crea ninguna rama ni worktree

#### Scenario: ODD rechaza `{task_ref}`
- **DADO** `git.branch_template: "feature/{task_ref}"`
- **CUANDO** se ejecuta `ensure --lane odd --change mi-feature`
- **ENTONCES** se rechaza con el código tipado de RF-BRA-45 que nombra `{task_ref}`
- **Y** no se crea ninguna rama ni worktree

#### Scenario: ODD con `--kind fix` sin work item
- **DADO** `git.branch_template: "{kind}/{change}"` y un cambio ODD sin staging ni work item adoptado
- **CUANDO** se ejecuta `ensure --lane odd --change mi-bug --kind fix`
- **ENTONCES** la rama es `fix/mi-bug`
- **Y** el registro congela ese nombre

### Requirement: Origen de los Valores de las Variables de la Plantilla (RF-BRA-43)

`ensure` y el cálculo de la instantánea (RF-KOF-06 de `sdd-lane-kickoff`) DEBEN compartir el mismo cálculo de valores y obtener cada uno de su fuente, con este orden de precedencia:

- `{ref}`: el valor congelado en la instantánea del kickoff si existe (RF-KOF-26 de `sdd-lane-kickoff`); si no, el `id` del vínculo `kind: work_item` de `integrations.yaml`; si el vínculo aún no existe, el `id` del work item del staging de `change start`, que se lee del git common dir y que la fase de adopción retira después del seal.
- `{kind}`: el valor congelado en la instantánea si existe; si no hay instantánea (el cambio se está creando), el tipo del work item de origen (`fix` si el staging o el vínculo de `change start` indican el perfil bug y `feature` en otro caso); sin work item, el `--kind` registrado con el cambio (RF-BRA-12) y, sin él, `feature`; en un cambio sellado con plantilla pero sin `kind` en la instantánea, `feature` (RF-KOF-26). Un `--kind` que contradice el tipo del work item DEBE rechazarse con `plan_conflict`, nombrando el work item, su tipo y el valor pedido, sin crear ninguna rama ni worktree ni escribir el registro; un `--kind` igual al tipo del work item se acepta.
- `{task_ref}`: el `id` del vínculo `kind: task` del rol al que se atribuye la rama.
- `{change}`, `{slug}`, `{prefix}` y `{role}` salen del nombre del cambio, del `id` del work item, de la política y del rol atribuido.

Cuando hay un plugin de work items activo y `integrations.yaml` no se puede leer, el sistema DEBE fallar cerrado con `integrations_links_invalid` si la plantilla usa cualquiera de `{ref}`, `{slug}`, `{kind}` o `{task_ref}` y su valor no está congelado en la instantánea: no produce ningún nombre con valores incompletos, igual que la barrera `task_not_bound` (RF-BRA-33). Un valor ausente NUNCA DEBE sustituirse por una cadena vacía.

#### Scenario: `{ref}` del staging en el primer `ensure`, antes de la adopción
- **DADO** un `axiom.yaml` con `git.branch_template: "{prefix}/{ref}-{slug}"`, el prefijo `inc`, el staging de `change start` del cambio `us-2525-alta-de-usuarios` con `id` `2525` y sin vínculo `work_item` todavía en `integrations.yaml`
- **CUANDO** se ejecuta `ensure --change us-2525-alta-de-usuarios`
- **ENTONCES** la rama del cambio es `inc/2525-alta-de-usuarios`
- **Y** no se rechaza por `{ref}` sin valor

#### Scenario: `{ref}` del vínculo cuando existe
- **DADO** el vínculo `work_item` con `id` `2525` en `integrations.yaml` y sin staging
- **CUANDO** se resuelve `{ref}`
- **ENTONCES** vale `2525`

#### Scenario: `{kind}` del perfil bug
- **DADO** un staging o vínculo de `change start` con perfil bug y la plantilla `{kind}/{change}`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** la rama del cambio es `fix/x`

#### Scenario: `{ref}` sin work item ni staging se rechaza
- **DADO** la plantilla `{prefix}/{ref}`, un cambio sin vínculo `work_item` ni staging
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con el código tipado de variable sin valor (RF-BRA-45) que nombra `ref`
- **Y** no se crea ninguna rama ni worktree

#### Scenario: `integrations.yaml` ilegible con plugin activo falla cerrado
- **DADO** un plugin de work items activo, un `integrations.yaml` ilegible y una plantilla con `{ref}`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con un error tipado con continuación
- **Y** no se crea ninguna rama ni worktree ni se escribe el registro

#### Scenario: `integrations.yaml` ilegible con `{slug}` o `{kind}` sin congelar falla cerrado
- **DADO** un plugin de work items activo, un `integrations.yaml` ilegible, una instantánea sin `kind` ni `ref` y la plantilla `{kind}/{slug}`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con `integrations_links_invalid`
- **Y** no se crea ninguna rama ni worktree ni se escribe el registro

#### Scenario: `integrations.yaml` ilegible no impide usar valores congelados
- **DADO** un plugin de work items activo, un `integrations.yaml` ilegible y una instantánea con `kind` y `ref` congelados para la plantilla `{kind}/{ref}-{slug}`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** la rama se nombra con los valores congelados y no se rechaza

#### Scenario: `{task_ref}` del rol sin Task se rechaza
- **DADO** la plantilla `feature/TASK-{task_ref}` para el rol `backend` y ese rol sin vínculo `kind: task`
- **CUANDO** se intenta resolver el nombre de su rama
- **ENTONCES** se rechaza con el código tipado de variable sin valor que nombra `task_ref` y el rol `backend`

#### Scenario: `{kind}` de `--kind` sin work item
- **DADO** la plantilla `{kind}/{change}` y un cambio sin staging ni vínculo de `change start`
- **CUANDO** se ejecuta `ensure --change x --kind fix`
- **ENTONCES** la rama del cambio es `fix/x`

#### Scenario: `--kind` que contradice el work item se rechaza
- **DADO** la plantilla `{kind}/{ref}-{slug}` y el staging de `change start` del cambio `us-88-alta` con `id` `88` y perfil incremento
- **CUANDO** se ejecuta `ensure --change us-88-alta --kind fix`
- **ENTONCES** se rechaza con `plan_conflict` que nombra el work item `88` y `--kind`, con una continuación que repite la orden sin `--kind`
- **Y** no se crea ninguna rama ni worktree ni se escribe el registro

#### Scenario: `--kind` igual al tipo del work item se acepta
- **DADO** la plantilla `{kind}/{ref}-{slug}` y el staging del cambio `us-88-alta` con `id` `88` y perfil bug
- **CUANDO** se ejecuta `ensure --change us-88-alta --kind fix`
- **ENTONCES** la rama del cambio es `fix/88-alta`
```

## Progreso

- Worktree creado con `scripts/axiom-worktree.ps1 new kind-bug-sin-work-item -Lane odd -Prefix fix`.
- T1 a T4 hechas; spec viva integrada.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr kind-bug-sin-work-item -Lane odd`, checks obligatorios, fusión con merge commit y `done`.
