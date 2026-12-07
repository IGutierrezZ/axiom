# upstream-referencia-5-1-0

## Objetivo

Subir la versión upstream de referencia que Axiom registra como metadato de auditoría (`DefaultUpstreamVersion`, clave `upstream_version` de `~/.axiom/state.json`) de `3.4.0` a `5.1.0`. La ronda de absorción del 2026-12-07 revisó gentle-ai hasta `origin/main` = `413c4f92`, posterior a la etiqueta `v5.1.0` (`d64b1c1b`), y la trajo a Axiom v4 con las PR #444 a #449.

## Problema y porqué

- `internal/state/state.go:20-24` fija `DefaultUpstreamVersion = "3.4.0"`, el techo congelado del INC-20 (decisión D4, `docs/upstream-absorption-ledger.md`). Desde entonces Axiom ha absorbido upstream hasta después de `v5.1.0`, así que el metadato ya no describe el estado del fork.
- RF-UPD-08 (`openspec/specs/axiom-updater-resilience/spec.md`) fija el valor `"3.4.0"` en su texto y en su escenario.
- El comentario del campo `UpstreamVersion` (`internal/state/state.go:197-202`) dice que `Write` y `WriteReconciled` rellenan el valor por defecto, pero el código y la prueba `TestUpstreamVersion_InitialValueFromNewInstallState` («a write without the field does not invent it») establecen lo contrario: solo `NewInstallState` lo inicializa.

## Alcance autorizado

- `internal/state/state.go`: constante, su comentario y el del campo.
- `internal/state/state_test.go`: las pruebas que fijan el valor.
- RF-UPD-08 mediante `## Spec viva`.
- `docs/upstream-absorption-ledger.md`: una nota fechada de la ronda, sin filas nuevas ni cambios en el recuento.

Fuera de alcance: migrar el valor de los `state.json` existentes. RF-UPD-08 manda no sobreescribirlo, así que un ecosistema ya establecido conserva `3.4.0` y solo uno nuevo registra `5.1.0`.

## Decisiones

- El valor es la etiqueta publicada `5.1.0` (sin `v`, como exige `TestUpstreamVersion_ValueHasNoVPrefix`), no el commit `413c4f92`: upstream no ha etiquetado nada después de `v5.1.0`. El comentario nombra los dos.
- Versión de Axiom que lo publica: v4.1.0 (menor; sin ruptura de contrato, `docs/versionado.md`).

## Modo TDD

Desactivado (sin configuración de proyecto ni petición). Pruebas funcionales: `go test ./internal/state/ -run 'UpstreamVersion' -count=1`.

## Tareas

- [x] **T1 · Referencia 5.1.0** — constante, comentarios, pruebas de `internal/state` y Spec viva de RF-UPD-08 integrada con `axiom archive integrate --odd`. Ruta: inline (cambio mecánico de unas 20 líneas).
  - Commit `00f59b597`. Evidencia: `go test ./internal/state/ -count=1` → ok; `axiom archive integrate --odd upstream-referencia-5-1-0` → `axiom-updater-resilience` compuesto.
- [x] **T2 · Nota en el ledger** — nota fechada de la ronda 2026-12-07 en `docs/upstream-absorption-ledger.md`. Ruta: inline.
  - Sección nueva al final, «Rondas posteriores a `v3.4.0`». Ninguna prueba analiza el ledger (sin coincidencias en `*_test.go`).

## Criterio de terminado

- `go test ./internal/state/ -run 'UpstreamVersion' -count=1` en verde.
- `openspec/specs/axiom-updater-resilience/spec.md` cita `5.1.0` en RF-UPD-08.
- `scripts/pre-pr-check.sh` en verde antes de la PR.

## Entrega

`single-pr`, un commit por tarea.

## Progreso

- 2026-12-07: documento creado; worktree `C:\repos\axiom-wt\upstream-referencia-5-1-0\axiom`, rama `inc/upstream-referencia-5-1-0`.
- 2026-12-07: T1 y T2 hechas. Siguiente paso: `scripts/pre-pr-check.sh` y la PR.

## Spec viva

### Capacidad: axiom-updater-resilience

```openspec
## MODIFIED Requirements

### Requirement: Registro durable de la versión upstream de referencia (RF-UPD-08)

El archivo de estado de usuario (`~/.axiom/state.json`) DEBE mantener la clave de auditoría `upstream_version` inicializada con la versión upstream de referencia (`"5.1.0"`), sin ser sobreescrita ni consumida automáticamente por rutas de ejecución.
(Previously: la referencia era el techo congelado `"3.4.0"` del INC-20)

#### Scenario: Conservación de la versión upstream de referencia
- **DADO** la inicialización de estado de Axiom
- **CUANDO** se consulta `state.json`
- **ENTONCES** el registro contiene `upstream_version: "5.1.0"`
```
