# ODD: Adopción de requisitos previos por áreas (adopcion-por-areas)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/adopcion-por-areas.md`. Espejo Engram: `odd/adopcion-por-areas/tasks`.
> Rama: `fix/adopcion-por-areas` · worktree `C:\repos\axiom-wt\adopcion-por-areas\axiom`.

Tipo: bug

## Objetivo

Que un proyecto con una spec previa grande (un documento de más de 2 MiB, cientos de requisitos, miles de ficheros Markdown) pueda adoptarla en OpenSpec **por áreas**: un cambio de adopción por documento o carpeta, cuyo `adopt check` solo exige la cobertura de ese origen. Corrige H-14, H-18 y H-32 de la prueba de migración KVP25 (sesión S05 del plan de correcciones, unidad U4a).

## Problema y porqué

- **H-14.** `axiom archive adopt scan` recorre siempre el repositorio entero. El documento principal (2,1 MB) no se inventaría por el tope de 2 MiB; al llegar a 2000 ficheros candidatos corta con un aviso que propone `--path`, que no acota nada; y mete como orígenes el contexto técnico, informes, planes y ADR (520 orígenes, 8043 unidades de ruido).
- **H-18.** `adopt check` exige la cobertura de todas las unidades del inventario. Adoptar un solo dominio da miles de fallos ajenos (`coverage`, `foreign_id_conflict`, `pattern_undeclared`). Además, un `Origen:` que cita un fichero fuera del inventario (el de 2,1 MB) se da por bueno sin cotejarlo con el inventario.
- **H-32.** El alta (`axiom ui`) propone un único cambio `adopcion-openspec` para todo el repositorio, justo el enfoque que H-18 muestra inviable.

## Decisiones

- Del triaje (`C:\repos\kvp25-migracion\PLAN-CORRECCIONES.md`, S05): adopción por origen con `--source <documento|carpeta>`; exclusión por defecto de `context/`, informes, planes y ADR, configurable; superar el tope da un error que explica cómo acotar.
- **`--source` es repetible** y se resuelve desde el workspaceRoot; debe existir y quedar dentro del workspace, fuera de `openspec/`, `odd/` y los demás directorios que el escaneo nunca recorre.
- **Un documento nombrado con `--source` siempre es origen** (si su extensión es admitida), aunque su nombre no case con el patrón de requisitos ni traiga identificadores, y admite hasta 32 MiB. Una carpeta se recorre con las reglas ordinarias y el tope de 2 MiB por fichero.
- **Exclusiones por defecto** (a cualquier profundidad, sin distinguir mayúsculas): `context`, `reports`, `informes`, `plans`, `planes`, `adr`, `adrs`, `decisions`; y las rutas declaradas en `technical_context` (`maintained` y `reference`). Siguen proponiéndose como candidatos a `technical_context`. Se configuran con `--exclude <ruta>` (repetible, añade) y `--no-default-excludes` (las desactiva). Una ruta nombrada con `--source` nunca queda excluida por ellas.
- **El tope de 2000 ficheros es un error** (`scan` sale con 1 y no escribe inventario), porque un inventario cortado da una cobertura falsamente completa. El hub usa el inventario parcial con el aviso.
- **El inventario guarda su alcance** en el campo aditivo `scope` (las rutas de `--source`); el formato `v1` no sube de versión. `check` limita así la cobertura, los IDs propios y la vigencia a ese alcance, repite `--source` en sus continuaciones y rechaza con `origin` un `Origen:` cuya ruta no es un origen del inventario.
- **Spec viva:** requisito nuevo de adopción por áreas (provisional en `openspec-adoption`) y RF-HUB-11 modificado (instrucción por áreas).

## Alcance autorizado

- `internal/adoption/` (escaneo e inventario), `internal/adoption/adoptcheck/`, `internal/cli/archive_adopt.go`, `internal/hub/init.go` e `internal/hub/detector.go`, con sus pruebas (y las de `internal/dashboard` que fijan el texto de la instrucción).
- Documentación: ayuda de `archive adopt`, `docs/manual-de-inicio.md`, la referencia `internal/assets/skills/sdd-spec/references/openspec-adoption.md` y la spec viva (`openspec-adoption`, `multi-project-hub`).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales con `go test` localizado (`-run`) en los paquetes tocados; `scripts/pre-pr-check.sh` antes de la PR; la suite entera, en la CI. Aun así, cada hallazgo se reproduce primero con una prueba que falla (RED), como pide el encargo. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 800 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base `c6b9b9d69` (v4.1.0); el código coincide con el del triaje.

- **H-14 confirmado.**
  - `internal/adoption/scan.go:18-20`: `maxFiles = 2000`, `maxFileSize = 2 << 20`.
  - `scan.go:109-113`: al superar el tope añade un aviso que sugiere `--path` y corta con `SkipAll`; el inventario parcial se devuelve sin error.
  - `scan.go:122-126`: un fichero de más de 2 MiB solo deja un aviso («divídelo o migra sus requisitos a mano»).
  - `scan.go:26-29`: solo excluye `openspec`, `.openspec`, `odd`, `.git`, `node_modules`, `vendor`, `testdata` y ocultos; nada de contexto, informes, planes o ADR. `technical_context` no se consulta.
  - `internal/cli/archive_adopt.go:115-125,186`: `--path` solo resuelve el workspaceRoot y `Scan` recibe la raíz entera; no hay `--source`.
- **H-18 confirmado.**
  - `internal/adoption/adoptcheck/check.go:391-417`: `checkCoverage` recorre todas las unidades de `inv.Sources`.
  - `check_ids.go:139-190`: `checkProjectIDs` (`pattern_undeclared`, `foreign_id_conflict`) también usa el inventario entero.
  - `check.go:346-412`: `checkOrigin` valida que la ruta y el ancla existan leyendo el fichero, pero no que la ruta sea un origen del inventario; `check_ids.go:84-91` solo marca `allCited = false` y omite `origin_id`.
  - Con el inventario escrito por un `scan --source`, la cobertura queda acotada sin tocar la regla; falta que el inventario recuerde el alcance para las continuaciones (`check.go:82`, `scanCommand` sin `--source`).
- **H-32 confirmado.** `internal/hub/init.go:453-460`: constante `AdoptionChange = "adopcion-openspec"` y una única orden sobre todo el repositorio. La fijan `internal/hub/init_test.go:29` e `internal/dashboard/projects_adoption_test.go:63`.
- **¿Dónde más pasa?**
  - `internal/hub/detector.go:157` e `internal/hub/init.go:327` llaman a `adoption.Scan` sobre la raíz y descartan cualquier error: con el tope convertido en error, el hub perdería el informe; se le pasa el inventario parcial con el aviso.
  - No hay otros recorridos con tope de ficheros en `internal/` (`SkipAll` solo en `scan.go`; `binarchive.MaxBinaryBytes` es otra cosa).
  - `adoptcheck.checkOrigin` lee el fichero citado sin tope de tamaño: no hay asimetría que corregir con el documento de 32 MiB.
- **La decisión del triaje sigue siendo válida.**

## Tareas

- [x] T1 · H-14: `scan --source`, exclusiones por defecto configurables y tope como error.
  - `adoption.Scan(root, ScanOptions)`: `Sources` (alcance), `Exclude`, `ContextPaths` (rutas de `technical_context`) y `NoDefaultExcludes`; error `*LimitError` con el inventario parcial al pasar de 2000 ficheros; documento nombrado hasta 32 MiB; aviso de más de 2 MiB con la orden `--source`.
  - Inventario con `scope` aditivo y `adoption.SourceFlags` para las continuaciones.
  - CLI: `--source` y `--exclude` (repetibles) y `--no-default-excludes`, solo en `scan`; texto con «Alcance:» y continuaciones que repiten `--source`.
  - Hub (`detector.go`, `init.go`): `adoptionSummary` resume el inventario parcial con el aviso del tope.
  - Documentación: ayuda de `archive adopt`, `docs/manual-de-inicio.md` y la referencia de adopción de `sdd-spec`.

  **Ruta:** inline (unidad acotada y ya entendida).
  **RED:** `go test ./internal/cli -run 'TestArchiveAdoptScan(Source|Excludes|Stops)'` falló antes del cambio: `flag provided but not defined: -source`; sin exclusiones salían `context/`, informes, planes y ADR como orígenes; el tope no daba error.
  **Evidencia:** `go test ./internal/adoption/...`, `./internal/cli -run TestArchiveAdopt`, `./internal/hub`, `./internal/dashboard -run 'Adopt|Detect|Init'`, `./internal/assets/...` y `./internal/components/sdd -run 'Adopt|Reference|Inject'` correctos; `gofmt` y `go vet` limpios.
  **Pruebas nuevas:** `internal/adoption/scan_source_test.go`, `internal/cli/archive_adopt_source_test.go`, `internal/hub/adoption_summary_test.go`; `TestScan_MasDe2000FicherosEsUnError` sustituye a la que exigía solo un aviso.
  **Commit:** `d6a2d0550`.
- [x] T2 · H-18: `check` limitado al alcance del inventario y `Origen:` fuera del inventario rechazado.
  - `CheckReport.Scope` (aditivo) con el alcance del inventario; el texto de `check` lo muestra.
  - `loadInventory` se lee antes de la procedencia, indexa las rutas de los orígenes y añade `--source` del alcance a las continuaciones que regeneran el inventario (`inventory_stale`, `pattern_undeclared`).
  - Nueva comprobación de procedencia: un `Origen:` cuya ruta existe pero no es un origen del inventario falla con `origin`; con alcance, la continuación amplía `--source`; sin alcance, propone adoptar ese origen por áreas.
  - La cobertura, `foreign_id_conflict` y `pattern_undeclared` ya se limitaban al inventario: con el de `scan --source` (T1) quedan acotados al origen elegido.
  - Ayuda de `check`, `docs/manual-de-inicio.md` y la referencia de adopción de `sdd-spec`.

  **Ruta:** inline.
  **RED:** `go test ./internal/adoption/adoptcheck -run 'TestCheck_(ConAlcance|OrigenFuera|Continuaciones)'` falló: el informe no llevaba alcance, un `Origen:` a `otros/requisitos-legado.md` (fuera del inventario) no daba ningún fallo y `inventory_stale` no repetía `--source`; `TestArchiveAdoptCheckWithSourceOnlyDemandsThatOrigin` falló sin la línea «Alcance:».
  **Evidencia:** `go test ./internal/adoption/...`, `./internal/cli -run TestArchiveAdopt` y `./internal/assets/...` correctos; `gofmt` y `go vet` limpios.
  **Pruebas nuevas:** `internal/adoption/adoptcheck/check_scope_test.go` y `TestArchiveAdoptCheckWithSourceOnlyDemandsThatOrigin`.
  **Commit:** `47f1e9f20`.
- [x] T3 · H-32: la instrucción del alta propone adoptar por áreas.
  - `adoptionInstructionFor(master, summary)` agrupa los orígenes en áreas (la carpeta de cada origen, o el documento si está en la raíz), enumera hasta 8 con el nombre de cambio propuesto (`adopcion-<área>`) y da la orden `scan --source <área> --change <cambio>` con un ejemplo concreto, `check` por área y el aviso de que un documento de más de 2 MiB es un área propia.
  - Se retira la constante `AdoptionChange` (`adopcion-openspec`), que ya no tiene uso.

  **Ruta:** inline.
  **RED:** `go test ./internal/hub -run TestInit` y `./internal/dashboard -run TestProjectsInitReturnsTheAdoption` fallaron con las expectativas nuevas (`--source docs --change adopcion-docs`, «por áreas», una entrada por área).
  **Evidencia:** `go test ./internal/hub` y `./internal/dashboard -run 'Adoption|ProjectsInit'` correctos; `gofmt` y `go vet` limpios.
  **Pruebas nuevas:** `TestInitAdoptionInstructionProposesOneChangePerArea`; ajustadas `TestInitReturnsTheAdoptionReportAndInstruction` y `TestProjectsInitReturnsTheAdoptionReportAndInstruction`.
  **Commit:** `162919415`.
- [x] T4 · Cierre: spec viva integrada con `axiom archive integrate --odd adopcion-por-areas`.
  - `openspec-adoption`: requisito nuevo de adopción por áreas (`prov:ADP:1`, numerado por la integración).
  - `multi-project-hub`: RF-HUB-11 modificado (instrucción por áreas).

  **Ruta:** inline.
  **Evidencia:** `axiom archive integrate --odd adopcion-por-areas --check` compuso las dos capacidades y asignó `prov:ADP:1 → RF-ADP-07` antes de la integración real.
  **Commit:** `f0dae3efb`.

## Spec viva

### Capacidad: openspec-adoption

```openspec
## ADDED Requirements

### Requirement: Adopción por Áreas con `adopt scan --source` (RF-ADP-07)

`axiom archive adopt scan` DEBE admitir `--source <documento|carpeta>`, repetible y relativo al workspaceRoot (o absoluto dentro de él), para inventariar solo esos orígenes y guardar sus rutas, ordenadas y sin repetir, en el campo aditivo `scope` del inventario (el formato `axiom.openspec-adoption-inventory/v1` no sube de versión; sin `--source` el campo no aparece). Una ruta de `--source` que no existe, sale del workspace (también por un enlace simbólico), es el workspace entero, está en un directorio que el escaneo nunca recorre (`openspec/`, `odd/`, ocultos o de dependencias) o es un fichero de una extensión no admitida DEBE rechazarse nombrando `--source` y sin escribir nada. Un documento nombrado con `--source` DEBE inventariarse siempre, aunque su nombre no case con el patrón de requisitos ni traiga identificadores, hasta 32 MiB; por encima, la orden DEBE fallar pidiendo dividirlo. Al recorrer carpetas, un fichero de más de 2 MiB NO DEBE inventariarse y su aviso DEBE dar la orden `--source` que lo inventaría.

Por defecto, `scan` NO DEBE recorrer los directorios `context`, `reports`, `informes`, `plans`, `planes`, `adr`, `adrs` ni `decisions` (a cualquier profundidad y sin distinguir mayúsculas), ni las rutas declaradas en `technical_context`, que siguen proponiéndose como candidatos a `technical_context`. `--no-default-excludes` DEBE desactivar esas exclusiones, `--exclude <ruta>` (repetible) DEBE añadir rutas excluidas y una ruta nombrada con `--source` NUNCA DEBE quedar excluida. Si el recorrido supera 2000 ficheros candidatos, `scan` DEBE terminar con error, sin escribir el inventario, y el error DEBE explicar cómo acotar con `--source` y `--exclude`; el informe del alta resume el inventario parcial con ese aviso.

Con un inventario que lleva `scope`, `axiom archive adopt check` DEBE exigir la cobertura, los identificadores propios (`pattern_undeclared`, `foreign_id_conflict`) y la vigencia solo de los orígenes de ese inventario, DEBE mostrar el alcance en su informe (`scope` en JSON) y DEBE repetir las banderas `--source` en las continuaciones que regeneran el inventario. Con o sin alcance, un `Origen:` cuya ruta existe pero no es un origen del inventario DEBE ser un fallo `origin` cuya continuación amplía el alcance (o, sin alcance, propone adoptar ese origen con `--source`). `check` NO DEBE admitir `--source`: el alcance lo fija el inventario.

#### Scenario: Un documento grande se adopta solo
- **DADO** un proyecto con `specs/funcional.md` de más de 2 MiB y otros orígenes en `docs/`
- **CUANDO** se ejecuta `axiom archive adopt scan --source specs/funcional.md --change adopcion-funcional`
- **ENTONCES** el inventario escrito tiene solo `specs/funcional.md`, con todas sus unidades, y `scope: [specs/funcional.md]`

#### Scenario: El contexto técnico, los informes, los planes y los ADR no son orígenes
- **DADO** un proyecto con requisitos en `docs/requisitos.md` y documentos con identificadores en `context/`, `artifacts/reports/`, `plans/` y `docs/adr/`
- **CUANDO** se ejecuta `adopt scan` sin `--source`
- **ENTONCES** el único origen es `docs/requisitos.md`
- **Y** con `--no-default-excludes` aparecen también los demás

#### Scenario: Superar el tope de ficheros es un error que explica cómo acotar
- **DADO** un proyecto con más de 2000 ficheros candidatos
- **CUANDO** se ejecuta `adopt scan --change <cambio>`
- **ENTONCES** la orden termina con error que nombra `--source` y `--exclude`
- **Y** no se escribe ningún fichero

#### Scenario: `check` con alcance solo exige ese origen
- **DADO** un inventario escrito con `--source docs/requisitos.md` y otra área del repositorio sin migrar, con identificadores en conflicto
- **CUANDO** se ejecuta `adopt check` con la delta que migra `docs/requisitos.md`
- **ENTONCES** la verificación se supera y el informe muestra el alcance

#### Scenario: Un `Origen:` fuera del inventario es un fallo
- **DADO** un inventario con alcance `docs/requisitos.md`
- **CUANDO** un requisito cita `Origen: otros/requisitos-legado.md#<ancla>`
- **ENTONCES** `check` informa un fallo `origin` con la orden que añade `--source otros/requisitos-legado.md` al alcance
```

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: El Alta de Proyecto Muestra el Informe de Adopción y la Instrucción (RF-HUB-11)

Tras el alta de un proyecto (`/api/projects/init`), el dashboard DEBE mostrar el informe de orígenes de migración y de candidatos a `technical_context` (RF-HUB-10) junto con la instrucción para lanzar la adopción desde el agente. La instrucción DEBE proponer adoptar **por áreas**, un cambio SDD por documento o carpeta y nunca un único cambio para todo el repositorio: DEBE enumerar las áreas (la carpeta de cada origen, o el propio documento si está en la raíz), hasta ocho, con el nombre de cambio que propone para cada una, y DEBE dar la orden `axiom archive adopt scan --path <maestra> --source <área> --change <cambio>` con un ejemplo concreto, la comprobación por área con `axiom archive adopt check` y que un documento de más de 2 MiB de los avisos se adopta como área propia con `--source`. El dashboard NO DEBE ejecutar modelos ni crear ningún cambio de adopción: solo muestra el informe y la instrucción. Con un informe sin orígenes NO DEBE mostrar la instrucción de adopción.

#### Scenario: Informe e instrucción por áreas tras el alta
- **DADO** un alta de proyecto cuyo directorio contiene el origen `docs/requisitos.md`
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard muestra el informe con el origen y una instrucción por áreas con `--source docs --change adopcion-docs`
- **Y** no se crea ningún cambio de adopción ni se ejecuta ningún modelo

#### Scenario: Varias áreas, un cambio por área
- **DADO** un alta con orígenes en `specs/dominio-a/`, `specs/dominio-b/` y `prd.md` en la raíz
- **CUANDO** el alta termina con éxito
- **ENTONCES** la instrucción enumera las tres áreas con su cambio propuesto
- **Y** no propone un único cambio para todo el repositorio

#### Scenario: Informe vacío
- **DADO** un alta de proyecto sin orígenes candidatos
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard no muestra la instrucción de adopción
```

## Verificación en F7

- Adoptar el área RF-DOC del documento de 2,1 MB con `axiom archive adopt scan --source <documento> --change <cambio>` y llegar a la compuerta `spec` sin fallos ajenos en `adopt check`.

## Candidatos a hallazgo

- (H-32, parte de UI) Al navegar a Ajustes, el modal «Adopción de requisitos previos» vuelve a aparecer superpuesto. Es del panel (`internal/dashboard/assets/js`), fuera del alcance de S05.
- `docs/manual-de-inicio.md:494` dice que `axiom archive adopt check` «no lee el patrón: sigue aplicando `REQ-<n>.<m>`», pero `internal/cli/archive_adopt.go:387` sí mide con el patrón declarado (`projectIDPattern`). Documentación desfasada.
- La tabla «Requerimientos de un vistazo» de `openspec/specs/openspec-adoption/spec.md` no recoge RF-ADP-07: `axiom archive integrate` compone los requisitos pero no mantiene esa tabla de resumen.

## Progreso

- T1 a T4 hechas. Siguiente paso: PR, CI, merge y `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ADP:1
    definitive: RF-ADP-07
    capability: openspec-adoption
    requirement: Adopción por Áreas con `adopt scan --source` (RF-ADP-07)
```
