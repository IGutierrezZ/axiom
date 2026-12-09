# ODD: Alta multirepo completa por CLI y avisos de `init` (alta-multirepo-cli)

Rama: `inc/alta-multirepo-cli` · Worktree: `C:\repos\axiom-wt\alta-multirepo-cli\axiom`
Origen: plan de correcciones KVP25, sesión S06 (U5: H-01, H-02, H-08, H-11, H-22).

## Objetivo

Que el alta de un proyecto `multirepo` se haga entera desde `axiom init`, sin preguntas, y que ni `init` ni `axiom workspace validate` den por buena una configuración multirepo que deja la spec fuera de git o sin roles reales. Que `axiom.yaml` quede confirmado en local en su repositorio tras el alta, y que `status` y `doctor` avisen mientras no esté versionado.

## Problema y porqué

- **H-01.** `axiom init` solo admite `--topology`, `--path` y opciones de perfil y worktree. `hub.InitOptions` ya tiene `SpecsRepository` y `Roles`, que solo usa la UI. Sin vía CLI no hay alta reproducible ni onboarding con scripts. Decisión del triaje (2026-12-08): el CLI completo es la vía oficial del alta multirepo.
- **H-02.** `init --topology multirepo` en una carpeta maestra sin versionar escribe `axiom.yaml` y `openspec/` en la maestra, con un único rol `fullstack` en `.`, y `validate` responde `COMPLIANT`. La spec queda fuera de git y no hay roles reales.
- **H-08.** `technical_context.*` se resuelve contra `workspaceRoot` (el repositorio de specs en un multirepo con repositorio propio), pero `axiom.example.yaml` dice «relativas a la carpeta maestra». Con la base equivocada `validate` solo avisa.
- **H-11.** `init` deja el proyecto como activo del hub y solo lo dice con `[ACTIVO]` junto a la ruta del registro.
- **H-22.** Tras el alta, `axiom.yaml` sigue sin seguimiento mientras `sdd publish` sube documentos que dependen de él. `.gates.lock` tampoco está en ningún ignore.

## Decisiones

- Sintaxis de roles por CLI: `--role <clave>=<repo>[,<repo>…]` repetible, y `--role-tech <clave>=<tech>[,<tech>…]` repetible para la tecnología. `--specs-repo <ruta>` y `--integration-branch <rama>` (esta última escribe `git.integration_branch`). Todas se validan con las reglas que ya aplica el alta de la UI, antes de escribir nada.
- H-02: dos avisos (no errores), tal como decidió el triaje: la spec en una carpeta que no está en ningún repositorio git, y los repositorios git encontrados bajo la maestra con la orden `axiom init` que los declara. `validate` añade, en multirepo, el aviso de spec sin versionar y el de repositorio de rol que no es git.
- H-08: el ejemplo y el manual pasan a decir que `technical_context` es relativo a `workspaceRoot`. El aviso de ruta inexistente nombra esa base. Pasa a error solo el caso inequívoco: la ruta no existe bajo `workspaceRoot` pero sí bajo la carpeta maestra (escrita con la base equivocada). Una ruta que no existe en ninguna de las dos sigue siendo aviso (RF-CTX-02: un documento mantenido puede crearse al archivar).
- H-22: el commit local lo hace `hub.Init`, que comparten el CLI y la UI. Solo confirma `axiom.yaml` (`git commit --only`), solo si el alta lo escribió y está dentro de un repositorio git; un fallo (sin identidad, hooks) es un aviso con la orden manual, nunca un error del alta. El push queda a la persona.
- `.gates.lock` se excluye en `.git/info/exclude` (estado local, como `.axiom/state.json`), desde el único escritor del cerrojo (`kickoff.AppendGateChecked`).

## Alcance autorizado

`cmd/axiom/main.go` (`initCommand`), `internal/hub` (alta), `internal/workspace` (validación), `internal/cli` (doctor y status), `internal/sddstatus`, `internal/state`, `internal/kickoff`, `internal/gitcommon`, `axiom.example.yaml`, `docs/manual-de-inicio.md` y este documento. Nada de KVP25.

## Modo TDD

Activo por el brief de la sesión (RED observado antes de cada corrección). Runner: `go test ./<paquete> -run <Test>`; en `cmd/axiom` e `internal/cli`, siempre con `-run`.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

- **H-01.** `cmd/axiom/main.go:1695-1756`: `initCommand` define `--name`, `--path`, `--topology`, `--force`, `--profile`, `--spec-only`, `--worktree-mode` y `--worktree-root`, y llama a `ini.Init` sin `SpecsRepository` ni `Roles`. `internal/hub/types.go:82-96`: `InitOptions.SpecsRepository` y `Roles` existen; solo los rellena `internal/dashboard/service.go:982-989`. No existe opción de rama de integración: `buildAxiomYamlWithRoles` (`internal/hub/init.go:387`) no escribe bloque `git:`. La validación previa (`internal/hub/init_validate.go:84-98`, `validatePlan`) ya rechaza repositorios y claves inadmisibles sin escribir.
- **H-02.** `internal/hub/init_validate.go:164-228`: sin roles ni detección, `planConfig` deja `fullstack` en `.`; `specs_repository` cae a `openspec` (`detector.go:194`). `internal/hub/init.go:156-347` no mira si el planning home está en git ni qué repositorios hay. `cmd/axiom/main.go:500-585` (`runValidate`): solo `ValidateRepositoryPolicies` mira git, y solo para el bloque `repositories:`. `internal/cli/doctor_workspace.go:105-161` ya avisa de rol y specs fuera de git: el patrón existe en `doctor`, falta en `init` y `validate`.
- **H-08.** `internal/workspace/validator.go:221-260` resuelve con `filepath.Join(workspaceRoot, …)`; los demás consumidores también (`internal/techcontext/scope.go:126`, `internal/branch/publication.go:155`). La spec (`openspec/specs/project-technical-context/spec.md:78`) ya dice `workspaceRoot`. Solo el ejemplo (`axiom.example.yaml:255`) dice «carpeta maestra». Otras menciones de «carpeta maestra» del ejemplo y del manual (`axiom.example.yaml:24` `skill_roots`, `:231` `repositories`, `docs/manual-de-inicio.md:190,404`) son correctas: esas rutas sí son de la maestra.
- **H-11.** `cmd/axiom/main.go:1791-1793` imprime `Registro global: <ruta> [ACTIVO]`; `internal/hub/init.go:307` llama a `SetActive` sin informar del proyecto activo anterior.
- **H-22.** `internal/hub/init.go:254-260` escribe `axiom.yaml` y no lo confirma; ningún verbo mira si está versionado. `.gates.lock` lo crea `internal/kickoff/ledger.go:103` y no está en ninguna exclusión (`internal/state/project_ignore.go` solo excluye el estado y el contexto importado). S11 (ado-mejoras) no lo toca en su rama a fecha de hoy.
- **¿Dónde más?** `doctor` ya avisa de specs y roles fuera de git; `validate` no. Las rutas `repositories[].path` y `roles.*.repositories` se resuelven contra la maestra en todos los consumidores: coherente con el ejemplo. Ningún otro verbo de alta escribe `axiom.yaml` (`project add` solo registra).
- **Validez del triaje.** Las cinco decisiones siguen siendo válidas con el código actual.

## Tareas

- [x] T1 (H-01): `axiom init` acepta `--specs-repo`, `--integration-branch`, `--role` y `--role-tech`; la rama escribe `git.integration_branch`. Manual actualizado. Ruta: inline.
- [x] T2 (H-02a): `init` avisa de la spec fuera de git; `validate` avisa en multirepo de spec sin versionar y de rol que no es git. Ruta: inline.
- [x] T3 (H-02b): `init` multirepo lista los repositorios git bajo la maestra y propone la orden completa. Ruta: inline.
- [x] T4 (H-08): ejemplo y manual con `workspaceRoot`; el aviso nombra la base; error si la ruta solo existe bajo la maestra. Ruta: inline.
- [x] T5 (H-11): `init` dice claramente qué proyecto queda activo y cuál lo era. Ruta: inline.
- [x] T6 (H-22a): el alta confirma `axiom.yaml` en local y deja el push a la persona. Ruta: inline.
- [x] T7 (H-22b): `axiom sdd status` (nota) y `axiom doctor` avisan de `axiom.yaml` sin versionar. Ruta: inline.
- [x] T8 (H-22c): `.gates.lock` excluido en `.git/info/exclude` al registrar una compuerta. Ruta: inline.
- [x] T9: integrar la spec viva y cerrar la feature.

Rutas: todas inline (unidades de menos de ~150 líneas cada una, sin paralelismo útil: comparten `init`).

## Spec viva

### Capacidad: multi-project-hub

```openspec
## ADDED Requirements

### Requirement: Alta Multirepo Completa con Opciones de `axiom init` (RF-HUB-14)

`axiom init` DEBE aceptar, sin preguntar nada, las opciones del alta multirepo: `--specs-repo <ruta>` (repositorio de especificaciones propio, relativo a la carpeta maestra, con la misma disposición que el formulario del dashboard: `axiom.yaml` y `openspec/` en ese repositorio y el puntero `.axiom-workspace` en la maestra), `--role <clave>=<repo>[,<repo>...]` repetible (un rol y sus repositorios, relativos a la carpeta maestra), `--role-tech <clave>=<tech>[,<tech>...]` repetible (la tecnología de un rol declarado con `--role`) y `--integration-branch <rama>` (escribe `git.integration_branch` en el `axiom.yaml` generado). `--specs-repo`, `--role` y `--role-tech` DEBEN rechazarse fuera de `--topology multirepo`. Una opción sin clave o sin valores, un rol repetido, una tecnología de un rol no declarado, una ruta inadmisible o una rama que no es un nombre de referencia válido DEBEN rechazarse con código distinto de cero antes de escribir ni registrar nada, y las rutas y claves DEBEN validarse con las mismas reglas que el alta del dashboard.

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

### Requirement: El Alta Multirepo Avisa de la Spec sin Versionar y Lista los Repositorios Git (RF-HUB-15)

Un alta `multirepo` que deja el planning home en una carpeta que no pertenece a ningún repositorio git DEBE avisarlo en las notas del resultado, nombrando el planning home y la continuación (`axiom init --specs-repo <repo>` o versionar la carpeta). Un alta `multirepo` sin `--specs-repo` o sin roles DEBE listar en las notas los repositorios git que cuelgan directamente de la carpeta maestra y proponer la orden `axiom init` que los declara. Ninguno de los dos avisos cambia el resultado del alta.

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

### Requirement: `axiom init` Dice qué Proyecto Queda Activo en el Hub (RF-HUB-16)

Cuando `axiom init` registra el proyecto y lo marca como activo (RF-HUB-04, punto 3), su salida DEBE decir con texto explícito qué proyecto queda activo y que `axiom ui` sin `--path` lo abrirá. Si había otro proyecto activo, DEBE nombrarlo y dar la orden para volver a él (`axiom project switch <id>`). La salida NO DEBE limitarse a una marca junto a la ruta del registro.

#### Scenario: Había otro proyecto activo
- **DADO** el hub con el proyecto `anterior` activo
- **CUANDO** se ejecuta `axiom init --name nuevo`
- **ENTONCES** la salida dice `Proyecto activo del hub: nuevo (antes: anterior)`, que `axiom ui` sin `--path` abrirá este proyecto y `axiom project switch <id de anterior>`

#### Scenario: No había proyecto activo
- **DADO** un hub sin proyecto activo
- **CUANDO** se ejecuta `axiom init --name nuevo`
- **ENTONCES** la salida dice `Proyecto activo del hub: nuevo` sin ofrecer volver a ninguno

### Requirement: El Alta Confirma `axiom.yaml` en Local y se Avisa Mientras no Esté Versionado (RF-HUB-17)

Cuando el alta (por `axiom init` o por el dashboard) escribe un `axiom.yaml` dentro de un repositorio git (el de especificaciones en `multirepo`, el del proyecto en `monorepo-embedded`), DEBE confirmarlo en local con un commit que solo lleve ese fichero (lo que la persona tuviera preparado sigue preparado) y NUNCA DEBE hacer push: una nota del resultado DEBE nombrar el repositorio, la rama, el commit y la orden `git -C <repositorio> push`. Si el commit falla, el alta NO DEBE fallar: una nota DEBE dar las órdenes para confirmarlo y subirlo a mano. Fuera de git, o con el fichero ya versionado y sin cambios, no hay commit ni nota. Mientras `axiom.yaml` siga sin seguimiento en su repositorio git, `axiom sdd status` DEBE avisarlo en `notes` y `axiom doctor` DEBE avisarlo (estado de aviso, no de fallo), nombrando el fichero y la continuación; ninguno de los dos avisos bloquea.

#### Scenario: Alta multirepo con repositorio de specs git
- **DADO** una carpeta maestra con el repositorio git `repo-specs`
- **CUANDO** se ejecuta el alta multirepo con `--specs-repo repo-specs` y roles
- **ENTONCES** `repo-specs` tiene un commit que añade `axiom.yaml`, que queda limpio
- **Y** una nota da la orden `git -C <repo-specs> push` y no se ha hecho push

#### Scenario: El commit solo lleva `axiom.yaml`
- **DADO** un repositorio git con `otro.txt` preparado
- **CUANDO** se ejecuta el alta en él
- **ENTONCES** el commit del alta solo contiene `axiom.yaml`
- **Y** `otro.txt` sigue preparado

#### Scenario: Fuera de git no hay commit
- **DADO** una carpeta que no está en ningún repositorio git
- **CUANDO** se ejecuta el alta
- **ENTONCES** no hay commit ni nota de commit

#### Scenario: `status` y `doctor` avisan de un `axiom.yaml` sin versionar
- **DADO** un repositorio git con historia cuyo `axiom.yaml` está sin seguimiento
- **CUANDO** se ejecutan `axiom sdd status` y `axiom doctor`
- **ENTONCES** `notes` del status incluye un aviso que nombra `axiom.yaml`, el repositorio y las órdenes para confirmarlo y subirlo
- **Y** `doctor` da un aviso con remedio en la comprobación `project:config_versioned`
- **Y** ninguno de los dos bloquea ni cambia la ruta recomendada

#### Scenario: El status no lanza git para saberlo
- **DADO** el mismo repositorio
- **CUANDO** se ejecuta `axiom sdd status`
- **ENTONCES** el seguimiento se lee del índice de git sin lanzar procesos; un índice que no se puede interpretar (dividido, SHA-256) o inexistente no produce aviso
```

### Capacidad: workspace-topology

```openspec
## ADDED Requirements

### Requirement: `axiom workspace validate` Avisa de un Multirepo sin Versionar (RF-TOP-26)

En `multirepo`, `axiom workspace validate` DEBE añadir a sus advertencias, sin alterar el resultado ni el código de salida, un aviso cuando el planning home no pertenece a ningún repositorio git y uno por cada repositorio de rol que existe pero no pertenece a ninguno, nombrando el rol, la ruta declarada y la resuelta. Un repositorio de rol inexistente sigue siendo el error que ya reporta la validación. En `monorepo-embedded` no hay estos avisos.

#### Scenario: Multirepo con la spec y el rol en una maestra sin versionar
- **DADO** un `axiom.yaml` `multirepo` con `specs_repository: openspec` y el rol `fullstack` en `.`, en una carpeta que no está en ningún repositorio git
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** el resultado es `COMPLIANT` con código 0
- **Y** las advertencias nombran la spec sin versionar y el repositorio `.` del rol `fullstack`

#### Scenario: Multirepo versionado
- **DADO** un multirepo cuyo repositorio de specs y cuyos repositorios de rol son repositorios git
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** no hay advertencias de versionado
```

### Capacidad: project-technical-context

```openspec
## MODIFIED Requirements

### Requirement: Validación del Contexto Técnico (RF-CTX-02)

La sintaxis (modos admitidos, claves desconocidas, `paths` no vacío, rutas relativas y contenidas, `entry` contenida en `paths` y solapes entre modos) DEBE validarse al cargar `axiom.yaml`. Una ruta declarada que no existe relativa a `workspaceRoot` NO DEBE ser un error: DEBE reportarse como advertencia sin alterar el código de salida, nombrando `workspaceRoot` como la base de la ruta, porque un documento mantenido puede crearse en archive (RF-ARC-04). La excepción es una ruta que no existe relativa a `workspaceRoot`, distinto de la carpeta maestra, pero sí relativa a la carpeta maestra y dentro de `workspaceRoot`: se escribió con la base equivocada y DEBE reportarse como error que nombra la ruta, la base `workspaceRoot`, la carpeta maestra y la ruta corregida relativa a `workspaceRoot`. Toda violación DEBE reportarse en español nombrando la ruta y la regla, y `axiom workspace validate` DEBE finalizar con código de salida `1` si hay alguna. Con `maintained` declarado, `axiom workspace validate` DEBE reportar además como error la incompatibilidad con un almacén de artefactos sin ficheros (`engram` o `none`), según RF-CTX-17.
(Previously: una ruta inexistente era siempre una advertencia, que no nombraba la base, aunque existiera relativa a la carpeta maestra; validaba también los solapes con `baseline.documents` y citaba un requisito de `spec-baseline-declaration`)

#### Scenario: Ruta inexistente solo avisa
- **DADO** un modo `maintained` con `paths: [context/arquitectura.md]` y ese fichero inexistente en las dos bases
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta una advertencia que nombra la ruta y `workspaceRoot` como su base
- **Y** el resultado es `COMPLIANT` y el código de salida es `0`

#### Scenario: Ruta escrita con la base de la carpeta maestra
- **DADO** un multirepo con repositorio de specs propio `repo-specs`, el directorio `repo-specs/context/` y un modo con `paths: [repo-specs/context]`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta un error que nombra `repo-specs/context`, la base `<maestra>/repo-specs` y la ruta corregida `context`
- **Y** el código de salida es `1`

#### Scenario: Lista de rutas vacía
- **DADO** un modo con `paths: []`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta en español que el modo requiere al menos una ruta
- **Y** el código de salida es `1`

#### Scenario: Modo desconocido
- **DADO** un bloque `technical_context:` con una clave `readonly:` en lugar de `reference:`
- **CUANDO** se carga `axiom.yaml`
- **ENTONCES** la carga falla nombrando la clave desconocida y los modos admitidos
- **Y** `axiom workspace validate` finaliza con código `1`
```

### Capacidad: sdd-docs-publication

```openspec
## ADDED Requirements

### Requirement: El Cerrojo de Compuertas Queda Fuera de Git (RF-PUB-15)

Al registrar una compuerta en un cambio que está dentro de un repositorio git, Axiom DEBE añadir el patrón sin anclar `.gates.lock` al `info/exclude` del repositorio común (el que leen todos sus worktrees), bajo su propio encabezado, de forma idempotente y conservando las líneas ajenas, para que el cerrojo de `gates.yaml` de cualquier cambio, activo o archivado, no aparezca en `git status`. Un fallo al escribir `info/exclude` NO DEBE impedir el registro de la decisión. Fuera de git no hay nada que excluir. Esta exclusión no cambia cómo `publish`, el status y `done` ya tratan el cerrojo.

#### Scenario: Registrar una compuerta excluye el cerrojo
- **DADO** un cambio dentro de un repositorio git sin `.gates.lock` en `info/exclude`
- **CUANDO** se registra una compuerta
- **ENTONCES** `info/exclude` contiene la línea `.gates.lock`
- **Y** `git status --untracked-files=all` no lista el cerrojo

#### Scenario: Un segundo registro no duplica la entrada
- **DADO** el mismo cambio con la entrada ya escrita
- **CUANDO** se registra otra compuerta
- **ENTONCES** `info/exclude` contiene la línea `.gates.lock` una sola vez
```

## Verificación en F7

- Repetir el alta multirepo de KVP25 con `axiom init --topology multirepo --specs-repo … --role …` y comprobar `validate`, el commit local en el repositorio de specs y el aviso de `doctor` antes del push.

## Candidatos a hallazgo

- `axiom uninstall` retira las líneas de estado de proyecto que Axiom añadió a `info/exclude` (`RemoveProjectStateIgnored`), pero no las del contexto importado ni la nueva de `.gates.lock`. Inocuo (son exclusiones locales), pero asimétrico con lo que documenta `docs/usage.md:159`.
- La batería completa de `internal/branch/engine` supera los 10 min por defecto de `go test` en Windows local; las pruebas focalizadas pasan en 33 s. Solo afecta a quien la lance entera en local.

## Progreso

- 2026-12-09: exploración y documento.
- 2026-12-09: T1–T8 implementadas con RED→GREEN y pruebas focalizadas en verde (`internal/hub`, `internal/workspace`, `internal/gitcommon`, `internal/sddstatus`, `internal/kickoff`, `internal/state`, `internal/sddpublish`, `internal/changestart`, `internal/dashboard`, `internal/settings`; `internal/cli`, `cmd/axiom` e `internal/branch/engine` con `-run`). T9: spec viva integrada con `axiom archive integrate --odd`.

## Commits

| Tarea | Commit |
|---|---|
| T1 (H-01) | 6717d1a2d feat(init): alta multirepo completa por opciones del CLI |
| T2 (H-02a) | 50dd0913e fix(init): avisar de un multirepo con la spec o los roles fuera de git |
| T3 (H-02b) | c7f2367e8 feat(init): listar los repositorios git de la carpeta maestra en el alta multirepo |
| T4 (H-08) | db71ad453 fix(workspace): una sola base para las rutas de technical_context |
| T5 (H-11) | 7992f4bbe fix(init): decir qué proyecto queda activo en el hub |
| T6 (H-22a) | 5122a8d6c feat(init): confirmar en local el axiom.yaml del alta |
| T7 (H-22b) | cc9a4946a feat(status): avisar en status y doctor de un axiom.yaml sin versionar |
| T8 (H-22c) | 6d0f4c5ed fix(kickoff): excluir .gates.lock de git al registrar una compuerta |
| T9 | docs(odd): integrar la spec viva de alta-multirepo-cli y cerrar la feature |
| Guardas previas | refactor(init): trocear initCommand e Init para el trinquete de tamaño; cita heredada fuera del documento |

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:HUB:1
    definitive: RF-HUB-14
    capability: multi-project-hub
    requirement: Alta Multirepo Completa con Opciones de `axiom init` (RF-HUB-14)
  - provisional: prov:HUB:2
    definitive: RF-HUB-15
    capability: multi-project-hub
    requirement: El Alta Multirepo Avisa de la Spec sin Versionar y Lista los Repositorios Git (RF-HUB-15)
  - provisional: prov:HUB:3
    definitive: RF-HUB-16
    capability: multi-project-hub
    requirement: '`axiom init` Dice qué Proyecto Queda Activo en el Hub (RF-HUB-16)'
  - provisional: prov:HUB:4
    definitive: RF-HUB-17
    capability: multi-project-hub
    requirement: El Alta Confirma `axiom.yaml` en Local y se Avisa Mientras no Esté Versionado (RF-HUB-17)
  - provisional: prov:TOP:1
    definitive: RF-TOP-26
    capability: workspace-topology
    requirement: '`axiom workspace validate` Avisa de un Multirepo sin Versionar (RF-TOP-26)'
  - provisional: prov:PUB:1
    definitive: RF-PUB-15
    capability: sdd-docs-publication
    requirement: El Cerrojo de Compuertas Queda Fuera de Git (RF-PUB-15)
```
