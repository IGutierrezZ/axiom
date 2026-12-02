# ODD: Retirar los restos de la minería de skills (limpieza-restos-mineria)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/limpieza-restos-mineria.md`. Espejo Engram: `odd/limpieza-restos-mineria/tasks`.
> Rama: `inc/limpieza-restos-mineria` · worktree `C:\repos\axiom-wt\limpieza-restos-mineria\axiom`.

## Objetivo

Que no quede rastro vigente de la minería heurística de skills, que `skills-solo-autoskills` (PR #398) retiró del código y de los requisitos: ni en la prosa de la spec viva `autoskills`, ni en los comentarios y datos de prueba, ni en las dos skills del repositorio que generó el minero.

## Problema y porqué

- El delta de `axiom archive integrate` solo compone bloques `### Requirement:` (`internal/openspecdoc/compose.go`); el título, el Propósito y la sección `## 3. Capacidad: autoskill-heuristic-miner`, ya sin requisitos, siguieron hablando de la minería, y `openspec/INDEX.md` los repite.
- `internal/skillcheck` describe aún «el minero» y las «skills minadas» en sus comentarios, y dos pruebas usan `origin: mined` como dato.
- `skills/axiom-go-table-tests` y `skills/axiom-idiomatic-error-wrapping` (`origin: mined`) son producto del minero; el usuario decide borrarlas.

## Decisiones

- **Prosa de la spec a mano, como en los precedentes** `7137e0d7f` (retirar una capacidad vacía) y `deca09561` (cabecera y propósito): el delta no puede reescribirla. No cambia ningún requisito ni escenario, así que no hay `## Spec viva` ni integración. Las secciones 4 a 6 se renumeran a 3 a 5. `openspec/INDEX.md` se regenera con `axiom archive sync`.
- **Skills minadas borradas** (decisión del usuario, 2026-12-02), con su entrada en la sección gestionada de `AGENTS.md`, regenerada con `axiom skill index refresh`.
- **Datos de prueba:** `origin: mined` pasa a `origin: midudev`, el único origen que produce ahora el buzón.
- **Historia intacta:** `docs/plan/**`, `docs/archive/**`, `docs/redesign/mockups/**`, `odd/tasks/**` y `openspec/changes/archive/**` no se tocan.

## Alcance autorizado

`openspec/specs/autoskills/spec.md`, `openspec/INDEX.md`, `internal/skillcheck` (comentarios y pruebas), `internal/dashboard/dashboard_test.go`, `skills/axiom-go-table-tests`, `skills/axiom-idiomatic-error-wrapping` y la sección gestionada de skills de `AGENTS.md`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales con `go test` localizado en los paquetes tocados, `axiom skill check` y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 200 líneas, casi todas borrado. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Spec viva `autoskills`: título y Propósito sin minería, sección `autoskill-heuristic-miner` retirada y secciones renumeradas; `openspec/INDEX.md` regenerado. Ruta: inline.
- [x] T2 · `internal/skillcheck`: comentarios sin el minero; `origin: mined` → `midudev` en las pruebas de `skillcheck` y del dashboard. Ruta: inline.
- [x] T3 · Borrar las dos skills minadas y regenerar el índice de skills de `AGENTS.md`. Ruta: inline.

## Progreso y evidencia

- T1: título y Propósito sin minería (el Propósito nombra ahora la detección del stack de todos los repositorios), sección `autoskill-heuristic-miner` retirada y secciones 4 a 6 renumeradas a 3 a 5. `axiom archive sync --path <worktree>` regenera `openspec/INDEX.md`: solo cambian las tres líneas de `autoskills` y la hora. Requisitos y escenarios sin cambios (11 y 16). `go test ./internal/idmigration/ ./internal/livingdoc/ -count=1` ok. Commit: `5c4e6ace7`.
- T2: comentarios de `skillcheck.go` (paquete y perfil `Canonical`, que solo usa el test de assets embebidos) y de `frontmatter.go` sin el minero; `origin: midudev` en `TestCheckContentTabla` y `TestSkillsInboxEndpoints`. `go test ./internal/skillcheck/ ./internal/assets/ -count=1` ok; `go test ./internal/dashboard/ -run 'Skill|Inbox' -count=1` ok. Commit: `2b9cbd72e`.
- T3: borradas `skills/axiom-go-table-tests` y `skills/axiom-idiomatic-error-wrapping` (un `SKILL.md` cada una; solo las citaba `AGENTS.md`). `axiom skill index refresh` quita sus dos filas de la sección gestionada de `AGENTS.md`; el espejo de Engram del índice falla en el worktree por falta de configuración MCP, sin efecto en los ficheros. `axiom skill check --path <worktree>`: 29 skills, 0 errores, 0 avisos.

## Siguiente paso

PR y entrega.
