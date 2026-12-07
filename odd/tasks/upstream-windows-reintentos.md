# ODD: Reintentos de Windows, descargas robustas y canal beta desde una release (upstream-windows-reintentos)

## Objetivo

Traer de gentle-ai (clon en `C:\repos\gentle-ai`, `origin/main` = `413c4f92`), re-derivados y sin cherry-pick, tres arreglos de robustez de la actualización y de las escrituras en Windows:

1. Reintento acotado cuando Windows retiene un fichero un instante (`a93addf3`, `70a6df40`, `8eff4d52`, `24c65cab`).
2. Descargas con tiempo máximo de inactividad del cuerpo y reintentos (`74110b14`).
3. Canal beta con un binario de release instalado (`88497225`, `4ebbbe81`).

## Problema y porqué

- Desde `0f48a6747` el canal estable de Windows descarga el `zip` publicado y sustituye `axiom.exe` con `swapSelfBinary` (`internal/update/upgrade/windows_self_install.go:68-93`). Los tres renombrados (apartar, poner y restaurar) y el `renameFn` de toda escritura atómica de configuración (`internal/components/filemerge/writer.go:273`) fallan al primer `ERROR_SHARING_VIOLATION`/`ERROR_ACCESS_DENIED`, el caso típico de un antivirus o EDR que inspecciona el fichero recién escrito (el comentario de `writer.go:29-33` ya cita #2319). `scripts/install.ps1:274-292` (`Install-BinaryFile`) tampoco reintenta.
- El cliente de descargas tiene un tope total de 5 minutos (`internal/update/upgrade/download.go:31`, igual en `internal/components/engram/download.go:33`) y ningún reintento: una conexión lenta pero viva se corta y un reset o un 503 pasajero hace fallar la actualización.
- Con `AXIOM_CHANNEL=beta` y un binario de release (`4.0.0`), `localBuildCommit` devuelve `""` (`internal/update/check.go:362-380`: el último segmento `4.0.0` no es hexadecimal) y `applyBetaMainHeadStatus` acaba en `VersionUnknown` (`check.go:315-318`): el usuario beta con un binario publicado nunca recibe la oferta de pasar a `main`, y el informe dice «All tools are up to date!» (`internal/update/render.go:66-68`).

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora. Prefijo de rama `fix`. Sin elemento de trabajo de origen (`axiom change start` responde `not_applicable`).
- **Un solo helper de reintento, en `internal/fileprim`.** `BusyPolicy{Delays, Sleep, Transient}` con un único método `Do(path, op)` (lección de `24c65cab`: sin función de paquete, que el trinquete de deadcode rechazaría). Retardos 100/250/500/750/1000 ms (unos 2,6 s). `TransientBusy` clasifica en Windows `ERROR_SHARING_VIOLATION`, `ERROR_LOCK_VIOLATION` y `ERROR_ACCESS_DENIED`; fuera de Windows es siempre `false` y la operación corre una vez. Al agotarse, el error conserva la causa (`errors.Is`) y añade la pista accionable. `fileprim` sigue sin depender de otros paquetes de Axiom.
- **Unificación.** El hub (`internal/hub/manager.go:158-172`, `transient_*.go`) usa la misma política con sus propios retardos (50 intentos de 10 ms: contención entre procesos de Axiom, no de un antivirus) y borra su clasificador duplicado. `internal/sddstatus/change_instance_marker_read_windows.go:21-37` **no** se unifica: reintenta una lectura y solo ante `ERROR_SHARING_VIOLATION` (un `ERROR_ACCESS_DENIED` al leer es un permiso real) y su prueba depende de los ganchos `beforeRead`/`beforeRetry`; unificarlo añadiría un tercer clasificador sin quitar código.
- **Nombrar procesos que retienen el fichero** (`a93addf3` en parte, `e235ee39`, `413c4f92`): descartado por el coordinador; solo se trae el texto accionable.
- **`install.ps1` en inglés y ASCII.** Debe seguir siendo ASCII sin BOM (`irm | iex`; `internal/workspace/scripts_ps1_encoding_test.go:12-16`) y todos sus mensajes están en inglés, así que el mensaje nuevo del instalador sigue en inglés: en castellano no se puede escribir sin tildes. Los mensajes nuevos de Go van en castellano (`AGENTS.md`, regla de idioma).
- **Descargas.** Paquete nuevo `internal/httpdownload`, compartido por el actualizador y Engram: transporte con tiempo máximo de inactividad del cuerpo (60 s), tope por petición de 30 minutos y espera de cabeceras de 30 s; `Retry.Do` con hasta 3 intentos, espera exponencial de 1 s más hasta 0,5 s de jitter, solo ante reset/aborto/rechazo de conexión, tiempos agotados (incluido el cuerpo parado), cuerpo truncado, DNS temporal, HTTP 5xx y 429. Una cancelación del llamante, otros estados HTTP y los límites de tamaño son finales. La huella SHA y minisign se comprueban después de la descarga y siguen siendo la autoridad. La comprobación de versión de 5 s (`internal/update/github.go:17`) no cambia. `downloadBinary` (`upgrade/download.go:341`) y `downloadAndExtractTarGz` (`engram/download.go:413`) no tienen llamantes de producción y no se tocan.
- **Canal beta desde una release.** Una versión `X.Y.Z` sin sufijo se resuelve con `GET /repos/<owner>/<repo>/commits/tags/vX.Y.Z` (comprobado contra la API pública: `tags/<tag>` y `refs/tags/<tag>` devuelven el commit, también de una etiqueta anotada). Igual commit que `main`: al día. Si no, se exige con `GET /compare/<release>...<main>` que `main` avance la release (`status: ahead`, `behind_by: 0`); detrás, divergente o sin verificar deja `VersionUnknown` con un motivo que dice que se conserve el binario instalado. Si la etiqueta no se resuelve, `VersionUnknown` con la orden manual del canal (`go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main`, que sale de `GoImportPath`) y la pista de `GOPROXY=direct` de `docs/versionado.md:81-87`. La guarda por fecha de la pseudo-versión (#2319) se conserva para los binarios compilados desde `main`. El informe de comprobación ya no dice «al día» cuando hay versiones sin determinar.

## Alcance autorizado

- T1: `internal/fileprim/busy*.go` (nuevo), `internal/update/upgrade/windows_self_install.go`, `internal/update/upgrade/download.go` (`atomicReplace`), `internal/components/filemerge/writer.go`, `internal/hub/manager.go` y `internal/hub/transient_*.go`, `scripts/install.ps1` (`Install-BinaryFile`) y sus pruebas.
- T2: `internal/httpdownload/` (nuevo), `internal/update/upgrade/download.go` (`downloadToFile`, `fetchBounded`), `internal/components/engram/download.go` (`engramDownloadToFile`) y sus pruebas.
- T3: `internal/update/check.go`, `github.go`, `render.go`, `internal/update/upgrade/executor.go`, sus pruebas, `docs/versionado.md` y la `## Spec viva` integrada con `axiom archive integrate --odd upstream-windows-reintentos`.
- Fuera de alcance: `internal/components/filemerge/json_merge.go` (sesión `bom-permisos`), `internal/components/engram/inject.go` (sesión `codegraph-opencode`), los reintentos de `Invoke-WebRequest` en `install.ps1` (no pedidos; posible seguimiento), Scoop, SignPath y nombrar procesos.

## Modo TDD

Desactivado: `openspec/config.yaml:16` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones por tarea: `gofmt`, `go vet` de los paquetes tocados, `GOOS=linux go vet` de los mismos (la máquina es Windows) y `go test -run` focalizado; la batería completa, en la CI de la PR. Sin compilar binarios sueltos.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 1.100 líneas (T1 ≈ 400, T2 ≈ 450, T3 ≈ 250). `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Helper `fileprim.BusyPolicy` (`internal/fileprim/busy*.go`) y su uso en `swapSelfBinary`/`atomicReplace` (`renameBusy`), `filemerge.replaceDurably` (`busyRetry`), el hub (`hubBusyRetry`, 49 esperas de 10 ms; borrados `internal/hub/transient_*.go`) e `Install-BinaryFile` (`Test-BusyFileError`, `Move-BusyItem`; el apartado del binario en uso también pasa a `Stop-WithError`). Comprobaciones: `gofmt -l` vacío; `go vet` y `GOOS=linux go vet` de `fileprim`, `filemerge`, `update`, `update/upgrade` y `hub` limpios; `go test` de `internal/fileprim -run Busy` (incluida una violación de compartición real con `CreateFile` sin `FILE_SHARE_DELETE`), `internal/components/filemerge`, `internal/hub`, `internal/update/upgrade -run 'SwapSelfBinary|AtomicReplace|Durab'`, `internal/update -run 'InstallPs1|WindowsInstallScript|InstallScripts'` (PowerShell real con `Move-Item` falso) e `internal/workspace -run PowerShell`, en verde. Commit `301934333`.
- [x] T2 · `internal/httpdownload` (`NewClient`: 60 s de inactividad del cuerpo, 30 s de cabeceras, 30 min por petición; `Retry.Do`: 3 intentos con jitter; `StatusError`, cuyo texto sigue siendo «HTTP <código>») en `downloadToFile`, `fetchBounded` (checksums y firma) y `engramDownloadToFile`, cada uno con su intento único (`…Once`) y su variable de reintento para las pruebas. Comprobaciones: `gofmt -l` vacío; `go vet` y `GOOS=linux go vet` de `httpdownload`, `update/upgrade` y `components/engram` limpios; `go test` de `internal/httpdownload` (reintento, clasificación, cuerpo parado y cuerpo lento que avanza con servidores reales), `internal/update/upgrade -run 'Download|Fetch|Checksum|Durab|Auth|Signature'` y `internal/components/engram -run 'Download|Engram'`, en verde. Commit `853eeb0d4`.
- [x] T3 · Canal beta con binario de release: `fetchCommit` (sustituye a `fetchMainCommit`) resuelve `tags/vX.Y.Z`; `compareCommits` y `betaReleaseBlockReason` exigen `ahead` con `behind_by: 0`; `betaReleaseUnresolvedHint` da la orden de `GoImportPath` con la pista de `GOPROXY=direct`; `BetaReleaseUnknownHint` lleva el aviso a `RenderCLI` y al informe de `axiom upgrade`; `RenderCLI` ya no dice «All tools are up to date!» con versiones desconocidas; `docs/versionado.md` y `## Spec viva` integrada. Comprobaciones: `gofmt -l` vacío; `go vet` y `GOOS=linux go vet` de `update` y `update/upgrade` limpios; `go test` de `internal/update -run 'BetaRelease|PlainReleaseTag|RenderCLI|CheckSingleTool|UsesBeta|Render|Source|Check'`, `internal/update/upgrade -run TestExecute_` e `internal/app -run Update`, en verde. Commit `8ba2c9a22` (`ExecuteWithOptions` cede el bucle de versiones desconocidas a `versionUnknownSkip` para no pasar de 150 líneas: `internal/sizeratchet -run TestProductionSizesDoNotGrow` en verde).

Ruta: las tres en línea (unidades acotadas, ya entendidas; sin motivo de paralelismo ni de contexto para delegar un escritor).

## Criterio de terminado

- `gofmt`, `go vet` (Windows y Linux) de los paquetes tocados limpios; pruebas focalizadas en verde; `scripts/pre-pr-check.sh` en verde.
- PR fusionada con merge commit y checks obligatorios en verde; `done` ejecutado.

## Spec viva

### Capacidad: axiom-updater-resilience

```openspec
## ADDED Requirements

### Requirement: Reintento acotado ante ficheros retenidos en Windows (RF-UPD-16)

En Windows, el renombrado que publica una escritura atómica de configuración y los tres renombrados con los que `axiom upgrade` y el instalador sustituyen `axiom.exe` (apartar el binario en uso, poner el nuevo y restaurar el anterior) DEBEN reintentarse con una espera creciente y acotada, de unos 2,6 segundos en total, cuando fallen por una violación de compartición o de bloqueo o por un acceso denegado, el caso de un antivirus o un indexador que retiene un instante el fichero. Cualquier otro error DEBE devolverse al primer intento. Si el fichero sigue retenido tras el último intento, el error DEBE conservar la causa original y nombrar la ruta con la indicación de cerrar el programa que la retiene y volver a intentarlo. Fuera de Windows la operación DEBE ejecutarse una sola vez.

#### Scenario: Retención breve durante la actualización
- **DADO** un `axiom.exe` recién extraído que un antivirus retiene durante medio segundo
- **CUANDO** `axiom upgrade` lo pone en su ruta en Windows
- **ENTONCES** el renombrado se reintenta hasta que el antivirus lo libera
- **Y** la actualización termina con el binario nuevo en su ruta

#### Scenario: Fichero retenido de forma permanente
- **DADO** un fichero de configuración que otro programa mantiene abierto sin compartir el borrado
- **CUANDO** Axiom lo reescribe en Windows
- **ENTONCES** la escritura falla tras unos 2,6 segundos de reintentos
- **Y** el error nombra la ruta y pide cerrar el programa que la retiene

### Requirement: Descargas tolerantes a redes lentas o inestables (RF-UPD-17)

Las descargas de `axiom upgrade` (el archivo de la release, `checksums.txt` y su firma) y la del binario fijado de Engram NO DEBEN cortarse por un tiempo total mientras el cuerpo siga recibiendo datos: DEBEN cortarse cuando el cuerpo pase 60 segundos sin recibir ningún byte, con un tope de 30 minutos por petición. Un fallo pasajero (conexión reiniciada, abortada o rechazada, tiempo agotado, cuerpo truncado, DNS temporal, HTTP 5xx o 429) DEBE reintentarse hasta completar 3 intentos, con una espera exponencial y aleatoria entre ellos. Una cancelación, cualquier otro estado HTTP y el exceso de tamaño DEBEN ser finales. La huella SHA-256 y la firma minisign DEBEN seguir comprobándose después de la descarga y su fallo NO DEBE reintentarse. La comprobación de versión conserva su tiempo máximo de 5 segundos.

#### Scenario: Error 503 pasajero
- **DADO** un servidor de releases que responde 503 a la primera petición del archivo y 200 a la segunda
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la descarga se reintenta y la actualización continúa con la verificación de la huella

#### Scenario: Cuerpo parado
- **DADO** una descarga cuyo cuerpo deja de recibir datos
- **CUANDO** pasa el tiempo máximo de inactividad
- **ENTONCES** el intento se cancela y se reintenta, sin esperar al tope total

### Requirement: Canal beta desde un binario de release (RF-UPD-18)

Con el canal beta y un binario de release instalado (versión `X.Y.Z` sin sufijo), la comprobación DEBE resolver la etiqueta `vX.Y.Z` a su commit y compararlo con la cabeza de `main`. Si es el mismo commit, la herramienta DEBE figurar al día. Si no, solo DEBE ofrecer `main@<sha>` cuando la comparación de commits de GitHub confirme que `main` avanza la release (va por delante y no por detrás); si `main` va por detrás, ha divergido o la comparación no se puede verificar, el estado DEBE ser «versión desconocida» con un motivo que pida conservar el binario instalado. Si la etiqueta no se puede resolver, el estado DEBE ser «versión desconocida» con la orden manual de instalación desde `main` de la ruta del módulo declarada. El informe de comprobación NO DEBE decir que todo está al día cuando haya herramientas con versión desconocida.

#### Scenario: Main avanza la release instalada
- **DADO** un binario `4.0.0` con `AXIOM_CHANNEL=beta` y una cabeza de `main` posterior a la etiqueta `v4.0.0`
- **CUANDO** se comprueban las actualizaciones
- **ENTONCES** el estado es «actualización disponible» con `main@<sha>`
- **Y** la orden es `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main`

#### Scenario: Main por detrás de la release
- **DADO** un binario `4.0.0` con `AXIOM_CHANNEL=beta` y una cabeza de `main` anterior a la etiqueta `v4.0.0`
- **CUANDO** se comprueban las actualizaciones
- **ENTONCES** el estado es «versión desconocida» y el aviso pide conservar el binario instalado
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UPD:1
    definitive: RF-UPD-16
    capability: axiom-updater-resilience
    requirement: Reintento acotado ante ficheros retenidos en Windows (RF-UPD-16)
  - provisional: prov:UPD:2
    definitive: RF-UPD-17
    capability: axiom-updater-resilience
    requirement: Descargas tolerantes a redes lentas o inestables (RF-UPD-17)
  - provisional: prov:UPD:3
    definitive: RF-UPD-18
    capability: axiom-updater-resilience
    requirement: Canal beta desde un binario de release (RF-UPD-18)
```
