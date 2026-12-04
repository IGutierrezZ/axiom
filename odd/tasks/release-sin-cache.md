# release-sin-cache

## Objetivo

Que ninguna release cargue la caché de Actions de `main`, y dejar el triaje de CodeQL de `alertas-codeql` como realmente quedó.

## Problema y porqué

`actions/cache-poisoning/poisonable-step` (alertas 1-7) señala que `promote-stable-rc.yml` y `windows-artifact.yml` ejecutan código de una revisión que no es `main` con el ámbito de caché de `main`. Ese código puede escribir en la caché con el token del runner aunque ningún paso use caché, así que el `cache: false` de la PR #423 no cerró las alertas. El riesgo real está en quien consume esa caché: `release.yml` la restauraba con `setup-go` al compilar y firmar la release. Sin caché en `release.yml`, ninguna release ejecuta nada que venga de la caché compartida.

## Alcance

- `.github/workflows/release.yml`: `cache: false` en sus dos `setup-go`.
- `internal/releasepolicy/policy.go`: el plan canónico del workflow, a la vez.
- `internal/update/workflow_cache_test.go`: `release.yml` entra en la prueba de workflows sin caché.

## Restricciones

- Pruebas solo de los paquetes tocados (`internal/releasepolicy`, `internal/update`), con `-run`.
- TDD: desactivado (sin configuración que lo active); pruebas funcionales con `go test`.
- Las 7 alertas se descartan como aceptadas tras la fusión: solo quien tiene permiso de escritura lanza esos workflows y las releases ya no consumen la caché.
- `odd/tasks/alertas-codeql.md` no se edita: la guarda de ramas solo deja escribir el documento de un cambio en su propia rama. La rectificación queda aquí.

## Tareas

- [x] T1 — `cache: false` en `release.yml` y en su plan canónico, con la prueba ampliada. Ruta: inline (< 100 líneas).
- [x] T2 — Rectificar el triaje de `alertas-codeql` en este documento. Ruta: inline.

## Rectificación del triaje de alertas-codeql

En `odd/tasks/alertas-codeql.md`, la fila de `actions/cache-poisoning/poisonable-step` (alertas 1-7) dice «Real… Corregido con `cache: false`». No es así:

- El análisis de main sobre `e1d5cf208` (fusión de la PR #423) cerró las alertas 8 y 190, pero no estas 7.
- La regla marca que se ejecuta código de una revisión distinta de main con el ámbito de caché de main. Ese código puede escribir en la caché con el token del runner aunque ningún paso la use; `cache: false` en `setup-go` solo evita que setup-go guarde caché.
- Veredicto corregido: **aceptado, mitigado**. Solo quien tiene permiso de escritura lanza esos workflows, y con este cambio ninguna release restaura caché, que es donde una caché envenenada ejecutaría código con privilegios.
- El 2026-12-04 se descartaron en GitHub, a petición del propietario, las 174 alertas falso positivo o aceptadas de esa tabla.

## Criterios de aceptación

- `go test` de `internal/releasepolicy` e `internal/update` en verde y `scripts/pre-pr-check.sh` en verde.
- El triaje de las 7 alertas queda rectificado por escrito.

## Progreso

- T1 `599d52f6b`: `go test ./internal/releasepolicy/` y `./internal/update/ -run 'TestReleaseAndManualBuildWorkflowsDoNotUseCaches|TestReleaseWorkflow|TestPRCheck'` en verde.
- PR #425. Mientras tanto, la #424 retiró `promote-stable-rc.yml` de `main`. Se trajo `main` a la rama con un merge (la rama ya estaba publicada) y la prueba queda sobre `release.yml` y `windows-artifact.yml`. Las alertas 1, 3, 5 y 7 eran de `promote-stable-rc.yml` y se cierran al desaparecer el fichero; quedan la 2, la 4 y la 6, de `windows-artifact.yml`.

## Siguiente paso

Tras la fusión, descartar las alertas 2, 4 y 6 como «won't fix» y ejecutar `done`.
