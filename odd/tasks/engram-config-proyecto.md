# ODD: Axiom lee el proyecto de Engram fijado en la maestra (engram-config-proyecto)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/engram-config-proyecto.md`.
> Espejo de recuperación en Engram: topic `odd/engram-config-proyecto/tasks`, proyecto `axiom`.
> Rama `fix/engram-config-proyecto`, worktree `C:\repos\axiom-wt\engram-config-proyecto\axiom`.
> Origen: candidato C1 de `odd/tasks/agentes-multirepo.md` (S07, PR #465).

Tipo: bug

## Objetivo

Que el binario resuelva, en un multirepo, el mismo proyecto de Engram que usa la entrada MCP del proyecto: el `project_name` de `<maestra>/.engram/config.json`.

## Problema y porqué

Desde RF-ENG-08, `setup` y `sync` fijan el proyecto de Engram de un multirepo en `<maestra>/.engram/config.json` y pasan `--project <project_name>` a la entrada MCP. Dos sitios del binario deducen el proyecto por su cuenta y no leen ese fichero:

- `sddstatus.inferEngramProject` (`internal/sddstatus/status.go:1016`): `ENGRAM_PROJECT`, el remoto git o la carpeta. Con el almacén `engram`, desde el repositorio de specs o un worktree, filtra las observaciones con el nombre del remoto y no ve los cambios guardados bajo el proyecto de la maestra.
- `app.resolveEngramProject` (`internal/app/skill_index.go:353`): el nombre de la carpeta. El espejo del índice de skills se guarda en otro proyecto que el del MCP.

## Decisiones

- Un único ayudante de lectura en `internal/workspace` (ya lo importan `sddstatus`, `app` y `cli`; no crea ciclos): `workspace.LocateEngramProjectConfig(start)` localiza la maestra con `Locate` (también desde un repositorio o un worktree de rol o de specs) y, solo en topología `multirepo`, devuelve la ruta de `.engram/config.json`, si existe y su `project_name`. `cli.ensureEngramWorkspaceProject` lo reutiliza para leer y conserva la creación.
- `inferEngramProject`: `ENGRAM_PROJECT` sigue mandando (es la anulación explícita de siempre); después, el `project_name` de la maestra en minúsculas; después, lo de hoy (remoto, carpeta).
- `resolveEngramProject`: el `project_name` de la maestra tal cual (el mismo valor que recibe `--project`); sin él, la carpeta, como hoy.
- Fuera de multirepo, sin fichero, con un fichero ilegible o con `project_name` vacío, el resultado no cambia.

## Alcance autorizado

`internal/workspace/engram.go`, `internal/sddstatus` (inferencia), `internal/app/skill_index.go`, `internal/cli/engram_capture.go`, sus pruebas y este documento.

## Modo TDD

Activo por el brief de la sesión (RED observado antes del arreglo). Runner: `go test ./internal/sddstatus ./internal/app ./internal/workspace -run <Test>`; en `internal/cli`, siempre con `-run`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 200 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

- `ensureEngramWorkspaceProject` (`internal/cli/engram_capture.go:46-74`) ya lee `project_name` con `workspace.Locate` y comprueba `TopologyMultirepo`; es la lógica a compartir.
- `inferEngramProject` tiene un único llamante, `resolveEngramStatus` (`internal/sddstatus/status.go:857`); `resolveEngramProject`, uno, `productionMirror` (`internal/app/skill_index.go:331`).
- `workspace.Locate` resuelve la maestra desde un worktree enlazado sin marcador a través de su checkout principal (`internal/workspace/locate_worktree.go:25`).
- Según la verificación de S07 con Engram 3.7.2, `engram mcp --project` gana a la detección por carpeta y por remoto.

## Tareas

- [x] **T1 · Ayudante compartido y los dos sitios** (ruta: inline; unidad < 100 líneas). RED: `TestInferEngramProjectMultirepoReadsTheMasterConfig` (`internal/sddstatus`) y `TestResolveEngramProjectMultirepoReadsTheMasterConfig` (`internal/app`) con una maestra multirepo sintética, `.engram/config.json` y un repositorio de specs con remoto. GREEN: `workspace.LocateEngramProjectConfig`, usado por las dos funciones y por `ensureEngramWorkspaceProject`. Comprobación: esas pruebas, `TestInferEngramProject*` y `TestInstallInWorkspaceFixesTheEngramProjectInMultirepo`.
- [x] **T2 · Cierre**: `axiom archive integrate --odd engram-config-proyecto` y progreso.

## Spec viva

### Capacidad: engram-protocol-injection

```openspec
## ADDED Requirements

### Requirement: Axiom Resuelve el Proyecto de Engram Fijado en la Maestra (RF-ENG-09)

En un proyecto `multirepo`, cuando `<maestra>/.engram/config.json` declara un `project_name` no vacío, el estado SDD con almacén `engram` y el espejo del índice de skills DEBEN usar ese proyecto, el mismo que recibe la entrada MCP de Engram con `--project` (RF-ENG-08), también desde un repositorio o un worktree con remoto git. `ENGRAM_PROJECT` DEBE seguir mandando en el estado SDD. Sin ese fichero, con un fichero ilegible, con `project_name` vacío o en otra topología, el proyecto resuelto NO DEBE cambiar.

#### Scenario: Repositorio de specs con remoto

- **DADO** un multirepo cuya maestra declara `project_name: equipo-x` en `.engram/config.json`
- **Y** un repositorio de specs con remoto `origin` llamado `specs-repo`
- **CUANDO** se resuelve el proyecto de Engram desde el repositorio de specs
- **ENTONCES** el proyecto es `equipo-x`

#### Scenario: Monorepo sin cambios

- **DADO** un monorepo con remoto `origin` llamado `example-repo`
- **CUANDO** el estado SDD resuelve el proyecto de Engram desde su raíz
- **ENTONCES** el proyecto es `example-repo`, como antes
```

## Candidatos a hallazgo

(ninguno por ahora)

## Progreso

T1 hecha; T2 en el commit de cierre. Siguiente: PR, CI y merge.

## Commits

- `fd4de5b45` T1: `workspace.LocateEngramProjectConfig` y `EngramProjectName`; `inferEngramProject`, `resolveEngramProject` y `ensureEngramWorkspaceProject` leen por él. Pruebas: `TestInferEngramProjectMultirepoReadsTheMasterConfig` (specs y worktree de rol, RED observado), `TestInferEngramProjectMultirepoWithoutUsableConfigKeepsTheRemote`, `TestResolveEngramProjectMultirepoReadsTheMasterConfig` (RED observado), `TestResolveEngramProjectWithoutMasterConfigKeepsTheFolderName`; siguen verdes `TestInferEngramProject*` y `TestInstallInWorkspaceFixesTheEngramProjectInMultirepo`.
- `63f7a2f77` T2: cierre e integración de RF-ENG-09.
- (este commit) T1b: la inferencia del proyecto de Engram pasa de `internal/sddstatus/status.go` a `engram_project.go` para no hacer crecer el fichero (trinquete de tamaños); línea base bajada a 1996.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ENG:1
    definitive: RF-ENG-09
    capability: engram-protocol-injection
    requirement: Axiom Resuelve el Proyecto de Engram Fijado en la Maestra (RF-ENG-09)
```
