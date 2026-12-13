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
- [ ] **T3 · H-191** — la existencia de un token se comprueba también tras la reubicación de repositorio; prueba
  con `web-app/src/nuevo`. Ruta: inline.
- [ ] **T4 · H-195** — texto del rechazo `invalid_name` antes de sellar; pruebas. Ruta: inline.
- [ ] **T5 · H-194** — `exceptions.promotions` en el registro, resolución y sellado; prueba de motor; ayuda y
  delta de RF-BRA-29. Ruta: inline.
- [ ] **T6 · Cierre** — `axiom archive integrate --odd estado-y-ramas`, PR, `wait`, merge y `done`.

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
