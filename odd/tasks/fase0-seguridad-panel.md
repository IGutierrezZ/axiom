# ODD: Fase 0 de la auditoría de producción: seguridad del panel y herramientas fijadas (fase0-seguridad-panel)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/fase0-seguridad-panel.md`. Espejo Engram: `odd/fase0-seguridad-panel/tasks`.
> Rama: `fix/fase0-seguridad-panel` · worktree `C:\repos\axiom-wt\fase0-seguridad-panel\axiom`.

## Objetivo

Cerrar los fallos explotables del panel local y fijar las versiones de Engram y CodeGraph antes de pilotar Axiom con equipos que trabajan en aplicaciones de producción.

## Problema y porqué

La auditoría de `docs/audits/2026-11-27-auditoria-produccion-multiequipo.md` encontró:

- una API del panel que no autentica a quien llama (B-02);
- rutas construidas con nombres sin validar y un script de PowerShell interpolado (B-03);
- cuerpos sin límite y sin `ReadHeaderTimeout` (M-06);
- Engram y CodeGraph instalados en su última versión sin una huella independiente (B-04, M-04);
- un `git fetch` en cada sondeo del panel (A-01);
- un `os.Chdir` en un servidor concurrente (A-03).

La sección 11 del informe describe cada acción y su comprobación. Todas las acciones las aprobó el usuario el 2026-11-30.

## Decisiones

- **F0-5.** El panel comprueba el remoto al ejecutar `axiom ui`, al cargar la página y al volver a la pestaña o a la PWA, como mucho cada 5 minutos por repositorio (sello del autofetch) y sin interacción. El botón «Comprobar ahora» se salta el intervalo, y un ajuste desactiva la comprobación automática.
- **F0-6.** Cada versión de Axiom fija Engram (versión y SHA-256 por plataforma) y CodeGraph (versión npm e `integrity`) en un manifiesto incrustado en el binario. Subir cualquiera de las dos exige una versión de Axiom. Cuándo actualizar lo decide cada persona.
- **F0-7.** Secreto por usuario, código de un solo uso para abrir el navegador, cookie `HttpOnly` y `SameSite=Strict`, `Authorization: Bearer` para la CLI, y una sonda de `axiom ui` que exige identidad. La guarda de `Host` y `Origin` se mantiene.
- **Informe.** Sale en esta misma PR, porque el repositorio es público y no debe publicarse antes de la corrección. Sus commits se trajeron con `cherry-pick` desde `inc/auditoria-produccion`.

## Alcance autorizado

- Paquetes de Go: `internal/dashboard/` (código, assets y pruebas), `internal/livingdoc/`, `internal/autoskill/`, `internal/cli/` (sync y restore), `cmd/axiom/` (`axiom ui`), `internal/components/engram/`, `internal/components/communitytool/` y `internal/update/upgrade/`.
- CI: `.github/workflows/` (govulncheck).
- Documentación y especificación:
  - documentos de uso afectados en `docs/`;
  - el informe de auditoría;
  - este documento;
  - la spec viva `local-web-dashboard` mediante `axiom archive integrate`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, y no hay configuración de sesión: se hacen comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados, `node --check` de los JS tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI.

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 2000 líneas, la mayor parte en T7. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · F0-1, nombres validados y rutas contenidas:
  - un validador único de un componente de ruta más la comprobación de contención con `filepath.Rel`, que sustituye a `validMarksChange` y `validExplainerChangeName`;
  - aplicarlo en `locateIncrement` y sus llamantes, `GetSpecDetail`, `migrate-cumulative` (`change` y `role`), `autoskill.Manager.Approve`, el rechazo de skills y `RestoreBackup`;
  - archivados por coincidencia exacta, por `AAAA-MM-DD-<nombre>` o por `<nombre>-`, con error si hay varias coincidencias.

  **Ruta:** inline (unidades pequeñas sin decisiones abiertas).
  **Commit:** `5148f4f02`.
  **Evidencia:** `go vet` limpio; `gofmt` limpio; `go test` correcto en:
  - `./internal/pathsafe`;
  - `./internal/livingdoc`;
  - `./internal/dashboard`, con `-run` sobre incrementos, explicador, marcas, puertas, integraciones y listados;
  - `./internal/autoskill`, con `-run Approve|Reject`.

  **Hallazgo:** `RestoreBackup` no componía rutas: resuelve el respaldo por ID entre los listados. El riesgo real era que un ID que empieza por guion se leyera como bandera (`--list`), y ahora se rechaza. El validador acepta nombres con espacios internos o Unicode, más laxo que la expresión regular del explicador; la contención la garantiza `pathsafe`.
- [x] T2 · F0-2, selector de carpetas de Windows:
  - el script pasa a ser una constante y la ruta inicial viaja por la variable de entorno `AXIOM_PICKER_INITIAL`, solo si es una carpeta absoluta que existe;
  - el error al decodificar el JSON deja de ignorarse.

  **Ruta:** inline.
  **Evidencia:**
  - `go vet ./internal/dashboard` limpio en Windows y con `GOOS=linux`;
  - `go test -run TestNativePicker` correcto en las tres pruebas: carpeta inicial filtrada, JSON mal formado con respuesta 400, y script constante con la ruta en el entorno, comillas tipográficas incluidas.

  **Pendiente:** no se ha abierto el diálogo real en el panel.
- [x] T3 · F0-3, límites del servidor:
  - `MaxBytesReader` global de 1 MiB, conservando los límites más estrictos que ya existen;
  - `ReadHeaderTimeout` de 5 s e `IdleTimeout` de 120 s;
  - `frame-ancestors 'self'` en la CSP.

  **Ruta:** inline.
  **Hallazgo:** la CSP general ya llevaba `frame-ancestors 'none'`; solo faltaba en el explicador, que el propio panel enmarca en un iframe con `sandbox=""`, así que lleva `'self'`. Un cuerpo con `Content-Length` mayor de 1 MiB responde 413 sin leerse, y uno sin longitud se corta con `MaxBytesReader`.
  **Evidencia:** `go vet` limpio; `go test ./internal/dashboard -run 'TestRequestBody|TestServerTimeouts|TestSecurity|Explainer|Settings|Integrations|Marks|Gate'` correcto.
  **Pendiente:**
  - comprobar en el navegador que el explicador sigue mostrándose en su iframe;
  - delta de spec viva para RF-WEB-15, que fija la CSP exacta del explicador.
- [x] T4 · F0-4, sync sin `os.Chdir`: la sincronización recibe la raíz del proyecto, extendiendo el punto de entrada común sin crear una variante.

  **Ruta:** delegada. Un escritor acotado (sonnet) para proteger el contexto del padre: la sesión superaba con creces el umbral orientativo.
  **Diseño:**
  - `cli.RunSync` y `app.RunArgs` envuelven a `cli.RunSyncFrom` y `app.RunArgsFrom`, que reciben la carpeta de partida. Vacía, resuelven desde el directorio actual, como la CLI de siempre.
  - `resolveWorkspaceDirFrom` se extrae de `resolveWorkspaceDir`.
  - El panel pasa `s.getRootPath()` y ya no llama a `os.Chdir`.

  **Evidencia del escritor:**
  - `gofmt` y `go vet` limpios en `cli`, `dashboard`, `app` y `cmd/axiom`;
  - `go test ./internal/dashboard -run 'PostUpdateSync|Sync|Update|Ecosystem'` correcto;
  - `go test ./internal/cli -run Sync` correcto;
  - `go test ./internal/app -run 'Sync|RunArgs'` correcto.

  **Comprobación del padre:** repetido `go test ./internal/dashboard -run PostUpdateSync`, correcto. Ya no queda ningún `os.Chdir` de producción en `internal/`. El único que sigue es el directorio neutro de `runUI`, en `cmd/axiom/main.go`, que es legítimo.
- [x] T5 · F0-5, comprobación del remoto:
  - el `GET sync-status` deja de hacer `fetch`;
  - un `POST` hace el `fetch` con el intervalo de 5 min, un único `fetch` compartido y sin interacción;
  - en la interfaz: disparadores al cargar y al activar la ventana, botón «Comprobar ahora» y ajuste para desactivarlo;
  - `axiom ui` dispara la comprobación.

  **Ruta:** delegada (escritor acotado, sonnet), por la misma razón de contexto que T4.
  **Diseño:**
  - `POST /api/workspace/specs/fetch` con `{"force": bool}`, en `specs_fetch.go`.
  - El `fetch` se hace una sola vez a la vez por repositorio (mutex y mapa por git common dir), con 10 s de límite y con `GIT_TERMINAL_PROMPT=0` y `GCM_INTERACTIVE=never`.
  - Usa el sello del autofetch a través de `engine.ReadAutofetchStamp`, `engine.WriteAutofetchStamp` y `engine.AutofetchInterval`, recién exportados.
  - El `GET` añade `last_fetch`, `fetched` y `fetch_error`, sin cambiar los campos que ya tenía.
  - En la interfaz, `core/remotecheck.js` y la fila `#specs-check` (texto, casilla «Auto» y botón «Comprobar ahora»). `sync` sale del sondeo de 60 s.
  - `axiom ui` no necesita cambios: abrir o enfocar la ventana dispara la comprobación.

  **Desviación:** la preferencia «Auto» se guarda en `localStorage` (`axiom.autoRemoteCheck`), por navegador y no en `axiom.yaml`, para no tocar `internal/settings` ni su esquema. El servidor no la comprueba.
  **Evidencia del escritor:**
  - `gofmt` y `go vet` limpios;
  - `go test ./internal/dashboard -run 'SpecsFetch|SpecsSync|RemoteCheck|Sync|Overview|Assets|Settings|…'` correcto;
  - `go test ./internal/branch/engine -run Autofetch` correcto;
  - `node --check` de los tres JS tocados.

  **Comprobación del padre:** repetido `go test ./internal/dashboard -run 'SpecsFetch|RemoteCheck'`, correcto.
  **Pendiente:** probarlo en el navegador y contra un remoto real.
- [x] T6 · F0-6, manifiesto de herramientas:
  - Engram: versión y SHA-256 por plataforma;
  - CodeGraph: versión e `integrity`, con `npm pack` y verificación de la huella; comprobar si necesita los scripts de instalación;
  - avisos de actualización comparados con la versión fijada.

  **Ruta:** delegada (escritor acotado, sonnet), por el contexto del padre.
  **Versiones fijadas** en `internal/components/toolpins`:
  - Engram 3.7.2, la instalada y última publicada, con los seis SHA-256 de su `checksums.txt`.
  - CodeGraph 1.6.2, la instalada. La última publicada es la 1.6.7: subirla es una PR del manifiesto.

  **Engram:** `DownloadPinnedBinary` sustituye a `DownloadLatestBinary`. Solo compara con el manifiesto y falla cerrado. Se borran `fetchLatestEngramVersion*` y la búsqueda de releases de `internal/update`, que se quedaban sin llamantes. El aviso de actualización compara con la versión fijada y sin red. Beta y Homebrew no cambian.
  **CodeGraph:**
  - `npm pack` (con pnpm, descarga del registro), comprobación de la huella sha512 e instalación del fichero comprobado con `--ignore-scripts`. Sin scripts: el paquete principal no tiene scripts y sus seis `optionalDependencies` tampoco.
  - Esas dependencias, que llevan el binario de cada plataforma, van fijadas a la versión exacta 1.6.2 por el propio paquete. npm no permite republicar una versión, pero no se comparan con una huella nuestra.

  **Evidencia del escritor:**
  - `gofmt` y `go vet` limpios en los paquetes tocados;
  - `go test` localizado correcto en `engram`, `communitytool`, `toolpins`, `update/...`, `cli`, `installcmd` e `integrations -run Imports`;
  - `deadcode`: sin funciones nuevas inalcanzables.

  **Comprobación del padre:** repetido `go test ./internal/components/engram ./internal/components/toolpins`, correcto, y comprobadas con `npm view` las `optionalDependencies` exactas.
  **Pendiente:**
  - instalar de verdad CodeGraph con `npm pack`, lo que no se puede hacer aquí;
  - en macOS, `brew upgrade` instala la última versión del tap, no la fijada.
  - `UpsertCodexMCPServerBlock` ya es alcanzable: la base de `deadcode` se puede ajustar con `--update`.
- [x] T7 · F0-7, sesión con token:
  - secreto por usuario, código de un solo uso y cookie `HttpOnly` firmada con HMAC (30 días);
  - API con denegación por defecto y dos excepciones públicas (`/api/health` y el reto de identidad);
  - sonda de `axiom ui` por reto-respuesta atado al puerto, rotación con `--rotate-secret` y página superpuesta de sesión no válida en la interfaz.

  **Ruta:** delegada (escritor acotado, sonnet) más dos revisiones de seguridad independientes de solo lectura.
  **Commits:**
  - `6941d801d`: secreto, código de un solo uso, cookie HMAC, API con denegación por defecto y rotación.
  - `9639d6724` (revisión 1, CRÍTICO): la sonda de la CLI enviaba el secreto como `Bearer` a lo que escuchase en el puerto. Pasa a reto-respuesta (`GET /api/session/challenge`) atado al puerto, los códigos se generan en local atados al puerto, ningún cliente de Axiom envía `Authorization`, la denegación por defecto normaliza con `path.Clean` y en Unix se comprueban propietario y permisos.
  - `b0be7d4bf` (revisión 2, ALTO): el código de un solo uso viajaba en los argumentos del navegador y se podía leer por `/proc`. Se abre una página puente `ui-open.html` (0600); el servidor ya no regenera el secreto y responde 503 si falta.

  **Riesgos residuales** (documentados en `docs/usage.md`):
  - la cookie se envía a cualquier puerto de `127.0.0.1` (mitigación: `axiom ui --rotate-secret`; un canal por usuario queda para la fase 1);
  - en Windows no se comprueban la ACL ni el propietario;
  - un programa malicioso con el mismo usuario.

  **Comprobación del padre:** `go test ./internal/dashboard -run 'OpenBridge|Challenge|Secret|Probe|Code'` correcto.
  **Pendiente:** el flujo real en navegador y PWA (página puente `file://`, `/auth`, cookie y panel), al menos en Windows.
- [x] T8 · F0-8: `govulncheck` en la CI y una ejecución local.

  **Ruta:** inline.
  **Cambios:**
  - Nuevo job `Govulncheck` en `ci.yml`, con `govulncheck@v1.10.0` (la v1.1.4 entra en pánico con Go 1.27 en Linux por su `x/tools` antiguo) y la versión de Go de `go.mod`.
  - Es informativo: no entra en `Unit Tests`, porque una vulnerabilidad recién publicada en la librería estándar no la provoca la PR que la descubre.
  - `govulncheck` queda instalado en `go\bin`.

  **Evidencia:** `go test ./internal/assets ./internal/update -run 'Workflow|Formatter|ReleaseSecurity|WindowsDistribution|Shard'` correcto.
  **Resultado de la ejecución local, con el Go 1.27.0 del equipo:**
  - 13 vulnerabilidades de la librería estándar alcanzables desde el código: `net/http`, HTTP/2, `crypto/tls`, `crypto/x509`, `net/textproto` y `os`;
  - corregidas entre la 1.27.2 y la 1.27.4;
  - 0 en paquetes importados, y 6 en módulos requeridos pero no llamadas.

  **Resuelto en T9:** las versiones publicadas se compilaban con la versión de `go.mod` (`go 1.25.10`); el usuario decidió subir a la última versión estable.
- [x] T9 · Go 1.27.4, la última versión estable según `go.dev/dl`, aprobada por el usuario el 2026-12-01.
  - **Cambio:** directiva `go 1.27.4` en `go.mod`, de modo que `setup-go` la lee en la CI y en la release, y `go install` la exige o la descarga con `GOTOOLCHAIN=auto`.
  - **Textos:** «Go 1.25.10+» pasa a «Go 1.27.4+» en `docs/platforms.md`, `docs/quickstart.md`, `docs/release-signing.md`, `scripts/install.ps1`, `scripts/install.sh`, `internal/update/instructions.go`, `internal/update/upgrade/strategy.go` y sus pruebas.
  - **Ruta:** inline.
  - **Evidencia:**
    - `go mod tidy` sin cambios en `go.sum`;
    - `go vet ./...` limpio;
    - `govulncheck ./...`: 0 vulnerabilidades alcanzables y 4 en módulos requeridos que no se llaman;
    - `go test -run` correcto en `./internal/update/...`, `./internal/assets` y `./internal/releaseprovenance`;
    - `scripts/pre-pr-check.sh` en verde, con `deadcode` v0.49.0, que funciona con Go 1.27.
  - **Sistema:** el Go del sistema se actualizó después a 1.27.4 con `winget upgrade --id GoLang.Go -e`, a petición del usuario.
- [x] T10 · CodeGraph fijado en 1.6.7, la última publicada. Engram 3.7.2 sigue siendo la última y no cambia. Lo pidió el usuario el 2026-12-01.
  - **Huella:** `integrity` tomada de `npm view @colbymchenry/codegraph@1.6.7 dist.integrity`.
  - **Scripts de instalación:** el paquete principal no tiene scripts; las `optionalDependencies` siguen fijadas a la versión exacta 1.6.7 y la de `win32-x64` tampoco tiene scripts ni dependencias.
  - **Evidencia:** `go test ./internal/components/toolpins ./internal/components/communitytool` correcto.
  - **Instalado y verificado en T11.**
- [x] T11 · CodeGraph sube a la versión fijada (commit `294d1157e`). Al usarlo de verdad apareció un hueco de T6: un CodeGraph ya instalado y configurado nunca subía a la versión fijada, porque `InstallWithHome` lo daba por bueno y `axiom upgrade` no lo conocía.
  - **Ruta:** delegada (escritor acotado, sonnet).
  - **Corrección:**
    - `InstallWithHome` instala la versión fijada cuando la instalada es más antigua; nunca baja de versión.
    - `codegraph` entra en `update.Tools` con `PinnedVersion` y una estrategia `community-tool` que reutiliza `communitytool.Install`.
  - **Evidencia del escritor:**
    - `go test ./internal/components/communitytool` y `./internal/update` correctos;
    - `-run` en `update/...`, `app` y `cli` correcto;
    - `pre-pr-check.sh` en verde.
    - Además, `TestNoUpdatesPath` fallaba ya en la base por simular Engram 0.3.2 frente a la versión fijada; se corrige.

## Verificación en local (2026-12-01)

- **Go del sistema:** 1.27.4, con `winget`.
- **Axiom de la rama:** `go install ./cmd/axiom` dio `v3.9.1-0.20261201002120-294d1157e689`. El panel anterior se detuvo y se relanzó con `axiom ui --detach`.
- **Panel, sin credenciales con `curl`:**
  - `/api/health` 200, `/` 200 y `/api/session/challenge` 200;
  - `/api/increments` 401 con `session_required`;
  - `POST /api/projects/init` 401;
  - `/auth` con un código falso, 401.
- **Panel, con `axiom ui`:** reconoce el panel como propio («ya activo»).
- **Navegador integrado sin sesión:** muestra la superposición «Sesión no válida».
- **CodeGraph:**
  - `axiom upgrade --dry-run codegraph` propone 1.6.2 → 1.6.7;
  - `axiom upgrade codegraph`: `[ok] codegraph 1.6.2 → 1.6.7`, por el camino `npm pack`, comprobación de la huella e instalación con `--ignore-scripts`;
  - `codegraph --version` da 1.6.7.
- **Engram:** 3.7.2, ya la última; sin cambios.
- **Sincronización:** `axiom sync --agent claude-code` correcto, con el checkout principal limpio después.
- **`axiom doctor`:** 13 correctos y 1 aviso, ya presente antes (`project:skills`: referencias que faltan en `axiom-branch-pr`).
- **Pendiente:**
  - que el usuario confirme en su navegador la entrada por la página puente;
  - abrir la PR.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Subcomando axiom ui y Control del Servidor (RF-WEB-08)

El comando `axiom ui` DEBE iniciar el servidor HTTP en el puerto indicado por `--port` (por defecto `8080`). Si el puerto especificado o por defecto ya está ocupado, el comando DEBE buscar de forma incremental el siguiente puerto libre disponible e informar en consola. Salvo que se indique `--no-browser`, el comando DEBE lanzar automáticamente el navegador predeterminado del sistema operativo con una sesión válida, sin que el código de un solo uso viaje en los argumentos del navegador. Además, DEBE escuchar señales de interrupción (`SIGINT` / `SIGTERM`) para realizar un cierre ordenado (*graceful shutdown*).

Si ya hay un servidor en el puerto, `axiom ui` NO DEBE reutilizarlo por responder a una sonda de vida: DEBE comprobar su identidad con el reto de la sesión del panel, sin enviarle nunca el secreto, y solo abre la ventana cuando el servidor demuestra que comparte el secreto del usuario. Si lo ocupa otra aplicación, o un dashboard que no acepta la sesión del usuario, DEBE fallar con un error que sugiere `--port` y no abrir el navegador.

#### Scenario: Inicio del servidor en puerto por defecto con apertura de navegador
- **DADO** el comando `axiom ui` ejecutado sin parámetros
- **CUANDO** el puerto 8080 está libre
- **ENTONCES** el servidor se inicia en `http://127.0.0.1:8080`
- **Y** se envía la orden de abrir el navegador, y la URL con el código no figura en los argumentos de ningún proceso
- **Y** se muestra en consola el mensaje de inicio y la instrucción para detener con `Ctrl+C`

#### Scenario: Detección y fallback ante puerto ocupado
- **DADO** que el puerto 8080 está en uso por otro proceso
- **CUANDO** el usuario ejecuta `axiom ui`
- **ENTONCES** el sistema detecta la ocupación y se vincula al siguiente puerto libre (ej. `8081`)
- **Y** notifica en consola el puerto final utilizado

#### Scenario: Ejecución en modo headless con --no-browser
- **DADO** el comando ejecutado con la bandera `axiom ui --no-browser`
- **CUANDO** el servidor arranca
- **ENTONCES** el servidor HTTP queda a la escucha normalmente pero NO se invoca el navegador del sistema

#### Scenario: Un servidor ajeno en el puerto no recibe el secreto
- **DADO** un proceso que no es un dashboard de Axiom y atiende el puerto
- **CUANDO** el usuario ejecuta `axiom ui`
- **ENTONCES** el comando no envía ninguna credencial a ese proceso
- **Y** falla con un error que sugiere `--port` y no abre el navegador

### Requirement: Endpoint de Solo Lectura que Sirve Únicamente `resumen-spec.html` y `resumen-design.html` (RF-WEB-15)

El dashboard DEBE exponer un endpoint de solo lectura (método GET) que sirva el contenido de `resumen-spec.html` o de `resumen-design.html` de un cambio, y ningún otro fichero. El nombre del fichero DEBE validarse contra una lista blanca de exactamente esos dos nombres. El nombre del cambio DEBE rechazarse (error de cliente) cuando contenga `..`, un separador de ruta (`/` o `\`), su forma codificada (por ejemplo `%2e%2e`, `%2f`, `%5c`) o un byte nulo, sin llegar a leer del disco. Un fichero fuera de la lista blanca DEBE rechazarse sin leer del disco. Si el cambio no existe o el fichero no existe, la respuesta DEBE ser 404. Un método distinto de GET DEBE rechazarse.

La respuesta correcta DEBE llevar, fijadas por el propio endpoint:

- `Content-Type: text/html; charset=utf-8`;
- `Content-Security-Policy: default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'`, con ese valor exacto, porque el propio panel enmarca el explicador en un `iframe` del mismo origen;
- `X-Content-Type-Options: nosniff`.

El endpoint NO DEBE modificar ningún fichero ni estado, y NO DEBE ampliar la lista de ficheros servibles.

#### Scenario: Sirve `resumen-spec.html` con las cabeceras de seguridad

- **DADO** un cambio con `resumen-spec.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 200 con el contenido del fichero
- **Y** `Content-Security-Policy` vale exactamente `default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'`
- **Y** `X-Content-Type-Options` vale `nosniff`
- **Y** `Content-Type` es `text/html; charset=utf-8`

#### Scenario: Sirve `resumen-design.html`

- **DADO** un cambio con `resumen-design.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 200 con el contenido del fichero y las mismas cabeceras

#### Scenario: Cualquier otro fichero se rechaza

- **DADO** un cambio con `spec.md`, `kickoff.yaml` y `proposal.md`
- **CUANDO** se pide al endpoint `spec.md`, `kickoff.yaml`, `proposal.md` o `resumen-tasks.html`
- **ENTONCES** todas las peticiones se rechazan con un error de cliente
- **Y** ninguna devuelve contenido del fichero

#### Scenario: Nombre de cambio con `..` o separadores

- **DADO** un directorio hermano fuera de `openspec/changes/` con un `resumen-spec.html`
- **CUANDO** se pide con el cambio `..`, `../x`, `x/..`, `%2e%2e`, `a%2fb` o `a\b`
- **ENTONCES** todas se rechazan con un error de cliente
- **Y** no se devuelve el contenido de ningún fichero fuera de la carpeta del cambio

#### Scenario: Fichero ausente

- **DADO** un cambio sin `resumen-design.html`
- **CUANDO** se pide ese fichero al endpoint
- **ENTONCES** la respuesta es 404

#### Scenario: Cambio inexistente

- **DADO** un nombre de cambio válido sin carpeta
- **CUANDO** se pide `resumen-spec.html`
- **ENTONCES** la respuesta es 404

#### Scenario: Método distinto de GET

- **DADO** el endpoint
- **CUANDO** se envía POST, PUT o DELETE
- **ENTONCES** la petición se rechaza
- **Y** no se modifica ningún fichero

## ADDED Requirements

### Requirement: Sesión del Panel con Secreto por Usuario, Código de Un Solo Uso y Cookie Firmada (RF-WEB-46)

El servidor DEBE exigir una credencial en toda la API, porque el bucle local lo comparten todos los procesos y usuarios de la máquina. La credencial es un secreto por usuario (fichero `panel-secret`, permisos 0600, en el directorio de estado de Axiom) que solo conoce la CLI, y una cookie `axiom_session` firmada con HMAC-SHA256 con ese secreto, `HttpOnly`, `SameSite=Strict` y con vigencia de 30 días. El navegador DEBE recibir la cookie al canjear en `GET /auth` un código de un solo uso, que la CLI genera localmente, queda atado al puerto y caduca a los 60 s; el código se entrega en una página puente `ui-open.html` (permisos 0600) y nunca en los argumentos del proceso del navegador. Un código ya canjeado, caducado o de otro puerto DEBE rechazarse. Si el secreto no se puede cargar, el servidor NO DEBE regenerarlo y DEBE responder `503`. En Unix, DEBE rechazarse un secreto o un directorio de otro usuario o con permisos abiertos. Ningún cliente de Axiom DEBE enviar `Authorization` ni el secreto por la red.

#### Scenario: El código se canjea una sola vez por la cookie
- **DADO** un código vigente generado para el puerto del servidor
- **CUANDO** el navegador pide `/auth` con ese código
- **ENTONCES** la respuesta establece `axiom_session` con `HttpOnly`, `SameSite=Strict` y 30 días de vigencia
- **Y** un segundo canje del mismo código se rechaza

#### Scenario: Un código caducado o de otro puerto se rechaza
- **DADO** un código con más de 60 s, o generado para otro puerto
- **CUANDO** se pide `/auth` con él
- **ENTONCES** la respuesta es un rechazo y no se establece ninguna cookie

#### Scenario: El código no viaja en los argumentos del navegador
- **DADO** el comando `axiom ui` con apertura de navegador
- **CUANDO** se abre la ventana
- **ENTONCES** el navegador recibe la ruta de la página puente `ui-open.html` y no la URL con el código
- **Y** la página puente tiene permisos 0600

#### Scenario: Sin secreto el servidor no lo regenera
- **DADO** un servidor en marcha cuyo fichero `panel-secret` ya no existe
- **CUANDO** llega una petición a la API
- **ENTONCES** la respuesta es `503` y el servidor no crea un secreto nuevo

### Requirement: La API Niega por Defecto Salvo `GET /api/health` y el Reto de Identidad (RF-WEB-47)

Toda ruta bajo `/api` DEBE exigir sesión válida (cookie firmada), con la ruta ya normalizada con `path.Clean`, salvo exactamente dos excepciones públicas por `GET`: `/api/health` y `/api/session/challenge`. Los recursos estáticos y `/auth` son públicos. Una petición sin sesión válida DEBE responder `401` con el código `session_required` y un mensaje en castellano, y la interfaz DEBE mostrar entonces una página superpuesta que indica que hay que abrir el panel con `axiom ui`. Una ruta nueva bajo `/api` NO DEBE quedar pública por omisión.

#### Scenario: Una ruta de la API sin sesión responde 401
- **DADO** una petición a `/api/workspace` sin cookie de sesión
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `401` con el código `session_required`

#### Scenario: Una ruta con segmentos sin normalizar no esquiva la guarda
- **DADO** una petición a `/api/./health/../workspace` sin cookie
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `401`

#### Scenario: Las dos excepciones públicas
- **DADO** una petición `GET` sin cookie a `/api/health` o a `/api/session/challenge`
- **CUANDO** el servidor la atiende
- **ENTONCES** no se exige sesión

#### Scenario: La interfaz avisa de la sesión no válida
- **DADO** el panel abierto con una cookie caducada
- **CUANDO** una llamada a la API responde `401`
- **ENTONCES** la interfaz muestra una página superpuesta que pide abrir el panel con `axiom ui`

### Requirement: Sonda de Identidad por Reto sin Enviar el Secreto y Rotación con `--rotate-secret` (RF-WEB-48)

Para decidir si un servidor ya en marcha es un dashboard propio, `axiom ui` DEBE plantearle `GET /api/session/challenge?nonce=<aleatorio>` y verificar que la respuesta demuestra que el servidor conoce el secreto del usuario, atada al puerto, sin enviar nunca el secreto ni `Authorization` a quien escucha. `axiom ui --rotate-secret` DEBE regenerar el secreto antes de arrancar, invalidar todas las sesiones abiertas y seguir arrancando con una sesión nueva; el servidor ya en marcha DEBE reconocer la rotación sin reiniciarse.

#### Scenario: La sonda no entrega el secreto a un servidor ajeno
- **DADO** un servidor que atiende el puerto y no conoce el secreto
- **CUANDO** `axiom ui` le plantea el reto
- **ENTONCES** la respuesta no demuestra identidad y `axiom ui` no abre la ventana
- **Y** el servidor no ha recibido el secreto

#### Scenario: Un servidor propio demuestra su identidad
- **DADO** un dashboard propio del mismo usuario en el puerto
- **CUANDO** `axiom ui` le plantea el reto
- **ENTONCES** la respuesta lo identifica y `axiom ui` solo abre la ventana con una sesión nueva

#### Scenario: Rotar el secreto invalida las sesiones
- **DADO** un navegador con una cookie válida
- **CUANDO** se ejecuta `axiom ui --rotate-secret`
- **ENTONCES** la cookie anterior deja de ser válida y el panel responde `401` hasta abrir una sesión nueva

### Requirement: Comprobación del Remoto al Activar el Panel, con Intervalo, Una Sola Ejecución y Sin Interacción (RF-WEB-49)

El estado de sincronización de las specs (`GET` de `sync-status`) NO DEBE ejecutar `git fetch`. El `fetch` DEBE hacerse solo con `POST /api/workspace/specs/fetch` (cuerpo `{"force": bool}`), que lo ejecuta como mucho cada 5 minutos por repositorio, compartiendo el sello del autofetch, salvo con `force`; una sola vez a la vez por repositorio (peticiones concurrentes comparten el resultado), con 10 s de límite y sin interacción (`GIT_TERMINAL_PROMPT=0` y `GCM_INTERACTIVE=never`). La interfaz DEBE disparar la comprobación al cargar la página y al volver a la pestaña o a la PWA, ofrecer el botón «Comprobar ahora», que se salta el intervalo, y una preferencia «Auto» que desactiva la comprobación automática; el sondeo periódico de 60 s NO DEBE incluir `sync`.

#### Scenario: Leer el estado no hace fetch
- **DADO** un repositorio con remoto
- **CUANDO** se pide el estado de sincronización de las specs
- **ENTONCES** no se ejecuta ningún `git fetch`

#### Scenario: El intervalo de 5 minutos se comparte
- **DADO** una comprobación hecha hace menos de 5 minutos
- **CUANDO** se envía `POST /api/workspace/specs/fetch` sin `force`
- **ENTONCES** no se ejecuta otro `fetch` y la respuesta indica la fecha de la última comprobación

#### Scenario: «Comprobar ahora» se salta el intervalo
- **DADO** una comprobación hecha hace menos de 5 minutos
- **CUANDO** se envía el `POST` con `{"force": true}`
- **ENTONCES** se ejecuta el `fetch`

#### Scenario: Peticiones concurrentes hacen un solo fetch
- **DADO** dos peticiones simultáneas al mismo repositorio
- **CUANDO** el servidor las atiende
- **ENTONCES** se ejecuta un único `fetch` y ambas reciben su resultado

#### Scenario: El fetch no pide credenciales
- **DADO** un remoto que exigiría credenciales interactivas
- **CUANDO** se ejecuta la comprobación
- **ENTONCES** el `fetch` falla sin bloquearse y el error se devuelve en `fetch_error`

### Requirement: Límites de Petición y Tiempos de Espera del Servidor (RF-WEB-50)

El servidor DEBE limitar el cuerpo de toda petición a 1 MiB, conservando los límites más estrictos que ya existan en cada ruta: una petición con `Content-Length` mayor DEBE responder `413` sin leerse, y una sin longitud DEBE cortarse al leer más de 1 MiB. El servidor DEBE fijar `ReadHeaderTimeout` de 5 s e `IdleTimeout` de 120 s.

#### Scenario: Un cuerpo declarado mayor de 1 MiB responde 413
- **DADO** una petición `POST` con `Content-Length` mayor de 1 MiB
- **CUANDO** el servidor la atiende
- **ENTONCES** la respuesta es `413` y no se lee el cuerpo

#### Scenario: Un cuerpo sin longitud se corta
- **DADO** una petición sin `Content-Length` con más de 1 MiB de cuerpo
- **CUANDO** el servidor lo lee
- **ENTONCES** la lectura falla y la petición se rechaza

#### Scenario: Los tiempos de espera del servidor están fijados
- **DADO** un servidor creado por el panel
- **CUANDO** se inspecciona su configuración
- **ENTONCES** `ReadHeaderTimeout` vale 5 s e `IdleTimeout` 120 s

### Requirement: Nombres de Cambio, Rol y Copia Validados como un Único Componente de Ruta (RF-WEB-51)

Todo nombre recibido del cliente que el servidor use para componer una ruta (cambio, rol, identificador de skill o de copia de seguridad) DEBE validarse como un único componente de ruta: no vacío, sin separadores, sin `..`, sin bytes nulos y sin empezar por guion, y la ruta resultante DEBE comprobarse contenida en su raíz. Un nombre no válido DEBE responder `400` sin leer ni escribir en disco. La búsqueda de un cambio archivado DEBE hacerse por coincidencia exacta, por `AAAA-MM-DD-<nombre>` o por `<nombre>-` y NO DEBE usar coincidencia por subcadena; si varias carpetas coinciden, DEBE devolver un error de ambigüedad en lugar de elegir una.

#### Scenario: Un nombre con separadores o `..` se rechaza
- **DADO** un cambio con nombre `../otro` o `a/b`
- **CUANDO** se pide su detalle o se ejecuta una acción sobre él
- **ENTONCES** la respuesta es `400` y no se accede al disco

#### Scenario: Un identificador que empieza por guion no es una bandera
- **DADO** un identificador de copia `--list`
- **CUANDO** se pide restaurarla
- **ENTONCES** se rechaza como nombre no válido

#### Scenario: Un archivado se localiza sin subcadena
- **DADO** una carpeta archivada `2026-01-01-abc-extra` y una petición del nombre `abc`
- **CUANDO** se busca el cambio archivado
- **ENTONCES** `abc` solo coincide con `abc`, `AAAA-MM-DD-abc` o `abc-…`, no con `abc` como subcadena de otro nombre

#### Scenario: Varias coincidencias son ambiguas
- **DADO** dos carpetas archivadas que coinciden con el mismo nombre
- **CUANDO** se busca el cambio
- **ENTONCES** se devuelve un error de ambigüedad y no se elige ninguna
```

## Progreso

- 2026-11-30: worktree creado sobre `a8a9020a0`; informe traído en los commits `42088addb` y `008489767`.
- 2026-11-30: T1 hecha. Las fases 1 y 2 se analizan en sesiones aparte, sin implementar hasta cerrar esta.
- 2026-12-01: T2 a T8 hechas (selector de Windows, límites del servidor, sync sin `os.Chdir`, comprobación del remoto, manifiesto de herramientas, sesión con token y `govulncheck`). Falta la verificación en navegador.
- 2026-12-01: T9, Go 1.27.4 en `go.mod`; `govulncheck` sin vulnerabilidades alcanzables.

## Siguiente paso

Verificación en navegador y PR.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-46
    capability: local-web-dashboard
    requirement: Sesión del Panel con Secreto por Usuario, Código de Un Solo Uso y Cookie Firmada (RF-WEB-46)
  - provisional: prov:WEB:2
    definitive: RF-WEB-47
    capability: local-web-dashboard
    requirement: La API Niega por Defecto Salvo `GET /api/health` y el Reto de Identidad (RF-WEB-47)
  - provisional: prov:WEB:3
    definitive: RF-WEB-48
    capability: local-web-dashboard
    requirement: Sonda de Identidad por Reto sin Enviar el Secreto y Rotación con `--rotate-secret` (RF-WEB-48)
  - provisional: prov:WEB:4
    definitive: RF-WEB-49
    capability: local-web-dashboard
    requirement: Comprobación del Remoto al Activar el Panel, con Intervalo, Una Sola Ejecución y Sin Interacción (RF-WEB-49)
  - provisional: prov:WEB:5
    definitive: RF-WEB-50
    capability: local-web-dashboard
    requirement: Límites de Petición y Tiempos de Espera del Servidor (RF-WEB-50)
  - provisional: prov:WEB:6
    definitive: RF-WEB-51
    capability: local-web-dashboard
    requirement: Nombres de Cambio, Rol y Copia Validados como un Único Componente de Ruta (RF-WEB-51)
```
