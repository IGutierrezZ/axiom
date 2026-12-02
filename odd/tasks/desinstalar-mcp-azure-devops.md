# ODD: desinstalar el MCP de Azure DevOps (desinstalar-mcp-azure-devops)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/desinstalar-mcp-azure-devops.md`. Espejo Engram: `odd/desinstalar-mcp-azure-devops/tasks`.
> Rama: `fix/desinstalar-mcp-azure-devops` · worktree `C:\repos\axiom-wt\desinstalar-mcp-azure-devops\axiom`.

Tipo: bug

## Objetivo

Que `axiom uninstall` retire todo lo que Axiom instaló para el servidor MCP de Azure DevOps: la instalación gestionada en `~/.axiom/mcp/azure-devops/` y la entrada `azure-devops` de cada agente donde la registró, tanto en su forma actual (`node` con el punto de entrada gestionado) como en la anterior (`npx -y @azure-devops/mcp@<versión>`). Lo que haya añadido el usuario se conserva.

## Problema y porqué (verificado en `origin/main` `369c1c78c`)

- `internal/cli/run.go:1774-1794` y `internal/cli/sync.go:1271-1285`: el componente `context7` registra además `azure-devops` con `mcp.InjectAzureDevOps` en el ámbito workspace cuando el plugin está activo, y antes instala el servidor con `mcp.EnsureAzureDevOpsMCP` en `<AxiomDir>/mcp/azure-devops/<versión>/`.
- `internal/components/uninstall/service.go:866-880`: la desinstalación de `context7` solo retira la entrada `context7` (`managedMCPOperations(adapter, "context7")` en workspace). Nada retira `azure-devops`.
- `internal/components/uninstall/workspace.go:149` (`isManagedMCPServer`) solo reconoce `engram` y `context7`; `cleanCodexWorkspaceTOML` solo limpia esas dos tablas.
- `internal/components/uninstall/global.go:166` (`finishGlobalUninstall`) no toca `<AxiomDir>/mcp/`; solo `--purge-state` lo borraba, junto con todo el estado.

## Decisiones

- **Propiedad por forma.** Una entrada `azure-devops` es de Axiom si es `node` con un primer argumento que acaba en `mcp/azure-devops/<versión>/node_modules/@azure-devops/mcp/dist/index.js` y `-d` tras la organización, o `npx -y @azure-devops/mcp@<versión> <organización> -d …`. Vale para las formas `command`+`args`, la lista de OpenCode y la tabla de Codex. Cualquier otra forma con ese nombre es del usuario: se conserva y se avisa, como con `context7`.
- **Dónde.** Las entradas solo se escriben en el ámbito workspace, así que se retiran allí, con la desinstalación del componente `context7` (el que las escribe) y con `--all`. Los ficheros por servidor se borran solo si su contenido tiene la forma de Axiom.
- **El directorio.** `<AxiomDir>/mcp/azure-devops/` lo comparten todos los proyectos con el plugin activo: la desinstalación global completa lo retira (y `<AxiomDir>/mcp/` si queda vacío), igual que la carpeta de lanzadores. La desinstalación de proyecto no lo borra porque otros proyectos pueden usarlo; si existe, lo dice en las acciones manuales con la orden que lo retira.

## Alcance autorizado

- `internal/components/uninstall` (reconocimiento, operaciones, cierre global y pruebas).
- Documentación: `docs/manual-de-inicio.md` y `docs/privacidad.md`.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` describe el registro ni la desinstalación del servidor MCP de Azure DevOps; el fallo es de implementación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/components/uninstall -run '<pruebas>'` y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de unas 100 líneas cada una, sin disparadores de delegación).

- [x] **T1.** Retirar en el ámbito workspace la entrada `azure-devops` de Axiom (forma `node` y forma `npx`) de cada agente: JSON compartidos, ficheros por servidor y `config.toml` de Codex; conservar y avisar de la del usuario. Pruebas de ida y vuelta con `mcp.InjectAzureDevOps` por agente y de la forma `npx`.
- [x] **T2.** Retirar `<AxiomDir>/mcp/azure-devops/` en la desinstalación global completa y avisar en la de proyecto. Pruebas y documentación.
- [ ] **T3.** Cierre: `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios, merge y `done`.

## Criterios de aceptación

- Tras instalar con `InjectAzureDevOps` en un proyecto y desinstalar `context7` (o `--all`) de ese proyecto, ningún fichero del agente conserva `azure-devops`, y los servidores del usuario del mismo fichero siguen intactos.
- Una entrada `azure-devops` del usuario (otra forma) se conserva y genera un aviso.
- La forma `npx` anterior se reconoce y se retira.
- `axiom uninstall --all --scope global` borra `<AxiomDir>/mcp/azure-devops/` sin `--purge-state`.

## Progreso

- 2026-12-02: documento creado; exploración con `codegraph_explore` (patrón `managedMCPOperations`/`isManagedMCPServer`).
- 2026-12-02: T1 hecha. `isManagedMCPServer` reconoce `azure-devops` (node gestionado y npx); `managedMCPOperations` la retira de los JSON, de los ficheros por servidor (`removeManagedMCPServerFile`) y de Codex (`removeCodexAzureDevOpsTable`); la desinstalación de `context7` en workspace la incluye. Prueba: `go test ./internal/components/uninstall -run 'AzureDevOps|IsManagedMCPServer|WorkspaceMCPRemoval|CleanCodexWorkspaceTOML|WorkspaceVSCode'` → ok, ida y vuelta en los 12 agentes con MCP. Commit `beb9e2489`.
- 2026-12-02: T2 hecha. `finishGlobalUninstall` llama a `removeManagedAzureDevOpsMCP` (borra `<AxiomDir>/mcp/azure-devops/` y `mcp/` si queda vacía, sin `--purge-state`); la desinstalación de proyecto con `context7` o `--all` añade a las acciones manuales `sharedAzureDevOpsMCPNote` si la instalación existe. Documentado en `docs/manual-de-inicio.md` y `docs/privacidad.md`. Prueba: `go test ./internal/components/uninstall -run 'AzureDevOps|IsManagedMCPServer|WorkspaceMCPRemoval|CleanCodexWorkspaceTOML|WorkspaceVSCode|CompleteUninstall|PurgeState|GlobalUninstall'` → ok; `go vet` del paquete limpio.

- 2026-12-02: T3. Commit `ff8ecfa4b` (T2). `axiom archive integrate --odd desinstalar-mcp-azure-devops` → sin impacto en la spec, nada que integrar. `scripts/pre-pr-check.sh` en verde (gofmt, guardas, deadcode). PR #412 abierta contra `main`.

## Siguiente paso

Checks obligatorios de la PR #412, merge con merge commit y `done`.
