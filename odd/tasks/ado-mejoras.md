# ODD: mejoras del plugin de Azure DevOps y del archivo (ado-mejoras)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ado-mejoras.md`. Espejo Engram: `odd/ado-mejoras/tasks`.
> Rama: `inc/ado-mejoras` · worktree `C:\repos\axiom-wt\ado-mejoras\axiom` · base `origin/main` `881ed7e2e`.
> Sesión S11 (calle D, ola 2) del plan de correcciones de la prueba KVP25: H-50, H-52, H-06 y H-57.

## Objetivo

Que lo que el plugin `azure-devops` y el cierre de un cambio cuentan a la persona sea exacto y que pueda ver lo que Axiom escribiría en un tracker productivo antes de escribirlo:

- **H-50.** Sin `user.name`/`user.email` el aviso `assignment_skipped` dice qué falta, en vez de pedir `connect`.
- **H-52.** Documentar el código de salida de `secret status` y que lo que escribe Axiom figura como hecho por el dueño del PAT. Explorar el worktree de código en un cambio sin código.
- **H-06.** `--dry-run` en los verbos que escriben en el tracker: muestra las escrituras sin enviarlas.
- **H-57.** `integration` con `attestation` exige texto; explorar si el archivo cierra la Task del rol; `.gates.lock` fuera de lo publicado.

## Exploración (en `881ed7e2e`)

### H-50 · aviso `assignment_skipped`

- Causa confirmada: `internal/integrations/azuredevops/deliver.go:89-100` (`assigneeFor`) añade a todo motivo el remedio «guarda tu identidad con `axiom integrations connect`», también cuando el actor del evento es `cli` porque falta la identidad git (`deliver.go:97-98`). El actor sale de `defaultActor` (`internal/cli/integrations_events.go:218`, `internal/cli/sdd_actor_identity.go:40-46`), que devuelve `cli` sin `user.name`/`user.email`.
- RED: `TestDeliverRoleStartWithoutGitIdentityNamesGitConfigNotConnect` falló con el texto antiguo (pide `connect`, no nombra `user.name`).
- ¿Dónde más? `lifecycle.go:250` (`assignmentOp`) emite `assignment_skipped` por fallo al leer miembros, con su propio texto correcto. El caso «el actor no es quien entrega» (`deliver.go:99-100`) también pide `connect`: RF-ADO-25 lo exige así (`openspec/specs/azure-devops-adapter/spec.md:819`, escenario «Evento originado por otra persona»), de modo que se conserva y se añaden los dos nombres para que se entienda.
- Decisión del triaje (mejorar): válida.

### H-52 · qué escribe Axiom en ADO

- **Código de salida de `secret status`.** `internal/cli/integrations.go:607-642`: sale con 0 aunque el secreto falte (`missing`, `:628`), 1 si el plugin o el `--name` no existen (`:617-621`) y 2 solo en errores de uso: sin `--plugin` (`:613-616`), opción desconocida (`:168-181`). Lo observado en F6 («2 cuando falta el secreto») era un error de uso; la ayuda (`:114-118`) no nombra los códigos. Se documentan en la ayuda y en el manual.
- **Autoría.** Ni `docs/` ni la ayuda de `secret set`/`connect` dicen que las escrituras figuran en el historial como hechas por el dueño del PAT (búsqueda de «PAT», «dueño», «en nombre» en `docs/manual-de-inicio.md:534-567`, `internal/cli/integrations.go:93-124`). Se documenta.
- **Worktree de código en un cambio sin código.** `axiom branch ensure --role` crea el worktree del repositorio del rol en `internal/branch/engine/ensure.go:535-562` a partir del plan (`internal/branch/planner.go:437-526`, `:496-516`). Ni el planificador ni `ensure` leen `tasks.<rol>.md` ni un perfil; la única señal es «rol sellado que no toca repositorios» (`planner.go:401-416`, aviso). Un cambio sin código se sella hoy con un rol de código (en F6, `frontend`), así que Axiom no puede distinguirlo sin una señal nueva. La señal natural es el rol o perfil `spec-only` de H-20, que lleva S08. **Resuelto por S08:** `b61b633af` (en `main`, fusionado en esta rama con `dafd0f81a`) añade el rol reservado `spec-only`; un cambio sellado con él solo planifica el repositorio de specs y `ensure` no crea worktree de código (`internal/branch/planner_spec_only_test.go`). Aquí no se toca nada más.

### H-06 · `--dry-run`

- Confirmado: no hay modo de simulación (`dry-run`/`DryRun` no aparece en `internal/integrations` ni en `internal/cli/integrations*.go`).
- Todas las escrituras del plugin pasan por dos primitivas del cliente único: `UpdateWorkItem` (`internal/integrations/azuredevops/workitems.go:167`) y `CreateWorkItem` (`workitems.go:209`). Las usan `summary.go:47`, `linkback.go:55`, `tasks.go:344-402` y `patchHours` (`tasks.go:506`, horas, estados y archivo). `QueryWIQL` es un POST de lectura.
- Verbos con escritura explícita: `integrations summary push` (`internal/cli/integrations_summary.go`), `tasks create` (`integrations_tasks.go:308-461`, bucle por rol en `:393-404`), `tasks bind`, `time record` (`integrations_time.go:519-525`) y `change start --adopt`. Los eventos del ciclo de vida (`role.start`, `role.apply.approved`, `archive`) se entregan solos al registrar compuertas o arrancar roles.
- Convención: `--dry-run` booleano ya existe en `axiom install`, `axiom sync` y `axiom upgrade`.
- Diseño: un registro de escrituras previstas viaja en el `context` (`integrations.WithDryRun`); el cliente, en sus dos primitivas de escritura, lo anota y devuelve `integrations.ErrDryRun` sin enviar nada. El verbo con `--dry-run` muestra las escrituras previstas y no persiste nada local (los vínculos, las horas y la cola solo se escriben tras una escritura real). Cubre `summary push`, `tasks create` y `time record`, los que una persona lanza a mano sobre el tracker productivo.

### H-57 · archivo

- **`attestation` sin texto.** `internal/kickoff/args.go:569-611` (`ValidateGateRecordArgs`) exige `--commit` a `pr_merged` y nada a `attestation`; `VerifyIntegrationEvidence` (`internal/kickoff/integration.go:43-46`) la registra siempre sin comprobar. RED: `TestValidateGateRecordArgs/attestation_sin_evidencia` falló (sin error). El panel usa la misma validación (`internal/dashboard/service_gates.go:468`), así que queda cubierto.
- ¿Dónde más? `deployment` tampoco exige texto: misma forma, fuera del alcance (candidato C1).
- **El archivo no cierra la Task.** `deliverArchive` (`internal/integrations/azuredevops/deliver.go:118-165`) solo transiciona el work item de origen a `work_item_state_archive`; las Tasks solo cambian en `role.start` y `role.apply.approved`. Existe `task_state_close` (`lifecycle.go:25-51`), que hoy solo usa `time record --close-only` en `continuous` (`internal/cli/integrations_time.go:66-81,380-382`). Cerrar las Tasks al archivar es viable reutilizando esa clave, pero cambia RF-ADO-26 («la entrega `archive` solo transiciona el WI») y escribe en más work items: **decisión de producto** (véase «Decisiones pendientes»).
- **`.gates.lock`.** Ya está fuera de lo publicado: `internal/docpaths/docpaths.go:166-181` (`LocalState`) trata como local todo fichero con punto en la raíz del cambio y del archivado, con prueba en `docpaths_test.go:110-117` y `internal/sddpublish/publish_test.go:178-196`. Lo que queda es que aparece sin versionar en `git status`: el ignore es tarea de S06 (H-22). No se toca aquí para no chocar; S06 puede añadir la entrada a `changeContextExcludeEntries` o a una cabecera propia en `internal/state/project_ignore.go`.

## Decisiones pendientes (para el coordinador)

1. **H-52, worktree sin código:** resuelto por el rol `spec-only` de S08. Solo queda abierto si también se quiere detectar un cambio sellado con un rol de código que no llega a tener código (p. ej. `tasks.<rol>.md` sin tareas).
2. **H-57, Task al archivar.** ¿El evento `archive` pasa las Tasks de los roles a `task_state_close` (cambia RF-ADO-26), o se mantiene y se documenta?

## Alcance autorizado

- `internal/integrations/azuredevops` (y `adotest` si hace falta), `internal/integrations` (registro de dry-run), `internal/cli/integrations*.go`, `internal/kickoff/args.go`, con sus pruebas.
- `docs/manual-de-inicio.md`.

## Tareas

TDD: activo por instrucción del coordinador (RED antes de corregir), ejecutor `go test` localizado por paquete y `-run` en `internal/cli`.

- [x] **T1 · H-50** Aviso `assignment_skipped` sin identidad git nombra `git config user.name/user.email` y no `connect`; con otro actor nombra a ambos. Ruta: inline. Comprobación: `go test ./internal/integrations/azuredevops/`.
- [x] **T2 · H-57a** `attestation` exige `--evidence`. Ruta: inline. Comprobación: `go test ./internal/kickoff/` y `go test ./internal/cli/ -run 'Gate'`.
- [x] **T3 · H-52** Ayuda de `secret status` con los códigos de salida; manual con códigos y autoría del PAT. Ruta: inline. Comprobación: `go test ./internal/cli/ -run 'Integrations'`.
- [x] **T4 · H-06** `--dry-run` en `summary push`, `tasks create` y `time record`. Ruta: inline. Comprobación: `go test ./internal/integrations/... ` y `go test ./internal/cli/ -run 'Integrations'`.
- [x] **T5 · cierre** Spec viva e `axiom archive integrate --odd ado-mejoras`.

## Spec viva

### Capacidad: azure-devops-adapter

```openspec
## ADDED Requirements

### Requirement: El Aviso de Asignación Omitida Nombra su Causa Real (RF-ADO-28)

Cuando `Deliver` omite la asignación de la Task en `role.start` porque el evento no lleva una identidad git como actor (actor vacío o `cli`, por faltar `user.name` o `user.email`), el aviso tipado `assignment_skipped` DEBE decir que falta la identidad git y nombrar `git config user.name` y `git config user.email`, y NO DEBE remitir a `axiom integrations connect`, que no lo resuelve. Cuando la omite porque el actor no es quien entrega, el aviso DEBE nombrar a los dos además de `axiom integrations connect` (RF-ADO-25).

#### Scenario: Evento sin identidad git

- **DADO** un `role.start` cuyo actor es `cli` y una identidad guardada en la organización
- **CUANDO** se entrega
- **ENTONCES** la Task pasa a `Active` sin asignar
- **Y** el aviso `assignment_skipped` nombra `user.name`, `user.email` y `git config`, y no nombra `axiom integrations connect`

#### Scenario: Evento de otra persona

- **DADO** un `role.start` con el actor `Ana Gil` entregado por `Berto Ruiz`
- **CUANDO** se entrega
- **ENTONCES** el aviso nombra a `Ana Gil`, a `Berto Ruiz` y `axiom integrations connect`
```

### Capacidad: integration-plugins

```openspec
## ADDED Requirements

### Requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)

`axiom integrations summary push`, `axiom integrations tasks create` y `axiom integrations time record --hours` DEBEN admitir `--dry-run`. Con él, el verbo DEBE hacer las mismas lecturas y comprobaciones y NO DEBE enviar ninguna escritura al tracker: el plugin anota cada escritura prevista (método, operación y cuerpo JSON) en vez de enviarla. La salida DEBE listarlas en `plannedWrites` con `dryRun: true`; `summary push` y `time record` salen con `status: dry_run` y `tasks create` marca `dry_run` en cada rol cuya Task se crearía o cambiaría, todos con código `0`. El verbo NO DEBE escribir nada local: ni vínculos en `integrations.yaml`, ni imputaciones, ni `.time-pending.yaml`, ni `.tracker-notes.yaml`. `time record --dry-run` sin `--hours`, o con una intención pendiente del rol, DEBE ser un error de uso (código `2`).

#### Scenario: `summary push --dry-run`

- **DADO** un cambio con deltas de spec y su work item vinculado
- **CUANDO** se ejecuta `axiom integrations summary push --change x --dry-run --json`
- **ENTONCES** sale con `0`, `status: dry_run` y un `PATCH` previsto sobre el work item con la descripción
- **Y** el servidor no recibe ningún `PATCH` y no se escribe `.tracker-notes.yaml`

#### Scenario: `tasks create --dry-run`

- **DADO** un cambio con estimación en `design.md` y sin Task vinculada
- **CUANDO** se ejecuta `axiom integrations tasks create --change x --dry-run --json`
- **ENTONCES** el rol sale `dry_run` con un `POST` previsto de una Task
- **Y** no se crea la Task ni el vínculo

#### Scenario: `time record --dry-run`

- **DADO** el rol con su Task vinculada e iniciada
- **CUANDO** se ejecuta `axiom integrations time record --change x --role fullstack --hours 2 --dry-run --json`
- **ENTONCES** sale con `status: dry_run` y un `PATCH` previsto de la Task
- **Y** no se escriben horas, imputación ni intención

### Requirement: Códigos de Salida de `secret status` y Autoría de las Escrituras (RF-INT-36)

La ayuda de `axiom integrations secret status` DEBE nombrar sus códigos de salida: `0` cuando informa, también con un secreto `missing` o `keyring_unavailable`; `1` si el plugin no está en el catálogo o `--name` no es un secreto de su manifiesto; `2` por un error de uso. La ayuda de `axiom integrations secret set` y el manual DEBEN explicar que el tracker atribuye las escrituras del plugin al dueño del PAT y que solo las etiquetas de Axiom las distinguen.

#### Scenario: La ayuda nombra los códigos

- **CUANDO** se ejecuta `axiom integrations secret status --help`
- **ENTONCES** la ayuda dice que sale con `0` aunque el secreto esté `missing`, y cuándo sale con `1` y con `2`
```

### Capacidad: sdd-archive-lifecycle

```openspec
## ADDED Requirements

### Requirement: La Evidencia `attestation` Exige un Texto (RF-ARC-19)

`axiom sdd gate record --gate integration --evidence-kind attestation` DEBE exigir `--evidence "<texto>"` no vacío con lo que se comprobó, porque Axiom no puede verificar una atestación y el texto es la única evidencia registrada. Sin él, DEBE rechazar con un error de uso que nombra `--evidence` sin escribir `gates.yaml`. El panel aplica la misma validación.

#### Scenario: Atestación sin texto

- **CUANDO** se ejecuta `axiom sdd gate record --change x --gate integration --decision approved --evidence-kind attestation` sin `--evidence`
- **ENTONCES** se rechaza nombrando `--evidence`
- **Y** `gates.yaml` no cambia
```

## Candidatos a hallazgo

- **C1.** `--evidence-kind deployment` se acepta sin `--evidence`: el mismo hueco que H-57 (`internal/kickoff/args.go:569-611`).
- **C2.** Los eventos del ciclo de vida (`role.start`, `role.apply.approved`, `archive`) no tienen vista previa: `--dry-run` solo cubre los verbos lanzados a mano.

## Verificación en F7

- H-50: arrancar un rol en un repo sin `user.email` y comprobar el texto del aviso.
- H-06: `summary push --dry-run`, `tasks create --dry-run` y `time record --dry-run` contra ADO real: no cambia la revisión del work item.

## Progreso

- 2026-12-09: exploración hecha; RED observado en T1 y T2.
- T1 `bdb629899` (H-50): RED `TestDeliverRoleStartWithoutGitIdentityNamesGitConfigNotConnect` y `TestDeliverRoleStartFromAnotherActorExplainsWhoDelivers`; GREEN `go test ./internal/integrations/azuredevops/` ok.
- T2 `be98dbccd` (H-57a): RED `TestValidateGateRecordArgs/attestation_sin_evidencia`; GREEN `go test ./internal/kickoff/` y `go test ./internal/cli/ -run 'TestRunSDDGate|Gate|WriterGuard'` ok.
- T3 `0f61e4d4e` (H-52): RED `TestIntegrationsSecretHelpDocumentsExitCodesAndAuthorship`; GREEN `go test ./internal/cli/ -run TestIntegrationsSecret` ok.
- T4 `887743531` (H-06): RED por símbolos ausentes en `internal/cli/integrations_dryrun_test.go`; GREEN `go test ./internal/cli/ -run 'DryRun|TestIntegrations(Summary|Tasks|Time)'` y `go test ./internal/integrations/...` ok.
- T5: `axiom archive integrate --odd ado-mejoras --check` compone las tres capacidades.
- Queda sin implementar, a la espera de decisión: H-57 (Task al archivar). H-52 (worktree sin código) lo cubre el rol `spec-only` de S08. `.gates.lock` en el ignore queda para S06.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ADO:1
    definitive: RF-ADO-28
    capability: azure-devops-adapter
    requirement: El Aviso de Asignación Omitida Nombra su Causa Real (RF-ADO-28)
  - provisional: prov:INT:1
    definitive: RF-INT-35
    capability: integration-plugins
    requirement: Simulación de las Escrituras del Tracker con `--dry-run` (RF-INT-35)
  - provisional: prov:INT:2
    definitive: RF-INT-36
    capability: integration-plugins
    requirement: Códigos de Salida de `secret status` y Autoría de las Escrituras (RF-INT-36)
  - provisional: prov:ARC:1
    definitive: RF-ARC-19
    capability: sdd-archive-lifecycle
    requirement: La Evidencia `attestation` Exige un Texto (RF-ARC-19)
```
