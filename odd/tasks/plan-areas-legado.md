# ODD: plan de áreas de adopción desde el legado (S24)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/plan-areas-legado.md`.
> Espejo de recuperación en Engram: topic `odd/plan-areas-legado/tasks`, proyecto `axiom`.

Ronda 2 de correcciones tras la prueba de migración KVP25. Hallazgos: **H-32** y **H-97** (fusionados en el triaje; decisión: mejorar, P2).

## Objetivo

Que el plan de adopción por áreas que el alta (CLI y UI) propone tras registrar un proyecto sea usable en un repositorio con mucho legado: parte de `sdd.legacy_sources` y de los documentos de primer nivel, excluye incrementos, bugs, prompts y artefactos, propone un área por sección H2 con `--source <doc>#<ancla>` y el cambio `adopcion-<sección>`, y el modal lo muestra agrupado por documento.

## Problema y porqué

- El modal de la copia UI de KVP25 propuso 443 áreas, 1232 fuentes y 13 909 unidades, con `specs/increments/*`, `specs/bugs/*`, `CHANGELOG`, `Checklist`, prompts y artefactos, y aun así tocó el tope de 2000 ficheros (H-97).
- La instrucción del alta agrupa por carpeta: un área por carpeta de origen, que con miles de incrementos es inservible (H-32 quedó parcial).

## Exploración

- `internal/hub/detector.go:446-456`: `adoptionSummary(root)` llama a `adoption.Scan(root, adoption.ScanOptions{})`, que recorre el árbol entero con las exclusiones por defecto; no lee `sdd.legacy_sources` ni excluye incrementos ni bugs. Con el tope (`internal/adoption/scan.go:22`, `maxFiles = 2000`) devuelve el inventario parcial y el aviso del `LimitError`. Lo llaman el detector (`internal/hub/detector.go:158`) y el alta (`internal/hub/init.go:335`).
- `internal/adoption/scan.go:420-466`: el recorrido cuenta como candidato todo `.md`/`.txt`/binario, y es origen cualquier texto con identificadores ajenos (`foreignIDPattern`, `scan.go:46`): un incremento o un bug que cita `US-…` es origen. Causa confirmada en `main` (`58299f0a1`).
- `internal/hub/init.go:490-505`: `adoptionAreas` agrupa por `path.Dir` del origen (un área por carpeta) y `adoptionAreaChange` (`init.go:509-526`) deriva el cambio de la ruta de la carpeta. `adoptionInstructionFor` (`init.go:466-485`) enumera hasta 8 áreas con `--source <área>`.
- `internal/dashboard/assets/js/core/projectform.js:164-186` (`adoptionPanel`) y `internal/dashboard/assets/js/projects.js:744-769` (`showAdoptionPanel`): el modal pinta la lista plana de orígenes con sus unidades. Las líneas del plan (`projects.js:644-668`) se movieron con S25.
- S14 (`adopcion-secciones`, fusionada) añadió `--source documento#ancla`: `resolveSources` (`scan.go:186-282`) y `SectionUnits`/`sectionEnd` (`internal/adoption/section.go:72-106`); las unidades llevan su nivel (`inventory.go:64-72`, `level`, no serializado). `legacySources` (`scan.go:179`) no admite anclas.
- En el alta, `sdd.legacy_sources` solo existe si el `axiom.yaml` ya existía o se conserva: se lee con `workspace.ReadDeclarations(configPath)` (`internal/workspace/loader.go:144`), campo `SDD.LegacySources` (`internal/workspace/sdd.go:27`).
- Mismo patrón en el resto del repositorio: el otro consumidor del recorrido completo es `axiom archive adopt scan` sin `--source` (`internal/cli/archive_adopt.go`), que es deliberado (inventario de un cambio, con `--source` para acotar) y queda fuera. `walkLegacy` (`internal/adoption/legacy.go:36`) recorre `legacy_sources` entero para reservar números (H-96, otra sesión).
- La decisión del triaje sigue valiendo: «Debe partir de `sdd.legacy_sources` y de los documentos de primer nivel, excluir incrementos y bugs y proponer áreas por sección cuando el diseño de H-95 lo permita» (`TRIAJE.md`, fila H-32); S14 ya lo permite.
- H-120 (`upsertWorkspace` pisa nombre y topología): no se roza.

## Decisiones

- **Plan del legado (`adoption.Plan`).** Ámbitos: las entradas de `sdd.legacy_sources` si se declaran; si no, la raíz del workspace. Un documento declarado es siempre origen. En cada carpeta se toman los **documentos de primer nivel**: los orígenes que están directamente en ella; si una carpeta (que no sea la raíz del workspace) tiene alguno, no se baja a sus subcarpetas; si no tiene ninguno, se baja. La raíz siempre baja (sus `README` no tapan `specs/`). Así no se recorre el árbol de incrementos y el tope no se toca.
- **Exclusiones del plan.** Además de las de `adopt scan` (ocultas, `openspec/`, `odd/`, `context/`, informes, planes, ADR…), las carpetas `increments`, `incrementos`, `bugs`, `prompts`, `artifacts` y `artefactos` (y sus singulares) y los ficheros cuyo nombre contiene `changelog`, `checklist` o `prompt`.
- **Documentos grandes.** El plan lee los documentos de primer nivel hasta 32 MiB (el límite de un documento nombrado con `--source`), en lugar de solo avisar de los de más de 2 MiB: así el documento grande de requisitos también se parte en áreas.
- **Áreas (`adoption.PlanAreas`).** Un área por sección H2 de cada documento Markdown, con `--source <doc>#<ancla>` y sus unidades (la H2 y sus H3). Un documento sin H2, o binario, es un área entera. Cambio propuesto: `adopcion-<ancla>`; si dos áreas darían el mismo nombre, se antepone el nombre del documento, y si aún coinciden, un sufijo numérico.
- **Detector.** Usa el mismo plan sin `legacy_sources` (no lee configuración: la carpeta aún no está dada de alta).
- **Modal.** Agrupa por documento: cada documento con sus áreas (título, `--source` y cambio).

## Alcance autorizado

- `internal/adoption` (nuevo `plan.go` y pruebas), `internal/hub` (`detector.go`, `init.go`, `types.go` y pruebas), `internal/dashboard/assets/js/core/projectform.js`, `internal/dashboard/assets/js/projects.js`, `internal/dashboard/assets/css` si hace falta, `internal/dashboard/jstest/projectform.test.mjs`, este documento y la spec viva (`openspec/specs/multi-project-hub/spec.md` vía `axiom archive integrate --odd`).

## Modo TDD

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, Cortex XDR). RED y GREEN de Go se comprueban en la CI de la PR. Localmente: `gofmt -l`, `go vet` de los paquetes tocados, `bash scripts/deadcode-ratchet.sh` y `node --test internal/dashboard/jstest/projectform.test.mjs`.

## Entrega

- `single-pr`, un commit por tarea. PR a mano (`gh pr create`), `wait`, merge con merge commit y `done`.

## Tareas

- [x] **T1 · H-97: plan de orígenes desde el legado** — `adoption.Plan` (legacy_sources, documentos de primer nivel, exclusiones de trabajo, hasta 32 MiB) y `adoptionSummary` del alta y del detector sobre él. Ruta: inline (unidad única, sin motivo de delegación). Pruebas: `internal/adoption/plan_test.go`, `internal/hub/adoption_summary_test.go`.
- [x] **T2 · H-32: áreas por sección H2** — `adoption.PlanAreas`, `InitResult.AdoptionAreas` y la instrucción con `--source <doc>#<ancla>` y `adopcion-<sección>`. Ruta: inline. Pruebas: `internal/adoption/plan_test.go`, `internal/hub/init_test.go`.
- [x] **T3 · H-32/H-97: modal agrupado por áreas y cierre** — `adoptionPanel` y `showAdoptionPanel` agrupan por documento; spec viva integrada con `axiom archive integrate --odd plan-areas-legado`. Ruta: inline. Pruebas: `internal/dashboard/jstest/projectform.test.mjs`.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: El Detector del Hub Propone Orígenes de Migración y Candidatos a Contexto Técnico (RF-HUB-10)

El detector del hub DEBE reconocer, además de `openspec/` y `.openspec/`, los orígenes candidatos de requisitos previos de un directorio y los candidatos a `technical_context`, sin escribir ningún fichero ni modificar `axiom.yaml`. Los orígenes DEBEN salir del plan de adopción del legado: las entradas de `sdd.legacy_sources` cuando se declaran y, si no, los documentos de primer nivel del directorio, es decir, los orígenes que están directamente en una carpeta, sin bajar a las subcarpetas de una carpeta que ya tiene alguno (la raíz siempre baja). El plan NO DEBE recorrer las carpetas de incrementos, bugs, prompts ni artefactos (`increments`, `incrementos`, `bugs`, `prompts`, `artifacts`, `artefactos` y sus singulares) ni proponer ficheros cuyo nombre contenga `changelog`, `checklist` o `prompt`, además de las exclusiones por defecto de `axiom archive adopt scan`. Un documento de primer nivel de hasta 32 MiB DEBE inventariarse entero. El resultado DEBE exponerse al alta de proyecto como un informe con los orígenes, el recuento de unidades y los candidatos a `maintained` y a `reference`. Un directorio sin orígenes candidatos DEBE producir un informe vacío sin error.

#### Scenario: El detector propone orígenes
- **DADO** un directorio con `docs/requisitos.md` y sin `openspec/specs/`
- **CUANDO** se ejecuta el detector del hub
- **ENTONCES** el informe lista `docs/requisitos.md` como origen candidato con su recuento de unidades
- **Y** no se escribe ningún fichero

#### Scenario: El plan no entra en incrementos ni bugs
- **DADO** un directorio con `specs/01_requisitos.md`, `specs/CHANGELOG.md`, `specs/increments/US-1/requisitos.md` y `specs/bugs/BUG-1.md`, todos con identificadores ajenos
- **CUANDO** se ejecuta el detector
- **ENTONCES** el único origen es `specs/01_requisitos.md`
- **Y** el informe no avisa del límite de ficheros

#### Scenario: El plan parte de `sdd.legacy_sources`
- **DADO** un alta sobre un `axiom.yaml` que declara `sdd.legacy_sources` con la carpeta `legado` y el directorio tiene también `docs/requisitos.md`
- **CUANDO** el alta termina con éxito
- **ENTONCES** los orígenes del informe son solo los documentos de primer nivel de `legado`

#### Scenario: El detector propone candidatos a contexto técnico
- **DADO** un directorio con documentación técnica y sin `technical_context:` en `axiom.yaml`
- **CUANDO** se ejecuta el detector
- **ENTONCES** el informe propone candidatos a `maintained` y a `reference`
- **Y** `axiom.yaml` no se modifica

#### Scenario: Sin orígenes candidatos
- **DADO** un directorio sin documentación de requisitos
- **CUANDO** se ejecuta el detector
- **ENTONCES** el informe de migración está vacío y no hay error

### Requirement: El Alta de Proyecto Muestra el Informe de Adopción y la Instrucción (RF-HUB-11)

Tras el alta de un proyecto (`/api/projects/init`), el dashboard DEBE mostrar el informe de orígenes de migración y de candidatos a `technical_context` (RF-HUB-10) junto con la instrucción para lanzar la adopción desde el agente. El alta DEBE proponer un área por sección H2 de cada origen Markdown, identificada por `<documento>#<ancla>`, y un área por documento entero cuando el origen no tiene secciones H2 o no es Markdown; cada área lleva su título, su recuento de unidades y el cambio propuesto `adopcion-<sección>` (o `adopcion-<documento>` para un documento entero), con el nombre del documento antepuesto cuando dos áreas darían el mismo cambio. La instrucción DEBE proponer adoptar **por áreas**, un cambio SDD por área y nunca un único cambio para todo el repositorio: DEBE enumerar las áreas, hasta ocho, con el cambio de cada una, y DEBE dar la orden `axiom archive adopt scan --path <maestra> --source <área> --change <cambio>` con un ejemplo concreto, la comprobación por área con `axiom archive adopt check` y que un documento de los avisos se adopta como área propia con `--source`. El dashboard DEBE mostrar las áreas agrupadas por documento. El dashboard NO DEBE ejecutar modelos ni crear ningún cambio de adopción: solo muestra el informe y la instrucción. Con un informe sin orígenes NO DEBE mostrar la instrucción de adopción.

#### Scenario: Informe e instrucción por áreas tras el alta
- **DADO** un alta de proyecto cuyo directorio contiene el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard muestra el informe con el origen y una instrucción por áreas con `--source 'docs/requisitos.md#rf-001-alta-de-usuario' --change adopcion-rf-001-alta-de-usuario` (el `#` va entrecomillado para la shell)
- **Y** no se crea ningún cambio de adopción ni se ejecuta ningún modelo

#### Scenario: Varias áreas, un cambio por área
- **DADO** un alta con orígenes en `specs/dominio-a/`, `specs/dominio-b/` y `prd.md` en la raíz
- **CUANDO** el alta termina con éxito
- **ENTONCES** la instrucción enumera las áreas de los tres documentos con su cambio propuesto, sin repetir ningún nombre de cambio
- **Y** no propone un único cambio para todo el repositorio

#### Scenario: El modal agrupa por documento
- **DADO** un informe con áreas de dos documentos
- **CUANDO** el dashboard muestra el modal de adopción
- **ENTONCES** cada documento aparece una vez con sus áreas debajo

#### Scenario: Informe vacío
- **DADO** un alta de proyecto sin orígenes candidatos
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard no muestra la instrucción de adopción
```

## Candidatos a hallazgo

- **Preámbulo fuera de las áreas H2.** Las unidades anteriores a la primera H2 de un documento (la H1 y su introducción) no caen en ningún área `doc#ancla`. Si citan identificadores ajenos, tras adoptar todas las áreas `adopt status` seguiría viéndolas pendientes. Evidencia: `internal/adoption/plan.go` (`PlanAreas` solo toma `level == 2`) y `internal/adoption/section.go:72` (`sectionEnd`). Decidir si el preámbulo es un área propia (`--source doc#<ancla-h1>` abarca todo el documento) o se descarta.
- **`propuestas/` no se excluye por nombre.** H-97 cita propuestas entre lo que sobraba; el plan solo excluye incrementos, bugs, prompts y artefactos (alcance de la ficha). Las propuestas que cuelgan de un incremento ya quedan fuera; una carpeta `propuestas/` de primer nivel con identificadores entraría. Evidencia: `internal/adoption/plan.go` (`planWorkDirs`).

## Progreso

- 2026-12-10: exploración hecha y documento creado.
- 2026-12-10: T1 hecha (`8ea9441e9`). Local: `gofmt -l` y `go vet ./internal/adoption/ ./internal/hub/` limpios; RED/GREEN de Go en la CI de la PR.
- 2026-12-10: T2 hecha (`85e6335b9`). `go vet` de `internal/adoption`, `internal/hub` e `internal/dashboard` y `gofmt -l` limpios; se actualiza la prueba del panel `internal/dashboard/projects_adoption_test.go` a la instrucción por secciones.
- 2026-12-10: T3 hecha (`4edd4845b`). `node --test internal/dashboard/jstest/projectform.test.mjs`: 14/14 en verde; `node --check` de `projects.js` limpio; `go vet ./internal/dashboard/` limpio; `axiom archive integrate --odd plan-areas-legado` compuso `multi-project-hub` (RF-HUB-10 y RF-HUB-11 modificados).
- 2026-12-10: ajuste del trinquete de tamaños (`TestProductionSizesDoNotGrow`): el informe de adopción sale de `Initializer.Init` a `initAdoptionReport`; `Init` baja de 191 a 181 líneas y `.size-baseline.txt` baja con él. `gofmt` y `go vet ./internal/hub/` limpios.
- 2026-12-10: CI de la PR #491 (`0dd39deb1`): `Go Tests (rest)` falló en `TestInitReturnsTheAdoptionReportAndInstruction` (`internal/hub/init_test.go:33`) y `TestProjectsInitReturnsTheAdoptionReportAndInstruction` (`internal/dashboard/projects_adoption_test.go:65`): `pathquote.ShellWord` entrecomilla el `#` del `--source` y las pruebas lo esperaban sin comillas; se corrigen las pruebas y el escenario de RF-HUB-11 (reintegrado). CodeQL señaló tres `go/path-injection` en `internal/adoption/plan.go` (`os.ReadDir`, `os.Stat`, `os.ReadFile`); el plan pasa cada ruta por `pathsafe.LocalPath`, la barrera modelada en `.github/codeql/extensions/axiom-pathsafe`, antes de tocar disco. `go vet ./internal/adoption/` y `gofmt` limpios.

## Siguiente paso

- PR, CI, merge y `done`.
