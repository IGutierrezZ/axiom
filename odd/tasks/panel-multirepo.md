# ODD: panel y Ajustes en multirepo (panel-multirepo)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-multirepo.md`. Espejo Engram: `odd/panel-multirepo/tasks`, proyecto `axiom`.
> Rama: `fix/panel-multirepo` · worktree `C:\repos\axiom-wt\panel-multirepo\axiom`. Base: `origin/main` `c6b9b9d69` (v4.1.0).

Tipo: bug

## Objetivo

Cerrar la unidad U6 del plan de correcciones de la prueba de migración KVP25 (H-30, H-29, H-31 y H-03): el panel y Ajustes dejan de inferir del disco lo que ya dicen el status y el puntero de workspace, y `branch status` aplica la misma comprobación del repositorio de specs que `ensure`.

## Problema y porqué

- **H-30 (P1).** En un multirepo, Ajustes no ofrece el repositorio de specs entre los «Ajustes por repositorio»: con `git.integration_branch: develop`, el repositorio de specs hereda `develop` aunque solo tenga `main`. `branch status` dice `ready`, `ensure` rechaza con `specs_repo_not_on_integration` y su continuación, `git switch develop`, no sirve porque la rama no existe. El único arreglo es editar `axiom.yaml` a mano.
- **H-29 (P2).** Inicio > Necesita atención muestra «Listo para design» cuando el status dice `nextRecommended: await-gate` con la compuerta `spec` pendiente: la UI empuja a saltarse la compuerta.
- **H-31 (P3).** El selector de proyectos marca «Sin configurar» un multirepo configurado: busca `axiom.yaml` en la carpeta maestra y no sigue `.axiom-workspace`.
- **H-03 (mejora).** `axiom ui` no puede dar el enlace de sesión en texto: con el servidor activo solo abre el navegador predeterminado. Un agente o un navegador distinto no pueden entrar.

## Exploración

Verificado en `c6b9b9d69`.

### H-30

- `internal/settings/document.go:305-333` (`repositoryCandidates`): solo las rutas de `repositories:` y de `roles.*.repositories`; nunca `workspace.specs_repository`. Lo usan la lista de entradas (`document.go:421`) y la validación del parche (`patch.go:92`, rechaza `repositories[<specs>].*` con `key_not_applicable`).
- El motor sí admite la entrada: `internal/branch/planner.go:574` (`repoPolicy`) aplica `policy.For(RelPath)` también al repositorio de specs, de modo que `repositories: [{path: <specs>, integration_branch: main}]` funciona (es el arreglo manual de KVP25).
- `internal/branch/engine/ensure.go:350-364` (`checkPlan`): solo `ensure` llama a `checkSpecsRepository` (`ensure_repos.go:214-223`). `internal/branch/engine/status.go:39-64` (`Status`) planifica y describe sin comprobarlo: sale `ready`.
- `internal/branch/ensure_exception.go:87-101` (`SpecsRepoNotOnIntegration`): la continuación es siempre `git -C <specs> switch <integración>`, exista o no la rama.
- No hay orden de CLI para Ajustes: solo el panel (`internal/dashboard/settings_api.go`) escribe `axiom.yaml` con `internal/settings`.
- ¿Dónde más? `publication.go:95` (`PublicationIntegrationBranch`) ya comprueba la rama del repositorio de specs al publicar; `done` y `archive` no tocan el repositorio de specs (sin ramas). Sin más casos.

### H-29

- `internal/dashboard/service.go:531-535` (`inspectIncrement`): `readyForDesign := hasSpec && !hasDesign`, por presencia de ficheros; no consulta compuertas ni status. `assets/js/core/increment.js:71-82` (`statusFlag`) y `screens/incrementos.js:28` lo muestran.
- El panel ya tiene la pasarela al status nativo: `GatesGateway.Stop` (`internal/dashboard/gates_port.go:15`, implementación `internal/cli/gates_gateway.go:30-77`) devuelve `NextRecommended` y la pregunta de la compuerta; la usa la ruta de parada (`service_gates.go:321`).
- El listado se cachea por carpeta (`poll_cache.go:104`, huella de las entradas de primer nivel: `gates.yaml` y `kickoff.yaml` incluidos), así que el status se consulta solo cuando cambia la carpeta.
- Restricción: `service.go` (1742 líneas) e `inspectIncrement` (196) están en `.size-baseline.txt`; la lógica nueva va en un fichero propio.

### H-31

- `internal/hub/manager.go:239, 393, 413, 445, 454, 474`: `IsConfigured = fileExists(<ruta>/axiom.yaml)`, seis sitios. En multirepo la maestra solo lleva `.axiom-workspace` y la configuración vive en el repositorio de specs.
- `cmd/axiom/main.go:201` (`hasWorkspaceConfig`) ya acepta el puntero; el hub no.

### H-03

- `cmd/axiom/main.go:1209-1216`: con un Axiom propio en el puerto (`ProbeOurs`) imprime «Axiom ya está activo» y llama a `openUISession`, que con `--no-browser` no hace nada (`cmd/axiom/ui_launch.go:134-153`) y sin él abre la página puente en el navegador predeterminado.
- El código de sesión lo acuña la CLI en local con el secreto (`dashboard.NewSessionCode`, `session.go:235`) y `dashboard.AuthURL` (`session.go:453`) da el enlace de canje: imprimirlo no exige leer `panel-secret` desde fuera del proceso.
- Restricción: `cmd/axiom/main.go` (2094 líneas) y `main` (186) están en `.size-baseline.txt`.

### Decisiones del triaje

Siguen siendo válidas con lo encontrado.

## Decisiones

- **H-30.** En multirepo, `repositoryCandidates` incluye `workspace.specs_repository` (ruta relativa, normalizada, distinta de `.`), de modo que Ajustes la lista y el parche la admite. `branch status` con cambio aplica `checkSpecsRepository` sobre el plan y rechaza igual que `ensure`. La continuación distingue: si la rama de integración existe en el repositorio de specs (local o `origin/`), `git switch`; si no, fijar `repositories[<ruta>].integration_branch` en Ajustes del panel o en `axiom.yaml`.
- **H-29.** El listado pide la parada a la pasarela de compuertas para cada cambio activo (dentro de la entrada cacheada) y la proyecta: `nextRecommended` y `pendingGate`. Con `await-gate` se apagan las banderas por ficheros que proponen avanzar (spec, design, verificación global, archivo) y la bandera pasa a «Compuerta <gate> pendiente»; con un status conocido, «Listo para design» exige `nextRecommended: design`. Sin pasarela o si el status falla, queda la inferencia actual.
- **H-31.** El hub decide «configurado» con `workspace.LocateAt`: hay `ConfigPath`, propio o por el puntero.
- **H-03.** Bandera `--print-url`: imprime el enlace de canje de un solo uso (`AuthURL`, 60 s) en lugar de abrir el navegador, con el servidor ya activo, desacoplado o en primer plano.

## Spec viva

### Capacidad: change-branch-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Papel del Repositorio según la Topología (RF-BRA-05)

El tratamiento de cada repositorio DEBE depender de su papel:

- **`monorepo-embedded`**: el repositorio del planning home es un repositorio con rama de cambio y recibe el modelo de RF-BRA-04, con worktree según el modo de trabajo.
- **`multirepo`, repositorio de specs**: se trabaja SIEMPRE in situ, en su rama de integración. `ensure` NO DEBE crear en él ramas del cambio, ramas de rol, ramas de archivado ni worktrees. `ensure` NO DEBE hacer checkout en él: si no está en su rama de integración, o está en una rama de rol del cambio, DEBE rechazar con `specs_repo_not_on_integration`, nombrando la rama actual y la continuación. `status` con cambio DEBE aplicar la misma comprobación y rechazar igual. Si la rama de integración no existe en el repositorio de specs (ni local ni en `origin`), la continuación DEBE indicar cómo fijarla: `repositories[<ruta>].integration_branch` en Ajustes del panel o en `axiom.yaml`.
- **`multirepo`, repositorios de código**: cada repositorio tocado por algún rol del cambio recibe el modelo de RF-BRA-04 desde su propia rama de integración.

Git no admite dos worktrees sobre la misma rama, por lo que la integración del repositorio de specs solo puede trabajarse in situ.

#### Scenario: El repositorio de specs de un multirepo no recibe ramas ni worktrees
- **DADO** un multirepo con el repositorio de specs en su rama `main`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** el repositorio de specs conserva `main` desplegada, sin rama `feat/x` ni worktree
- **Y** el JSON lo lista como trabajado in situ con su raíz git absoluta y su rama de integración

#### Scenario: Repositorio de specs fuera de su rama de integración
- **DADO** un multirepo cuyo repositorio de specs está desplegado en `feat/otro`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con `specs_repo_not_on_integration` nombrando `feat/otro` y `main`
- **Y** no se hace checkout ni se crea ninguna rama

#### Scenario: Repositorio de specs en una rama de rol del cambio
- **DADO** un multirepo cuyo repositorio de specs está en `feat/x-core`
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** se rechaza con `specs_repo_not_on_integration`

#### Scenario: status aplica la comprobación del repositorio de specs
- **DADO** un multirepo cuyo repositorio de specs está en `main` y cuya integración efectiva es `develop`
- **CUANDO** se ejecuta `status --change x`
- **ENTONCES** se rechaza con `specs_repo_not_on_integration`, igual que `ensure`

#### Scenario: La integración del repositorio de specs no existe
- **DADO** un multirepo cuyo repositorio de specs solo tiene `main` y cuya integración efectiva es `develop`
- **CUANDO** `ensure --change x` rechaza con `specs_repo_not_on_integration`
- **ENTONCES** la continuación no propone `git switch develop`
- **Y** indica fijar `repositories[<ruta>].integration_branch` en Ajustes del panel o en `axiom.yaml`

#### Scenario: En monorepo embebido el repositorio del planning home recibe la rama del cambio
- **DADO** un monorepo `monorepo-embedded` con un rol
- **CUANDO** se ejecuta `ensure --change x`
- **ENTONCES** el repositorio del planning home recibe la rama `feat/x` y, en modo `worktree`, un worktree
```

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Ajustes del repositorio de specs en multirepo (prov:WEB:1)

En un proyecto `multirepo`, los ajustes por repositorio DEBEN ofrecer el repositorio de specs declarado en `workspace.specs_repository` junto a los de los roles, con sus mismos campos (`integration_branch`, `branch_prefix`, `promotion`, `branch_template`), y el parche DEBE admitir `repositories[<ruta del repositorio de specs>].<campo>`.

#### Scenario: Fijar la integración del repositorio de specs desde Ajustes
- **DADO** un multirepo con `workspace.specs_repository: specs` y `git.integration_branch: develop`
- **CUANDO** se guarda `repositories[specs].integration_branch: main` desde Ajustes
- **ENTONCES** `axiom.yaml` queda con la entrada `{path: specs, integration_branch: main}`
- **Y** no hace falta editar `axiom.yaml` a mano

### Requirement: La atención del panel sigue el status nativo (prov:WEB:2)

El listado de cambios DEBE proyectar el `nextRecommended` del status nativo de cada cambio activo cuando pueda leerlo. Con `await-gate`, el cambio NO DEBE figurar como listo para spec, design, verificación global ni archivo, y DEBE señalarse la compuerta pendiente. Con otro valor, «Listo para design» DEBE exigir `nextRecommended: design`. Si el status no se puede leer, el listado conserva la inferencia por ficheros.

#### Scenario: Compuerta spec pendiente
- **DADO** un cambio activo con spec y sin design cuyo status dice `nextRecommended: await-gate` con la compuerta `spec`
- **CUANDO** se abre Inicio
- **ENTONCES** el cambio aparece con «Compuerta spec pendiente» y no con «Listo para design»

### Requirement: Proyecto configurado por el puntero de workspace (prov:WEB:3)

El selector de proyectos DEBE considerar configurado un proyecto cuya carpeta registrada tenga un `axiom.yaml` propio o un puntero `.axiom-workspace` que resuelva a uno.

#### Scenario: Multirepo con puntero
- **DADO** un multirepo cuya carpeta maestra solo tiene `.axiom-workspace` y cuyo `axiom.yaml` vive en el repositorio de specs
- **CUANDO** se listan los proyectos del hub
- **ENTONCES** el proyecto no lleva la etiqueta «Sin configurar»

### Requirement: Enlace de sesión en texto (prov:WEB:4)

`axiom ui --print-url` DEBE imprimir en la salida estándar un enlace de canje de un solo uso, ligado al puerto y con vigencia de 60 s, en lugar de abrir el navegador, tanto con el servidor ya activo como al arrancarlo. El código lo acuña la CLI en su propio proceso: nadie fuera de él lee `panel-secret`.

#### Scenario: Servidor ya activo
- **DADO** un panel propio escuchando en el puerto 47711
- **CUANDO** se ejecuta `axiom ui --port 47711 --print-url`
- **ENTONCES** se imprime `http://127.0.0.1:47711/auth?code=…`
- **Y** no se abre ningún navegador ni se escribe la página puente
```

## Modo TDD

`openspec/config.yaml` no activa TDD estricto y la sesión no lo configura: comprobaciones funcionales, con cada prueba nueva vista en rojo antes del arreglo (exigencia del plan de correcciones). Ejecutor: `go test` de los paquetes tocados con `-run` (en `internal/cli`, solo los tests afectados); `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas de producción; sin disparadores de delegación). Previsión: unas 200 líneas de producción y unas 450 de pruebas; una PR (`axiom.yaml` no declara `delivery.split_hint_lines`).

- [ ] **T1 (H-30a).** Ajustes ofrece el repositorio de specs de un multirepo (`internal/settings`).
- [ ] **T2 (H-30b).** `branch status` aplica `checkSpecsRepository`; la continuación de `specs_repo_not_on_integration` dice cómo fijar la rama cuando no existe (`internal/branch`, `internal/branch/engine`).
- [ ] **T3 (H-29).** El listado del panel proyecta `nextRecommended` y la compuerta pendiente (`internal/dashboard`).
- [ ] **T4 (H-31).** El hub sigue `.axiom-workspace` para «configurado» (`internal/hub`).
- [ ] **T5 (H-03).** `axiom ui --print-url` (`cmd/axiom`).
- [ ] **T6.** Cierre: `axiom archive integrate --odd panel-multirepo`, `pre-pr-check`, PR, checks obligatorios, merge commit y `done`.

## Criterios de aceptación

- En un multirepo, Ajustes lista el repositorio de specs y guardar su `integration_branch` lo escribe en `axiom.yaml`.
- `axiom branch status --change x` rechaza con `specs_repo_not_on_integration` en el mismo caso que `ensure`; si la rama no existe, la continuación no propone `git switch`.
- Con la compuerta `spec` pendiente, el panel no dice «Listo para design».
- Un multirepo con puntero no sale «Sin configurar» en el selector.
- `axiom ui --print-url` imprime el enlace con el servidor ya activo y no abre el navegador.

## Verificación en F7

- Alta por la UI en la copia «UI» sin editar `axiom.yaml` a mano: fijar `integration_branch` del repositorio de specs desde Ajustes y comprobar que `axiom branch ensure` pasa.
- Con un panel en marcha, `axiom ui --print-url` da un enlace que abre la sesión en otro navegador.

## Candidatos a hallazgo

(Se rellena durante la implementación.)

## Progreso

- 2026-12-08: worktree creado sobre `origin/main` `c6b9b9d69`; exploración y documento.

## Siguiente paso

T1: prueba en rojo de `repositoryCandidates` con el repositorio de specs y arreglo.
