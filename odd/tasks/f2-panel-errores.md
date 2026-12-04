# ODD: errores internos del panel saneados, con referencia y detalle en `ui.log`

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-panel-errores.md`, en la rama `inc/f2-panel-errores` (worktree `C:\repos\axiom-wt\f2-panel-errores\axiom`, creado desde `origin/main` `b99d5ae26` el 2026-12-04).
> Espejo de recuperación en Engram: topic `odd/f2-panel-errores/tasks`, proyecto `axiom`.
> **Estado:** en curso.

## Objetivo

Que ninguna respuesta 5xx del panel (`internal/dashboard`) devuelva el texto de un error de Go, que a menudo lleva rutas del disco. Cada error interno se registra completo en `ui.log` con una referencia corta, y la respuesta lleva un código estable y el mensaje «Error interno (ref. …); detalle en ui.log». Una guarda impide reintroducir `err.Error()` en una respuesta 5xx.

## Problema y porqué

- Unas 40 respuestas 5xx del panel devuelven `err.Error()` tal cual. El servidor solo escucha en local, lo que mitiga el riesgo, pero el texto puede acabar en capturas de pantalla o en informes de errores.
- Decisión del usuario (2026-12-03): todos los 5xx en esta PR; los 400 de validación se quedan como están.

## Revalidación contra `main` (`b99d5ae26`, 2026-12-04)

- `internal/dashboard/server.go` tiene hoy 49 `err.Error()` (no 40), de los que 23 van en respuestas 500 (`:362`, `:464`, `:571`, `:584`, `:645`, `:734` con estado variable, `:803`, `:816`, `:835`, `:898`, `:943`, `:957`, `:982`, `:1037`, `:1052`, `:1093`, `:1109`, `:1134`, `:1314`…). El resto son 400, 404 y 409, fuera de alcance.
- Fuera de `server.go`, dentro de `internal/dashboard`, también hay 5xx con texto de error: `settings_api.go:54` y `:207`, `worktree_prefs.go:163`, `integrations_api.go:109`, `service_integrations.go` (`secret_store_failed`, `identity_store_failed`, `integration_failed` 502), `service_workitem.go` (`project_unresolved`, `ensure_failed`, `folder_write_failed`, `integration_failed` 502), `service_gates.go` (`gate_record_failed`, `gate_publish_failed`) y `service_marks.go` (`marks_write_failed`).
- Cuatro 500 llevan un DTO de resultado en lugar de `{"error"}`: instalar agente (`AgentInstallResponse.Error`), pull de repositorio (`RepoPullResultDTO.Message` y `Output`), sincronizar y restaurar respaldo (`EcosystemActionResponse.Error` y `Output`).
- `write_failed` de `PUT /api/settings` viene tipado de `internal/settings`, pero su mensaje incrusta el error de E/S con `%v`.
- L-05 ya está en `main` (#414): `ui.log` se crea con `0o600` y su carpeta con `0o700` (`internal/dashboard/uilog.go:19`, `:33-36`). No se repite.
- El JS del panel muestra `data.error` y, si no hay, `data.message` (`assets/js/core/api.js:48-55`): el mensaje nuevo se ve igual que antes, solo más corto.

## Alcance autorizado

- Función común en `internal/dashboard` que registra el error en `ui.log` con referencia y compone el mensaje saneado, y su uso en todas las respuestas 5xx con texto de error del paquete.
- Los sobres tipados (integraciones, alta desde work item, marcas y puertas) guardan la causa aparte del mensaje y el servidor la sanea al responder un 5xx.
- `internal/settings`: `write_failed` separa la causa (con rutas) del mensaje, que sigue diciendo si el reemplazo llegó a producirse.
- Guarda en prueba Go.
- Delta de la spec viva (`local-web-dashboard`) donde exige el texto del error en un 500.
- **Fuera de alcance:**
  - los 400, 404, 409 y 422 con `err.Error()`;
  - los 5xx con mensaje fijo sin texto de error (pasarela ausente 503, tiempo agotado 504, assets e iconos, resumen demasiado grande);
  - los mensajes de error dentro de respuestas 200 (trabajo de actualización, relanzamiento, salida de `sync` y de `restore`, diagnóstico): no son respuestas 5xx.

## Decisiones

- **Firma.** `respondError(w, status, code, err)` sobre el `respondJSON` existente. Con un estado 5xx responde `{"code", "error"}` con el mensaje saneado; por debajo de 500 conserva el `{"error": err.Error()}` de siempre, para los sitios cuyo estado depende del error (`nameErrorStatus`). Los sobres tipados y los DTO usan `internalErrorMessage(lead, code, err)`, que registra y devuelve el texto; `lead` es una frase fija sin rutas que da contexto («no se pudo registrar la decisión»), y el mensaje queda «<lead>. Error interno (ref. …); detalle en ui.log».
- **Registro.** Se escribe directamente en `ui.log` (`OpenUILog`, modo añadir, una línea por error), no en la salida de error: con `axiom ui` en primer plano la salida de error es la terminal y el mensaje «detalle en ui.log» sería falso. Las pruebas sustituyen el destino por un campo del `Server`. Las causas de integraciones y del alta desde work item se registran ya redactadas: `ui.log` nunca recibe un secreto.
- **Referencia.** 8 caracteres hexadecimales de `crypto/rand`.
- **Guarda: prueba Go con `go/ast` en `internal/dashboard`, no entrada de `scripts/pre-pr-guards.txt`.** Una llamada a `.Error()` y un estado 5xx suelen ir en líneas distintas o en expresiones anidadas (`nameErrorStatus(err, http.StatusInternalServerError)`), que un patrón de texto no ve. La prueba recorre cada llamada, literal compuesto y asignación de los ficheros de producción del paquete y falla si mezcla un estado 5xx (constante `http.Status*` o literal 5xx) con una llamada `.Error()`. No hace falta añadirla a `pre-pr-guards.txt`: solo vigila su propio paquete, así que cualquier cambio que la rompa toca `internal/dashboard` y la ejecuta la regla de pruebas localizadas.
- **Spec viva.** RF-WEB-01 y RF-WEB-14 exigían el motivo o la causa real en el cuerpo del 500, y RF-WEB-19 el error de E/S en `write_failed`. La causa se conserva, pero en `ui.log` bajo la referencia: el delta lo recoge.

## Tareas

| ID | Tarea | Ruta | Comprobación |
|---|---|---|---|
| T1 | [ ] Función común (`respondError`, `internalErrorMessage`, registro en `ui.log`) y migración de los 5xx de `server.go`, `settings_api.go`, `worktree_prefs.go` e `integrations_api.go`, incluidos los DTO y `write_failed` de `internal/settings` | inline | `go test ./internal/dashboard ./internal/settings -run` acotado |
| T2 | [ ] Sobres tipados: integraciones, alta desde work item, marcas y puertas | inline | `go test ./internal/dashboard -run` acotado |
| T3 | [ ] Guarda `go/ast` contra `.Error()` en respuestas 5xx | inline | la guarda pasa sobre el paquete y falla con un ejemplo |
| T4 | [ ] Spec viva e integración (`axiom archive integrate --odd f2-panel-errores`) | inline | `axiom archive integrate` sin errores |

TDD: desactivado (sin configuración de proyecto ni de sesión). Comprobaciones funcionales por tarea con `go test` acotado.

## Criterios de aceptación

- Un error de disco con ruta en un 5xx no devuelve la ruta y sí la referencia; `ui.log` recibe el error completo con esa misma referencia.
- La guarda falla con un `err.Error()` en un 500.
- Los 400 de validación no cambian.

## Progreso y evidencias

(pendiente)

## Spec viva

(pendiente)
