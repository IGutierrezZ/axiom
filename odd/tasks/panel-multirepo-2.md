# ODD: el panel sigue el puntero de workspace, la barra de repositorios cambia con el proyecto y el formulario de `integration` pide Commit solo con `pr_merged` (panel-multirepo-2)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-multirepo-2.md`. Espejo Engram: `odd/panel-multirepo-2/tasks`.
> Rama: `fix/panel-multirepo-2` · worktree `C:\repos\axiom-wt\panel-multirepo-2\axiom` · base `origin/main` `b9514124a`.
> Sesión S25 de la ronda 2 de correcciones tras la prueba de migración (F7). Hallazgos H-61, H-62, H-63, H-101 y H-115.

Tipo: bug

## Objetivo

1. **H-61.** Un único helper basado en `workspace.Locate` resuelve el `axiom.yaml` efectivo en todos los usos del panel, de modo que la carpeta maestra de un multirepo (solo `.axiom-workspace`) se trata como proyecto configurado también al darse de alta en el hub al arrancar, al respaldar y al sincronizar tras actualizar.
2. **H-101.** La barra lateral «Estado de los repositorios del proyecto» se reinicia al cambiar de proyecto y descarta las respuestas que llegan tarde, con el patrón de `projectEpoch`.
3. **H-62.** La consulta del status nativo en el listado tiene un límite de tiempo por ronda.
4. **H-63.** Reproducir el modal de adopción que reaparece en Ajustes; si no sale, se descarta.
5. **H-115.** El formulario de `integration` muestra y envía el campo Commit solo con la clase `pr_merged`.

## Exploración (en `b9514124a`)

### H-61 · lecturas directas de `axiom.yaml`

- Usos señalados: `internal/dashboard/service.go:138` (alta en el hub con `fileExists(<raíz>/axiom.yaml)`), `:201` (`GetWorkspace`), `:643` (barrera en `inspectIncrement`), `:698` (`GetRoleStatus`), `:1568` (`specsRepoDir`), `backups.go:86` (respaldo del `axiom.yaml`) y `update_job.go:502` (sincronización tras actualizar). `settings_api.go:99`, `service.go:181,290`, `service_branch.go:179`, `service_gates.go:254`, `service_listing.go:50`, `service_marks.go:217`, `service_stale.go:23` y `min_version.go:39` ya usan `workspace.Locate`; `repos_sync.go:220` y `service_agents.go:133` usan `workspace.LocateAt`.
- **La premisa del triaje es parcial.** `workspace.LoadConfig(<raíz>/axiom.yaml)` ya sigue el puntero: `ResolveConfigFile` (`internal/workspace/loader.go:262-266`) busca `.axiom-workspace` en el directorio cuando el fichero no existe. Reproducido en el navegador con un panel servido en proceso: `GET /api/workspace` sobre una maestra multirepo sintética devuelve `is_configured: true`, `topology: multirepo`. Los cuatro `LoadConfig` (`:201`, `:643`, `:698`, `:1568`) funcionan en la maestra, pero con una regla distinta de la del hub: además del puntero, `ResolveConfigFile` adivina en subcarpetas (`repo-specs`, `specs`, `openspec`, `.openspec`, `especificacion`; `loader.go:274-280`), así que una carpeta sin puntero ni `axiom.yaml` sale configurada en Inicio y «Sin configurar» en el selector (`hub.IsConfiguredAt`, `internal/hub/configured.go:14`).
- **Fallan de verdad los tres `fileExists`.** En la maestra, `service.go:138` no da de alta el proyecto en el hub al arrancar (y, cuando lo hace, pisa la topología registrada con `monorepo-embedded`: `upsertWorkspace`, `internal/hub/manager.go:240-244`); `backups.go:86` no respalda el `axiom.yaml` efectivo y `update_job.go:502` omite la sincronización con `no-workspace`.
- `specsRepoDir` (`:1568`) resuelve `specs_repository` contra la ruta registrada; `workspace.Roots` (`locate.go:459`) lo hace contra la maestra, que coincide salvo cuando la ruta registrada no es la maestra.
- La validación de `GetWorkspace` usa la ruta registrada como base; `doctor_workspace.go:70` y `settings/write.go:141` usan `loc.Master`.
- ¿Dónde más? `cmd/axiom/main.go:1817` (H-98, ya corregido por S16 con `hub.IsConfiguredAt`). Fuera del panel no se toca.
- Decisión del triaje: sigue válida. El helper común unifica la regla (sin la adivinanza por subcarpetas) y corrige los tres `fileExists`.

### H-101 · barra de repositorios de otro proyecto

- Reproducido en el navegador (panel en proceso, maestra multirepo `maestra-a` con tres repositorios y `proyecto-b` embebido): tras cambiar a `proyecto-b`, la barra sigue listando `specs`, `backend · repo-backend` y `frontend · repo-frontend`, aunque `GET /api/workspace/repos/sync-status` ya devuelve solo `specs`.
- Causa: `reposStatus` es estado de módulo (`assets/js/shell.js:125`) que solo se carga al iniciar (`initRemoteCheck`, `:220`) y en `checkRemote` (foco, visibilidad, «Comprobar ahora»). `switchProject` (`projects.js:66-77`) llama a `resetProjectData` (`core/overview.js:71`), que no lo toca, y `loadAllData` (`main.js:53-67`) repinta la barra con el dato viejo al publicar `overview`. Una respuesta de `loadRepos`/`checkRemote` lanzada antes del cambio tampoco se descarta.
- Patrón existente: `projectEpoch` (`core/overview.js:48-91`) sube en `resetProjectData` y `refreshSource` ignora lo que llega con otra época.
- ¿Dónde más? En `shell.js` solo `reposStatus` y `remoteFetchError` son estado del proyecto. S24 toca `projects.js` después: la corrección no lo modifica (engancha `shell.js` a `resetProjectData`).

### H-62 · coste del listado

- `withNextRecommended` (`internal/dashboard/increment_next.go:20-35`) llama a `gw.Stop` por cada cambio activo sin límite; `GatesGateway.Stop` (`internal/cli/gates_gateway.go:26-31`) ejecuta `sddstatus.Resolve` y solo mira el contexto al empezar.
- Medido en proceso (`go test`, pasarela real `cli.NewGatesGateway`, monorepo embebido con cambios sellados `checkpointed` y `nextRecommended: await-gate`): 1 cambio 0,40 s; 10 cambios 2,1–3,0 s; 12 cambios 3,0 s; 40 cambios 11,0–12,8 s en la primera ronda, frente a 0,2–0,4 s sin pasarela. En régimen estable la caché de inspección (`poll_cache.go:104`) lo deja en ~17 ms (12 cambios, rondas 3 a 5); la segunda ronda aún repite parte (1,4 s). Se nota en la primera carga y tras tocar muchos cambios: aplica el límite del triaje.
- Diseño: un presupuesto de tiempo por ronda del listado. Agotado, los cambios restantes conservan la inferencia por ficheros (como cuando el status no se puede leer, RF-WEB-61) y **no se guardan en la caché**, para que la ronda siguiente los consulte; el sondeo de `increments` completa el resto.

### H-63 · modal de adopción en Ajustes

- Única apertura: `showAdoptionPanel` (`projects.js:631`, `:668`), tras `POST /api/projects/init` con orígenes o candidatos.
- Reproducción en el navegador (panel en proceso, carpetas sintéticas `legado-c` y `legado-d` con `docs/requisitos/RF-*.md`): el alta abre el modal; cerrado con «Entendido» o con la X, desde Inicio y desde Ajustes, y navegando después a Inicio, Ecosistema y Ajustes con la barra lateral, el modal no vuelve a abrirse (`dialog[open]` vacío). **No se reproduce: se descarta**, como indica el triaje.

### H-115 · campo Commit del formulario de `integration`

- Confirmado: `evidenceHtml` (`assets/js/screens/detalle-puerta.js:104-113`) pinta Commit con cualquier clase y `evidenceValue` (`:167-174`) lo envía si tiene texto. Tras H-102 (S18), `kickoff.ValidateGateRecordArgs` lo rechaza fuera de `pr_merged`.
- ¿Dónde más? `baseRef` tiene el mismo patrón (solo lo usa `pr_merged`), pero el núcleo lo acepta y lo guarda: candidato (ya anotado por S18), fuera de la ficha.
- AGENTS.md: la lógica nueva de `screens/` se extrae a funciones puras de `core/` para probarla con `node --test`.

## Alcance autorizado

- `internal/dashboard/service.go`, `backups.go`, `update_job.go`, `increment_next.go`, `poll_cache.go`, fichero nuevo del helper y sus pruebas.
- `internal/dashboard/assets/js/shell.js`, `core/overview.js`, `screens/detalle-puerta.js`, módulo nuevo de `core/` para la evidencia, y sus pruebas en `internal/dashboard/jstest/`.
- Spec viva por `axiom archive integrate --odd panel-multirepo-2`: `local-web-dashboard` (RF-WEB-61, RF-WEB-62 y dos requisitos nuevos).
- No se toca `internal/hub` (lo toca S24), `internal/adoption` ni `projects.js`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; aun así se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/dashboard -run '<pruebas>'` y `node --test internal/dashboard/jstest/<fichero>.test.mjs`. La suite completa la pasa la CI. No se compilan binarios (Cortex): las reproducciones usan `go test` con un arnés temporal sin versionar.

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas; ningún disparador de delegación se cumple). Previsión: ~450 líneas.

- [x] **T1 · H-61** helper `effectiveConfig` (`internal/dashboard/effective_config.go`) sobre `workspace.Locate` para `GetWorkspace` (valida contra `loc.Master`), la barrera, `GetRoleStatus`, `specsRepoDir` (relativo a la maestra) y el respaldo (también un `axiom.yaml` que no carga); `hub.IsConfiguredAt` para el alta al arrancar (con la topología efectiva) y la sincronización tras actualizar. Delta RF-WEB-62. RED: `TestNewServiceRegistersTheMasterWithItsTopology` (sin alta), `TestCreateBackupIncludesTheEffectiveConfig` (solo `.axiom`), `TestPostUpdateSync_RunsInTheMultirepoMaster` (`no-workspace`) y `TestWorkspaceWithoutPointerIsNotConfigured` (configurado por la subcarpeta `repo-specs`); `TestEffectiveConfigFollowsThePointerFromTheMaster` ya pasaba (regresión). GREEN: esas pruebas y `go test ./internal/dashboard` completo sin fallos de prueba (la guarda de checkout saltó por un fichero de T4 escrito durante la ejecución). Commit: ver Progreso.
- [x] **T2 · H-101** `resetProjectData` avisa a los oyentes de `onProjectReset` y exporta `projectEpochNow`/`isCurrentProject` (`core/overview.js`); `shell.js` (`forgetRepos`) vacía `reposStatus` y `remoteFetchError`, repinta y recarga, y `loadRepos`/`checkRemote` descartan las respuestas de otra época. `projects.js` no cambia. Delta RF-WEB-64 (provisional `prov:WEB:1`). RED: reproducción en el navegador (Exploración) y `jstest/overview.test.mjs` «resetProjectData avisa a los oyentes…» sin las exportaciones. GREEN: `node --test internal/dashboard/jstest/overview.test.mjs` (10/10), `go test ./internal/dashboard -run TestRepoBarFollowsTheOpenProject` y el navegador contra el panel en proceso: `maestra-a` → `proyecto-b` muestra solo `specs`, y de vuelta los tres. Commit: ver Progreso.
- [x] **T3 · H-115** `core/gate-evidence.js` (`EVIDENCE_KINDS`, `evidenceAcceptsCommit`, `evidencePayload`) decide qué clase registra el commit y compone la evidencia; `detalle-puerta.js` oculta la etiqueta `data-evidence-commit` fuera de `pr_merged` al pintar y al cambiar de clase (`syncEvidenceFields`) y ya no envía el commit con otra clase. Delta RF-WEB-65 (provisional `prov:WEB:2`). RED: `jstest/gate-evidence.test.mjs` sin el módulo; el comportamiento previo (Commit visible y enviado con `attestation`) está en Exploración. GREEN: `node --test "internal/dashboard/jstest/*.test.mjs"` (109/109) y `go test ./internal/dashboard -run TestGate` en verde. Commit: ver Progreso.
- [x] **T4 · H-62** `listIncrements` crea un contexto con el límite de la ronda (`listingStatusBudgetDefault`, 2 s; `Service.listingStatusBudget` para las pruebas) y `withNextRecommended` no consulta el status con el límite agotado y devuelve el resumen incompleto; `inspectionCache.summary` no guarda una evaluación incompleta. Un status ilegible sigue siendo un resultado que se guarda. Delta RF-WEB-61. RED: `TestIncrementsListingStatusHasATimeBudgetPerRound` (3 consultas en la primera ronda con un límite de 40 ms y 60 ms por consulta). GREEN: esa prueba (1, 2 y 3 cambios resueltos en las rondas 1 a 3; 3 consultas en total), `poll_cache_test.go` adaptado a la nueva firma y `go test ./internal/dashboard -run 'TestIncrements|Listing|PollCache|Inspection|Gate'` en verde. Commit: ver Progreso.
- [x] **T5 · H-63** descartado sin cambio de código: no se reproduce en el navegador (dos altas con requisitos previos, cierre con «Entendido» y con la X, navegación a Inicio, Ecosistema y Ajustes; detalle en Exploración). Se registra en el commit de cierre.
- [x] **T6 · Cierre** `axiom archive integrate --odd panel-multirepo-2 --path .` compuso `local-web-dashboard` (RF-WEB-61 y RF-WEB-62 modificados; `prov:WEB:1` → RF-WEB-64 y `prov:WEB:2` → RF-WEB-65); el `--check` posterior no tiene nada que integrar. Los comentarios de T2 y T3 citan ya los definitivos. Comprobaciones finales: `go test ./internal/dashboard` completo en verde (160 s, tras T4) y `node --test "internal/dashboard/jstest/*.test.mjs"` (109/109). Commit: ver Progreso.

## Criterios de aceptación

- `GetWorkspace`, `GetRoleStatus`, la barrera y `specsRepoDir` de una maestra multirepo leen el `axiom.yaml` del repositorio de specs; una carpeta sin puntero ni `axiom.yaml` sale sin configurar aunque tenga `repo-specs/axiom.yaml`.
- `NewService` sobre la maestra la da de alta en el hub con topología `multirepo`; el respaldo incluye el `axiom.yaml` efectivo; la sincronización tras actualizar se ejecuta en la maestra.
- Tras cambiar de proyecto, la barra de repositorios no muestra los del anterior y una respuesta tardía del anterior no se publica.
- Con clase `attestation` o `deployment`, el formulario de `integration` oculta Commit y no lo envía.
- Con un presupuesto agotado, el listado responde sin consultar el resto y la ronda siguiente los consulta.

## Comprobaciones aplicables

- `go test ./internal/dashboard -run '<pruebas de cada tarea>'`.
- `node --test internal/dashboard/jstest/overview.test.mjs internal/dashboard/jstest/gate-evidence.test.mjs`.
- Navegador integrado contra el panel en proceso (H-101).
- `scripts/pre-pr-check.sh` (lo ejecuta `pr`).

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: La atención del panel sigue el status nativo (RF-WEB-61)

El listado de cambios DEBE proyectar el `nextRecommended` del status nativo de cada cambio activo cuando pueda leerlo. Con `await-gate`, el cambio NO DEBE figurar como listo para spec, design, verificación global ni archivo, y DEBE señalarse la compuerta pendiente. Con otro valor, «Listo para design» DEBE exigir `nextRecommended: design`. Si el status no se puede leer, el listado conserva la inferencia por ficheros. La consulta del status nativo de una ronda del listado DEBE tener un límite de tiempo total: agotado, los cambios que faltan conservan la inferencia por ficheros en esa ronda y NO DEBEN guardarse en la caché del listado, de modo que la ronda siguiente los consulte.
(Previously: el listado consultaba el status de cada cambio activo sin límite de tiempo)

#### Scenario: Compuerta spec pendiente
- **DADO** un cambio activo con spec y sin design cuyo status dice `nextRecommended: await-gate` con la compuerta `spec`
- **CUANDO** se abre Inicio
- **ENTONCES** el cambio aparece con «Compuerta spec pendiente» y no con «Listo para design»

#### Scenario: Límite de tiempo agotado
- **DADO** un proyecto con muchos cambios activos cuyo status tarda más que el límite de la ronda
- **CUANDO** se lista
- **ENTONCES** el listado responde sin esperar al resto, con la inferencia por ficheros en los cambios no consultados
- **Y** la ronda siguiente consulta esos cambios

### Requirement: Proyecto configurado por el puntero de workspace (RF-WEB-62)

El panel DEBE considerar configurado un proyecto cuya carpeta registrada tenga un `axiom.yaml` propio o un puntero `.axiom-workspace` que resuelva a uno, con la misma regla en todos sus usos: el selector de proyectos, Inicio, el alta en el hub al arrancar, los roles y la barrera, el repositorio de specs, el respaldo bajo demanda y la sincronización tras actualizar. El `axiom.yaml` que leen es el efectivo que resuelve `workspace.Locate`; una carpeta sin puntero ni `axiom.yaml` propio no está configurada aunque una subcarpeta tenga uno.
(Previously: solo el selector de proyectos seguía la regla; el alta al arrancar, el respaldo y la sincronización tras actualizar exigían un `axiom.yaml` en la carpeta registrada, e Inicio adivinaba el `axiom.yaml` en subcarpetas)

#### Scenario: Multirepo con puntero
- **DADO** un multirepo cuya carpeta maestra solo tiene `.axiom-workspace` y cuyo `axiom.yaml` vive en el repositorio de specs
- **CUANDO** se listan los proyectos del hub
- **ENTONCES** el proyecto no lleva la etiqueta «Sin configurar»

#### Scenario: El panel arranca en la carpeta maestra
- **DADO** la carpeta maestra de un multirepo con solo `.axiom-workspace`
- **CUANDO** el panel arranca en ella
- **ENTONCES** la da de alta en el hub con topología `multirepo`, Inicio la muestra configurada, el respaldo incluye el `axiom.yaml` del repositorio de specs y la sincronización tras actualizar se ejecuta

## ADDED Requirements

### Requirement: La barra de repositorios sigue el proyecto abierto (RF-WEB-64)

Al cambiar de proyecto, la lista «Estado de los repositorios del proyecto» de la barra lateral DEBE dejar de mostrar los repositorios del proyecto anterior y volver a pedir el estado del nuevo. Una respuesta de una petición lanzada antes del cambio NO DEBE publicarse.

#### Scenario: Cambio de un multirepo a un embebido
- **DADO** el panel abierto en un multirepo con los repositorios `specs`, `backend` y `frontend`
- **CUANDO** se cambia a un proyecto `monorepo-embedded`
- **ENTONCES** la barra muestra solo el repositorio del proyecto nuevo

### Requirement: El formulario de `integration` pide Commit solo con `pr_merged` (RF-WEB-65)

El formulario de evidencia de la compuerta `integration` del panel DEBE mostrar y enviar el campo Commit solo con la clase `pr_merged`, la única cuyo registro lo guarda (RF-ARC-19). Con `deployment` o `attestation` el campo NO DEBE verse ni enviarse, aunque se hubiera escrito antes de cambiar de clase.

#### Scenario: Atestación con un commit escrito
- **DADO** el formulario de `integration` con la clase `pr_merged` y un commit escrito
- **CUANDO** se cambia la clase a `attestation` y se aprueba
- **ENTONCES** el campo Commit está oculto
- **Y** la evidencia enviada no lleva `commit`
```

## Candidatos a hallazgo

- **La primera carga del listado cuesta ~250 ms por cambio activo en `sddstatus.Resolve`.** Medido con la pasarela real (12 cambios 3 s, 40 cambios 11–13 s); el límite de T4 lo acota, pero el coste de `Resolve` por cambio sigue ahí. Además, la segunda ronda aún repite parte de la consulta (1,4 s con 12 cambios) antes de estabilizarse en ~17 ms: algo cambia la huella de la caché entre la primera y la segunda ronda.
- **`upsertWorkspace` pisa el nombre y la topología registrados en cada alta.** `internal/hub/manager.go:240-244`: el alta automática del panel al arrancar sobrescribía con `monorepo-embedded` la topología de una maestra multirepo ya registrada. T1 pasa la topología efectiva, pero el nombre sigue siendo el de la carpeta (superficie de `internal/hub`, S24).
- **`--base-ref` con `deployment` o `attestation`** se sigue pintando en el formulario y se guarda sin significado (ya anotado por S18 para la CLI).

## Verificación en F7

- Inicio de la maestra multirepo configurado.
- Barra de repositorios correcta al cambiar de proyecto.
- El formulario de `integration` solo pide Commit con `pr_merged`.

## Progreso

- Exploración hecha (incluida la reproducción en el navegador de H-101 y H-63 y la medida de H-62); documento creado.
- T1 `e0f55d4bd`, T2 `e924b9f1f`, T3 `962346a8e`, T4 `14ae9d244` (SHA tras fusionar con autosquash el arreglo de la guarda de tamaño: `specsRepoDir` pasa de `service.go` a `effective_config.go` en T1, y `service.go` queda en 1730 líneas, con la línea base de `.size-baseline.txt` bajada de 1736 a 1730 en el mismo commit); T5 y T6: commit de cierre con la integración.
- Las reproducciones en el navegador usaron un arnés temporal sin versionar (`go test` que sirve el panel en proceso sobre carpetas sintéticas del scratchpad); la medida de H-62, otro arnés temporal con la pasarela real. Ninguno se commitea.
- Siguiente paso: `scripts/axiom-worktree.ps1 pr panel-multirepo-2 -Lane odd`, `wait`, merge con merge commit y `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-64
    capability: local-web-dashboard
    requirement: La barra de repositorios sigue el proyecto abierto (RF-WEB-64)
  - provisional: prov:WEB:2
    definitive: RF-WEB-65
    capability: local-web-dashboard
    requirement: El formulario de `integration` pide Commit solo con `pr_merged` (RF-WEB-65)
```
