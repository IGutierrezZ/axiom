# ODD: la barrera acepta `**Estado:** limpio` y el tablero ignora las casillas de los bloques de código (barrera-estado)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/barrera-estado.md`. Espejo Engram: `odd/barrera-estado/tasks`, proyecto `axiom`.
> Rama: `fix/barrera-estado` · worktree `C:\repos\axiom-wt\barrera-estado\axiom` · base `origin/main` `e30810074`.
> Ronda 4 de correcciones tras F7.3 de KVP25, sesión S44 (H-169 P2, H-154 P3).

Tipo: bug

## Objetivo

- **H-169.** La barrera de archivo (`axiom role barrier`, `axiom role status`) y `GET /api/roles` dan por verificado un rol cuyo informe de verify escribe `**Estado:** limpio`, sin exigir una línea `verdict:` que la plantilla del verify no escribe. Decisión del usuario (2026-12-12): se acepta `**Estado:** limpio` y no se añade `verdict:` a la plantilla.
- **H-154.** El tablero de Incrementos deja de contar como tareas las casillas que están dentro de un bloque de código de un documento ODD.

## Exploración (en `e30810074`)

### H-169

- `internal/multirole/barrier.go:12`: `verdictRegex` solo reconoce `^verdict:`. `:111-119`: sin esa línea, el rol queda con `Verdict: "missing"` y `VerifyDone: false`; un rol `blocking` bloquea la barrera con «no tiene informe de verificación» aunque el fichero exista (`:132-134`).
- El verify por rol escribe `**Estado:** limpio` o `**Estado:** no limpio — <motivo>` como última línea del resumen (`internal/assets/skills/sdd-verify/references/report-format.md:16`, `technical-compliance.md:43-44`) y nunca una línea `verdict:` en sus secciones nuevas (`report-format.md:10`, `:12`, `:14`). La verificación conjunta se añade al final sin tocar `**Estado:**` (`report-format.md:14`), y el contexto histórico va antes del resumen (`:9`): la línea vigente es la última `**Estado:**`.
- `GET /api/roles` sí pasa por `EvaluateBarrier`: `internal/dashboard/server.go:150` → `handleRoles` → `Service` (`internal/dashboard/service.go:661`). También el listado del panel (`service.go:600`) y la CLI (`cmd/axiom/main.go:822`, `:896`). Corregir `EvaluateBarrier` corrige los tres.
- El panel interpreta `verdict` `pass`/`pass_with_warnings` como superada y cualquier otro valor como no superada (`internal/dashboard/assets/js/screens/detalle-roles.js:21-26`); `increment.js:202` usa `verify_done`. Si `**Estado:**` se proyecta como `pass`/`fail`, el panel y la CLI no cambian.
- Spec viva: RF-FAN-03 y RF-FAN-04 de `multi-role-fan-out` hablan de «veredicto `pass`» sin decir de dónde sale; `sdd-independent-review` y `sdd-iso-evidence` fijan que la barrera lee la primera línea `verdict:`. Se modifica RF-FAN-03 para nombrar las dos fuentes y su precedencia.
- ¿Dónde más? Ningún otro código Go lee `verdict:` ni `**Estado:**` de un informe de verify (`grep` de `verdict` y `Estado:\*\*` fuera de pruebas: solo `barrier.go` y `handoff/mirror.go`, que escribe su propio estado). La decisión del triaje sigue valiendo.

### H-154

- `internal/dashboard/odd_listing.go:41-77` (`parseODDDoc`) recorre todas las líneas con `oddCheckboxLine`/`oddCheckboxHeading` sin saltar los bloques vallados.
- `multirole.ScanTaskLines` (`internal/multirole/task_scan.go:29-60`) ya salta las vallas (``` y ~~~, cierre con la misma tira o más larga) y lo usan la barrera, `sddstatus` y el panel SDD (H-85, H-116). Reconoce las casillas con o sin sangría y con viñeta `-`, `*` o numerada; no reconoce los encabezados con casilla (`### [x] T1`), que el listado ODD sí cuenta.
- Prueba que fija el comportamiento actual: `internal/dashboard/odd_livespec_test.go` `TestParseODDDocCountsCheckboxesInsideFencesSoTheDeltaMayNotHaveThem` afirma que el listado cuenta la casilla de la valla como premisa de la regla `checkbox_in_delta` de la spec viva. Con la corrección la premisa cae, pero la regla sigue siendo útil (una casilla en la delta no es un requisito): la prueba pasa a afirmar que el listado la ignora y que `ParseFeatureDoc` la sigue rechazando.
- ¿Dónde más? `internal/dashboard` no tiene otro recuento de casillas fuera de `parseODDDoc` y de `multirole.CountTasks`. RF-OLS-01 ya pide que la sección `## Spec viva` no altere el recuento: la corrección lo refuerza, sin delta.

## Alcance

- `internal/multirole/barrier.go` (+ `multirole_test.go`): lectura del veredicto con `**Estado:**` como segunda fuente.
- `internal/dashboard/odd_listing.go` (+ `odd_listing_test.go`, `odd_livespec_test.go`): recuento con `multirole.ScanTaskLines` y encabezados con casilla fuera de las vallas.
- Spec viva: RF-FAN-03 de `multi-role-fan-out`.

## Decisiones

- Precedencia: si el informe tiene una línea `verdict:`, manda ella (compatibilidad con los informes que ya la escriben y con RF-ISO-06). Si no, manda la última línea `**Estado:**`: `limpio` es `pass` y cualquier otro valor (`no limpio — …`) es `fail`. Sin ninguna de las dos, el rol sigue sin verificar (`missing`).
- El veredicto se proyecta como `pass`/`fail`, los mismos valores que ya consumen la CLI y el panel.
- H-169 en `HALLAZGOS.md` cita además que la barrera exige el informe sin mirar la compuerta `role-apply`; la decisión del usuario no lo cubre y no se toca aquí.

## Tareas

- [x] **T1** · H-169: `EvaluateBarrier` acepta `**Estado:** limpio` como verificado (y `no limpio` como fallido) cuando el informe no tiene `verdict:`; pruebas de barrera con informe `limpio`, `no limpio`, con las dos líneas y con varias `**Estado:**`. Ruta: inline.
- [x] **T2** · H-154: `parseODDDoc` cuenta con `multirole.ScanTaskLines` y salta las vallas también para los encabezados con casilla; casos de prueba de casillas y encabezados dentro de bloques ``` y ~~~. Ruta: inline.
- [x] **T3** · Cierre: delta de RF-FAN-03 integrada con `axiom archive integrate --odd barrera-estado`, revisión de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Ruta: inline.

Ruta de todas las tareas: inline (unidades de menos de 100 líneas, sin disparadores de delegación).

## Verificación

- TDD: sin modo TDD configurado; las pruebas nuevas reproducen cada hallazgo. Por la regla de la ronda (sin `go test` local), el RED y el GREEN se comprueban en la CI de la PR.
- Local: `gofmt -l`, `go vet ./internal/multirole ./internal/dashboard` y `bash scripts/deadcode-ratchet.sh`.
- CI: `internal/multirole` (`TestEvaluateBarrier*`) e `internal/dashboard` (`TestParseODDDoc*`).

## Spec viva

### Capacidad: multi-role-fan-out

```openspec
## MODIFIED Requirements

### Requirement: Informes de Verificación Aislados por Rol (RF-FAN-03)

Cada rol participante DEBE emitir su informe de verificación independiente bajo la nomenclatura `verify-report.<rol>.md` (ej. `verify-report.backend.md`, `verify-report.frontend.md`). El veredicto del informe que leen la barrera, `axiom role status` y `GET /api/roles` sale de la primera línea que empieza por `verdict:`; si el informe no tiene ninguna, sale de su última línea `**Estado:**`, la que escribe el verify por rol: `**Estado:** limpio` equivale al veredicto `pass` y cualquier otro valor (`**Estado:** no limpio — <motivo>`) al veredicto `fail`. Un informe sin ninguna de las dos líneas deja el rol sin verificar.
(Previously: el veredicto solo se leía de una línea `verdict:`, que el verify por rol no escribe, así que un informe `**Estado:** limpio` dejaba el rol sin verificar)

#### Scenario: Verificación individual de rol
- **DADO** un archivo `verify-report.frontend.md` con veredicto `pass`
- **CUANDO** el motor inspecciona la evidencia del rol
- **ENTONCES** el rol `frontend` es evaluado como verificado exitosamente

#### Scenario: Informe de verify por rol con estado limpio
- **DADO** un rol `backend` (`blocking`) con sus tareas completadas y un `verify-report.backend.md` sin línea `verdict:` cuya última línea de estado es `**Estado:** limpio`
- **CUANDO** se evalúa la barrera de sincronización
- **ENTONCES** el rol `backend` cuenta como verificado con veredicto `pass`
- **Y** la barrera no lo reporta como bloqueo

#### Scenario: Informe de verify por rol con estado no limpio
- **DADO** un `verify-report.backend.md` sin línea `verdict:` con `**Estado:** no limpio — faltan pruebas`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el rol `backend` tiene veredicto `fail` y no cuenta como verificado

#### Scenario: La línea verdict manda sobre el estado
- **DADO** un informe con `verdict: fail` y `**Estado:** limpio`
- **CUANDO** el motor inspecciona la evidencia del rol
- **ENTONCES** el veredicto es `fail`
```

## Candidatos a hallazgo

- **C1 · baja.** La regla `checkbox_in_delta` de la spec viva (`internal/livespec/odddoc.go:387`, `:416`) rechaza una casilla dentro de la delta con el motivo «el listado del documento la contaría como tarea». Tras H-154 el listado ya no la cuenta: el motivo queda desfasado. Decidir si la regla se mantiene con otro motivo (una casilla no es un requisito ni un escenario) o se retira. No se toca aquí: otro paquete y decisión de producto.

## Progreso

- 2026-12-12: exploración y documento.
- 2026-12-12: T1 en `a407a1588` (`reportVerdict` en `barrier.go`; pruebas en `internal/multirole/barrier_estado_test.go`). `gofmt -l` y `go vet ./internal/multirole` limpios; RED/GREEN, en la CI de la PR.
- 2026-12-12: T2: `multirole.FencedLines` (extraída de `ScanTaskLines`, sin cambio de comportamiento) y `parseODDDoc` con `ScanTaskLines` + `FencedLines`; casos nuevos en `TestParseODDDoc` y `TestParseODDDocIgnoresCheckboxesInsideFencesAndTheDeltaStillMayNotHaveThem` (antes afirmaba lo contrario). `gofmt -l`, `go vet ./internal/multirole ./internal/dashboard` y `deadcode-ratchet` limpios. Efecto colateral aceptado: el listado ODD reconoce también las viñetas `*` y numeradas, como `axiom sdd status` (H-85).
- 2026-12-12: T2 en `dc386d07d`. T3: `axiom archive integrate --odd barrera-estado` compone RF-FAN-03 en `openspec/specs/multi-role-fan-out/spec.md` (sin provisionales: el documento no cambia). Revisadas a mano las guardas: ninguna función de producción tocada se acerca a 150 líneas ni ningún fichero a 800 (`TestProductionSizesDoNotGrow`), y el diff no añade ningún `REQ-n.m` (`TestRepositoryLegacyIDResidues`). Las casillas marcan lo comprobado en local; las pruebas se confirman en la CI de la PR.
