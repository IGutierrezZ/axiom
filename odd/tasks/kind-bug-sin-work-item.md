# ODD: `{kind}` de un bug sin work item (kind-bug-sin-work-item)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/kind-bug-sin-work-item.md`. Espejo Engram: `odd/kind-bug-sin-work-item/tasks`.
> Rama: `fix/kind-bug-sin-work-item` · worktree `C:\repos\axiom-wt\kind-bug-sin-work-item\axiom` · base `origin/main` `ea7b50b5d`.

Tipo: bug

## Objetivo

Hallazgo C4 de la sesión S13 (guía `docs/migracion-sdd-propio.md`, PR #468): sin work item de origen, `{kind}` de `git.branch_template` vale siempre `feature`, de modo que un bug acaba en una rama `feature/…` salvo que se pase `--branch` a mano, y nada lo avisa. Se añade una salida explícita para declarar el tipo de la rama sin work item.

## Exploración (en `ea7b50b5d`)

- Causa confirmada: `internal/branch/engine/template_values.go:71` inicializa `TemplateValues{Kind: "feature"}` y la única vía a `fix` es `template_values.go:91`, un work item de origen (staging o `work-item.json` adoptado) con perfil `bug` (`changestart.WorkItemFacts`, `internal/changestart/staging.go:228`). Sin work item no hay otra fuente.
- Dominio de `{kind}`: `feature` o `fix` (`internal/branch/planner.go:66`, `internal/kickoff/gitsnapshot.go:45`, RF-BRA-42). No hay valor `bug`: el flag admite exactamente `feature` y `fix`.
- Un work item siempre trae tipo: `profileFor` (`internal/changestart/validate.go:40`) da `bug` o `incremento`, nunca vacío.
- Congelado: en SDD, `kickoff seal` calcula la instantánea con `gatherWith(sealing)` (`internal/branch/engine/snapshot.go:32`), que toma las excepciones del registro (`engine.go:188`, `mergeExceptions`), y congela `{kind}` en `template_values` (`snapshot.go:91`). En ODD, el nombre se congela en el registro en el primer `ensure` (RF-BRA-14).
- Precedente de contradicciones: `mergeExceptions` (`internal/branch/engine/ensure_repos.go:37`) y `ExceptionConflict` (`internal/branch/ensure_exception.go:56`) rechazan con `plan_conflict` una excepción que contradice lo ya materializado, sin tocar nada; `ArchiveOptionsConflict` (`internal/branch/archive_refusal.go:38`) rechaza las excepciones que `--archive` no admite.
- Segunda vía ODD (`Tipo: bug` del documento): descartada. `ensure --lane odd` se ejecuta antes de la primera escritura de `odd/tasks/<feature>.md` (protocolo ODD y RF-BRA-14) y congela ahí el nombre; cuando el documento existe, la rama ya tiene nombre y leerlo después no lo cambiaría. No es una fuente fiable en el momento en que se decide.

## Decisiones

- **Flag `--kind feature|fix` en `ensure`**, como excepción por cambio junto a `--prefix`, `--branch` y `--base` (RF-BRA-12): se registra en el registro local, una repetición igual es idempotente, una distinta sobre un cambio materializado es `plan_conflict`, y al sellar se copia a `exceptions.kind` de la instantánea y congela `template_values.kind`. Un valor fuera de `feature`/`fix` es error de uso (código 2), como `--lane` y `--mode`.
- **Contradicción con el work item: se rechaza** con `plan_conflict` y un mensaje que nombra el work item, su perfil y el `--kind` pedido, sin crear nada. Precedente: `ExceptionConflict` no deja que una excepción cambie en silencio lo que ya está fijado. Un `--kind` igual al que da el work item se acepta.
- Cambio sellado: `{kind}` sigue saliendo de la instantánea; un `--kind` distinto del registrado ya lo rechaza `mergeExceptions`.
- `--archive` no admite `--kind` (`plan_conflict`, como `--branch` y `--base`): la rama de archivado deriva de la del cambio.
- Sin plantilla que use `{kind}`, `--kind` se registra pero no cambia ningún nombre.

## Alcance autorizado

- `internal/branch` (`types.go`, `ensure_exception.go`, `promotion_refusal.go`, `archive_refusal.go`, `planner_archive.go` y un rechazo nuevo de conflicto de tipo), `internal/branch/engine` (`ensure_repos.go`, `template_values.go`, `engine.go`, `snapshot.go`), `internal/kickoff/gitsnapshot.go`, `internal/cli/branch.go`, con sus pruebas.
- Documentación: `docs/migracion-sdd-propio.md` (límite C4) y `docs/usage.md` (referencia de `axiom branch ensure` y de `branch_template`).
- Spec viva por `axiom archive integrate --odd kind-bug-sin-work-item`: `change-branch-lifecycle` (RF-BRA-12, RF-BRA-14, RF-BRA-43).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; el encargo pide RED antes del arreglo, así que cada tarea de código empieza con una prueba que falla. Ejecutor: `go test ./internal/branch/... ./internal/cli/ -run '<pruebas>'`. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para todas (unidades pequeñas y entendidas, sin escritor delegado). Previsión: ~300 líneas.

- [ ] **T1 · Motor** `Exceptions.Kind` registrada y fusionada, `{kind}` de `--kind` sin work item, `plan_conflict` contra el work item, instantánea y `--archive`. RED: prueba de `ensure` con `{kind}/{change}` y `Kind: "fix"` que hoy da `feature/x`.
- [ ] **T2 · CLI** flag `--kind` con validación, ayuda e invocaciones de continuación. RED: `branch ensure --kind bug` debe ser error de uso.
- [ ] **T3 · Documentación** guía de migración (C4 deja de ser límite) y `docs/usage.md`.
- [ ] **T4 · Cierre** `axiom archive integrate --odd kind-bug-sin-work-item` y registro de commits.

## Criterios de aceptación

- Con `git.branch_template: "{kind}/{change}"` y sin work item, `ensure --change x --kind fix` crea `fix/x`; sin `--kind`, `feature/x` como antes.
- Con un work item de perfil `incremento`, `--kind fix` se rechaza con `plan_conflict` sin crear nada; con perfil `bug`, `--kind fix` se acepta.
- Al sellar tras `ensure --kind fix`, la instantánea congela `template_values.kind: fix` y `exceptions.kind: fix`.
- `--kind bug` es error de uso.

## Spec viva

Pendiente de redactar en T4.

## Progreso

- Worktree creado con `scripts/axiom-worktree.ps1 new kind-bug-sin-work-item -Lane odd -Prefix fix`.

## Siguiente paso

T1.
