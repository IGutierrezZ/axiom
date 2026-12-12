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
- [ ] **T3 · H-180** — `exceptions` en el resultado de `ensure` y `status` con su línea de texto; pruebas;
  delta de RF-BRA-12. Ruta: inline.
- [ ] **T4 · H-168** — línea «Integraciones: …» de cada entrega con éxito en `ensure --role` y `gate record`;
  ayuda; pruebas; deltas de RF-BRA-34 y RF-GAT-18. Ruta: inline.
- [ ] **T5 · H-158 y H-171** — mensajes de `done` y del bloqueo de la guarda, y su ayuda; pruebas. Ruta: inline.
- [ ] **T6 · Cierre** — `axiom archive integrate --odd ramas-y-compuertas`, PR, `wait`, merge y `done`.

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

(ninguno todavía)

## Progreso

- 2026-12-12: exploración hecha; documento creado.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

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
```

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Las Evidencias `attestation` y `deployment` Exigen un Texto y `--commit` Solo Acompaña a `pr_merged` (RF-ARC-19)

`axiom sdd gate record --gate integration --evidence-kind attestation` DEBE exigir `--evidence "<texto>"` no vacío con lo que se comprobó, porque Axiom no puede verificar una atestación y el texto es la única evidencia registrada. `--evidence-kind deployment` DEBE exigir igualmente `--evidence "<entorno o URL>"` no vacío: Axiom tampoco puede verificar un despliegue, y esa aprobación cierra las tareas diferidas (RF-ARC-20). Sin el texto, DEBE rechazar con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. `--commit` solo lo registra la evidencia `pr_merged`: con otra clase, o sin `--evidence-kind`, `gate record` DEBE rechazarlo con un error de uso que nombra `--commit` y `pr_merged` sin escribir `gates.yaml`, en lugar de descartar el commit. `--base-ref` es la rama contra la que se comprueba el commit de `pr_merged` y solo esa clase la registra: con otra clase, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--base-ref` y `pr_merged` sin escribir `gates.yaml`. `--evidence` solo lo registran `deployment` y `attestation`: con `pr_merged`, cuya referencia es el commit, o sin `--evidence-kind`, DEBE rechazarse con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. El registro de una evidencia que no es `pr_merged` NO DEBE llevar `evidence_base_ref`. `--evidence-kind` solo lo usa la compuerta `integration`: en cualquier otra (`spec`, `design`, `tasks` o `role-apply:<rol>`) `gate record` DEBE rechazarlo con un error de uso que nombra la compuerta y `--evidence-kind`, sin escribir `gates.yaml`, en lugar de guardar una evidencia sin efecto (H-155). El panel aplica la misma validación.
(Previously: `--evidence` con `pr_merged` se aceptaba y se descartaba, y `--base-ref` con `deployment` o `attestation` se guardaba en `evidence_base_ref` sin significado, y `--evidence-kind` se aceptaba y se guardaba en compuertas distintas de `integration`)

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
