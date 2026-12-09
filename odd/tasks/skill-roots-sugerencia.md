# ODD: la propuesta de `skill_roots` cubre todos los repositorios y un nivel de categoría (skill-roots-sugerencia)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/skill-roots-sugerencia.md`.
> Espejo de recuperación en Engram: topic `odd/skill-roots-sugerencia/tasks`, proyecto `axiom`.
> Rama `fix/skill-roots-sugerencia`, worktree `C:\repos\axiom-wt\skill-roots-sugerencia\axiom`.
> Origen: hallazgo C3 del plan de correcciones, citado como límite conocido en `docs/migracion-sdd-propio.md` (S13, PR #468).

Tipo: bug

## Objetivo

Que la nota de `setup` y `sync` que propone declarar `workspace.skill_roots` encuentre las skills propias de todos los repositorios del proyecto, también las agrupadas por categorías, para que quien migra un SDD previo no tenga que descubrir esas rutas a mano.

## Problema y porqué

Dos huecos confirmados en `projectSkillRootsNotes` (`internal/cli/project_skill_hints.go:65`):

1. **Solo mira specs y roles** (`internal/cli/project_skill_hints.go:73-78`). Ignora las entradas de `repositories:` (`internal/workspace/gitpolicy.go:66`, `WorkspaceConfig.Repositories`) y los repositorios de la carpeta maestra que no se declaran, como `repo-sdd-previo/` de la guía (`docs/migracion-sdd-propio.md:40` y `:58`: «no lo declares con `--role`»).
2. **Solo baja un nivel** (`holdsSkills`, `internal/cli/project_skill_hints.go:107-122`): `<raíz>/<skill>/SKILL.md`. Con `.github/skills/back/<skill>/SKILL.md` no hay propuesta.

El registro lee un solo nivel **a propósito** (`findAllSkillFiles`, `internal/skillregistry/registry.go:415-420`: sigue enlaces simbólicos y no indexa `SKILL.md` de ejemplos o fixtures anidados) y resuelve los nombres repetidos con su deduplicación de siempre (`internal/skillregistry/registry.go:230`). Una categoría declarada en `skill_roots` ya se registra (`internal/skillregistry/registry.go:91-95`); la guía lo recomienda (`docs/migracion-sdd-propio.md:123`). Por tanto, la parte «ni se registran» del hallazgo no es un defecto del registro: el defecto es que la nota no propone esas categorías.

## Decisiones

- **El registro no cambia.** La profundidad fija de un nivel es un precedente explícito; la nota propone cada carpeta de categoría por separado, que es justo lo que el registro sabe leer. Las colisiones de nombre entre categorías las sigue resolviendo la deduplicación del registro.
- **Repositorios examinados:** el de specs, los de rol, las entradas de `repositories:` y, solo en `multirepo`, cada carpeta directamente bajo la maestra que es un repositorio git (tiene `.git`, directorio o fichero). Sin la última, el caso de la guía seguiría sin cubrirse, porque el repositorio del SDD previo no se declara en ningún bloque. Las rutas absolutas, `.` y las que salen de la maestra se descartan, como hoy (`workspace.CleanSkillRoot`).
- **Carpetas examinadas en cada repositorio:** las de agente de siempre y, si el registro no la indexa ya (el repositorio no es el de specs ni uno de rol), `skills/`.
- **Nivel de categoría:** se propone la carpeta base si tiene skills directas y no está indexada ni declarada; además, cada subcarpeta sin `SKILL.md` propio que tiene skills directas y no está declarada. Un solo nivel de categoría, sin recursión.

## Alcance autorizado

`internal/cli/project_skill_hints.go`, su `_test.go`, `docs/migracion-sdd-propio.md`, `docs/manual-de-inicio.md` (sección de `skill_roots`), la spec viva RF-SKI-08 por integración y este documento. Fuera: `internal/hub`, `internal/skillregistry`.

## Modo TDD

Activo por el brief de la sesión (RED observado antes del arreglo). Runner: `go test ./internal/cli -run 'TestSetup.*SkillRoots'`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 250 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] **T1 · Todos los repositorios** (ruta: inline; unidad < 100 líneas). RED: `TestSetupOffersSkillRootsFromEveryProjectRepository` con una entrada de `repositories:` y un repositorio git no declarado bajo la maestra, ambos con skills. GREEN: lista de repositorios ampliada y `skills/` para los no indexados. Comprobación: `go test ./internal/cli -run 'TestSetup.*SkillRoots'`.
- [x] **T2 · Nivel de categoría** (ruta: inline; unidad < 100 líneas). RED: `TestSetupOffersSkillRootsPerCategory` con `.github/skills/back/<skill>/SKILL.md` y `.github/skills/front/<skill>/SKILL.md`. GREEN: propuesta por categoría. Comprobación: la misma.
- [x] **T3 · Documentación y cierre** (ruta: inline). Guía de migración (retirar el límite conocido), manual y `docs/skill-registry.md`; `axiom archive integrate --odd skill-roots-sugerencia`.

## Spec viva

### Capacidad: axiom-skills-index-governance

```openspec
## MODIFIED Requirements

### Requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)

En ámbito workspace, cuando la selección no nombra skills (`--skills` ni una lista persistida), `setup` y `sync` DEBEN leer `roles.*.tech` de `axiom.yaml` y omitir del conjunto por defecto las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` o `golang`, sin distinguir mayúsculas. Sin tecnologías declaradas, o sin `axiom.yaml` legible, DEBE instalarse el conjunto por defecto completo. Una lista de skills explícita NO DEBE filtrarse. Además, la salida de `setup` y `sync` DEBE proponer para `skill_roots` cada carpeta con skills (`<carpeta>/<skill>/SKILL.md`) que el registro no indexa y `workspace.skill_roots` no declara. Se examinan el repositorio de specs, los de rol, las entradas de `repositories:` y, en `multirepo`, cada repositorio git situado directamente bajo la carpeta maestra; en cada uno, las carpetas de agente (`.github/skills`, `.claude/skills`, `.agents/skills`, `.opencode/skills`, `.cursor/skills`, `.gemini/skills`, `.codex/skills`) y, si el repositorio no es el de specs ni uno de rol, `skills/`. Como el registro lee un solo nivel, las skills agrupadas por categorías (`<carpeta>/<categoría>/<skill>/SKILL.md`) DEBEN proponerse categoría a categoría. La propuesta es informativa: NO DEBE modificar `axiom.yaml`.

#### Scenario: Proyecto sin Go

- **DADO** un `axiom.yaml` cuyos roles declaran `tech: ["angular", "typescript"]` y `tech: ["dotnet"]`
- **CUANDO** se ejecuta `axiom setup` sin `--skills`
- **ENTONCES** no se instala `go-testing` y sí el resto del conjunto por defecto
- **Y** un `axiom sync` posterior tampoco lo instala

#### Scenario: Skills propias sin declarar

- **DADO** el mismo proyecto con `Front/.github/skills/front-tests/SKILL.md` y sin `skill_roots`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone declarar `Front/.github/skills` en `workspace.skill_roots`
- **Y** con la ruta ya declarada no hay propuesta

#### Scenario: Repositorios que no son de rol

- **DADO** un multirepo con `Tools/skills/lint/SKILL.md`, donde `Tools` solo figura en `repositories:`, y con `Legacy/.agents/skills/dominio/SKILL.md`, donde `Legacy` es un repositorio git bajo la maestra que no se declara
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `Tools/skills` y `Legacy/.agents/skills`

#### Scenario: Skills agrupadas por categorías

- **DADO** un repositorio con `.github/skills/back/api/SKILL.md` y `.github/skills/front/ui/SKILL.md`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `<repositorio>/.github/skills/back` y `<repositorio>/.github/skills/front`, y no `<repositorio>/.github/skills`
```

## Progreso

- Exploración y documento creados.
- T1 y T2: RED observado (falta `Tools/skills`; falta `Back/.github/skills/back`) y GREEN con `go test ./internal/cli -run 'TestSetup.*SkillRoots'` (4 pruebas en verde).
- T3: documentación actualizada y spec viva RF-SKI-08 integrada (`axiom archive integrate --odd`).

## Commits

- T1: `835d5c4e3` fix(cli): proponer skill_roots en todos los repositorios del proyecto
- T2: `cd694c861` fix(cli): proponer skill_roots por categoría de skills
- T3: commit de documentación y cierre (este)

## Fuera de alcance

- Las carpetas de agente de la propia maestra con skills agrupadas por categorías: el registro las lee en un nivel y la nota no las examina.
