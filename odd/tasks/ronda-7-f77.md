# Ronda 7: correcciones antes de F7.7

Tipo: bug

Corregir los ocho hallazgos aprobados del triaje de F7.6. H-220 respeta el contrato y queda fuera. No lanzar F7.7 ni publicar.

- [x] T1 · H-209: continuaciones copiables desde el panel con espacios en `--cwd`. Ruta inline; comprobado con `go test ./internal/dashboard -run 'TestGate(PublishProjectsPublishRefusals|StatusContinuationQuotesWorkspace|RecordProjectsCoreRefusals)' -count=1`. La reproducción de `sdd status` en PowerShell confirmó el fallo original; no se ejecutó `publish`.
- [x] T2 · H-210: ambos endpoints del panel muestran el estado canónico de las tareas con marcador, sin afectar a la barrera ni a la migración. Ruta delegada para el mapa y la implementación del contrato Go/JS; comprobación directa de ambos endpoints y prueba de la etiqueta visual. RF-WEB-03 integrado.
- [x] T3 · H-215, H-216, H-217, H-218 y H-221: tildes, nombre del cambio archivado, rutas de lectura relativas, concordancia y cita de la sección. Ruta inline; comprobado con pruebas de la CLI, `adoption`, `kickoff` y `sddstatus`.
- [x] T4 · H-219: cada ruta sin subir se atribuye a su rama y repositorio. Ruta inline; comprobado con dos repositorios con el mismo nombre de rama, distintas rutas y el mismo contrato JSON de negativa.

Verificación con pruebas Go acotadas por paquete y pruebas del panel si cambia su presentación. Sin orden explícita de TDD en la configuración del proyecto; se añaden regresiones focalizadas.

## Cierre local

- T1: `41ed49f3b` · T2: `197106738` · T3: `7bd6c4591` · T4: `79e62897f`. Los cuatro commits se pueden revisar con `git show <sha>`; cada uno agrupa la corrección y sus pruebas.
- `go test ./internal/dashboard ./internal/adoption ./internal/cli ./internal/kickoff ./internal/multirole ./internal/sddstatus ./internal/sddpublish ./internal/sizeratchet -run 'Test(Gate(PublishProjectsPublishRefusals|StatusContinuationQuotesWorkspace|RecordProjectsCoreRefusals|QuestionNarrativeIsInSpanish)|RoleEndpointsProjectMarkedDeferredTaskState|RoleBarrierListsMarkedDeferredTasks|IntegrationWithDeploymentEvidenceClosesDeferredTasks|LegacyIDsAvisaDe|ArchiveContextVerifyAndShow|ArchiveCheckIDs|RunSDDGateRecord(OnArchivedRootRefused|EmitsLastRoleNoticeExactlyOnceForSingleFullstackRole)|SDDPublishText|RefuseArchivedRoot|PublishMultirepoRefus|OnlyWarnsAboutRoleCode|ProductionSizesDoNotGrow|EveryProductionRefusalNamesResolutionOrDeclaresByDesign)' -count=1`: correcto en los paquetes con casos seleccionados; `multirole` se comprobó en la pasada siguiente.
- `node --test internal\dashboard\jstest\increment.test.mjs`: 14 de 14.
- `axiom archive integrate --odd ronda-7-f77 --cwd <worktree> --json`: RF-WEB-03 integrado. `go test ./internal/multirole ./internal/cli -run 'Test(EvaluateBarrierDoesNotMigrateDeferredTasks|CountTasksSeparatesDeferredTasks|RepositorySpecIDsAreUnique)' -count=1`: ambos paquetes correctos.
- Sin publicación, PR ni ejecución de F7.7. Repetir F0–F6 con un binario que incorpore estos commits, no con el binario de F7.6. La suite completa queda para CI.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Endpoint REST de Estado Multi-Rol y Barrera (RF-WEB-03)

El servidor DEBE responder a `GET /api/roles?change={name}` analizando el desglose de roles del cambio solicitado mediante `internal/multirole`, retornando la lista de roles, sus políticas de compuerta (`blocking`, `deferred`, `optional`), el avance de sus tareas (`tasks.<rol>.md`), el estado de verificación (`verify-report.<rol>.md`) y el dictamen global de la barrera de sincronización (*Satisfied* o *Blocked*). Los roles DEBEN ser el mismo elenco que usa la CLI (`axiom role status` y `axiom role barrier`): el de `kickoff.yaml` cuando el cambio está sellado y, sin sellar, los roles declarados en `design.md` o el rol único de compatibilidad. Cada rol DEBE llevar el nombre y los repositorios que le declara `axiom.yaml` cuando el elenco no los trae, y su avance DEBE contar aparte las tareas con marcador `[diferida: …]`, que no son pendientes. Las tareas diferidas DEBEN incluir, además de las pendientes de los roles `deferred`, las tareas con marcador `[diferida: …]` de los planes del cambio, con su rol, su motivo y su fichero y línea, como las lista `axiom sdd status`. El `barrier_report` del detalle `GET /api/increments/{name}` DEBE evaluarse con ese mismo elenco y los mismos datos.
(Previously: con el elenco sellado los roles salían sin nombre ni repositorios, y las tareas diferidas solo incluían las de los roles `deferred`)

En ambos endpoints, las tareas con marcador DEBEN llevar `state` con el mismo estado que `axiom sdd status`: `closed` solo con `integration` aprobada mediante evidencia `deployment`, y `pending` en los demás casos (RF-ARC-20). El panel DEBE mostrar esa distinción. Las tareas pendientes de roles `deferred` sin marcador no llevan ese campo.

#### Scenario: Consulta de roles y diagnóstico de barrera para un cambio
- **DADO** un cambio sin sellar con roles concurrentes declarados en `design.md`
- **CUANDO** se realiza una petición `GET /api/roles?change={name}`
- **ENTONCES** el servidor retorna código `200 OK`
- **Y** el JSON incluye la evaluación de cada rol y el estado de la barrera de sincronización

#### Scenario: El elenco sellado manda sobre `design.md`
- **DADO** un cambio sellado con los roles `frontend` y `qa` (`blocking`) cuyo `design.md` no declara esos roles
- **Y** los dos con sus tareas cerradas y su informe de verificación `**Estado:** limpio`
- **CUANDO** se pide `GET /api/roles?change={name}` o el detalle `GET /api/increments/{name}`
- **ENTONCES** la barrera evalúa exactamente `frontend` y `qa`, en ese orden, y está satisfecha

#### Scenario: Barrera superada con una tarea diferida
- **DADO** un cambio sellado con los roles `core` y `web` (`blocking`), `axiom.yaml` con los repositorios de `web` y la barrera superada
- **Y** en `tasks.web.md` una tarea cerrada y otra con `[diferida: tras el despliegue]`
- **CUANDO** se pide `GET /api/roles?change={name}` o el detalle `GET /api/increments/{name}`
- **ENTONCES** `web` lleva sus repositorios y su avance cuenta 2 tareas, ninguna pendiente y 1 diferida
- **Y** las tareas diferidas incluyen la de `web` con el motivo «tras el despliegue» y `tasks.web.md:2`
- **Y** la tarea muestra `pending` sin evidencia de despliegue y `closed` tras aprobar `integration` con `deployment`
- **Y** la pantalla no dice que `web` deba completar sus tareas para abrir la barrera
```
