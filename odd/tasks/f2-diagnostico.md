# ODD: paquete de diagnóstico (`axiom doctor --json`, `--bundle` y descarga desde el panel)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-diagnostico.md`, en la rama `inc/f2-diagnostico` (worktree `C:\repos\axiom-wt\f2-diagnostico\axiom`, creado desde `origin/main` `a13aebb15` el 2026-12-04).
> Espejo de recuperación en Engram: topic `odd/f2-diagnostico/tasks`, proyecto `axiom`.
> **Estado:** T1–T4 hechas; pendiente la PR.

## Objetivo

Que dar soporte a un equipo no dependa de capturas de pantalla: `axiom doctor --json` devuelve el informe del doctor en JSON, `axiom doctor --bundle <fichero.zip>` genera un paquete de diagnóstico anonimizado (informe, versión, plataforma, `axiom.yaml` y las últimas líneas de `ui.log`) y el panel ofrece el mismo paquete con un botón. `axiom doctor` rechaza las opciones desconocidas y sale con código distinto de 0 cuando el informe no está sano.

## Problema y porqué

- `axiom doctor` solo imprime texto: para soporte hay que pedir capturas y versiones a mano.
- `internal/app/app.go:300` llama a `cli.RunDoctor(ctx, stdout)` sin los argumentos: cualquier opción (`--json`, una errata) se ignora en silencio.
- `RunDoctor` (`internal/cli/doctor.go:91-106`) devuelve `nil` aunque haya comprobaciones fallidas: un script o una CI no puede distinguir un ecosistema roto.
- Decisión del usuario (2026-12-03): CLI y botón en el panel; una sola implementación del paquete, generada en memoria en el panel, sin escribir en disco, con los controles de origen y sesión del panel y errores 5xx por `respondError`.

## Revalidación contra `main` (`a13aebb15`, 2026-12-04)

- La llamada está ahora en `internal/app/app.go:300` (no `:298`); `RunDoctor` sigue en `internal/cli/doctor.go:91-106` y devuelve siempre `nil`.
- El `DoctorReport` del panel está en `internal/dashboard/types.go:498` (no `:527`), con `DoctorCheck` (`:483`) y `DoctorAction` (`:972`). Su conversión desde `doctor.Report` vive en `internal/dashboard/service_doctor.go` (`diagnose`, tras #434), `doctorStatusView` en `service.go:1350` y `doctorActionsView` en `service_doctor_actions.go:36`.
- El panel no puede importar `internal/cli` (#434) y `cli` tampoco puede importar `dashboard` (ciclo `dashboard → app → cli`): el informe JSON y el paquete van en un paquete nuevo que usan los dos.
- La ruta de `ui.log` la calcula `dashboard.UILogPath` (`internal/dashboard/uilog.go:13`); la CLI no puede llamarla.
- Trinquete de tamaños (`.size-baseline.txt`): `internal/cli/doctor.go` 855, `internal/dashboard/server.go` 1348, `service.go` 1921, `types.go` 1056 y `RunArgsFrom` 219 líneas. Nada de eso puede crecer: lo nuevo va en ficheros nuevos y lo que se mueve sale de ellos.
- Todas las rutas `/api/` pasan ya por la guarda de Host y Origin locales y por la sesión (`withHeaders`, `server.go:311-337`): una ruta nueva bajo `/api/ecosystem/` las hereda.
- `docs/versionado.md`: cambiar lo que hace por defecto un comando es incompatible («un equipo tiene que cambiar algo suyo, un script…»). Un `axiom doctor` en un script con `set -e` empezará a fallar con un informe no sano: el commit lleva `!`.

## Decisiones

- **Paquete compartido `internal/diagnostics`.** Lleva el informe serializable (`Report`, `Check`, `Action`, movidos del panel; el panel conserva los nombres como alias), su construcción desde `doctor.Report` (`NewReport`), la ruta de `ui.log` y el paquete (`WriteBundle`). Lo usan la CLI y el panel; no importa ni `cli` ni `dashboard`.
- **JSON de `--json`.** El mismo documento que `GET /api/ecosystem/doctor`: `timestamp`, `project`, `healthy` y `checks`. La huella de máquina no entra (es informativa y solo de texto). Con rutas reales: `--json` es para uso local; solo el paquete anonimiza.
- **Código de salida.** `axiom doctor` devuelve un error (código 1) cuando `healthy` es `false`; los avisos no cambian el código. Con `--json`, el JSON sale completo por la salida estándar antes del error.
- **Opciones.** `--json`, `--bundle <fichero.zip>` y `--help`; cualquier otra, o un argumento suelto, es un error sin ejecutar el doctor.
- **Contenido del paquete.** `doctor.json` (el informe), `environment.json` (versión, sistema, arquitectura, versión de Go y fecha), `axiom.yaml` del proyecto (si existe) y `ui.log` (las últimas 200 líneas, si existe). Anonimización: el HOME (también con barras normales y con barras invertidas dobles) pasa a `~`; en `axiom.yaml`, los valores de las claves `secrets` y de las que nombran un token, secreto, contraseña, PAT, clave de API o credencial pasan a `[redactado]`; en todo el texto, los `Bearer …`, los `token=…` y similares, y los tokens de GitHub (`ghp_…`, `github_pat_…`). Un `axiom.yaml` que no se puede analizar no entra (se anota en `environment.json`), para no filtrar un valor que la redacción estructurada no ve.
- **Panel.** `GET /api/ecosystem/doctor/bundle` arma el zip en un búfer con `WriteBundle` sobre el informe del doctor (el guardado, como la pestaña) y responde `application/zip` con `Content-Disposition: attachment`. Un fallo es 500 por `respondError` (`doctor_bundle_failed`). El botón es un enlace de descarga en la cabecera de «Axiom Doctor».
- **CLI.** `--bundle` escribe el zip con permisos `0600`.

## Alcance autorizado

- `internal/diagnostics` (nuevo), `internal/cli` (`RunDoctor` y su prueba), `internal/app/app.go` (pasar los argumentos), `internal/dashboard` (alias, ruta, manejador, botón), `docs/usage.md`, la spec viva (`tui-ui-parity`).
- **Fuera de alcance:** traducir la salida de texto del doctor (F2-16) y la huella de máquina en JSON.

## Tareas

TDD: desactivado (sin configuración de proyecto ni de sesión). Comprobaciones funcionales por tarea con `go test` acotado (`-run`) en los paquetes tocados.

- [x] **T1** `doctor --json` y código de salida: `internal/diagnostics` con el informe movido del panel; `RunDoctor(ctx, args, w)` en `internal/cli/doctor_run.go` con análisis de opciones; `app.go` le pasa `args[1:]`; pruebas (JSON válido, opción desconocida rechazada, código ≠ 0 con informe no sano); `docs/usage.md`. Ruta: inline.
- [x] **T2** Paquete en la CLI: `diagnostics.WriteBundle` con la anonimización y `UILogPath` compartida; `--bundle`; prueba de que el zip no contiene el HOME real ni los valores secretos. Ruta: inline.
- [x] **T3** Panel: `GET /api/ecosystem/doctor/bundle` con la misma función, en memoria; botón; pruebas (anonimización por el endpoint, 401 sin sesión, 403 con origen ajeno, 500 saneado); `docs/usage.md`. Ruta: inline.
- [x] **T4** Cierre: spec viva integrada (`axiom archive integrate --odd f2-diagnostico`) y documento al día. Ruta: inline.

Ruta: todas inline (unidades acotadas, sin escritores en paralelo ni contexto que proteger).

## Criterios de aceptación

- `axiom doctor --json` imprime un JSON válido con `healthy` y `checks`.
- `axiom doctor --loquesea` falla sin ejecutar el doctor.
- Con una comprobación fallida, `axiom doctor` (con o sin `--json`) termina con error.
- El paquete de la CLI y el del endpoint no contienen el HOME real ni los valores secretos sembrados en `axiom.yaml` y `ui.log`.
- El endpoint responde 401 sin sesión y 403 con un Origin ajeno, y sus 5xx no llevan el texto del error.

## Spec viva

Añade a `tui-ui-parity` el contrato de `axiom doctor` en la CLI (JSON, opciones y código de salida) y el paquete de diagnóstico, en la CLI y en el panel.

### Capacidad: tui-ui-parity

```openspec
## ADDED Requirements

### Requirement: `axiom doctor` con Salida JSON, Opciones Cerradas y Código de Salida (RF-UIP-06)

`axiom doctor` DEBE aceptar solo las opciones `--json`, `--bundle <fichero.zip>` y `--help`; cualquier otra opción o argumento DEBE terminar con error sin ejecutar el diagnóstico. Con `--json` DEBE imprimir por la salida estándar el mismo documento que `GET /api/ecosystem/doctor` (`timestamp`, `project`, `healthy` y `checks`, cada comprobación con `name`, `category`, `status` y `details`, y `recommendation`, `remedy_id` y `actions` cuando hay remedio). Cuando alguna comprobación falla (`healthy` es `false`), `axiom doctor` DEBE terminar con código distinto de 0, con o sin `--json`, después de imprimir el informe completo; los avisos NO DEBEN cambiar el código de salida.

#### Scenario: El informe JSON es válido

- **DADO** un proyecto cualquiera
- **CUANDO** se ejecuta `axiom doctor --json`
- **ENTONCES** la salida estándar es un único documento JSON con `healthy` y `checks`

#### Scenario: Una opción desconocida se rechaza

- **CUANDO** se ejecuta `axiom doctor --verbose`
- **ENTONCES** la orden termina con error y no imprime ningún informe

#### Scenario: Un informe no sano termina con error

- **DADO** un proyecto con `.axiom/state.json` corrupto
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** se imprime el informe con la comprobación fallida
- **Y** la orden termina con código distinto de 0

### Requirement: Paquete de Diagnóstico Anonimizado en la CLI y en el Panel (RF-UIP-07)

`axiom doctor --bundle <fichero.zip>` DEBE escribir, con permisos solo para su dueño, un zip con el informe del doctor (`doctor.json`), la versión de Axiom, el sistema y la arquitectura (`environment.json`), el `axiom.yaml` del proyecto si existe y las últimas líneas de `ui.log` si existe. El panel DEBE ofrecer el mismo paquete con un botón en Ecosistema → Diagnóstico, servido por `GET /api/ecosystem/doctor/bundle`, que DEBE generarlo en memoria sin escribir en disco, con la misma función que la CLI, y DEBE tener las mismas protecciones que el resto de la API (Host y Origin locales y credencial). En el paquete, las rutas bajo el HOME del usuario DEBEN aparecer con `~` en lugar del HOME, y NO DEBEN aparecer los valores de las claves de `axiom.yaml` que guardan secretos o tokens ni los tokens que aparezcan en `ui.log`, que se sustituyen por `[redactado]`. Un `axiom.yaml` que no se puede analizar NO DEBE incluirse. Un fallo al generarlo en el panel DEBE responder `500` como error interno del panel (RF-WEB-57).

#### Scenario: El paquete de la CLI no lleva el HOME ni los secretos

- **DADO** un `axiom.yaml` con un valor bajo una clave de token y un `ui.log` con la ruta del HOME y un `Bearer`
- **CUANDO** se ejecuta `axiom doctor --bundle diag.zip`
- **ENTONCES** `diag.zip` contiene `doctor.json`, `environment.json`, `axiom.yaml` y `ui.log`
- **Y** ningún fichero del zip contiene la ruta real del HOME ni el valor del token

#### Scenario: El panel sirve el mismo paquete sin escribir en disco

- **DADO** el panel con una sesión válida
- **CUANDO** se pide `GET /api/ecosystem/doctor/bundle`
- **ENTONCES** la respuesta es `200` con `Content-Type: application/zip` y un adjunto
- **Y** el zip no contiene la ruta real del HOME ni el valor del token

#### Scenario: Sin credencial o desde otro origen se rechaza

- **CUANDO** se pide `GET /api/ecosystem/doctor/bundle` sin sesión, o con un `Origin` que no es el del panel
- **ENTONCES** la respuesta es `401` o `403` y no lleva ningún paquete
```

## Progreso y evidencias

- 2026-12-04: worktree creado; exploración y revalidación hechas; documento creado.
- T1 en `6b80cf81e` (`feat(cli)!`): `go test ./internal/diagnostics`, `./internal/app -run TestSkipsSelfUpdate`, `./internal/cli -run 'Doctor|Footprint'` y `./internal/dashboard -run 'Doctor|Ecosystem'` en verde. Desviación: `doctor --json` y `--bundle` se saltan la autoactualización (`skipsSelfUpdate`, antes `isExplicitUpdateFlow`), que puede preguntar por la salida estándar y romper el JSON.
- T2 en `863510b22`: `go test ./internal/diagnostics` y `./internal/cli -run TestRunDoctor` en verde (paquete completo, HOME y secretos ausentes, `--bundle` sin ruta rechazado).
- T3 en `5f24745e4`: `go test ./internal/dashboard -run 'TestEcosystemDoctor|TestEveryDashboardRouteIsClassified|TestNoErrorTextInServerErrorResponses|TestNoReadOnlyDashboardRoute|TestSessionRequiredOnAPI'` y las de assets en verde. La ruta queda en la lista de exentas del canario de secretos: es un zip comprimido que no lee el llavero; su anonimización la cubre `TestEcosystemDoctorBundleIsAnonymous`. El botón no se ha comprobado a ojo en un navegador.
- T4 en `74334e301`: spec viva integrada con `axiom archive integrate --odd f2-diagnostico` (RF-UIP-06 y RF-UIP-07); `.size-baseline.txt` bajado (`doctor.go` 834, `server.go` 1310, `service.go` 1908, `types.go` 1026).

- Corrección previa a la PR en `bd9712d4c`: los errores de `axiom doctor` nombran su continuación (guarda `TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign`).

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr f2-diagnostico -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UIP:1
    definitive: RF-UIP-06
    capability: tui-ui-parity
    requirement: '`axiom doctor` con Salida JSON, Opciones Cerradas y Código de Salida (RF-UIP-06)'
  - provisional: prov:UIP:2
    definitive: RF-UIP-07
    capability: tui-ui-parity
    requirement: Paquete de Diagnóstico Anonimizado en la CLI y en el Panel (RF-UIP-07)
```
