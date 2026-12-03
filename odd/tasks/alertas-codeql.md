# alertas-codeql

## Objetivo

Triar las 183 alertas abiertas de code scanning (CodeQL) de `IGutierrezZ/axiom` y corregir las reales con sus pruebas. Los falsos positivos y los aceptados no se descartan en GitHub: los descarta la persona tras ver la tabla de triaje.

## Problema y porqué

Al activar CodeQL con la configuración por defecto aparecieron 183 alertas sin revisar en un repositorio recién publicado. Hay que separar las que señalan un defecto real de las que nacen de un modelo de amenaza que no aplica (CLI local, panel autenticado en el bucle local).

## Alcance

- `internal/components/engram/inject.go`: escapar el mensaje que va entre comillas simples en el hook de Antigravity (`go/unsafe-quoting`).
- `.github/workflows/promote-stable-rc.yml` y `windows-artifact.yml`: `setup-go` sin caché en los trabajos que compilan una revisión que no es `main` (`actions/cache-poisoning/poisonable-step`).
- `.github/workflows/pr-check.yml`: bloque `permissions` mínimo (`actions/missing-workflow-permissions`).
- `internal/dashboard`: solo si el triaje encuentra un manejador que lleve un nombre sin validar a una operación de ficheros.

## Restricciones

- `release.yml` queda intacto (fijado en `internal/releasepolicy/policy.go`).
- Pruebas solo de los paquetes tocados, con `-run`.
- TDD: desactivado (sin configuración de proyecto ni de sesión que lo active); pruebas funcionales con `go test`.

## Tareas

- [x] T1 — Escapar el mensaje del hook de Antigravity con `pathquote.ShellWord` y probar que un apóstrofo no rompe la orden. Ruta: inline (unidad < 100 líneas).
- [x] T2 — Workflows: `cache: false` en `setup-go` de `promote-stable-rc.yml` y `windows-artifact.yml`, `permissions` mínimo en `pr-check.yml`, con aserciones en `internal/update`. Ruta: inline.
- [ ] T3 — Panel: corregir los manejadores que el triaje marque como reales, si hay alguno. Ruta: inline; el mapa lo hizo un explorador de solo lectura (presupuesto de evidencia superado: 169 alertas en 60 ficheros).
- [ ] T4 — Tabla de triaje por grupo en la descripción de la PR.

## Criterios de aceptación

- Cada grupo de alertas tiene veredicto (real / falso positivo / aceptado) con su motivo.
- Las correcciones reales llevan prueba y pasan `go test` focalizado y `scripts/pre-pr-check.sh`.

## Progreso

- Triaje inicial: las 169 `go/path-injection` nacen en manejadores HTTP de `internal/dashboard` (fuente en `server.go`, `integrations_api.go`, `server_gates.go`, `server_marks.go`), no en argumentos del CLI.

## Siguiente paso

T1.
