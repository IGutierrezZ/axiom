# ODD: `sdd publish` en multirepo y con contexto de work item (sddpublish-multirepo)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/sddpublish-multirepo.md`. Espejo Engram: `odd/sddpublish-multirepo/tasks`.
> Rama: `fix/sddpublish-multirepo` · worktree `C:\repos\axiom-wt\sddpublish-multirepo\axiom`.

Tipo: bug

## Objetivo

Cerrar la unidad U2 del plan de correcciones de la prueba KVP25 (sesión S01): H-49, H-40 y H-37. `axiom sdd publish` debe publicar un cambio arrancado desde un work item, negarse cuando el código de un rol de un multirepo sigue sin subir, y la presentación de las paradas debe nombrar el destino real de la publicación.

## Problema y porqué

- **H-49.** `change start` añade `/openspec/changes/*/context/` a `.git/info/exclude`. `publish` deja fuera el estado local con exclusiones de pathspec (`:(top,exclude,glob)<cambio>/context/**`), y git trata esa exclusión como si nombrara la ruta ignorada: `git add` sale con 1 («paths are ignored»). Ningún cambio arrancado desde Azure DevOps se puede publicar.
- **H-40.** En un multirepo, `publish` solo mira el repositorio de specs. Tras `role-apply`, publica `tasks.<rol>.md` con las tareas marcadas aunque los commits del rol sigan solo en local. Además, en un push correcto, `unpublishedCommits` lista el commit recién subido.
- **H-37.** `stop-exits.md` dice que la parada nombra el remoto y la rama, sin decir de dónde salen. El agente improvisó la rama del cambio de código cuando el status proyectaba la integración del repositorio de specs.

## Alcance autorizado

- `internal/sddpublish/` (adaptador git, algoritmo y resultado), `internal/branch/` (destino y estado de la publicación), `internal/branch/engine/` (`PublicationTarget`, `PublicationState`), `internal/sddstatus/publication.go` (proyección `code_unpublished`).
- `internal/assets/generic/stop-exits.md`, `internal/assets/skills/_shared/sdd-orchestrator-sections.md` y los golden que los renderizan.
- Spec viva `sdd-docs-publication`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales, con la prueba que reproduce cada hallazgo escrita y vista fallar (RED) antes de corregir. Ejecutor: `go test` localizado en los paquetes tocados (`-run` en `internal/cli`). La suite entera la pasa la CI. Sin binarios sueltos (Cortex).

## Entrega

`single-pr`: una PR con un commit por tarea. Ruta de cada tarea: inline (unidades acotadas, sin disparador de delegación).

## Exploración

### H-49 · `git add` con exclusión de una ruta ignorada

- Causa confirmada en `main` (c6b9b9d69): `internal/sddpublish/gitport.go:261-280` construye `git add --all -- <raíces literales> <exclusiones>` con las exclusiones de `internal/docpaths/docpaths.go:212-221` (`LocalStateGlobs`: `.*`, `context/**`, `.context-tmp/**`, también de la carpeta archivada).
- Reproducido con git 2.55.0.windows.5 en un repositorio temporal: con `context/` en `.git/info/exclude`, `git add --all -- ':(top,literal)openspec/changes/x' ':(top,exclude,glob)openspec/changes/x/context/**'` sale con 1 y «The following paths are ignored by one of your .gitignore files: openspec/changes/x/context», aunque deja `proposal.md` en el índice. La exclusión `.*`, que no casa con nada ignorado, sale con 0.
- `git ls-files -z --cached --others --exclude-standard -- <raíces> <exclusiones>` con las mismas exclusiones sale con 0 y lista solo lo publicable (también los borrados, que siguen en el índice). `git commit --only -- <raíces> <exclusiones>` sale con 0.
- Corrección elegida (la primera opción del triaje): `Commit` enumera con `ls-files` las rutas que de verdad se publican y las añade como literales; el commit sigue con los mismos pathspecs. No se tolera la salida 1 de `git add` filtrando el mensaje, que dependería del idioma y ocultaría errores reales.
- ¿Dónde más? Otras llamadas `git add` con exclusiones: `grep -rn '"add"' --include=*.go internal` → solo `internal/sddpublish/gitport.go:276` las usa; `internal/sddpublish/only.go` confirma rutas concretas. No hay más casos: el resto de `git add` del producto (`internal/sddpublish/only.go`, motores de rama) no usa pathspecs de exclusión.

### H-40 · Código de los repositorios de rol sin subir

- Causa confirmada: `internal/sddpublish/publish.go:222-253` calcula `UnpublishedCommits` solo sobre `dir`, la raíz git del destino (`target.GitRoot`, el repositorio de specs in situ en multirepo). `internal/branch/engine/publication.go:38-109` (`resolvePublication`) tiene el plan completo (`plan.Repositories`, con las ramas de cada rol en `BranchPlan`), pero el destino solo lleva el repositorio del planning home.
- El estado de publicación del status (`internal/branch/engine/publication_state.go:21-122`) comparte la misma regla (RF-PUB-11, `internal/sddpublish/publication_parity_test.go`): también ignora los repositorios de rol, así que `publication.state` nunca proyecta `code_unpublished` en ese caso.
- `unpublishedCommits` con el sha subido: `internal/sddpublish/result.go:171-174` lo documenta como «los que sube el push o, con `code_commits_unpublished`, los que lo impiden»; en un push correcto queda el sha recién subido (`publish.go:238`), lo que se lee como «sin subir».
- Decisión del triaje vigente: revisar los repositorios de cada rol del plan y negarse con `code_commits_unpublished` (el commit de documentos se conserva en local, como en el monorepo). La lista de lo subido pasa a `push.commits`.

### H-37 · Destino de la publicación en las paradas

- `internal/assets/generic/stop-exits.md:7`: «The stop names that remote and branch», sin fuente. El status proyecta el destino en `gateQuestion.publication.remote`/`.branch` (`internal/sddstatus/governance_handoff.go:111-118`), siempre presente en una parada, y en `publication.branch` cuando hay algo pendiente.
- ¿Dónde más? `internal/assets/skills/_shared/sdd-orchestrator-sections.md:76` (descripción del estilo de ejecución al sellar): «Replace `<branch>` with the real branch from the JSON of `axiom branch ensure`». En multirepo ese JSON lista varios repositorios y ramas, y el agente puede tomar la de código. Mismo patrón; se corrige en la misma tarea.

## Tareas

- [x] **T1 · H-49.** `GitCLI.Commit` añade solo las rutas publicables (enumeradas con `ls-files`), sin exclusiones en `git add`. Prueba con `.git/info/exclude` que ignora `context/`. RED: `TestCommitPublishesAChangeWhoseContextIsIgnored` falló con «paths are ignored»; GREEN junto a `TestPublishChangeWithIgnoredContext` y `TestCommitStillReportsARealAddFailure` (error real de `git add` con `index.lock`). `go test ./internal/sddpublish/` en verde.
- [x] **T2 · H-40.** El destino lleva las ramas de código del plan en multirepo; `publish` y el estado de publicación miden sus commits sin subir con la misma regla y se niegan / proyectan `code_unpublished`. En un push correcto, `unpublishedCommits` queda vacío y lo subido va en `push.commits`. Delta de spec RF-PUB-04. RED: `TestPublishMultirepoRefusesWhileRoleCodeIsUnpublished` devolvía `published`. GREEN con `TestPublicationStateMultirepoSeesUnpublishedRoleCode` (motor), `TestPublicationStateSeesTheRoleCodePublishRefuses` (paridad), `TestPublicationCodeBranchRange` y los casos multirepo de `TestProjectPublication`. `go test` de `internal/branch`, `internal/sddpublish`, `internal/sddstatus`, `internal/cli -run Publish|Gate`, `internal/dashboard -run Gate|Publication|Publish` e `internal/branch/engine -run Publication|Published|HandOff` en verde.
- [x] **T3 · H-37.** `stop-exits.md` y la descripción del estilo de ejecución mandan tomar el remoto y la rama de `gateQuestion.publication` (o `publication.branch`) del status; golden actualizados. Golden regenerados con `go test ./internal/components/ -run Golden -update`; `go test ./internal/components/... ./internal/assets/` en verde. Es una instrucción al modelo: sin prueba RED de comportamiento; la fijan los golden.
- [x] **T4 · Cierre.** `axiom archive integrate --odd sddpublish-multirepo`, comprobación previa y PR. Integrado en `openspec/specs/sdd-docs-publication/spec.md`.

## Progreso

- 2026-12-08: worktree creado; exploración hecha.
- 2026-12-08: T1 `056eae87d`, T2 `90d7c0392`, T3 `14b941daf`; T4 en el commit de cierre.

## Verificación en F7

- Publicar un cambio creado desde un work item con `context/` ignorado (H-49).
- Publicar tras `role-apply` con código del rol sin subir: negativa `code_commits_unpublished` y `publication.state: code_unpublished` en el status (H-40).
- Presentación de la parada en multirepo: nombra la integración del repositorio de specs (H-37).

## Candidatos a hallazgo

- **C1 · `publish --only` en multirepo no mira las ramas de código.** La publicación acotada de `pruebas-estado.yaml` (`internal/sddpublish/only.go:103-160`) solo examina el repositorio de specs. Las marcas de aceptación no dan por hechas tareas de código, así que no se ha tocado; queda por decidir si deben advertir del código del rol sin subir.
- **C2 · La batería completa de `internal/branch/engine` supera los 10 minutos por defecto de `go test`** en un puesto con carga (sesiones paralelas): sale con `panic: test timed out`. La CI no la ve; en local hay que pasar `-timeout` o ejecutarla por partes.

## Spec viva

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: Negativa Informativa ante Commits de Código sin Subir (RF-PUB-04)

Antes de subir, `publish` DEBE calcular los commits sin subir de la rama contra `refs/remotes/origin/<rama>` local o, si esa referencia no existe, contra la base de integración local (`origin/<integración>` si existe y si no, la rama de integración local), solo con lecturas locales. Si alguno de esos commits modifica una ruta que no pertenece a la lista de rutas de documentación, `publish` DEBE negarse sin subir y sin deshacer el commit de documentación que ya hubiera creado, con el código tipado `code_commits_unpublished`, nombrando los commits y las rutas de código, e incluir la orden de push exacta (`git push origin <rama>:<rama>`) para que la persona decida. La negativa es informativa: NO DEBE considerarse un fallo de la aprobación de una parada ni de ningún otro registro previo.

En el repositorio de specs de un `multirepo`, `publish` DEBE examinar además cada rama que el plan del cambio da en los repositorios de código y que existe en local: sus commits sin subir son los que no alcanza ninguna referencia remota existente de la propia rama, de la rama de la que sale, de la base del repositorio o de su integración (y, sin ninguna, la integración local). Todos esos commits cuentan como código: con alguno, `publish` DEBE negarse con `code_commits_unpublished` antes de subir, aunque el repositorio de specs no tenga nada que subir, nombrando cada repositorio con su rama y sus commits, e incluir la orden de push de cada rama. Una rama de código sin referencia con la que comparar DEBE dar `unpublished_range_unknown`. El estado de publicación del status DEBE aplicar la misma regla y proyectar `publication.state: code_unpublished` con esos commits y esas órdenes.

Tras un push correcto, la salida `--json` DEBE listar en `push.commits` los commits que subió y NO DEBE listarlos en `unpublishedCommits`, que queda para los commits que siguen sin subir cuando la publicación se niega.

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
```
