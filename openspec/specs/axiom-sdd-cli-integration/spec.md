<!-- Especificación Viva generada a partir de '2026-09-16-inc-13-sdd-commands-axiom-cli-integration' -->

# Especificación de Requerimientos: Integración de Comandos SDD en la CLI axiom (INC-13)

## Propósito

Definir de forma exhaustiva los requerimientos y escenarios de prueba para la exposición nativa de los comandos de ciclo de vida SDD bajo la CLI unificada `axiom` y la actualización de los contratos de invocación en los prompts de agentes.

---

## 1. Capacidad: `axiom-sdd-cli-integration`

Exposición de las operaciones de estado, despacho y presupuesto SDD directamente en el ejecutable `axiom`.

### Requirement: Subcomando axiom sdd status (RF-CLI-01)
El binario `axiom` DEBE soportar la invocación `axiom sdd status [change] [flags]` (y su alias `axiom sdd-status`), retornando el informe de estado estructurado de la fase actual con idéntica fidelidad de contrato JSON que el motor v2.

#### Scenario: Consulta de estado mediante axiom sdd status
- **DADO** un repositorio con un cambio SDD activo en `openspec/changes/<change>`
- **CUANDO** el usuario o agente ejecuta `axiom sdd status <change> --json`
- **ENTONCES** la salida estándar emite el JSON del estado del cambio con código de salida `0`
- **Y** los campos `activeChange`, `artifactStatuses` y `nextRecommended` se resuelven correctamente

### Requirement: Subcomando axiom sdd continue (RF-CLI-02)
El binario `axiom` DEBE soportar `axiom sdd continue [change]` para ejecutar el cálculo del despachador y emitir la siguiente acción autorizada del ciclo.

#### Scenario: Enrutamiento mediante axiom sdd continue
- **DADO** un cambio con fase de diseño completada y tareas pendientes
- **CUANDO** se ejecuta `axiom sdd continue <change>`
- **ENTONCES** la salida emite la instrucción correspondiente a la siguiente fase autorizada (`sdd-tasks` o `sdd-apply`)

### Requirement: Subcomando axiom sdd attempt tras la retirada de la gobernanza de presupuesto (RF-CLI-03)
El binario `axiom` NO DEBE soportar las operaciones `acquire` y `settle` del libro mayor de intentos de ejecución bajo `axiom sdd attempt`, siguiendo la retirada de la gobernanza de *attempts* absorbida de upstream (commit `18fa04fb`). El binario `axiom` DEBE conservar sin cambio de comportamiento la operación `axiom sdd attempt grant`, que registra la autoridad de edición por raíz (`--root`) para el cambio activo.

(Previamente: el binario `axiom` DEBÍA soportar las operaciones `acquire` y `settle` del libro mayor de intentos de ejecución, `axiom sdd attempt acquire` y `axiom sdd attempt settle`.)

#### Scenario: acquire y settle dejan de estar disponibles
- **DADO** un cambio en fase `sdd-apply` tras absorber la tanda F4
- **CUANDO** se invoca `axiom sdd attempt acquire --change <cambio> ...` o `axiom sdd attempt settle --token <token> ...`
- **ENTONCES** el binario rechaza la operación como no reconocida
- **Y** no retorna ningún token de sesión ni registra ningún resultado de presupuesto

#### Scenario: grant sigue emitiendo autoridad de edición sin cambios
- **DADO** un cambio activo con raíces de edición pendientes de autorizar
- **CUANDO** se invoca `axiom sdd attempt grant --root <ruta> --change-instance <token> --request-id <id> --actor <actor> --reason <motivo>`
- **ENTONCES** el sistema registra la autoridad de edición para esa raíz
- **Y** el comportamiento de `grant` no cambia respecto al contrato vigente antes de esta absorción

---

## 2. Capacidad: `orchestrator-prompt-call-alignment`

Instrucciones de los agentes configuradas para utilizar la CLI `axiom`.

### Requirement: Referencia exclusiva a la CLI axiom en prompts (RF-CLI-04)
Los prompts de orquestadores, comandos slash y guías de agentes NO DEBEN instruir a ejecutar `gentle-ai`, sino que deben prescribir la sintaxis `axiom sdd ...` (o `axiom sdd-*`).

#### Scenario: Verificación de sintaxis de comandos en sdd-orchestrator-sections.md
- **DADO** la sección `Native SDD Dispatcher Guard` del activo de orquestación
- **CUANDO** se evalúa el comando de inspección prescrito
- **ENTONCES** el comando inicia con `axiom sdd status` (o `axiom sdd-status`)
- **Y** no contiene ninguna mención a `gentle-ai sdd-status`

#### Scenario: Comandos slash de OpenCode apuntando a axiom
- **DADO** el comando `/sdd-status` en OpenCode
- **CUANDO** el agente ejecuta la tarea descrita en el archivo markdown del comando
- **ENTONCES** invoca `axiom sdd status` con su herramienta bash
### Requirement: `blocked(wrong_branch)` en `axiom sdd status` (RF-CLI-05)

Cuando el veredicto de rama (RF-BRA-19 de `change-branch-lifecycle`) para el cambio es `wrong_branch`, `axiom sdd status` DEBE proyectar el estado de aplicación como bloqueado con el motivo tipado `blocked(wrong_branch)`, el segundo motivo tipado junto a `blocked(edit_authority_missing)`. El motivo DEBE nombrar el repositorio, la rama actual y la rama esperada, e incluir la continuación exacta: la orden `axiom branch ensure` con `--cwd`, `--change` y, si procede, `--lane`. En un repositorio con rama de cambio (`monorepo-embedded`) se evalúa en toda fase: en la fase archive la rama esperada es la rama de archivado `<prefijo>/<cambio>-archive` y la continuación exacta es `axiom branch ensure --cwd <ruta> --change <c> --archive`, de modo que estar en la rama del cambio, en la de integración o en una de rol bloquea; en el resto de fases la rama esperada es la del cambio (o una de rol). En un repositorio de código de un `multirepo` solo se evalúa cuando el estado de aplicación evalúa unidades de trabajo que lo tocan (apply); en el repositorio de specs de un `multirepo` exige la rama de integración, también en la fase archive. La evaluación NO consulta si la rama de integración contiene cambios activos (RF-BRA-21 de `change-branch-lifecycle`). NO se proyecta para cambios exentos (RF-KOF-07 de `sdd-lane-kickoff`). Cuando concurren `wrong_branch` y `edit_authority_missing`, `wrong_branch` DEBE proyectarse primero, porque las raíces autorizadas dependen de la rama correcta (supuesto S-9). `axiom sdd continue` DEBE reflejar el mismo bloqueo sin autorizar ninguna fase siguiente. La evaluación DEBE ser de solo lectura y, si git no está disponible o la ruta no es un repositorio git, NO DEBE bloquear y DEBE emitir un aviso. El motivo NO lleva envoltorio de consentimiento: la continuación es una orden que el orquestador ejecuta, no una concesión.

#### Scenario: Status en la rama de integración de un monorepo
- **DADO** un cambio `x` con instantánea en el `kickoff.yaml` y el repositorio del planning home desplegado en `main`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** el estado de aplicación es `blocked` con el motivo `blocked(wrong_branch)`
- **Y** el motivo nombra la rama actual `main`, la esperada `feat/x` y el repositorio
- **Y** incluye la continuación `axiom branch ensure --cwd <ruta absoluta> --change x`

#### Scenario: Status en la rama del cambio no bloquea
- **DADO** el mismo cambio con el repositorio desplegado en `feat/x`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** no se proyecta `blocked(wrong_branch)`

#### Scenario: Se evalúa en toda fase en un monorepo
- **DADO** un cambio en fase `spec` con instantánea y el repositorio desplegado en `main`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** se proyecta `blocked(wrong_branch)`

#### Scenario: En la fase archive solo la rama de archivado es correcta
- **DADO** un monorepo con el cambio `x` fusionado en la fase archive y el repositorio desplegado, por separado, en `feat/x`, en `main` y en una rama ajena `feat/otra`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** en los tres casos se proyecta `blocked(wrong_branch)` con la rama esperada `feat/x-archive`
- **Y** la continuación es `axiom branch ensure --cwd <ruta absoluta> --change x --archive`
- **Y** con el repositorio desplegado en `feat/x-archive` no se proyecta `blocked(wrong_branch)`

#### Scenario: En la fase archive del repositorio de specs de un multirepo se exige la integración
- **DADO** un multirepo en la fase archive con el repositorio de specs desplegado en `feat/x-core`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** se proyecta `blocked(wrong_branch)` con la rama esperada `main` y sin continuación de `--archive`

#### Scenario: Los cambios activos en la rama de integración no bloquean
- **DADO** un cambio `y` fusionado y presente en la rama de integración, y un cambio `x` con instantánea y el repositorio desplegado en `feat/x`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** no se proyecta `blocked(wrong_branch)`

#### Scenario: Un repositorio de código de un multirepo solo se evalúa en apply
- **DADO** un multirepo, un cambio con instantánea y `repo-backend` desplegado en `main`
- **CUANDO** se ejecuta `axiom sdd status x --json` en fase `spec`
- **ENTONCES** no se proyecta `blocked(wrong_branch)`
- **Y** en fase de aplicación con una unidad de trabajo que toca `repo-backend` se proyecta `blocked(wrong_branch)` nombrando `repo-backend`

#### Scenario: Un cambio exento no se bloquea
- **DADO** un cambio con `kickoff.yaml` sin instantánea y el repositorio desplegado en `main`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** no se proyecta `blocked(wrong_branch)`

#### Scenario: `wrong_branch` precede a `edit_authority_missing`
- **DADO** un cambio con instantánea, el repositorio desplegado en `main` y una tarea que toca un repositorio sin autorizar
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** el motivo proyectado es `blocked(wrong_branch)`
- **Y** tras corregir la rama se proyecta `blocked(edit_authority_missing)`

#### Scenario: `axiom sdd continue` refleja el bloqueo
- **DADO** el mismo cambio bloqueado por rama
- **CUANDO** se ejecuta `axiom sdd continue x`
- **ENTONCES** no emite ninguna fase siguiente autorizada
- **Y** reporta `blocked(wrong_branch)` con la misma continuación

#### Scenario: Sin git no se bloquea
- **DADO** un proyecto fuera de un repositorio git
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** no se proyecta `blocked(wrong_branch)`
- **Y** el status incluye un aviso no bloqueante

#### Scenario: El contrato del status solo crece
- **DADO** el status de un cambio sin bloqueo de rama
- **CUANDO** se compara con el de antes de este incremento
- **ENTONCES** ninguna clave existente cambia de nombre, tipo ni valor

### Requirement: Las Raíces Registradas por `ensure` Entran en `allowedEditRoots` (RF-CLI-06)

`actionContext.allowedEditRoots` DEBE incluir, además de `workspaceRoot` y las concesiones por cambio, las raíces absolutas de los repositorios y worktrees que `axiom branch ensure` registró para el cambio (en modo `in_place`, la raíz del propio repositorio). Las rutas de las unidades de trabajo de `tasks.md` y `tasks.<rol>.md` DEBEN resolverse respecto del worktree que corresponde al rol (el de la rama de rol para `tasks.<rol>.md` cuando existe, y el del cambio en otro caso) y reducirse a su raíz git. Un cambio cuyas tareas tocan solo sus propios worktrees NO DEBE quedar en `blocked(edit_authority_missing)`. Una raíz no registrada por `ensure` sigue exigiendo la concesión por cambio (`axiom sdd attempt grant`). Sin registro local para el cambio, el comportamiento DEBE ser el anterior a este incremento.

#### Scenario: Las tareas de un cambio en worktree no exigen autorización
- **DADO** un monorepo con el cambio `x` en un worktree registrado y un `tasks.md` cuyas unidades nombran ficheros del repositorio
- **CUANDO** se consulta `axiom sdd status x --json`
- **ENTONCES** `actionContext.allowedEditRoots` incluye la raíz absoluta del worktree
- **Y** `applyState` no es `blocked(edit_authority_missing)`

#### Scenario: La tarea de un rol se resuelve contra el worktree del rol
- **DADO** un cambio con los roles `core` y `qa` y un `tasks.core.md` cuyas unidades nombran `internal/core/a.go`
- **CUANDO** se consulta el status
- **ENTONCES** la ruta se resuelve contra el worktree de `feat/x-core`
- **Y** `allowedEditRoots` incluye la raíz de ese worktree

#### Scenario: Un repositorio no registrado exige concesión
- **DADO** un multirepo y una unidad de trabajo que toca un repositorio de código que `ensure` no registró para el cambio
- **CUANDO** se consulta el status
- **ENTONCES** se proyecta `blocked(edit_authority_missing)` nombrando ese repositorio
- **Y** el repositorio entra en `allowedEditRoots` solo tras `axiom sdd attempt grant`

#### Scenario: Un repositorio de código registrado por `ensure` entra en las raíces
- **DADO** un multirepo con el cambio `x` y `ensure` ejecutado, que registró el worktree de `repo-backend`
- **CUANDO** se consulta el status
- **ENTONCES** `allowedEditRoots` incluye la raíz del worktree de `repo-backend`

#### Scenario: Sin registro el comportamiento es el anterior
- **DADO** un cambio sin registro local
- **CUANDO** se consulta el status
- **ENTONCES** `allowedEditRoots` es `workspaceRoot` más las concesiones por cambio

---

### Requirement: `status` y `continue` Resuelven los Cambios de los Worktrees Registrados (RF-CLI-07)

`axiom sdd status` y `axiom sdd continue` DEBEN resolver los cambios activos que viven en los worktrees registrados en el registro local de `axiom branch` (RF-BRA-15), de modo que, al ejecutarse desde el checkout principal u otro directorio del proyecto, `axiom sdd status <cambio>` resuelva el cambio en su worktree. En ese caso `workspaceRoot`, `planningHome`, `changeRoot` y `artifactPaths` DEBEN referirse al worktree. Sin nombre de cambio, los candidatos DEBEN incluir los cambios activos de los worktrees registrados con el orden de preferencia vigente. Si un mismo cambio figura en el checkout principal y en un worktree, prevalece el del worktree; si figura en el worktree de la rama del cambio y en el de la rama de archivado, prevalece el de la rama de archivado, porque el cambio ya está fusionado y solo falta archivarlo (RF-BRA-13 de `change-branch-lifecycle`). Una entrada del registro cuyo worktree ya no existe DEBE omitirse con un aviso. Con `--cwd` dentro de un worktree, el cambio se resuelve en su propio árbol (RF-PLH-13 de `planning-home-resolution`).

#### Scenario: Status desde el checkout principal resuelve el worktree
- **DADO** un proyecto cuyo checkout principal solo contiene `archive/` y un cambio `x` activo en un worktree registrado
- **CUANDO** se ejecuta `axiom sdd status x --json --cwd <checkout principal>`
- **ENTONCES** `changeRoot` es `<worktree>/openspec/changes/x`
- **Y** `workspaceRoot` es la raíz del worktree

#### Scenario: Sin nombre de cambio se consideran los worktrees registrados
- **DADO** un proyecto con un único cambio activo `x`, que vive en un worktree registrado
- **CUANDO** se ejecuta `axiom sdd status --json --cwd <checkout principal>`
- **ENTONCES** el cambio activo resuelto es `x`

#### Scenario: El worktree prevalece sobre el checkout principal
- **DADO** un cambio presente en el checkout principal y en un worktree registrado
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el status corresponde al del worktree

#### Scenario: El worktree de la rama de archivado prevalece sobre el de la rama del cambio
- **DADO** el cambio `x` presente en el worktree de `feat/x` y en el de `feat/x-archive`, ambos registrados
- **CUANDO** se ejecuta `axiom sdd status x --json --cwd <checkout principal>`
- **ENTONCES** `changeRoot` es `<worktree de feat/x-archive>/openspec/changes/x`

#### Scenario: Un worktree desaparecido se omite con aviso
- **DADO** una entrada del registro local cuyo worktree no existe
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el status se devuelve sin ese cambio
- **Y** incluye un aviso que nombra la ruta ausente

#### Scenario: `continue` resuelve igual que `status`
- **DADO** el cambio `x` en un worktree registrado
- **CUANDO** se ejecuta `axiom sdd continue x --cwd <checkout principal>`
- **ENTONCES** la siguiente fase autorizada se calcula sobre el cambio del worktree
### Requirement: `axiom sdd status` Proyecta el Carril Efectivo del Proyecto (RF-CLI-08)

`axiom sdd status` DEBE incluir, en el JSON v1 y en el v2 y con o sin cambio seleccionado, un campo opcional `workflow` con el carril efectivo (`lane`: `odd`, `sdd` o `ask`) y su origen (`source`), con los tokens estables en inglés `declared`, `default`, `no_workspace` e `invalid`. El origen `declared` indica que `axiom.yaml` declara `workflow.lane`; `default` que `axiom.yaml` es válido y no lo declara (carril `sdd`); `no_workspace` que no hay `axiom.yaml` (repositorio no gobernado por Axiom); e `invalid` que el bloque `workflow` no es válido. Con `no_workspace` o `invalid` el carril proyectado DEBE ser `ask`, nunca `sdd`: la ausencia de configuración o una configuración inválida NO DEBEN activar SDD automático. El campo DEBE estar presente con `changeName: null` cuando no hay cambio seleccionado, con el mismo criterio que `technicalContext`, y NO DEBE alterar ningún otro campo del contrato ni de las rutas proyectadas. Un consumidor anterior que ignore los campos desconocidos DEBE seguir funcionando. El contrato publicado (`sdd-status-contract.md`) DEBE documentar el campo y la regla de fallo cerrado hacia `ask`.
(Previously: el campo se proyectaba con el mismo criterio que `baseline` y `technicalContext`; la baseline ajena se retira)

#### Scenario: Carril declarado con cambio seleccionado

- **DADO** un `axiom.yaml` con `workflow: {lane: odd}` y un cambio SDD activo
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json` en el formato v2
- **ENTONCES** el JSON contiene `workflow` con `lane: odd` y `source: declared`

#### Scenario: Carril por defecto sin bloque

- **DADO** un `axiom.yaml` válido sin `workflow:`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `workflow` indica `lane: sdd` y `source: default`

#### Scenario: Sin cambio seleccionado el campo sigue presente

- **DADO** un `axiom.yaml` con `workflow: {lane: ask}` y ningún cambio seleccionado
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `changeName` es `null`
- **Y** `workflow` indica `lane: ask` y `source: declared`

#### Scenario: Presente en el formato v1 y en el v2

- **DADO** el mismo proyecto con `workflow: {lane: sdd}`
- **CUANDO** se ejecuta `axiom sdd status --json` en el formato v1 y en el v2
- **ENTONCES** ambos contienen `workflow` con los mismos valores de `lane` y `source`

#### Scenario: Sin `axiom.yaml` el carril proyectado es `ask`

- **DADO** un repositorio sin `axiom.yaml`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `workflow` indica `lane: ask` y `source: no_workspace`

#### Scenario: Bloque inválido proyecta `ask` y su origen

- **DADO** un `axiom.yaml` con `workflow: {lane: agil}`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** `workflow` indica `lane: ask` y `source: invalid`
- **Y** el resto del JSON se proyecta como hasta ahora

#### Scenario: El resto del contrato no cambia

- **DADO** un cambio con `technicalContext` y `governance` proyectados
- **CUANDO** se ejecuta `axiom sdd status --json` antes y después de añadir `workflow` a `axiom.yaml`
- **ENTONCES** los demás campos son idénticos

#### Scenario: El contrato publicado documenta el campo

- **DADO** `sdd-status-contract.md`
- **CUANDO** se inspecciona (prueba de pin)
- **ENTONCES** documenta `workflow`, sus tres valores de `lane`, los cuatro orígenes y que `no_workspace` e `invalid` proyectan `ask`
### Requirement: Subcomando `axiom sdd publish` en el Contrato del Binario (RF-CLI-09)

El binario `axiom` DEBE soportar la invocación `axiom sdd publish --change <nombre> [--cwd <ruta>] [--json]` como subcomando de `axiom sdd`, con el comportamiento de la capacidad `sdd-docs-publication`. La ayuda y la lista de subcomandos de `axiom sdd` DEBEN incluirlo.

#### Scenario: La ayuda de `sdd` lista `publish`

- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd --help`
- **ENTONCES** la salida lista `publish` junto a los subcomandos ya existentes, que siguen listados

#### Scenario: `publish` sin cambio se rechaza con ayuda

- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd publish` sin `--change`
- **ENTONCES** termina con código de salida distinto de cero y un mensaje que nombra `--change`
### Requirement: Preparación del Cambio con Bug sin Delta (con Requisito Existente o sin Impacto en la Spec), Aceptando el Formato Actual (RF-CLI-10)

`axiom sdd status` DEBE considerar cumplido el artefacto de specs del cambio cuando existe al menos una delta de spec, o cuando el cambio está declarado como bug sin delta. Esta ruta está disponible en todo proyecto, sea o no ISO. Un bug sin delta se declara en su `proposal.md` con una sección fija `## Informe de bug`, que es la propia declaración (no hay front matter), y admite dos variantes:

| Variante | Qué declara | Qué más lleva |
|---|---|---|
| Bug con requisito existente | Restaura un requisito que ya existe en la baseline. | `Cubre:` en las tareas con el requisito existente; en ISO se añaden las comprobaciones de RF-ISO-05 de `sdd-iso-evidence`. |
| Bug sin impacto en la spec | No toca ningún requisito. | La sección `## Impacto en la spec` con la marca de abajo; sin delta y sin `Cubre:`; en ISO rige RF-ISO-10 de `sdd-iso-evidence`. |

**Formato de `## Informe de bug`** (contrato fijo): un encabezado de nivel 2 con ese texto exacto y, en su contenido, una línea `Observado:` (comportamiento observado) y una línea `Esperado:` (comportamiento esperado), ambas obligatorias y con texto no vacío tras los dos puntos, y una línea `Referencia:` opcional (referencia externa). Cada línea empieza por su etiqueta y lleva su valor en la misma línea (supuesto visible). Falta de `Observado:` o de `Esperado:`, o valor vacío, deja el informe incompleto: no cuenta como declaración de bug.

**Formato de la marca de impacto** (contrato fijo, que otros carriles reutilizan tal cual): un encabezado de nivel 2 `## Impacto en la spec` cuyo contenido es la línea literal `Sin impacto en la spec` y una línea `Motivo: <una línea>` con texto no vacío. La línea `Sin impacto en la spec` se compara de forma exacta, sensible a mayúsculas y sin más texto en la línea, ignorando solo el espacio en blanco inicial y final (supuesto visible). La marca solo es válida junto a un `## Informe de bug` completo.

**Reglas de evaluación**, por orden de precedencia:

1. **Con delta.** Un cambio con delta se evalúa como cambio normal aunque declare ser un bug o lleve la sección `## Impacto en la spec`: la sección se ignora, sin aviso (supuesto visible).
2. **Sin delta y con la sección `## Impacto en la spec`.** Se evalúa como bug sin impacto en la spec: el artefacto de specs se cumple solo si el `## Informe de bug` está completo y la sección contiene la línea literal y un `Motivo:` no vacío. Si falta el informe, o está incompleto, o falta la línea literal, o falta el motivo o está vacío, el artefacto NO se cumple, el estado proyecta la fase `spec` pendiente y el motivo nombra qué falta (supuesto visible: una declaración incompleta nunca cuenta como declaración).
3. **Sin delta y sin esa sección.** Si hay un `## Informe de bug` completo, se evalúa como bug con requisito existente y el artefacto se cumple; si no hay informe, o está incompleto, el artefacto NO se cumple y el estado proyecta la fase `spec` pendiente, nombrando la línea que falta cuando el informe existe.

Un bug sin delta llega a la fase `archive` sin que la ausencia de delta la bloquee, y su archivado no integra ningún requisito en la baseline porque no hay nada que componer. Un bug cuyo requisito estaba mal especificado o faltaba NO es un bug sin delta: se tramita como cambio normal, con delta. Un cambio en el formato actual (`proposal.md` y delta) DEBE producir el mismo estado que antes de este cambio, sin migración. La proyección es solo aditiva: ninguna clave existente del status v2 cambia de nombre, tipo ni valor.

#### Scenario: El formato actual produce el mismo estado

- **DADO** un cambio con `proposal.md` y una delta de spec
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs se considera cumplido y el estado coincide con el anterior a este cambio

#### Scenario: Un bug con requisito existente queda preparado fuera de ISO

- **DADO** un cambio no ISO con un `## Informe de bug` completo (`Observado:` y `Esperado:`) en su `proposal.md`, sin delta y sin la sección `## Impacto en la spec`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs se considera cumplido sin exigir delta

#### Scenario: La referencia del informe es opcional

- **DADO** un `## Informe de bug` con `Observado:` y `Esperado:` y sin `Referencia:`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el informe se considera completo

#### Scenario: Un informe sin `Esperado:` o con valor vacío está incompleto

- **DADO** un cambio sin delta con `## Informe de bug` que contiene `Observado:` con texto y `Esperado:` vacío (o sin la línea `Esperado:`)
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido y se proyecta la fase `spec` pendiente
- **Y** el motivo nombra la línea `Esperado:`

#### Scenario: Un cambio sin delta y sin declaración de bug no está preparado

- **DADO** un cambio con `proposal.md`, sin delta y sin `## Informe de bug`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido y se proyecta la fase pendiente

#### Scenario: Un cambio con delta que declara ser un bug se trata como cambio normal

- **DADO** un cambio con `## Informe de bug` que además contiene una delta de spec
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se evalúa como un cambio con delta
- **Y** la cobertura `Cubre:` de ISO, si aplica, se calcula sobre los requisitos de esa delta

#### Scenario: Un bug sin impacto en la spec queda preparado en cualquier proyecto

- **DADO** un cambio, ISO o no, con `## Informe de bug` completo y una sección `## Impacto en la spec` con las líneas `Sin impacto en la spec` y `Motivo: el defecto estaba en el script de despliegue`, sin delta y sin `Cubre:`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs se considera cumplido sin exigir delta

#### Scenario: La marca sin `Motivo:` no prepara el cambio

- **DADO** un cambio sin delta con `## Informe de bug` completo y `## Impacto en la spec` que contiene solo `Sin impacto en la spec`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido y se proyecta la fase `spec` pendiente
- **Y** el motivo nombra la línea `Motivo:` que falta

#### Scenario: La marca con motivo vacío no prepara el cambio

- **DADO** la misma declaración con la línea `Motivo:` sin texto
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido
- **Y** el motivo nombra la línea `Motivo:` vacía

#### Scenario: La sección sin la línea literal no prepara el cambio

- **DADO** un cambio sin delta con `## Informe de bug` completo y `## Impacto en la spec` con `Impacto: ninguno` y `Motivo: ninguno`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido
- **Y** el motivo nombra la línea literal `Sin impacto en la spec` que falta

#### Scenario: El texto de la marca debe ser exactamente el literal

- **DADO** una sección `## Impacto en la spec` con `Sin impacto en la spec.` (con punto final) o con `sin impacto en la spec`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** la línea no se reconoce como la marca y el artefacto de specs no se considera cumplido

#### Scenario: `## Impacto en la spec` sin `## Informe de bug` no prepara el cambio

- **DADO** un cambio sin delta con `## Impacto en la spec` válida y sin `## Informe de bug`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el artefacto de specs no se considera cumplido y se proyecta la fase `spec` pendiente
- **Y** el motivo nombra la sección `## Informe de bug` que falta

#### Scenario: La marca junto a una delta se ignora y se evalúa como cambio con delta

- **DADO** un cambio con `## Informe de bug`, `## Impacto en la spec` válida y una delta de spec
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se evalúa como un cambio con delta y el artefacto de specs se considera cumplido por la delta
- **Y** la sección `## Impacto en la spec` no genera ningún motivo

#### Scenario: Un bug sin delta llega al archivado sin integrar nada

- **DADO** un bug sin delta, con requisito existente o sin impacto en la spec, con sus fases completadas y el resto de precondiciones de archivado satisfechas
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json` en la fase `archive`
- **ENTONCES** la ausencia de delta no bloquea el archivado
- **Y** el archivado no modifica ningún documento de la baseline

#### Scenario: El informe del bug va en `proposal.md`

- **DADO** un bug sin delta
- **CUANDO** se inspeccionan los artefactos del cambio
- **ENTONCES** `proposal.md` contiene la sección `## Informe de bug` con el comportamiento observado y el esperado
- **Y** no existe ningún otro artefacto de informe de bug ni front matter que lo declare

#### Scenario: El contrato del status solo crece

- **DADO** el status de un cambio con delta
- **CUANDO** se compara con el de antes de este cambio
- **ENTONCES** ninguna clave existente cambia de nombre, tipo ni valor

---

### Requirement: Motivos de Bloqueo Tipados de ISO, Cobertura, Escenarios y Matriz en `status` (RF-CLI-11)

`axiom sdd status` DEBE proyectar, con un motivo tipado que nombre el elemento afectado y la continuación, los bloqueos de un cambio ISO (sellado con `iso`, RF-KOF-12 de `sdd-lane-kickoff`; la condición ISO y las reglas de proceso se leen de su instantánea y no de `axiom.yaml` en vivo, mientras que el patrón de identificador se lee siempre en vivo de `axiom.yaml`, nunca de la instantánea: RF-RID-01 de `requirement-identifiers`) definidos en `sdd-iso-evidence` y `sdd-archive-lifecycle`: identificador válido según el patrón declarado del proyecto (RF-RID-01 de `requirement-identifiers`; con el patrón por defecto, `REQ-<n>.<m>`) ausente, mal formado, ambiguo o repetido en el nombre de los requisitos de la delta (RF-ISO-03), formulado con el patrón efectivo en su texto legible, cobertura `Cubre:` y `Cubre:` a un requisito inexistente (RF-ISO-04), requisito de un bug con requisito existente inexistente, sin citar o sin escenarios (RF-ISO-05), `Cubre:` en un bug sin impacto en la spec (RF-ISO-10), requisito ADDED o MODIFIED sin escenarios (RF-ARC-09), y matriz de verify ausente, inválida o con filas fallidas en la fase `archive` (RF-ISO-06 a RF-ISO-08 y RF-ARC-10). Fuera de un cambio ISO, ninguna de esas reglas DEBE proyectar ni bloqueo ni aviso. `axiom sdd continue` DEBE reflejar cualquier bloqueo sin autorizar la fase siguiente. Los nuevos motivos son solo aditivos: ninguna clave existente del status v2 cambia, y el orden de precedencia de los motivos existentes (por ejemplo, `wrong_branch` antes de `edit_authority_missing`) se conserva. Cuando concurren varios bloqueos, el status DEBE proyectar todos con su continuación, no solo el primero. Si el patrón de identificador es inaccesible (bloque `sdd:` inválido o configuración ilegible), un cambio ISO NO DEBE evaluarse con un patrón no declarado: la etapa `specs` proyecta el mismo hallazgo que ya lleva el archivado, con el código `iso_declaration_invalid`, en lugar de las reglas de identificador; la etapa `tasks` no se evalúa; y la proyección `iso.matrix` se omite (RF-RID-08 de `requirement-identifiers`). No se crea ningún código de motivo nuevo.
(Previously: la instantánea de `kickoff.yaml` gobernaba todas las reglas; ahora gobierna la condición ISO y el patrón se lee en vivo. El motivo de identificador se formulaba siempre con la forma literal `REQ-<n>.<m>`; ahora se formula con el patrón declarado del proyecto.)

#### Scenario: Un bloqueo ISO nombra el elemento y la continuación

- **DADO** un cambio ISO y un requisito de la delta sin cobertura
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se proyecta el motivo tipado de cobertura nombrando el requisito
- **Y** incluye la continuación (añadir un `Cubre:` en alguna tarea)

#### Scenario: Un requisito sin escenarios se proyecta antes del archivado

- **DADO** un cambio ISO y una delta con un ADDED sin escenarios
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se proyecta el motivo tipado de escenarios nombrando el dominio, la sección y el requisito

#### Scenario: Una matriz inválida bloquea la dependencia `archive`

- **DADO** un cambio ISO en la fase `archive` con una matriz con un escenario sin fila
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** la dependencia `archive` aparece bloqueada con el motivo tipado de matriz que nombra el escenario
- **Y** incluye la continuación (completar la matriz del `verify-report.md`)

#### Scenario: Fuera de ISO la cobertura y la matriz no proyectan nada

- **DADO** un cambio no ISO, requisitos sin `Cubre:` y un `verify-report.md` libre
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** no se proyecta ni bloqueo ni aviso de cobertura o de matriz

#### Scenario: `axiom sdd continue` refleja el bloqueo ISO

- **DADO** un cambio ISO bloqueado por cobertura
- **CUANDO** se ejecuta `axiom sdd continue <cambio>`
- **ENTONCES** no emite ninguna fase siguiente autorizada
- **Y** reporta el mismo motivo tipado

#### Scenario: Varios bloqueos concurrentes se proyectan todos

- **DADO** un cambio ISO con un requisito ADDED sin identificador válido en su nombre y otro requisito sin cobertura
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se proyectan los motivos de identificador y de cobertura, cada uno con su continuación

#### Scenario: Un `Cubre:` junto a la marca de bug sin impacto se proyecta como motivo tipado

- **DADO** un cambio ISO declarado como bug sin impacto en la spec y una tarea con `Cubre: REQ-13.1`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se proyecta el motivo tipado de declaración contradictoria, con el fichero de tareas, el requisito y la continuación

#### Scenario: La precedencia de los motivos existentes se conserva

- **DADO** un cambio ISO bloqueado por `wrong_branch` y por cobertura
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** `wrong_branch` se proyecta con la precedencia que ya tenía
- **Y** el motivo de cobertura se proyecta además

#### Scenario: El contrato del status solo crece

- **DADO** el status de un cambio no ISO
- **CUANDO** se compara con el de antes de este cambio
- **ENTONCES** ninguna clave existente cambia de nombre, tipo ni valor


#### Scenario: Con un patrón declarado, el motivo de identificador nombra ese patrón

- **DADO** un cambio ISO de un proyecto con `sdd: {iso: true, id_pattern: "RF-<DOM>-<NN>"}` y un requisito ADDED llamado `Alta de usuario` (sin identificador)
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se proyecta el motivo tipado de identificador, con la continuación formulada con el patrón `RF-<DOM>-<NN>`
- **Y** no menciona `REQ-<n>.<m>`

#### Scenario: Con el patrón por defecto el motivo de identificador no cambia

- **DADO** un cambio ISO de un proyecto sin declaración de patrón y un requisito ADDED llamado `Cobro con IVA`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el motivo tipado de identificador y su continuación son idénticos byte a byte a los de antes de este cambio

#### Scenario: El patrón se lee en vivo y la regla ISO de la instantánea

- **DADO** un cambio ISO sellado cuya delta nombra `Alta de usuario (RF-USU-01)` con `sdd: {iso: true, id_pattern: "RF-<DOM>-<NN>"}`
- **CUANDO** el proyecto cambia `axiom.yaml` a `sdd: {iso: true, id_pattern: "HU-<NNN>"}` y se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el cambio sigue siendo ISO por su instantánea
- **Y** el nombre se evalúa con `HU-<NNN>`: se proyecta el motivo tipado de identificador ausente nombrando el patrón `HU-<NNN>`

#### Scenario: Con el patrón inaccesible la etapa `specs` lleva `iso_declaration_invalid`

- **DADO** un cambio ISO sellado y un `axiom.yaml` cuyo `sdd.id_pattern` es inválido (`RF-`)
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** la etapa `specs` proyecta el motivo `iso_declaration_invalid`, no el de identificador
- **Y** la etapa `tasks` no se evalúa
- **Y** en la fase `archive` no se proyecta `iso.matrix`

#### Scenario: Un patrón inválido se rechaza en `status` de un cambio no ISO

- **DADO** un cambio no ISO de un proyecto cuyo `sdd.id_pattern` es inválido
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** se reporta el error de carga del patrón de RF-RID-01, sin asumir el patrón por defecto
### Requirement: El Binario No Expone `axiom review*`, `axiom review stop-hook` ni `axiom bench-model-picker` (RF-CLI-12)

El binario `axiom` NO DEBE reconocer el verbo `review` ni ningún subverbo suyo (`start`, `status`, `capture`, `acknowledge`, `abandon`, `invalidate`, `recover`, `mode`, `assess`, `validate`, `stop-hook` y los demás), ni el verbo `bench-model-picker`, ni ofrecer una compatibilidad o una orden vacía (no-op) para ellos. La ayuda general y la de cada verbo NO DEBEN citarlos. Una invocación de `axiom review` o de `axiom review stop-hook` DEBE tratarse como un verbo desconocido: salida distinta de cero, mensaje de uso estándar y ningún efecto en el sistema de ficheros. Los verbos `axiom sdd-attempt grant`, `axiom sdd ...` y `axiom branch ...` NO cambian.

#### Scenario: `axiom review` es un verbo desconocido

- **DADO** el binario `axiom` construido sin etiquetas de compilación especiales
- **CUANDO** se ejecuta `axiom review status`
- **ENTONCES** termina con un código distinto de cero y el mensaje de verbo desconocido
- **Y** no se crea ni se modifica ningún fichero

#### Scenario: `axiom review stop-hook` no existe, ni siquiera como orden vacía

- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom review stop-hook --agent claude-code`
- **ENTONCES** termina con un código distinto de cero como verbo desconocido
- **Y** no emite ninguna salida de éxito ni de «no-op»

#### Scenario: La ayuda no cita los verbos retirados

- **DADO** la salida de `axiom help` y de `axiom --help`
- **CUANDO** se inspecciona
- **ENTONCES** no contiene `review`, `stop-hook` ni `bench-model-picker`
- **Y** sigue listando `sdd`, `branch`, `sdd-attempt` y el resto de verbos vigentes

#### Scenario: El consentimiento de edición SDD permanece

- **DADO** un cambio SDD con `blocked(edit_authority_missing)`
- **CUANDO** se ejecuta `axiom sdd-attempt grant` con su invocación exacta
- **ENTONCES** funciona como antes de la retirada
- **Y** el sobre `axiom.sdd-integration.consent/v1` se valida igual

### Requirement: Resiliencia en Decodificación de Rutas Windows en Salidas JSON de SDD (RF-CLI-13)

Los consumidores y aserciones de la salida JSON de `sdd status` DEBEN decodificar estructuradamente en tipos Go nativos (`StatusV2Projection`) en lugar de hacer matching textual simple de rutas en Windows.
(Trasladado desde REQ-18.3 de `rdd-decoupling-v3-stability`, retirada con RDD (C-01-e).)

#### Scenario: Validación de rutas permitidas bajo Windows

- **DADO** un entorno de ejecución Windows con rutas que contienen separadores de barra invertida (`\`)
- **CUANDO** se valida la salida JSON de `RunSDDStatus`
- **ENTONCES** la validación se realiza mediante `json.Unmarshal`, tolerando el escape de backslashes sin fallos de aserción
### Requirement: `axiom sdd status --json` Proyecta los Requisitos que el Cambio Modifica y Crea (RF-CLI-14)

`axiom sdd status --json` DEBE proyectar un campo aditivo `requirements` con dos listas, `modifies` y `creates`, derivadas de las deltas del cambio:

- `creates`: un elemento por cada requisito ADDED, con su identificador (el definitivo o el provisional, tal como está escrito en la delta) y la capacidad. Una capacidad nueva escrita como especificación completa, sin secciones de delta, cuenta como ADDED.
- `modifies`: un elemento por cada requisito MODIFIED, REMOVED y RENAMED (el nombre antiguo), con el identificador existente que cita y la capacidad.

Cada elemento lleva siempre `capability`, `operation` (`ADDED`, `MODIFIED`, `REMOVED` o `RENAMED`) y `requirement`, el nombre exacto del requisito en la delta (en un RENAMED, el nombre antiguo). Lleva `id` solo cuando ese nombre contiene un identificador válido según el patrón o un provisional, y `provisional: true` cuando es un provisional. Un requisito sin identificador en el nombre (ADDED sin identificador, o MODIFIED, REMOVED o RENAMED por título fuera de ISO) no lleva `id`: se resuelve por el título exacto (RF-ARC-11 de `sdd-archive-lifecycle`), y un título que coincide exactamente con el de la canónica tampoco contiene identificador, de modo que no hay ningún `id` que proyectar; `requirement` lo identifica.

Un elemento NO DEBE aparecer en las dos listas. El campo DEBE omitirse, y solo en estos casos, de modo que la salida es idéntica byte a byte a la anterior:

1. El cambio no tiene deltas legibles en ficheros: sin `specs/`, con deltas sin ninguna sección ADDED, MODIFIED, REMOVED ni RENAMED ni requisitos, o con el almacén de artefactos `engram` o `none`, en el que no hay ficheros de delta.
2. El cambio ya está archivado: su declaración ya está integrada y el mapa guardado la sustituye (RF-RID-14).
3. El patrón de identificadores es inaccesible (bloque `sdd:` inválido o configuración ilegible): la proyección no se evalúa con un patrón no declarado (RF-RID-08 de `requirement-identifiers`). Las listas DEBEN tener un orden determinista (capacidades por nombre y requisitos por aparición en la delta) y un `status` repetido sin cambios en las deltas DEBE producir la misma salida. El campo es una proyección informativa: NO DEBE alterar `nextRecommended`, `dependencies`, los motivos de bloqueo ni ningún campo anterior; no resuelve identificadores inexistentes (eso lo rechaza la integración, RF-RID-11). Con un provisional en `creates` el elemento muestra el provisional, no el número que la integración asignará. Su contrato se documenta en `internal/assets/skills/_shared/sdd-status-contract.md`.

#### Scenario: Un cambio con deltas proyecta `modifies` y `creates`

- **DADO** un cambio con una delta que añade un requisito `(REQ-31.1)` en `facturacion`, modifica `REQ-30.1` en `pagos` y elimina `REQ-30.2` en `pagos`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** `requirements.creates` contiene `REQ-31.1` con la capacidad `facturacion`
- **Y** `requirements.modifies` contiene `REQ-30.1` y `REQ-30.2` con la capacidad `pagos`

#### Scenario: Un RENAMED cuenta como modificación con el identificador existente

- **DADO** una delta con un RENAMED `Cobro (REQ-30.1) → Cobro con IVA (REQ-30.1)`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** `requirements.modifies` contiene `REQ-30.1`
- **Y** `requirements.creates` no lo contiene

#### Scenario: Un ADDED provisional se proyecta con su provisional

- **DADO** una delta con un ADDED `Cobro con IVA («prov-a»)`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** `requirements.creates` contiene `«prov-a»` con su capacidad
- **Y** no contiene ningún número definitivo asignado

#### Scenario: Sin deltas el campo se omite

- **DADO** un cambio sin carpeta `specs/` o con una delta sin ninguna sección de requisitos
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** la salida no contiene el campo `requirements`
- **Y** es idéntica byte a byte a la que producía antes de este cambio

#### Scenario: Un requisito sin identificador se proyecta sin `id`

- **DADO** un cambio no ISO con un ADDED `Cobro con IVA` y un MODIFIED `Cobro`, ambos sin identificador, en la capacidad `pagos`
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** `requirements.creates` contiene un elemento con `requirement` `Cobro con IVA`, la capacidad `pagos`, la operación `ADDED` y sin `id`
- **Y** `requirements.modifies` contiene un elemento con `requirement` `Cobro`, la operación `MODIFIED` y sin `id`

#### Scenario: El campo se omite con el almacén `engram`, con el cambio archivado y con el patrón inaccesible

- **DADO** un cambio con el almacén `engram`, un cambio ya archivado y un cambio de un proyecto con un bloque `sdd:` inválido
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json` sobre cada uno
- **ENTONCES** ninguna salida contiene el campo `requirements`
- **Y** cada una es idéntica byte a byte a la que producía antes de este cambio

#### Scenario: La proyección no altera el resto del estado

- **DADO** el mismo cambio con y sin el campo `requirements`
- **CUANDO** se comparan `nextRecommended`, `dependencies` y los motivos de bloqueo
- **ENTONCES** son idénticos

#### Scenario: La proyección es determinista

- **DADO** un cambio con deltas en varias capacidades
- **CUANDO** se ejecuta `axiom sdd status <cambio> --json` dos veces sin cambiar las deltas
- **ENTONCES** las listas `modifies` y `creates` salen en el mismo orden en ambas salidas

#### Scenario: El contrato documenta el campo

- **DADO** el contrato de status de las skills (`sdd-status-contract.md`)
- **CUANDO** se inspecciona su texto
- **ENTONCES** describe `requirements.modifies` y `requirements.creates`, los campos de cada elemento, cuándo falta `id` y los tres casos de omisión
### Requirement: `sdd status` y `sdd continue` Aceptan `--change` y Proyectan los Candidatos (RF-CLI-15)

`axiom sdd status` y `axiom sdd continue` DEBEN aceptar el cambio como argumento posicional, como `--change <cambio>` o como `--change=<cambio>`, con el mismo efecto, igual que `gate record`, `publish`, `kickoff seal` y `branch ensure`. `--change` sin valor, con un valor vacío o seguido de otra opción DEBE rechazarse con un error que lo diga. Dos selectores con valores distintos DEBEN rechazarse sin resolver nada. Cuando no se indica cambio y hay varios candidatos, `status` NO DEBE elegir ninguno: además de los motivos de `select-change`, con un comando por candidato, el JSON v2 DEBE proyectar el campo aditivo `candidateChanges` con sus nombres. El campo NO DEBE aparecer cuando hay un cambio seleccionado.

#### Scenario: `--change` equivale al posicional

- **DADO** un workspace con el cambio `mi-cambio` activo
- **CUANDO** se ejecuta `axiom sdd status --change mi-cambio --json`
- **ENTONCES** la salida es la misma que con `axiom sdd status mi-cambio --json`

#### Scenario: Dos cambios activos se listan sin elegir

- **DADO** un workspace con los cambios activos `first` y `second`
- **CUANDO** se ejecuta `axiom sdd status --json` sin cambio
- **ENTONCES** `nextRecommended` es `select-change` y `candidateChanges` es `["first", "second"]`

#### Scenario: Selectores contradictorios

- **CUANDO** se ejecuta `axiom sdd status uno --change otro`
- **ENTONCES** el comando falla nombrando los dos selectores y no resuelve el estado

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

