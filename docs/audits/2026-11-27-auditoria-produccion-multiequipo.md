# Auditoría de preparación para producción multiequipo

- **Fecha:** 2026-11-27
- **Base auditada:** `main` en `657983d20`
- **Pregunta:** ¿puede Axiom empezar a usarse con aplicaciones de producción en varios equipos de una empresa?
- **Dimensiones:** funcionalidad, mantenibilidad y código limpio, seguridad, escalabilidad en el tiempo y preparación operativa.
- **Método:** análisis estático con seis revisiones independientes en paralelo. Cada hallazgo crítico se comprobó después contra el código.
- **Uso del informe:** el plan de la sección 9 se ejecuta fase a fase, y cada acción se valora antes de implementarla. Los identificadores (`B-01`, `A-02`…) enlazan hallazgos, plan y documentos de trabajo de cada fase.
- **Publicación:** el informe describe fallos de seguridad aún sin corregir y el repositorio es público. Se sube al remoto junto con la corrección de la fase 0, o después, nunca antes.

## 1. Veredicto

Axiom está bien construido y cubre casi todo lo que promete. Hoy es apto para un **piloto controlado en Linux y macOS con equipos voluntarios**. No es apto para un **despliegue corporativo general**, sobre todo en Windows y en máquinas compartidas.

## 2. Notas por dimensión

| Dimensión | Nota | Resumen |
|---|---|---|
| Funcionalidad | 4/5 | Objetivos O1–O6 cubiertos: SDD con puertas, publicación, archivo e ISO; ODD; multirrol; Azure DevOps; hub y PWA. Falla la distribución en Windows y falta un e2e del flujo completo. |
| Mantenibilidad | 3/5 | Disciplina alta (guardas mecánicas, `gofmt` y `go vet` limpios, 0,75 líneas de prueba por línea de código), pero con ficheros muy grandes y mucho estado global. |
| Seguridad | 3/5 | Muy buena frente al navegador y en la firma de versiones; débil frente a procesos y usuarios locales y en la instalación de herramientas de terceros. |
| Escalabilidad | 3/5 | Datos en disco bien diseñados; el panel no tiene caché y su coste crece con los años de uso. |
| Preparación para producción | 2/5 | Sin binario de Windows, sin control central y con el gobierno en una sola persona. |

## 3. Bloqueantes

### B-01. Windows no tiene binario distribuible

- [`.goreleaser.yaml`](../../.goreleaser.yaml#L16) solo publica `linux` y `darwin`.
- [`scripts/install.ps1`](../../scripts/install.ps1#L53) mantiene en suspenso la distribución de Windows hasta tener firma Authenticode.
- En Windows, instalar y actualizar exige Go en cada puesto (`go install`). El `.exe` resultante no está firmado y el EDR corporativo lo borra.

### B-02. La API del panel no autentica a quien llama

- El panel escucha en `127.0.0.1:47700` y filtra por las cabeceras `Host` y `Origin`. Eso lo protege del navegador (CSRF y DNS rebinding), pero no de otros procesos ni de otros usuarios de la misma máquina (VDI, Terminal Server), que comparten la interfaz de bucle local.
- Sin token, cualquiera de ellos puede registrar puertas de revisión, lanzar `update` o `restart`, restaurar respaldos, guardar el PAT de Azure DevOps o inicializar proyectos en rutas arbitrarias.
- `axiom ui` toma por propio cualquier panel que responda `axiom-dashboard` en el puerto ([`ProbeAxiom`](../../internal/dashboard/health.go#L51)): en una máquina compartida abre el panel de otra persona.

### B-03. Lectura fuera del repositorio e inyección de órdenes

Son explotables a través de B-02:

- **Path traversal en lectura.** El nombre del cambio o del dominio se une a la ruta sin validar en [`locateIncrement`](../../internal/dashboard/service_listing.go#L55) y en [`GetSpecDetail`](../../internal/livingdoc/service.go#L134). En Windows basta la barra invertida codificada (`%5C`) en la ruta de la URL; en parámetros de consulta y cuerpos JSON, `../`. El alcance se limita a ficheros con los nombres que usa Axiom (`spec.md`, `proposal.md`, `tasks.md`…) y a saber si existe un directorio. Además, `locateIncrement` busca archivados con `strings.Contains`, de modo que `inc-1` puede devolver `inc-10`.
- **Escritura acotada.** `migrate-cumulative` une el campo `role` sin validar a `tasks.<role>.md` y a `changes/cumulative-<role>`, donde crea carpetas y escribe un fichero de tareas.
- **Sin comprobar todavía**, de la misma clase: `autoskill.Manager.Approve` (nombre de skill solo recortado), `handleSkillsReject` y `RestoreBackup` (nombre del respaldo).
- **Inyección en PowerShell.** El selector de carpetas de Windows ([`fs_native_windows.go`](../../internal/dashboard/fs_native_windows.go#L15)) interpola la ruta en el script y solo duplica la comilla `'`. PowerShell trata también las comillas tipográficas (U+2018 a U+201B) como comilla simple, así que una ruta preparada ejecuta código con los permisos del usuario.

### B-04. Engram se verifica con un checksum del mismo origen

- [`download.go`](../../internal/components/engram/download.go#L160) descarga el archivo y `checksums.txt` del mismo release de GitHub y compara el SHA-256. No hay firma ni digest fijado.
- Quien comprometa ese repositorio ejecuta código en cada sesión de cada agente de cada desarrollador, porque Engram corre como servidor MCP y como hooks.

### B-05. Sin política de organización ni versión mínima

- No se puede fijar de forma central una versión mínima o exacta, un canal o una lista de MCP y agentes permitidos, ni desactivar la auto-actualización. `AXIOM_NO_SELF_UPDATE` es solo por usuario.
- `axiom.yaml` no declara versión de esquema ni versión mínima de Axiom: un equipo con versiones mezcladas acaba en estados incoherentes. `kickoff.yaml` y `gates.yaml`, en cambio, tienen esquema v1 y fallan cerrado.

### B-06. Gobierno del proyecto

- En la práctica lo mantiene una sola persona, sin SLA.
- No existen `SECURITY.md`, `CONTRIBUTING.md` ni `CODEOWNERS`.
- Todo depende de una cuenta personal de GitHub, sin espejo ni instalación sin conexión.
- Riesgo legal de marca y licencia: [`TRADEMARKS.md`](../../TRADEMARKS.md) reconoce Gentle AI™ y Engram™ como marcas de un tercero, y `LICENSE` (MIT) lleva el copyright de Gentleman Programming. No hay `NOTICE`, SBOM ni procedencia SLSA.

## 4. Riesgos altos

### A-01. El sondeo del panel no escala

- [`shell.js`](../../internal/dashboard/assets/js/shell.js#L207) refresca cada 60 s, y en cada pestaña abierta, las fuentes `increments`, `doctor`, `sync` e `inbox`.
- Cada ronda relee todos los cambios archivados (unos 8 `stat` más lecturas por cada uno) y todos los documentos ODD, lanza unos 6 procesos `git` por worktree, evalúa los pendientes de archivar y ejecuta el doctor completo.
- [`GetSpecsSyncStatus`](../../internal/dashboard/service.go#L1660) ejecuta `git fetch` contra el remoto en cada sondeo, lo que contradice la regla del propio producto de que el `fetch` lo decide la persona.
- No hay caché ni agrupación de peticiones simultáneas: el coste crece con los archivados, los documentos ODD, los worktrees y el número de pestañas.

### A-02. El registro del hub puede perder datos

- [`hub/manager.go`](../../internal/hub/manager.go#L22) solo usa un `sync.RWMutex` dentro del proceso: la CLI y el panel pueden pisarse las escrituras de `workspaces.json`.
- Escribe con permisos `0644`, en Windows hace `Remove` y después `Rename` (una ventana sin fichero) y no valida la versión al cargar.

### A-03. `os.Chdir` en un servidor concurrente

- [`RunSync`](../../internal/dashboard/service.go#L1322) cambia el directorio de trabajo de todo el proceso mientras el servidor atiende otras peticiones. [`update_job.go`](../../internal/dashboard/update_job.go#L345) ya lo anota como seguimiento pendiente.

## 5. Riesgos medios

| ID | Hallazgo |
|---|---|
| M-01 | `openspec/INDEX.md` está versionado con la marca «Última Sincronización» y se escribe sin atomicidad: genera conflictos de merge entre ramas. |
| M-02 | Sospecha sin comprobar: dos ramas que integren a la vez podrían asignar el mismo identificador de requisito, y no hay validación de unicidad en CI. |
| M-03 | Las reglas deny de Claude ([`permissions/inject.go`](../../internal/components/permissions/inject.go#L40)) tienen huecos: `Read(.env)` es relativo, no cubren `~/.azure`, `~/.kube`, `~/.npmrc`, `~/.netrc`, `~/.docker` ni `~/.gnupg`, y Bash las elude. |
| M-04 | CodeGraph se instala con `npm install -g @colbymchenry/codegraph@latest` sin `--ignore-scripts` ([`communitytool/tool.go`](../../internal/components/communitytool/tool.go#L539)), y los MCP lanzados con `npx` no comprueban integridad. |
| M-05 | `install.sh` no verifica la firma minisign, usa un `grep` sin anclar y admite `--insecure`. |
| M-06 | Solo algunos endpoints aplican `MaxBytesReader`, el servidor no fija `ReadHeaderTimeout` y la CSP del explicador no incluye `frame-ancestors`. |
| M-07 | Ficheros y funciones dios: `internal/components/sdd/inject.go` (3583 líneas, `Inject` con 461), `internal/cli/run.go` (3218) y `cmd/axiom/main.go` (2098); 24 funciones de 150 líneas o más y 20 ficheros de más de 800. `internal/dashboard` e `internal/update/upgrade` importan `internal/cli`, una dependencia invertida. |
| M-08 | Unos 147 puntos de sustitución para pruebas declarados como variables globales (`var f = func…`): solo unos 42 ficheros usan `t.Parallel` y la suite es lenta (`cli` más de 10 min, `engine` 8,5 min). |
| M-09 | Las 8130 líneas de JavaScript del panel no tienen pruebas, y no hay e2e del flujo completo de un equipo nuevo (`e2e/` solo cubre `organicruntime`). |
| M-10 | Las PR rondan de media las 2900 líneas, lo que dificulta la revisión. |
| M-11 | La CI de Windows no corre en cada commit: solo a mano, con etiqueta o semanal. |
| M-12 | Sin benchmarks ni pruebas de carga, y sin paginación ni búsqueda de archivados en la interfaz. |
| M-13 | Sin paquete de diagnóstico para soporte, sin CHANGELOG ni política de versionado y retirada, y sin vuelta atrás del binario. |
| M-14 | Privacidad: Engram captura los prompts por defecto, sin política de retención, y no hay documento de flujos de datos ni evaluación de impacto (RGPD). |

## 6. Riesgos bajos

| ID | Hallazgo |
|---|---|
| L-01 | El README habla de «16 agents» cuando hay 10 integraciones. |
| L-02 | Quedan restos de gentle-ai en la documentación. |
| L-03 | Mezcla de idiomas en mensajes y documentos. |
| L-04 | Errores que exponen rutas internas al cliente. |
| L-05 | `ui.log` se crea con permisos `0644`. |
| L-06 | Los ficheros `.lock` del registro de ramas nunca se borran. |
| L-07 | [`odd/tasks/windows-lock-autoridad-concurrente.md`](../../odd/tasks/windows-lock-autoridad-concurrente.md) está obsoleto: el paquete y la prueba que cita ya no existen. |

## 7. Puntos fuertes

- Cobertura funcional completa de los objetivos O1–O6.
- Actualizador firmado con minisign: clave fijada en el binario, falla cerrado, verifica repositorio y etiqueta en el comentario de confianza, limita tamaños y sustituye el binario de forma atómica.
- GitHub Actions fijadas por SHA, con `contents: read`, sin `pull_request_target`, con `persist-credentials: false` y un entorno `release` con comprobación previa.
- PAT de Azure DevOps en el llavero del sistema, nunca en URL ni en logs; adjuntos acotados y limitados al mismo host; `AXIOM::` neutralizado en datos no confiables.
- Panel: solo en `127.0.0.1`, lista cerrada de `Host` y `Origin`, CSP estricta, `nosniff`, `Referrer-Policy`, markdown escapado y un flujo de puertas robusto (Content-Type, 16 KiB, `DisallowUnknownFields`, digest y confirmación).
- Escrituras atómicas y bloqueos de fichero en `gates.yaml`, el registro de ramas y `statecoord`; guarda de rutas largas en Windows.
- Sin telemetría.
- Guardas mecánicas: ratchet de código muerto, `TestImportsDirection` y pruebas de paridad de assets.

## 8. Correcciones a las revisiones

Una revisión atribuyó un riesgo de bloqueo concurrente en Windows a una prueba que ya no existe: el paquete `reviewtransaction` se eliminó. No hay riesgo de producción; el documento que lo describe queda como L-07.

## 9. Plan por fases

Cada fase se valora antes de implementarse, y cada acción se puede aceptar, ajustar o descartar.

| Fase | Objetivo | Hallazgos |
|---|---|---|
| **F0** (días, antes del piloto) | Cerrar los fallos explotables del panel y fijar las versiones de Engram y CodeGraph. Detalle en la sección 11. | B-02, B-03, M-06, B-04, M-04 (CodeGraph), A-01 (solo el `git fetch`), A-03 |
| **F1** (antes de extender el uso) | Distribución corporativa, control central y gobierno. | B-01, B-05, A-02, A-01 (caché), B-06, M-03, M-04 (MCP con `npx`), M-05, M-14 |
| **F2** (sostenibilidad a años vista) | Mantenibilidad, pruebas y escala. | M-01, M-02, M-07 a M-13, L-01 a L-07 |

## 10. Límites del análisis

- Análisis estático: sin pentest en ejecución ni pruebas de carga.
- Sin `govulncheck`: las vulnerabilidades de dependencias quedan sin confirmar.
- Los handlers de skills y ajustes del panel y la lógica de `GuardChangeWriter` no se revisaron a fondo.

## 11. Fase 0: detalle de cada acción

**Estado:** propuesta pendiente de valoración. Cada acción indica el problema, la corrección, lo que cambia para quien usa Axiom y cómo se comprueba. El tamaño es orientativo: S (horas), M (un día), L (varios días).

### F0-1. Nombres validados y rutas contenidas (B-03)

- **Problema.** El panel construye rutas de disco con nombres que llegan en la petición (cambio, dominio, rol, skill, respaldo) sin comprobarlos. Un nombre con `..` o con separadores sale de la carpeta del proyecto: permite leer ficheros con nombres de Axiom de otras carpetas, saber si existe un directorio y, con `role` en `migrate-cumulative`, crear carpetas y escribir un fichero de tareas fuera del proyecto.
- **Problema funcional añadido.** La búsqueda de archivados por subcadena hace que `inc-1` abra `inc-10`.
- **Corrección.**
  - Un único validador de nombres para el panel y `livingdoc`: un solo componente de ruta, sin `/`, `\`, `:` ni NUL, distinto de `.` y `..`, sin ruta absoluta ni nombre de dispositivo de Windows, y con longitud máxima. Sustituye a `validMarksChange` y `validExplainerChangeName`, que se borran.
  - Comprobación de contención después de unir la ruta: `filepath.Rel(base, destino)` no puede empezar por `..`.
  - Se aplica en la entrada de cada handler. Un nombre no válido responde 400 con un mensaje claro.
  - Archivados: coincidencia exacta con el nombre, con `AAAA-MM-DD-<nombre>` o con el nombre seguido de `-`, para conservar el atajo `inc-01` → `2026-09-14-inc-01-algo`. Con más de una coincidencia, un error lista las candidatas.
  - Se revisan y validan también `autoskill.Manager.Approve`, `handleSkillsReject` y `RestoreBackup`.
- **Qué cambia para el usuario.** Nada en el uso normal. Un nombre ambiguo pide elegir en vez de abrir el incremento equivocado.
- **Comprobación.** Pruebas de tabla con `..`, `%5C`, rutas absolutas, `C:`, NUL y nombres de dispositivo, y una prueba de `inc-1` frente a `inc-10`.
- **Tamaño:** M.

### F0-2. Selector de carpetas sin interpolación (B-03)

- **Problema.** En Windows, `POST /api/fs/native-picker` mete la ruta inicial dentro del texto de un script de PowerShell. Solo escapa `'`, y PowerShell acepta también ‘ ’ ‚ ‛ como comillas. Además del proceso local malicioso, hay un vector cotidiano: un repositorio clonado cuyo nombre lleve una comilla tipográfica ejecuta órdenes cuando la persona pulsa «Examinar».
- **Corrección.** El script pasa a ser una constante. La ruta viaja en una variable de entorno del proceso hijo (`$env:AXIOM_PICKER_INITIAL`), que PowerShell lee como dato y nunca interpreta. Solo se pasa si es una carpeta absoluta que existe. El error al decodificar el JSON deja de ignorarse.
- **Qué cambia para el usuario.** Nada: el mismo diálogo.
- **Comprobación.** Prueba de que el script no contiene la ruta y de que la variable lleva el valor tal cual, comillas tipográficas incluidas.
- **Tamaño:** S.

### F0-3. Límites de tamaño y tiempo del servidor (M-06)

- **Problema.** La mayoría de los handlers decodifica el cuerpo sin límite, y el servidor no fija `ReadHeaderTimeout` ni `IdleTimeout`. Un proceso local puede agotar la memoria con un cuerpo enorme o mantener conexiones abiertas enviando cabeceras muy despacio. El explicador no impide que otra página lo enmarque.
- **Corrección.**
  - Un middleware aplica `http.MaxBytesReader` a todas las peticiones con 1 MiB por defecto, porque el panel no recibe subidas de ficheros. Se mantienen los límites más estrictos que ya existen (8 KiB y 16 KiB).
  - `ReadHeaderTimeout` de 5 s e `IdleTimeout` de 120 s. `ReadTimeout` y `WriteTimeout` siguen en 15 s.
  - `frame-ancestors 'self'` en la CSP de todas las respuestas.
- **Qué cambia para el usuario.** Nada.
- **Comprobación.** Prueba de que un cuerpo de más de 1 MiB responde 413 en un endpoint sin límite propio, y prueba de la configuración del servidor.
- **Tamaño:** S.

### F0-4. Sincronización sin `os.Chdir` (A-03)

- **Problema.** Para sincronizar un proyecto desde el panel, `RunSync` cambia el directorio de trabajo de todo el proceso y lo restaura al acabar. Mientras dura, que pueden ser decenas de segundos, cualquier otra petición que resuelva rutas desde el directorio actual ve el proyecto equivocado. Con el hub multiproyecto, una acción lanzada en otro proyecto durante una sincronización puede leer o escribir en el repositorio que no toca. Es raro, pero difícil de diagnosticar.
- **Corrección.** La sincronización recibe la carpeta del proyecto como parámetro: la CLI le pasa su directorio actual y el panel la del proyecto activo, así que nadie cambia el directorio del proceso. Ya existe el precedente `cli.SyncInWorkspace`, documentado como «sin `os.Chdir`», pero no cubre todas las opciones de `sync`; se extiende el punto de entrada común en vez de añadir una variante.
- **Qué cambia para el usuario.** Nada visible.
- **Comprobación.** Prueba de que la sincronización del panel no cambia `os.Getwd()` y de que la CLI sigue resolviendo el workspace desde su directorio.
- **Tamaño:** M.

### F0-5. Sin `git fetch` en el sondeo del panel (A-01, parcial)

- **Problema.** `GET /api/workspace/specs/sync-status` ejecuta `git fetch` contra el remoto en cada llamada, y el panel lo pide cada 60 s en cada pestaña visible. Con muchos desarrolladores, eso multiplica el tráfico contra el servidor Git corporativo, puede disparar el gestor de credenciales y cambia las ramas remotas locales sin que nadie lo pida. Contradice además la regla de Axiom de que el `fetch` lo decide la persona.
- **Corrección (decidida el 2026-11-30).**
  - El `GET` de estado deja de hacer `fetch`. Compara con la rama remota del último `fetch` y dice cuándo fue (fecha de `FETCH_HEAD`): «comparado con el remoto de hace N min».
  - El `fetch` se lanza con un `POST` en estos momentos:
    - al ejecutar `axiom ui`;
    - al cargar la página;
    - al volver a la pestaña o a la ventana de la PWA (`visibilitychange` y `focus`).
  - El servidor solo hace el `fetch` si el último tiene más de 5 minutos. Reutiliza el sello del autofetch ([`autofetch_stamp.go`](../../internal/branch/engine/autofetch_stamp.go#L23)), compartido por pestañas, PWA y CLI. Si llegan varias peticiones a la vez, todas comparten un único `fetch`.
  - El botón «Comprobar ahora» hace el `fetch` sin esperar al intervalo.
  - Se ejecuta sin interacción (`GIT_TERMINAL_PROMPT=0` y `GCM_INTERACTIVE=never`). Si el remoto pide credenciales, el panel muestra «no se pudo comprobar» y no abre ninguna ventana.
  - Abrir o activar el panel cuenta como decisión de la persona. Un ajuste del panel desactiva la comprobación automática y deja solo el botón.
  - Con la pestaña oculta nunca se hace `fetch`.
- **Qué cambia para el usuario.** El indicador se actualiza al mirarlo, no cada 60 s, y nunca hay más de un `fetch` cada 5 minutos por repositorio.
- **Comprobación.** Pruebas de que:
  - el `GET` no ejecuta `git fetch`;
  - el `POST` respeta el intervalo y comparte un único `fetch` entre peticiones simultáneas;
  - el botón ignora el intervalo;
  - el ajuste desactivado no dispara nada.
- **Tamaño:** M (Go y JavaScript).

### F0-6. Engram y CodeGraph con versión y huella fijadas (B-04, M-04 en parte)

- **Problema.**
  - Axiom instala siempre la última versión de Engram y la verifica con un `checksums.txt` descargado de la misma release. Si alguien compromete el repositorio de Engram o la cuenta que publica, el checksum cuadra igualmente, y ese binario se ejecuta en cada sesión de cada agente de cada desarrollador.
  - CodeGraph tiene el mismo problema por npm: se instala con `npm install -g @colbymchenry/codegraph@latest` ([`tool.go`](../../internal/components/communitytool/tool.go#L539)), sin versión fija y ejecutando los scripts de instalación del paquete.
  - Además, una versión nueva de cualquiera de las dos llega a los equipos sin haberla probado nunca con Axiom.
- **Decisión (2026-11-30).** Cada versión de Axiom fija la versión exacta de Engram y de CodeGraph con la que se ha probado. Para subir cualquiera de las dos se publica una versión de Axiom, de modo que el responsable comprueba antes que no rompe nada. Cuándo actualizar sigue siendo cosa de cada persona (botón de Ecosistema o `axiom upgrade`): solo cambia a qué versión.
- **Corrección.**
  - Manifiesto de herramientas incrustado en el binario de Axiom, que ya se firma con minisign y hereda su cadena de confianza. Contiene:
    - **Engram:** versión y SHA-256 de cada plataforma. Axiom descarga esa versión exacta y compara con el manifiesto, no con el `checksums.txt` de la release.
    - **CodeGraph:** versión exacta y huella `integrity` (SHA-512) del paquete npm. Axiom descarga el paquete (`npm pack <paquete>@<versión>`), comprueba la huella e instala ese fichero. Además, una versión publicada en npm no se puede sustituir.
  - Los avisos de actualización de Engram y CodeGraph comparan con la versión fijada, no con la última publicada. El mensaje que hoy recomienda `@latest` a quien tiene un CodeGraph antiguo pasa a recomendar la versión fijada.
  - Subir de versión es una PR que actualiza el manifiesto, se prueba y sale en la siguiente versión de Axiom. Opcionalmente, un workflow abre esa PR cuando aparece una versión nueva.
  - Antes de implementarlo se comprueba si CodeGraph necesita sus scripts de instalación, por ejemplo para módulos nativos. Si no los necesita, se instala con `--ignore-scripts`.
  - El canal beta (`go install …@main` de Engram) no cambia en esta fase; la política de organización de la fase 1 podrá prohibirlo.
- **Qué cambia para el usuario.** Las versiones nuevas de Engram y CodeGraph llegan con las de Axiom, ya probadas, y no el mismo día en que se publican.
- **Comprobación.** Pruebas con un servidor y un registro falsos:
  - huella correcta;
  - huella distinta, que falla cerrado aunque el `checksums.txt` cuadre;
  - plataforma sin entrada en el manifiesto;
  - versión de CodeGraph distinta de la fijada.
- **Límite.** En macOS, Engram llega por Homebrew, cuya fórmula controla el autor de Engram; queda fuera de esta acción.
- **Tamaño:** M.

### F0-7. Sesión del panel con token (B-02)

- **Problema.**
  - La API solo comprueba `Host` y `Origin`, lo que frena al navegador pero no a otros procesos ni a otros usuarios de la máquina. En un servidor compartido (VDI, Terminal Server), `127.0.0.1` es común a todas las sesiones: otra persona puede llamar a tu panel y actuar con tus permisos (puertas, PAT, actualizaciones, restauraciones, proyectos).
  - `axiom ui` abre como propio el panel de otra persona si ocupa el puerto.
- **Corrección.**
  - **Secreto por usuario.** La primera vez, Axiom genera un secreto aleatorio de 256 bits y lo guarda en su carpeta de configuración, legible solo por el usuario. Es persistente, para que la PWA instalada siga funcionando tras reinicios y actualizaciones.
  - **Entrada del navegador con un código de un solo uso.** `axiom ui`, autenticándose con el secreto, pide al servidor un código de un solo uso válido 60 s y abre `http://127.0.0.1:47700/?code=…`. El servidor lo canjea por una cookie `HttpOnly` y `SameSite=Strict` y redirige a `/`, de modo que el historial solo guarda un código ya gastado.
  - **Toda `/api/*` exige credencial:** la cookie en el navegador o la cabecera `Authorization: Bearer` en clientes de línea de órdenes, comparadas en tiempo constante. Los recursos estáticos siguen públicos para poder mostrar la página de sesión no válida.
  - **Identidad del panel.** La comprobación de `axiom ui` presenta el secreto. Si el panel del puerto no lo reconoce, es de otra persona o de otro programa: Axiom lo dice y sugiere `--port` en vez de abrirlo.
  - **Rotación.** Una opción de `axiom ui` regenera el secreto e invalida todas las sesiones abiertas.
  - La guarda de `Host` y `Origin` se mantiene como segunda barrera.
- **Qué cambia para el usuario.**
  - Tras actualizar, las pestañas y la PWA ya abiertas piden entrar una vez con `axiom ui`; después, la cookie se mantiene.
  - Si la cookie caduca o se rota el secreto, el panel indica que hay que abrirlo con `axiom ui`.
- **Qué no cubre.** Un programa malicioso que ya se ejecuta con tu usuario puede leer el secreto, igual que el resto de tus ficheros. Ese límite es del sistema operativo, no del panel.
- **Comprobación.** Pruebas del middleware (sin credencial, 401; cookie o bearer válidos, 200; código reutilizado o caducado, rechazado), de la sonda contra un panel con otro secreto y de la página de sesión no válida.
- **Tamaño:** L. Es la acción con más superficie: servidor, CLI, sonda, interfaz y PWA.

### F0-8. Comprobación de vulnerabilidades en dependencias (opcional)

- **Problema.** El informe no pudo confirmar si alguna dependencia de Go tiene vulnerabilidades conocidas.
- **Corrección.** Añadir `govulncheck` a la CI en cada PR y ejecutarlo una vez en local.
- **Coste.** Instalar `govulncheck` en `go\bin`, como ya se hizo con `deadcode`.
- **Tamaño:** S.

### Entrega propuesta

- Un documento ODD (`odd/tasks/fase0-seguridad-panel.md`), una rama, una PR y un commit por acción, en el orden F0-1 a F0-8: primero lo pequeño y sin impacto visible, y al final el token, que cambia la forma de entrar al panel.
- Pruebas focalizadas en los paquetes tocados; la suite completa queda para la CI.
- Este informe se sube al remoto junto con la PR de la fase 0, o después.
