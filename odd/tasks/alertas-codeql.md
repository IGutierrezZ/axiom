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
- [x] T3 — Panel: ningún manejador lleva un nombre sin validar a una operación de ficheros; sin cambios de código. Ruta: explorador de solo lectura (presupuesto de evidencia superado: 169 alertas en 60 ficheros) y dos comprobaciones en el padre (`service_listing.go:47`, `server.go:289`).
- [x] T4 — Tabla de triaje por grupo en la descripción de la PR.

## Criterios de aceptación

- Cada grupo de alertas tiene veredicto (real / falso positivo / aceptado) con su motivo.
- Las correcciones reales llevan prueba y pasan `go test` focalizado y `scripts/pre-pr-check.sh`.

## Triaje

Las 169 `go/path-injection` nacen en manejadores HTTP de `internal/dashboard` (según los `relatedLocations` del SARIF), no en argumentos del CLI. Toda la API del panel exige Host y Origin locales (`server.go:289`) y una sesión firmada con un secreto por usuario (`session.go:340`): quien llama es el mismo usuario local.

| Grupo | Alertas | Veredicto | Motivo |
|---|---|---|---|
| `go/path-injection` — rutas de proyecto que elige el usuario (`handleProjectsSwitch`, `handleProjectsAdd`, `handleProjectsInit`, `handleFSDirectories`, `handleFSNativePicker`) | 64 | Aceptado | Es la función del panel: abrir, registrar, inicializar y explorar carpetas que elige el propio usuario, con sus mismos permisos. Sin acceso de terceros: Host/Origin locales y sesión por usuario. |
| `go/path-injection` — nombres de cambio, rol, skill y dominio (incrementos, verify, migrate, handoffs, skills, specs archivadas, worktrees obsoletos, integraciones, puertas, marcas) | 105 | Falso positivo | Todos pasan por `pathsafe.Component` (`locateIncrement`, `service_listing.go:47`), `pathsafe.Join` o `changestart.ValidChangeName` antes de tocar disco; CodeQL no modela esos validadores como saneadores. Los campos que no son nombres se comparan con listas cerradas o con el registro del servidor. |
| `go/unsafe-quoting` — `engram/inject.go:236` | 1 | Real (defensa en profundidad) | El mensaje es una constante sin apóstrofos, pero nada lo garantizaba. Corregido con `pathquote.ShellWord` (`3e2a6cc7d`). |
| `actions/cache-poisoning/poisonable-step` — `promote-stable-rc.yml`, `windows-artifact.yml` | 7 | Real | Compilan una revisión distinta de main (`inputs.ref` admite cualquier referencia) con el ámbito de caché de main, y `setup-go` guardaba caché. Corregido con `cache: false`, también en el trabajo que publica la estable (`d615b0b91`). |
| `actions/missing-workflow-permissions` — `pr-check.yml` | 1 | Real | El token heredaba los permisos por defecto del repositorio. Ahora `pull-requests: read` (`d615b0b91`). |
| `go/allocation-size-overflow` — `filemerge/json_merge.go:919`, `json_union.go:82` | 3 | Falso positivo | `len(a)+len(b)` de dos colecciones ya en memoria no puede desbordar `int`: harían falta más de 2^62 elementos. |
| `go/weak-sensitive-data-hashing` — `filemerge/writer.go:252` | 1 | Falso positivo | SHA-256 es la huella de integridad de los bytes escritos, que se compara con la relectura del destino; no almacena ni verifica contraseñas. |
| `go/cookie-secure-not-set` — `dashboard/session.go:441` | 1 | Aceptado | El panel sirve HTTP en 127.0.0.1 sin TLS: con `Secure` el navegador no enviaría la cookie. Es `HttpOnly`, `SameSite=Strict`, firmada y caduca. |

## Progreso

- T1 `3e2a6cc7d`, T2 `d615b0b91`: pruebas focalizadas en verde (`internal/components/engram`, `internal/update`).
- Durante T2 la prueba nueva encontró un segundo `setup-go` con caché en el trabajo `release` de `promote-stable-rc.yml`, que CodeQL no señalaba; se corrigió también.

## Siguiente paso

`scripts/pre-pr-check.sh` y PR. Los falsos positivos y los aceptados los descarta la persona en GitHub tras ver la tabla.
