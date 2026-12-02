# ODD: reglas de denegación en Windows (reglas-deny-windows)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/reglas-deny-windows.md`. Espejo Engram: `odd/reglas-deny-windows/tasks`.
> Rama: `inc/reglas-deny-windows` · worktree `C:\repos\axiom-wt\reglas-deny-windows\axiom`.

Origen: huecos que dejó F1-3 de la auditoría de producción (`odd/tasks/reglas-deny-ampliadas.md`, PR #403).

## Objetivo

Cerrar los dos huecos de Windows en las reglas de denegación que Axiom inyecta en Claude Code y OpenCode:

1. Comprobar cómo interpretan `~`, `%APPDATA%` y las rutas absolutas en Windows, y usar la sintaxis que garantice que la regla se aplica.
2. Cubrir las credenciales de GitHub CLI y gcloud en Windows, que viven bajo `%APPDATA%` y no en `~/.config`.

## Alcance autorizado

- `internal/components/permissions/` (listas) y sus pruebas.
- `docs/proteccion-credenciales.md`.
- Este documento.

## Restricciones

- Se mantienen la unión con las reglas del usuario y la desinstalación exacta (`Overlay`), con su prueba de ida y vuelta.
- Solo sintaxis documentada; lo no verificable se documenta como límite.

## Evidencia (fuentes primarias, 2026-12-02)

- **Claude Code** ([permisos](https://code.claude.com/docs/en/permissions)): `//ruta` es absoluta desde la raíz, `~/ruta` parte del HOME, `/ruta` es relativa al origen de la configuración. En Windows las rutas se normalizan a POSIX antes de comparar (`C:\Users\alice` pasa a `/c/Users/alice`); `//c/**/.env` cubre la unidad C y `//**/.env` todas. No documenta cómo expande `~` en Windows, ni que expanda variables de entorno como `%APPDATA%`, ni si distingue mayúsculas.
- **Prueba empírica** (Claude Code de escritorio, Windows 11, esta sesión): con `Read(~/.ssh/**)` en `.claude/settings.json` del proyecto, leer un fichero inexistente bajo `C:\Users\<usuario>\.ssh\` se deniega, también escrito en minúsculas (`c:\users\...\.SSH\`). `~` se expande en esta versión, pero no está documentado.
- **OpenCode** ([permisos](https://opencode.ai/docs/permissions/)): `*` casa con cualquier carácter, incluido `/`; el patrón casa con la ruta normalizada completa (relativa dentro de la ubicación activa, absoluta canónica fuera); en Windows las barras invertidas pasan a `/` y la comparación no distingue mayúsculas. Se expande `~` o `$HOME` inicial, no otras variables.
- **GitHub CLI** ([gh help environment](https://cli.github.com/manual/gh_help_environment)): directorio de configuración `$XDG_CONFIG_HOME/gh`, si no `$AppData/GitHub CLI` en Windows, si no `$HOME/.config/gh`. [gh auth login](https://cli.github.com/manual/gh_auth_login): el token va al almacén de credenciales del sistema y, si no hay, a un fichero de texto plano.
- **gcloud** ([configuraciones](https://docs.cloud.google.com/sdk/docs/configurations)): directorio de configuración `~/.config/gcloud` en macOS y Linux, `%APPDATA%\gcloud` en Windows; `CLOUDSDK_CONFIG` lo cambia.

## Decisiones

- **Claude Code: `//**/AppData/Roaming/<carpeta>/**`.** Es la única forma documentada de una ruta absoluta en Windows que no depende de que se expanda `~` ni `%APPDATA%` (no expande variables), y no fija la unidad ni el nombre de usuario. Cubre también los perfiles de otros usuarios, algo inocuo en una regla de denegación.
- **OpenCode: `**/AppData/Roaming/<carpeta>/**`**, coherente con el resto de su lista: `*` cruza `/` y casa con la ruta absoluta canónica.
- **Se conservan las reglas `~/...` de Claude Code.** La prueba empírica muestra que se aplican en Windows; duplicarlas con `//**/...` ampliaría el alcance a cualquier `.npmrc` o `.ssh` del disco sin una necesidad demostrada. El límite (no documentado) queda en `docs/proteccion-credenciales.md`.
- **Límites documentados:** `%APPDATA%` redirigido fuera de `AppData\Roaming` (perfiles móviles en red), `GH_CONFIG_DIR`, `XDG_CONFIG_HOME` y `CLOUDSDK_CONFIG` personalizados no quedan cubiertos.

## Modo TDD

Sin configuración de TDD en el proyecto ni en la sesión: comprobaciones funcionales. Ejecutor: `go test` localizado con `-run` en `./internal/components/permissions/` y `./internal/components/uninstall/`. La suite entera la pasa la CI.

## Tareas

- [x] T1 — Añadir las rutas de Windows de GitHub CLI y gcloud a Claude Code y OpenCode, con pruebas de la lista inyectada; la ida y vuelta de desinstalación las cubre por `Overlay`. Ruta: inline (unidad < 100 líneas).
- [x] T2 — Actualizar `docs/proteccion-credenciales.md` con la sintaxis verificada, la prueba empírica y los límites. Ruta: inline.

## Criterios de aceptación

- La lista inyectada contiene las reglas de Windows para `Read` y `Edit` (Claude Code) y `read` (OpenCode).
- La desinstalación retira exactamente lo añadido.
- La documentación cita las fuentes y declara lo no documentado.

## Entrega

`single-pr`, un commit por tarea.

## Progreso y evidencia

- T1: `go test ./internal/components/permissions/` → ok; `go test ./internal/components/uninstall/ -run TestPermission` → ok (incluye `TestPermissionUninstallRemovesExactlyWhatInjectAdded`, la ida y vuelta Inject → desinstalación). Commit `14073883d`.
- T2: documentación revisada; se apoya en las fuentes de «Evidencia» y en [anthropics/claude-code#47053](https://github.com/anthropics/claude-code/issues/47053), cerrado, cuyas reglas no usaban `//`.
- No verificado: la forma `//**/AppData/Roaming/<carpeta>/**` en Windows no se ha probado empíricamente (se apoya en el ejemplo documentado `//**/.env`).

## Siguiente paso

PR, CI y fusión.
