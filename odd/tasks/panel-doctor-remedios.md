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

- [x] T1 · Texto de la skill: los envoltorios se nombran como ficheros de la carpeta `scripts` de la raíz del repositorio y el único comando con ruta va en un bloque de código. **Ruta:** inline. **Evidencia:** `axiom skill check` en el worktree: 31 skills, 0 errores, 0 avisos. **Commit:** `3f581d367`
- [x] T2 · Remedios con acción, backend: `internal/doctor/actions.go` (lista cerrada `skill-check`, `skill-index-refresh`, `sync`); `RunSkillCheck` extraído de `cmd/axiom` a `internal/cli` y usado por la CLI y el panel; `Service.RunDoctorAction` en proceso, salida a 64 KB, serializado con `opMu` (que ahora también toma `RunSync`, por tanto el trabajo de actualización) y rechazado con 409 si hay una actualización en curso; `POST /api/ecosystem/doctor/action` (400 si desconocida); `DoctorCheck` con `remedy_id` y `actions` (aditivo). `Eligible`/`ActionMode` de los remedios no cambian. **Ruta:** inline. **Evidencia:** `go test` de `./internal/dashboard` (`DoctorAction|LimitOutput|Canary|EcosystemSync|Doctor`), `./internal/doctor`, `./internal/cli` (`Action|Remedy|Skill`) y `./cmd/axiom` (`SkillCheck`) correctos. **Commit:** `e830d10f4`
- [x] T3 · Interfaz: en la columna Recomendación del Doctor, un botón por acción que ofrece el servidor; las acciones que escriben abren `confirmDialog` con lo que cambia; el resultado va a la caja «Resultado» (`#eco-doctor-last`) bajo la tabla, con comando, estado y hora (`renderLast` admite título); al terminar se vuelve a diagnosticar. **Ruta:** inline. **Evidencia:** `go test ./internal/dashboard -run 'Ecosystem|Doctor|Asset|Canary|JS'` correcto, con `TestDoctorRemedyActionsUI` nuevo. **Commit:** (pendiente)

## Progreso

- 2026-12-01: worktree creado y documento registrado. T1 a T3 hechas.

## Siguiente paso

Spec viva, `axiom archive integrate --odd panel-doctor-remedios`, `scripts/pre-pr-check.sh` y la PR, que decide el usuario.
