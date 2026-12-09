# ODD: la re-alta multirepo no propone `--force` sobre un `axiom.yaml` que conserva (init-realta-sin-force)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/init-realta-sin-force.md`.
> Espejo de recuperación en Engram: topic `odd/init-realta-sin-force/tasks`, proyecto `axiom`.
> Rama `fix/init-realta-sin-force`, worktree `C:\repos\axiom-wt\init-realta-sin-force\axiom`.
> Origen: candidato a hallazgo de `odd/tasks/init-multirepo-no-sobrescribe.md` (PR #469).

Tipo: bug

## Objetivo

Que `axiom init --topology multirepo --specs-repo <X>` sin roles no proponga repetir el alta con `--force --role` cuando conserva un `axiom.yaml` existente, porque esa orden lo regeneraría y perdería lo que declara.

## Problema y porqué

`multirepoVersioningNotes` (`internal/hub/init_repositories.go`) añade la nota de H-02 siempre que el alta llega sin roles. Con repositorio de specs, la nota propone `axiom init … --force --role …`. Si el alta conserva el `axiom.yaml` (re-alta sobre una maestra con puntero, por ejemplo una segunda persona que escribió el puntero a mano), seguir el consejo regenera el fichero del equipo: `declares()` no cuenta `roles:`, así que m13 no lo protege y los roles se pierden. PR #469 solo suprimió la nota al adoptar el `axiom.yaml` del repositorio de specs sin puntero.

## Decisiones

- La nota con `--force --role` solo aparece cuando el alta escribió el `axiom.yaml`.
- Cuando el alta conserva un `axiom.yaml` existente con repositorio de specs:
  - si ese fichero ya declara algún rol con un repositorio distinto de `.`, no hay nota: los roles ya están declarados;
  - si no los declara (o no se puede cargar, en cuyo caso tampoco hay nota: sus violaciones ya se informan), la nota lista los repositorios git y pide declarar sus roles editando el bloque `roles:` de ese fichero, sin `--force`.
- Sin repositorio de specs (axiom.yaml directo en la maestra) la nota no cambia: ya propone retirar el fichero y repetir el alta sin `--force`.
- Este criterio sustituye la supresión total de PR #469 para el `axiom.yaml` adoptado sin puntero, que pasa a seguir la misma regla.

## Alcance autorizado

`internal/hub/init.go`, `internal/hub/init_repositories.go`, `internal/hub/init_validate.go`, sus pruebas, este documento y la integración de la delta en `openspec/specs/multi-project-hub/spec.md`.

## Modo TDD

Activo (RED observado antes del arreglo). Runner: `go test ./internal/hub -run <Test>`. La suite entera, en la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 150 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] **T1 · Prueba RED y arreglo** (ruta: inline; unidad < 100 líneas). RED: re-alta sin roles sobre una maestra con puntero y un `axiom.yaml` sin roles de código (nota sin `--force` y con `roles:`) y con roles ya declarados (sin nota). GREEN: `multirepoVersioningNotes` y `gitRepositoriesNote` reciben el `axiom.yaml` conservado (`keptConfigPath`) y `declaresCodeRoles` lo carga con `workspace.LoadConfig`. Evidencia: `TestInitMultirepoReRunKeepingTheConfigDoesNotProposeForce` en RED (las dos subpruebas) y en GREEN; `go vet ./internal/hub` limpio; `go test ./internal/hub -run TestInit` y `go test ./internal/sizeratchet` correctos.
- [x] **T2 · Cierre**: `axiom archive integrate --odd init-realta-sin-force` y progreso.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: El Alta Multirepo Avisa de la Spec sin Versionar y Lista los Repositorios Git (RF-HUB-15)

Un alta `multirepo` que deja el planning home en una carpeta que no pertenece a ningún repositorio git DEBE avisarlo en las notas del resultado, nombrando el planning home y la continuación (`axiom init --specs-repo <repo>` o versionar la carpeta). Un alta `multirepo` sin `--specs-repo` o sin roles DEBE listar en las notas los repositorios git que cuelgan directamente de la carpeta maestra y proponer la orden `axiom init` que los declara. Ninguno de los dos avisos cambia el resultado del alta.

Cuando el alta tiene repositorio de specs y conserva un `axiom.yaml` existente (no lo escribe), la nota NO DEBE proponer repetir el alta con `--force`, porque la regeneración perdería lo que ese fichero declara: si el fichero ya declara algún rol con un repositorio distinto de `.`, no hay nota; si no, la nota lista los repositorios git y propone declarar sus roles editando el bloque `roles:` de ese `axiom.yaml`.

(Previously: la nota proponía repetir el alta con `--force --role` también cuando el alta conservaba un `axiom.yaml` existente.)

#### Scenario: Spec en una carpeta maestra sin versionar
- **DADO** una carpeta maestra que no está en ningún repositorio git
- **CUANDO** se ejecuta `axiom init --topology multirepo` sin `--specs-repo`
- **ENTONCES** el alta termina con éxito
- **Y** una nota dice que la spec no está en ningún repositorio git y nombra `--specs-repo`

#### Scenario: Repositorio de specs versionado
- **DADO** una carpeta maestra con `repo-specs/.git`
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` con roles
- **ENTONCES** no hay aviso de spec sin versionar

#### Scenario: Alta multirepo sin specs ni roles con repositorios git bajo la maestra
- **DADO** una carpeta maestra con los repositorios git `repo-api`, `repo-web` y `repo-specs`, una carpeta `documentos` sin git y una carpeta oculta con git
- **CUANDO** se ejecuta `axiom init --topology multirepo` sin `--specs-repo` ni `--role`
- **ENTONCES** una nota lista `repo-api`, `repo-specs` y `repo-web`, y no `documentos` ni la carpeta oculta
- **Y** propone la orden `axiom init` con `--specs-repo` y `--role`

#### Scenario: Con repositorio de specs y sin roles la nota propone repetir el alta con `--force`
- **DADO** una carpeta maestra con repositorios git y un alta con `--specs-repo repo-specs` y sin roles
- **CUANDO** termina el alta
- **ENTONCES** la nota propone `axiom init … --specs-repo repo-specs --force --role <clave>=<repo>`
- **Y** esa orden, ejecutada con los roles, regenera el `axiom.yaml` del repositorio de specs con ellos

#### Scenario: La re-alta que conserva el `axiom.yaml` no propone `--force`
- **DADO** una carpeta maestra con puntero, repositorios git y un `repo-specs/axiom.yaml` existente
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` sin roles ni `--force`
- **ENTONCES** ninguna nota propone `--force`
- **Y** si ese `axiom.yaml` no declara roles con repositorios de código, la nota propone editar su bloque `roles:`
- **Y** si ya los declara, no hay nota de repositorios git
```

## Candidatos a hallazgo

- **Roles de `--role` ignorados en silencio.** Una re-alta que conserva el `axiom.yaml` (sin `--force`) y recibe `--role` no los escribe ni lo avisa.

## Progreso

T1 y T2 hechas. Ninguna guía cita la nota con `--force`: sin cambios de documentación. Siguiente: PR, CI, merge y `done`.

## Commits

- `0298053fb` T1: nota de roles sin `--force` sobre un `axiom.yaml` conservado; prueba `TestInitMultirepoReRunKeepingTheConfigDoesNotProposeForce` (RED observado).
- (este commit) T2: integración de RF-HUB-15 y cierre.
