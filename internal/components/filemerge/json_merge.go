package filemerge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// jsonBOM is the UTF-8 byte order mark some editors write before a JSON
// document (Notepad, PowerShell 5.1 Set-Content -Encoding UTF8). It is encoding
// metadata, not content: parsers ignore it and writers keep it when the user's
// file already had one.
var jsonBOM = []byte("\xEF\xBB\xBF")

// splitJSONBOM separates a leading UTF-8 BOM from the document body.
func splitJSONBOM(raw []byte) (bom, body []byte) {
	if bytes.HasPrefix(raw, jsonBOM) {
		return jsonBOM, raw[len(jsonBOM):]
	}
	return nil, raw
}

// withJSONBOMOf prefixes out with the BOM of base, when base has one. The
// result is a fresh slice, so it never aliases base nor jsonBOM.
func withJSONBOMOf(base, out []byte) []byte {
	if bom, _ := splitJSONBOM(base); bom != nil {
		return append(append([]byte{}, bom...), out...)
	}
	return out
}

// MergeJSONObjects deep-merges overlayJSON into baseJSON. A leading UTF-8 BOM
// in the base is kept in the output, and the rest of the output is the same as
// for the base without it.
func MergeJSONObjects(baseJSON []byte, overlayJSON []byte) ([]byte, error) {
	merged, err := mergeJSONObjects(baseJSON, overlayJSON)
	if err != nil {
		return nil, err
	}
	return withJSONBOMOf(baseJSON, merged), nil
}

func mergeJSONObjects(baseJSON []byte, overlayJSON []byte) ([]byte, error) {
	_, baseJSON = splitJSONBOM(baseJSON)
	base, err := unmarshalJSONObject(baseJSON)
	if err != nil {
		// Real user machines may have a malformed or non-JSON mcp.json (e.g. a file
		// that starts with "a" or contains arbitrary text). The installer backup step
		// already snapshots the existing file before apply, so proceeding with an
		// empty base is safe and far preferable to aborting the whole install.
		base = map[string]any{}
	}

	overlay, err := unmarshalJSONObject(overlayJSON)
	if err != nil {
		return nil, fmt.Errorf("unmarshal overlay json: %w", err)
	}

	merged := mergeObjects(base, overlay)
	encoded, err := marshalPermissionOrder(normalizeJSON(baseJSON), merged, false, replacedRulesOf(overlay))
	if err != nil {
		return nil, fmt.Errorf("marshal merged json: %w", err)
	}

	return append(encoded, '\n'), nil
}

// MergeJSONObjectsForPath selects the JSON object merge mode appropriate for
// path. JSONC files preserve comments and formatting around untouched values;
// strict JSON files are normalized through standard JSON encoding.
//
// Los ficheros de una carpeta .vscode (mcp.json, settings.json) son JSONC por
// definición aunque se llamen .json: VS Code admite comentarios en ellos, así que
// también conservan su texto. La ruta global de VS Code no está en una carpeta
// .vscode, de modo que su fusión no cambia.
func MergeJSONObjectsForPath(path string, baseJSON []byte, overlayJSON []byte) ([]byte, error) {
	if strings.HasSuffix(path, ".jsonc") || inVSCodeProjectDir(path) {
		return MergeJSONObjectsPreserveJSONC(baseJSON, overlayJSON)
	}
	return MergeJSONObjects(baseJSON, overlayJSON)
}

// inVSCodeProjectDir indica si path está directamente dentro de una carpeta .vscode.
func inVSCodeProjectDir(path string) bool {
	return filepath.Base(filepath.Dir(path)) == ".vscode"
}

// MergeJSONObjectsPreserveJSONC merges JSON object overlays while preserving the
// surrounding JSONC document text. It rewrites only top-level values touched by
// the overlay, keeping unrelated comments and trailing commas intact. A leading
// UTF-8 BOM is kept, and a refusal returns the base unchanged, BOM included.
func MergeJSONObjectsPreserveJSONC(baseJSON []byte, overlayJSON []byte) ([]byte, error) {
	_, body := splitJSONBOM(baseJSON)
	merged, err := mergeJSONObjectsPreserveJSONC(body, overlayJSON)
	if err != nil {
		if merged != nil {
			// Refusals return the unchanged base document.
			merged = baseJSON
		}
		return merged, err
	}
	return withJSONBOMOf(baseJSON, merged), nil
}

func mergeJSONObjectsPreserveJSONC(baseJSON []byte, overlayJSON []byte) ([]byte, error) {
	if len(bytes.TrimSpace(baseJSON)) == 0 {
		return mergeJSONObjects(baseJSON, overlayJSON)
	}
	base, err := unmarshalJSONObject(baseJSON)
	if err != nil {
		return baseJSON, fmt.Errorf("refuse to merge malformed jsonc: %w", err)
	}
	overlay, err := unmarshalJSONObject(overlayJSON)
	if err != nil {
		return nil, fmt.Errorf("unmarshal overlay json: %w", err)
	}
	for key := range overlay {
		if topLevelJSONCKeyCount(string(baseJSON), key) > 1 {
			return baseJSON, fmt.Errorf("refuse to merge jsonc with duplicate touched top-level key %q", key)
		}
	}

	merged := mergeObjects(base, overlay)
	encoded, err := marshalPermissionOrder(normalizeJSON(baseJSON), merged, false, replacedRulesOf(overlay))
	if err != nil {
		return nil, err
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &members); err != nil {
		return nil, err
	}
	updated := string(baseJSON)
	for key := range overlay {
		updated = upsertTopLevelJSONCValue(updated, key, string(members[key]))
	}
	if !strings.HasSuffix(updated, "\n") {
		updated += "\n"
	}
	return []byte(updated), nil
}

// MarshalJSONPreservingPermissions retains existing rule order when a settings
// writer changes unrelated fields. Permission objects are order-sensitive in
// OpenCode; ordinary objects keep the existing sorted encoding convention.
func MarshalJSONPreservingPermissions(base []byte, value any) ([]byte, error) {
	return marshalPermissionOrder(normalizeJSON(base), value, false, nil)
}

// MergeJSONDefaultsForPath fills missing values without overriding user policy.
// New rules precede existing rules, except that an existing catch-all allow
// stays in place as the fallback and new defaults follow it. Existing rule
// order and scalar values win.
// A leading UTF-8 BOM in the base is kept in the output.
func MergeJSONDefaultsForPath(path string, baseJSON, defaultsJSON []byte) ([]byte, error) {
	_, body := splitJSONBOM(baseJSON)
	merged, err := mergeJSONDefaultsForPath(path, body, defaultsJSON)
	if err != nil {
		return nil, err
	}
	return withJSONBOMOf(baseJSON, merged), nil
}

func mergeJSONDefaultsForPath(path string, baseJSON, defaultsJSON []byte) ([]byte, error) {
	base, err := unmarshalJSONObject(baseJSON)
	if err != nil {
		return nil, fmt.Errorf("refuse defaults over unreadable settings: %w", err)
	}
	defaults, err := unmarshalJSONObject(defaultsJSON)
	if err != nil {
		return nil, err
	}
	encoded, err := marshalPermissionOrder(normalizeJSON(baseJSON), mergeObjectScope(defaults, base, false, false), false, nil)
	if err != nil {
		return nil, err
	}
	if !strings.HasSuffix(path, ".jsonc") || len(bytes.TrimSpace(baseJSON)) == 0 {
		return append(encoded, '\n'), nil
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &members); err != nil {
		return nil, err
	}
	updated := string(baseJSON)
	for key := range defaults {
		if topLevelJSONCKeyCount(updated, key) > 1 {
			return nil, fmt.Errorf("duplicate defaults key %q", key)
		}
		updated = upsertTopLevelJSONCValue(updated, key, string(members[key]))
	}
	return []byte(strings.TrimRight(updated, "\n") + "\n"), nil
}

func marshalPermissionOrder(base []byte, value any, ordered bool, replaced *replacedRules) ([]byte, error) {
	object, ok := value.(map[string]any)
	if !ok {
		return json.Marshal(value)
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(base, &raw)
	// An object the overlay replaces whole with __replace__ belongs to Axiom: its
	// rules follow its own canonical order, the one of a fresh install, and not the
	// order of the base, where a new rule would land before the existing catch-all
	// and be overridden by it. Its descendants keep the base order.
	whole := replaced != nil && replaced.whole
	var existing, added []string
	if ordered && raw != nil && !whole {
		decoder := json.NewDecoder(bytes.NewReader(base))
		_, _ = decoder.Token()
		for decoder.More() {
			key, _ := decoder.Token()
			var ignored json.RawMessage
			if err := decoder.Decode(&ignored); err != nil {
				return nil, err
			}
			if _, present := object[key.(string)]; present {
				existing = append(existing, key.(string))
			}
		}
	}
	for key := range object {
		if !ordered || whole || raw[key] == nil {
			added = append(added, key)
		}
	}
	sort.Strings(added)
	// Permission rules resolve last-match-wins, so an added catch-all "*" must
	// precede every added rule: keys starting with a quote or another byte below
	// '*' would otherwise sort ahead of it and be overridden by it.
	if ordered {
		for i, key := range added {
			if key == "*" {
				added = append([]string{"*"}, append(added[:i:i], added[i+1:]...)...)
				break
			}
		}
	}
	keys := append(append([]string{}, existing...), added...)
	// Newly introduced rules must not override existing custom rules.
	if ordered {
		keys = append(append([]string{}, added...), existing...)
		// An existing catch-all allow would override every added rule placed
		// before it, wherever the user put it. Insert the added rules right after
		// it and keep every user rule in place: rules before the catch-all were
		// already overridden by it, and rules after it still win.
		for i, key := range existing {
			if key == "*" && string(raw["*"]) == `"allow"` {
				keys = append(append(append([]string{}, existing[:i+1]...), added...), existing[i+1:]...)
				break
			}
		}
	}
	var compact bytes.Buffer
	compact.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			compact.WriteByte(',')
		}
		name, _ := json.Marshal(key)
		compact.Write(name)
		compact.WriteByte(':')
		child, err := marshalPermissionOrder(raw[key], object[key], ordered || key == "permission", replaced.child(key))
		if err != nil {
			return nil, err
		}
		compact.Write(child)
	}
	compact.WriteByte('}')
	var indented bytes.Buffer
	if err := json.Indent(&indented, compact.Bytes(), "", "  "); err != nil {
		return nil, err
	}
	return indented.Bytes(), nil
}

func unmarshalJSONObject(raw []byte) (map[string]any, error) {
	_, raw = splitJSONBOM(raw)
	if len(bytes.TrimSpace(raw)) == 0 {
		return map[string]any{}, nil
	}

	if object, err := DecodeStrictJSONObject(raw); err == nil {
		return object, nil
	}

	// Respaldo JSONC propio de Axiom: se normaliza y se decodifica de nuevo,
	// también con números exactos.
	return DecodeStrictJSONObject(normalizeJSON(raw))
}

// UnmarshalJSONObject decodes a JSON object using the same JSONC normalization
// accepted by MergeJSONObjects: a leading UTF-8 BOM is ignored, comments are
// stripped and trailing commas are removed before falling back to strict JSON
// decoding errors. Numbers decode as json.Number, as in DecodeStrictJSONObject.
func UnmarshalJSONObject(raw []byte) (map[string]any, error) {
	return unmarshalJSONObject(raw)
}

// DecodeStrictJSONObject decodes exactly one JSON document with the validation
// and error text of json.Unmarshal, but keeps numbers as json.Number so a
// rewrite re-encodes every number token exactly as the user wrote it.
func DecodeStrictJSONObject(raw []byte) (map[string]any, error) {
	var document json.RawMessage
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, err
	}
	var object map[string]any
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	if err := decoder.Decode(&object); err != nil {
		return nil, err
	}
	return object, nil
}

func RemoveJSONAgentTools(raw []byte, names ...string) ([]byte, error) {
	root, err := unmarshalJSONObject(raw)
	if err != nil {
		return raw, nil
	}
	agents, _ := root["agent"].(map[string]any)
	changed := false
	for _, name := range names {
		if agent, ok := agents[name].(map[string]any); ok {
			if _, exists := agent["tools"]; exists {
				delete(agent, "tools")
				changed = true
			}
		}
	}
	if !changed {
		return raw, nil
	}
	encoded, err := MarshalJSONPreservingPermissions(raw, root)
	if err != nil {
		return nil, err
	}
	return withJSONBOMOf(raw, append(encoded, '\n')), nil
}

func normalizeJSON(raw []byte) []byte {
	_, raw = splitJSONBOM(raw)
	withoutComments := stripJSONComments(raw)
	return stripTrailingCommas(withoutComments)
}

func stripJSONComments(raw []byte) []byte {
	out := make([]byte, 0, len(raw))
	inString := false
	escaped := false
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(raw); i++ {
		ch := raw[i]

		if inLineComment {
			if ch == '\n' {
				inLineComment = false
				out = append(out, ch)
			}
			continue
		}

		if inBlockComment {
			if ch == '*' && i+1 < len(raw) && raw[i+1] == '/' {
				inBlockComment = false
				i++
			}
			continue
		}

		if inString {
			out = append(out, ch)
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}

		if ch == '"' {
			inString = true
			out = append(out, ch)
			continue
		}

		if ch == '/' && i+1 < len(raw) {
			next := raw[i+1]
			if next == '/' {
				inLineComment = true
				i++
				continue
			}
			if next == '*' {
				inBlockComment = true
				i++
				continue
			}
		}

		out = append(out, ch)
	}

	return out
}

func stripTrailingCommas(raw []byte) []byte {
	out := make([]byte, 0, len(raw))
	inString := false
	escaped := false

	for i := 0; i < len(raw); i++ {
		ch := raw[i]

		if inString {
			out = append(out, ch)
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}

		if ch == '"' {
			inString = true
			out = append(out, ch)
			continue
		}

		if ch == ',' {
			j := i + 1
			for j < len(raw) {
				next := raw[j]
				if next == ' ' || next == '\t' || next == '\n' || next == '\r' {
					j++
					continue
				}
				if next == '}' || next == ']' {
					ch = 0
				}
				break
			}
		}

		if ch != 0 {
			out = append(out, ch)
		}
	}

	return out
}

// replacesentinel is the key used in an overlay map to signal that the parent
// key should be replaced atomically rather than deep-merged. When mergeObjects
// encounters a nested map whose only key is "__replace__", the value stored
// under that key is used verbatim as the replacement — the corresponding base
// value is discarded entirely.
//
// Example overlay that forces atomic replacement of mcp.engram:
//
//	{"mcp": {"engram": {"__replace__": {"command": [...], "type": "local"}}}}
const replacesentinel = "__replace__"

// asSentinel checks if v is a map with exactly one key "__replace__".
// If so, it returns the replacement value and true. Otherwise it returns nil, false.
func asSentinel(v any) (any, bool) {
	m, isMap := v.(map[string]any)
	if !isMap {
		return nil, false
	}
	if replacement, hasSentinel := m[replacesentinel]; hasSentinel && len(m) == 1 {
		return replacement, true
	}
	return nil, false
}

// replacedRules marks, by path, the objects an overlay replaces whole with
// __replace__, so that marshalPermissionOrder writes them in their own order.
type replacedRules struct {
	whole    bool
	children map[string]*replacedRules
}

// replacedRulesOf returns the paths of the __replace__ sentinels that
// mergeObjects applies from overlay, or nil when it has none. A replacement is
// used verbatim, so the walk does not descend into it.
func replacedRulesOf(overlay map[string]any) *replacedRules {
	var tree *replacedRules
	for key, value := range overlay {
		var child *replacedRules
		if _, isSentinel := asSentinel(value); isSentinel {
			child = &replacedRules{whole: true}
		} else if nested, isMap := value.(map[string]any); isMap {
			child = replacedRulesOf(nested)
		}
		if child == nil {
			continue
		}
		if tree == nil {
			tree = &replacedRules{children: map[string]*replacedRules{}}
		}
		tree.children[key] = child
	}
	return tree
}

func (r *replacedRules) child(key string) *replacedRules {
	if r == nil {
		return nil
	}
	return r.children[key]
}

func mergeObjects(base map[string]any, overlay map[string]any) map[string]any {
	return mergeObjectScope(base, overlay, false, true)
}

func mergeObjectScope(base map[string]any, overlay map[string]any, permission, protect bool) map[string]any {
	result := make(map[string]any, len(base)+len(overlay))
	for key, value := range base {
		result[key] = value
	}

	for key, overlayValue := range overlay {
		// A generated overlay must not loosen an existing scalar restriction,
		// including when an agent permission object replaces a scalar deny.
		if action, ok := result[key].(string); ok && protect && (permission || key == "permission") {
			if action == "deny" || (action == "ask" && overlayValue != "deny") {
				continue
			}
		}
		// A scalar allow/ask cannot safely replace an ordered rule object:
		// it could erase a deny anywhere in that object.
		if _, ok := result[key].(map[string]any); ok && protect && (permission || key == "permission") {
			if overlayValue == "allow" || overlayValue == "ask" {
				continue
			}
		}
		// Check for the replace sentinel: if the overlay value is a map with
		// exactly one key "__replace__", use the sentinel's value verbatim —
		// regardless of whether the key exists in base. This allows callers to
		// force atomic replacement of a nested object instead of deep-merging.
		if replacement, isSentinel := asSentinel(overlayValue); isSentinel {
			result[key] = replacement
			continue
		}

		baseValue, ok := result[key]
		if !ok {
			// Even when there is no base value, recurse into overlay maps so
			// that any nested __replace__ sentinels are unwrapped before
			// they reach the output.
			if overlayMap, isMap := overlayValue.(map[string]any); isMap {
				result[key] = mergeObjectScope(map[string]any{}, overlayMap, permission || key == "permission", protect)
			} else {
				result[key] = overlayValue
			}
			continue
		}

		baseMap, baseIsMap := baseValue.(map[string]any)
		overlayMap, overlayIsMap := overlayValue.(map[string]any)
		if baseIsMap && overlayIsMap {
			result[key] = mergeObjectScope(baseMap, overlayMap, permission || key == "permission", protect)
			continue
		}

		result[key] = overlayValue
	}

	return result
}
