# ODD: ramas adoptadas, `--branch` por repositorio y estado de publicación con documentos ajenos (ramas-base)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ramas-base.md`. Espejo Engram: `odd/ramas-base/tasks`.
> Rama: `fix/ramas-base` · worktree `C:\repos\axiom-wt\ramas-base\axiom` · base `origin/main` `b9514124a`.
> Sesión S20 de la ronda 2 (H-112, H-79, H-80). No toca `internal/sddpublish` ni `internal/docpaths`.

Tipo: bug

## Objetivo

1. **H-112.** `sdd status` cuenta como código los commits sin subir con documentos de otro cambio o con `axiom.yaml` y propone `git push origin main:main`, el rodeo que H-106 retiró de `publish`. Debe clasificarlos con `docpaths.Set.Foreign` y proyectar un estado propio, sin `pushCommand`, que nombre los cambios pendientes de publicar.
2. **H-79.** `--branch` se aplica igual a todos los repositorios de código. Debe admitir `--branch <repo>=<rama>`, como `--promotion`.
3. **H-80.** `ensure` adopta `origin/<rama>` sin comprobar que desciende de la base. Debe negarse con una continuación.

## Exploración (en `b9514124a`)

### H-112

- Causa confirmada: `internal/branch/engine/publication_state.go:117` marca como código todo commit sin subir con una ruta que `set.Contains` rechaza; `changes/<otro>/…`, la carpeta archivada de otro cambio y `axiom.yaml` caen ahí. `projectPublication` (`internal/sddstatus/publication.go:225-230`) los proyecta como `code_unpublished` con `pushCommand` = `git -C <raíz> push origin <rama>:<rama>`.
- `publish` comprueba lo ajeno **antes** de todo lo demás (`internal/sddpublish/publish.go:141-150`, paso 5b), con `Set.Foreign` (`internal/docpaths/docpaths.go:165-188`): un commit que mezcla lo ajeno con código o documentos propios cuenta como ajeno (`internal/sddpublish/publish_foreign.go:21-50`). Con documentación sin confirmar y un commit ajeno, `publish` se niega con `foreign_docs_unpublished` sin confirmar nada; el status proyecta hoy `pending` (`publication.go:213-221`) y su `invocation` llevaría a esa negativa.
- ¿Dónde más pasa esto?
  - El panel (`internal/dashboard/service_gates.go:593-608`) solo distingue `pending` y `code_unpublished`; cualquier otro estado cae en `publication_unavailable` con el código vacío. Con el estado nuevo debe negarse con un código propio que nombre los cambios.
  - Los activos que describen los estados (`internal/assets/skills/_shared/sdd-status-contract.md:210`, `sdd-orchestrator-sections.md:94`) y su prueba (`internal/assets/assets_test.go:1146-1180`).
  - Las ramas de código de un multirepo (`publication_state.go:122-131`) cuentan todo commit como código: correcto, no son documentos.
- Decisión del triaje: válida. Se añade el orden de `publish`: lo ajeno precede a la documentación sin confirmar.

### H-79

- `--branch` es un único valor (`internal/cli/branch.go:263`, `branch.Exceptions.Branch` en `internal/branch/types.go:176-184`) y el planificador lo aplica a la rama del cambio de cada repositorio (`internal/branch/planner_template.go:68-75`). `--promotion` ya admite `<repo>=<modo>` (`internal/branch/promotion.go:107-146`) y el motor rechaza un repositorio que no es del plan (`internal/branch/engine/prefs.go:216-220`).
- ¿Dónde más se lee `Exceptions.Branch`? Validación (`naming.go:64`), registro (`registry/registry.go:326`), aviso de la instantánea (`planner_snapshot.go:90`), archivado (`archive_refusal.go:40`, `planner_archive.go:136`), invocaciones reconstruidas (`promotion_refusal.go:43`, `template_refusal.go:45,66`) y la guarda (`engine/verdict_names.go:40,74`).
- Fuera de alcance (ficha): nombre de la rama de rol cuando un repositorio tiene dos o más roles.

### H-80

- Causa confirmada: `startPoint` (`internal/branch/engine/ensure.go:612-631`) adopta `refs/remotes/origin/<rama>` con `adopt=true` sin mirar la base. `IsAncestor` está en el puerto (`internal/branch/ports.go:34`) y `firstParentFork` (`internal/branch/engine/scope.go:311-324`) ya calcula el punto de bifurcación sobre la línea de primeros padres de la base.
- Duda abierta a la coordinadora (2026-12-10): «desciende de la base» como (A) la punta de la base es ancestro de la rama (rechaza también una rama publicada que quedó atrás cuando `main` avanzó, y rompe el relevo tras publicar) o (B) comparte historia con la base (solo rechaza historias sin relación). Recomendación: B.

## Decisiones

- **H-112.** `branch.PublicationState` gana `ForeignCommits`, `ForeignChanges` y `ForeignConfig`; un commit con alguna ruta ajena es ajeno (y no cuenta como código), como en `publish`. El status proyecta `state: foreign_unpublished`, motivo `foreign_docs` (y, si procede, `docs_uncommitted`, `code_commits` y `remote_branch_missing`), con `foreignCommits`, `foreignChanges` y `foreignConfig`, sin `invocation` ni `pushCommand`. Precede a `pending` por documentación sin confirmar, como en `publish`. El panel se niega con `publication_foreign_unpublished`.
- **H-79.** `--branch` es repetible: un valor sin cualificar como hoy (una sola vez) y `<repo>=<rama>` por repositorio (sin repetir repositorio). El cualificado gana sobre el sin cualificar en su repositorio. El nombre del repositorio es el del plan (el de `--promotion`); uno que no es del plan es `invalid_name`.

## Tareas

- [x] **T1 · H-112** · inline (unidad < 200 líneas, sin motivo para delegar). Estado `foreign_unpublished` en el motor, el status, el panel y los activos, con RF-PUB-11 MODIFIED. RED: `TestPublicationStateForeignDocsAreNotCode`, `TestProjectPublication` (2 casos), `TestGatePublishPreconditions`, `TestGateUnpublishedRebuiltFromPublicationState`, `TestPendingPublicationDoctrineAndStatusContract`. GREEN: los mismos más `go test ./internal/sddpublish -run Publication` y `./internal/assets`.
- [ ] **T2 · H-79** · inline. `--branch <repo>=<rama>` en la CLI, el planificador, el registro, la guarda y las continuaciones, con RF-BRA-12 MODIFIED.
- [ ] **T3 · H-80** · inline. Negativa al adoptar una rama remota que no desciende de la base (pendiente del criterio).
- [ ] **T4 · Cierre** · `axiom archive integrate --odd ramas-base`.

TDD: activo por regla de la sesión (RED antes de corregir); ejecutor `go test` localizado por paquete y `-run`.

## Comprobaciones

- `go test ./internal/branch/engine -run 'TestPublicationState' -timeout 600s`, `go test ./internal/sddstatus -run Publication`, `go test ./internal/dashboard -run Gate`, `go test ./internal/assets -run Publication`.
- `go test ./internal/branch/... ./internal/cli -run '<pruebas de branch>'`.

## Progreso

- 2026-12-10: worktree creado, exploración hecha, pregunta de H-80 enviada a la coordinadora.

## Spec viva

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: El Status Nativo Proyecta la Publicación Pendiente (RF-PUB-11)

`axiom sdd status --json` DEBE proyectar, para el cambio seleccionado, un campo opcional `publication` en la **raíz** del status (junto a `gateQuestion`, no dentro de `governance`), con `omitempty`: cuando no hay estado que proyectar, el JSON del status NO DEBE cambiar ni un byte y la clave `publication` NO DEBE aparecer. El cálculo DEBE ser de solo lectura y sin red: NO DEBE ejecutar `fetch`, `pull`, `ls-remote`, `commit`, `add` ni `push`, y solo DEBE usar referencias locales (`refs/remotes/origin/<rama>`, `refs/remotes/origin/<integración>` y, como último recurso, la rama de integración local). La proyección NO DEBE alterar `nextRecommended`, las dependencias ni los motivos de bloqueo del status.

**Condición (a), según el caso.** No se lee nada de git si no se cumple (a):

- **Cambio activo `checkpointed`:** existe al menos una compuerta aprobada cuya clave no es `integration`, y la fase que juzga la primera compuerta abierta (en el orden `spec`, `design`, `tasks`, `role-apply:<rol>`, `integration`) no ha empezado. Ha empezado cuando su artefacto existe, parcial o completo (`design`, `tasks`), o cuando hay alguna tarea completada o progreso de `apply` (`role-apply:<rol>`); `integration` no tiene fase propia. Así, iterar no publica nada (RF-GAT-15): mientras se itera una fase, o mientras su compuerta espera decisión, la publicación pendiente espera a la aprobación siguiente.
- **Cambio activo `continuous`:** el kickoff registra `docs_publication: auto`; al menos uno de los artefactos `spec`, `design` o `tasks` está completo y ninguno está a medio escribir (parcial); no hay tareas de `apply` completadas; y el informe de `verify` no está hecho. La condición del parcial excluye una fase en curso, y las dos últimas excluyen la ventana de `apply` y `verify` (RF-PUB-08: no se publica tras `apply`).
- **Cambio archivado:** solo si es `continuous` con `docs_publication: auto`; entonces la publicación se calcula sobre la rama de archivado y su `invocation` DEBE incluir `--archive` (RF-ARC-08). Un cambio `checkpointed` archivado NO DEBE proyectar nada (el archivado se ofrece a la persona).

**Condición (b).** Con (a) cumplida, `publication` se proyecta solo si hay algo que `publish` haría: documentación sin confirmar (rutas de la lista cerrada de RF-PUB-01, con el estado local con punto excluido) o al menos un commit sin subir (mismo rango que RF-PUB-04). La ausencia de `refs/remotes/origin/<rama>` (primera publicación) es solo un **motivo** (`remote_branch_missing`) y NO basta por sí sola: sin documentación sin confirmar y sin commits sin subir, `publish` respondería `up_to_date` y NO DEBE proyectarse nada.

**Estados.** El campo lleva `state` con uno de cuatro valores, `reasons` (cuando procede), `remote`, `branch`, `prTarget` (informativo, vacío en la integración in situ) y `archive` (en el momento de archivado). Se aplica la primera regla que se cumpla:

| Hechos | `state` | `reasons` | Campos propios |
|--------|---------|-----------|----------------|
| Negativa del cálculo del destino de publicación o fallo de lectura de git | `unavailable` | — | código (`git_failed` en una lectura de git, o el código de la negativa) |
| Ni `origin/<integración>` ni la integración local existen | `unavailable` | — | `unpublished_range_unknown` |
| Algún commit sin subir toca documentos ajenos: de otro cambio (activo o archivado) o la configuración versionada `axiom.yaml` (H-112) | `foreign_unpublished` | `foreign_docs` y, si procede, `docs_uncommitted`, `code_commits` y `remote_branch_missing` | `foreignCommits`, `foreignChanges` y `foreignConfig` |
| Documentación sin confirmar | `pending` | `docs_uncommitted` y, si procede, `branch_ahead`, `remote_branch_missing` y `code_commits` | `invocation` |
| Más de 500 commits sin subir | `code_unpublished` | `range_too_big` | `pushCommand` |
| Algún commit sin subir toca rutas que no son documentación (código) y ninguno toca documentos ajenos | `code_unpublished` | `code_commits` y, si procede, `remote_branch_missing` | `pushCommand` y `codeCommits` (SHA cortos) |
| Solo commits de documentación sin subir | `pending` | `branch_ahead` y, si procede, `remote_branch_missing` | `invocation` |
| Nada que confirmar ni subir | (campo ausente) | | |

- `pending`: la `invocation` DEBE ser idéntica, byte a byte, a `gateQuestion.publication.invocation` (RF-GAT-15) cuando ambas aparecen; en el momento de archivado es esa invocación más `--archive`.
- `code_unpublished` (estado informativo, decisión de producto D1): `publish` se negaría siempre con `code_commits_unpublished` (RF-PUB-04). Lleva `pushCommand` (`git -C <raíz> push origin <rama>:<rama>`, con las rutas citadas) solo para la persona y NO lleva `invocation`. Nadie DEBE ejecutarlo salvo la persona.
- `foreign_unpublished` (estado informativo, H-112): `publish` se negaría con `foreign_docs_unpublished` (RF-PUB-04) antes de confirmar nada, así que precede a la documentación sin confirmar. Un commit con alguna ruta ajena (la misma regla que `publish`: un fichero de la carpeta de otro cambio, de la carpeta archivada de otro cambio o `axiom.yaml`) es ajeno y NO DEBE contar en `codeCommits` aunque toque también código. Lleva `foreignCommits` (SHA cortos), `foreignChanges` (los cambios que hay que publicar antes, cada uno con su propia `axiom sdd publish --change <otro>`) y `foreignConfig` (la ruta de la configuración, si algún commit la toca). NO DEBE llevar `pushCommand` ni `invocation`: la orden de push de la rama subiría lo ajeno saltándose su guarda.
- `unavailable`: informativo; lleva el código y nunca hace fallar el status.
- Con documentación sin confirmar y commits de código a la vez, el estado es `pending` (con el motivo `code_commits`) para que `publish` confirme en local; el status siguiente proyecta `code_unpublished`.

**Exclusiones.** NO DEBE proyectarse `publication` cuando: no hay cambio seleccionado; el almacén de artefactos es `engram` o `none`; no se cumple (a) (sin aprobaciones, solo la compuerta `integration`, la fase de la primera compuerta abierta en curso, `continuous` sin `docs_publication: auto`, con un artefacto de planificación parcial o en la ventana de `apply`/`verify`); o el repositorio no tiene el remoto `origin` configurado (no hay publicación posible). La configuración de `origin` se lee con una consulta de solo lectura de la configuración; no se deduce de la ausencia de referencias remotas, porque un remoto añadido y aún no traído sí permite publicar.

**Multirepo.** En el repositorio de specs de un `multirepo`, la rama de publicación es su rama de integración in situ (RF-PUB-03) y el adelanto se mide contra `origin/<integración>`.

**Una sola lista de rutas.** La clasificación de una ruta como documentación, documento ajeno o código DEBE usar la misma lista cerrada de RF-PUB-01 y la misma regla de lo ajeno que `publish`, compuesta en un único punto y sin duplicarla. `kickoff.yaml` y `gates.yaml` son documentación; el estado local con punto de la raíz de la carpeta del cambio no lo es. Las carpetas sin seguimiento se evalúan fichero a fichero, no como una sola entrada de directorio. El comportamiento de `axiom sdd publish` NO DEBE cambiar.

#### Scenario: Compuerta aprobada con documentación sin confirmar

- **DADO** un cambio `checkpointed` con la compuerta `spec` aprobada, la fase `design` sin empezar y ficheros de `openspec/changes/<x>/` sin confirmar
- **CUANDO** se ejecuta `axiom sdd status --change <x> --json`
- **ENTONCES** `publication.state` es `pending` con el motivo `docs_uncommitted`
- **Y** su `invocation` es idéntica a la `publication.invocation` de la pregunta de compuerta (RF-GAT-15)
- **Y** la clave está en la raíz del status, no dentro de `governance`
- **Y** `nextRecommended` y las dependencias no cambian

#### Scenario: Con la fase siguiente en iteración no se proyecta

- **DADO** un cambio `checkpointed` con la compuerta `spec` aprobada, la compuerta `design` pendiente o rechazada, `design.md` presente y documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`, porque iterar no publica nada (RF-GAT-15)
- **Y** al aprobar `design`, con `tasks` sin empezar, se proyecta `pending`

#### Scenario: Con apply en curso tras aprobar tasks no se proyecta

- **DADO** un cambio `checkpointed` con la compuerta `tasks` aprobada, su compuerta `role-apply:<rol>` abierta y alguna tarea completada o progreso de `apply`
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`
- **Y** con todas las compuertas aprobadas salvo `integration`, se proyecta si hay algo que publicar

#### Scenario: En `continuous`, un artefacto de planificación a medio escribir no proyecta

- **DADO** un cambio `continuous` con `docs_publication: auto`, el artefacto `spec` completo, el artefacto `design` parcial y documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Varios motivos a la vez

- **DADO** una compuerta aprobada, documentación sin confirmar, commits sin subir en la rama y sin `refs/remotes/origin/<rama>`
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending`
- **Y** `reasons` contiene `docs_uncommitted`, `branch_ahead` y `remote_branch_missing`

#### Scenario: Tras un `publish` correcto deja de proyectarse

- **DADO** el primer escenario y un `axiom sdd publish --change <x>` correcto
- **CUANDO** se vuelve a consultar el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Rama por delante de origin solo con commits de documentación

- **DADO** una compuerta aprobada, ningún fichero de documentación sin confirmar y commits sin subir que solo tocan rutas de documentación
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con el motivo `branch_ahead`
- **Y** no se proyecta `code_unpublished`

#### Scenario: Primera publicación con algo que subir

- **DADO** una compuerta aprobada, `origin` configurado, ninguna `refs/remotes/origin/<rama>` y al menos un commit de documentación sin subir
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con los motivos `branch_ahead` y `remote_branch_missing`
- **Y** el status no falla

#### Scenario: Sin referencia remota y sin nada que subir no se proyecta

- **DADO** una compuerta aprobada, ninguna `refs/remotes/origin/<rama>`, sin documentación sin confirmar y sin commits sin subir
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication` (`publish` respondería `up_to_date`)

#### Scenario: Repositorio sin remoto `origin` no proyecta

- **DADO** una compuerta aprobada, documentación sin confirmar y ningún remoto `origin` configurado
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Commits de código sin subir proyectan un estado informativo aparte

- **DADO** una compuerta `role-apply:<rol>` aprobada, toda la documentación confirmada y commits que tocan código sin subir
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `code_unpublished` con el motivo `code_commits`
- **Y** lleva `pushCommand` (`git -C <raíz> push origin <rama>:<rama>`) y `codeCommits`, y no lleva `invocation`

#### Scenario: Documentos de otro cambio sin subir proyectan un estado propio sin orden de push

- **DADO** una compuerta aprobada y, en la rama publicada, commits sin subir con documentos de otro cambio `<otro>` (o con `axiom.yaml`), con o sin documentación propia sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `foreign_unpublished` con el motivo `foreign_docs`, `foreignChanges` contiene `<otro>` (o `foreignConfig` es `axiom.yaml`) y `foreignCommits` lista esos commits
- **Y** no lleva `pushCommand` ni `invocation`, y esos commits no aparecen en `codeCommits`
- **Y** `axiom sdd publish --change <x>` se niega con `foreign_docs_unpublished` sin confirmar nada

#### Scenario: Documentación sin confirmar prevalece sobre el código sin subir

- **DADO** una compuerta aprobada, documentación sin confirmar y commits de código sin subir
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con los motivos `docs_uncommitted` y `code_commits` y con `invocation`
- **Y** tras el `publish` que confirma la documentación, el status proyecta `code_unpublished`

#### Scenario: Más de 500 commits sin subir

- **DADO** una compuerta aprobada, la documentación confirmada y más de 500 commits sin subir
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `code_unpublished` con el motivo `range_too_big` y `pushCommand`

#### Scenario: Una negativa del destino o un fallo de git es `unavailable`

- **DADO** una compuerta aprobada y un cálculo del destino de publicación que se niega, o una lectura de git que falla
- **CUANDO** se consulta el status
- **ENTONCES** el status termina correctamente con `publication.state` `unavailable` y el código (el de la negativa o `git_failed`)

#### Scenario: Rango sin subir desconocido es `unavailable`

- **DADO** una compuerta aprobada, `origin` configurado, y ni `origin/<integración>` ni la integración local existen
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `unavailable` con el código `unpublished_range_unknown`

#### Scenario: Almacén `engram` o `none` no proyecta

- **DADO** un cambio con aprobaciones registradas y almacén `engram` o `none`
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Sin aprobaciones ni momentos cumplidos no proyecta

- **DADO** un cambio `checkpointed` sin ninguna compuerta aprobada, o un cambio `continuous` sin `docs_publication: auto`, con documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: La compuerta `integration` no cuenta

- **DADO** un cambio `checkpointed` cuya única aprobación es la de `integration` y documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Un cambio `continuous` con `auto` proyecta al cumplirse un momento

- **DADO** un cambio `continuous` con `docs_publication: auto`, el artefacto `spec` completo, sin tareas completadas ni informe de `verify`, y documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con la `invocation` de `publish`

#### Scenario: En `continuous`, durante `apply` o `verify` no se proyecta

- **DADO** un cambio `continuous` con `docs_publication: auto`, con `tasks` cerrada, al menos una tarea de `apply` completada o el informe de `verify` hecho, y documentación sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication` (RF-PUB-08)

#### Scenario: Archivado `continuous` con `auto` lleva `--archive`

- **DADO** un cambio archivado `continuous` con `docs_publication: auto` y documentación archivada sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` y `archive` es verdadero
- **Y** su `invocation` es la de publicación más `--archive`

#### Scenario: Archivado `checkpointed` no proyecta

- **DADO** un cambio archivado `checkpointed` con documentación archivada sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** no hay clave `publication`

#### Scenario: Multirepo mide contra la integración del repositorio de specs

- **DADO** un `multirepo` con una compuerta aprobada y el repositorio de specs en su rama de integración con commits de documentación sin subir respecto de `origin/<integración>`
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` y su rama es la de integración del repositorio de specs

#### Scenario: Una carpeta sin seguimiento con solo estado local no cuenta

- **DADO** una compuerta aprobada y la carpeta `openspec/changes/<x>/` sin seguimiento que solo contiene `.gates.lock`
- **CUANDO** se consulta el status
- **ENTONCES** no hay documentación sin confirmar y, sin commits sin subir, no hay clave `publication`

#### Scenario: Una carpeta sin seguimiento con `kickoff.yaml` es documentación

- **DADO** una compuerta aprobada y la carpeta `openspec/changes/<x>/` sin seguimiento que contiene `kickoff.yaml` además de `.gates.lock`
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con el motivo `docs_uncommitted`
- **Y** `kickoff.yaml` y `gates.yaml` cuentan como documentación mientras el fichero con punto no

#### Scenario: Paridad con `publish`

- **DADO** un cambio con documentación sin confirmar
- **CUANDO** se comparan las rutas que el status considera documentación sin confirmar con las que `axiom sdd publish` confirma
- **ENTONCES** son las mismas, porque ambos usan la misma lista cerrada de RF-PUB-01
- **Y** tras un `publish` correcto el status no proyecta nada
- **Y** el comportamiento, las negativas y los resultados de `publish` son los que ya fijan RF-PUB-01 a RF-ARC-08

#### Scenario: El cálculo no toca la red ni escribe

- **DADO** el observador del punto único de git de la prueba
- **CUANDO** se calcula `publication` en cualquiera de los escenarios anteriores
- **ENTONCES** el observador no registra `fetch`, `pull`, `ls-remote`, `commit`, `add` ni `push`
- **Y** el estado del repositorio no cambia
- **Y** la prueba de aislamiento de `sddpublish` sigue en verde

#### Scenario: `gate record` sigue sin ejecutar git

- **DADO** una aprobación registrada con `axiom sdd gate record`
- **CUANDO** el registro termina
- **ENTONCES** devuelve la orden de publicación sin ejecutarla (RF-GAT-11)
- **Y** la publicación pendiente solo se proyecta después en el status

```

## Candidatos a hallazgo

- (ninguno todavía)

## Verificación en F7

- F7.2: con documentos de otro cambio sin subir en `main`, `sdd status` proyecta `foreign_unpublished` con el cambio ajeno y no propone `push origin main:main`.
