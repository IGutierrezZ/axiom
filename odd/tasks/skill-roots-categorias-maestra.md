# ODD: la propuesta de `skill_roots` cubre las categorías de la carpeta maestra (skill-roots-categorias-maestra)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/skill-roots-categorias-maestra.md`.
> Espejo de recuperación en Engram: topic `odd/skill-roots-categorias-maestra/tasks`, proyecto `axiom`.
> Rama `fix/skill-roots-categorias-maestra`, worktree `C:\repos\axiom-wt\skill-roots-categorias-maestra\axiom`.
> Origen: candidato fuera de alcance de `odd/tasks/skill-roots-sugerencia.md` (C3, PR #470).

Tipo: bug

## Objetivo

Que la nota de `setup` y `sync` proponga para `workspace.skill_roots` las skills agrupadas por categorías en las carpetas de skills de la propia carpeta maestra.

## Problema y porqué

El registro indexa las carpetas de skills de la maestra (`skills/` y las de cada agente) a un solo nivel (`internal/skillregistry/registry.go:82-114` y `:415-420`). Con `<maestra>/.github/skills/back/<skill>/SKILL.md` la skill no se indexa, y la nota tampoco la propone. `projectSkillRepos` (`internal/cli/project_skill_hints.go`) solo examina repositorios, y en monorepo-embedded el de specs es `.`, que `workspace.CleanSkillRoot` descarta.

## Decisiones

- La maestra se examina en todas las topologías: el registro lee sus carpetas de skills en cualquiera de ellas.
- Carpetas examinadas: `skills/` y las carpetas de agente de la nota (`agentSkillDirs`). Las skills directas ya las indexa el registro: solo se proponen las categorías (`<carpeta>/<categoría>`), con la misma regla que en los repositorios (subcarpeta sin `SKILL.md` propio y con skills directas, un solo nivel).
- El registro no cambia.

## Alcance autorizado

`internal/cli/project_skill_hints.go`, su `_test.go`, `docs/manual-de-inicio.md`, `docs/skill-registry.md`, `docs/migracion-sdd-propio.md` si lo cita, la spec viva RF-SKI-08 por integración y este documento.

## Modo TDD

Activo, como en la feature de origen (RED observado antes del arreglo). Runner: `go test ./internal/cli -run 'TestSetup.*SkillRoots'`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 120 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] **T1 · Categorías de la maestra** (ruta: inline; unidad < 100 líneas). RED: `TestSetupOffersSkillRootsForMasterCategories` con `<maestra>/.github/skills/back/<skill>/SKILL.md`, `<maestra>/skills/dominio/<skill>/SKILL.md` y una skill directa en `<maestra>/.claude/skills`. GREEN: la nota examina la maestra y propone solo categorías. Comprobación: `go test ./internal/cli -run 'TestSetup.*SkillRoots'`.
- [x] **T2 · Documentación y cierre** (ruta: inline). Manual y `docs/skill-registry.md`; `axiom archive integrate --odd skill-roots-categorias-maestra`.

## Spec viva

### Capacidad: axiom-skills-index-governance

```openspec
## MODIFIED Requirements

### Requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)

En ámbito workspace, cuando la selección no nombra skills (`--skills` ni una lista persistida), `setup` y `sync` DEBEN leer `roles.*.tech` de `axiom.yaml` y omitir del conjunto por defecto las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` o `golang`, sin distinguir mayúsculas. Sin tecnologías declaradas, o sin `axiom.yaml` legible, DEBE instalarse el conjunto por defecto completo. Una lista de skills explícita NO DEBE filtrarse. Además, la salida de `setup` y `sync` DEBE proponer para `skill_roots` cada carpeta con skills (`<carpeta>/<skill>/SKILL.md`) que el registro no indexa y `workspace.skill_roots` no declara. Se examinan el repositorio de specs, los de rol, las entradas de `repositories:` y, en `multirepo`, cada repositorio git situado directamente bajo la carpeta maestra; en cada uno, las carpetas de agente (`.github/skills`, `.claude/skills`, `.agents/skills`, `.opencode/skills`, `.cursor/skills`, `.gemini/skills`, `.codex/skills`) y, si el repositorio no es el de specs ni uno de rol, `skills/`. En la propia carpeta maestra, en cualquier topología, se examinan `skills/` y esas carpetas de agente. Como el registro lee un solo nivel, las skills agrupadas por categorías (`<carpeta>/<categoría>/<skill>/SKILL.md`) DEBEN proponerse categoría a categoría; en la maestra solo se proponen categorías, porque el registro ya indexa sus skills directas. La propuesta es informativa: NO DEBE modificar `axiom.yaml`.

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

#### Scenario: Categorías en la carpeta maestra

- **DADO** una carpeta maestra con `.github/skills/back/api/SKILL.md`, `skills/dominio/reglas/SKILL.md` y `.claude/skills/doc/SKILL.md`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `.github/skills/back` y `skills/dominio`
- **Y** no propone `.claude/skills`, que el registro ya indexa
```

## Progreso

- Exploración y documento creados.
- T1: RED observado (falta `.github/skills/back`) y GREEN con `go test ./internal/cli -run 'TestSetup.*SkillRoots'` (5 pruebas en verde). El propio repositorio no tiene categorías en sus carpetas de skills: sin propuestas nuevas.
- T2: manual y `docs/skill-registry.md` actualizados; spec viva RF-SKI-08 integrada (`axiom archive integrate --odd`).

## Commits

- T1: `f1b9fed69` fix(cli): proponer skill_roots para las categorías de la carpeta maestra
- T2: commit de documentación y cierre (este)
