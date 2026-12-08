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
- [ ] **T2 · H-40.** El destino lleva las ramas de código del plan en multirepo; `publish` y el estado de publicación miden sus commits sin subir con la misma regla y se niegan / proyectan `code_unpublished`. En un push correcto, `unpublishedCommits` queda vacío y lo subido va en `push.commits`. Delta de spec RF-PUB-04.
- [ ] **T3 · H-37.** `stop-exits.md` y la descripción del estilo de ejecución mandan tomar el remoto y la rama de `gateQuestion.publication` (o `publication.branch`) del status; golden actualizados.
- [ ] **T4 · Cierre.** `axiom archive integrate --odd sddpublish-multirepo`, comprobación previa y PR.

## Progreso

- 2026-12-08: worktree creado; exploración hecha.

## Verificación en F7

- Publicar un cambio creado desde un work item con `context/` ignorado (H-49).
- Publicar tras `role-apply` con código del rol sin subir: negativa `code_commits_unpublished` y `publication.state: code_unpublished` en el status (H-40).
- Presentación de la parada en multirepo: nombra la integración del repositorio de specs (H-37).

## Candidatos a hallazgo

- (ninguno por ahora)

## Spec viva

(se completa en T2)
