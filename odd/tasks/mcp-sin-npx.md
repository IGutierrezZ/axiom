# ODD: Ningún servidor MCP se lanza con `npx` (mcp-sin-npx)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/mcp-sin-npx.md`. Espejo Engram: `odd/mcp-sin-npx/tasks`.
> Rama: `inc/mcp-sin-npx` · worktree `C:\repos\axiom-wt\mcp-sin-npx\axiom`.

## Objetivo

Que ninguna configuración MCP que escribe Axiom lance un servidor con `npx`. Es la acción F1-4 de la fase 1 de la auditoría de producción (`docs/audits/2026-11-27-auditoria-produccion-multiequipo.md`, hallazgo M-04, parte restante).

## Problema y porqué

- Las versiones principales ya están fijadas (`internal/versions/versions.go`), pero `npx -y` resuelve las dependencias transitivas por rangos, sin lockfile, y ejecuta sus scripts de instalación. Quien comprometa una dependencia transitiva ejecuta código en cada sesión del agente.
- Context7 se lanza con `npx` en Claude Code (`~/.claude.json` y `<proyecto>/.mcp.json`), VS Code Copilot (`<proyecto>/.mcp.json`), Gemini CLI y Qwen Code (`settings.json`), Cursor, Kiro, Trae y Pi (`mcp.json`). OpenCode, Antigravity, Copilot CLI y Codex ya usan el servidor remoto.
- Azure DevOps se lanza con `npx -y @azure-devops/mcp@<versión>` en todos los agentes.

## Comprobaciones previas (2026-12-02)

- **Context7 remoto sin clave.** `POST https://mcp.context7.com/mcp` con `initialize` responde sin clave de API (servidor `Context7 4.9.2`). La documentación de Context7 declara la clave opcional (más cuota y repositorios privados) y la acepta como `Authorization: Bearer <clave>` o `Context7-API-Key`.
- **Formato remoto por agente** (documentación de Context7): Claude Code y VS Code, `type: "http"` + `url`; Gemini CLI y Qwen Code, `httpUrl`; Cursor, Kiro y Trae, `url`; Pi (`pi-mcp-adapter`) admite *streamable HTTP* e importa el formato de Cursor y Claude Code (`url`).
- **Scripts de instalación de `@azure-devops/mcp@2.11.0`.** El paquete no declara `preinstall`, `install` ni `postinstall` (`prepare` solo corre en instalaciones desde git). De sus 226 paquetes, dos declaran script de instalación, ambos en la rama **opcional** del *broker* nativo de autenticación (`@azure/msal-node-extensions`, dependencia opcional):
  - `@azure/msal-node-extensions`: su `install` es `exit 0`; los binarios vienen dentro del paquete.
  - `keytar`: `prebuild-install || npm run build`, que descarga un binario nativo de GitHub sin huella fijada.
  - `@azure-devops/mcp` carga el *broker* con `await import("@azure/msal-node-extensions")` dentro de un `try/catch` (`dist/oauth.js`) y, si falla, sigue con el inicio de sesión interactivo de Entra en el navegador.

## Decisiones

- **F1-4 (2026-12-01, usuario): aprobada tal como está descrita.** Context7 remoto en todos los agentes; Azure DevOps con instalación gestionada en `~/.axiom/mcp/azure-devops/<versión>/`, lockfile incrustado y `npm ci --ignore-scripts`, lanzado con `node`.
- **Rama opcional fuera (2026-12-02).** La instalación usa `npm ci --ignore-scripts --omit=optional`. Sin scripts, `keytar` queda sin su binario y el *broker* fallaría igual al importarse; omitir la rama opcional (31 paquetes, todos de ese *broker*) quita del disco código nativo que nunca se cargaría y deja el árbol sin un solo script de instalación. Coste: no hay inicio de sesión con el *broker* nativo (WAM en Windows); el servidor usa su inicio de sesión interactivo en el navegador, que ya es su camino de respaldo. La versión fijada del árbol no cambia: el lockfile es el mismo.
- **Fuente única de la versión de Azure DevOps.** La versión sale del `package.json` incrustado, no de una constante aparte: Renovate (gestor `npm`) sube `package.json` y `package-lock.json` en la misma PR. La constante `versions.AzureDevOpsMCP` y su anotación de Renovate desaparecen.
- **Context7 sin pin.** El servidor remoto no tiene versión local: la constante `versions.Context7MCP` y su anotación de Renovate desaparecen.
- **Migración sin perder configuración.** La entrada `context7` se sustituye entera (`__replace__`) para que `command`/`args` no sobrevivan a la fusión, pero conserva las claves del usuario que no son de transporte (`headers`, `disabled`, `autoApprove`, `trust`, `timeout`…). Una clave de API que el usuario tuviera en `env.CONTEXT7_API_KEY` o en `--api-key` pasa a la cabecera `Authorization: Bearer <clave>` si no había ya una cabecera de autenticación.
- **Rutas absolutas en el proyecto.** La entrada de Azure DevOps lleva la ruta absoluta del punto de entrada en `~/.axiom`: igual que la organización, es configuración de la persona en su proyecto, y `axiom sync` la reescribe en cada puesto.

## Alcance autorizado

- `internal/components/mcp/` (Context7, Azure DevOps, instalación gestionada y lockfile incrustado).
- `internal/cli/run.go`, `internal/cli/sync.go` (instalación antes de inyectar).
- `internal/components/uninstall/` (reconocer las entradas remotas nuevas).
- `internal/versions/`, `renovate.json`.
- Documentación: `docs/agents.md`, `docs/manual-de-inicio.md`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Sin `delivery.split_hint_lines` en `axiom.yaml`.

## Tareas

- [x] **T1. Context7 remoto en todos los agentes, con migración.** Ruta: inline. Commit `b9e02af99`.
  - Entradas remotas por agente (Claude, VS Code `.mcp.json`, Gemini, Qwen, Cursor, Kiro, Trae, Pi y fichero suelto).
  - Migración de la entrada `npx` conservando las claves del usuario y la clave de API.
  - La desinstalación reconoce `httpUrl` y la entrada remota del fichero suelto.
  - Pruebas: ninguna salida contiene `npx`; migración con cabeceras, `env` y claves ajenas.
- [x] **T2. Instalación gestionada de Azure DevOps.** Ruta: inline. Commit `875e8c29f`.
  - `package.json` y `package-lock.json` incrustados; versión derivada del lockfile.
  - `EnsureAzureDevOpsMCP`: reutiliza una instalación cuyo lockfile coincide; si no, instala en un directorio temporal con `npm ci --ignore-scripts --omit=optional`, comprueba lockfile, versión y punto de entrada, y promociona. Cualquier diferencia falla cerrada.
  - Pruebas con un ejecutor falso.
- [x] **T3. Azure DevOps lanzado con `node`.** Ruta: inline. Commit `a2f637253`.
  - `InjectAzureDevOps` recibe el punto de entrada y escribe `node <ruta> <organización> -d …` en todas las formas.
  - `axiom sync` e `axiom install` instalan antes de inyectar; si falla, no escriben la entrada.
  - Renovate y `versions.go`; documentación.
- [ ] **T4. Cierre.** `scripts/pre-pr-check.sh`, PR, CI, fusión y `done`.

## Comprobación

- Ninguna configuración generada contiene `npx`.
- La instalación usa el lockfile incrustado y falla cerrada si no coincide.
- La migración de configuraciones existentes conserva la configuración del usuario.

## Progreso

- 2026-12-02: exploración y comprobaciones previas hechas; documento creado.
- 2026-12-02: T1, T2 y T3 hechos. Evidencia (`go test` localizado):
  - `internal/components/mcp`: `TestInjectContext7NeverWritesNpx` (12 agentes × 2 ámbitos), `TestInjectContext7MigratesNpxEntriesKeepingUserConfig`, `TestInjectContext7SharedMCPJSONIsStableAcrossClaudeAndVSCode`, `TestEmbeddedAzureDevOpsLockfilePinsTheTreeWithoutInstallScripts`, `TestEnsureAzureDevOpsMCPFailsClosed` (npm falla, lockfile reescrito, versión transitiva distinta, sin punto de entrada), `TestEnsureAzureDevOpsMCPReinstallsATamperedInstall` y las de inyección por agente sin `npx`: `ok`.
  - `internal/cli` (`-run 'AzureDevOps|TestWorkspaceClaudeAndVSCode|TestRunInstallWorkspaceVSCode|…'`), `internal/components` (golden), `internal/components/uninstall`, `internal/versions`: `ok`.
  - Instalación real en el scratchpad: `npm ci --ignore-scripts --omit=optional` deja 194 paquetes, el lockfile intacto, todas las versiones coinciden y `node <entrada> --help` arranca.
- Fuera de alcance (seguimiento posible): la desinstalación no retira `~/.axiom/mcp/azure-devops/` ni la entrada `azure-devops` (ya pasaba antes con la entrada `npx`); las versiones antiguas del directorio no se podan para no romper proyectos aún sin sincronizar.

## Siguiente paso

T4: `scripts/pre-pr-check.sh`, PR, CI, fusión y `done`.
