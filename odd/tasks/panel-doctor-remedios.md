# ODD: Remedios ejecutables desde el Diagnóstico del panel (panel-doctor-remedios)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-doctor-remedios.md`. Espejo Engram: `odd/panel-doctor-remedios/tasks`.
> Rama: `inc/panel-doctor-remedios` · worktree `C:\repos\axiom-wt\panel-doctor-remedios\axiom`.

## Objetivo

Cuando un check del Diagnóstico (Axiom Doctor) recomienda una acción segura, el panel ofrece un botón que la ejecuta y un lugar donde ver su resultado. Además, `project:skills` deja de avisar por un falso positivo.

## Problema y porqué

- `project:skills` avisa «0 error(s), 3 warning(s) across 50 skills; e.g. axiom-branch-pr: reference-missing». Causa: `skills/axiom-branch-pr/SKILL.md` nombraba `scripts/axiom-worktree.ps1`, `scripts/axiom-worktree.sh` y `scripts/pre-pr-check.sh` (scripts de la raíz del repositorio) con la forma de ruta sin delimitar que `internal/skillcheck/references.go` interpreta como referencia local de la skill. La regla es correcta; el texto era ambiguo.
- El Doctor modela remedios (`RemedyID`, `ActionMode`, `Remedy`) pero no hay ejecutor: el panel solo copia `Remedy.Description` a `DoctorCheck.Recommendation` como texto plano.

## Decisiones

- No se toca la regla de `skillcheck`: se reescribe el texto de la skill.
- Lista cerrada en el servidor, sin argv libre ni subproceso: `skill-check` (solo lectura, automática), `skill-index-refresh` (escribe un índice derivado, confirmación), `sync` (confirmación, reutiliza `RunSync`).
- Se ejecuta en proceso con la salida capturada y truncada a 64 KB, serializada con el resto de operaciones de sync/actualización.
- `POST /api/ecosystem/doctor/action` devuelve `EcosystemActionResponse`, con las mismas protecciones que los demás POST.
- Todo lo demás sigue siendo manual: sin botón.

## Alcance autorizado

`skills/axiom-branch-pr/SKILL.md`; `internal/doctor/`; `internal/cli/doctor_skills.go`; extracción mínima de `cmd/axiom/main.go` a `internal/app` o `internal/cli`; `internal/dashboard/` (servicio, servidor, tipos, `assets/js/screens/ecosystem.js` y pruebas); spec viva `local-web-dashboard`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales con `go test` localizado y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Texto de la skill: los envoltorios se nombran como ficheros de la carpeta `scripts` de la raíz del repositorio y el único comando con ruta va en un bloque de código. **Ruta:** inline. **Evidencia:** `axiom skill check` en el worktree: 31 skills, 0 errores, 0 avisos. **Commit:** `e35f7c9dc`
- [x] T2 · Remedios con acción, backend: `internal/doctor/actions.go` (lista cerrada `skill-check`, `skill-index-refresh`, `sync`); `RunSkillCheck` extraído de `cmd/axiom` a `internal/cli` y usado por la CLI y el panel; `Service.RunDoctorAction` en proceso, salida a 64 KB, serializado con `opMu` (que ahora también toma `RunSync`, por tanto el trabajo de actualización) y rechazado con 409 si hay una actualización en curso; `POST /api/ecosystem/doctor/action` (400 si desconocida); `DoctorCheck` con `remedy_id` y `actions` (aditivo). `Eligible`/`ActionMode` de los remedios no cambian. **Ruta:** inline. **Evidencia:** `go test` de `./internal/dashboard` (`DoctorAction|LimitOutput|Canary|EcosystemSync|Doctor`), `./internal/doctor`, `./internal/cli` (`Action|Remedy|Skill`) y `./cmd/axiom` (`SkillCheck`) correctos. **Commit:** `7736ab9a1`
- [x] T3 · Interfaz: en la columna Recomendación del Doctor, un botón por acción que ofrece el servidor; las acciones que escriben abren `confirmDialog` con lo que cambia; el resultado va a la caja «Resultado» (`#eco-doctor-last`) bajo la tabla, con comando, estado y hora (`renderLast` admite título); al terminar se vuelve a diagnosticar. **Ruta:** inline. **Evidencia:** `go test ./internal/dashboard -run 'Ecosystem|Doctor|Asset|Canary|JS'` correcto, con `TestDoctorRemedyActionsUI` nuevo. **Commit:** `283227643`

## Progreso

- 2026-12-01: worktree creado y documento registrado. T1 a T3 hechas.

## Siguiente paso

Spec viva, `axiom archive integrate --odd panel-doctor-remedios`, `scripts/pre-pr-check.sh` y la PR, que decide el usuario.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Acciones de Remedio del Doctor de Lista Cerrada Ejecutables desde el Diagnóstico (RF-WEB-52)

El servidor DEBE exponer `POST /api/ecosystem/doctor/action` con un cuerpo `{"action": "<id>"}` que ejecuta en proceso una acción de remedio del Doctor sobre el proyecto abierto y responde con un `EcosystemActionResponse`. El conjunto de acciones MUST ser una lista cerrada del servidor, sin argumentos libres ni subprocesos: `skill-check` (solo lectura, modo `automatic`: el equivalente de `axiom skill check`), `skill-index-refresh` (reescribe un índice derivado, modo `confirmation`: `axiom skill index refresh`) y `sync` (modo `confirmation`: `axiom sync --scope workspace`). Una acción fuera de la lista MUST responder 400 y no ejecutar nada. La respuesta MUST llevar la salida capturada, acotada a 64 KB con un aviso cuando se recorte. Las acciones MUST serializarse con la sincronización y el trabajo de actualización del proceso: si hay otra operación en curso, la petición MUST responder 409. La ruta MUST tener las mismas protecciones que los demás POST (método, límite de cuerpo, Host y Origin locales y credencial) y figurar en el canario de secretos.

Cada comprobación de `GET /api/ecosystem/doctor` con remedio MUST llevar, de forma aditiva, `remedy_id` y `actions` (`id`, `label`, `mode`, `needs_confirmation`). `project:skills` MUST ofrecer `skill-check` y `skill-index-refresh`; los remedios de sincronización MUST ofrecer `sync`; el resto de remedios MUST seguir siendo manuales y sin acciones.

#### Scenario: Una acción de la lista se ejecuta y devuelve su salida

- **DADO** el panel abierto sobre un proyecto
- **CUANDO** se envía `POST /api/ecosystem/doctor/action` con `{"action": "skill-check"}`
- **ENTONCES** responde 200 con `success`, `action` `skill-check` y la salida del informe

#### Scenario: Una acción desconocida se rechaza

- **CUANDO** se envía una acción que no está en la lista cerrada
- **ENTONCES** responde 400 y no se ejecuta ningún comando

#### Scenario: Otra operación en curso

- **DADO** una sincronización o una actualización en curso
- **CUANDO** se pide una acción de remedio
- **ENTONCES** responde 409 y no se solapan

### Requirement: Botones de Remedio y Caja de Resultado en el Diagnóstico (RF-WEB-53)

La tabla del Doctor MUST mostrar, en la columna Recomendación, un botón por cada acción que ofrece el servidor para esa comprobación. Una acción que escribe (`needs_confirmation`) MUST abrir una confirmación que explique qué cambiará antes de llamar a la API. El resultado MUST mostrarse en una caja «Resultado» justo debajo de la tabla, con el nombre del comando, si terminó bien o con errores, la hora y la salida en monoespaciado con desplazamiento. Al terminar, la interfaz MUST volver a ejecutar el diagnóstico para refrescar la tabla. Las comprobaciones sin acciones MUST mostrar solo el texto de la recomendación.

#### Scenario: Ejecutar skill check desde el diagnóstico

- **DADO** el aviso `project:skills` con su recomendación
- **CUANDO** se pulsa «Ejecutar axiom skill check»
- **ENTONCES** la caja «Resultado» muestra el comando, el resultado, la hora y la salida
- **Y** la tabla se vuelve a diagnosticar

#### Scenario: Una acción que escribe pide confirmación

- **CUANDO** se pulsa «Regenerar índice de skills»
- **ENTONCES** se pide confirmación con lo que cambia antes de ejecutar
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-52
    capability: local-web-dashboard
    requirement: Acciones de Remedio del Doctor de Lista Cerrada Ejecutables desde el Diagnóstico (RF-WEB-52)
  - provisional: prov:WEB:2
    definitive: RF-WEB-53
    capability: local-web-dashboard
    requirement: Botones de Remedio y Caja de Resultado en el Diagnóstico (RF-WEB-53)
```
