# release-sin-cache

## Objetivo

Que ninguna release cargue la caché de Actions de `main`, y dejar el triaje de CodeQL de `alertas-codeql` como realmente quedó.

## Problema y porqué

`actions/cache-poisoning/poisonable-step` (alertas 1-7) señala que `promote-stable-rc.yml` y `windows-artifact.yml` ejecutan código de una revisión que no es `main` con el ámbito de caché de `main`. Ese código puede escribir en la caché con el token del runner aunque ningún paso use caché, así que el `cache: false` de la PR #423 no cerró las alertas. El riesgo real está en quien consume esa caché: `release.yml` la restauraba con `setup-go` al compilar y firmar la release. Sin caché en `release.yml`, ninguna release ejecuta nada que venga de la caché compartida.

## Alcance

- `.github/workflows/release.yml`: `cache: false` en sus dos `setup-go`.
- `internal/releasepolicy/policy.go`: el plan canónico del workflow, a la vez.
- `internal/update/workflow_cache_test.go`: `release.yml` entra en la prueba de workflows sin caché.
- `odd/tasks/alertas-codeql.md`: rectificar la fila de `cache-poisoning`.

## Restricciones

- Pruebas solo de los paquetes tocados (`internal/releasepolicy`, `internal/update`), con `-run`.
- TDD: desactivado (sin configuración que lo active); pruebas funcionales con `go test`.
- Las 7 alertas se descartan como aceptadas tras la fusión: solo quien tiene permiso de escritura lanza esos workflows y las releases ya no consumen la caché.

## Tareas

- [x] T1 — `cache: false` en `release.yml` y en su plan canónico, con la prueba ampliada. Ruta: inline (< 100 líneas).
- [ ] T2 — Rectificar el triaje en `odd/tasks/alertas-codeql.md`. Ruta: inline.

## Criterios de aceptación

- `go test` de `internal/releasepolicy` e `internal/update` en verde y `scripts/pre-pr-check.sh` en verde.
- La tabla de `alertas-codeql` dice lo que de verdad pasó con las 7 alertas.

## Siguiente paso

T1.
