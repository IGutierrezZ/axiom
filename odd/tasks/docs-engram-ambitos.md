# docs-engram-ambitos

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/docs-engram-ambitos.md`. Espejo Engram: `odd/docs-engram-ambitos/tasks`.
> Rama: `inc/docs-engram-ambitos` · worktree `C:\repos\axiom-wt\docs-engram-ambitos\axiom`.

## Objetivo

Documentar dos hallazgos de la ronda 9 de la prueba de migración KVP25 → Axiom, sin tocar código:

- **H-227.** Claude Code avisa de que `engram` está definido en el ámbito de usuario y en el de proyecto. Es intencionado y no estaba explicado.
- **H-232.** Los clientes de escritorio no heredan el `PATH` de la consola y usan el `axiom` instalado.

## Problema y porqué

- La entrada de usuario (`~/.claude.json`, `engram mcp --tools=agent`) la escribe `injectClaudeUserConfig` (`internal/components/engram/inject.go`) con `--scope global`, y descarta el proyecto (`opts.Project = ""`). La de proyecto (`.mcp.json`, con `--project` solo en un multirepo) la escribe `injectClaudeWorkspaceMCPJSON`; el proyecto sale de `<maestra>/.engram/config.json` (`ensureEngramWorkspaceProject`, `internal/cli/engram_capture.go`). `engramMCPArgs` (`mcp_overlay.go`) añade `--project`. El motivo es H-19: la maestra de un multirepo contiene varios repositorios.
- Una persona que ve el aviso de Claude Code no tiene dónde leer que es lo esperado ni cuándo sí importa.
- Quien prueba una versión de `axiom` antepuesta al `PATH` de una consola y abre después un cliente de escritorio prueba, sin saberlo, el `axiom` instalado.

## Alcance autorizado

Solo documentación: `docs/engram.md`, `docs/migracion-sdd-propio.md`, `docs/usage.md` y este documento. Fuera de alcance: código Go y `internal/assets/**` (se incrustan en el binario y tienen golden); Azure DevOps.

## Restricciones

- Precedencia de Claude Code entre ámbitos (local > proyecto > usuario): solo se cita «según la documentación de Claude Code», sin afirmarla como hecho.
- Ningún ejemplo cambia el `PATH` persistente de nadie.
- Sin pruebas Go: ninguna prueba valida estos ficheros (`internal/workspace/docs_contract_test.go` lee `manual-de-inicio.md` y `openspec-config.md`; `docs/manual/embed_test.go` solo el manual HTML).

## Decisiones

- **H-227 en `docs/engram.md`**, no en `internal/assets/**`: es la referencia de usuario de Engram y los assets están embebidos. En `docs/migracion-sdd-propio.md` (§3, aprobar los MCP del proyecto) solo una línea con enlace, porque ahí es donde un equipo multirepo encuentra el efecto de no aprobar el `.mcp.json`.
- **H-232 en `docs/usage.md`**, bajo `### version`, que es donde se explica cómo ver la versión y el ejecutable.
- El aviso se describe sin citar su texto literal, porque no se ha visto reproducido en esta sesión.
- No se citan los identificadores H-12 y H-19 en la guía: son hallazgos de la prueba, no aparecen en `docs/`.

## Impacto en la spec

Sin impacto en la spec

Motivo: solo documentación de usuario; no cambia ningún requisito ni comportamiento del producto.

## TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: relectura del diff, enlaces relativos y anclas, y `claude mcp get engram` para contrastar los campos que describe la documentación.

## Tareas

- [x] T1. H-227: sección «Dos definiciones de Engram en Claude Code: es lo esperado» en `docs/engram.md` y enlace en `docs/migracion-sdd-propio.md` §3. Ruta: inline (unidad de unas 60 líneas de documentación).
  - Evidencia: `claude mcp get engram` (Claude Code 2.1.341) muestra `Scope`, `Status`, `Type`, `Command` y `Args`, que es lo que la sección dice que muestra. En esa comprobación, con Engram también en el `.mcp.json` de este repositorio, mostró el ámbito de usuario: queda anotado como no explicado.
  - Commit: `5500a3470`.
- [x] T2. H-232: subsección «Qué `axiom` usa un cliente de escritorio» en `docs/usage.md`. Ruta: inline.
  - Commit: `a32d3b8f9`.
- [x] T3. Este documento y su espejo Engram. Ruta: inline.

## Criterio de terminado

- Un equipo que ve el aviso entiende por qué existen las dos entradas, cuál fija el proyecto, qué comprobar y cuándo importa.
- El diff solo toca `docs/` y `odd/`.
- La precedencia de Claude Code no se presenta como hecho.

## Progreso

- T1 y T2 hechas y confirmadas en local.

## No verificado

- La precedencia entre ámbitos de Claude Code. En la comprobación puntual, `claude mcp get engram` mostró el ámbito de usuario aunque el `.mcp.json` de proyecto también declaraba Engram; no se averiguó si el `.mcp.json` estaba sin aprobar en esa máquina.
- El texto literal del aviso de Claude Code.
- Que un cliente de escritorio ya abierto reutilice su proceso al ejecutar `code .`: la documentación solo pide cerrarlo como precaución.
- La causa de los síntomas de la tabla «Cuándo sí es un problema» se deduce del código y de la guía de migración, no de una reproducción en un multirepo.

## Siguiente paso

PR, esperar la CI, merge commit y `done`.
