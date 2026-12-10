# publicacion-legado

Tipo: bug

## Objetivo

Que `axiom sdd publish` deje de exigir `git push main:main` a mano en dos casos de la migración KVP25 (F7.2):
el commit que marca el original como migrado (H-144) y los commits de `axiom.yaml` sobre documentos sin
subir (H-152). Además, la ayuda de `sdd publish` dice que no consulta compuertas (H-153b).

## Problema y porqué

- **H-144 (P1).** La guía (§7, paso 7) pide marcar el original como migrado (`metadata.yml`, registro maestro).
  En KVP25 viven bajo `sdd.legacy_sources` en el repositorio de specs. `docpaths.Set` no los reconoce: el
  commit cuenta como código y `publish` se niega con `code_commits_unpublished` (y el status proyecta
  `code_unpublished`).
- **H-152 (P2).** Con documentos de `bug-5978` sin subir y encima un commit de `axiom.yaml`, `publish` de
  US-6780 pide publicar antes el bug, y `publish` del bug se niega por `axiom.yaml` con «súbelos tú»: no se
  puede subir la configuración sin los documentos del bug que tiene debajo.
- **H-153b (P3).** `sdd publish` publica documentos aún no aprobados; es deliberado, pero la ayuda no lo dice.

## Decisiones

Del triaje (`TRIAJE.md` › «Ronda 3»), vinculantes:

- **H-144:** lo que cae bajo `sdd.legacy_sources` cuenta como documentación al publicar y `sdd publish` lo sube
  con el cambio. Se actualiza la guía.
- **H-152:** `publish` del cambio dueño de los documentos más antiguos sube también los commits de `axiom.yaml`
  que tenga encima; antes avisa y lo deja registrado en su salida.
- **H-153b:** documentar en la ayuda.

De implementación (dentro de esas decisiones):

- `docpaths.New` y `FromWorkspace` reciben las rutas declaradas en una estructura `docpaths.Declared`
  (`Maintained`, `Reference`, `Legacy`) en lugar de dos listas posicionales: una tercera lista posicional se
  podría cruzar con las otras sin que el compilador lo note. `technical_context.reference` sigue ganando: una
  ruta de referencia nunca es documentación aunque caiga bajo el legado.
- «Dueño de los documentos más antiguos» se concreta así: un cambio cuya rama no tiene, en el rango sin subir,
  documentos de **otro** cambio. Es el que puede publicar primero; los commits de configuración del rango suben
  con él, con el aviso `config_commits_included` en `warnings` (texto y `--json`). Si en el rango hay
  documentos de otro cambio, la negativa `foreign_docs_unpublished` se mantiene y su continuación dice que la
  configuración subirá, con aviso, con la publicación de ese cambio. Un commit de configuración que además
  toca código sigue siendo código.
- El estado de publicación del status aplica la misma regla: los commits de configuración aceptados no son
  ajenos ni código; van en `configCommits` (aviso previo) y el estado es `pending`.

## Alcance autorizado

`internal/docpaths`, `internal/branch` (`publication.go`, `engine/publication_state.go`), `internal/sddpublish`,
`internal/sddstatus/publication.go` (solo la proyección del estado de publicación), `internal/dashboard`
(texto de la continuación de lo ajeno), `internal/cli/sdd_publish.go`, la guía `docs/migracion-sdd-propio.md`,
`docs/manual-de-inicio.md`, `internal/assets/skills/_shared/sdd-status-contract.md` y la spec viva
`sdd-docs-publication`. No toca `internal/branch/engine/ensure_repos.go`. `docs/migracion-sdd-propio.md` se
comparte con S34, que va después.

## Modo TDD

Desactivado por decisión del usuario del 2026-12-10 (Cortex XDR): sin `go test`, `go build` ni `go run` en
local. RED y GREEN se comprueban en la CI de la PR. En local: `gofmt -l`, `go vet` de los paquetes tocados y
`bash scripts/deadcode-ratchet.sh`.

## Entrega

Una sola PR (`fix/publicacion-legado`), un commit por tarea, merge con merge commit.

## Exploración

### H-144 — el legado cuenta como código

- `internal/docpaths/docpaths.go:39` `New(planningRel, change, maintained, reference)` y `:272`
  `FromWorkspace(...)`: la lista cerrada solo conoce la carpeta del cambio, su archivada, `<p>/specs` y
  `technical_context.maintained`; todo lo demás es código (`Contains`, `:148`).
- Único punto de composición: `internal/branch/publication.go:158` `PublicationTarget.DocPaths`, que solo
  desempaqueta `technical_context` (no lee `Declarations.SDD.LegacySources`, `internal/workspace/sdd.go:27`).
- Consumidores: `internal/sddpublish/publish.go:107` (paso 6, documentación sucia por `Candidates`/`Root`; paso
  8, `codeTouching` en `publish_code.go:16-35` con `!set.Contains(rel)` → `code_commits_unpublished`) y
  `internal/branch/engine/publication_state.go:34` (`DirtyDocs` y `CodeCommits`, `:124`).
- Causa confirmada en `main` (`e26b408`): un commit que solo toca `specs/increments/.../metadata.yml` bajo
  `sdd.legacy_sources: [specs]` no es `Contains` ni `Foreign` → código.
- Prueba que lo reproduce: `TestPublishLegacySourcesAreDocumentation` (`internal/sddpublish`) y la tabla de
  `docpaths` (`TestLegacySourcesAreDocumentation`); RED en CI con el código de `main`.

### H-152 — `axiom.yaml` sobre documentos sin subir

- `internal/sddpublish/publish_foreign.go:59-75` `foreignRefusal`: cualquier commit con ruta ajena (`Foreign`,
  que incluye `axiom.yaml`, `docpaths.go:163-188`) niega; `:90-93`, la continuación de la configuración es
  «súbelos tú tras revisarlos».
- `publication_state.go:118-121` y `:142-160`: el status cuenta el commit de configuración como ajeno →
  `foreign_unpublished` (`internal/sddstatus/publication.go:221`).
- `internal/dashboard/service_gates.go:658-660`: la misma continuación en el panel.
- Prueba existente que fija el comportamiento viejo: `TestPublishRefusesUnpublishedConfigAsForeign`
  (`internal/sddpublish/foreign_test.go:78`); pasa a `TestPublishCarriesTheConfigCommitsWithAWarning`.
- Reproducción del caso F6: `TestPublishOfTheOldestChangeCarriesTheConfigOnTop` (documentos de `y` y encima
  `axiom.yaml`: `x` se niega nombrando `y`; `y` publica ambos con aviso; después `x` publica).

### H-153b — la ayuda no dice que no consulta compuertas

- `internal/cli/sdd_publish.go:27-41` `sddPublishHelp`: no lo menciona. `Publisher.Run` no lee `gates.yaml`.

### ¿Dónde más pasa?

- La lista cerrada se compone solo en `PublicationTarget.DocPaths`; `publish` y el status la comparten.
  `integrations/pending.go` y `notes.go` solo citan `LocalState` en comentarios.
- La continuación «súbelos tú» de la configuración está en dos sitios: `publish_foreign.go:90-93` y
  `dashboard/service_gates.go:658-660`. Se corrigen ambos.
- Descripciones de la regla: `docs/manual-de-inicio.md:883`, `internal/assets/skills/_shared/sdd-status-contract.md:210`
  y la spec viva `sdd-docs-publication` (RF-PUB-01, RF-PUB-04 y RF-PUB-11).

### Validez de las decisiones

Siguen siendo válidas con el código de `main`. El legado se rebasa a la raíz git con la misma regla que
`technical_context` (`FromWorkspace`): el legado fuera del repositorio que se publica se descarta.

## Tareas

- [x] **T1 · H-144** — `docpaths.Declared` con `Legacy`; `DocPaths` desempaqueta `sdd.legacy_sources`; pruebas en
  `docpaths`, `branch` y `sddpublish`; spec viva RF-PUB-01; guía §7 paso 7; manual; ayuda. Ruta: inline (unidad
  acotada, sin motivo de delegación). Pruebas: `TestLegacySourcesAreDocumentation`,
  `TestFromWorkspaceRebasesLegacySources`, `TestPublicationTargetDocPathsIncludesTheLegacySources`,
  `TestPublishLegacySourcesAreDocumentation`. Local: `gofmt -l` y `go vet` limpios; RED/GREEN en la CI.
- [x] **T2 · H-152** — la configuración sube con el cambio sin documentos ajenos delante, con aviso
  `config_commits_included`; status (`configCommits`, `pending`); continuación de `foreign_docs_unpublished` y del
  panel (Go y `detalle-puerta.js`); pruebas; spec viva RF-PUB-04 y RF-PUB-11; manual y contrato del status. Ruta:
  inline. La publicación acotada de las marcas sigue negándose ante la configuración (no sube nada ajeno). Pruebas:
  `TestPublishCarriesTheConfigCommitsWithAWarning`, `TestPublishConfigCommitWithCodeIsCode`,
  `TestPublishOfTheOldestChangeCarriesTheConfigOnTop` (caso F6), `TestOnlyRefusesUnpublishedConfig`,
  `TestPublicationStateConfigWithoutOtherChangesIsCarried`, casos nuevos de `TestProjectPublication` en
  `sddstatus`, `TestSDDPublishTextPrintsTheWarningsBeforeThePush` y el marcador `pub.configCommits`. Sustituye a
  `TestPublishRefusesUnpublishedConfigAsForeign`. Local: `gofmt -l`, `go vet` y `node --check` limpios; RED/GREEN en
  la CI.
- [x] **T3 · H-153b** — la ayuda de `sdd publish` dice que no consulta compuertas y publica los documentos tal como
  están; prueba de la ayuda. Ruta: inline. La ayuda nombra también `config_commits_included` (H-152) y el manual
  repite la frase. Prueba: `TestSDDPublishHelpDocumentsTheVerb` ampliada. RED/GREEN en la CI.
- [x] **T4 · Cierre** — `axiom archive integrate --odd publicacion-legado`.

## Spec viva

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: Verbo `axiom sdd publish --change <x>` y Lista Cerrada de Rutas de Documentación (RF-PUB-01)

La CLI DEBE exponer `axiom sdd publish --change <nombre>` con `--cwd` y `--json`, como subcomando de `axiom sdd` y no de `axiom branch`. La orden DEBE operar únicamente sobre las **rutas de documentación**, una lista cerrada formada por: `openspec/changes/<x>/**`; la carpeta de `openspec/changes/archive/**` que corresponde al cambio; `openspec/specs/**`; las rutas de contexto técnico mantenido declaradas en `axiom.yaml` (`technical_context.maintained`); y las rutas del legado aún no adoptado declaradas en `sdd.legacy_sources`, relativas al workspace como las de `technical_context`, de modo que el marcado del original como migrado (H-144) se confirma y se sube con el cambio. Las rutas de `technical_context.reference` y `odd/tasks/**` NO DEBEN pertenecer nunca a la lista, aunque caigan bajo el legado. Tampoco pertenece a la lista el **estado local** del cambio: los ficheros cuyo nombre empieza por punto situados directamente en la raíz de `openspec/changes/<x>/` o en la raíz de la carpeta archivada del cambio (`openspec/changes/archive/<fecha>-<x>/`). `publish` NUNCA DEBE confirmarlos, ni con `--archive` ni en publicaciones posteriores. Los ficheros con punto de subcarpetas siguen siendo documentación. Toda ruta que no esté en la lista es **código** a efectos de esta capacidad. El indicador opcional `--archive` selecciona la rama de archivado del cambio como rama asignada que `publish` espera (RF-PUB-03 y RF-ARC-08): la publicación posterior al archivado DEBE invocarse como `axiom sdd publish --change <x> --archive`. Sin `--change`, o con un nombre de cambio inválido, la orden DEBE rechazarse sin efectos.

La publicación admite un modo de **lista exacta de rutas** (`Request.Only`), reservado al publicador de marcas (RF-PUB-13) y NO accesible desde `axiom sdd publish`: la lista DEBE validarse contra la lista cerrada y solo puede contener `pruebas-estado.yaml` del cambio; cualquier otra ruta, aunque sea de documentación, DEBE rechazarse antes de ejecutar git. En ese modo, el commit contiene solo las rutas de la lista exacta.
(Previously: las rutas de `sdd.legacy_sources` eran código, y el commit que marca el original como migrado impedía publicar con `code_commits_unpublished`)

#### Scenario: La orden existe en `sdd` y no en `branch`

- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd publish --help` y `axiom branch --help`
- **ENTONCES** la ayuda de `sdd` lista `publish`
- **Y** la ayuda de `branch` no lista `publish` ni `push`

#### Scenario: La lista incluye el contexto mantenido declarado

- **DADO** un `axiom.yaml` con `technical_context.maintained` que declara `docs/arquitectura.md`
- **CUANDO** `publish` clasifica `docs/arquitectura.md`
- **ENTONCES** es una ruta de documentación

#### Scenario: Las rutas de referencia y `odd/tasks` no son documentación

- **DADO** un `axiom.yaml` con `technical_context.reference` que declara `docs/referencia.md`
- **CUANDO** `publish` clasifica `docs/referencia.md` y `odd/tasks/mi-feature.md`
- **ENTONCES** ambas son código a efectos de esta capacidad
- **Y** ninguna puede confirmarse con `publish`

#### Scenario: Una carpeta archivada de otro cambio no es del cambio

- **DADO** el cambio `x` y una carpeta `openspec/changes/archive/2026-11-01-y/`
- **CUANDO** `publish --change x` clasifica sus rutas
- **ENTONCES** la carpeta archivada de `y` no pertenece a la lista de `x`

#### Scenario: Sin `--change` la orden se rechaza

- **DADO** un repositorio con cambios SDD
- **CUANDO** se ejecuta `axiom sdd publish` sin `--change`
- **ENTONCES** se rechaza con un error que nombra el argumento obligatorio
- **Y** no se confirma ni se sube nada

#### Scenario: El estado local de la raíz no se publica

- **DADO** `openspec/changes/x/.integrations-outbox.yaml` y `openspec/changes/archive/2026-11-19-x/.integrations-outbox.yaml`
- **CUANDO** `publish --change x` y `publish --change x --archive` clasifican sus rutas
- **ENTONCES** ninguno de los dos es documentación
- **Y** ninguna publicación los confirma

#### Scenario: Un fichero con punto anidado sigue siendo documentación

- **DADO** `openspec/changes/archive/2026-11-19-x/specs/.nota`
- **CUANDO** `publish --change x --archive` lo clasifica
- **ENTONCES** es documentación del cambio

#### Scenario: La lista exacta admite solo `pruebas-estado.yaml`
- **DADO** una petición con lista exacta que contiene `openspec/changes/x/pruebas-estado.yaml`
- **CUANDO** se valida contra la lista cerrada
- **ENTONCES** se acepta y el commit contiene solo ese fichero

#### Scenario: La lista exacta rechaza otras rutas
- **DADO** una petición con lista exacta que contiene `openspec/changes/x/design.md` o `internal/x.go`
- **CUANDO** se valida
- **ENTONCES** se rechaza antes de ejecutar ninguna operación git

#### Scenario: El verbo no ofrece la lista exacta
- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd publish --help`
- **ENTONCES** la ayuda no lista ningún indicador de lista exacta de rutas

#### Scenario: El legado declarado es documentación del cambio
- **DADO** un `axiom.yaml` con `sdd.legacy_sources: [specs]` y la rama del cambio `x` con un commit sin subir que solo modifica `specs/increments/0042/metadata.yml` para marcar el original como migrado
- **CUANDO** se ejecuta `axiom sdd publish --change x`
- **ENTONCES** no se niega con `code_commits_unpublished`
- **Y** el push sube ese commit con los documentos del cambio
- **Y** un fichero del legado modificado y sin confirmar se confirma en el commit de documentación

#### Scenario: Una ruta de referencia bajo el legado sigue siendo código
- **DADO** `sdd.legacy_sources: [specs]` y `technical_context.reference` que declara `specs/congelado`
- **CUANDO** `publish` clasifica `specs/congelado/a.md`
- **ENTONCES** es código a efectos de esta capacidad

### Requirement: Negativa Informativa ante Commits de Código sin Subir (RF-PUB-04)

Antes de subir, `publish` DEBE calcular los commits sin subir de la rama contra `refs/remotes/origin/<rama>` local o, si esa referencia no existe, contra la base de integración local (`origin/<integración>` si existe y si no, la rama de integración local), solo con lecturas locales. Si alguno de esos commits modifica una ruta que no pertenece a la lista de rutas de documentación, `publish` DEBE negarse sin subir y sin deshacer el commit de documentación que ya hubiera creado, con el código tipado `code_commits_unpublished`, nombrando los commits y las rutas de código, e incluir la orden de push exacta (`git push origin <rama>:<rama>`) para que la persona decida. La negativa es informativa: NO DEBE considerarse un fallo de la aprobación de una parada ni de ningún otro registro previo.

Los documentos ajenos al cambio no son código ni documentación del cambio: los ficheros de la carpeta de otro cambio (`<p>/changes/<otro>/`), los de la carpeta archivada de otro cambio (`<p>/changes/archive/AAAA-MM-DD-<otro>/`) y la configuración versionada (`axiom.yaml` del workspace). Antes de confirmar nada, si algún commit sin subir de la rama toca documentos de otro cambio, `publish` DEBE negarse con el código tipado `foreign_docs_unpublished`, sin crear ningún commit y sin subir nada, nombrando los commits (también los de la configuración), los cambios ajenos y las rutas; la continuación DEBE llevar a publicar antes cada cambio ajeno con su propia orden (`axiom sdd publish --change <otro>`) y, si hay commits de la configuración, decir que subirán, con aviso, con la publicación del cambio que ya no tenga delante documentos de otro cambio sin subir. NO DEBE proponer la orden de push de la rama, que subiría lo ajeno saltándose su guarda, ni publicar nunca los documentos de otro cambio. Esta negativa precede a `code_commits_unpublished`. Si los únicos documentos ajenos sin subir son commits de la configuración, el cambio que se publica es el dueño de los documentos más antiguos de la rama (H-152): `publish` NO DEBE negarse por ellos; DEBE subirlos en el mismo push que sus documentos y DEBE avisarlo en su salida con el aviso `config_commits_included` en `warnings` (código, etiqueta, un mensaje que nombra los commits y la ruta de la configuración y una continuación con la orden para revisarlos), en texto y en `--json`. Un commit de la configuración que toca también código sigue contando como código. La publicación acotada de las marcas (RF-PUB-13) NUNCA sube la configuración: se niega con `foreign_docs_unpublished` y su continuación lleva a la publicación ordinaria. La lista de rutas de documentación no cambia, de modo que el estado de publicación del status sigue aplicando la misma regla.

En el repositorio de specs de un `multirepo`, `publish` DEBE examinar además cada rama que el plan del cambio da en los repositorios de código y que existe en local: sus commits sin subir son los que no alcanza ninguna referencia remota existente de la propia rama, de la rama de la que sale, de la base del repositorio o de su integración (y, sin ninguna, la integración local). Todos esos commits cuentan como código: con alguno, `publish` DEBE negarse con `code_commits_unpublished` antes de subir, aunque el repositorio de specs no tenga nada que subir, nombrando cada repositorio con su rama y sus commits, e incluir la orden de push de cada rama. Una rama de código sin referencia con la que comparar DEBE dar `unpublished_range_unknown`. El estado de publicación del status DEBE aplicar la misma regla y proyectar `publication.state: code_unpublished` con esos commits y esas órdenes.

Tras un push correcto, la salida `--json` DEBE listar en `push.commits` los commits que subió y NO DEBE listarlos en `unpublishedCommits`, que queda para los commits que siguen sin subir cuando la publicación se niega.
(Previously: un commit sin subir de `axiom.yaml` siempre hacía negarse a `publish` con `foreign_docs_unpublished`, y su continuación pedía subirlo a mano aunque tuviera debajo documentos de otro cambio)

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
| Algún commit sin subir toca documentos de otro cambio (activo o archivado), con o sin commits de la configuración versionada `axiom.yaml` (H-112, H-152) | `foreign_unpublished` | `foreign_docs` y, si procede, `docs_uncommitted`, `code_commits` y `remote_branch_missing` | `foreignCommits`, `foreignChanges` y `foreignConfig` |
| Documentación sin confirmar | `pending` | `docs_uncommitted` y, si procede, `branch_ahead`, `remote_branch_missing` y `code_commits` | `invocation` |
| Más de 500 commits sin subir | `code_unpublished` | `range_too_big` | `pushCommand` |
| Algún commit sin subir toca rutas que no son documentación ni la configuración (código) y ninguno toca documentos de otro cambio | `code_unpublished` | `code_commits` y, si procede, `remote_branch_missing` | `pushCommand`, `codeCommits` (SHA cortos) y, si procede, `configCommits` |
| Solo commits de documentación, o de la configuración sin documentos de otro cambio (H-152), sin subir | `pending` | `branch_ahead` y, si procede, `remote_branch_missing` | `invocation` y, si procede, `configCommits` |
| Nada que confirmar ni subir | (campo ausente) | | |

- `pending`: la `invocation` DEBE ser idéntica, byte a byte, a `gateQuestion.publication.invocation` (RF-GAT-15) cuando ambas aparecen; en el momento de archivado es esa invocación más `--archive`.
- `code_unpublished` (estado informativo, decisión de producto D1): `publish` se negaría siempre con `code_commits_unpublished` (RF-PUB-04). Lleva `pushCommand` (`git -C <raíz> push origin <rama>:<rama>`, con las rutas citadas) solo para la persona y NO lleva `invocation`. Nadie DEBE ejecutarlo salvo la persona.
- `foreign_unpublished` (estado informativo, H-112): `publish` se negaría con `foreign_docs_unpublished` (RF-PUB-04) antes de confirmar nada, así que precede a la documentación sin confirmar. Un commit con alguna ruta ajena (la misma regla que `publish`: un fichero de la carpeta de otro cambio, de la carpeta archivada de otro cambio o `axiom.yaml`) es ajeno y NO DEBE contar en `codeCommits` aunque toque también código. Los commits de `axiom.yaml` solo son ajenos cuando el rango tiene también documentos de otro cambio. Lleva `foreignCommits` (SHA cortos), `foreignChanges` (los cambios que hay que publicar antes, cada uno con su propia `axiom sdd publish --change <otro>`) y `foreignConfig` (la ruta de la configuración, si algún commit la toca). NO DEBE llevar `pushCommand` ni `invocation`: la orden de push de la rama subiría lo ajeno saltándose su guarda.
- `configCommits` (H-152, con `pending` o `code_unpublished`): los commits sin subir de `axiom.yaml` cuando el rango no tiene documentos de otro cambio. `publish` los sube con este cambio y avisa, así que el status los proyecta como aviso previo; NO DEBEN contar en `codeCommits` salvo que toquen también código, ni hacer que el estado sea `foreign_unpublished`.
- `unavailable`: informativo; lleva el código y nunca hace fallar el status.
- Con documentación sin confirmar y commits de código a la vez, el estado es `pending` (con el motivo `code_commits`) para que `publish` confirme en local; el status siguiente proyecta `code_unpublished`.

**Exclusiones.** NO DEBE proyectarse `publication` cuando: no hay cambio seleccionado; el almacén de artefactos es `engram` o `none`; no se cumple (a) (sin aprobaciones, solo la compuerta `integration`, la fase de la primera compuerta abierta en curso, `continuous` sin `docs_publication: auto`, con un artefacto de planificación parcial o en la ventana de `apply`/`verify`); o el repositorio no tiene el remoto `origin` configurado (no hay publicación posible). La configuración de `origin` se lee con una consulta de solo lectura de la configuración; no se deduce de la ausencia de referencias remotas, porque un remoto añadido y aún no traído sí permite publicar.

**Multirepo.** En el repositorio de specs de un `multirepo`, la rama de publicación es su rama de integración in situ (RF-PUB-03) y el adelanto se mide contra `origin/<integración>`.

**Una sola lista de rutas.** La clasificación de una ruta como documentación, documento ajeno o código DEBE usar la misma lista cerrada de RF-PUB-01 y la misma regla de lo ajeno que `publish`, compuesta en un único punto y sin duplicarla. `kickoff.yaml` y `gates.yaml` son documentación; el estado local con punto de la raíz de la carpeta del cambio no lo es. Las carpetas sin seguimiento se evalúan fichero a fichero, no como una sola entrada de directorio. El comportamiento de `axiom sdd publish` NO DEBE cambiar.

(Previously: un commit sin subir de `axiom.yaml` siempre proyectaba `foreign_unpublished`, aunque el rango no tuviera documentos de otro cambio)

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

- **DADO** una compuerta aprobada y, en la rama publicada, commits sin subir con documentos de otro cambio `<otro>` (y quizá con `axiom.yaml`), con o sin documentación propia sin confirmar
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `foreign_unpublished` con el motivo `foreign_docs`, `foreignChanges` contiene `<otro>` (y `foreignConfig` es `axiom.yaml` si algún commit la toca) y `foreignCommits` lista esos commits
- **Y** no lleva `pushCommand` ni `invocation`, y esos commits no aparecen en `codeCommits`
- **Y** `axiom sdd publish --change <x>` se niega con `foreign_docs_unpublished` sin confirmar nada

#### Scenario: La configuración sin documentos de otro cambio proyecta `pending` con su aviso

- **DADO** una compuerta aprobada, documentación propia sin confirmar y, en la rama publicada, un commit sin subir que solo modifica `axiom.yaml`, sin documentos de otro cambio sin subir
- **CUANDO** se consulta el status
- **ENTONCES** `publication.state` es `pending` con `invocation` y `configCommits` lista ese commit
- **Y** el commit no aparece en `foreignCommits` ni en `codeCommits`
- **Y** `axiom sdd publish --change <x>` lo sube con el aviso `config_commits_included`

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

## Verificación en F7

- F7.3: al marcar el original como migrado (bajo `sdd.legacy_sources`), `publish` lo sube sin
  `code_commits_unpublished`.
- F7.3: con `axiom.yaml` encima de documentos pendientes, `publish` del cambio dueño de esos documentos lo sube y
  avisa (`config_commits_included`).

## Candidatos a hallazgo

- **Bloqueo mutuo entre dos cambios con documentos sin subir en la misma rama.** Si `main` del repositorio de
  specs tiene documentos sin subir de `y` y de `z`, `publish --change y` se niega nombrando `z` y
  `publish --change z` se niega nombrando `y` (`foreignTouching` marca todo commit de otro cambio,
  `internal/sddpublish/publish_foreign.go:25-53`): ninguno publica sin subir `main` a mano. Fuera del alcance de
  H-152, que solo cubre `axiom.yaml`.
- **El rebase de las rutas declaradas supone que el planning home es `<workspaceRoot>/openspec` dentro del
  repositorio que se publica** (`internal/docpaths/docpaths.go`, `workspaceRelative`). En un multirepo con
  `axiom.yaml` en la carpeta maestra, fuera del repositorio de specs, `technical_context.maintained` y
  `sdd.legacy_sources` se rebasarían como si el workspace fuera la raíz del repositorio de specs. Sin verificar con
  un caso real; KVP25 usa el puntero `.axiom-workspace` con `axiom.yaml` dentro de `Kvp.Spec`.

## Progreso

- Exploración completa; documento creado.
- T1, T2 y T3 implementadas con sus pruebas; `gofmt -l`, `go vet` de los paquetes tocados y `node --check` limpios
  en local. RED/GREEN, en la CI de la PR.
- T4: `axiom archive integrate --odd publicacion-legado` integró RF-PUB-01, RF-PUB-04 y RF-PUB-11 en
  `openspec/specs/sdd-docs-publication/spec.md` (sin identificadores provisionales).
- PR #504 abierta; primera CI en rojo por el trinquete de tamaños, corregido. Siguiente paso: `wait`, merge y `done`.

## Commits

- `fd0b590` T1 · H-144 — `fix(publish): el legado de sdd.legacy_sources es documentación del cambio`
- `e2c7a5f` T2 · H-152 — `fix(publish): la configuración sube con el cambio dueño de los documentos más antiguos`
- `74b542a` T3 · H-153b — `docs(publish): la ayuda de sdd publish dice que no consulta compuertas`
- `58d492b` T4 · cierre — `docs(odd): cierre de publicacion-legado con la spec viva de sdd-docs-publication`
- Corrección de CI (H-152, trinquete de tamaños): `refactor(publish): Publisher.Run no crece con el aviso de la configuración`.
  `TestProductionSizesDoNotGrow` falló porque `Publisher.Run` pasó de 217 a 223 líneas; vuelve a 217 sin tocar la
  línea base. Rama rebasada sobre `origin/main` (`8448c00`) antes de `wait`.
