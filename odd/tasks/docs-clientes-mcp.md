# docs-clientes-mcp

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/docs-clientes-mcp.md`. Espejo Engram: `odd/docs-clientes-mcp/tasks`.
> Rama: `inc/docs-clientes-mcp` · worktree `C:\repos\axiom-wt\docs-clientes-mcp\axiom`.

## Objetivo

Documentar dos hallazgos de la ronda 10 de la prueba de migración KVP25 → Axiom, sin tocar código:

- **H-248.** Context7 sin clave agota la cuota mensual y responde «Monthly quota exceeded».
- **H-249.** Copilot CLI no carga el `.mcp.json` del proyecto hasta que se confía en la carpeta, y lee también `.claude/CLAUDE.md`.

## Problema y porqué

- El `.mcp.json` del proyecto registra Context7 sin clave (`context7HTTPEntry`, `internal/components/mcp/context7.go`). El aviso de cuota parece un fallo de Axiom, y `docs/components.md` decía que la clave se pone «en la cabecera de la entrada», que en un proyecto es un fichero versionado.
- `axiom doctor` avisa de la aprobación pendiente en Claude Code (`project:mcp_approval`), pero no de la confianza de Copilot CLI.

## Alcance autorizado

Solo documentación: `docs/components.md`, `docs/agents.md`, un enlace en `docs/usage.md` y en `docs/migracion-sdd-propio.md`, y este documento. Fuera de alcance: código, documentación de CodeGraph (S68), `CONTRIBUTING.md` (S71) y `docs/openspec-config.md` (S73).

## Decisiones

- **La clave, en el ámbito `local` de Claude Code, no en el de usuario.** El triaje decía «en su configuración de usuario», y la guía de Context7 usa `--scope user`. Con un `.mcp.json` que ya declara `context7`, esa entrada no se usa: gana la del proyecto y no se combinan campos. El ámbito `local` también es personal (`~/.claude.json`) y sí prevalece.
- **En Copilot CLI, `--additional-mcp-config`.** El `.mcp.json` del proyecto prevalece también sobre `~/.copilot/mcp-config.json`; esa opción es la única fuente personal documentada por encima, y solo vale para la sesión.
- **Otros clientes:** sin ejemplo, porque no se ha comprobado su precedencia.
- H-248 va en `docs/components.md`, donde ya se describe Context7. H-249, en la sección de Copilot CLI de `docs/agents.md`.

## Fuentes (consultadas el 2026-12-22)

- Context7: <https://context7.com/docs/resources/all-clients>, <https://context7.com/docs/howto/api-keys> y <https://context7.com/docs/plans-pricing>.
- Claude Code: <https://code.claude.com/docs/en/mcp#scope-hierarchy-and-precedence>.
- Copilot CLI: [servidores MCP](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-mcp-servers), [referencia de órdenes](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference), [configuración](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/configure-copilot-cli) e [instrucciones](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/add-custom-instructions).

## Impacto en la spec

Sin impacto en la spec

Motivo: solo documentación de usuario; no cambia ningún requisito ni comportamiento del producto.

## TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false`. Comprobaciones: relectura del diff, enlaces y anclas, y las pruebas Go que leen los documentos editados.

## Tareas

- [x] T1. H-248: cuota y clave de Context7 en `docs/components.md`. Ruta: inline.
  - Evidencia, con configuración aislada (`CLAUDE_CONFIG_DIR`) y clave ficticia, Claude Code 2.1.353: con el `.mcp.json` aprobado y la carpeta de confianza, `claude mcp get context7` da `Project config` aunque haya entrada de usuario con clave; al añadirla con `--scope local` da `Local config`. Con el servidor sin aprobar o la carpeta sin confianza, da `User config`.
  - Evidencia, con `COPILOT_HOME` aislado, Copilot CLI 1.0.130: con la carpeta de confianza, `copilot mcp get context7` da `Source: Workspace`, sin cabeceras, aunque `mcp-config.json` tenga la clave; con `--additional-mcp-config` muestra la cabecera `Authorization`.
  - Commit: `74d104245`.
- [x] T2. H-249: confianza de la carpeta e instrucciones en `docs/agents.md`, con enlaces desde `docs/usage.md` y `docs/migracion-sdd-propio.md`. Ruta: inline.
  - Evidencia: en la misma prueba aislada, sin `trustedFolders`, `copilot mcp list` avisa «Skipped workspace MCP servers (.mcp.json) because the folder … is not trusted». La carga de `.claude/CLAUDE.md` consta en `f79-f2.md` (`copilot instruction list`) y en la documentación de GitHub.
  - Commit: `4b8f1b0f1`.
- [x] T3. Comprobaciones y cierre de este documento. Ruta: inline.

## Comprobaciones

- Enlaces internos nuevos: 3, con fichero y ancla existentes. `git diff --check`: sin avisos.
- Enlaces externos: los de Claude Code y GitHub responden 200. Los de `context7.com` no se pudieron comprobar con `curl` (la red no permite comprobar la revocación del certificado); las páginas de su documentación se leyeron con otra herramienta.
- `go test ./internal/catalog -count=1 -run TestReadmeAgentCountMatchesSelectableAgents`: correcto. Ninguna otra prueba localizada valida los textos editados.

## No verificado

- Que una clave real evite el aviso de cuota: no se ha usado ninguna.
- Qué entrada prevalece en VS Code Copilot y en el resto de clientes; la guía lo dice y no da ejemplo.
- La página `context7.com/dashboard` no se ha abierto: el enlace es el que da el propio servicio en su aviso.

## Siguiente paso

Autorización del usuario para publicar (push y PR).
