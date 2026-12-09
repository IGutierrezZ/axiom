# ODD: `axiom init` multirepo no sobrescribe el `axiom.yaml` del repositorio de specs (init-multirepo-no-sobrescribe)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/init-multirepo-no-sobrescribe.md`.
> Espejo de recuperación en Engram: topic `odd/init-multirepo-no-sobrescribe/tasks`, proyecto `axiom`.
> Rama `fix/init-multirepo-no-sobrescribe`, worktree `C:\repos\axiom-wt\init-multirepo-no-sobrescribe\axiom`.
> Origen: hallazgo C1 de la sesión S13 (`docs/migracion-sdd-propio.md`, PR #468), plan de correcciones KVP25.

Tipo: bug

## Objetivo

Que `axiom init --topology multirepo --specs-repo <X>` no sobrescriba sin `--force` el `<X>/axiom.yaml` que ya existe cuando la carpeta maestra todavía no tiene el puntero `.axiom-workspace`.

## Problema y porqué

Escenario real: una segunda persona clona `repo-specs`, que ya trae `axiom.yaml` versionado, y ejecuta `init` en su maestra. Hoy el alta reescribe ese `axiom.yaml` con uno generado, sin pedir `--force` ni avisar, lo confirma en git (H-22) y devuelve `AlreadyExisted=false`.

Causa: `inspectOwnMarkers` (`internal/hub/init.go:99-131`) solo mira el puntero propio y `<maestra>/axiom.yaml`, nunca `<specs-repo>/axiom.yaml`. Sin marcadores, `willWriteConfig` (`internal/hub/init_validate.go:164-168`) decide escribir.

## Decisiones

- **Salida: adoptar.** Es la coherente con el precedente: RF-HUB-04, punto 4, dice que un `axiom.yaml` existente no se sobrescribe; `init` lo valida, informa sus violaciones en las notas y lo registra. Con un puntero propio, `init` ya adopta el `axiom.yaml` del repositorio de specs. Sin puntero, el mismo fichero se adopta igual: `init` escribe solo el puntero y conserva la configuración. Rechazar obligaría a la persona a escribir el puntero a mano, que es justo lo que hace `init`.
- `inspectOwnMarkers` añade un tercer marcador: sin puntero ni `<maestra>/axiom.yaml`, y con un repositorio de specs propio (planning home fuera de la maestra), mira `<workspaceRoot>/axiom.yaml`. Se marca como `specsConfig` para que `layoutViolations` no lo confunda con un `axiom.yaml` directo de la maestra.
- Con `--force` rige lo mismo que para la maestra: se regenera salvo que el fichero declare bloques que la regeneración perdería (m13).
- Una nota del resultado dice que se adoptó el `axiom.yaml` existente y que solo se escribió el puntero.

## Alcance autorizado

`internal/hub/init.go`, `internal/hub/init_validate.go`, sus pruebas, `docs/migracion-sdd-propio.md`, `docs/manual-de-inicio.md` y este documento, más la integración de la delta en `openspec/specs/multi-project-hub/spec.md`.

## Modo TDD

Activo por el encargo de la sesión (RED observado antes del arreglo). Runner: `go test ./internal/hub -run <Test>`. La suite entera, en la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 200 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] **T1 · Prueba RED y arreglo** (ruta: inline; unidad < 100 líneas). RED: prueba en proceso en `internal/hub/init_multirepo_test.go` con una maestra sin puntero y un `repo-specs/axiom.yaml` existente; comprueba que el fichero no cambia, `AlreadyExisted`, el puntero y la nota. GREEN: el tercer marcador en `inspectOwnMarkers` y `layoutViolations`, la nota de adopción y, al adoptar, sin la nota que propone repetir el alta con `--force --role` (perdería los roles del equipo). Evidencia: `TestInitMultirepoAdoptsTheSpecsRepoConfigWithoutPointer` en RED (fichero sobrescrito, `AlreadyExisted=false`, commit nuevo en el repositorio de specs) y en GREEN; `go vet ./internal/hub` limpio; `go test ./internal/hub -run TestInit` correcto.
- [x] **T2 · Documentación** (ruta: inline). Guía de migración (alta de la segunda persona: `init` adopta, o puntero a mano con versiones anteriores) y manual de inicio (`--specs-repo` sobre un repositorio que ya trae `axiom.yaml`). «Límites conocidos» de la guía no mencionaba el defecto: sin cambios. Evidencia: `go test ./internal/workspace -run Doc` correcto.
- [x] **T3 · Cierre**: `axiom archive integrate --odd init-multirepo-no-sobrescribe` y progreso.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Alta Multirepo Completa con Opciones de `axiom init` (RF-HUB-14)

`axiom init` DEBE aceptar, sin preguntar nada, las opciones del alta multirepo: `--specs-repo <ruta>` (repositorio de especificaciones propio, relativo a la carpeta maestra, con la misma disposición que el formulario del dashboard: `axiom.yaml` y `openspec/` en ese repositorio y el puntero `.axiom-workspace` en la maestra), `--role <clave>=<repo>[,<repo>...]` repetible (un rol y sus repositorios, relativos a la carpeta maestra), `--role-tech <clave>=<tech>[,<tech>...]` repetible (la tecnología de un rol declarado con `--role`) y `--integration-branch <rama>` (escribe `git.integration_branch` en el `axiom.yaml` generado). `--specs-repo`, `--role` y `--role-tech` DEBEN rechazarse fuera de `--topology multirepo`. Una opción sin clave o sin valores, un rol repetido, una tecnología de un rol no declarado, una ruta inadmisible o una rama que no es un nombre de referencia válido DEBEN rechazarse con código distinto de cero antes de escribir ni registrar nada, y las rutas y claves DEBEN validarse con las mismas reglas que el alta del dashboard.

Cuando la carpeta maestra no tiene puntero `.axiom-workspace` propio ni `axiom.yaml` y el repositorio indicado con `--specs-repo` ya contiene un `axiom.yaml` (por ejemplo, porque una segunda persona clonó el repositorio de specs del equipo), `axiom init` DEBE tratarlo como el `axiom.yaml` existente del alta (RF-HUB-04, punto 4): sin `--force` NO DEBE sobrescribirlo ni confirmar nada en git, DEBE escribir solo el puntero `config: <specs-repo>/axiom.yaml` en la maestra e informar en el resultado que el `axiom.yaml` ya existía. Con `--force` DEBE seguir las mismas reglas que un `axiom.yaml` existente en la maestra, incluida la conservación de un fichero que declara bloques que la regeneración perdería.

(Previously: sin el puntero, el alta no veía el `axiom.yaml` del repositorio de specs y lo sobrescribía con uno generado.)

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
```

## Candidatos a hallazgo

- **Re-alta con puntero propio y sin roles.** Repetir `axiom init --specs-repo <X>` sobre una maestra que ya tiene puntero sigue proponiendo en las notas `--force --role`, que regeneraría el `axiom.yaml` del equipo sin sus roles (`declares()` no cuenta `roles:`). Este cambio solo lo suprime al adoptar sin puntero.

## Progreso

T1, T2 y T3 hechas. Siguiente: PR, checks obligatorios, merge y `done`.

## Commits

- `df40e2ded` T1: `inspectOwnMarkers` adopta `<specs-repo>/axiom.yaml` sin puntero (`specsConfig`), `layoutViolations` no lo rechaza, nota de adopción y sin la propuesta `--force --role`. Prueba `TestInitMultirepoAdoptsTheSpecsRepoConfigWithoutPointer` (RED observado).
- `35f4a9b79` T2: guía de migración y manual de inicio.
- `f97f620b2` T3: integración de RF-HUB-14 en `openspec/specs/multi-project-hub/spec.md` y cierre.
- `4709001e4` T1b: las notas del `axiom.yaml` existente salen de `Initializer.Init` a `existingConfigNotes` (trinquete de tamaños); línea base bajada a 191.
