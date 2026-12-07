# ODD: el 502 `integration_failed` del panel vuelve a mostrar el motivo del servicio externo

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-motivo-tracker.md`.
> Espejo de recuperación en Engram: topic `odd/f2-motivo-tracker/tasks`, proyecto `axiom`.
> Rama `fix/f2-motivo-tracker`, worktree `C:\repos\axiom-wt\f2-motivo-tracker\axiom`, desde `origin/main` `1ccbd6f9e` (2026-12-07).

Tipo: bug

## Objetivo

Que el 502 `integration_failed` del panel (probar la conexión, descubrir, alta desde un work item) vuelva a decir qué contestó el servicio externo cuando el fallo es un `*integrations.PortError`: token caducado, permisos, proyecto incorrecto. Es lo que la persona necesita para corregirlo. Cualquier otro 5xx sigue saneado.

## Problema

RF-WEB-57 saca de toda respuesta 5xx el texto del error de Go y lo deja en `ui.log` con una referencia. Para el 502 `integration_failed` eso esconde también el motivo del tracker, que no lleva rutas ni secretos: la persona solo ve «el servicio externo devolvió un error. Error interno (ref. …)» y tiene que abrir `ui.log` para saber que su PAT caducó.

## Alcance

- `internal/dashboard`: excepción acotada al `*integrations.PortError` en `mapGatewayError` (conectar, descubrir) y en `workItemGatewayFailure` (alta desde un work item).
- Guarda de la excepción: solo una función de producción del paquete puede leer un `PortError`.
- Prueba en `internal/integrations` de que los plugins compilados no tocan disco ni procesos.
- Delta de RF-WEB-57 en la spec viva.
- **Fuera de alcance:** los demás 5xx del panel, la CLI (que ya imprime el `PortError`) y el texto de los errores tipados 4xx.

## Restricciones

- El `Message` se vuelve a pasar por la redacción de secretos del panel.
- El error completo sigue yendo a `ui.log` con su referencia, y la respuesta la conserva.
- Si el error que llega a la pasarela envuelve un `PortError` en otro texto (por ejemplo, con una ruta), la respuesta lleva solo el `Message` del `PortError`, nunca el texto de fuera.

## Auditoría: ¿puede el texto de un `PortError` llevar rutas locales?

Un `*integrations.PortError` solo nace en `portFailure` (`internal/integrations/ports.go`), llamado por `invokePort` para los puertos de identidad, descubrimiento y work items (`ReadItem`, `ReadStateCategory`, `DownloadAttachment`, `LinkBack`). Su `Message` es `sanitizeText` del error del plugin: valores de secreto rastreados sustituidos, una sola línea, 512 caracteres como máximo. Vías revisadas:

- **Plugin compilado.** `builtin.Plugins()` solo registra Azure DevOps. Su paquete no importa `os`, `os/exec`, `path/filepath` ni `io/fs`: todo es HTTP contra `https://dev.azure.com` (`DefaultEndpoint`, que `axiom.yaml` no puede cambiar). Sus errores (`APIError`, `AuthError`, `NotFoundError`, `RateLimitError`, `TooLargeError`, `ForeignURLError`, fallos de transporte `*url.Error`) nombran la operación, el estado HTTP, el detalle redactado del servicio o la URL remota, nunca una ruta local.
- **Ficheros.** Los adjuntos se descargan en memoria (`Attachment.Data`); quien los escribe en disco es `changestart`, fuera del puerto. El almacén de identidades (`identitystore`, que sí nombra su ruta) también va fuera del puerto: su `CorruptError` tiene su propio 500 y cualquier otro fallo suyo no es un `PortError`.
- **Secretos.** El fallo del almacén llega como `*secrets.MissingError` o `*secrets.KeyringUnavailableError`, que el panel traduce antes a `secret_missing` (422).
- **Procesos.** Ningún puerto arranca procesos.
- **Pánico.** `invokePort` lo convierte en «el puerto entró en pánico: %v»; el valor de un pánico del cliente HTTP no lleva rutas.
- **Envoltorios.** `changestart` o la pasarela pueden envolver el `PortError` con texto propio; la excepción usa el `Message` del `PortError`, no `err.Error()`.

**Decisión:** ninguna vía lleva rutas locales hoy, así que no hay que sanear en origen ni excluir ninguna vía. Para que siga siendo cierto, una prueba de `internal/integrations` falla si un plugin de `builtin.Plugins()` importa en producción un paquete de disco o de procesos: añadir un plugin nuevo obliga a incluirlo en la prueba y a revisar su texto.

## Tareas

| ID | Tarea | Ruta | Comprobación |
|---|---|---|---|
| T1 | [x] Prueba de que los plugins compilados no importan paquetes de disco ni de procesos | inline | `go test ./internal/integrations/builtin -run` acotado |
| T2 | [x] Excepción del `PortError` en el 502 (conectar, descubrir, alta) con pruebas y guarda acotada | inline | `go test ./internal/dashboard -run` acotado |
| T3 | [x] Spec viva e integración (`axiom archive integrate --odd f2-motivo-tracker`) | inline | `axiom archive integrate` sin errores |

TDD: desactivado (sin configuración de proyecto ni de sesión). Comprobaciones funcionales por tarea con `go test` acotado.

## Criterios de aceptación

- Un `PortError` en conectar, descubrir o el alta responde 502 `integration_failed` con «el servicio externo devolvió un error: <motivo>» y la referencia; `ui.log` tiene el error completo bajo esa referencia.
- Un secreto dentro del motivo sale como `[redactado]`.
- Un error que no es un `PortError` (o el texto que envuelve a uno) no aparece en la respuesta.
- La guarda falla si otra función de producción del panel lee un `PortError`.

## Spec viva

RF-WEB-57 decía que el cuerpo del 502 `integration_failed` no lleva el texto del fallo; ahora lleva el motivo del servicio externo.

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Los Errores Internos del Panel se Registran en `ui.log` con una Referencia y No Viajan en la Respuesta (RF-WEB-57)

Toda respuesta 5xx del servidor del panel que nace de un error interno NO DEBE contener el texto de ese error, que puede llevar rutas del disco. El servidor DEBE añadir a `ui.log` una entrada con la fecha, una referencia corta de 8 caracteres hexadecimales, un código estable y el error completo, y la respuesta DEBE llevar ese código y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», precedido, cuando la ruta lo da, de una frase fija sin rutas que dice qué falló. La única excepción es el `502` `integration_failed` de las rutas de integraciones y del alta desde un work item cuando el fallo viene del puerto del plugin: la frase fija DEBE ir seguida del motivo que dio el servicio externo, con los secretos redactados, y nunca del texto que lo envuelve; el resto del mensaje no cambia. Los cuerpos tipados DEBEN conservar sus demás campos (código, continuación, variable de entorno, estado del repositorio). Las causas de las rutas de integraciones y del alta desde un work item DEBEN registrarse con los secretos ya redactados. Los errores 4xx conservan su mensaje. Una prueba del paquete DEBE fallar cuando una respuesta 5xx devuelve el texto de un error fuera de esa excepción.
(Previously: el cuerpo del `502` `integration_failed` tampoco llevaba el motivo del servicio externo.)

#### Scenario: Un error de disco no devuelve la ruta y sí la referencia

- **DADO** una ruta del panel cuyo servicio falla con un error de disco que nombra la ruta de un fichero
- **CUANDO** el servidor responde `500`
- **ENTONCES** el cuerpo lleva el código de la ruta y el mensaje «Error interno (ref. <referencia>); detalle en ui.log», sin la ruta
- **Y** `ui.log` tiene una entrada con esa referencia y el error completo, ruta incluida

#### Scenario: El fallo del servicio externo muestra su motivo con el PAT redactado

- **DADO** una conexión de integraciones cuyo servicio externo falla con un motivo que contiene el PAT
- **CUANDO** el servidor responde `502` con el código `integration_failed`
- **ENTONCES** el cuerpo lleva «el servicio externo devolvió un error:», el motivo con el PAT sustituido por `[redactado]` y la referencia
- **Y** la entrada de `ui.log` con esa referencia lleva la causa con el PAT sustituido por `[redactado]`

#### Scenario: Un fallo de la pasarela que no viene del plugin no viaja en la respuesta

- **DADO** un alta desde un work item cuya pasarela falla con un error propio que nombra una ruta del disco
- **CUANDO** el servidor responde `502` con el código `integration_failed`
- **ENTONCES** el cuerpo lleva la frase fija y la referencia, sin la ruta
- **Y** `ui.log` tiene, bajo esa referencia, el error completo

#### Scenario: Un error de validación conserva su mensaje

- **DADO** una petición con un dato no válido
- **CUANDO** el servidor responde `400`
- **ENTONCES** el cuerpo lleva el mensaje del error de validación
- **Y** no se añade nada a `ui.log`
```

## Decisiones

- **Mensaje.** La frase fija pasa a ser «el servicio externo devolvió un error: <motivo>» y `internalErrorMessage` le añade la referencia de siempre («. Error interno (ref. …); detalle en ui.log»): la persona lee el motivo y conserva la referencia para buscar el error completo en `ui.log`.
- **Un solo punto.** `trackerFailureLead` (`internal/dashboard/internal_error.go`) es la única función que lee un `PortError`; la usan `mapGatewayError` y `workItemGatewayFailure`. Usa su `Message`, no `err.Error()`, así que un envoltorio con rutas no llega a la respuesta.
- **Guarda.** `TestNoErrorTextInServerErrorResponses` no cambia (la excepción lee un campo, no llama a `.Error()`); la acota `TestOnlyTrackerFailureLeadReadsAPortError`, que falla si otra función de producción del paquete nombra `integrations.PortError`.

## Progreso

- **T1** — `0cdea13f7`. `TestCompiledPluginsDoNotTouchLocalFilesOrProcesses` (`internal/integrations/builtin/local_access_test.go`): recorre los plugins de `builtin.Plugins()` y falla si sus ficheros de producción importan `os`, `os/exec`, `os/user`, `io/fs`, `io/ioutil`, `path/filepath` o `syscall`, o un paquete del módulo fuera del contrato (`integrations`, `manifest`, `secrets`). `go test ./internal/integrations/builtin -run TestCompiledPluginsDoNotTouchLocalFilesOrProcesses`: ok.
- **T2** — `d7daf3b9c`. `trackerFailureLead` en `internal_error.go` y su uso en conectar/descubrir y en el alta. Pruebas en `tracker_reason_test.go` (motivo redactado sin la ruta del envoltorio ni el PAT, `ui.log` con el error completo, errores ajenos al puerto saneados) y guardas en `internal_error_guard_test.go`. `go test ./internal/dashboard -run 'TrackerReason|TrackerFailureLead|PortError|OtherGatewayErrors|NoErrorText|ErrorTextGuard|IntegrationsAPIGatewayErrors|IntegrationsAPINeverEchoesTheSecret|WorkItemStartGatewayErrorsAreRedacted|InternalError|RespondError'`: ok.
- **T3** — delta MODIFIED de RF-WEB-57 integrada con `axiom archive integrate --odd f2-motivo-tracker` (`openspec/specs/local-web-dashboard/spec.md`), y prueba del escenario de la pasarela en el alta (`TestWorkItemStartOtherGatewayErrorsStaySanitized`): ok.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr f2-motivo-tracker -Lane odd`.
