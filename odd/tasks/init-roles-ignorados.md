# ODD: el alta que conserva el `axiom.yaml` avisa de las opciones que no aplica (init-roles-ignorados)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/init-roles-ignorados.md`.
> Espejo de recuperación en Engram: topic `odd/init-roles-ignorados/tasks`, proyecto `axiom`.
> Rama `fix/init-roles-ignorados`, worktree `C:\repos\axiom-wt\init-roles-ignorados\axiom`.
> Origen: candidato a hallazgo de `odd/tasks/init-realta-sin-force.md` (PR #471).

Tipo: bug

## Objetivo

Que `axiom init` no ignore en silencio `--role` (y `--integration-branch`) cuando conserva un `axiom.yaml` existente: el resultado debe decir que no se aplican y cómo declararlos.

## Problema y porqué

Sin `--force`, o con `--force` sobre un fichero que m13 protege, `init` no escribe el `axiom.yaml` (`willWriteConfig`, `internal/hub/init_validate.go`). Las opciones que solo viajan en el fichero generado (`Roles`, `IntegrationBranch`) se descartan sin aviso y el alta termina con éxito: la persona cree que sus roles quedaron declarados.

## Decisiones

- **Aviso, no rechazo.** El alta del dashboard (`internal/dashboard/service.go`, `InitProject`) llama a `Init` con los roles del formulario, también sobre un proyecto que ya tiene `axiom.yaml`: rechazar rompería ese alta. Se sigue el precedente de la nota de m13 (el fichero se conserva y una nota lo explica) y de RF-HUB-15 (los avisos no cambian el resultado).
- La nota nombra las opciones no aplicadas: `--role` solo en `multirepo` (en `monorepo-embedded` los roles del formulario se ignoran siempre por RF-HUB-04) y `--integration-branch` en cualquier topología. Pide declararlas editando los bloques `roles:` o `git:` del fichero conservado. No propone `--force`, que regeneraría el fichero y perdería lo que declara.

## Alcance autorizado

`internal/hub/init_validate.go`, sus pruebas, `docs/manual-de-inicio.md`, este documento y la integración de la delta en `openspec/specs/multi-project-hub/spec.md`.

## Modo TDD

Activo (RED observado antes del arreglo). Runner: `go test ./internal/hub -run <Test>`. La suite entera, en la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 120 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] **T1 · Prueba RED y arreglo** (ruta: inline; unidad < 100 líneas). RED: re-alta multirepo con `--role` e `--integration-branch` sobre un `axiom.yaml` conservado; el fichero no cambia y una nota nombra las dos opciones y los bloques a editar. GREEN: `existingConfigNotes` añade la nota de `ignoredConfigOptionsNote`; el manual de inicio lo menciona junto al alta de la segunda persona. Evidencia: `TestInitKeepingTheConfigWarnsAboutRolesItDoesNotApply` en RED y en GREEN; `go vet ./internal/hub` limpio; `go test ./internal/hub -run TestInit`, `go test ./internal/dashboard -run Init`, `go test ./internal/workspace -run Doc` y `go test ./internal/sizeratchet` correctos.
- [x] **T2 · Cierre**: `axiom archive integrate --odd init-roles-ignorados` y progreso.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Alta Multirepo Completa con Opciones de `axiom init` (RF-HUB-14)

`axiom init` DEBE aceptar, sin preguntar nada, las opciones del alta multirepo: `--specs-repo <ruta>` (repositorio de especificaciones propio, relativo a la carpeta maestra, con la misma disposición que el formulario del dashboard: `axiom.yaml` y `openspec/` en ese repositorio y el puntero `.axiom-workspace` en la maestra), `--role <clave>=<repo>[,<repo>...]` repetible (un rol y sus repositorios, relativos a la carpeta maestra), `--role-tech <clave>=<tech>[,<tech>...]` repetible (la tecnología de un rol declarado con `--role`) y `--integration-branch <rama>` (escribe `git.integration_branch` en el `axiom.yaml` generado). `--specs-repo`, `--role` y `--role-tech` DEBEN rechazarse fuera de `--topology multirepo`. Una opción sin clave o sin valores, un rol repetido, una tecnología de un rol no declarado, una ruta inadmisible o una rama que no es un nombre de referencia válido DEBEN rechazarse con código distinto de cero antes de escribir ni registrar nada, y las rutas y claves DEBEN validarse con las mismas reglas que el alta del dashboard.

Cuando la carpeta maestra no tiene puntero `.axiom-workspace` propio ni `axiom.yaml` y el repositorio indicado con `--specs-repo` ya contiene un `axiom.yaml` (por ejemplo, porque una segunda persona clonó el repositorio de specs del equipo), `axiom init` DEBE tratarlo como el `axiom.yaml` existente del alta (RF-HUB-04, punto 4): sin `--force` NO DEBE sobrescribirlo ni confirmar nada en git, DEBE escribir solo el puntero `config: <specs-repo>/axiom.yaml` en la maestra e informar en el resultado que el `axiom.yaml` ya existía. Con `--force` DEBE seguir las mismas reglas que un `axiom.yaml` existente en la maestra, incluida la conservación de un fichero que declara bloques que la regeneración perdería.

Cuando el alta conserva un `axiom.yaml` existente (no lo escribe), `axiom init` NO DEBE descartar en silencio las opciones que solo viajan en el fichero generado: DEBE terminar como hasta ahora y añadir una nota que nombre las no aplicadas (`--role` en `multirepo`, `--integration-branch` en cualquier topología) y proponga declararlas editando los bloques `roles:` y `git:` de ese fichero, sin proponer `--force`.

(Previously: sin el puntero, el alta no veía el `axiom.yaml` del repositorio de specs y lo sobrescribía con uno generado; y con un `axiom.yaml` conservado descartaba `--role` e `--integration-branch` sin avisar.)

#### Scenario: Alta multirepo completa por opciones
- **DADO** una carpeta maestra vacía
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs --integration-branch develop --role backend=repo-api --role frontend=repo-web,repo-ds --role-tech backend=dotnet`
- **ENTONCES** el comando termina con código 0 sin preguntar nada
- **Y** `repo-specs/axiom.yaml` declara `specs_repository: repo-specs`, los roles `backend` (`repo-api`, tecnología `dotnet`) y `frontend` (`repo-web` y `repo-ds`) y `git.integration_branch: develop`
- **Y** la carpeta maestra contiene el puntero `.axiom-workspace`

#### Scenario: Una opción de rol mal escrita no escribe nada
- **DADO** una carpeta maestra vacía
- **CUANDO** se ejecuta `axiom init --topology multirepo --role backend` (sin repositorio), o con un rol repetido, o con `--role-tech` de un rol no declarado
- **ENTONCES** el comando termina con código distinto de cero
- **Y** no se escribe ningún fichero y el proyecto no se registra en el hub

#### Scenario: Las opciones multirepo se rechazan en monorepo
- **DADO** `--topology monorepo-embedded`
- **CUANDO** se pasa `--specs-repo` o `--role`
- **ENTONCES** el comando termina con código distinto de cero sin escribir ni registrar nada

#### Scenario: Una segunda persona da de alta un repositorio de specs que ya trae `axiom.yaml`
- **DADO** una carpeta maestra sin `.axiom-workspace` y un `repo-specs/axiom.yaml` con la configuración del equipo
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` sin `--force`
- **ENTONCES** `repo-specs/axiom.yaml` no cambia y el resultado informa que ya existía
- **Y** la maestra contiene el puntero `.axiom-workspace` con `config: repo-specs/axiom.yaml`
- **Y** no se crea ningún commit en el repositorio de specs

#### Scenario: La re-alta que conserva el `axiom.yaml` avisa de los roles que no aplica
- **DADO** una carpeta maestra multirepo con puntero y un `repo-specs/axiom.yaml` existente
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs --role backend=repo-api --integration-branch develop` sin `--force`
- **ENTONCES** el alta termina con éxito y `repo-specs/axiom.yaml` no cambia
- **Y** una nota dice que no se aplican `--role` ni `--integration-branch` y propone editar los bloques `roles:` y `git:` de ese fichero
```

## Candidatos a hallazgo

(ninguno por ahora)

## Progreso

T1 y T2 hechas. Siguiente: PR, CI, merge y `done`.

## Commits

- `f4c560a96` T1: nota de opciones no aplicadas al conservar el `axiom.yaml` y manual de inicio; prueba `TestInitKeepingTheConfigWarnsAboutRolesItDoesNotApply` (RED observado).
- (este commit) T2: integración de RF-HUB-14 y cierre.
