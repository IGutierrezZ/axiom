# ODD: El panel propone el paso siguiente real del status nativo (panel-paso-siguiente)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-paso-siguiente.md`. Espejo Engram: `odd/panel-paso-siguiente/tasks`.
> Rama: `fix/panel-paso-siguiente` · worktree `C:\repos\axiom-wt\panel-paso-siguiente\axiom`.

Tipo: bug

## Objetivo

Sesión S41 de la ronda 4 de correcciones tras la prueba de migración KVP25 (F7.3). Cierra H-178 (P2, `corregir`), que absorbe la parte pendiente de H-147: el panel propone una orden de agente que no es el paso siguiente.

## Problema y porqué

- Con todos los `role-apply` aprobados e `integration` pendiente, la bandera es correcta («Compuerta integration pendiente»), pero la fila de Inicio propone `/sdd-apply <cambio>` y la cabecera del detalle `/sdd-verify <cambio>`.
- Con `integration` aprobada, el status dice `nextRecommended: archive`, y el panel muestra «Verificación global pendiente» y `/sdd-verify`, aunque fuera de ISO el verify global no es obligatorio.

## Decisiones (triaje, ronda 4)

- H-178: `corregir` P2. Con una compuerta pendiente (`await-gate`), el panel muestra la compuerta y no una orden de agente. Con `archive`, propone `/sdd-archive`. El verify global solo aparece si es obligatorio (ISO), es decir, cuando el status lo recomienda.

## Alcance autorizado

- `internal/dashboard/increment_next.go` y su prueba.
- `internal/dashboard/service.go`: solo la línea de `GetIncrementDetail` que crea el resumen (compartido con S42; el fichero está en su tope del trinquete de tamaños y no crece).
- Panel: `internal/dashboard/assets/js/core/increment.js`, `internal/dashboard/assets/js/screens/detalle.js` y `internal/dashboard/jstest/increment.test.mjs`.
- Spec viva: RF-WEB-61 de `local-web-dashboard`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales. Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): el RED y el GREEN de las pruebas Go se ven en la CI de la PR. En local, `gofmt -l`, `go vet ./internal/dashboard`, `bash scripts/deadcode-ratchet.sh` y `node --test internal/dashboard/jstest/*.test.mjs`.

## Entrega

`single-pr`, un commit por tarea, PR abierta a mano. Previsión: unas 150 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` en `e30810074`.

- **Fila.** `nextCommand` (`internal/dashboard/assets/js/core/increment.js:145-153`) decide por banderas de ficheros y no mira `nextRecommended`. Con `await-gate` el servidor apaga todas las banderas (`internal/dashboard/increment_next.go:58-64`), así que `nextCommand` cae al último caso, `apply`. La bandera sí es correcta: `statusFlag` mira `nextRecommended` primero (`increment.js:74-76`).
- **Cabecera.** `GetIncrementDetail` crea el resumen con `inspectIncrement` (`internal/dashboard/service.go:563`) y no proyecta `nextRecommended`: solo lo hace el listado (`service.go:303`). Sin `nextRecommended`, con los roles aprobados y sin `verify-report.md`, la inferencia por ficheros enciende `ready_for_global_verify` (`service.go:518`) y la cabecera (`screens/detalle.js:36`) propone `/sdd-verify`.
- **`archive` frente a verify global.** Con `nextRecommended: archive`, `withNextRecommended` deja las banderas de ficheros como estaban: `ready_for_global_verify` (sin `verify-report.md`) sigue encendida y `ready_for_archive` (exige `verify-report.md`, `service.go:519`) apagada. `statusFlag` da «Verificación global pendiente» (`increment.js:77`) y `nextCommand`, `/sdd-verify` (`increment.js:148`).
- **El DTO ya trae `nextRecommended`** (`internal/dashboard/increment_summary.go:36`, `json:"nextRecommended"`) en el listado; en el detalle falta la proyección, no el campo.
- **Rutas del status** (`internal/sddstatus/status.go:1640-1681`, `iso.go:338`): `propose`, `spec`, `design`, `tasks`, `apply`, `archive`, `await-gate`, `resolve-blockers` y, solo en ISO, `verify`. Fuera de ISO, con todo aplicado el status va a `archive` sin pasar por `verify`.
- **¿Dónde más?** Leen `ready_for_global_verify` y `ready_for_archive` sin mirar `nextRecommended`: los filtros del tablero (`screens/incrementos.js:30-31`) y el contador de Inicio (`increment.js:267`). Por eso las banderas se alinean en el servidor, que ya lo hace con `ReadyForDesign` (`increment_next.go:57`), y no solo en `statusFlag`. La pestaña de la compuerta del detalle pide su parada aparte (`screens/detalle-puerta.js:312`) y no se ve afectada.
- **Trinquete de tamaños.** `internal/dashboard/service.go` está en su tope (1645 líneas, `.size-baseline.txt:35`): la proyección del detalle va en `increment_next.go` y `service.go` cambia una línea por otra.
- **`resolve-blockers`.** No tiene orden de agente: hace falta resolver un bloqueo a mano. El panel no propone ninguna, igual que con `await-gate`. No es una decisión nueva: es la regla del triaje («la orden es el paso siguiente real») aplicada a la única otra ruta sin fase de agente.

## Tareas

- [x] T1 · Servidor: con un `nextRecommended` distinto de `await-gate`, «Verificación global pendiente» exige `verify` y «Listo para archivar», `archive`; el detalle proyecta `nextRecommended` como el listado (`detailSummary` en `increment_next.go`; `service.go` cambia una línea por otra). Pruebas nuevas en `increment_next_test.go`. Delta de RF-WEB-61.
  **Ruta:** inline (unas 60 líneas en dos ficheros Go y sus pruebas).
  **Evidencia:** `gofmt -l internal/dashboard` vacío, `go vet ./internal/dashboard` limpio y `bash scripts/deadcode-ratchet.sh`: «No new unreachable functions». `service.go` sigue en 1645 líneas. Pruebas `TestIncrementsReadyForArchiveAndGlobalVerifyFollowTheStatus` y `TestIncrementDetailFollowsNextRecommended`: el RED y el GREEN se ven en la CI de la PR.
- [x] T2 · Panel: `nextCommand` sigue `nextRecommended` (sin orden con `await-gate` ni `resolve-blockers`; una ruta desconocida conserva la inferencia por ficheros) y la cabecera del detalle muestra la compuerta pendiente cuando no hay orden. Pruebas en `jstest/increment.test.mjs`.
  **Ruta:** inline.
  **Evidencia:** `node --check` de `core/increment.js` y `screens/detalle.js`; `node --test internal/dashboard/jstest/*.test.mjs`: 131 de 131 en verde. RED con el `core/increment.js` de `origin/main` (copia en el scratchpad): `await-gate` da `/sdd-apply c` y `archive` con `ready_for_global_verify` da `/sdd-verify c`.
- [ ] T3 · Cierre: `axiom archive integrate --odd panel-paso-siguiente`; PR a mano tras `gofmt -l` y `bash scripts/deadcode-ratchet.sh`; `wait`, fusión con commit de fusión y `done`.
  **Ruta:** inline.
  **Evidencia:** `axiom archive integrate --odd panel-paso-siguiente`: `local-web-dashboard: composed` (RF-WEB-61 sustituido, dos escenarios nuevos). Revisión a mano de las guardas: `service.go` sigue en 1645 líneas y no entra ninguna función de 150 o más (`TestProductionSizesDoNotGrow`); ningún ID heredado en lo añadido (`TestRepositoryLegacyIDResidues`).

## Verificación en F7.4

- Con todos los `role-apply` aprobados e `integration` pendiente, la fila de Inicio y la cabecera del detalle muestran «Compuerta integration pendiente» y ninguna orden de agente.
- Tras aprobar `integration`, la fila y la cabecera proponen `/sdd-archive <cambio>` y la bandera es «Listo para archivar», no «Verificación global pendiente».

## Candidatos a hallazgo

(ninguno por ahora)

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: La atención del panel sigue el status nativo (RF-WEB-61)

El listado de cambios y el detalle de un cambio DEBEN proyectar el `nextRecommended` del status nativo de cada cambio activo cuando puedan leerlo. Con `await-gate`, el cambio NO DEBE figurar como listo para spec, design, verificación global ni archivo, NI como esperando a roles (sin roles pendientes), DEBE señalarse la compuerta pendiente y el panel NO DEBE proponer ninguna orden de agente. Con otro valor, «Listo para design» DEBE exigir `nextRecommended: design`, «Verificación global pendiente» DEBE exigir `nextRecommended: verify` y «Listo para archivar», `nextRecommended: archive`; la orden de agente que propone el panel DEBE ser la de esa ruta (`/sdd-continue` para las fases de planificación, `/sdd-apply`, `/sdd-verify` o `/sdd-archive`), y con `resolve-blockers` NO DEBE proponer ninguna. Si el status no se puede leer, el panel conserva la inferencia por ficheros. En la inferencia por ficheros de un cambio con paradas, un rol cuya compuerta `role-apply:<rol>` está aprobada y sin tareas pendientes NO DEBE figurar como pendiente aunque no tenga `verify-report.<rol>.md`: la revisión por rol es informativa. La consulta del status nativo de una ronda del listado DEBE tener un límite de tiempo total: agotado, los cambios que faltan conservan la inferencia por ficheros en esa ronda y NO DEBEN guardarse en la caché del listado, de modo que la ronda siguiente los consulte.
(Previously: solo el listado proyectaba `nextRecommended`; la orden de agente salía de las banderas de ficheros, de modo que con `await-gate` se proponía `/sdd-apply`, y con `nextRecommended: archive` sin `verify-report.md` el panel seguía diciendo «Verificación global pendiente» y proponía `/sdd-verify`)

#### Scenario: Compuerta spec pendiente
- **DADO** un cambio activo con spec y sin design cuyo status dice `nextRecommended: await-gate` con la compuerta `spec`
- **CUANDO** se abre Inicio
- **ENTONCES** el cambio aparece con «Compuerta spec pendiente» y no con «Listo para design»

#### Scenario: Una compuerta pendiente no deja el cambio esperando a roles
- **DADO** un cambio activo con dos roles con tareas pendientes cuyo status dice `nextRecommended: await-gate`
- **CUANDO** se lista
- **ENTONCES** el cambio no figura como esperando a roles ni tiene roles pendientes
- **Y** señala la compuerta pendiente

#### Scenario: Con una compuerta pendiente no se propone ninguna orden de agente
- **DADO** un cambio multirol con todos sus `role-apply` aprobados cuyo status dice `nextRecommended: await-gate` con la compuerta `integration`
- **CUANDO** se abre Inicio o su detalle
- **ENTONCES** la fila y la cabecera señalan «Compuerta integration pendiente»
- **Y** ninguna de las dos propone una orden de agente

#### Scenario: Tras la última compuerta se propone archivar
- **DADO** un cambio sin `verify-report.md` cuyo status dice `nextRecommended: archive`
- **CUANDO** se abre Inicio o su detalle
- **ENTONCES** el cambio figura como «Listo para archivar» y no con «Verificación global pendiente»
- **Y** la orden propuesta es `/sdd-archive <cambio>`

#### Scenario: Las `role-apply` aprobadas bastan para la verificación global
- **DADO** un cambio `checkpointed` con dos roles, sus tareas completas y sus dos `role-apply` aprobadas, sin `verify-report.<rol>.md`
- **CUANDO** se lista sin status legible
- **ENTONCES** el cambio no figura como esperando a roles
- **Y** figura como listo para la verificación global

#### Scenario: Límite de tiempo agotado
- **DADO** un proyecto con muchos cambios activos cuyo status tarda más que el límite de la ronda
- **CUANDO** se lista
- **ENTONCES** el listado responde sin esperar al resto, con la inferencia por ficheros en los cambios no consultados
- **Y** la ronda siguiente consulta esos cambios
```
