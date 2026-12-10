# ODD: `sdd publish` distingue los documentos de otro cambio del código (publish-documentos-ajenos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/publish-documentos-ajenos.md`. Espejo Engram: `odd/publish-documentos-ajenos/tasks`.
> Rama: `fix/publish-documentos-ajenos` · worktree `C:\repos\axiom-wt\publish-documentos-ajenos\axiom` · base `origin/main` `efbc3f6c9`.
> Sesión S17 de la ronda 2 (H-106, H-67). No toca `internal/branch` salvo `publication.go`.

Tipo: bug

## Objetivo

1. **H-106.** Con documentos sin subir de otro cambio (o de `axiom.yaml`) en la rama publicada, `axiom sdd publish` se niega con `code_commits_unpublished` y da como salida `git push origin main:main`, que sube lo ajeno y salta su guarda. Debe clasificarlos como «documento ajeno», negarse con un código propio y nombrar el cambio que falta publicar. Nunca publica lo ajeno ni relaja la guarda.
2. **H-67.** `publish --only` (marcas de pruebas) solo mira el repositorio de specs: debe avisar, sin bloquear, del código del rol sin subir.

## Exploración (en `efbc3f6c9`)

### H-106

- Causa confirmada: `codeTouching` (`internal/sddpublish/publish_code.go:16-36`) marca como código todo commit sin subir con una ruta que `docpaths.Set.Contains` rechaza (`publish_code.go:24`). `Set.Root` (`internal/docpaths/docpaths.go:119-140`) solo reconoce `<p>/changes/<x>/`, la carpeta archivada de `<x>`, `<p>/specs` y las rutas mantenidas: `changes/<otro>/` y `axiom.yaml` caen en «código». La negativa (`internal/sddpublish/publish.go:337-353`) da como continuación `git push origin <rama>:<rama>`.
- Orden: el commit de los documentos (paso 7, `publish.go:194-218`) precede a la comprobación de commits sin subir (paso 8, `publish.go:220-239`). En F7 cada intento de US-6780 dejó un commit propio en `main`; con la clasificación nueva eso provocaría un bloqueo mutuo (el otro cambio vería los documentos de US-6780 como ajenos). Por eso la comprobación de lo ajeno va **antes** del commit: un cambio bloqueado por lo ajeno no deja commits que bloqueen a otros.
- ¿Dónde más pasa esto?
  - `publish --only` (`internal/sddpublish/only.go:113-128`): los commits que tocan algo más que las marcas dan `other_commits_unpublished`, cuya continuación propone `publish --change <este cambio>` o el push de la rama. Con documentos ajenos, ninguna de las dos es correcta: se aplica la misma negativa de lo ajeno.
  - `sdd status` (`internal/branch/engine/publication_state.go:117`) usa el mismo `Set.Contains` y cuenta esos commits como `CodeCommits` (`publication.state: code_unpublished` con la orden de push). Fuera de la superficie de S17 (`internal/branch/engine`): candidato a hallazgo. `Set.Contains` no cambia, así que el status no cambia.
  - Las ramas de código de un multirepo (`publish_code.go:50-87`) cuentan todo commit como código: correcto, no son documentos.
- RED: `TestPublishRefusesForeignChangeDocsWithoutCommitting`, `TestPublishRefusesUnpublishedConfigAsForeign`, `TestOnlyRefusesForeignChangeDocs` y `TestForeign*` de `docpaths` (ver Tareas).
- Decisión del triaje: sigue siendo válida. Se añade, con la misma regla, el orden previo al commit (necesario para que «tras publicarlo, publica» se cumpla en F7.2).

### H-67

- Confirmado: `runOnly` (`internal/sddpublish/only.go:66-177`) no llama a `codeBranchesRefusal`; la negativa H-40 del camino normal (`publish.go:240-247`) no tiene equivalente en el acotado.
- Camino del aviso: `sddpublish.Result` → `cli.MarksPublisher.PublishMarks` (`internal/cli/sdd_publish.go:266-289`) → `marks.MarksPublishResult` (`internal/acceptancetests/marks/publish.go:25`) → `dashboard.MarksPublished` (`internal/dashboard/service_marks.go:127-136`, `:540-545`) → `detalle-pruebas.js:166`, que ya muestra `uncommittedDocs` como avisos.
- ¿Dónde más? El publicador de compuertas usa el camino normal, que ya se niega (H-40). Nada más publica en modo acotado.

## Decisiones

- **`docpaths.Set.Foreign(rel) (change string, ok bool)`**: `<p>/changes/<otro>/…` (otro ≠ el cambio y ≠ `archive`) y `<p>/changes/archive/AAAA-MM-DD-<otro>/…` dan el nombre del otro cambio; `<ws>/axiom.yaml` da `("", true)` (configuración). Lo de `technical_context.reference` nunca es ajeno. `Contains` no cambia: `sdd status` y `publish --only` siguen con la misma lista cerrada.
- **Código `foreign_docs_unpublished`** («documentos de otro cambio sin subir»): se comprueba antes del commit (tras el paso 5) en `publish` y antes del examen de `others` en `publish --only`. Nombra los commits, los cambios ajenos y las rutas; no confirma nada. Continuación: con cambios ajenos, `axiom sdd publish --change <otro>` y repetir; con solo configuración, revisar los commits (`git log <base>..HEAD --stat`) y subirlos la persona tras revisarlos. Nunca da la orden de push de la rama. Precede a `code_commits_unpublished`: lo ajeno se resuelve primero.
- **Aviso H-67**: `Result.Warnings` (`warnings` en el JSON), con el mismo código `code_commits_unpublished`, el mensaje de las ramas de código y su push. Solo en el modo acotado y cuando la publicación no se niega; nunca bloquea. Viaja a `MarksPublishResult.Warnings` y al panel como avisos.

## Alcance autorizado

- `internal/docpaths/docpaths.go` y sus pruebas.
- `internal/sddpublish/{publish.go,publish_code.go,only.go,result.go}` y sus pruebas.
- `internal/cli/sdd_publish.go` (propagar el aviso), `internal/acceptancetests/marks/publish.go`, `internal/dashboard/service_marks.go` y `assets/js/screens/detalle-pruebas.js`.
- Spec viva: `sdd-docs-publication` (RF-PUB-04 y RF-PUB-13 MODIFIED).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/docpaths/ ./internal/sddpublish/ -run '<pruebas>'`, y `./internal/cli/ ./internal/dashboard/ -run '<pruebas>'` para la propagación. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para las tres (unidades pequeñas y entendidas; sin escritor delegado). Previsión: ~450 líneas.

- [x] **T1 · H-106** `Set.Foreign` (`internal/docpaths/docpaths.go`) y negativa `foreign_docs_unpublished` (`internal/sddpublish/publish_foreign.go`), comprobada en el paso 5b de `Run`, antes del commit y antes de bifurcar al modo acotado, así que cubre `publish` y `publish --only`. Manual (`docs/manual-de-inicio.md`) actualizado. RED observado: `TestForeign*` (no compilaba) y, con el código ya declarado, `TestPublishRefusesForeignChangeDocsWithoutCommitting` y `TestPublishRefusesUnpublishedConfigAsForeign` daban `code_commits_unpublished` con `push origin main:main` (el mensaje exacto de F7), y `TestOnlyRefusesForeignChangeDocs` daba `other_commits_unpublished`. GREEN: `go test ./internal/docpaths/ ./internal/sddpublish/` completos y `./internal/cli/ ./internal/dashboard/ -run 'Publish|Marks'` en verde. Commit: ver Progreso.
- [x] **T2 · H-67** `Result.Warnings` (`warnings`): `withRoleCodeWarning` (`internal/sddpublish/only.go`) reutiliza `codeBranchesRefusal` con la voz de las marcas (`codeVoice`, `publish_code.go`), solo en el modo acotado y sin negativa; un fallo de git al leer las ramas de código también es aviso. Viaja por `marksPublishResult` (`internal/cli/sdd_publish.go`), `marks.MarksPublishWarning`, `dashboard.MarksWarningDTO` y `detalle-pruebas.js` (aviso en pantalla). RED observado: `TestOnlyWarnsAboutRoleCodeWithoutBlocking` («se esperaba un aviso, hay []»). GREEN: `go test ./internal/sddpublish/` completo, `./internal/cli/ -run TestMarksPublish` y `./internal/dashboard/ -run Marks` en verde. Commit: ver Progreso.
- [x] **T3 · Cierre** `axiom archive integrate --odd publish-documentos-ajenos --path .` compone RF-PUB-04 y RF-PUB-13 de `sdd-docs-publication` (`--check` previo: `composed`).

## Criterios de aceptación

- Con un commit sin subir que solo toca `openspec/changes/otro/…`, `publish --change x` se niega con `foreign_docs_unpublished`, nombra `otro` y `axiom sdd publish --change otro`, no crea commit y no sube nada.
- Tras publicar `otro`, `publish --change x` publica.
- Un commit sin subir que toca `axiom.yaml` da la misma negativa, sin nombrar cambio.
- Un commit de código real sigue dando `code_commits_unpublished` (sin cambios).
- `publish --only` con código del rol sin subir publica las marcas y devuelve un aviso con el repositorio, la rama, el commit y su push.

## Spec viva

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: Negativa Informativa ante Commits de Código sin Subir (RF-PUB-04)

Antes de subir, `publish` DEBE calcular los commits sin subir de la rama contra `refs/remotes/origin/<rama>` local o, si esa referencia no existe, contra la base de integración local (`origin/<integración>` si existe y si no, la rama de integración local), solo con lecturas locales. Si alguno de esos commits modifica una ruta que no pertenece a la lista de rutas de documentación, `publish` DEBE negarse sin subir y sin deshacer el commit de documentación que ya hubiera creado, con el código tipado `code_commits_unpublished`, nombrando los commits y las rutas de código, e incluir la orden de push exacta (`git push origin <rama>:<rama>`) para que la persona decida. La negativa es informativa: NO DEBE considerarse un fallo de la aprobación de una parada ni de ningún otro registro previo.

Los documentos ajenos al cambio no son código ni documentación del cambio: los ficheros de la carpeta de otro cambio (`<p>/changes/<otro>/`), los de la carpeta archivada de otro cambio (`<p>/changes/archive/AAAA-MM-DD-<otro>/`) y la configuración versionada (`axiom.yaml` del workspace). Antes de confirmar nada, si algún commit sin subir de la rama toca un documento ajeno, `publish` DEBE negarse con el código tipado `foreign_docs_unpublished`, sin crear ningún commit y sin subir nada, nombrando los commits, los cambios ajenos y las rutas; la continuación DEBE llevar a publicar antes cada cambio ajeno con su propia orden (`axiom sdd publish --change <otro>`) o, para la configuración, a revisar esos commits y subirlos la persona. NO DEBE proponer la orden de push de la rama, que subiría lo ajeno saltándose su guarda, ni publicar nunca lo ajeno. Esta negativa precede a `code_commits_unpublished`. La lista de rutas de documentación no cambia, de modo que el estado de publicación del status sigue aplicando la misma regla.

En el repositorio de specs de un `multirepo`, `publish` DEBE examinar además cada rama que el plan del cambio da en los repositorios de código y que existe en local: sus commits sin subir son los que no alcanza ninguna referencia remota existente de la propia rama, de la rama de la que sale, de la base del repositorio o de su integración (y, sin ninguna, la integración local). Todos esos commits cuentan como código: con alguno, `publish` DEBE negarse con `code_commits_unpublished` antes de subir, aunque el repositorio de specs no tenga nada que subir, nombrando cada repositorio con su rama y sus commits, e incluir la orden de push de cada rama. Una rama de código sin referencia con la que comparar DEBE dar `unpublished_range_unknown`. El estado de publicación del status DEBE aplicar la misma regla y proyectar `publication.state: code_unpublished` con esos commits y esas órdenes.

Tras un push correcto, la salida `--json` DEBE listar en `push.commits` los commits que subió y NO DEBE listarlos en `unpublishedCommits`, que queda para los commits que siguen sin subir cuando la publicación se niega.
(Previously: los documentos de otro cambio y `axiom.yaml` contaban como código y la negativa proponía subir la rama a mano)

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
- **ENTONCES** se niega con `foreign_docs_unpublished`, nombrando el commit y el cambio `y`, y la continuación incluye `axiom sdd publish --change y`
- **Y** la continuación no incluye ninguna orden de push de la rama
- **Y** no se crea ningún commit y los documentos de `x` siguen sin confirmar
- **Y** tras publicar `y`, `publish --change x` publica sin que nadie suba `main` a mano

#### Scenario: La configuración sin subir no es código

- **DADO** la rama `inc/x` con un commit sin subir que solo modifica `axiom.yaml`
- **CUANDO** se ejecuta `publish --change x`
- **ENTONCES** se niega con `foreign_docs_unpublished` nombrando `axiom.yaml`, sin cambio ajeno, y la continuación lleva a revisar esos commits
- **Y** no se crea ningún commit ni se sube nada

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

### Requirement: Publicación de Marcas en la Integración del Repositorio de Specs, Acotada a `pruebas-estado.yaml` (RF-PUB-13)

El publicador de marcas DEBE confirmar y subir únicamente `pruebas-estado.yaml` del cambio, mediante la lista exacta de rutas del modo acotado (RF-PUB-01 modificado), sobre la rama de integración del repositorio de specs de un `multirepo`. DEBE exigir un destino de publicación en el propio repositorio (`InPlace`) y NO DEBE usar ningún worktree registrado. Cualquier otro documento sucio del repositorio de specs NO DEBE bloquear la publicación ni confirmarse ni alterarse (ni en el árbol de trabajo ni en el índice): DEBE informarse como aviso. Las marcas no dan por hechas las tareas de código: el código sin subir de las ramas de los roles NO DEBE bloquear la publicación, pero DEBE informarse en `warnings` con el código `code_commits_unpublished`, cada repositorio con su rama y sus commits, y la orden de push de cada rama, y el panel DEBE mostrarlo como aviso. Sin identidad git (`user.name`, `user.email`), sin remoto `origin` o con la rama distinta de la integración, DEBE rechazar con los códigos tipados existentes antes de crear ningún commit. Tras agotar el reintento (RF-PUB-14), DEBE devolver un rechazo tipado con etiqueta en castellano y continuación, conservando las entradas en el fichero local. En monorepo NO DEBE publicar nada.
(Previously: el código sin subir de los roles no se examinaba ni se avisaba)

#### Scenario: Solo se confirma `pruebas-estado.yaml`
- **DADO** entradas pendientes y otros documentos modificados del repositorio de specs
- **CUANDO** el publicador de marcas publica
- **ENTONCES** el commit contiene solo `pruebas-estado.yaml` del cambio
- **Y** los demás ficheros siguen modificados e intactos
- **Y** el resultado incluye un aviso que los nombra

#### Scenario: El código de un rol sin subir se avisa sin bloquear
- **DADO** un `multirepo` cuyo rol `backend` tiene en `repo-backend` la rama del cambio con un commit sin subir, y entradas pendientes
- **CUANDO** el publicador de marcas publica
- **ENTONCES** las marcas se confirman y se suben
- **Y** `warnings` lleva `code_commits_unpublished` nombrando `repo-backend`, la rama y el commit, con su orden de push

#### Scenario: Publica en la integración, no en un worktree
- **DADO** un worktree registrado obsoleto del cambio y el repositorio de specs en su rama de integración
- **CUANDO** el publicador de marcas publica
- **ENTONCES** el commit y el push se hacen en el repositorio de specs in situ, sobre la rama de integración

#### Scenario: Rama distinta de la integración
- **DADO** el repositorio de specs en una rama que no es la de integración
- **CUANDO** el publicador de marcas publica
- **ENTONCES** se rechaza con el código tipado `wrong_branch` y no se crea ningún commit

#### Scenario: Identidad ausente o remoto inexistente
- **DADO** un repositorio de specs sin identidad git, o sin remoto `origin`
- **CUANDO** el publicador de marcas publica
- **ENTONCES** se rechaza con `identity_missing` o `remote_missing` respectivamente y no se crea ningún commit

#### Scenario: Monorepo no publica
- **DADO** un proyecto `monorepo-embedded`
- **CUANDO** se solicita publicar marcas
- **ENTONCES** se rechaza como no disponible y no se ejecuta ninguna operación git
```

## Verificación en F7

- F7.2: con documentos de otro cambio en `main` del repositorio de specs, la publicación nombra el cambio; tras publicarlo, publica sin subir `main` a mano.
- Estado heredado de F7: si `main` ya tiene commits de documentos de **los dos** cambios intercalados (creados antes de esta corrección), cada uno nombrará al otro. Ese estado lo crearon versiones anteriores; con la corrección no se forma, porque el cambio bloqueado no confirma. Resolverlo exige revisar y subir a mano esos commits (decisión de la persona).

## Candidatos a hallazgo

- **`sdd status` sigue contando lo ajeno como código.** `internal/branch/engine/publication_state.go:117` usa `Set.Contains` y cuenta como `CodeCommits` los commits con documentos de otro cambio o `axiom.yaml`: proyecta `publication.state: code_unpublished` con el `pushCommand` de la rama, la misma salida (`git push origin main:main`) que H-106 retira de `publish`, y el orquestador la presenta a la persona. Basta con clasificar con `Set.Foreign` y proyectar un estado propio (p. ej. `foreign_unpublished` con los cambios a publicar). Fuera de la superficie de S17 (`internal/branch/engine`).

## Progreso

- T1 `20f1dd6` (`git show 20f1dd6`; incluye la extracción de `unpublishedRange` que pidió la guarda de tamaño de `Publisher.Run`), T2 `1656fde` (`git show 1656fde`), T3 en el commit de cierre. Rebasada sobre `a1e6bc8a9` (#480).
- Siguiente: PR con `scripts/axiom-worktree.ps1 pr publish-documentos-ajenos -Lane odd`.
