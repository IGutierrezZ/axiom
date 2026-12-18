package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
)

// Context7 se registra siempre como su servidor remoto (context7RemoteURL): ningún
// agente lo lanza con `npx`, que resolvería las dependencias transitivas sin
// lockfile y ejecutaría sus scripts de instalación en cada sesión. El servidor
// remoto no exige clave de API; con ella, Context7 da más cuota y acceso a
// repositorios privados (cabecera `Authorization: Bearer <clave>`).

var defaultContext7ServerJSON = []byte("{\n  \"type\": \"http\",\n  \"url\": \"" + context7RemoteURL + "\"\n}\n")

// openCodeContext7OverlayJSON is the opencode.json overlay using the new MCP format.
// Context7 is a remote MCP server — no npx needed.
// The context7 entry must replace atomically so legacy local keys do not survive
// deep merge into OpenCode's strict MCP schema.
var openCodeContext7OverlayJSON = []byte("{\n  \"mcp\": {\n    \"context7\": {\n      \"__replace__\": {\n        \"type\": \"remote\",\n        \"url\": \"https://mcp.context7.com/mcp\",\n        \"enabled\": true\n      }\n    }\n  }\n}\n")

// antigravityContext7OverlayJSON is the Antigravity mcp_config.json overlay.
// Uses mcpServers key (same schema as Claude Code) with serverUrl for HTTP remote.
// The context7 entry must replace atomically so legacy local keys do not survive
// deep merge into this managed MCP server entry.
var antigravityContext7OverlayJSON = []byte("{\n  \"mcpServers\": {\n    \"context7\": {\n      \"__replace__\": {\n        \"serverUrl\": \"https://mcp.context7.com/mcp\"\n      }\n    }\n  }\n}\n")

// DefaultContext7ServerJSON es el fichero suelto de un servidor (estrategia de un
// fichero por servidor): el servidor remoto por http.
func DefaultContext7ServerJSON() []byte {
	content := make([]byte, len(defaultContext7ServerJSON))
	copy(content, defaultContext7ServerJSON)
	return content
}

func OpenCodeContext7OverlayJSON() []byte {
	content := make([]byte, len(openCodeContext7OverlayJSON))
	copy(content, openCodeContext7OverlayJSON)
	return content
}

func AntigravityContext7OverlayJSON() []byte {
	content := make([]byte, len(antigravityContext7OverlayJSON))
	copy(content, antigravityContext7OverlayJSON)
	return content
}

// copilotCLIContext7OverlayJSON es el overlay de <COPILOT_HOME|~/.copilot>/mcp-config.json,
// el fichero de usuario del arnés de Copilot que comparten Copilot CLI y VS Code
// Copilot. La raíz es `mcpServers` y cada entrada
// declara `type` y `tools`: `tools: ["*"]` expone todas las herramientas del
// servidor, que es lo que el CLI exige para no dejarlo sin herramientas. Context7 es
// remoto (http), así que no hace falta npx. La entrada se reemplaza entera para que
// una definición local anterior no sobreviva a la fusión profunda.
var copilotCLIContext7OverlayJSON = []byte("{\n  \"mcpServers\": {\n    \"context7\": {\n      \"__replace__\": {\n        \"type\": \"http\",\n        \"url\": \"https://mcp.context7.com/mcp\",\n        \"tools\": [\n          \"*\"\n        ]\n      }\n    }\n  }\n}\n")

func CopilotCLIContext7OverlayJSON() []byte {
	content := make([]byte, len(copilotCLIContext7OverlayJSON))
	copy(content, copilotCLIContext7OverlayJSON)
	return content
}

// context7HTTPEntry es la forma de Claude Code (~/.claude.json y
// <proyecto>/.mcp.json): `type: "http"` y `url`. VS Code Copilot escribe la misma en
// el `.mcp.json` que comparte con Claude Code. No lleva `tools`: Claude Code
// rechaza `tools: ["*"]` en una entrada http («tools.0: expected object, received
// string») y descarta el servidor entero, y Copilot toma `*` por defecto
// (ronda 8 de la prueba KVP25, F2).
func context7HTTPEntry() map[string]any {
	return map[string]any{"type": "http", "url": context7RemoteURL}
}

// context7HTTPURLEntry es la forma de Gemini CLI y Qwen Code: `httpUrl` es su
// transporte HTTP *streamable* (`url` sería SSE).
func context7HTTPURLEntry() map[string]any {
	return map[string]any{"httpUrl": context7RemoteURL}
}

// context7URLEntry es la forma de Cursor, Kiro, Trae y Pi (pi-mcp-adapter): `url`.
func context7URLEntry() map[string]any {
	return map[string]any{"url": context7RemoteURL}
}

// context7TransportKeys son las claves que dicen cómo se lanza o se alcanza el
// servidor. La migración las descarta de la entrada anterior: las pone la forma
// remota del agente.
var context7TransportKeys = map[string]bool{
	"command": true, "args": true, "env": true, "cwd": true, "transport": true,
	"type": true, "url": true, "httpUrl": true, "serverUrl": true,
}

// context7RemoteEntry construye la entrada remota de Context7 a partir de base (la
// forma del agente) y de la entrada que ya hubiera en el fichero. Conserva las
// claves del usuario que no son de transporte ni de base (`headers`, `disabled`,
// `autoApprove`, `trust`, `timeout`…) y lleva la clave de API de una entrada local
// (`env.CONTEXT7_API_KEY` o `--api-key`) a la cabecera `Authorization`, salvo que
// ya hubiera una cabecera de autenticación.
func context7RemoteEntry(base map[string]any, existing any) map[string]any {
	entry := make(map[string]any, len(base))
	for key, value := range base {
		entry[key] = value
	}
	previous, ok := existing.(map[string]any)
	if !ok {
		return entry
	}
	for key, value := range previous {
		if context7TransportKeys[key] {
			continue
		}
		if _, managed := base[key]; managed {
			continue
		}
		if key == "tools" && base["type"] == "http" && isCatchAllTools(value) {
			// Lo escribieron versiones anteriores de Axiom y Claude Code lo rechaza.
			continue
		}
		entry[key] = value
	}
	apiKey := context7APIKey(previous)
	if apiKey == "" {
		return entry
	}
	headers := map[string]any{}
	switch current := entry["headers"].(type) {
	case nil:
	case map[string]any:
		for name, value := range current {
			headers[name] = value
		}
	default:
		// Unas cabeceras que no son un objeto son del usuario: no se tocan.
		return entry
	}
	for name := range headers {
		switch strings.ToLower(name) {
		case "authorization", "context7-api-key", "context7_api_key":
			return entry
		}
	}
	headers["Authorization"] = "Bearer " + apiKey
	entry["headers"] = headers
	return entry
}

// isCatchAllTools reporta si value es exactamente `["*"]`, el único valor de `tools`
// que escribió Axiom. Cualquier otra lista es del usuario y se respeta.
func isCatchAllTools(value any) bool {
	list, ok := value.([]any)
	if !ok || len(list) != 1 {
		return false
	}
	only, _ := list[0].(string)
	return only == "*"
}

// context7APIKey devuelve la clave de API de una entrada local de Context7:
// `env.CONTEXT7_API_KEY`, o el argumento `--api-key <clave>` o `--api-key=<clave>`.
func context7APIKey(entry map[string]any) string {
	if env, ok := entry["env"].(map[string]any); ok {
		if key, ok := env["CONTEXT7_API_KEY"].(string); ok && strings.TrimSpace(key) != "" {
			return strings.TrimSpace(key)
		}
	}
	args, _ := entry["args"].([]any)
	for i, raw := range args {
		arg, _ := raw.(string)
		if value, found := strings.CutPrefix(arg, "--api-key="); found && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
		if arg == "--api-key" && i+1 < len(args) {
			if value, ok := args[i+1].(string); ok && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		}
	}
	return ""
}

// context7Overlay devuelve el overlay que sustituye entera (`__replace__`) la
// entrada `<root>.context7` de raw por su forma remota, para que `command` y
// `args` de una entrada `npx` anterior no sobrevivan a la fusión profunda. Un
// documento que no se puede leer no aporta nada que conservar: la fusión es quien
// informa del error.
func context7Overlay(raw []byte, root string, base map[string]any) ([]byte, error) {
	var existing any
	if document, err := filemerge.UnmarshalJSONObject(raw); err == nil {
		if servers, ok := document[root].(map[string]any); ok {
			existing = servers["context7"]
		}
	}
	overlay, err := json.Marshal(map[string]any{
		root: map[string]any{"context7": map[string]any{"__replace__": context7RemoteEntry(base, existing)}},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal context7 overlay: %w", err)
	}
	return overlay, nil
}

// mergeContext7 escribe en path la entrada remota de Context7 bajo root.
func mergeContext7(path, root string, base map[string]any) (filemerge.WriteResult, error) {
	raw, err := osReadFile(path)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	overlay, err := context7Overlay(raw, root, base)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	merged, err := filemerge.MergeJSONObjectsForPath(path, raw, overlay)
	if err != nil {
		return filemerge.WriteResult{}, err
	}
	return filemerge.WriteFileAtomic(path, merged, 0o644)
}
