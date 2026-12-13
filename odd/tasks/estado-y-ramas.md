# estado-y-ramas

Tipo: bug

## Objetivo

Cerrar los hallazgos de la ronda 5 sobre `axiom sdd status` y `axiom branch` (sesión S55): que un directorio
sin extensión con prefijo de repositorio cuente como destino de edición (H-191), que los motivos para la persona
no citen raíces absolutas de la máquina (H-192), que los dos motivos que quedaban en inglés salgan en castellano
(H-193), que `--promotion <repo>=` dado antes de sellar se guarde y llegue a la instantánea (H-194) y que el
rechazo `invalid_name` antes de sellar no diga «los repositorios del plan son…» (H-195).

## Problema y porqué

- **H-191 (corregir P3).** Con las rutas `<repositorio>/...` de H-177 (#522), `pathLikeToken` comprueba la
  existencia del token contra la raíz de planificación, donde `web-app/src/nuevo` no existe: un directorio sin
  extensión que no va en una línea `Files:`/`Edit:`/`Touch:` deja de contar como destino, y la guarda de ramas
  puede no ver el repositorio en esa unidad.
- **H-192 (corregir P3).** El motivo `blocked(edit_authority_missing)`, la nota `note(future_edit_roots)` y los
  motivos de compuerta cerrada citan rutas absolutas de la máquina en el texto para la persona.
- **H-193 (corregir P3).** El motivo del marcador de `sdd continue` y `blocked(edit_authority_missing)` siguen en
  inglés; H-163 y H-181 (#524) tradujeron el resto.
- **H-194 (mejorar P3).** Tras H-167 (#525), `--promotion <repo>=` antes de sellar se acepta pero solo avisa: hay
  que repetirlo tras sellar.
- **H-195 (corregir P3).** Antes de sellar, el rechazo `invalid_name` de `--branch` y `--promotion` dice «los
  repositorios del plan son…», pero la lista incluye repositorios que solo declaran los roles.

## Decisiones

Del triaje (`TRIAJE.md` › «Decisiones del usuario (ronda 5)», aceptado en bloque el 2026-12-13), vinculantes:
H-191, H-192, H-193 y H-195 `corregir` P3; H-194 `mejorar` P3 (guardar `--promotion` en la instantánea).

De implementación:

- **H-192, alcance.** La ficha pide rutas relativas «donde sea texto para la persona». Se relativizan a la
  carpeta maestra (en un multirepo, la que contiene los repositorios y sus worktrees; `workspaceRoot` es ahí el
  repositorio de specs) las raíces que nombran `blocked(edit_authority_missing)` y `note(future_edit_roots)`, el
  origen de H-192 (candidato C2 de S48); una ruta fuera de la maestra sigue absoluta. NO cambian los campos de máquina: `allowedEditRoots` (la spec
  `axiom-sdd-cli-integration` dice que lleva «las raíces absolutas»), las rutas del JSON de `branch ensure`
  (el orquestador las usa como `--cwd`), la `invocation` de `publish` ni el `--cwd <raíz>` de las órdenes que
  los motivos proponen ejecutar, que deben seguir funcionando desde cualquier directorio.
  Confirmado por la coordinadora (2026-12-13): esos campos de máquina siguen absolutos, también el `--cwd` de
  `wrong_branch`; la verificación de F7.5 se ajusta a ello.
- **H-193.** Se conserva el token `blocked(edit_authority_missing)`; se traduce el resto del texto.
- **H-194.** El `--promotion <repo>=<modo>` dado antes de sellar para un repositorio que aún no está en el plan
  se registra en las excepciones del registro local (`exceptions.promotions`), como `--branch <repo>=`; mientras
  no haya modo registrado, la resolución lo usa como modo pedido; y el sellado lo congela en
  `repositories[].promotion` de la instantánea, de modo que el `ensure` posterior lo resuelve con origen
  `snapshot` sin repetirlo. Un `--promotion` distinto tras sellar es `plan_conflict`, como con cualquier modo
  congelado.
- **H-195.** Antes de sellar (con la lista ampliada por los roles) el rechazo dice «los repositorios admitidos
  antes de sellar (los del plan y los que declaran los roles) son…».

## Alcance autorizado

`internal/sddstatus/edit_authority.go`, `status.go`; `internal/branch/branch_exception.go`,
`promotion_refusal.go`, `types.go`, `result.go`; `internal/branch/engine/prefs.go`, `ensure_repos.go`,
`snapshot.go`; `internal/kickoff/gitsnapshot.go` (comentario); `internal/cli/branch.go` (ayuda); sus pruebas;
la spec viva `change-branch-lifecycle` (RF-BRA-29). No toca `internal/dashboard`, `internal/integrations` ni
`internal/cli/integrations_*`.

## Modo TDD

Desactivado por decisión del usuario del 2026-12-10 (Cortex XDR): sin `go test`, `go build`, `go run` ni
`go install` en local. RED y GREEN se comprueban en la CI de la PR. En local: `gofmt -l`, `go vet` de los
paquetes tocados y `bash scripts/deadcode-ratchet.sh`.

## Exploración

- **H-191, causa en `main` (`791010a3b`).** `editTargetTokens` llama a `pathLikeToken(token, base, …)`
  (`internal/sddstatus/edit_authority.go:64-78`), que acepta un token sin extensión solo si va en una línea
  explícita o si `candidatePathExists` lo encuentra bajo `base` (`:256-276`, `:321-335`). La reubicación
  `<repositorio>/...` → directorio del repositorio (`repositoryPrefixRebase`, `task_paths.go:62-81`) se aplica
  después, en `detectUnauthorizedEditRoots` (`edit_authority.go:134-139`), no al comprobar la existencia. Mismo
  patrón: la guarda de ramas (`branch_context.go:132-137`) pasa por el mismo detector, así que la corrección en
  `candidatePathExists` la cubre.
- **H-192.** Raíces absolutas en texto para la persona: `editAuthorityBlockedReason`
  (`edit_authority.go:396-406`), `note(future_edit_roots)` (`:505-520`), `gateClosedReason` e
  `integrationClosedReason` (`gate_opening.go:55`, `:69`). Campos de máquina que se quedan: `allowedEditRoots`
  (spec `axiom-sdd-cli-integration`, RF de raíces registradas: «las raíces absolutas»), el sobre de
  consentimiento (`edit_authority_consent.go:235-246`, sus `--root` se ejecutan), las continuaciones con
  `--cwd <maestra>` de `internal/branch` (decenas, todas ejecutables).
- **H-193.** `status.go:735-738` (marcador de `sdd continue`) y `edit_authority.go:396-406`. Otros textos en
  inglés fuera del alcance: candidatos abajo.
- **H-194.** `ineffectivePromotions` (`internal/branch/engine/prefs.go:339-375`) avisa y no registra; el
  `--branch <repo>=` antes de sellar se guarda en `Exceptions.Branches` del registro (`ensure_repos.go:39-87`,
  `ensure_registry.go:32`) y `Engine.Snapshot` lo copia (`snapshot.go:46-48`); el modo por repositorio solo se
  congela si está registrado (`snapshot.go:71-75`). La resolución (`branch.ResolvePromotion`,
  `promotion.go:207-245`) da prioridad a registro > instantánea > pedido > política.
- **H-195.** `UnknownBranchRepository` (`branch_exception.go:62-78`) y `UnknownPromotionRepository`
  (`promotion_refusal.go:163-176`) reciben la lista de `branchRepositoryNames` (`ensure_repos.go:265-279`), que
  antes del sellado incluye los repositorios de los roles.
- **Las decisiones del triaje siguen siendo válidas** con lo encontrado.

## Tareas

- [x] **T1 · H-193** — motivos del marcador de `sdd continue` y de `edit_authority_missing` (y la nota
  `future_edit_roots`, que comparte frase) en castellano; pruebas que los fijan. Ruta: inline.
- [x] **T2 · H-192** — rutas relativas a la raíz en los motivos para la persona; pruebas. Ruta: inline.
- [x] **T3 · H-191** — la existencia de un token se comprueba también tras la reubicación de repositorio; prueba
  con `web-app/src/nuevo`. Ruta: inline.
- [x] **T4 · H-195** — texto del rechazo `invalid_name` antes de sellar; pruebas. Ruta: inline.
- [x] **T5 · H-194** — `exceptions.promotions` en el registro, resolución y sellado; prueba de motor; ayuda y
  delta de RF-BRA-29. Ruta: inline.
- [x] **T6 · Cierre** — `axiom archive integrate --odd estado-y-ramas`, PR, `wait`, merge y `done`.

## Criterios de aceptación

- `sdd status` con un plan fuera de las raíces autorizadas da un motivo en castellano que conserva el token y nombra
  las raíces relativas a la raíz del workspace; el motivo del marcador de `sdd continue` sale en castellano.
- Con rutas `<repositorio>/...`, `web-app/src/nuevo` (directorio sin extensión cuya carpeta padre existe en el
  repositorio) cuenta como destino de edición.
- El rechazo `invalid_name` antes de sellar dice «los repositorios admitidos antes de sellar»; tras sellar sigue
  diciendo «los repositorios del plan».
- `ensure --promotion repo-b=release` antes de sellar avisa de que queda guardado; la instantánea lleva
  `promotion: release` para `repo-b` con base `develop`, y el `ensure` posterior resuelve `release` con origen
  `snapshot` sin repetir el indicador.

## Verificación en F7

- F7.5: las salidas de F5 no muestran raíces absolutas en los motivos ni motivos en inglés (siguen absolutas, a
  propósito, las rutas del JSON de `ensure`, `allowedEditRoots` y el `--cwd` de las órdenes propuestas); el
  `--promotion` del bug dado antes de sellar se conserva tras sellar.

## Candidatos a hallazgo

- **C1.** Los motivos de compuerta cerrada que devuelve `axiom sdd gate record` (`gateClosedReason` e
  `integrationClosedReason`, `internal/sddstatus/gate_opening.go:55`, `:69`) y los avisos del delta de contexto
  (`design_context_note.go:54`, `workspace_declarations.go:198`) citan rutas absolutas de ficheros del cambio.
  Fuera de lo que reprodujo F7.4; mismo arreglo con `displayPaths` si se quiere.
- **C2.** Quedan en inglés el sobre de consentimiento de `edit_authority_missing` (`Headline`, `Note` y la
  evidencia «… is outside the authorized edit roots», `edit_authority_consent.go:238-278`) y la salida de texto
  de `sdd status` sin cambio elegido («Rerun with an explicit change name…», `status.go:1798-1809`).

## Progreso

- 2026-12-13: exploración hecha; documento creado.
- 2026-12-13: tras rebasar sobre `origin/main` (`5c6de2fcd`): T1 `b7f9839b3`, T2 `4e9b213f8`, T3 `0156e2789`, T4
  `7155dca9d`, T5 `55ebe0510`; T6 integra las deltas con `axiom archive integrate --odd estado-y-ramas`. RED/GREEN
  en la CI de la PR.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: `ensure`: Base Efectiva, `ask` y `--promotion` (RF-BRA-29)

La base de la rama del cambio de cada repositorio con dos etapas DEBE ser la **base efectiva** del modo resuelto: la rama principal en `branch` y la rama de integración en `release`. La resolución de la base sigue RF-BRA-10 (`origin/<base efectiva>` si existe en local y, si no, la rama local), y un `--base` explícito (RF-BRA-12) la sustituye. Si no existe la base efectiva, ni local ni como referencia remota local, `ensure` DEBE rechazar con `base_not_found` nombrando esa rama. Un repositorio sin dos etapas conserva como base la rama de integración. La rama de archivado (RF-BRA-13) y las ramas de rol (RF-BRA-04) NO cambian de base: la de archivado sale de la rama de integración y las de rol, de su rama de seguimiento.

`ensure` DEBE aceptar el indicador `--promotion <modo>` y `--promotion <repositorio>=<modo>`, este último repetible, donde `<modo>` es `branch` o `release`. La forma sin repositorio se aplica a todos los repositorios del plan con dos etapas; la forma con repositorio, solo al nombrado. `ask` NO es una respuesta válida de `--promotion`. Un indicador presente pero vacío o un `<modo>` inválido DEBEN rechazarse como uso inválido de la orden sin crear nada. Un `--promotion <repositorio>=<modo>` cuyo `<repositorio>` no nombre ningún repositorio del plan DEBE rechazarse con el código tipado `invalid_name`, sin crear nada, nombrando el repositorio pedido y la lista de nombres válidos del plan. `<repositorio>` admite los mismos nombres que `--branch <repo>=<rama>` (RF-BRA-12): antes del sellado, en el carril SDD, también cualquier repositorio de código que declaren los roles en `axiom.yaml` (H-167); el rechazo `invalid_name` dice entonces que la lista es la de los repositorios admitidos antes de sellar, no la del plan (H-195). Ese `--promotion` para un repositorio que aún no está en el plan DEBE quedar guardado en las excepciones del registro local (`exceptions.promotions`, RF-BRA-12), `ensure` DEBE avisar sin bloquear de que queda guardado, y el sellado DEBE congelarlo como modo del repositorio en la instantánea (`repositories[].promotion`, RF-KOF-06), de modo que el `ensure` que sigue al sellado lo resuelve con origen `snapshot` sin repetirlo (H-194). Un `--promotion` que alcance un repositorio sin dos etapas NO tiene efecto y DEBE avisar sin bloquear. Dos indicadores con valores distintos para el mismo repositorio DEBEN rechazarse como uso inválido.
(Previously: antes del sellado, `--promotion <repositorio>=<modo>` de un repositorio de código que aún no estaba en el plan solo avisaba de que no tenía efecto todavía y había que repetirlo tras sellar)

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
- **ENTONCES** la orden termina bien, avisa de que `--promotion repo-backend=branch` queda guardado y lo registra en `exceptions.promotions`
- **Y** la instantánea que calcula el sellado con el rol `backend` lleva `promotion: branch` en `repo-backend`, y el `ensure` que sigue al sellado lo resuelve con origen `snapshot` sin repetir el indicador
- **Y** con `--promotion repo-nope=branch`, que ningún rol declara, se rechaza con `invalid_name`, el mensaje habla de los repositorios admitidos antes de sellar y no se crea nada

#### Scenario: `--promotion` sobre un repositorio de una sola etapa avisa y no actúa
- **DADO** un repositorio sin `git.main_branch`
- **CUANDO** se ejecuta `ensure --change x --promotion release`
- **ENTONCES** la rama sale de la integración como hasta ahora
- **Y** el resultado avisa de que `--promotion` no tiene efecto, sin bloquear

#### Scenario: La rama de archivado y las de rol no cambian de base
- **DADO** un repositorio en modo `branch` con la rama `feat/x` fusionada en la integración
- **CUANDO** se ejecuta `ensure --change x --archive`
- **ENTONCES** `feat/x-archive` sale de la rama de integración, no de la principal

---
```

### Capacidad: sdd-lane-kickoff

```openspec
## MODIFIED Requirements

### Requirement: Instantánea de Política Git en `kickoff.yaml`, Escrita una Sola Vez por `seal` (RF-KOF-06)

`axiom sdd kickoff seal` DEBE escribir en `kickoff.yaml`, junto al resto de la configuración sellada y en la misma única escritura, la instantánea de política git del cambio: la rama de integración y el prefijo resueltos, la base (nombre de rama, no SHA) de cada repositorio y los nombres de rama derivados del cambio (rama del cambio, por repositorio con dos o más roles las ramas de rol y, en los repositorios con rama de cambio, la rama de archivado `<prefijo>/<cambio>-archive`), calculados con la política de `axiom.yaml`, las excepciones por cambio de `ensure` (`--prefix`, `--branch`, `--base`) y los roles que se sellan. Cuando la plantilla efectiva de una rama de código procede de `axiom.yaml` (RF-BRA-44 de `change-branch-lifecycle`), la instantánea DEBE guardar además, en un campo aditivo y opcional de esa rama, la plantilla (la política, no el resultado); si la plantilla usa `{task_ref}`, la instantánea NO DEBE escribir el nombre de esa rama, que queda pendiente hasta la entrada del rol, y la rama que lleva `openspec/` y las ramas cuya plantilla no usa `{task_ref}` siguen llevando su nombre resuelto. Sin plantilla, la instantánea es idéntica a la de antes. Los valores `kind` y `ref` de la plantilla se congelan según RF-KOF-26. Siempre que haya dos etapas al sellar (`git.main_branch` declarada y distinta de la rama de integración de algún repositorio del plan, RF-BRA-28 de `change-branch-lifecycle`), la instantánea DEBE guardar además el campo opcional `main_branch` (la rama principal declarada al sellar), que actúa de marcador: distingue un cambio sellado con dos etapas de uno sellado antes de existir esta capacidad. Además, la instantánea DEBE copiar el modo de promoción (`branch` o `release`) de un repositorio solo cuando ese modo ya estaba resuelto en el registro local al sellar (la rama del cambio se creó antes del sellado, como en el monorepo SDD) o cuando lo guardó un `--promotion <repo>=<modo>` dado antes del sellado (`exceptions.promotions` del registro, RF-BRA-29, H-194), y la base de ese repositorio DEBE ser su base efectiva (la rama principal en `branch`, la de integración en `release`). El modo es un campo opcional de cada repositorio: NO DEBE escribirse en los repositorios de una sola etapa ni en los repositorios cuyo modo no estaba resuelto en el registro al sellar (como los repositorios de código de un `multirepo`, cuyas ramas y respuestas nacen en un `ensure` posterior al sellado); su ausencia, con `main_branch` presente en la instantánea, significa que el modo se resuelve al crear la rama, nunca que el repositorio sea de una sola etapa. Sin dos etapas al sellar, la instantánea no contiene `main_branch`. La instantánea contiene entradas de política, nunca resultados: NO DEBE incluir SHAs, rutas absolutas ni rutas de worktree, que son personales o cambian. La instantánea se escribe una sola vez: conserva la semántica de sellado único, en la que gana la primera publicación, y NINGUNA otra orden, incluida `ensure`, DEBE modificarla. Un segundo `seal` desde la rama del cambio NO DEBE reescribir `kickoff.yaml`: DEBE terminar con éxito, devolver el kickoff ya sellado e indicar que no escribió (texto «Kickoff ya estaba sellado»; `wrote: false` en `--json`). Un segundo `seal` desde otra rama DEBE rechazarse con `wrong_branch` (veredicto de RF-BRA-19 de `change-branch-lifecycle`) sin modificar nada. La lectura de `kickoff.yaml` DEBE tolerar su ausencia y un binario anterior DEBE ignorarla sin error, incluidos los campos opcionales `main_branch`, el modo de promoción, la plantilla de rama, `kind` y `ref`.
(Previously: la instantánea solo copiaba el modo de promoción ya resuelto en el registro local; un `--promotion <repo>=` dado antes del sellado no llegaba a ella)
(Previously: la instantánea guardaba solo nombres de rama, sin la plantilla de cada rama de código ni la omisión del nombre de las ramas con `{task_ref}`)

#### Scenario: El sellado escribe la instantánea
- **DADO** un monorepo con `git.integration_branch: main`, `git.branch_prefix: feat` y el rol único `fullstack`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change x ...` desde la rama del cambio
- **ENTONCES** `kickoff.yaml` contiene la integración `main`, el prefijo `feat`, la base `main` del repositorio y los nombres `feat/x` y la rama de archivado `feat/x-archive`
- **Y** no contiene ninguna rama de rol
- **Y** no contiene SHAs ni rutas absolutas
- **Y** no contiene `main_branch` ni modo de promoción

#### Scenario: El sellado en multirepo escribe las ramas de rol y ninguna rama de archivado
- **DADO** un multirepo con `git.integration_branch: main`, `git.branch_prefix: feat` y los roles `core` y `qa` sobre el mismo repositorio de código `repo-backend`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change x ...` desde la rama que corresponde (RF-KOF-08)
- **ENTONCES** `kickoff.yaml` contiene la integración `main`, el prefijo `feat`, la base `main` de `repo-backend` y, para `repo-backend`, los nombres `feat/x`, `feat/x-core` y `feat/x-qa`
- **Y** no contiene rama de archivado para `repo-backend`
- **Y** no contiene SHAs ni rutas absolutas

#### Scenario: La instantánea refleja las excepciones por cambio
- **DADO** un cambio materializado con `ensure --change x --branch inc/x`
- **CUANDO** se sella el cambio
- **ENTONCES** la instantánea nombra la rama del cambio `inc/x`

#### Scenario: La instantánea no se reescribe
- **DADO** un cambio sellado con instantánea
- **CUANDO** se ejecutan de nuevo, desde la rama del cambio, `kickoff seal` con otra configuración y después `axiom branch ensure --change x`
- **ENTONCES** el segundo `seal` termina con éxito, indica «Kickoff ya estaba sellado» y devuelve la configuración del primero
- **Y** `kickoff.yaml` no se modifica en ninguna de las dos órdenes

#### Scenario: Un segundo sellado desde otra rama se rechaza
- **DADO** un cambio sellado con instantánea cuya rama del cambio es `feat/x`
- **CUANDO** se ejecuta de nuevo `kickoff seal` desde `main`
- **ENTONCES** la orden se rechaza con `wrong_branch`, nombrando la rama actual `main` y la esperada `feat/x`
- **Y** `kickoff.yaml` no se modifica

#### Scenario: La lectura tolera la ausencia de instantánea
- **DADO** un `kickoff.yaml` sin instantánea
- **CUANDO** se carga con `ParseKickoff`
- **ENTONCES** la carga tiene éxito y la instantánea queda vacía

#### Scenario: Un binario anterior ignora la instantánea
- **DADO** un `kickoff.yaml` con instantánea
- **CUANDO** lo lee un binario anterior a esta capacidad
- **ENTONCES** carga el resto de la configuración sellada sin error

#### Scenario: El sellado copia el modo de promoción cuando ya estaba resuelto en el registro
- **DADO** un monorepo con `git.main_branch: master`, `git.integration_branch: develop`, el cambio `x` ya preparado por `ensure` con el modo `branch` registrado
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change x ...`
- **ENTONCES** `kickoff.yaml` contiene `main_branch: master`, el modo `branch` del repositorio y su base efectiva `master`
- **Y** la integración sigue siendo `develop`

#### Scenario: El sellado copia el modo `release` con la integración como base
- **DADO** el mismo monorepo con el modo `release` registrado
- **CUANDO** se sella el cambio
- **ENTONCES** la instantánea contiene el modo `release` y la base `develop`

#### Scenario: Sin modo resuelto en el registro al sellar la instantánea guarda solo `main_branch`
- **DADO** un multirepo con `git.main_branch: master` y `git.promotion: ask`, cuyos repositorios de código no tienen modo registrado al sellar
- **CUANDO** se sella el cambio
- **ENTONCES** la instantánea contiene `main_branch: master` y no contiene modo de promoción para esos repositorios
- **Y** `kickoff.yaml` no contiene ninguna pregunta ni respuesta pendiente

#### Scenario: Una sola etapa no escribe `main_branch` ni modo de promoción
- **DADO** un monorepo con `git.integration_branch: develop` y sin `git.main_branch`
- **CUANDO** se sella el cambio
- **ENTONCES** la instantánea no contiene `main_branch` ni modo de promoción

#### Scenario: Multirepo con el registro borrado tras responder después del sellado vuelve a preguntar
- **DADO** un multirepo con `git.main_branch: master` y `git.promotion: ask`, el cambio sellado con `main_branch: master` y sin modo en la instantánea, la respuesta `branch` dada y registrada con un `ensure` posterior al sellado, y el registro local borrado después
- **CUANDO** se ejecuta `axiom branch ensure --change x`
- **ENTONCES** `ensure` devuelve `decision_required` por el modo de promoción del repositorio, porque la instantánea tiene `main_branch`
- **Y** no trata el repositorio como de una sola etapa ni lo resuelve como `legacy`
- **Y** `kickoff.yaml` no se modifica

#### Scenario: `ensure` respeta el modo de la instantánea y no la reescribe
- **DADO** un cambio sellado con la instantánea con el modo `branch` y el registro local borrado
- **CUANDO** se ejecuta `axiom branch ensure --change x`
- **ENTONCES** el modo resuelto es `branch` y se registra con el origen de instantánea
- **Y** `kickoff.yaml` no se modifica

#### Scenario: La instantánea con modo de promoción sigue siendo inmutable
- **DADO** un cambio sellado con la instantánea con el modo `branch`
- **CUANDO** se cambia `git.promotion` a `release` en `axiom.yaml` y se ejecuta de nuevo `kickoff seal` y `ensure`
- **ENTONCES** `kickoff.yaml` conserva el modo `branch` sin modificarse


#### Scenario: La instantánea guarda la plantilla y omite el nombre de la rama con `{task_ref}`
- **DADO** un multirepo con `repositories[].branch_template: "feature/TASK-{task_ref}"` para `repo-frontend`, el rol `frontend` único sobre él y `repo-backend` sin plantilla
- **CUANDO** se sella el cambio `x`
- **ENTONCES** la instantánea guarda para `repo-frontend` la plantilla `feature/TASK-{task_ref}` y no guarda el nombre de su rama
- **Y** guarda para `repo-backend` el nombre `<prefijo>/x`, sin plantilla
- **Y** no contiene SHAs ni rutas absolutas

#### Scenario: La rama con `openspec/` lleva su nombre resuelto aunque tenga plantilla
- **DADO** un monorepo con `git.branch_template: "{prefix}/{ref}-{slug}"`, el prefijo `inc` y el staging con `id` `2525` para el cambio `us-2525-alta-de-usuarios`
- **CUANDO** se sella el cambio
- **ENTONCES** la instantánea contiene el nombre `inc/2525-alta-de-usuarios` y la plantilla de esa rama
- **Y** contiene la rama de archivado `inc/2525-alta-de-usuarios-archive`

#### Scenario: Sin plantilla la instantánea no cambia
- **DADO** un `axiom.yaml` sin `branch_template`
- **CUANDO** se sella el cambio
- **ENTONCES** `kickoff.yaml` es idéntico, byte a byte, al que se escribía antes de esta capacidad

#### Scenario: Un seal con una variable sin valor se rechaza sin sellar
- **DADO** `git.branch_template: "{prefix}/{ref}"` y un cambio sin work item ni staging
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change x ...`
- **ENTONCES** se rechaza con el código tipado de variable sin valor que nombra `ref`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: Un seal con una rama compartida con `{role}` se rechaza sin sellar
- **DADO** un repositorio compartido por los roles `core` y `qa` con `git.branch_template: "{prefix}/{role}/{change}"` como plantilla de seguimiento
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change x ...`
- **ENTONCES** se rechaza con `branch_template_not_applicable` (motivo `shared_branch`) que nombra `repositories[].branch_template`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: Cambiar la plantilla después del sellado no modifica la instantánea
- **DADO** un cambio sellado con la plantilla `feature/TASK-{task_ref}` en la instantánea
- **CUANDO** se cambia la plantilla en `axiom.yaml` y se ejecuta `ensure --change x --role frontend`
- **ENTONCES** la rama se nombra con la plantilla de la instantánea
- **Y** `kickoff.yaml` no se modifica
```
