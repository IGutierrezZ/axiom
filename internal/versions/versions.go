// Package versions centralizes pinned external package versions so Renovate can
// auto-PR bumps. The marker comments are machine-readable directives consumed
// by the customManager defined in renovate.json — keep them in the exact form
// `// renovate: datasource=<ds> depName=<name>` immediately above each const.
//
// ClaudeCode, QwenCode, Codex, and GeminiCLI pins were removed here:
// axiom no longer installs agent runtimes on the user's behalf (see
// agentInstallStep in internal/cli/run.go), and the display-only refusal
// commands that used to read these pins now advise "latest" instead, since a
// human runs them and a frozen version goes stale as soon as a newer release
// ships. OpenCode keeps its pin below: it is a real, separate owner (a CI
// workflow install and the organic-runtime E2E), unrelated to the refusal
// text axiom prints when OpenCode isn't detected.
//
// Context7 no tiene pin: todos los agentes usan su servidor remoto
// (https://mcp.context7.com/mcp), no un paquete local lanzado con npx.
package versions

// renovate: datasource=npm depName=opencode-ai
const OpenCode = "1.18.10"

// AzureDevOpsMCP fija el servidor MCP oficial de Azure DevOps que Axiom inyecta
// en los agentes de un proyecto con el plugin azure-devops activo (C-07-g).
// renovate: datasource=npm depName=@azure-devops/mcp
const AzureDevOpsMCP = "2.11.0"
