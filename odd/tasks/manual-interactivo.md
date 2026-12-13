# ODD: manual de usuario interactivo de Axiom

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/manual-interactivo.md`, en la rama `inc/manual-interactivo` (worktree `C:\repos\axiom-wt\manual-interactivo\axiom`, creado desde `origin/main` `e30810074` el 2026-12-12).
> Espejo de recuperación en Engram: topic `odd/manual-interactivo/tasks`, proyecto `axiom`.

## Objetivo

Un manual de usuario interactivo en HTML que se recorra por menú y enseñe, de forma visual y práctica, todo lo que se hace con Axiom: instalarlo, añadir un proyecto, configurarlo para el equipo y para uno mismo, qué es cada ventana del panel, cómo se ejecutan los agentes y las skills, y cómo se asignan los modelos en Claude Code y en OpenCode. Cada apartado deja sitio para un vídeo corto que se montará después a partir de capturas.

## Problema y porqué

- `docs/manual-de-inicio.md` (995 líneas) es lineal y tiene desfases con el código: presenta `go install` como instalación normal y pide Go 1.25, cuando el camino oficial es la release verificada con minisign y `go.mod` pide 1.27.5.
- `docs/quickstart.md` y `README.md` saltan de instalar a `axiom install` sin el paso de registrar el proyecto (`axiom init` / `axiom project add`).
- No hay ninguna guía visual del panel (`axiom ui`) ni del configurador de modelos.

## Alcance autorizado

- `docs/manual/` (nuevo): el manual HTML autocontenido y, más adelante, el guion de vídeos.
- Correcciones de desfases en `docs/manual-de-inicio.md`, `docs/quickstart.md`, `README.md`, `docs/usage.md` y `docs/agents.md`.
- Este documento.
- Fuera de alcance: código de producción y el panel.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del 2026-12-10). No se toca Go.
- Datos de ejemplo sintéticos (`portal-clientes`, `checkout-v2`); ningún dato de proyectos reales.
- El manual reutiliza los tokens del panel (`internal/dashboard/assets/tokens.css`) y sus fuentes autoalojadas por ruta relativa, con alternativa del sistema.
- No documentar lo que el código no tiene: la pantalla «Código y grafo» de los mockups no existe; no hay TUI.
- Un commit por tarea, Conventional Commits, sin atribución de IA.

## Modo de trabajo

- TDD: desactivado (fuente: cambio de documentación sin código). Comprobaciones: apertura del HTML en el navegador del panel de la app, consola sin errores, navegación de todas las secciones, y relectura estructural de los `.md`.
- Rutas: exploración delegada en tres exploradores de solo lectura (`odd-explorer`, sonnet) en paralelo por **presupuesto de evidencia** (instalación y configuración; panel y sistema visual; agentes, skills y modelos). Escritura en línea: el padre ya tiene el contenido sintetizado.
- Entrega: `single-pr`. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración (resumen de los tres informes)

- **Instalación:** `scripts/install.sh` / `install.ps1` con verificación minisign (`scripts/install.sh:61-91`); `axiom install` / `setup` / `sync` (`internal/cli/install.go:30-47`, `internal/cli/sync.go:124-137`); `upgrade --to` (`internal/app/upgrade_args.go`); `uninstall` (`internal/cli/uninstall.go:35-67`); `doctor [--json] [--bundle]` (`internal/cli/doctor_run.go:27`).
- **Proyecto:** `axiom init` (`cmd/axiom/main.go:1609-1698`), `axiom project add|list|switch|remove|prune` (`cmd/axiom/main.go:240-261`, `:1766-1817`).
- **Equipo frente a personal:** `axiom.yaml` versionado (`internal/workspace/types.go:83-94`); hub `~/.axiom/workspaces.json` con `worktree_mode`, `worktree_root`, `autofetch` (`internal/hub/types.go:10-28`); `.axiom/state.json` por proyecto con agentes y modelos (`internal/state/state.go:98-205`).
- **Panel:** `axiom ui` en `127.0.0.1:47700` (`internal/dashboard/health.go:21`); vistas Inicio, Incrementos (+ detalle con seis pestañas), Specs vivas, Skills, Ecosistema (Estado, Agentes, Modelos, Respaldos, Diagnóstico), Integraciones, Ajustes (`internal/dashboard/assets/index.html:61-563`).
- **Modelos:** alias `fable|opus|sonnet|haiku` y esfuerzos (`internal/model/claude_model.go:16-87`); se cambian en Ecosistema → Modelos y se guardan en `claude_phase_assignments`; OpenCode con `--profile` / `--profile-phase` (`internal/cli/sync.go:129,135,308-317`).

## Tareas

- [x] **T1 · Manual HTML interactivo.** `docs/manual/index.html` autocontenido: menú lateral, buscador, tema claro/oscuro, recorridos paso a paso con terminal simulado y botón de copiar, maqueta navegable del panel, comparador equipo/personal, configurador de modelos que genera el fragmento resultante, y hueco de vídeo por sección. Evidencia: servido en `127.0.0.1` y recorrido en el navegador de la app: 11 apartados, 21 terminales con cabecera, 10 huecos de vídeo, simulador del panel (Ecosistema → Modelos), asistente multirepo, configurador de Claude y OpenCode y filtro de la chuleta funcionando, sin errores de JavaScript. Comandos contrastados con el código: `install`/`sync --agent` como lista (`internal/cli/install.go:33`, `internal/cli/sync.go:124`), `restore --list|latest|<id>` (`internal/cli/restore.go:109`). Los vídeos se activan con `data-ready` para no provocar 404 mientras no existen.
- [x] **T2 · Desfases de la documentación.** Corregir en los `.md` lo que el código contradice (lista abajo). Evidencia: los nueve desfases corregidos. T1 en `c8ca38bad`. Comprobado antes de escribir: el overlay de OpenCode tiene 17 agentes (lectura de `internal/assets/opencode/sdd-overlay-multi.json`); `gate_policy` admite `blocking`, `deferred` y `optional` (`internal/multirole/types.go:44-53`); `axiom init --name` toma por defecto el nombre del directorio (`cmd/axiom/main.go:1612`). Ninguna prueba Go fija los textos cambiados (búsqueda en `*.go`).
- [x] **T3 · Vídeos.** Los diez montados y activados en el manual. Flujo en `docs/manual/videos.md`: un proyecto HyperFrames por vídeo en `manual-axiom/` de la carpeta de edición de vídeo del usuario, con lo común en `manual-axiom/comun/`, capturas reales del panel con Chrome sin interfaz (sin pulsar «Guardar»), locución edge-tts Elvira con grafía fonética, tiempos medidos con Whisper. Evidencia del piloto `08-modelos`: `hyperframes check` sin errores ni avisos; revisión de fotogramas (se corrigió un encuadre que ocultaba la columna Fase); transcripción del render correcta; −16 LUFS; 46,3 s, 1080p30, 4,3 MB; se reproduce en el manual con portada. Pendiente de decidir por el usuario: si los MP4 (≈34 MB los diez) se versionan en el repositorio o van fuera; por ahora `docs/manual/videos/*.mp4|jpg` no entran en el commit.

### T3 · resto de vídeos (aprobado el piloto el 2026-12-13)

- Ruta: escritores delegados (`odd-worker`, sonnet), uno por vídeo, en tres tandas de tres, por **paralelismo** (nueve unidades independientes, cada una con su carpeta de proyecto y sus dos ficheros de salida, de varios minutos cada una) y por **contexto** del padre. Brief común: `manual-axiom/comun/BRIEF.md` en la carpeta de edición de vídeo. El padre revisa hoja de contactos y transcripción de cada uno y activa `data-ready`.
- Proyecto inventado para init/install/ajustes: `comun/tools/crear_demo.sh` con `AXIOM_STATE_DIR` aislado (comprobado: `axiom init` escribe el registro en ese directorio, `internal/hub/manager.go:39`, `internal/system/user_paths.go:10`).
- [x] Tanda 1: 00-bienvenida (51 s), 01-instalar (57 s), 02-proyecto (50 s). Revisados con hoja de fotogramas del MP4 final; 02 se renombró a `02-proyecto.*` (el brief fija ahora el nombre completo).
- [x] Tanda 2: 03-equipo (48 s), 04-personal (49 s, segunda pasada: cámara a ×1,45 en Preferencias personales porque el texto quedaba en ~12 px), 05-panel (84 s). En 05 se sanearon en el DOM las rutas del aviso de Inicio antes de capturar.
- [x] Tanda 3: 06-agentes (49 s), 07-flujo (78 s, segunda pasada: decía que ODD es el carril por defecto y el código fija SDD, `internal/workspace/workflow.go:26`), 09-problemas (43 s).
- Verificación conjunta: los diez huecos con `data-ready`, servidos en `127.0.0.1` y cargados en el navegador de la app (10/10 con `readyState` 4, duraciones 51, 57, 50, 48, 49, 84, 49, 78, 46 y 43 s, sin errores). Planos (`data-shots`) reescritos según lo que muestra cada vídeo.

### Manual en el panel con vídeos descargables (decidido por el usuario el 2026-12-13)

Los MP4 se versionan en el repositorio (`5076e5ea6`) y no viajan en el binario (30 MB hoy; doblaría cada descarga). El panel sirve el manual embebido y descarga cada vídeo de GitHub cuando la persona lo pide, lo verifica y lo guarda en su máquina.

- [x] **T4 · Manual servido por el panel.** Paquete Go `docs/manual` (`package manual`) que embebe `index.html`, las portadas `videos/*.jpg` y un manifiesto `videos.json` (id, bytes, SHA-256 de cada MP4), con una prueba que lo contrasta con los MP4 del repositorio. El panel sirve `/manual/` con su propia CSP (script por hash, estilos en línea, todo lo demás del propio origen), reescribe la ruta de las fuentes a las del panel y marca la página como servida por el panel; las portadas salen del binario.
- [x] **T5 · Estado y descarga verificada de los vídeos.** `GET /api/manual/videos` (estado de cada vídeo) y `POST /api/manual/videos/download` (uno o todos) en un trabajo de fondo, porque el servidor corta las respuestas a los 15 s. Origen: `raw.githubusercontent.com/IGutierrezZ/axiom/<etiqueta>/docs/manual/videos/<id>.mp4`, con la etiqueta de la versión instalada o `main` en binarios de desarrollo; tamaño máximo el del manifiesto, SHA-256 comprobado antes de renombrar el temporal; destino `<AxiomDir>/manual/videos/`. `GET /manual/videos/<id>.mp4` sirve solo ids del manifiesto ya descargados.
- [x] **T6 · Botón de descarga en el manual y enlace en el panel.** Servido por el panel, cada hueco muestra la portada y «No tienes este vídeo descargado (N MB) · Descargar de GitHub», con progreso y «Descargar todos»; al terminar se reproduce. Abierto desde el repositorio sigue usando `videos/` relativo. Enlace «Manual» en la barra lateral del panel, en pestaña nueva.

Evidencia: T4 y T5 en `fa2f38914` (un solo commit: el servidor de portadas y el de MP4 comparten manejador); T6 en `b85d659bc`. `gofmt -l` sin salida, `go vet ./internal/dashboard/... ./docs/manual/...` limpio y `scripts/deadcode-ratchet.sh` sin funciones nuevas sin alcanzar. Pruebas nuevas (`docs/manual/embed_test.go`, `internal/dashboard/manual_test.go`) pendientes de la CI. `.size-baseline.txt`: `server.go` sube de 1190 a 1192 líneas (campo del servidor y registro de rutas); el resto vive en ficheros nuevos.

Revisión del padre: el canario de secretos solo leía `server.go`, así que las cuatro rutas de `manual.go` quedaban sin clasificar; ahora lee todos los ficheros de producción del paquete y las cuatro van en `excludedRoutes` con su motivo. La línea base de tamaños de `server.go` sube 2 líneas, explicado en `fa2f38914` (AGENTS.md lo admite así). Manual probado en el navegador de la app contra un panel simulado con la misma CSP que calcula el código (hash del script tras normalizar a LF): el script corre, las fuentes cargan, sin errores de consola; descarga con progreso y sustitución por el vídeo; fallo con mensaje y «Reintentar»; «Descargar todos» con el total pendiente; abierto desde el repositorio sigue usando `videos/` relativo. No verificado: las pruebas Go (CI) y la descarga real de GitHub, que necesita los MP4 en `main`.

Ruta: un escritor delegado (`odd-worker`, sonnet) para T4–T6 por **contexto** del padre (sesión larga); el padre revisa el diff. Verificación local permitida en este equipo: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`; `go test` y `go build` se comprueban en la CI de la PR (regla del usuario del 2026-12-10).

## Desfases detectados (para T2)

1. `README.md:13`: insignia «go 1.25.10+»; `go.mod:3` dice 1.27.5.
2. `docs/manual-de-inicio.md:67`: «Go 1.25+» como prerrequisito general; el camino de release no necesita Go.
3. `docs/manual-de-inicio.md:77-100`: presenta `go install` como instalación normal y omite `install.sh` / `install.ps1` y minisign.
4. `docs/quickstart.md` y `README.md`: falta el paso de registrar el proyecto (`axiom init` / `axiom project add`).
5. `docs/usage.md:27`: cita «la TUI», retirada.
6. `README.md:96`: «Docs →» de la sección de la interfaz apunta a `docs/pi.md`.
7. `docs/agents.md:135`: «23 named agents» y agentes `review-*`; el overlay tiene 17.
8. `docs/intended-usage.md`: no menciona ODD y clasifica Codex como solo-agent.
9. `docs/manual-de-inicio.md:331`: `gate_policy` cita `advisory`; el código admite `blocking`, `deferred` y `optional`.

## Criterios de aceptación

- El manual abre con doble clic desde el checkout, sin red ni servidor, y navega todas las secciones sin errores de consola.
- Cada comando que muestra existe en el código actual.
- Cada sección tiene un hueco de vídeo identificado por un nombre estable.

## Progreso

- 2026-12-12: exploración hecha; worktree creado; documento registrado.
- 2026-12-12: T1 (`c8ca38bad`), T2 (`ce24d5138`), piloto de T3 (`a92dd5f00`).
- 2026-12-13: T3 completa: nueve vídeos más en tres tandas de escritores delegados; dos segundas pasadas (04 legibilidad, 07 carril por defecto).

## Siguiente paso

Decidir dónde viven los MP4 (repositorio o alojamiento externo); después, PR a cargo del usuario.
