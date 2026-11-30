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
- [ ] T7 · F0-7, sesión con token:
  - secreto por usuario, código de un solo uso y cookie;
  - `Bearer` para la CLI y los clientes internos;
  - sonda con identidad, rotación del secreto y página de sesión no válida en la interfaz.
- [x] T8 · F0-8: `govulncheck` en la CI y una ejecución local.

  **Ruta:** inline.
  **Cambios:**
  - Nuevo job `Govulncheck` en `ci.yml`, con `govulncheck@v1.1.4` y la versión de Go de `go.mod`.
  - Es informativo: no entra en `Unit Tests`, porque una vulnerabilidad recién publicada en la librería estándar no la provoca la PR que la descubre.
  - `govulncheck` queda instalado en `go\bin`.

  **Evidencia:** `go test ./internal/assets ./internal/update -run 'Workflow|Formatter|ReleaseSecurity|WindowsDistribution|Shard'` correcto.
  **Resultado de la ejecución local, con el Go 1.27.0 del equipo:**
  - 13 vulnerabilidades de la librería estándar alcanzables desde el código: `net/http`, HTTP/2, `crypto/tls`, `crypto/x509`, `net/textproto` y `os`;
  - corregidas entre la 1.27.2 y la 1.27.4;
  - 0 en paquetes importados, y 6 en módulos requeridos pero no llamadas.

  **Pendiente de decidir:** las versiones publicadas se compilan con la versión de `go.mod` (`go 1.25.10`). El job de la PR dirá si esa versión también está afectada. Corregirlo es subir la versión de Go, un cambio aparte.

## Progreso

- 2026-11-30: worktree creado sobre `a8a9020a0`; informe traído en los commits `42088addb` y `008489767`.
- 2026-11-30: T1 hecha. Las fases 1 y 2 se analizan en sesiones aparte, sin implementar hasta cerrar esta.

## Siguiente paso

T7.
