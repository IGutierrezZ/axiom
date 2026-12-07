# Especificación Viva: Resiliencia y Gobernanza del Actualizador Autónomo de Axiom

> **Dominio:** `axiom-updater-resilience`  
> **Versión Canónica:** 1.0.0  
> **Estado:** Vigente  
> **Idioma:** Español (Castellano peninsular)

---

## 1. Capacidad: `axiom-updater-resilience`

Estrategias y salvaguardas de actualización del binario `axiom` para entornos Windows, macOS y Linux: resolución segura del destino de instalación, vía resiliente `sourceBuildUpgrade`, encadenamiento `upgrade` ➔ `sync` en Web UI y TUI, y preservación del contrato CLI solo-binario.

### Requirement: Ejecución segura de la actualización en Windows (RF-UPD-01)

El sistema DEBE aplicar, en entorno Windows, una estrategia de actualización de la herramienta del fork que no falle por discrepancia de ruta de módulo en `go.mod` y que reemplace el binario de forma segura y transparente. Cuando ninguna estrategia automatizada pueda garantizar esas dos condiciones, el sistema DEBE degradar a una instrucción de actualización manual accionable con `ManualFallbackError` y NO DEBE dejar el binario a medias ni duplicar binarios en PATH.

#### Scenario: Degradación manual segura ante destinos disjuntos
- **DADO** un entorno Windows donde el ejecutable activo en PATH difiere del destino resuelto por `go env GOBIN`/`GOPATH`
- **CUANDO** se intenta una auto-actualización
- **ENTONCES** la actualización se rehúsa antes de escribir
- **Y** se emite una instrucción manual precisa con comandos para el usuario

---

### Requirement: Predicado de identidad del módulo para Go install (RF-UPD-02)

Las instrucciones de instalación y las comprobaciones de compatibilidad DEBEN derivarse de la estructura `ToolInfo` asociada al binario (`GoModulePath`, `GoImportPath`), reconociendo la identidad del fork mediante el predicado `IsSelfToolName`/`IsSelfTool`. La función `GoInstallResolvable()` DEBE validar que la ruta declarada sea alcanzable mediante `go install` estándar antes de seleccionar esa estrategia. Esta regla decide la compilación local del canal beta; el canal estable usa el binario publicado en todos los sistemas.

#### Scenario: Ruteo condicionado por resolubilidad de módulo
- **DADO** que `GoInstallResolvable()` retorna falso para el binario `axiom`
- **CUANDO** se resuelve el método de una actualización beta (`main@<sha>`) en Windows
- **ENTONCES** el actualizador selecciona la estrategia de construcción desde código fuente (`InstallSourceBuild`) o degradación manual
- **Y** no invoca `go install` contra un import path no coincidente con `go.mod`

### Requirement: Salvaguardas de actualización ancladas a la identidad del fork (RF-UPD-03)

Todas las salvaguardas de comprobación previa de binarios en ejecución, renombrado atómico temporal y validación de procedencia DEBEN operar sobre la identidad del fork (`axiom`) y no sobre literales heredados de upstream (`gentle-ai`).

#### Scenario: Verificación de binario en ejecución
- **DADO** una actualización en caliente de `axiom.exe`
- **CUANDO** se ejecuta el reemplazo
- **ENTONCES** se verifica la firma y el proceso bajo el nombre `axiom`
- **Y** se asegura la terminación limpia o renombramiento transitorio

---

### Requirement: Endpoint Web UI encadena upgrade ➔ sync con reporte consolidado (RF-UPD-04)

El endpoint `POST /api/ecosystem/upgrade` del Dashboard Web DEBE ejecutar secuencialmente la fase de actualización de binarios (`upgrade`) seguida de la fase de sincronización de reglas y configuraciones (`sync`) en el trabajo de actualización en segundo plano del proceso, con el canal indicado en la petición, y DEBE responder `202 Accepted` con el estado del trabajo sin esperar a que termine. Al terminar, `GET /api/system/update/status` DEBE incluir en `result` el DTO consolidado con el desglose por fases (`phases.upgrade`, `phases.sync`). Si la fase `upgrade` requiere reinicio del proceso (`restart_required: true`), la fase `sync` DEBE omitirse limpiamente (`skipped_reason: "restart-required"`) y el dashboard DEBE relanzarse con el binario nuevo. Si ya hay un trabajo en curso, DEBE devolver su estado y no lanzar otro.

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

El dashboard DEBE ofrecer en todo momento, en la barra lateral, el reinicio forzado (`POST /api/system/restart`, solo desde el propio dashboard). El botón DEBE destacarse con el texto «Reiniciar con la última versión» solo cuando la comprobación de versión indique una versión nueva (`update_available`) o un reinicio pendiente (`restart_required`). En cualquier otro caso DEBE mostrarse discreto con el texto «Reiniciar», y su acción DEBE ser la misma. Esa acción DEBE instalar la última versión publicada cuando el binario instalado esté por detrás y DEBE relanzar siempre el dashboard con el binario instalado, también cuando ya está al día. Si la instalación falla, el dashboard en ejecución DEBE seguir sirviendo y mostrar el motivo con la orden manual del canal en uso: `@main` en el canal beta y `@latest` en el estable.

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

En Windows, la actualización del propio binario con `go install` DEBE compilar en un directorio temporal dentro del destino y sustituir el binario apartando el anterior con un nombre único, de modo que un `axiom.exe~` ocupado por un proceso anterior no impida la actualización. Si la sustitución falla, el binario anterior DEBE quedar restaurado en su ruta.

#### Scenario: Nombre apartado ocupado por un dashboard anterior
- **DADO** un `axiom.exe~` en uso por un proceso anterior en el directorio de destino
- **CUANDO** se actualiza Axiom con `go install` en Windows
- **ENTONCES** el binario nuevo queda en `axiom.exe`
- **Y** el anterior queda apartado con un nombre único terminado en `.old`

#### Scenario: Falla la sustitución
- **DADO** una compilación correcta en el directorio temporal
- **CUANDO** no se puede mover el binario nuevo a su ruta
- **ENTONCES** el binario anterior vuelve a su ruta y la actualización informa del fallo

### Requirement: Aviso de versión nueva solo con releases (RF-UPD-12)

La comprobación automática de versión del dashboard (`GET /api/system/version`) y el trabajo que lanzan el aviso y «Reiniciar con la última versión» DEBEN comparar el binario instalado solo con la última release publicada, aunque el binario sea una pseudo-versión compilada desde `main`. Con las mismas cifras `X.Y.Z`, una versión con sufijo de prerrelease DEBE considerarse anterior a la release. Un canal estable explícito DEBE comparar con releases; solo un canal beta explícito (`beta`, `main` o `nightly`) consulta la cabeza de `main`.

#### Scenario: Binario de main sin release nueva
- **DADO** un binario instalado `v3.9.1-0.<fecha>-<sha>` y la última release `v3.9.0`
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** el estado es `up_to_date`, aunque `main` tenga commits posteriores

#### Scenario: Release que alcanza al binario de main
- **DADO** un binario instalado `v3.9.1-0.<fecha>-<sha>` y la última release `v3.9.1`
- **CUANDO** se consulta `GET /api/system/version`
- **ENTONCES** el estado es `update_available` con `latest: 3.9.1`

### Requirement: Comprobación de main bajo demanda (RF-UPD-13)

El dashboard DEBE exponer `GET /api/system/version/main`, que compara el binario instalado con la cabeza de `main` sin caché, y la pantalla Ecosistema DEBE ofrecer «Buscar en main» en la tarjeta «Actualizar herramientas» para mostrar si hay un commit más reciente. La comprobación de `main` NO DEBE ejecutarse de forma automática.

#### Scenario: Main por delante del binario instalado
- **DADO** un binario instalado compilado desde un commit anterior a la cabeza de `main`
- **CUANDO** el usuario pulsa «Buscar en main»
- **ENTONCES** la tarjeta muestra `main@<sha>` como versión disponible
- **Y** para instalarla basta con elegir el canal Main y pulsar «Actualizar»

### Requirement: Actualización estable de Windows con el binario publicado (RF-UPD-14)

En el canal estable, `axiom upgrade` DEBE actualizar Axiom en Windows con el `zip` publicado de su arquitectura, igual que en Linux y macOS: autentica `checksums.txt` con las claves minisign incrustadas y el comentario `repo=<owner>/<repo>;tag=v<versión>`, comprueba el SHA-256 del `zip` y extrae exactamente un `axiom.exe`. El ejecutable en uso DEBE apartarse con un nombre único terminado en `.old` antes de que el nuevo ocupe su ruta, y DEBE restaurarse si la sustitución falla. Una instalación hecha con `go install` DEBE migrar al binario publicado, en su misma ruta, en su siguiente actualización estable. El canal beta en Windows sigue compilando `main` con `go install`. Las demás herramientas sin descarga propia en Windows conservan la instrucción manual.

#### Scenario: Migración desde go install
- **DADO** un `axiom.exe` instalado con `go install` en el `GOBIN` del usuario
- **CUANDO** se ejecuta `axiom upgrade` en el canal estable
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

