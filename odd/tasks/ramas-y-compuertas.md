# ramas-y-compuertas

Tipo: bug

## Objetivo

Cerrar los hallazgos de la ronda 4 sobre `axiom branch` y `axiom sdd gate record` (sesión S45): que
`--promotion <repo>=` se acepte antes de sellar (H-167), que `gate record --evidence-kind` se rechace fuera
de `integration` (H-155), que `ensure` muestre las excepciones registradas (H-180), que `ensure --role` y
`gate record` digan lo que entregan a las integraciones (H-168), que `done` cite otros procesos que tengan el
worktree abierto (H-158) y que el bloqueo de `axiom branch guard` explique cómo restaurar o renombrar un
documento ODD cuya rama ya no existe (H-171).

## Problema y porqué

- **H-167 (corregir P3).** Antes de sellar, `ensure --promotion Kvp.Api=branch` se rechaza con `invalid_name`
  porque el nombre se valida contra el plan provisional, que solo tiene el planning home. S34 (H-145) ya lo
  resolvió para `--branch <repo>=`; `--promotion` quedó igual.
- **H-155 (corregir P3).** `gate record --evidence-kind` se acepta y se guarda en compuertas distintas de
  `integration`, donde no tiene efecto.
- **H-180 (mejorar P3).** El primer `ensure --branch <repo>=<rama>` antes de sellar no confirma que registró la
  excepción: `repositories` solo lista el planning home.
- **H-168 (mejorar P3).** `branch ensure --role` y `gate record --gate role-apply` entregan eventos a las
  integraciones (pueden cambiar el estado de la Task) sin decirlo; H-153c solo lo documentó.
- **H-158 (mejorar P3).** Ante «Permission denied» al retirar un worktree, el mensaje de `done` solo cita el
  directorio actual de un proceso, no otros procesos que lo tengan abierto (un indexador como CodeGraph).
- **H-171 (documentar P3).** El bloqueo de `axiom branch guard` sobre `odd/tasks/<feature>.md` de una feature
  cuya rama ya no existe propone `ensure`, que no puede ayudar (`branch_checked_out_elsewhere`).

## Decisiones

Del triaje (`TRIAJE.md` › «Decisiones del usuario (ronda 4)», aceptado en bloque el 2026-12-12), vinculantes:
H-155 y H-167 `corregir` P3; H-158, H-168 y H-180 `mejorar` P3; H-171 `documentar` P3.

De implementación:

- **H-167.** `planWithPromotion` valida `--promotion <repo>=` con `branchRepositoryNames`, el mismo helper que
  `--branch` (H-145). Como el modo de promoción no se registra antes de que exista la rama, un `--promotion`
  para un repositorio que aún no está en el plan avisa de que no tiene efecto todavía y de que hay que repetirlo
  en el `ensure` que sigue al sellado (mismo mecanismo que los demás `--promotion` sin efecto).
- **H-155.** Rechazo de forma en `ValidateGateRecordArgs` (CLI y panel), tras el de `--hand-off`, para no
  cambiar sus mensajes; el texto conserva «no admite `--evidence-kind`», como los de `--hand-off` y
  `--commit-review`.
- **H-180.** `describe` añade al resultado (`ensure` y `status`) el campo `exceptions` con las excepciones del
  registro y una línea de texto «Excepciones registradas: …» que, para un `--branch <repo>=` cuyo repositorio
  aún no está en el plan, dice que entra al sellar.
- **H-168.** RF-GAT-18 fija que el JSON y el stdout de `gate record` no cambian por la integración. Las entregas
  con éxito se nombran en una línea «Integraciones: …» por la salida de error (como los avisos, pero sin el
  prefijo «Aviso:»), en `ensure --role` y en `gate record` (`spec`, `design` y `role-apply`); el panel la
  recibe como aviso de fuente `integration_delivered`. El JSON no cambia.
- **H-158 y H-171.** Solo mensajes y ayuda. H-171 propone la vía de git (`git checkout <commit> -- <ruta>` o
  `git mv`), que la guarda no vigila porque solo intercepta las escrituras del agente.

## Alcance autorizado

`internal/branch/engine/prefs.go`, `ensure_repos.go`, `status.go`, `done.go`, `guard.go`;
`internal/branch/result.go`, `ensure_exception.go`; `internal/kickoff/args.go`;
`internal/cli/sdd_gate_core.go`, `sdd_gate.go`, `integrations_events.go`, `branch.go`, `branch_role.go`,
`branch_guard.go`, `branch_done.go`; sus pruebas; la spec viva `change-branch-lifecycle` (RF-BRA-12, RF-BRA-29,
RF-BRA-34), `sdd-block-review-gates` (RF-GAT-18) y `sdd-archive-lifecycle` (RF-ARC-19).

## Modo TDD

Desactivado por decisión del usuario del 2026-12-10 (Cortex XDR): sin `go test`, `go build` ni `go run` en
local. RED y GREEN se comprueban en la CI de la PR. En local: `gofmt -l`, `go vet` de los paquetes tocados y
`bash scripts/deadcode-ratchet.sh`.

## Exploración

- **H-167, causa en `main` (`37525cf9c`).** `planWithPromotion` (`internal/branch/engine/prefs.go:208-220`)
  compara `request.Repository` con los nombres de `provisional.Repositories`; antes de sellar solo está el
  planning home. `branchRepositoryNames` (`ensure_repos.go:262-278`) ya añade los repositorios de código que
  declaran los roles (H-145). El modo de promoción solo se registra con la rama (`snapshot.go:71`), así que un
  `--promotion` antes de sellar no persiste: `ineffectivePromotions` (`prefs.go:340-362`) solo avisa de los
  repositorios del plan.
- **H-155.** `ValidateGateRecordArgs` (`internal/kickoff/args.go:547-625`) valida la clase y sus banderas, pero
  no la compuerta; `validateHandOffShape` (`args.go:640-652`) y `validateCommitReviewShape`
  (`internal/cli/sdd_gate_commit_review.go:73-91`) ya rechazan `--evidence-kind` en su caso. `RecordGate`
  (`sdd_gate_core.go:145-151`) guarda la evidencia en cualquier compuerta.
- **H-180.** `Engine.Ensure` (`ensure.go:213-219`) guarda `facts.input.Exceptions` en el registro
  (`ensure_registry.go:32`); `describe` (`status.go:130-160`) no las pone en el resultado y `branch.Result`
  (`result.go:37-77`) no tiene campo para ellas.
- **H-168.** `runBranchEnsure` (`internal/cli/branch.go:361-370`) escribe el resultado y después llama a
  `emitEnsureRoleStart` → `dispatchIntegrationEvent` (`integrations_events.go:89-117`), que solo avisa de los
  fallos (`reportDispatch`); `Report.Delivered` (`internal/integrations/dispatcher.go:75`) se descarta.
  `RecordGate` (`sdd_gate_core.go:176`) hace lo mismo con `emitGateIntegrationEvent`. RF-GAT-18 exige que el
  JSON de `gate record` no cambie; las pruebas `TestIntegrationsE2EDoubleReceivesEveryEventWithItsKey` y
  `TestDispatchIntegrationEventDeliversAndStaysSilent` exigen que una entrega correcta no avise.
- **H-158.** `removeFix` (`internal/branch/engine/done.go:462-469`) solo cita el directorio actual de un proceso
  y `worktree prune`; la ayuda de `done` (`internal/cli/branch_done.go:49-51`) dice lo mismo.
- **H-171.** `blockMessage` (`internal/branch/engine/guard.go:160-169`) solo propone `ensure`; el hook de Claude
  Code solo intercepta `Write|Edit|MultiEdit|NotebookEdit` (`internal/components/sdd/inject.go:1835`), así que
  git por la terminal no pasa por la guarda.
- **¿Dónde más pasa?** `--promotion` es la única otra bandera `<repo>=`. `--commit`, `--base-ref` y
  `--evidence` dependen de `--evidence-kind`, así que el nuevo rechazo las cubre. Los demás eventos que despacha
  `dispatchIntegrationEvent` (`archive`, `integrations emit`, `sync`) ya informan de lo entregado por su cuenta
  o no son de la ficha.
- **¿Sigue valiendo el triaje?** Sí.

## Tareas

- [x] **T1 · H-167** — `--promotion <repo>=` antes de sellar con `branchRepositoryNames` y aviso de que se
  aplica tras sellar; prueba de motor; delta de RF-BRA-29. Ruta: inline (unidad < 100 líneas).
- [x] **T2 · H-155** — rechazo de `--evidence-kind` fuera de `integration` en `ValidateGateRecordArgs`; pruebas
  de `kickoff` y de la CLI; delta de RF-ARC-19. Ruta: inline.
- [x] **T3 · H-180** — `exceptions` en el resultado de `ensure` y `status` con su línea de texto; pruebas;
  delta de RF-BRA-12. Ruta: inline.
- [x] **T4 · H-168** — línea «Integraciones: …» de cada entrega con éxito en `ensure --role` y `gate record`;
  ayuda; pruebas; deltas de RF-BRA-34 y RF-GAT-18. Ruta: inline.
- [x] **T5 · H-158 y H-171** — mensajes de `done` y del bloqueo de la guarda, y su ayuda; pruebas. Ruta: inline.
- [x] **T6 · Cierre** — `axiom archive integrate --odd ramas-y-compuertas`, PR, `wait`, merge y `done`.

## Criterios de aceptación

- `ensure --change x --promotion repo-backend=branch` antes de sellar termina bien, avisa de que se aplica tras
  sellar, y `--promotion repo-nope=branch` sigue siendo `invalid_name` sin efectos.
- `gate record --gate spec --evidence-kind attestation --evidence x` se rechaza sin escribir `gates.yaml`.
- `ensure --branch repo-backend=fix/a` antes de sellar devuelve `exceptions.branches` y la línea de texto.
- Una entrega con éxito de `role.start` o `role.apply.approved` sale como «Integraciones: …» por stderr; el
  JSON de ambos verbos no cambia.
- Los mensajes de `done` y de la guarda nombran las salidas nuevas.

## Verificación en F7

- F7.4: `--promotion Kvp.Api=branch` antes de sellar se acepta (con el aviso) y `ensure --branch Kvp.Api=<rama>`
  muestra la excepción.

## Candidatos a hallazgo

- `--promotion <repo>=<modo>` antes del sellado se acepta pero no se registra (el modo solo se registra con
  su rama), a diferencia de `--branch <repo>=`, que pasa a la instantánea del kickoff; hay que repetirlo tras
  sellar. Registrarlo y llevarlo a la instantánea sería una decisión de producto (`prefs.go`, `snapshot.go:71`).
- Los rechazos `invalid_name` de `--branch <repo>=` y `--promotion <repo>=` dicen «los repositorios del plan
  son …» aunque antes del sellado la lista incluye repositorios que aún no están en el plan
  (`internal/branch/branch_exception.go:74`, `promotion_refusal.go:173`).

## Progreso

- 2026-12-12: exploración hecha; documento creado.
- 2026-12-12: T1 `ea35cb229`, T2 `a0ca2f3ef`, T3 `509d8e58b`, T4 `f4471936c`, T5 `31ec22787`; deltas integradas con `axiom archive integrate --odd ramas-y-compuertas` en el commit de cierre. RED/GREEN en la CI de la PR.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Excepciones por Cambio `--prefix`, `--branch` y `--base` (RF-BRA-12)

`ensure` DEBE admitir `--prefix`, `--branch` y `--base` como excepciones por cambio a la política del proyecto. `--prefix` sustituye el prefijo; `--branch` sustituye el nombre completo de la rama del cambio (la rama de seguimiento si hay ramas de rol, y las ramas de rol derivan como `<--branch>-<rol>`) y se aplica a todos los repositorios del plan, que `--repo` PUEDE acotar; `--branch <repo>=<rama>`, repetible y con la gramática de `--promotion` (H-79), sustituye solo el de la rama del cambio del repositorio del plan con ese nombre y gana en él al `--branch` sin cualificar, que solo se admite una vez; un valor con «=» siempre se lee como `<repo>=<rama>`, un repositorio repetido o un valor sin repositorio o sin rama es un error de uso, y un repositorio que no es del plan se rechaza con `invalid_name` sin crear nada. `<repo>` es el nombre base de la ruta que declara `axiom.yaml` (`repo-backend` para `apps/repo-backend`), nunca la ruta. Antes del sellado el plan solo tiene el repositorio del planning home, así que `<repo>` admite además cualquier repositorio de código que declaren los roles en `axiom.yaml`: la excepción queda registrada y pasa a la instantánea del kickoff al sellar (H-145). En un repositorio que tocan dos o más roles, `<rama>` nombra su rama de seguimiento y sus ramas de rol derivan como `<rama>-<rol>`; no hay `--branch` por rol (D-05). `--base` sustituye la base de todos los repositorios del plan. `--kind`, que solo admite `feature` o `fix` (otro valor es un error de uso), fija el valor de `{kind}` de la plantilla (RF-BRA-42) cuando el cambio no tiene work item de origen; con work item manda su tipo y un `--kind` que lo contradice se rechaza con `plan_conflict` (RF-BRA-43). Las excepciones DEBEN registrarse en el registro local y, cuando el cambio se selle, reflejarse en la instantánea del `kickoff.yaml` (RF-KOF-06) para que ejecuciones posteriores y las guardas usen los mismos nombres. `ensure` y `status` DEBEN mostrar las excepciones registradas del cambio: en el JSON, el campo `exceptions` (ausente sin excepciones), y en el texto, la línea `Excepciones registradas:` con las banderas que las piden; un `--branch <repo>=<rama>` cuyo repositorio aún no está en el plan (antes del sellado) DEBE decir que entra al sellar el kickoff, para que el primer `ensure` confirme que se aceptó (H-180). Una invocación posterior cuyas excepciones contradigan las ya materializadas DEBE rechazarse con `plan_conflict`. Con `--archive` (RF-BRA-13) solo se admite `--prefix`, que fija el prefijo de la rama de archivado sin contradecir el del cambio; `--branch`, `--base` y `--kind` se rechazan con `plan_conflict` (supuesto S-16). Sin `--prefix`, la rama de archivado deriva de la rama del cambio registrada como `<rama del cambio>-archive`.
(Previously: antes del sellado, `--branch <repo>=<rama>` solo admitía el repositorio del planning home y rechazaba los de código; `ensure` no mostraba las excepciones registradas)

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

#### Scenario: `ensure` muestra las excepciones registradas

- **DADO** un `multirepo` con el repositorio de código `repo-backend`, declarado por el rol `backend`, y un cambio `x` aún sin sellar
- **CUANDO** se ejecuta `axiom branch ensure --change x --kind fix --branch repo-backend=fix/5978`
- **ENTONCES** el JSON lleva `exceptions` con `kind: fix` y `branches.repo-backend: fix/5978`
- **Y** el texto lleva `Excepciones registradas: --kind fix, --branch repo-backend=fix/5978 (repo-backend entra en el plan al sellar el kickoff)`
- **Y** tras sellar, `status` sigue mostrando las excepciones, ya sin la nota del sellado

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

### Requirement: `ensure`: Base Efectiva, `ask` y `--promotion` (RF-BRA-29)

La base de la rama del cambio de cada repositorio con dos etapas DEBE ser la **base efectiva** del modo resuelto: la rama principal en `branch` y la rama de integración en `release`. La resolución de la base sigue RF-BRA-10 (`origin/<base efectiva>` si existe en local y, si no, la rama local), y un `--base` explícito (RF-BRA-12) la sustituye. Si no existe la base efectiva, ni local ni como referencia remota local, `ensure` DEBE rechazar con `base_not_found` nombrando esa rama. Un repositorio sin dos etapas conserva como base la rama de integración. La rama de archivado (RF-BRA-13) y las ramas de rol (RF-BRA-04) NO cambian de base: la de archivado sale de la rama de integración y las de rol, de su rama de seguimiento.

`ensure` DEBE aceptar el indicador `--promotion <modo>` y `--promotion <repositorio>=<modo>`, este último repetible, donde `<modo>` es `branch` o `release`. La forma sin repositorio se aplica a todos los repositorios del plan con dos etapas; la forma con repositorio, solo al nombrado. `ask` NO es una respuesta válida de `--promotion`. Un indicador presente pero vacío o un `<modo>` inválido DEBEN rechazarse como uso inválido de la orden sin crear nada. Un `--promotion <repositorio>=<modo>` cuyo `<repositorio>` no nombre ningún repositorio del plan DEBE rechazarse con el código tipado `invalid_name`, sin crear nada, nombrando el repositorio pedido y la lista de nombres válidos del plan. `<repositorio>` admite los mismos nombres que `--branch <repo>=<rama>` (RF-BRA-12): antes del sellado, en el carril SDD, también cualquier repositorio de código que declaren los roles en `axiom.yaml` (H-167). Como el modo solo se registra con la rama del repositorio, ese `--promotion` NO tiene efecto todavía y `ensure` DEBE avisarlo sin bloquear, diciendo que se repita en el `ensure` que sigue al sellado. Un `--promotion` que alcance un repositorio sin dos etapas NO tiene efecto y DEBE avisar sin bloquear. Dos indicadores con valores distintos para el mismo repositorio DEBEN rechazarse como uso inválido.
(Previously: antes del sellado, `--promotion <repositorio>=<modo>` solo admitía el repositorio del planning home y rechazaba los de código con `invalid_name`)

Cuando el modo de un repositorio con dos etapas resuelva a `ask` sin respuesta, `ensure` DEBE devolver el resultado tipado `decision_required`, sin crear nada ni interactuar, con el mismo esquema y mecanismo que el de RF-BRA-08: una pregunta, las respuestas `branch` y `release`, cada una con su etiqueta y su efecto en castellano y la invocación exacta que repite la orden con la respuesta. La pregunta DEBE ser de **un repositorio por llamada**, en el orden del plan, nombrando el repositorio en el detalle del resultado; con varios repositorios pendientes las preguntas son secuenciales. Cada invocación propuesta DEBE conservar las respuestas ya dadas en la orden (`--mode`, `--prefix`, `--branch`, `--base`, `--repo` y los `--promotion` previos). Cuando también falta el modo de trabajo (RF-BRA-08), esa pregunta va primero y las de promoción después. La respuesta DEBE registrarse por cambio y repositorio en el registro local (RF-BRA-15) y las ejecuciones posteriores del cambio, incluida la de `--archive`, DEBEN reutilizarla sin volver a preguntar.

Un modo pedido (por `--promotion`) distinto del registrado, o distinto del copiado en la instantánea cuando no hay registro, DEBE rechazarse con `plan_conflict`, sin crear nada y sin rebasar ni mover la rama: la rama ya sale de una base concreta. Un modo pedido igual al registrado es un no-op. Con la rama ya creada y sin registro ni instantánea, el modo pedido se acepta como declaración, se registra y NO mueve la rama.

#### Scenario: En modo `branch` la rama sale de la rama principal
- **DADO** un repositorio con `git.main_branch: master`, `git.integration_branch: develop`, `git.promotion: branch` y las referencias locales `origin/master` y `origin/develop`
- **CUANDO** se ejecuta `ensure --change x --json`
- **ENTONCES** la rama `feat/x` se crea desde `origin/master`
- **Y** `base.ref` es `origin/master`
- **Y** el destino propuesto del PR de `feat/x` es `develop`

#### Scenario: En modo `release` la rama sale de la integración
- **DADO** el mismo repositorio con `git.promotion: release`
- **CUANDO** se ejecuta `ensure --change x --json`
- **ENTONCES** la rama `feat/x` se crea desde `origin/develop`
- **Y** `base.ref` es `origin/develop`

#### Scenario: Sin referencia remota la base efectiva es la rama principal local
- **DADO** un repositorio sin remoto, con `master` y `develop` locales y modo `branch`
- **CUANDO** se ejecuta `ensure --change x --json`
- **ENTONCES** `base.ref` es `master` y `base.source` indica la rama local

#### Scenario: Base efectiva inexistente
- **DADO** un repositorio con `develop` pero sin `master` ni `origin/master`, y modo `branch`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con `base_not_found` nombrando `master`
- **Y** no se crea ninguna rama ni worktree

#### Scenario: `--base` prevalece sobre la base efectiva
- **DADO** el repositorio en modo `branch` y la invocación `ensure --change x --base origin/develop`
- **CUANDO** se ejecuta
- **ENTONCES** la rama se crea desde `origin/develop`

#### Scenario: `ask` devuelve `decision_required` con `branch` y `release`
- **DADO** un repositorio con `git.main_branch: master`, `git.integration_branch: develop`, `git.promotion: ask` y sin respuesta registrada
- **CUANDO** se ejecuta `ensure --change x --json`
- **ENTONCES** el estado es `decision_required` y el código de salida es distinto de cero
- **Y** las respuestas ofrecidas son `branch` y `release`, cada una con etiqueta, efecto e invocación
- **Y** el detalle nombra el repositorio
- **Y** no se crea ninguna rama, worktree ni registro

#### Scenario: Repetir con `--promotion` crea la rama en la base correcta
- **DADO** el resultado `decision_required` del escenario anterior
- **CUANDO** se ejecuta `ensure --change x --promotion release`
- **ENTONCES** la rama `feat/x` se crea desde `origin/develop`
- **Y** el modo `release` queda registrado con el origen de respuesta
- **Y** una ejecución posterior de `ensure --change x` sin `--promotion` no vuelve a preguntar

#### Scenario: `--promotion branch` crea la rama desde la rama principal
- **DADO** el mismo repositorio con `ask` sin respuesta
- **CUANDO** se ejecuta `ensure --change x --promotion branch`
- **ENTONCES** la rama `feat/x` se crea desde `origin/master`

#### Scenario: Un modo distinto del registrado se rechaza con `plan_conflict`
- **DADO** un cambio con la rama ya creada y el modo `branch` registrado
- **CUANDO** se ejecuta `ensure --change x --promotion release`
- **ENTONCES** se rechaza con `plan_conflict`
- **Y** la rama no se mueve y el registro no cambia

#### Scenario: El mismo modo que el registrado es un no-op
- **DADO** un cambio con la rama creada y el modo `branch` registrado
- **CUANDO** se ejecuta `ensure --change x --promotion branch`
- **ENTONCES** el resultado es idéntico al de la ejecución anterior (RF-BRA-07)

#### Scenario: Un modo distinto del de la instantánea se rechaza
- **DADO** un cambio sin modo registrado, con la instantánea con el modo `branch`
- **CUANDO** se ejecuta `ensure --change x --promotion release`
- **ENTONCES** se rechaza con `plan_conflict`

#### Scenario: `ask` no es una respuesta válida
- **DADO** un repositorio con dos etapas
- **CUANDO** se ejecuta `ensure --change x --promotion ask`
- **ENTONCES** se rechaza como uso inválido de la orden
- **Y** no se crea ninguna rama ni worktree

#### Scenario: Un `--promotion` vacío se rechaza
- **DADO** un repositorio con dos etapas
- **CUANDO** se ejecuta `ensure --change x --promotion ""`
- **ENTONCES** se rechaza como uso inválido de la orden y no se crea nada

#### Scenario: En multirepo las preguntas son secuenciales y conservan las respuestas
- **DADO** un multirepo con `git.promotion: ask`, los repositorios de código `repo-backend` y `repo-frontend` con roles sellados, el modo de trabajo del hub en `ask` y ninguna respuesta
- **CUANDO** se ejecuta `ensure --change x` y se responde cada pregunta con la invocación propuesta
- **ENTONCES** primero se pregunta por el modo de trabajo y después por `repo-backend` y por `repo-frontend`, una pregunta por llamada
- **Y** la invocación propuesta en cada pregunta repite las respuestas ya dadas
- **Y** tras la última respuesta se crean las ramas de ambos repositorios, cada una en la base de su modo

#### Scenario: `--promotion <repositorio>=<modo>` fija modos distintos por repositorio
- **DADO** un multirepo con dos repositorios de código con dos etapas
- **CUANDO** se ejecuta `ensure --change x --promotion repo-backend=branch --promotion repo-frontend=release`
- **ENTONCES** `repo-backend` sale de su rama principal y `repo-frontend` de su rama de integración

#### Scenario: Un repositorio inexistente en el plan se rechaza
- **DADO** un multirepo sin el repositorio `repo-otro`
- **CUANDO** se ejecuta `ensure --change x --promotion repo-otro=branch`
- **ENTONCES** se rechaza con `invalid_name` nombrando `repo-otro` y listando los nombres válidos del plan
- **Y** no se crea ninguna rama ni worktree

#### Scenario: `--promotion <repositorio>=<modo>` antes del sellado
- **DADO** un multirepo con el repositorio de código `repo-backend`, declarado por el rol `backend` en `axiom.yaml`, y un cambio `x` aún sin sellar
- **CUANDO** se ejecuta `ensure --change x --promotion repo-backend=branch`
- **ENTONCES** la orden termina bien y avisa de que `--promotion repo-backend=branch` no tiene efecto todavía y se repite en el `ensure` que sigue al sellado
- **Y** con `--promotion repo-nope=branch`, que ningún rol declara, se rechaza con `invalid_name` y no se crea nada

#### Scenario: `--promotion` sobre un repositorio de una sola etapa avisa y no actúa
- **DADO** un repositorio sin `git.main_branch`
- **CUANDO** se ejecuta `ensure --change x --promotion release`
- **ENTONCES** la rama sale de la integración como hasta ahora
- **Y** el resultado avisa de que `--promotion` no tiene efecto, sin bloquear

#### Scenario: La rama de archivado y las de rol no cambian de base
- **DADO** un repositorio en modo `branch` con la rama `feat/x` fusionada en la integración
- **CUANDO** se ejecuta `ensure --change x --archive`
- **ENTONCES** `feat/x-archive` sale de la rama de integración, no de la principal

### Requirement: `ensure --role` Listo Emite `role.start` Idempotente (RF-BRA-34)

Tras un `ensure --role <id>` con estado `ready`, el adaptador CLI DEBE despachar el evento `role.start` (RF-INT-06) con la clave de idempotencia exacta `role.start/<cambio>/<rol>` (RF-INT-07). NO DEBE emitir con un estado distinto de `ready`, sin `--role`, ni desde el dashboard (que llama al motor directamente). Un `ensure --role` repetido NO DEBE duplicar la operación mientras está pendiente (deduplicación por plugin y clave); tras una entrega con éxito la operación sale de la cola, así que la repetición vuelve a despachar la misma clave y la idempotencia recae en el plugin (RF-INT-07). La emisión nunca hace fallar el verbo (RF-INT-10). Cada entrega con éxito DEBE nombrarse por stderr en una línea `Integraciones: entregado role.start del rol <rol> al plugin <id> (clave role.start/<cambio>/<rol>)`, que dice además que el plugin puede haber cambiado el estado de la Task del rol; el texto y el JSON de `ensure` NO cambian (H-168).
(Previously: una entrega correcta de `role.start` no se mostraba en ninguna salida)

(Placement: after RF-BRA-33)

#### Scenario: Primera entrada al rol
- **DADO** el doble configurado y el rol `backend` sellado
- **CUANDO** se ejecuta `ensure --change x --role backend`
- **ENTONCES** el doble recibe `role.start` con la clave `role.start/x/backend`
- **Y** stderr lleva la línea `Integraciones: entregado role.start del rol backend al plugin <id> (clave role.start/x/backend)`, y el stdout y el JSON de `ensure` son los de siempre

#### Scenario: `ensure` repetido
- **DADO** `role.start/x/backend` ya entregado
- **CUANDO** se repite `ensure --change x --role backend`
- **ENTONCES** `ensure` no cambia nada (idempotente)
- **Y** el evento se vuelve a despachar con la misma clave `role.start/x/backend`, y el plugin, que es idempotente por clave (entrega al menos una vez, RF-INT-07), no duplica el efecto

#### Scenario: Operación pendiente no se duplica
- **DADO** `role.start/x/backend` pendiente en la outbox por un fallo
- **CUANDO** se repite `ensure --change x --role backend`
- **ENTONCES** la outbox sigue teniendo una sola operación con esa clave

#### Scenario: Sin `--role` no se emite
- **DADO** el doble configurado
- **CUANDO** se ejecuta `ensure --change x` sin `--role`
- **ENTONCES** el doble no recibe ningún evento

#### Scenario: Estado distinto de `ready`
- **DADO** un `ensure --role` que termina en `decision_required`
- **CUANDO** el verbo termina
- **ENTONCES** no se emite ningún evento

#### Scenario: El dashboard no emite
- **DADO** el doble configurado
- **CUANDO** el dashboard da de alta un incremento llamando al motor
- **ENTONCES** el doble no recibe ningún evento
```

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Las Evidencias `attestation` y `deployment` Exigen un Texto y `--commit` Solo Acompaña a `pr_merged` (RF-ARC-19)

`axiom sdd gate record --gate integration --evidence-kind attestation` DEBE exigir `--evidence "<texto>"` no vacío con lo que se comprobó, porque Axiom no puede verificar una atestación y el texto es la única evidencia registrada. `--evidence-kind deployment` DEBE exigir igualmente `--evidence "<entorno o URL>"` no vacío: Axiom tampoco puede verificar un despliegue, y esa aprobación cierra las tareas diferidas (RF-ARC-20). Sin el texto, DEBE rechazar con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. `--commit` solo lo registra la evidencia `pr_merged`: con otra clase, o sin `--evidence-kind`, `gate record` DEBE rechazarlo con un error de uso que nombra `--commit` y `pr_merged` sin escribir `gates.yaml`, en lugar de descartar el commit. `--base-ref` es la rama contra la que se comprueba el commit de `pr_merged` y solo esa clase la registra: con otra clase, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--base-ref` y `pr_merged` sin escribir `gates.yaml`. `--evidence` solo lo registran `deployment` y `attestation`: con `pr_merged`, cuya referencia es el commit, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. El registro de una evidencia que no es `pr_merged` NO DEBE llevar `evidence_base_ref`. `--evidence-kind` solo lo usa la compuerta `integration`: en cualquier otra (`spec`, `design`, `tasks` o `role-apply:<rol>`) `gate record` DEBE rechazarlo con un error de uso que nombra la compuerta y `--evidence-kind`, sin escribir `gates.yaml`, en lugar de guardar una evidencia sin efecto (H-155). El panel aplica la misma validación.
(Previously: `--evidence` con `pr_merged` se aceptaba y se descartaba; `--base-ref` con `deployment` o `attestation` se guardaba en `evidence_base_ref` sin significado; y `--evidence-kind` se aceptaba y se guardaba en compuertas distintas de `integration`)

#### Scenario: Atestación sin texto

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind attestation` sin `--evidence`
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia

#### Scenario: Despliegue sin texto

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind deployment` sin `--evidence` o con un `--evidence` en blanco
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia y las tareas diferidas siguen `pending`

#### Scenario: `--commit` con una evidencia que no lo guarda

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind attestation --evidence "merges locales" --commit abc1234`
- **ENTONCES** se rechaza nombrando `--commit` y `pr_merged`
- **Y** `gates.yaml` no cambia

#### Scenario: `--evidence` con `pr_merged`

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind pr_merged --commit abc1234 --evidence "PR 12"`
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia

#### Scenario: `--base-ref` con una evidencia que no lo guarda

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind deployment --evidence "pre" --base-ref main`
- **ENTONCES** se rechaza nombrando `--base-ref` y `pr_merged`
- **Y** `gates.yaml` no cambia

#### Scenario: `--evidence-kind` fuera de `integration`

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate role-apply:backend --decision approved --evidence-kind attestation --evidence "validado a mano"`
- **ENTONCES** se rechaza nombrando la compuerta `role-apply:backend` y `--evidence-kind`
- **Y** `gates.yaml` no cambia
```

### Capacidad: sdd-block-review-gates

```openspec
## MODIFIED Requirements

### Requirement: Aprobar `spec`, `design` o `role-apply` Emite su Evento de Integración (RF-GAT-17)

`axiom sdd gate record` con `--decision approved` DEBE despachar un evento de integración (RF-INT-06) DESPUÉS de persistir la decisión en `gates.yaml` y antes de cualquier código que pueda devolver error: `spec` emite `gate.spec.approved`, `design` emite `gate.design.approved` y `role-apply:<rol>` emite `role.apply.approved` con el rol extraído del sufijo. El evento DEBE llevar el cambio, el actor registrado (RF-ACT-01) y la clave de idempotencia de RF-INT-07. La emisión NUNCA DEBE hacer fallar el verbo ni cambiar su código de salida ni su salida estándar (RF-INT-10, RF-GAT-18); cada entrega con éxito DEBE nombrarse por stderr en una línea `Integraciones: entregado <evento> [del rol <rol>] al plugin <id> (clave <clave>)` (H-168). Una decisión `rejected` NO DEBE emitir nada.
(Previously: la emisión no cambiaba ninguna salida y una entrega correcta no se mostraba)

(Placement: after RF-GAT-16)

#### Scenario: Aprobar `spec`
- **DADO** el doble configurado y un cambio con kickoff sellado
- **CUANDO** se ejecuta `gate record --gate spec --decision approved`
- **ENTONCES** `gates.yaml` contiene la aprobación
- **Y** el doble recibe `gate.spec.approved` con el actor registrado y su clave de idempotencia

#### Scenario: Aprobar `design`
- **DADO** el doble configurado
- **CUANDO** se aprueba `design`
- **ENTONCES** el doble recibe `gate.design.approved`

#### Scenario: Aprobar `role-apply` de un rol
- **DADO** el doble configurado y el rol `backend` sellado
- **CUANDO** se ejecuta `gate record --gate role-apply:backend --decision approved`
- **ENTONCES** el doble recibe `role.apply.approved` con el rol `backend`
- **Y** stderr lleva la línea `Integraciones: entregado role.apply.approved del rol backend al plugin <id> (clave role.apply.approved/x/backend/…)`

#### Scenario: Rechazar no emite
- **DADO** el doble configurado
- **CUANDO** se ejecuta `gate record --gate spec --decision rejected --reason x`
- **ENTONCES** el doble no recibe ningún evento y no se crea ningún fichero de integración

#### Scenario: El fallo de la integración no rompe la aprobación
- **DADO** el doble configurado para fallar
- **CUANDO** se aprueba `spec`
- **ENTONCES** el verbo termina con código 0 y la salida de siempre
- **Y** la aprobación consta en `gates.yaml` y la operación queda pendiente

#### Scenario: Reaprobar un artefacto cambiado
- **DADO** `spec` aprobada y ya entregada, y después un artefacto modificado
- **CUANDO** se aprueba `spec` de nuevo
- **ENTONCES** el doble recibe un evento con una clave de idempotencia distinta de la primera

### Requirement: `tasks` e `integration` no Emiten y el Contrato `gate-record/v1` no Cambia (RF-GAT-18)

La aprobación de las compuertas `tasks` e `integration` NO DEBE despachar ningún evento. El contrato `axiom.sdd-gate-record/v1` (campos de la salida JSON y de texto) NO DEBE cambiar por la integración: los avisos y las líneas `Integraciones:` de las entregas con éxito (RF-GAT-17) van únicamente a stderr.
(Previously: solo los avisos iban a stderr)

(Placement: after RF-GAT-17)

#### Scenario: `tasks` no emite
- **DADO** el doble configurado
- **CUANDO** se aprueba `tasks`
- **ENTONCES** el doble no recibe ningún evento

#### Scenario: `integration` no emite
- **DADO** el doble configurado
- **CUANDO** se aprueba `integration`
- **ENTONCES** el doble no recibe ningún evento

#### Scenario: Salida JSON idéntica con y sin integración
- **DADO** la misma aprobación ejecutada con y sin plugin configurado
- **CUANDO** se ejecuta con `--json`
- **ENTONCES** el JSON de stdout es idéntico, con el mismo `schema` `axiom.sdd-gate-record/v1`
```
