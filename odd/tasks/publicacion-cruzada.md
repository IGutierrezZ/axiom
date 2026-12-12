# ODD: dos cambios con documentos sin subir en la misma rama se publican juntos (S47)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/publicacion-cruzada.md`, en la rama `fix/publicacion-cruzada` (worktree `C:\repos\axiom-wt\publicacion-cruzada\axiom`, creado desde `origin/main` `7916e301a` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/publicacion-cruzada/tasks`, proyecto `axiom`.
> Sesión hija S47 de la ronda 4 de correcciones tras la prueba de migración. Hallazgos: H-164 (corregir, P2) y H-165 (documentar, P3).

Tipo: bug

## Objetivo

Dar salida al bloqueo mutuo de dos cambios cuyos commits de documentos sin subir están mezclados en la misma rama: la negativa `foreign_docs_unpublished` propone repetir `axiom sdd publish` con una bandera que nombra el otro cambio; con ella se suben los dos juntos y la salida lista ambos. Sin la bandera nunca se publica trabajo ajeno. Además, dejar documentado (comentario y prueba) que la conversión de las rutas declaradas en `axiom.yaml` supone el workspaceRoot dentro del repositorio publicado y descarta lo que cae fuera.

## Problema y porqué

- H-164: si la rama tiene commits sin subir del cambio `x` y del cambio `y`, `publish --change x` se niega porque hay documentos de `y`, y `publish --change y` se niega porque hay documentos de `x`. La continuación de cada uno («publica antes el otro») lleva al otro rechazo, y la única salida era subir la rama a mano, que es lo que la guarda quiere evitar.
- H-165: la conversión deriva el workspaceRoot del planning home y lo da por contenido en la raíz git; lo que cae fuera se descarta sin aviso. No es un fallo, pero la suposición no estaba escrita.

## Alcance autorizado

- `internal/sddpublish` (petición, clasificación de lo ajeno, negativa, resultado), `internal/cli/sdd_publish.go` (bandera, ayuda y salida de texto) y sus pruebas.
- `internal/docpaths/docpaths.go` (comentario de H-165) y su prueba.
- Spec viva: RF-PUB-04 de `sdd-docs-publication`.
- `docs/manual-de-inicio.md` (la negativa y la bandera).
- Este documento.
- **No toca:** `internal/techcontext`.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. RED y GREEN se ven en la CI de la PR.
- `Publisher.Run` está en su tope de `.size-baseline.txt` (217 líneas): no puede crecer.
- Un commit por tarea, Conventional Commits, sin atribución de IA. Ningún identificador heredado nuevo (`TestRepositoryLegacyIDResidues`).
- Fixtures sintéticos; nada de KVP25.

## Modo de trabajo

- TDD: activado en espíritu, con RED y GREEN observados en la CI (fuente: reglas comunes de la ronda; ejecutor: `go test` en la CI de la PR). Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.
- Rutas: T1, T2 y T3 en línea (unidades acotadas, sin investigación pendiente).
- Entrega: `single-pr`. Previsión ~400 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `7916e301a`.

- **H-164 sigue.** `foreignTouching` marca como ajeno todo commit sin subir que toca la carpeta de otro cambio (`internal/sddpublish/publish_foreign.go:25-54`, con `docpaths.Set.Foreign` en `internal/docpaths/docpaths.go:178-202`), y `foreignRefusal` niega en cuanto hay documentos de otro cambio (`publish_foreign.go:63-82`), antes de confirmar nada (`internal/sddpublish/publish.go:141-150`). La continuación solo propone publicar antes el otro cambio (`publish_foreign.go:102-112`): con los dos cambios mezclados, cada uno remite al otro y ninguno publica.
  - Además, `codeTouching` cuenta como código una ruta de otro cambio (`internal/sddpublish/publish_code.go:26`): hoy no se alcanza porque el paso 5b niega antes, pero con la bandera los commits del cambio incluido pasarían por ahí y darían `code_commits_unpublished`. Hay que excluir el cambio incluido también allí.
  - Diseño: bandera repetible `--include-change <otro>` en `axiom sdd publish` (`Request.IncludeChanges`). Las rutas del cambio incluido (carpeta y carpeta archivada) dejan de contar como ajenas en el paso 5b y en el paso 8; las de cualquier otro cambio siguen negándose. El commit de este cambio sigue confirmando solo sus documentos: del cambio incluido suben sus commits ya confirmados, no sus documentos sin confirmar. La salida lleva `includedChanges` (cambio y commits subidos) y el texto los lista junto al cambio publicado. Sin la bandera, nada cambia. La bandera no se admite con la publicación acotada de las marcas ni con el propio cambio; un nombre inválido es error de uso.
  - La negativa `foreign_docs_unpublished` propone primero repetir la misma orden con `--include-change` por cada cambio ajeno (conservando `--archive` y `--branch` si se dieron) y, como alternativa, publicar antes cada cambio con su propia orden.
  - ¿Dónde más? El estado de publicación del status (`internal/branch/engine/publication_state.go:122-186`, RF-PUB-11) y la continuación de la publicación desde el panel (`internal/dashboard/service_gates.go:603-609`, `:652-664`) aplican la misma regla y siguen proponiendo solo «publica antes el otro cambio»: fuera de la ficha, candidato C1.
  - Decisión del triaje válida.
- **H-165 sigue, como suposición.** `FromWorkspace` deriva el workspaceRoot relativo a la raíz git como el padre del planning home (`internal/docpaths/docpaths.go:286-322`) y `fromWorkspace` descarta lo absoluto, lo que sale con `..` y la propia raíz (`docpaths.go:324-340`). La configuración se busca en `<workspaceRoot>/axiom.yaml` (`docpaths.go:66`). El planning home es siempre `<workspaceRoot>/openspec` (`internal/workspace/locate.go:48`, `:459-468`), así que la derivación es exacta mientras el workspaceRoot esté dentro de la raíz git; si el repositorio publicado es la propia carpeta `openspec` (planning home en la raíz git), el workspaceRoot real queda fuera y la conversión lo toma como la raíz git. En un multirepo con `axiom.yaml` en la carpeta maestra, un `technical_context` o `sdd.legacy_sources` que apunte a otro repositorio (`../Repo.App/docs`) se descarta sin aviso: no es publicable desde este repositorio. La prueba existente cubre el descarte en un subdirectorio (`internal/docpaths/docpaths_test.go:279-285`); falta la que fija la suposición del multirepo.

## Tareas

- [x] **T1 · H-164.** `--include-change <otro>` (repetible) en `axiom sdd publish`: las rutas del cambio incluido no son ajenas ni código; con él suben juntos los commits de los dos cambios y la salida (`includedChanges` y texto) lista ambos; sin él la negativa no cambia salvo su continuación, que propone repetir la orden con la bandera. Validación: el propio cambio, un nombre inválido o la publicación acotada se rechazan. Pruebas en `sddpublish` (bloqueo mutuo resuelto, un tercer cambio sigue negándose, la continuación propone la bandera, código en un commit del cambio incluido sigue siendo código, validación) y en `cli` (bandera, salida de texto). Delta de RF-PUB-04; ayuda; manual. Evidencia: commit `b3761c5f7`; `TestPublishIncludeChangeUnblocksTwoMixedChanges`, `TestPublishIncludeChangeStillRefusesAChangeItDoesNotName`, `TestPublishIncludedChangeWithCodeIsStillCode`, `TestPublishIncludeChangeRejectsAnInvalidRequest`, `TestSDDPublishTextListsTheIncludedChanges` y los casos de uso de `TestSDDPublishUsageErrorsHaveNoEffects`; RED y GREEN, en la CI. `Publisher.Run` sigue en 217 líneas.
- [x] **T2 · H-165.** Comentario en `FromWorkspace` con la suposición y lo que se descarta, y prueba del caso multirepo (repositorio de specs con el planning home en `openspec/`, rutas que apuntan a otro repositorio, configuración en la raíz). Evidencia: commit `739fdcb78`; `TestFromWorkspaceAssumesTheWorkspaceRootInsideThePublishedRepository`, en la CI.
- [x] **T3 · Cierre.** `axiom archive integrate --odd publicacion-cruzada`, `gofmt -l`, `go vet`, `deadcode-ratchet` y revisión manual de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Evidencia: commit `docs(odd): cierra publicacion-cruzada`; la integración compone RF-PUB-04 en `openspec/specs/sdd-docs-publication/spec.md`; `gofmt -l` y `go vet` limpios, `deadcode-ratchet` sin funciones nuevas inalcanzables; `Publisher.Run` sigue en 217 líneas y ninguna función nueva llega a 150; sin identificadores heredados nuevos.

## Criterios de aceptación

- Con dos cambios con commits de documentos sin subir mezclados en la rama, `publish --change x --include-change y` sube los commits de los dos en un solo push y la salida lista `x` y `y` con sus commits.
- Sin la bandera, `publish --change x` sigue negándose con `foreign_docs_unpublished` y su continuación propone `--include-change y`.
- Un tercer cambio con documentos sin subir que no nombra la bandera sigue negando la publicación.
- Un commit del cambio incluido que toca código sigue dando `code_commits_unpublished`.

## Verificación en F7.4

- Dos cambios con commits de documentos mezclados en `main` de `Kvp.Spec` se publican juntos con `--include-change`, sin push a mano.

## Candidatos a hallazgo

- **C1.** El estado de publicación del status (`publication.state: foreign_unpublished`, RF-PUB-11; `internal/branch/engine/publication_state.go`) y la publicación desde el panel (`foreignContinuation`, `internal/dashboard/service_gates.go:652-664`) siguen proponiendo solo publicar antes cada cambio ajeno: con dos cambios mezclados, el panel remite al mismo bloqueo mutuo y no ofrece la bandera.

## Progreso

- 2026-12-12: worktree creado, exploración hecha, documento creado.
- 2026-12-12: T1 hecha (`--include-change`); `archive integrate --odd publicacion-cruzada --check` compone `sdd-docs-publication`.
- 2026-12-12: T2 hecha (comentario y prueba de la suposición de `FromWorkspace`).
- 2026-12-12: T3 hecha (integración de la spec viva y comprobaciones de entrega).

## Siguiente paso

PR, `wait`, merge y `done`.

## Spec viva

RF-PUB-04 añade `--include-change <otro>`: la negativa `foreign_docs_unpublished` propone repetir la orden con la bandera, y con ella los commits de documentos de los dos cambios suben juntos y la salida los lista (H-164). Sin la bandera, nada ajeno se publica.

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: Negativa Informativa ante Commits de Código sin Subir (RF-PUB-04)

Antes de subir, `publish` DEBE calcular los commits sin subir de la rama contra `refs/remotes/origin/<rama>` local o, si esa referencia no existe, contra la base de integración local (`origin/<integración>` si existe y si no, la rama de integración local), solo con lecturas locales. Si alguno de esos commits modifica una ruta que no pertenece a la lista de rutas de documentación, `publish` DEBE negarse sin subir y sin deshacer el commit de documentación que ya hubiera creado, con el código tipado `code_commits_unpublished`, nombrando los commits y las rutas de código, e incluir la orden de push exacta (`git push origin <rama>:<rama>`) para que la persona decida. La negativa es informativa: NO DEBE considerarse un fallo de la aprobación de una parada ni de ningún otro registro previo.

Los documentos ajenos al cambio no son código ni documentación del cambio: los ficheros de la carpeta de otro cambio (`<p>/changes/<otro>/`), los de la carpeta archivada de otro cambio (`<p>/changes/archive/AAAA-MM-DD-<otro>/`) y la configuración versionada (`axiom.yaml` del workspace). Antes de confirmar nada, si algún commit sin subir de la rama toca documentos de otro cambio, `publish` DEBE negarse con el código tipado `foreign_docs_unpublished`, sin crear ningún commit y sin subir nada, nombrando los commits (también los de la configuración), los cambios ajenos y las rutas; la continuación DEBE proponer repetir la misma orden con `--include-change <otro>` por cada cambio ajeno, conservando `--archive` y `--branch` si se dieron (H-164), y, como alternativa, publicar antes cada cambio ajeno con su propia orden (`axiom sdd publish --change <otro>`); la salida `--json` DEBE llevar esa orden repetida en `details.includeInvocation`; y, si hay commits de la configuración, decir que subirán, con aviso, con la publicación del cambio que ya no tenga delante documentos de otro cambio sin subir. NO DEBE proponer la orden de push de la rama, que subiría lo ajeno saltándose su guarda, ni publicar nunca los documentos de otro cambio que la persona no haya nombrado con `--include-change`. Esta negativa precede a `code_commits_unpublished`. Si los únicos documentos ajenos sin subir son commits de la configuración, el cambio que se publica es el dueño de los documentos más antiguos de la rama (H-152): `publish` NO DEBE negarse por ellos; DEBE subirlos en el mismo push que sus documentos y DEBE avisarlo en su salida con el aviso `config_commits_included` en `warnings` (código, etiqueta, un mensaje que nombra los commits y la ruta de la configuración y una continuación con la orden para revisarlos), en texto y en `--json`. Un commit de la configuración que toca también código sigue contando como código. La publicación acotada de las marcas (RF-PUB-13) NUNCA sube la configuración: se niega con `foreign_docs_unpublished` y su continuación lleva a la publicación ordinaria. La lista de rutas de documentación no cambia, de modo que el estado de publicación del status sigue aplicando la misma regla.

Con `--include-change <otro>` (repetible), la persona decide publicar junto a este cambio los commits de documentos sin subir de `<otro>`, que es la salida cuando dos cambios con commits de documentos sin subir mezclados en la misma rama se niegan el uno al otro (H-164). Las rutas de la carpeta de `<otro>` y de su carpeta archivada NO DEBEN contar como ajenas ni como código: sus commits ya confirmados DEBEN subir en el mismo push que los de este cambio, y la salida DEBE listar cada cambio incluido con los commits suyos que han subido (`includedChanges` en `--json`, con `change` y `commits`, y una línea por cambio en el texto). Los documentos sin confirmar de `<otro>` NO DEBEN confirmarse con este cambio. Un commit que toca además documentos de un cambio que la bandera no nombra sigue siendo ajeno, y uno que toca además código sigue siendo código. `publish` DEBE rechazar con `include_change_rejected`, sin escribir nada, una bandera que nombra el propio cambio o que no es un nombre de cambio, y su combinación con la publicación acotada de las marcas. Sin la bandera, `publish` NUNCA publica trabajo de otro cambio.

En el repositorio de specs de un `multirepo`, `publish` DEBE examinar además cada rama que el plan del cambio da en los repositorios de código y que existe en local: sus commits sin subir son los que no alcanza ninguna referencia remota existente de la propia rama, de la rama de la que sale, de la base del repositorio o de su integración (y, sin ninguna, la integración local). Todos esos commits cuentan como código: con alguno, `publish` DEBE negarse con `code_commits_unpublished` antes de subir, aunque el repositorio de specs no tenga nada que subir, nombrando cada repositorio con su rama y sus commits, e incluir la orden de push de cada rama. Una rama de código sin referencia con la que comparar DEBE dar `unpublished_range_unknown`. El estado de publicación del status DEBE aplicar la misma regla y proyectar `publication.state: code_unpublished` con esos commits y esas órdenes.

Tras un push correcto, la salida `--json` DEBE listar en `push.commits` los commits que subió y NO DEBE listarlos en `unpublishedCommits`, que queda para los commits que siguen sin subir cuando la publicación se niega.
(Previously: la continuación de `foreign_docs_unpublished` solo proponía publicar antes cada cambio ajeno y no existía `--include-change`, de modo que dos cambios con documentos sin subir mezclados en la rama se negaban el uno al otro sin salida; antes, un commit sin subir de `axiom.yaml` siempre hacía negarse a `publish` con `foreign_docs_unpublished`, y su continuación pedía subirlo a mano aunque tuviera debajo documentos de otro cambio)

#### Scenario: Un commit de código sin subir impide el push

- **DADO** la rama `inc/x` con un commit local sin subir que modifica `internal/x.go` y documentación modificada
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** termina con el código `code_commits_unpublished` y código de salida distinto de cero
- **Y** nombra el commit y `internal/x.go` e incluye la orden `git push origin inc/x:inc/x`
- **Y** `origin` no recibe ningún commit

#### Scenario: El commit de documentación creado se conserva

- **DADO** el escenario anterior
- **CUANDO** `publish` se niega
- **ENTONCES** el commit de documentación creado en esta ejecución sigue en la rama local
- **Y** el árbol de trabajo no pierde cambios

#### Scenario: Solo commits de documentación sin subir se suben

- **DADO** la rama `inc/x` con dos commits sin subir que solo tocan rutas de documentación
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** ambos commits se suben en el mismo push
- **Y** la salida `--json` los lista en `push.commits` y no lleva `unpublishedCommits`

#### Scenario: Sin referencia remota se compara con la base de integración

- **DADO** una rama `inc/x` nueva, sin `refs/remotes/origin/inc/x`, con un commit de código desde la base de integración
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `code_commits_unpublished`

#### Scenario: Los documentos de otro cambio sin subir no son código

- **DADO** el repositorio de specs de un `multirepo` en `main` con un commit sin subir que solo toca `openspec/changes/y/` y documentación modificada del cambio `x`
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `foreign_docs_unpublished`, nombrando el commit y el cambio `y`, y la continuación incluye `axiom sdd publish --change y` y `axiom sdd publish --change x --include-change y`
- **Y** la continuación no incluye ninguna orden de push de la rama
- **Y** no se crea ningún commit y los documentos de `x` siguen sin confirmar
- **Y** tras publicar `y`, `publish --change x` publica sin que nadie suba `main` a mano

#### Scenario: La configuración sube con el cambio dueño de los documentos más antiguos

- **DADO** la rama `inc/x` con un commit sin subir que solo modifica `axiom.yaml`, documentación modificada de `x` y ningún documento de otro cambio sin subir
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** publica: confirma la documentación de `x` y sube en el mismo push el commit de `axiom.yaml`
- **Y** la salida lleva el aviso `config_commits_included`, que nombra ese commit y `axiom.yaml` y da la orden para revisarlo, en texto y en `--json`

#### Scenario: La configuración sobre documentos de otro cambio sube con ese cambio

- **DADO** el repositorio de specs de un `multirepo` en `main` con un commit sin subir con documentos del cambio `y`, encima un commit sin subir de `axiom.yaml` y documentación modificada del cambio `x`
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `foreign_docs_unpublished`, nombrando los dos commits y el cambio `y`, y la continuación incluye `axiom sdd publish --change y` y dice que la configuración subirá con aviso
- **Y** `publish --change y` sube los dos commits con el aviso `config_commits_included`
- **Y** después `publish --change x` publica sin que nadie suba `main` a mano

#### Scenario: La configuración con código es código

- **DADO** la rama `inc/x` con un commit sin subir que modifica `axiom.yaml` y `main.go`
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `code_commits_unpublished` nombrando `main.go` y no `axiom.yaml`
- **Y** no se sube nada

#### Scenario: El código de un rol sin subir en un multirepo impide publicar

- **DADO** un `multirepo` cuyo rol `backend` tiene en `repo-backend` la rama del cambio con un commit sin subir, y `tasks.backend.md` modificado en el repositorio de specs
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `code_commits_unpublished` nombrando `repo-backend`, la rama y el commit, e incluye su orden de push
- **Y** el repositorio de specs no recibe ningún commit y el commit de documentación se conserva en local
- **Y** `axiom sdd status` proyecta `publication.state: code_unpublished` con el mismo commit

#### Scenario: La rama de un rol que aún no existe no se examina

- **DADO** un `multirepo` cuyo rol `backend` aún no tiene la rama del cambio en `repo-backend`
- **CUANDO** se ejecuta `publish --change x` con documentación modificada
- **ENTONCES** publica los documentos

#### Scenario: El cálculo no usa la red

- **DADO** un observador instalado en el único punto del producto que ejecuta git
- **CUANDO** `publish` calcula los commits sin subir
- **ENTONCES** el observador no registra `fetch`, `pull` ni `ls-remote` antes del push

#### Scenario: Dos cambios mezclados en la rama se publican juntos con `--include-change`

- **DADO** el repositorio de specs de un `multirepo` en `main` con un commit sin subir con documentos del cambio `y` y, encima, uno con documentos del cambio `x`
- **CUANDO** se ejecuta `publish --change x` y después `publish --change y`
- **ENTONCES** los dos se niegan con `foreign_docs_unpublished` y la continuación de cada uno propone repetir la orden con `--include-change` y el otro cambio
- **Y** `origin` no recibe ningún commit
- **CUANDO** se ejecuta `publish --change x --include-change y`
- **ENTONCES** publica: los dos commits suben en el mismo push, sin que nadie suba `main` a mano
- **Y** la salida lista `y` con su commit en `includedChanges`

#### Scenario: `--include-change` no incluye un cambio que no nombra

- **DADO** commits sin subir con documentos de los cambios `y` y `z`
- **CUANDO** se ejecuta `publish --change x --include-change y`
- **ENTONCES** se niega con `foreign_docs_unpublished` nombrando solo `z` y su commit, y la continuación propone `--include-change y --include-change z`
- **Y** no se sube nada

#### Scenario: Un commit del cambio incluido que toca código es código

- **DADO** un commit sin subir que toca `openspec/changes/y/design.md` y `src/a.go`
- **CUANDO** se ejecuta `publish --change x --include-change y`
- **ENTONCES** se niega con `code_commits_unpublished` nombrando solo `src/a.go`

#### Scenario: Una bandera que nombra el propio cambio se rechaza

- **CUANDO** se ejecuta `publish --change x --include-change x`
- **ENTONCES** se niega con `include_change_rejected` y no se confirma ni se sube nada
```
