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
- [ ] **T2 · H-152** — la configuración sube con el cambio sin documentos ajenos delante, con aviso
  `config_commits_included`; status (`configCommits`, `pending`); continuación de `foreign_docs_unpublished` y del
  panel; pruebas; spec viva RF-PUB-04 y RF-PUB-11; contrato del status. Ruta: inline.
- [ ] **T3 · H-153b** — la ayuda de `sdd publish` dice que no consulta compuertas y publica los documentos tal como
  están; prueba de la ayuda. Ruta: inline.
- [ ] **T4 · Cierre** — `axiom archive integrate --odd publicacion-legado`.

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

## Commits
