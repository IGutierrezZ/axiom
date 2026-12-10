# ODD: sugerencias de skills del proyecto (skills-sugerencias)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/skills-sugerencias.md`. Espejo Engram: `odd/skills-sugerencias/tasks`.
> Rama: `inc/skills-sugerencias` · worktree `C:\repos\axiom-wt\skills-sugerencias\axiom` · base `origin/main` `58299f0a1`.
> Sesión S21 de la ronda 2 de correcciones tras la prueba de migración KVP25 (hallazgos H-99, H-73 y H-74).

## Objetivo

Que la propuesta de `workspace.skill_roots` de `setup` y `sync` y el diagnóstico de `doctor` digan solo lo que hace falta:

- **H-99.** `setup` y `sync` no proponen carpetas cuyas skills ya indexa el registro por nombre (copias en `.agents/skills` o `.claude/skills` de skills ya declaradas).
- **H-73.** Las carpetas de agente de los repositorios de rol (`.github/skills`, etc.) se incorporan al registro por `skill_roots`, que queda documentado como camino oficial (decisión justificada abajo).
- **H-74.** `doctor` avisa cuando la lista `--skills` explícita guardada instala skills de stack que ningún `roles.*.tech` pide, sin filtrar la orden.

## Alcance y restricciones

- Toca `internal/cli/project_skill_hints.go`, `internal/skillregistry/registry.go`, `internal/components/skills/stack.go`, `internal/cli/doctor_project.go`, un fichero nuevo para la comprobación de `doctor`, `internal/doctor/doctor.go` (ID y remedio), sus pruebas y la documentación (`docs/manual-de-inicio.md`, `docs/skill-registry.md`, `docs/usage.md`).
- No toca `internal/cli/doctor_workspace.go`.
- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, Cortex XDR): RED y GREEN se observan en la CI de la PR. Localmente, `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.
- Fixtures sintéticos; ningún dato de KVP25.
- TDD: activo por convención del repositorio (prueba antes que código); fuente: instrucciones de la sesión coordinadora; ejecutor: CI (`go test` del paquete `internal/cli`, `internal/components/skills`). El RED no se puede observar en local: se deja razonado con `ruta:línea` y se confirma el GREEN en la CI.
- Entrega `single-pr`, un commit por tarea. Ruta: todo inline (unidades pequeñas, sin disparador de delegación).

## Exploración (en `58299f0a1`)

### H-99 · propuestas duplicadas de `skill_roots`

- Causa confirmada: `internal/cli/project_skill_hints.go:154-158` descarta un candidato solo si su ruta está declarada (`declared`, `:120-123`). No mira qué skills contiene: una copia en `Kvp.Sdd/.agents/skills` o `.claude/skills` de skills ya indexadas desde `Kvp.Sdd/.github/skills/{back,front,shared}` (declaradas) se propone igual. Tampoco evita proponer dos carpetas sin declarar que son copia una de la otra.
- El registro deduplica por nombre (`internal/skillregistry/registry.go:507-535`, `dedupeBySkillName`): una carpeta cuyas skills ya están todas indexadas por nombre no añade nada al índice; declararla solo cambiaría qué copia gana.
- Lo indexado en el proyecto sale de `ProjectSkillDirs` (`registry.go:74-138`), con un escaneo de un nivel (`findAllSkillFiles`, `registry.go:421-441`) y las exclusiones de `LoadSkill` (`registry.go:355-368`). Las skills de usuario (`UserSkillDirs`) no cuentan: una copia del proyecto sí aporta al índice compartido aunque exista una global con el mismo nombre (la copia del proyecto gana en `dedupeBySkillName`).
- RED razonado: con `skill_roots: ["Legacy/.github/skills/back"]` y copias de `api` en `Legacy/.agents/skills` y `Legacy/.claude/skills`, `projectSkillRootsNotes` propone `Legacy/.agents/skills` y `Legacy/.claude/skills` (`project_skill_hints.go:135-158`); la prueba nueva exige que no lo haga.
- ¿Dónde más? `projectSkillRootsNotes` es el único que propone raíces (`runProjectInstall` y `runProjectSync`, `project_skill_hints.go:218-235`). Las pruebas existentes usan el mismo `name: demo` en todas las skills (`project_skill_hints_test.go:90,124,156`): con la corrección, la segunda carpeta con `demo` ya no se propondría, así que los fixtures pasan a nombres distintos (el nombre era arbitrario).
- Decisión del triaje (mejorar, omitir raíces cuyas skills ya están indexadas por nombre): válida. Se precisa que, entre dos candidatas sin declarar con las mismas skills, se propone la primera en el orden de examen.

### H-73 · carpetas de agente de los repositorios de rol

- Estado: en multirepo el registro solo lee `skills/` del repositorio de specs y de cada repositorio de rol (`registry.go:116-137`); las carpetas de agente solo se leen en la carpeta maestra (`registry.go:98-114`). `setup` y `sync` ya proponen declarar en `skill_roots` las de los repositorios (`project_skill_hints.go:131-138`, RF-SKI-08).
- Se elige la segunda vía del plan: **`skill_roots` como camino oficial, documentado**, sin leer `.github/skills` de los repositorios de rol. Evidencia:
  1. **No resuelve el caso real.** El escaneo es de un nivel (`registry.go:421-441`). Las skills de KVP25 están agrupadas por categorías (`.github/skills/{back,front,shared}`, H-99); leer `.github/skills` no indexaría ninguna. `skill_roots` sí admite cada categoría y `setup`/`sync` ya la proponen así (`project_skill_hints.go:143-153`, PR #470 y #472).
  2. **Copias.** En KVP25 las carpetas de agente de un repositorio eran copias de las mismas skills (`.agents/skills` y `.claude/skills`, H-99). Leer todas las carpetas de agente de cada repositorio multiplica duplicados y colisiones de `project:skills`; leer solo `.github` sería asimétrico respecto de las demás carpetas de agente.
  3. **Precedencia.** Las raíces declaradas van antes que las carpetas de agente (`registry.go:89-96`, RF-SKI-06): con `skill_roots` la persona decide qué copia es la canónica. Una lectura implícita añadiría las carpetas al final, sin control del orden.
  4. **Efecto lateral sin decisión.** `ProjectSkillDirs` alimenta el registro, su frescura, la guarda y el panel (`registry.go:195,312`, `freshness.go:33,46`, `guard.go:148`, `internal/dashboard/service.go:742`). Cambiar el conjunto cambiaría la huella y la sección `## Skills` de `AGENTS.md` de todo multirepo en el siguiente `refresh`, sin que nadie lo declare.
- Corrección: documentar en `docs/manual-de-inicio.md` y `docs/skill-registry.md` que de los repositorios de specs y de rol solo se lee `skills/` y que sus carpetas de agente se incorporan con `skill_roots`; y dejarlo dicho en RF-SKI-08.
- Decisión del triaje (mejorar, P3, con H-99 y H-74): sigue valiendo; el plan admite esta vía con justificación.

### H-74 · lista `--skills` explícita y stack

- Causa confirmada: `selectedSkillIDs` (`internal/cli/project_skill_hints.go:20-30`) devuelve la lista explícita sin filtrar; el filtro por `roles.*.tech` solo se aplica al conjunto por defecto (`internal/components/skills/stack.go:15-37`). Es lo que manda RF-SKI-08 («Una lista de skills explícita NO DEBE filtrarse»).
- La lista explícita persiste en el estado del proyecto (`internal/state/state.go:103,293,302`; `RestorePersistedSelection`, `internal/cli/sync.go:439-448`), así que cada `sync` la repite. `doctor` no la mira: `buildDoctorChecks` lee el estado (`internal/cli/doctor.go:100-110`) pero ninguna comprobación compara `Skills` con `roles.*.tech`.
- RED razonado: con estado de proyecto `skills: [go-testing, skill-creator]` y roles `tech: [angular]`, `BuildDoctorChecks` no devuelve `project:skill_stack`; la prueba nueva exige un aviso que nombre `go-testing`.
- Diseño: comprobación nueva `project:skill_stack` (ámbito proyecto) en un fichero propio, añadida desde `projectDoctorChecks` (`doctor_project.go`, no `doctor_workspace.go`; `doctor.go` está en `.size-baseline.txt` con 834 líneas). Solo existe con estado de proyecto, lista explícita y algún `roles.*.tech`; `pass` si la lista casa, `warn` si instala skills de stack que nadie pide. Remedio manual nuevo `fix-skill-selection`. El aviso es informativo: no cambia la orden ni la instalación.
- ¿Dónde más? `DefaultSkillsForStack` es el único sitio con la tabla `stackSkills`; la comparación se expone desde el mismo paquete para no duplicarla.
- Decisión del triaje (aviso en `doctor`, no filtrar una orden explícita): válida.

## Tareas

- [x] **T1 · H-99.** (commit `79c376653`) `projectSkillRootsNotes` omite las candidatas que no aportan ningún nombre nuevo al índice del proyecto (ni respecto de las ya propuestas). `skillregistry.SkillNames` da los nombres con el mismo escaneo y exclusiones que el registro. Pruebas: caso nuevo y fixtures con nombres distintos. Docs: manual. Delta RF-SKI-08.
- [x] **T2 · H-73.** (commit `57265945a`) Documentar `skill_roots` como camino oficial para las carpetas de agente de los repositorios de specs y de rol (manual, `docs/skill-registry.md`, comentario de `ProjectSkillDirs`); frase en el delta de RF-SKI-08.
- [x] **T3 · H-74.** (commit `e015aed8c`) `skills.UnaskedStackSkills`, comprobación `project:skill_stack` con remedio `fix-skill-selection`, pruebas de `doctor` y del paquete `skills`, `docs/usage.md`, requisito nuevo `prov:SKI:1`; `axiom archive integrate --odd skills-sugerencias`.

## Criterios de aceptación

- Con una raíz declarada y copias de sus skills en otras carpetas de agente del mismo repositorio, la nota de `setup`/`sync` no propone las copias; una carpeta con al menos una skill nueva sí se propone.
- La documentación dice que de los repositorios de specs y de rol el registro solo lee `skills/` y que sus carpetas de agente se incorporan con `skill_roots`.
- `doctor` avisa en `project:skill_stack` de `go-testing` en una lista explícita con roles sin Go; con la lista coherente, `pass`; sin lista explícita o sin `tech`, no hay comprobación. La instalación no cambia.
- CI de la PR en verde (`Unit Tests`).

## Comprobaciones aplicables

- `gofmt -l` sobre lo tocado, `go vet ./internal/cli/ ./internal/skillregistry/ ./internal/components/skills/ ./internal/doctor/`, `bash scripts/deadcode-ratchet.sh`.
- CI: `go test` de los paquetes tocados.

## Spec viva

H-99 y H-73 precisan RF-SKI-08; H-74 añade un requisito de diagnóstico.

### Capacidad: axiom-skills-index-governance

```openspec
## MODIFIED Requirements

### Requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)

En ámbito workspace, cuando la selección no nombra skills (`--skills` ni una lista persistida), `setup` y `sync` DEBEN leer `roles.*.tech` de `axiom.yaml` y omitir del conjunto por defecto las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` o `golang`, sin distinguir mayúsculas. Sin tecnologías declaradas, o sin `axiom.yaml` legible, DEBE instalarse el conjunto por defecto completo. Una lista de skills explícita NO DEBE filtrarse. Además, la salida de `setup` y `sync` DEBE proponer para `skill_roots` cada carpeta con skills (`<carpeta>/<skill>/SKILL.md`) que el registro no indexa y `workspace.skill_roots` no declara. El registro solo lee `skills/` del repositorio de specs y de los de rol: sus carpetas de agente se incorporan al índice declarándolas en `workspace.skill_roots`, que es el camino oficial, y NO DEBEN leerse sin declararlas. Se examinan el repositorio de specs, los de rol, las entradas de `repositories:` y, en `multirepo`, cada repositorio git situado directamente bajo la carpeta maestra; en cada uno, las carpetas de agente (`.github/skills`, `.claude/skills`, `.agents/skills`, `.opencode/skills`, `.cursor/skills`, `.gemini/skills`, `.codex/skills`) y, si el repositorio no es el de specs ni uno de rol, `skills/`. En la propia carpeta maestra, en cualquier topología, se examinan `skills/` y esas carpetas de agente. Como el registro lee un solo nivel, las skills agrupadas por categorías (`<carpeta>/<categoría>/<skill>/SKILL.md`) DEBEN proponerse categoría a categoría; en la maestra solo se proponen categorías, porque el registro ya indexa sus skills directas. NO DEBE proponerse una carpeta cuyas skills ya indexa el registro por nombre desde las carpetas del proyecto, raíces declaradas incluidas (las skills de usuario no cuentan), y, entre dos carpetas sin declarar con las mismas skills, DEBE proponerse solo la primera en el orden de examen. La propuesta es informativa: NO DEBE modificar `axiom.yaml`.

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


#### Scenario: Copias de skills ya indexadas

- **DADO** un multirepo con `workspace.skill_roots: ["Legacy/.github/skills/back"]`, la skill `api` en esa raíz y copias de `api` en `Legacy/.agents/skills` y `Legacy/.claude/skills`
- **Y** `Old/.claude/skills/dominio` y `Old/.agents/skills/dominio` en otro repositorio git bajo la maestra, sin declarar
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida no propone `Legacy/.agents/skills` ni `Legacy/.claude/skills`
- **Y** propone `Old/.claude/skills` y no `Old/.agents/skills`
- **Y** una carpeta con alguna skill que el índice aún no tiene se sigue proponiendo

#### Scenario: Carpetas de agente de un repositorio de rol

- **DADO** un multirepo con el rol `Front`, `Front/skills/lint/SKILL.md` y `Front/.github/skills/front-tests/SKILL.md`, sin `skill_roots`
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** el índice incluye `lint` y no `front-tests`
- **Y** con `workspace.skill_roots: ["Front/.github/skills"]` el índice incluye `front-tests`

## ADDED Requirements

### Requirement: Aviso de `doctor` ante una Lista de Skills Explícita que no Casa con el Stack (RF-SKI-09)

Cuando el estado de instalación del proyecto guarda una lista de skills explícita (`--skills`) y `axiom.yaml` declara algún `roles.*.tech`, `axiom doctor` DEBE incluir la comprobación `project:skill_stack`, de ámbito proyecto. DEBE avisar, nombrando cada una y las tecnologías declaradas, de las skills de stack de la lista que ninguna tecnología declarada pide (`go-testing` sin `go` ni `golang`, sin distinguir mayúsculas), con un remedio manual que indica repetir `setup` con la lista sin ellas si no hacen falta; con la lista coherente DEBE pasar. Sin lista explícita o sin tecnologías declaradas, la comprobación NO DEBE añadirse. El aviso es informativo: NO DEBE filtrar la lista explícita ni cambiar la instalación (RF-SKI-08).

#### Scenario: Lista explícita con `go-testing` en un stack sin Go

- **DADO** un proyecto cuyo estado guarda `skills: [go-testing, skill-creator]` y cuyos roles declaran `tech: ["angular", "dotnet"]`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:skill_stack` es un aviso que nombra `go-testing` y las tecnologías `angular, dotnet`, con el remedio `fix-skill-selection`
- **Y** no nombra `skill-creator`, que no es de stack
- **Y** un `axiom sync` posterior sigue instalando `go-testing`

#### Scenario: Lista coherente

- **DADO** la lista `skills: [go-testing]` y un rol con `tech: ["Go"]`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:skill_stack` pasa

#### Scenario: Sin lista explícita o sin tecnologías

- **DADO** un proyecto sin lista de skills explícita, u otro con lista pero sin `roles.*.tech`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** no hay comprobación `project:skill_stack`
```

## Progreso

- 2026-12-10: worktree creado, exploración hecha, documento creado.
- 2026-12-10: T1 implementada (inline). `gofmt -l` limpio y `go vet ./internal/cli/ ./internal/skillregistry/` sin salida. RED y GREEN pendientes de la CI de la PR.
- 2026-12-10: T2 implementada (inline): manual, `docs/skill-registry.md`, comentario de `ProjectSkillDirs`, prueba `TestRoleRepositoryAgentSkillsNeedDeclaredRoot` y escenario en el delta. `gofmt` y `go vet ./internal/skillregistry/` limpios; GREEN pendiente de CI.
- 2026-12-10: T3 implementada (inline): `skills.UnaskedStackSkills`, `project:skill_stack` (`internal/cli/doctor_skill_stack.go`, enganchada en `projectDoctorChecks`, `internal/cli/doctor_project.go`, porque `internal/cli/doctor.go` está en la línea base del trinquete de tamaños), remedio `fix-skill-selection`, pruebas, `docs/usage.md` y manual, requisito `prov:SKI:1`. `gofmt` y `go vet` de `internal/cli`, `internal/doctor` e `internal/components/skills` limpios. Integración con `axiom archive integrate --odd skills-sugerencias` en este commit.
- 2026-12-10: PR #490. CI en verde en `e015aed8c` (21 checks, `Unit Tests` SUCCESS: https://github.com/IGutierrezZ/axiom/actions/runs/48579404284); `mergeStateStatus` CLEAN. GREEN observado en CI para las pruebas nuevas y los fixtures ajustados; el RED no se observó (sin `go test` local), queda razonado en `## Exploración`.

## Candidatos a hallazgo

Ninguno.

## Siguiente paso

Fusionar #490 con merge commit y `axiom-worktree.ps1 done skills-sugerencias -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:SKI:1
    definitive: RF-SKI-09
    capability: axiom-skills-index-governance
    requirement: Aviso de `doctor` ante una Lista de Skills Explícita que no Casa con el Stack (RF-SKI-09)
```
