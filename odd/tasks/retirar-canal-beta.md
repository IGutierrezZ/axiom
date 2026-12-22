# ODD: retirar el canal beta de Axiom y de Engram

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/retirar-canal-beta.md`, en la rama `inc/retirar-canal-beta` (creada desde `main` `a5716d709`).
> Espejo de recuperación en Engram: topic `odd/retirar-canal-beta/tasks`, proyecto `axiom`.

## Objetivo

Que Axiom y Engram solo se instalen y se actualicen con releases publicadas y verificadas. Desaparece el canal que compilaba `main` en el equipo del usuario.

## Problema y porqué

- Axiom se va a distribuir en una empresa cuyo departamento de sistemas prohíbe compilar en equipos personales y solo admite releases publicadas y firmadas.
- El canal beta (`AXIOM_CHANNEL=beta`, `--channel beta`, alias `nightly`, y «Main» en el panel) compila Axiom y Engram desde `main` con `go install`, sin firma ni huella.
- Un binario compilado desde `main` (pseudoversión) sigue hoy a `main` aunque no haya canal definido.

## Alcance autorizado

- `internal/channel`, `internal/cli`, `internal/components/engram`, `internal/system`, `internal/update`, `internal/update/upgrade`, `internal/app`, `internal/dashboard`, `cmd/axiom/dashboard_commands.go`, `scripts/install.{ps1,sh}`, documentación y spec viva.
- Fuera: la instalación por `go install` de una versión etiquetada (`--method go`, `-Method go`), el paso de las actualizaciones a GitLab, la huella del ejecutable y el interruptor de autoskills (otras sesiones).

## Decisiones

- **`AXIOM_CHANNEL` deja de leerse y se avisa.** Es estado guardado del usuario: la política de retirada pide ignorarlo y avisar, no fallar. `install`, `setup`, `update`, `upgrade` y los instaladores muestran el aviso con cualquier valor que no sea `stable` y siguen con la última release.
- **`--channel` y `-Channel` desaparecen sin lápida.** Son opciones retiradas: fallan como cualquier opción desconocida, antes de instalar nada.
- **Un binario compilado desde `main` se compara siempre con releases.** `axiom upgrade` lo lleva a la siguiente release en cuanto alcanza sus cifras; `axiom upgrade --to vX.Y.Z` lo lleva ya a la última publicada. No se baja de versión sin `--to` (RF-UPD-15): el binario puede haber escrito estado que la release anterior no conoce. `update` y `upgrade` dicen la orden exacta en lugar de dar el binario por una release al día.
- **Se borra también la compilación desde un clon y la autoinstalación con `go install` en Windows:** solo las usaba el canal beta. La actualización estable de Axiom descarga el binario publicado en todos los sistemas.

## Modo de trabajo

- En este equipo no se ejecuta `go test`, `go build` ni `go run` (el EDR bloquea los binarios). En local: `go vet`, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. RED y GREEN de las pruebas, en la CI de la PR.
- Ruta: todas las tareas en línea, sin disparador de delegación (las unidades comparten paquetes).
- Entrega: `single-pr`, un commit por tarea. Previsión: unas 2500 líneas, en su mayoría borrados.

## Tareas

- [x] **T1 · Engram e `install`.** Fuera `internal/channel`, `engram_beta.go`, `--channel` y la rama `go install @main` de Engram; aviso de `AXIOM_CHANNEL`. Commit `7ce8b4c9c`.
- [x] **T2 · Actualizador.** `internal/update`, `internal/update/upgrade` e `internal/app` comparan e instalan solo releases; vuelta a estable de un binario de `main`, con prueba. Commit `b8735198c`.
- [x] **T3 · Panel.** Fuera el selector de canal, «Buscar en main» y `GET /api/system/version/main`. Commit `bd546f68e`.
- [x] **T4 · Instaladores.** `install.sh` e `install.ps1` sin canal. Commit `7ae0293fb`.
- [x] **T5 · Documentación, nota de retirada, spec viva y cierre.**

## Criterios de aceptación

- Ninguna ruta de código ni instrucción del producto compila o anuncia `main`.
- Con `AXIOM_CHANNEL=beta`, `install`, `setup`, `update`, `upgrade` y los instaladores usan la última release y lo avisan.
- Un binario `v4.1.1-0.<fecha>-<commit>` vuelve a releases con `axiom upgrade` o `axiom upgrade --to`, cubierto por pruebas.
- Engram solo se instala desde la descarga con versión y SHA-256 fijados (o con Homebrew donde ya lo gestiona).
- La CI de la PR pasa los checks obligatorios.

## Verificación

- Local, por tarea: `go vet` de los paquetes tocados y `gofmt -l` sin hallazgos; `bash scripts/deadcode-ratchet.sh` → «no new unreachable functions»; `node --test "internal/dashboard/jstest/*.test.mjs"` → 152 de 152; `bash -n scripts/install.sh` y el analizador de PowerShell sobre `install.ps1` sin errores. `install.sh` con `--channel beta` se rechaza y con `AXIOM_CHANNEL=beta` avisa.
- Pendiente de la CI de la PR: todas las pruebas de Go (en este equipo no se ejecutan).
- Sin comprobar: `axiom upgrade --to` con el binario real de quien usa hoy una compilación de `main`.

## Siguen compilando o lo aparentan (fuera de alcance)

- `install.sh --method go` e `install.ps1 -Method go`, y la orden manual del panel cuando falla una actualización: `go install …/cmd/axiom@latest`. Solo Axiom; Engram no se compila por ninguna vía.
- `withGoInstallPathNote` (`internal/cli/run.go`) dice que Engram se instaló con `go install` cuando la carpeta de Go no está en el `PATH`. Es falso desde antes de este cambio: solo es texto.
- La introducción de `openspec/specs/axiom-updater-resilience/spec.md` aún cita `sourceBuildUpgrade`: no es un requisito y la delta no la alcanza.

## Spec viva

### Capacidad: axiom-updater-resilience

```openspec
## ADDED Requirements

### Requirement: Solo versiones publicadas de Axiom y Engram (RF-UPD-19)

`axiom install`, `axiom setup`, `axiom update`, `axiom upgrade`, el panel y los instaladores DEBEN instalar y ofrecer solo versiones publicadas de Axiom y de Engram, y NO DEBEN compilar ni consultar `main`. Engram DEBE instalarse con la descarga de versión y SHA-256 fijados, o con Homebrew donde ya lo gestiona. La variable `AXIOM_CHANNEL` NO DEBE cambiar el resultado: con cualquier valor distinto de `stable`, `install`, `setup`, `update`, `upgrade` y los instaladores DEBEN avisar de que ya no tiene efecto y continuar. Un Axiom compilado desde `main` (pseudoversión `vX.Y.Z-0.<fecha>-<commit>`) DEBE compararse con la última release: `axiom upgrade` DEBE instalarla cuando alcance sus cifras y, mientras vaya por detrás, `axiom update` y `axiom upgrade` DEBEN decir que el binario se compiló desde `main` y dar la orden `axiom upgrade --to` de la última publicada. El informe de comprobación NO DEBE decir que todo está al día cuando haya herramientas con versión desconocida.

#### Scenario: AXIOM_CHANNEL conservada
- **DADO** `AXIOM_CHANNEL=beta` en el entorno
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la salida avisa de que la variable ya no tiene efecto
- **Y** Axiom y Engram se comparan solo con versiones publicadas, sin invocar `go install`

#### Scenario: Binario de main por delante de la última release
- **DADO** un Axiom `v4.1.1-0.<fecha>-<commit>` y la última release `v4.1.0`
- **CUANDO** se ejecuta `axiom update` o `axiom upgrade`
- **ENTONCES** no se instala nada
- **Y** la salida muestra `axiom upgrade --to v4.1.0` para volver a la última publicada

#### Scenario: Release que alcanza al binario de main
- **DADO** un Axiom `v4.1.1-0.<fecha>-<commit>` y la última release `v4.1.1`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** se descarga y verifica el binario publicado de `v4.1.1` y sustituye al instalado

## MODIFIED Requirements

### Requirement: Ejecución segura de la actualización en Windows (RF-UPD-01)

El sistema DEBE actualizar Axiom en Windows sustituyendo el binario del `PATH` en su misma ruta por el binario publicado y verificado, sin compilar nada. Cuando no pueda garantizarlo, el sistema DEBE fallar o degradar a una instrucción manual accionable, y NO DEBE dejar el binario a medias ni duplicar binarios en el `PATH`.
(Previously: la estrategia podía ser `go install` y se rehusaba cuando el destino de `GOBIN`/`GOPATH` difería del ejecutable activo.)

#### Scenario: Binario instalado fuera de GOBIN
- **DADO** un `axiom.exe` en uso cuya carpeta del `PATH` no es la de `go env GOBIN`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** el binario publicado sustituye a ese `axiom.exe` en su misma ruta
- **Y** no se escribe ningún otro `axiom.exe`

### Requirement: Endpoint Web UI encadena upgrade ➔ sync con reporte consolidado (RF-UPD-04)

El endpoint `POST /api/ecosystem/upgrade` del Dashboard Web DEBE ejecutar secuencialmente la fase de actualización de binarios (`upgrade`) seguida de la fase de sincronización de reglas y configuraciones (`sync`) a la última versión publicada, o a la pedida en `version`, en el trabajo de actualización en segundo plano del proceso, y DEBE responder `202 Accepted` con el estado del trabajo sin esperar a que termine. Al terminar, `GET /api/system/update/status` DEBE incluir en `result` el DTO consolidado con el desglose por fases (`phases.upgrade`, `phases.sync`). Si la fase `upgrade` requiere reinicio del proceso (`restart_required: true`), la fase `sync` DEBE omitirse limpiamente (`skipped_reason: "restart-required"`) y el dashboard DEBE relanzarse con el binario nuevo. Si ya hay un trabajo en curso, DEBE devolver su estado y no lanzar otro.

#### Scenario: Secuencia completada en el Dashboard
- **DADO** una petición `POST /api/ecosystem/upgrade` desde la Web UI
- **CUANDO** no se requiere reinicio inmediato del servidor
- **ENTONCES** la respuesta es `202 Accepted` con el estado del trabajo
- **Y** se ejecuta `upgrade` y posteriormente `sync`
- **Y** el estado terminado del trabajo contiene en `result` el reporte de ambas fases

#### Scenario: Axiom sustituido durante la secuencia
- **DADO** una petición `POST /api/ecosystem/upgrade` que actualiza el propio binario de Axiom
- **CUANDO** la fase `upgrade` termina con `restart_required: true`
- **ENTONCES** `sync` queda omitida con `skipped_reason: "restart-required"`
- **Y** el dashboard se relanza con el binario nuevo, que sincroniza el workspace al arrancar

### Requirement: Reinicio forzado con la última versión (RF-UPD-10)

El dashboard DEBE ofrecer en todo momento, en la barra lateral, el reinicio forzado (`POST /api/system/restart`, solo desde el propio dashboard). El botón DEBE destacarse con el texto «Reiniciar con la última versión» solo cuando la comprobación de versión indique una versión nueva (`update_available`) o un reinicio pendiente (`restart_required`). En cualquier otro caso DEBE mostrarse discreto con el texto «Reiniciar», y su acción DEBE ser la misma. Esa acción DEBE instalar la última versión publicada cuando el binario instalado esté por detrás y DEBE relanzar siempre el dashboard con el binario instalado, también cuando ya está al día. Si la instalación falla, el dashboard en ejecución DEBE seguir sirviendo y mostrar el motivo con la orden manual, que instala la última versión publicada.

#### Scenario: Reinicio forzado sin versión nueva
- **DADO** un dashboard al día
- **ENTONCES** el botón de la barra lateral se muestra discreto con el texto «Reiniciar»
- **CUANDO** el usuario lo pulsa
- **ENTONCES** no se instala nada
- **Y** el dashboard se relanza en el mismo puerto y la página se recarga cuando responde el proceso nuevo, aunque la versión sea la misma

#### Scenario: Reinicio forzado con versión nueva
- **DADO** un binario instalado por detrás de la última versión
- **ENTONCES** el botón de la barra lateral se destaca con el texto «Reiniciar con la última versión»
- **CUANDO** el usuario lo pulsa
- **ENTONCES** se instala la última versión y el dashboard se relanza con ella

#### Scenario: Reinicio pendiente
- **DADO** un binario instalado distinto del que sirve el dashboard y sin versión más reciente
- **ENTONCES** el botón de la barra lateral se destaca con el texto «Reiniciar con la última versión»

### Requirement: Instalación propia en Windows independiente del nombre apartado (RF-UPD-11)

En Windows, la actualización del propio binario DEBE sustituirlo apartando el anterior con un nombre único, de modo que un `axiom.exe~` o un `.old` ocupado por un proceso anterior no impida la actualización. Si la sustitución falla, el binario anterior DEBE quedar restaurado en su ruta.
(Previously: regulaba la compilación con `go install` en un directorio temporal dentro del destino.)

#### Scenario: Nombre apartado ocupado por un dashboard anterior
- **DADO** un binario apartado en uso por un proceso anterior en la carpeta de `axiom.exe`
- **CUANDO** se actualiza Axiom en Windows
- **ENTONCES** el binario nuevo queda en `axiom.exe`
- **Y** el anterior queda apartado con un nombre único terminado en `.old`

#### Scenario: Falla la sustitución
- **DADO** un binario publicado, descargado y verificado
- **CUANDO** no se puede mover el binario nuevo a su ruta
- **ENTONCES** el binario anterior vuelve a su ruta y la actualización informa del fallo

### Requirement: Aviso de versión nueva solo con releases (RF-UPD-12)

La comprobación automática de versión del dashboard (`GET /api/system/version`) y el trabajo que lanzan el aviso y «Reiniciar con la última versión» DEBEN comparar el binario instalado solo con la última release publicada, aunque el binario sea una pseudo-versión compilada desde `main`. Con las mismas cifras `X.Y.Z`, una versión con sufijo de prerrelease DEBE considerarse anterior a la release. Ninguna comprobación DEBE consultar la cabeza de `main`.

#### Scenario: Binario de main sin release nueva
- **DADO** un binario instalado `v3.9.1-0.<fecha>-<sha>` y la última release `v3.9.0`
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** el estado es `up_to_date`, aunque `main` tenga commits posteriores

#### Scenario: Release que alcanza al binario de main
- **DADO** un binario instalado `v3.9.1-0.<fecha>-<sha>` y la última release `v3.9.1`
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** el estado es `update_available` con `latest: 3.9.1`

### Requirement: Actualización estable de Windows con el binario publicado (RF-UPD-14)

`axiom upgrade` DEBE actualizar Axiom en Windows con el `zip` publicado de su arquitectura, igual que en Linux y macOS: autentica `checksums.txt` con las claves minisign incrustadas y el comentario `repo=<owner>/<repo>;tag=v<versión>`, comprueba el SHA-256 del `zip` y extrae exactamente un `axiom.exe`. El ejecutable en uso DEBE apartarse con un nombre único terminado en `.old` antes de que el nuevo ocupe su ruta, y DEBE restaurarse si la sustitución falla. Una instalación hecha con `go install` DEBE migrar al binario publicado, en su misma ruta, en su siguiente actualización. Las demás herramientas sin descarga propia en Windows conservan la instrucción manual.

#### Scenario: Migración desde go install
- **DADO** un `axiom.exe` instalado con `go install` en el `GOBIN` del usuario
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** se descarga y verifica `axiom_<versión>_windows_<arquitectura>.zip`
- **Y** el `axiom.exe` de esa ruta pasa a ser el binario publicado, sin compilar nada

#### Scenario: Checksum que no coincide
- **DADO** un `zip` cuyo SHA-256 no coincide con el de `checksums.txt`
- **CUANDO** se ejecuta la actualización estable en Windows
- **ENTONCES** la actualización falla
- **Y** el `axiom.exe` instalado no cambia

## REMOVED Requirements

### Requirement: Predicado de identidad del módulo para Go install (RF-UPD-02)

(Reason: Axiom ya no se compila en el equipo del usuario; sin canal beta, ninguna estrategia depende de la ruta de módulo de la herramienta propia. La identidad sigue en RF-UPD-03.)

### Requirement: Comprobación de main bajo demanda (RF-UPD-13)

(Reason: se retira el canal beta: el panel no consulta ni ofrece `main`.)

### Requirement: Canal beta desde un binario de release (RF-UPD-18)

(Reason: se retira el canal beta. La regla de no declarar todo al día con versiones desconocidas pasa al requisito nuevo.)
```

### Capacidad: axiom-distribution-identity

```openspec
## MODIFIED Requirements

### Requirement: Ruta de módulo Go migrada a /v4 (RF-DIS-03)

La ruta de módulo Go DEBE llevar el sufijo de la versión mayor de las etiquetas publicadas: con las etiquetas `v4.x.y`, `github.com/IGutierrezZ/axiom/v4`. La migración desde la ruta `/v3` DEBE ser una única reescritura mecánica aplicada a todos los ficheros que citan la ruta anterior: `go.mod`, los imports, los `ldflags` de `.goreleaser.yaml`, la ruta de `go install` de los instaladores y la orden manual que muestra el panel. Los documentos históricos (cambios archivados y documentos ODD de otros cambios) NO DEBEN reescribirse.
(Previously: la ruta migraba de `github.com/gentleman-programming/gentle-ai/v2` a la ruta `/v3` de Axiom.)

#### Scenario: Migración mecánica completa de la ruta de módulo
- **DADO** el módulo declarado con la ruta `/v3` en `go.mod`
- **CUANDO** se ejecuta la migración
- **ENTONCES** `go.mod` y todo fichero vivo que citaba la ruta `/v3` pasan a citar `/v4`
- **Y** `go build ./...` compila en verde tras la migración

#### Scenario: go install resuelve la versión mayor vigente
- **DADO** la etiqueta `v4.0.0` publicada sobre un `go.mod` que declara `github.com/IGutierrezZ/axiom/v4`
- **CUANDO** se ejecuta `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest`
- **ENTONCES** Go instala `v4.0.0`
- **Y** `axiom --version` informa de `v4.0.0`

### Requirement: Instaladores con versión explícita (RF-DIS-14)

`install.ps1` (parámetro `-Version`, o la variable `AXIOM_VERSION`) e `install.sh` (variable `AXIOM_VERSION`) DEBEN instalar la release indicada en lugar de la última, con la misma verificación de firma minisign, comentario de confianza y checksum que la instalación de la última. El valor DEBE ser una etiqueta estable exacta (`vX.Y.Z`); cualquier otro valor DEBE rechazarse antes de descargar nada. Con versión explícita, los instaladores NO DEBEN consultar la última release en la API de GitHub. La versión explícita solo DEBE aceptarse con el binario publicado: con `go install` el instalador DEBE detenerse sin instalar nada.

#### Scenario: Instalar una versión anterior en Linux
- **DADO** la release `v1.2.3` publicada y firmada
- **CUANDO** se ejecuta `install.sh` con `AXIOM_VERSION=v1.2.3`
- **ENTONCES** el script descarga los ficheros de `v1.2.3` sin consultar la última release
- **Y** instala el binario solo después de verificar la firma y el checksum

#### Scenario: Versión que no es estable exacta
- **DADO** `AXIOM_VERSION=1.2.3` o `-Version v1.2.3-rc.1`
- **CUANDO** se ejecuta el instalador
- **ENTONCES** se detiene sin descargar nada y nombra el formato `vX.Y.Z`

#### Scenario: Versión explícita con go install
- **DADO** una versión explícita y `--method go` o `-Method go`
- **CUANDO** se ejecuta el instalador
- **ENTONCES** se detiene sin instalar nada
```

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Actualizar Axiom a una Versión Concreta desde Ecosistema (RF-WEB-59)

La tarjeta «Actualizar herramientas» de Ecosistema DEBE ofrecer un campo «Versión» opcional. Vacío, la actualización DEBE seguir siendo a la última versión publicada. Con una versión, `POST /api/ecosystem/upgrade` DEBE recibirla en `version` y llevar Axiom a esa release, también cuando es anterior a la instalada, con la misma orden que `axiom upgrade --to` (RF-UPD-15): solo Axiom, con la misma verificación de firma, comentario de confianza y checksum, en el trabajo de actualización en segundo plano y con la cadena `upgrade` ➔ `sync` de siempre. La versión DEBE ser una etiqueta estable exacta (`vX.Y.Z`); cualquier otro valor DEBE rechazarse con `400` y el código `invalid_version` sin lanzar ningún trabajo, y el navegador DEBE rechazarlo antes de enviarlo. La ruta DEBE seguir exenta de la negativa por `axiom.min_version`. Antes de lanzar, el panel DEBE consultar `GET /api/ecosystem/upgrade/min-version?version=vX.Y.Z` y pedir confirmación con el mismo aviso que `axiom upgrade --to`: cada proyecto registrado cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre, su ruta y la mínima que exige, o que el registro de proyectos no se pudo leer. El aviso NO DEBE impedir seguir.

#### Scenario: Volver a una versión anterior desde el panel
- **DADO** un Axiom `v3.11.0` instalado y la release `v3.10.0` publicada y firmada
- **CUANDO** se escribe `v3.10.0` en «Versión», se pulsa «Actualizar» y se confirma
- **ENTONCES** el panel envía `POST /api/ecosystem/upgrade` con `version: "v3.10.0"`
- **Y** el trabajo en segundo plano ejecuta la orden de `axiom upgrade --to v3.10.0` y después la sincronización

#### Scenario: Sin versión, nada cambia
- **DADO** el campo «Versión» vacío
- **CUANDO** se pulsa «Actualizar»
- **ENTONCES** la petición no lleva `version` y se actualiza a la última versión publicada, sin pedir confirmación

#### Scenario: Versión que no es estable exacta
- **DADO** `3.10.0` o `v3.10.0-rc.1` como versión
- **CUANDO** llega a `POST /api/ecosystem/upgrade`
- **ENTONCES** la respuesta es `400` con el código `invalid_version` y el formato `vX.Y.Z`
- **Y** no se lanza ningún trabajo

#### Scenario: Proyecto que exige una versión mayor
- **DADO** un proyecto registrado cuyo `axiom.yaml` declara `axiom.min_version: 3.11.0`
- **CUANDO** se pide `v3.10.0` en «Versión»
- **ENTONCES** la confirmación nombra ese proyecto, su ruta y la mínima `3.11.0`
- **Y** al confirmar la vuelta atrás continúa
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UPD:1
    definitive: RF-UPD-19
    capability: axiom-updater-resilience
    requirement: Solo versiones publicadas de Axiom y Engram (RF-UPD-19)
```
