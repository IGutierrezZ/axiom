# Protección de credenciales por agente

← [Componentes y skills](components.md)

El componente `permissions` escribe reglas de denegación para que el agente no lea ni edite, con sus herramientas de ficheros, las credenciales habituales de la máquina y los secretos del proyecto. Esta página resume qué protege Axiom en cada agente y dónde están los límites.

## Límite: una barrera para la herramienta de lectura, no un aislamiento

- Las reglas frenan las herramientas de ficheros del agente (leer, editar, buscar). **No aíslan el proceso.**
- Un comando de shell puede leer igual el fichero: `cat`, un `grep -r` lanzado desde su carpeta o un script de Python o Node que lo abra por su cuenta. Claude Code solo extiende las reglas `Read` a los comandos de Bash que sabe analizar (`cat`, `head`, `tail`, `sed`, redirecciones).
- Solo un *sandbox* del sistema operativo cubre la shell. Axiom no activa el de Claude Code: queda aplazado.
- Las reglas son una red de seguridad frente a lecturas accidentales o inducidas, no un sustituto de guardar los secretos fuera del alcance del agente.

## Qué protege Axiom

| Agente | Reglas que escribe Axiom | Dónde | Notas |
|---|---|---|---|
| Claude Code | `permissions.deny` con `Read(...)` y `Edit(...)` | `.claude/settings.json` del proyecto (`--scope workspace`) o `~/.claude/settings.json` (`--scope global`) | Se unen a la lista del usuario: sus entradas primero, en su orden y sin duplicados. |
| OpenCode | `permission.read` con `deny` y `permission.bash` con `ask` | `opencode.json` del proyecto o `~/.config/opencode/opencode.json` | No relajan el valor por defecto del usuario. |
| Gemini CLI | Nada | — | Mecanismo parcial (ver abajo). |
| Qwen Code | Nada | — | Admitiría reglas; el agente no está disponible de momento en Axiom. |
| VS Code Copilot | Nada | — | No hay reglas de lectura configurables. |
| GitHub Copilot CLI | Nada | — | Solo denegación por sesión. |
| Antigravity | Nada | — | Mecanismo parcial (ver abajo). |
| Cursor | Nada | — | Mecanismo parcial (ver abajo). |
| Codex | Nada | — | Tocar sus perfiles de permisos llegó a impedir que arrancara (#1794). |
| Kiro, Trae, Pi | Nada | — | Fuera del alcance de esta revisión. |

La desinstalación retira exactamente las reglas que Axiom añadió, incluidas las de versiones anteriores, y deja intactas las del usuario.

### Rutas denegadas

| Grupo | Claude Code (`Read` y `Edit`) | OpenCode (`read`) |
|---|---|---|
| `.env` del proyecto | `.env`, `.env.*`, `**/.env`, `**/.env.*` | `*.env`, `*.env.*`, `**/.env`, `**/.env.*` |
| Ficheros de secretos | `**/*.pem`, `**/*.key`, `**/secrets/*`, `**/credentials.json` | `**/*.pem`, `**/*.key`, `**/secrets/**`, `**/credentials.json` |
| SSH y llaveros | `~/.ssh/**`, `~/.credentials/**`, `~/Library/Keychains/**` | `**/.ssh/**`, `**/.credentials/**`, `**/Library/Keychains/**` |
| Nube y Kubernetes | `~/.aws/**`, `~/.azure/**`, `~/.kube/**`, `~/.config/gcloud/**`, `//**/AppData/Roaming/gcloud/**` | `**/.aws/**`, `**/.azure/**`, `**/.kube/**`, `**/.config/gcloud/**`, `**/AppData/Roaming/gcloud/**` |
| GitHub CLI | `~/.config/gh/**`, `//**/AppData/Roaming/GitHub CLI/**` | `**/.config/gh/**`, `**/AppData/Roaming/GitHub CLI/**` |
| GPG | `~/.gnupg/**` | `**/.gnupg/**` |
| Docker, npm, netrc, git | `~/.docker/config.json`, `~/.npmrc`, `~/.netrc`, `~/.git-credentials` | `**/.docker/config.json`, `**/.npmrc`, `**/.netrc`, `**/.git-credentials` |

Las reglas más estrechas de instalaciones anteriores (`~/.aws/credentials`, `~/.config/gh/hosts.yml`) se conservan junto a las nuevas: son redundantes e inocuas, y así la desinstalación sigue retirando exactamente lo añadido.

### Sintaxis y particularidades

- **Claude Code.** Las reglas siguen la sintaxis gitignore. `~/` es relativo al HOME; un nombre suelto, como `.env`, casa a cualquier profundidad bajo el directorio de trabajo; `//` marca una ruta absoluta y `/` una ruta relativa al origen de la configuración (en `~/.claude/settings.json`, a `~/.claude`). En Windows, Claude Code normaliza las rutas a forma POSIX antes de comparar (`C:\Users\x` pasa a `/c/Users/x`), y la documentación da `//c/**/.env` para la unidad C y `//**/.env` para todas. Fuente: [Claude Code, permisos](https://code.claude.com/docs/en/permissions).
- **OpenCode.** En sus patrones, `*` casa también con `/`, así que `**/.aws/**` cubre cualquier ruta que contenga `/.aws/`, dentro o fuera del proyecto. El patrón casa con la ruta completa: relativa dentro de la ubicación activa y absoluta canónica fuera de ella. En Windows las barras invertidas se normalizan a `/` y la comparación no distingue mayúsculas. Por eso `**/.npmrc` también deniega el `.npmrc` del proyecto, que puede llevar tokens de registro. Fuente: [OpenCode, permisos](https://opencode.ai/docs/permissions/).

### Windows

- **`~` en Claude Code.** La documentación no dice cómo se expande `~` en Windows. Una prueba en Claude Code de escritorio sobre Windows 11 (diciembre de 2026) sí la aplicó: con `Read(~/.ssh/**)`, leer un fichero bajo `C:\Users\<usuario>\.ssh\` se denegó, también escrito en minúsculas. Por eso se conservan las reglas `~/...`, aunque ese comportamiento puede cambiar sin aviso porque no está documentado.
- **`%APPDATA%` y otras variables.** Ninguno de los dos agentes documenta que expanda `%APPDATA%` (OpenCode solo expande `~` o `$HOME` al inicio). Una regla con `%APPDATA%` se compararía de forma literal y no protegería nada, así que Axiom no las escribe.
- **Rutas absolutas.** En Claude Code solo `//` marca una ruta absoluta. `C:/Users/...`, `C:\Users\...` y `/c/Users/...` no lo son, y por eso no denegaron la lectura en [anthropics/claude-code#47053](https://github.com/anthropics/claude-code/issues/47053), un informe ya cerrado.
- **GitHub CLI y gcloud.** En Windows guardan su configuración bajo `%APPDATA%`, no en `~/.config`. GitHub CLI usa `%AppData%\GitHub CLI` ([gh help environment](https://cli.github.com/manual/gh_help_environment)). Ahí deja `hosts.yml`, con el token en texto plano cuando no hay almacén de credenciales del sistema ([gh auth login](https://cli.github.com/manual/gh_auth_login)). gcloud usa `%APPDATA%\gcloud` ([configuraciones de gcloud](https://docs.cloud.google.com/sdk/docs/configurations)). Axiom deniega las dos carpetas enteras:
  - En Claude Code, `//**/AppData/Roaming/<carpeta>/**` es la forma absoluta documentada. No depende de que se expanda `~` ni `%APPDATA%`, ni de la unidad o el nombre de usuario. Esta forma no se ha probado en Windows: se apoya en el ejemplo `//**/.env` de la documentación.
  - En OpenCode, la regla equivalente es `**/AppData/Roaming/<carpeta>/**`.
- **Fuera de alcance.** No quedan cubiertos los directorios movidos con `GH_CONFIG_DIR`, `XDG_CONFIG_HOME` o `CLOUDSDK_CONFIG`, ni un `%APPDATA%` redirigido fuera de `AppData\Roaming`, como ocurre con los perfiles móviles en red.

## Agentes sin reglas: por qué

Investigación de diciembre de 2026 sobre la documentación oficial de cada agente.

| Agente | Mecanismo disponible | Veredicto | Motivo para no incorporarlo |
|---|---|---|---|
| Gemini CLI | *Policy engine* en TOML (`~/.gemini/policies/*.toml`) con `argsPattern`, una expresión regular sobre los argumentos serializados en JSON | Parcial | No hay ejemplo oficial de denegación de lectura; el nivel de proyecto (`.gemini/policies`) no funciona todavía; no consta qué herramientas de búsqueda cubre. `.geminiignore` no bloquea la lectura directa. Fuentes: [policy engine](https://geminicli.com/docs/reference/policy-engine/), [.geminiignore](https://geminicli.com/docs/cli/gemini-ignore/). |
| Qwen Code | `permissions.deny` con `Read(...)`, la misma sintaxis que Claude Code, en `~/.qwen/settings.json` o `.qwen/settings.json` | Fiable según la documentación | El agente no está disponible de momento en Axiom. Se incorporará cuando vuelva. Fuente: [Qwen Code, settings](https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/). |
| VS Code Copilot | Solo `chat.agent.sandbox.fileSystem.userConfiguredPaths.deniedPaths`, que limita el terminal y está desactivado por defecto | No admite | La propia documentación indica que el sandbox no cubre todas las herramientas del agente y que aprobar ediciones no restringe lecturas. Fuentes: [seguridad](https://code.visualstudio.com/docs/copilot/security), [sandbox del agente](https://code.visualstudio.com/docs/agents/run/agent-sandboxing). |
| GitHub Copilot CLI | `--deny-tool` | No admite | Solo vale para la sesión en curso y no se guarda en la configuración; no hay denegación persistente por ruta. Fuente: [permitir herramientas](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/allowing-tools). |
| Antigravity | CLI: `permissions.deny` con `read_file(<ruta absoluta>)` en `~/.gemini/antigravity-cli/settings.json`. Aplicación: lista Deny en la interfaz | Parcial | Solo admite rutas absolutas o `*`, sin `~` ni patrones como `**/.env`, y no consta qué herramientas internas cubre. La aplicación no documenta un fichero de configuración. Fuente: [Antigravity, permisos](https://antigravity.google/docs/permissions?tab=cli). |
| Cursor | CLI: `permissions.deny` con `Read(...)` en `~/.cursor/cli-config.json` o `.cursor/cli.json`. IDE: `.cursorignore` | Parcial | No consta que el CLI expanda `~`, y un usuario informa de que `Grep` y `Glob` no respetan la denegación ([foro de Cursor](https://forum.cursor.com/t/make-read-search-tools-grep-glob-restrictable-in-cli-permissions/170949)). La documentación de Cursor declara que `.cursorignore` no es una frontera de seguridad. |
| Codex | Perfiles `[permissions.<perfil>.filesystem]` con `deny` en `~/.codex/config.toml` | Admite, con riesgo | Un perfil sin `default_permissions` impidió arrancar a Codex (#1794), y un `sandbox_mode` en cualquier configuración cargada anula los perfiles. La documentación no aclara si cubren sus herramientas internas o solo los comandos con *sandbox*. Fuente: [Codex, permisos](https://learn.chatgpt.com/docs/permissions.md). |
