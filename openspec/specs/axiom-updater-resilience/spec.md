# Especificación Viva: Resiliencia y Gobernanza del Actualizador Autónomo de Axiom

> **Dominio:** `axiom-updater-resilience`  
> **Versión Canónica:** 1.0.0  
> **Estado:** Vigente  
> **Idioma:** Español (Castellano peninsular)

---

## 1. Capacidad: `axiom-updater-resilience`

Estrategias y salvaguardas de actualización del binario `axiom` para entornos Windows, macOS y Linux: resolución segura del destino de instalación, vía resiliente `sourceBuildUpgrade`, encadenamiento `upgrade` ➔ `sync` en Web UI y TUI, y preservación del contrato CLI solo-binario.

### Requirement: Ejecución segura de la actualización en Windows (RF-UPD-01)

El sistema DEBE actualizar Axiom en Windows sustituyendo el binario del `PATH` en su misma ruta por el binario publicado y verificado, sin compilar nada. Cuando no pueda garantizarlo, el sistema DEBE fallar o degradar a una instrucción manual accionable, y NO DEBE dejar el binario a medias ni duplicar binarios en el `PATH`.
(Previously: la estrategia podía ser `go install` y se rehusaba cuando el destino de `GOBIN`/`GOPATH` difería del ejecutable activo.)

#### Scenario: Binario instalado fuera de GOBIN
- **DADO** un `axiom.exe` en uso cuya carpeta del `PATH` no es la de `go env GOBIN`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** el binario publicado sustituye a ese `axiom.exe` en su misma ruta
- **Y** no se escribe ningún otro `axiom.exe`

---

### Requirement: Salvaguardas de actualización ancladas a la identidad del fork (RF-UPD-03)

Todas las salvaguardas de comprobación previa de binarios en ejecución, renombrado atómico temporal y validación de procedencia DEBEN operar sobre la identidad del fork (`axiom`) y no sobre literales heredados de upstream (`gentle-ai`).

#### Scenario: Verificación de binario en ejecución
- **DADO** una actualización en caliente de `axiom.exe`
- **CUANDO** se ejecuta el reemplazo
- **ENTONCES** se verifica la firma y el proceso bajo el nombre `axiom`
- **Y** se asegura la terminación limpia o renombramiento transitorio

---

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

### Requirement: No-regresión del verbo CLI axiom upgrade (RF-UPD-05)

El comando de terminal `axiom upgrade` DEBE mantenerse estrictamente como una operación **solo-binario**; NO DEBE encadenar automáticamente `sync` ni `install`. La composición de `upgrade` ➔ `sync` es exclusiva de la superficie reactiva interactiva (Web UI).
(Previously: la composición era exclusiva de las superficies reactivas interactivas (Web UI y TUI).)

#### Scenario: Ejecución de axiom upgrade desde consola
- **DADO** la invocación de `axiom upgrade` en CLI
- **CUANDO** se completa la actualización de herramientas
- **ENTONCES** solo se actualizan los binarios
- **Y** no se mutan configuraciones ni se disparan sincronizaciones de agentes

### Requirement: Identidad visible del fork en vistas de actualización (RF-UPD-06)

Todos los mensajes de confirmación, cabeceras, títulos y diálogos en la Web UI DEBEN referirse exclusivamente a la identidad de `axiom`.
(Previously: la identidad aplicaba a TUI y Web UI; el escenario comprobaba la pantalla `ScreenUpgradeSync`.)

#### Scenario: Textos de interfaz limpios
- **DADO** la vista de actualización y sincronización de la Web UI
- **CUANDO** se renderizan los diálogos de progreso
- **ENTONCES** todos los textos nombran `axiom`

### Requirement: Versión de build visible y consistente (RF-UPD-07)

El símbolo de versión en `cmd/axiom/main.go` DEBE declararse como variable mutable sin valor por defecto (`var version string`), para que el linker (`-X main.version=...`) inyecte el tag exacto en los flujos de CI y GoReleaser. La versión informada DEBE resolverse con esta prioridad:
1. el valor inyectado;
2. si no hay inyección, `debug.ReadBuildInfo().Main.Version`, que `go install …@vX` rellena, salvo que esté vacía o sea `(devel)`;
3. la constante `fallbackVersion` como último recurso.
(Previously: el escenario de `go install` usaba la ruta `/v3` y la versión `v3.6.0`.)

#### Scenario: Inyección de versión en tiempo de enlace
- **DADO** una compilación con `-ldflags="-X main.version=v3.5.0"`
- **CUANDO** se ejecuta `axiom --version`
- **ENTONCES** la salida refleja `v3.5.0`

#### Scenario: Binario instalado con go install
- **DADO** un binario instalado con `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@v4.0.0`, sin ldflags
- **CUANDO** se ejecuta `axiom --version`
- **ENTONCES** la salida refleja `v4.0.0`, no la constante `fallbackVersion`

### Requirement: Registro durable de la versión upstream de referencia (RF-UPD-08)

El archivo de estado de usuario (`~/.axiom/state.json`) DEBE mantener la clave de auditoría `upstream_version` inicializada con la versión upstream de referencia (`"5.1.0"`), sin ser sobreescrita ni consumida automáticamente por rutas de ejecución.
(Previously: la referencia era el techo congelado `"3.4.0"` del INC-20)

#### Scenario: Conservación de la versión upstream de referencia
- **DADO** la inicialización de estado de Axiom
- **CUANDO** se consulta `state.json`
- **ENTONCES** el registro contiene `upstream_version: "5.1.0"`

### Requirement: Reinicio pendiente detectado en el dashboard (RF-UPD-09)

El dashboard DEBE comparar la versión del proceso en ejecución con la del binario de Axiom que arrancaría al reiniciarse. Cuando difieren y el binario instalado no está por detrás de la última versión publicada, DEBE ofrecer reiniciar el dashboard y NO DEBE ofrecer ni ejecutar una actualización. Si no puede leer la versión del binario instalado, DEBE comprobar con la versión del proceso, como hasta ahora.

#### Scenario: Binario ya actualizado por fuera
- **DADO** un dashboard en ejecución con la versión A
- **Y** un binario instalado que ya es la última versión B
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** la respuesta trae `status: restart_required`, `installed: B` y `restart_required: true`
- **Y** el aviso de la interfaz ofrece «Reiniciar» en lugar de «Actualizar»
- **Y** `POST /api/system/update` relanza el dashboard con el binario instalado sin ejecutar `go install`

#### Scenario: Binario instalado también por detrás
- **DADO** un dashboard con la versión A y un binario instalado B, distinto de A y anterior a la última versión C
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** el estado es `update_available` con `restart_required: true`
- **Y** la actualización instala C y después relanza el dashboard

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

### Requirement: Vuelta a una versión concreta con `axiom upgrade --to` (RF-UPD-15)

`axiom upgrade --to vX.Y.Z` DEBE instalar esa release de Axiom, también cuando es anterior a la instalada, con la misma verificación que una actualización estable: firma minisign de `checksums.txt` con las claves incrustadas, comentario de confianza `repo=<owner>/<repo>;tag=vX.Y.Z` y SHA-256 del archivo. El valor DEBE ser una etiqueta estable exacta (`v` seguida de tres números sin ceros a la izquierda ni sufijos); cualquier otro valor, o `--to` sin valor o combinado con nombres de herramientas, DEBE rechazarse antes de consultar la red. Sin `--to`, `axiom upgrade` NO DEBE bajar nunca de versión. Si la versión pedida es la instalada, no se sustituye nada. Antes de sustituir el binario, `--to` DEBE avisar, sin impedirlo, de cada proyecto registrado en el hub cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre, su ruta y la mínima que exige.

#### Scenario: Volver a la versión anterior
- **DADO** un Axiom `v3.11.0` instalado y la release `v3.10.0` publicada y firmada
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0`
- **ENTONCES** se descarga y verifica el archivo de `v3.10.0`
- **Y** el binario instalado pasa a ser el de `v3.10.0`

#### Scenario: Etiqueta que no es estable exacta
- **DADO** cualquier Axiom instalado
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0-rc.1` o `axiom upgrade --to 3.10.0`
- **ENTONCES** la orden falla nombrando el valor y el formato `vX.Y.Z`
- **Y** no consulta la red ni cambia nada

#### Scenario: Proyecto que exige una versión mayor
- **DADO** un proyecto registrado cuyo `axiom.yaml` declara `axiom.min_version: 3.11.0`
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0`
- **ENTONCES** la salida avisa de que ese proyecto, con su nombre y su ruta, exige Axiom ≥ 3.11.0
- **Y** la vuelta atrás continúa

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

### Requirement: Origen de las versiones de Axiom fijado al compilar (RF-UPD-20)

El origen de las versiones de Axiom DEBE fijarse al compilar con la variable `GitLabProject` del paquete `internal/releaseorigin`. Vacía, el valor de la versión pública, Axiom DEBE usar GitHub. Con `<host>/<grupo>/<proyecto>`, la comprobación de versión, `axiom upgrade`, `axiom upgrade --to`, los vídeos del manual y los enlaces DEBEN usar ese proyecto de GitLab, y Axiom NO DEBE pedir a GitHub nada relativo a sí mismo. Con un valor mal formado, la comprobación y la descarga DEBEN fallar sin hacer peticiones ni volver a GitHub. Ninguna opción, variable de entorno ni fichero DEBE cambiar el origen, y `axiom help` DEBE mostrarlo. Las herramientas de terceros DEBEN conservar el suyo.

Con origen GitLab:
- El token DEBE ser `GITLAB_TOKEN` o, sin ella, el que `glab` guarda para el host del proyecto. DEBE enviarse solo por HTTPS y a ese host, y una redirección de HTTPS a HTTP DEBE rechazarse. Sin token, la petición DEBE hacerse sin credenciales.
- Una respuesta 401, 403 o 404 DEBE explicar cómo identificarse.
- La firma del manifiesto DEBE llevar el comentario de confianza `repo=<host>/<grupo>/<proyecto>;tag=vX.Y.Z`; cualquier otro DEBE rechazarse sin cambiar el binario instalado.
- Una última release cuya etiqueta no sea `vX.Y.Z` NO DEBE ofrecerse.
- El panel DEBE proponer `axiom upgrade` como orden manual, y NO DEBE proponer `go install`.

#### Scenario: Versión pública
- **DADO** un binario compilado sin fijar `GitLabProject`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la release se busca, se descarga y se verifica en GitHub como hasta ahora

#### Scenario: Actualización desde el proyecto de GitLab
- **DADO** un binario compilado con un proyecto de GitLab y un usuario con acceso a él
- **CUANDO** se ejecuta `axiom upgrade` y hay una release estable posterior
- **ENTONCES** se descarga de ese proyecto, se comprueban su firma y su SHA-256 y se sustituye el binario
- **Y** no se hace ninguna petición a GitHub relativa a Axiom

#### Scenario: Usuario sin acceso al proyecto
- **DADO** un binario compilado con un proyecto de GitLab privado y un usuario sin token
- **CUANDO** se ejecuta `axiom update`
- **ENTONCES** el error nombra `GITLAB_TOKEN` y `glab auth login --hostname <host>`

#### Scenario: Release firmada para otro origen
- **DADO** una release en el proyecto de GitLab cuyo manifiesto está firmado para `IGutierrezZ/axiom`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la verificación falla y el binario instalado no cambia

#### Scenario: Origen mal formado
- **DADO** un binario compilado con un `GitLabProject` que no es `<host>/<grupo>/<proyecto>`
- **CUANDO** se comprueba si hay una versión nueva
- **ENTONCES** la comprobación falla y explica que el origen no es válido, sin hacer ninguna petición

